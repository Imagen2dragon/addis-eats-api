package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/Imagen2dragon/addis-eats-api/internal/delivery"
	"github.com/Imagen2dragon/addis-eats-api/internal/menu"
	"github.com/Imagen2dragon/addis-eats-api/internal/order"
	"github.com/Imagen2dragon/addis-eats-api/internal/user"
	"github.com/Imagen2dragon/addis-eats-api/internal/validator"
)

type createOrderRequest struct {
	Area    string   `json:"area" example:"Bole"`
	Phone   string   `json:"phone,omitempty" example:"0911223344"`
	DishIDs []string `json:"dish_ids" example:"d1,d2"`
}

func (in *createOrderRequest) Normalize() {
	in.Area = strings.TrimSpace(in.Area)
	if in.Phone != "" {
		in.Phone = validator.NormalizePhone(in.Phone)
	}
}

func (in createOrderRequest) Validate(v *validator.Validator) {
	v.Check(in.Area != "", "area", "must be provided")
	if in.Area != "" {
		v.Check(validator.In(in.Area, delivery.ServedAreas...), "area", "must be a served delivery area")
	}

	if in.Phone != "" {
		v.Check(validator.Matches(in.Phone, validator.PhoneRx), "phone", "must be a valid TeleBirr number")
	}

	v.Check(len(in.DishIDs) > 0, "dish_ids", "must not be empty")
	v.Check(len(in.DishIDs) <= 50, "dish_ids", "must not contain more than 50 items")
	v.Check(validator.Unique(in.DishIDs), "dish_ids", "must not contain duplicates")
}

// Role-specific PATCH DTOs prevent mass assignment (OWASP API3:2023):
// customers and couriers cannot bind courier_id, and no actor can bind user_id or total_santim.
type customerPatchOrderRequest struct {
	Status *string `json:"status" example:"cancelled"`
}

type courierPatchOrderRequest struct {
	Status *string `json:"status" example:"delivered"`
}

type restaurantPatchOrderRequest struct {
	Status    *string `json:"status" example:"accepted"`
	CourierID *string `json:"courier_id,omitempty" example:"u-cour1"`
}

// createOrder godoc
// @Summary      Place an order
// @Description  Creates a new order for the authenticated customer and computes subtotal, service fee, and delivery fee in santim.
// @Tags         orders
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      createOrderRequest  true  "Order payload"
// @Success      201   {object}  OrderResponse
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      403   {object}  ErrorResponse
// @Failure      413   {object}  ErrorResponse
// @Failure      422   {object}  ErrorResponse
// @Failure      429   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /v1/orders [post]
func (app *application) createOrder(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFrom(r)
	if !ok {
		app.invalidToken(w)
		return
	}

	var in createOrderRequest
	if !app.readJSON(w, r, &in) {
		return
	}

	in.Normalize()
	v := validator.New()
	in.Validate(v)
	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}

	phone := user.Phone(in.Phone)
	if phone == "" {
		u, err := app.users.ByID(claims.Sub)
		if err != nil {
			if errors.Is(err, user.ErrNotFound) {
				app.invalidToken(w)
				return
			}
			app.serverError(w, r, err)
			return
		}
		phone = u.Phone
	}

	items := make([]menu.Dish, 0, len(in.DishIDs))
	for _, id := range in.DishIDs {
		d, err := app.dishes.ByID(id)
		if err != nil {
			if errors.Is(err, menu.ErrNotFound) {
				app.failedValidation(w, map[string]string{"dish_ids": "unknown dish " + id})
				return
			}
			app.handleError(w, r, err)
			return
		}
		items = append(items, d)
	}

	o, err := order.New(claims.Sub, in.Area, phone, items)
	if err != nil {
		app.handleError(w, r, err)
		return
	}

	if err := app.orders.Create(&o); err != nil {
		app.handleError(w, r, err)
		return
	}

	w.Header().Set("Location", "/v1/orders/"+o.ID)
	writeJSON(w, http.StatusCreated, envelope{"data": o})
}

// listOrders godoc
// @Summary      List orders
// @Description  Returns paginated orders scoped strictly to the authenticated caller's ownership or role relationship.
// @Tags         orders
// @Security     BearerAuth
// @Produce      json
// @Param        status  query     string  false  "Filter by order status"
// @Param        area    query     string  false  "Filter by delivery area"
// @Param        page    query     int     false  "Page number"         default(1)
// @Param        limit   query     int     false  "Page size (max 100)" default(20)
// @Success      200     {object}  OrderListResponse
// @Failure      400     {object}  ErrorResponse
// @Failure      401     {object}  ErrorResponse
// @Failure      403     {object}  ErrorResponse
// @Failure      429     {object}  ErrorResponse
// @Failure      500     {object}  ErrorResponse
// @Router       /v1/orders [get]
func (app *application) listOrders(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFrom(r)
	if !ok {
		app.invalidToken(w)
		return
	}

	qs := r.URL.Query()
	var filter order.Filter

	switch claims.Role {
	case user.RoleCustomer:
		filter.UserID = claims.Sub
	case user.RoleCourier:
		filter.CourierID = claims.Sub
	case user.RoleRestaurant:
		filter.RestaurantID = claims.Sub
	default:
		app.forbidden(w, "you do not have permission to list orders")
		return
	}

	filtersMeta := map[string]any{}
	if rawStatus := readString(qs, "status", ""); rawStatus != "" {
		var s order.Status
		if err := json.Unmarshal([]byte(`"`+rawStatus+`"`), &s); err != nil {
			app.badRequest(w, "invalid order status")
			return
		}
		filter.Status = &s
		filtersMeta["status"] = rawStatus
	}

	if area := strings.TrimSpace(readString(qs, "area", "")); area != "" {
		filter.Area = area
		filtersMeta["area"] = area
	}

	page, err := readInt(qs, "page", 1)
	if err != nil || page < 1 {
		app.badRequest(w, "page must be a positive number")
		return
	}

	limit, err := readInt(qs, "limit", 20)
	if err != nil || limit < 1 {
		app.badRequest(w, "limit must be a positive number")
		return
	}
	limit = min(limit, 100)

	orders, total, err := app.orders.Page(filter, page, limit)
	if err != nil {
		app.handleError(w, r, err)
		return
	}

	pages := (total + limit - 1) / limit
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, envelope{
		"data": orders,
		"meta": OrderListMeta{
			Page:    page,
			Limit:   limit,
			Total:   total,
			Pages:   pages,
			Filters: filtersMeta,
		},
	})
}

// showOrder godoc
// @Summary      Get an order
// @Description  Returns a single order by ID if owned by or assigned to the authenticated user.
// @Tags         orders
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      string  true  "Order ID"
// @Success      200  {object}  OrderResponse
// @Failure      401  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Failure      429  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /v1/orders/{id} [get]
func (app *application) showOrder(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFrom(r)
	if !ok {
		app.invalidToken(w)
		return
	}

	id, err := readID(r)
	if err != nil {
		app.notFound(w, "resource not found")
		return
	}

	o, err := app.orders.ByID(id)
	if err != nil {
		app.handleError(w, r, err)
		return
	}
	if !canViewOrder(claims, o) {
		app.notFound(w, "resource not found")
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, envelope{"data": o})
}

func (app *application) decodeOrderPatch(w http.ResponseWriter, r *http.Request, role user.Role) (status *string, courierID *string, ok bool) {
	switch role {
	case user.RoleCustomer:
		var in customerPatchOrderRequest
		if !app.readJSON(w, r, &in) {
			return nil, nil, false
		}
		return in.Status, nil, true
	case user.RoleCourier:
		var in courierPatchOrderRequest
		if !app.readJSON(w, r, &in) {
			return nil, nil, false
		}
		return in.Status, nil, true
	case user.RoleRestaurant:
		var in restaurantPatchOrderRequest
		if !app.readJSON(w, r, &in) {
			return nil, nil, false
		}
		return in.Status, in.CourierID, true
	default:
		app.forbidden(w, "you do not have permission to modify orders")
		return nil, nil, false
	}
}

// updateOrder godoc
// @Summary      Update order status
// @Description  Transitions an order status using role-restricted input binding to prevent mass assignment.
// @Tags         orders
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path      string                       true  "Order ID"
// @Param        body  body      restaurantPatchOrderRequest  true  "Target status and optional courier assignment (restaurants only)"
// @Success      200   {object}  OrderResponse
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      403   {object}  ErrorResponse
// @Failure      404   {object}  ErrorResponse
// @Failure      409   {object}  ErrorResponse
// @Failure      413   {object}  ErrorResponse
// @Failure      422   {object}  ErrorResponse
// @Failure      429   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /v1/orders/{id} [patch]
func (app *application) updateOrder(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFrom(r)
	if !ok {
		app.invalidToken(w)
		return
	}

	id, err := readID(r)
	if err != nil {
		app.notFound(w, "resource not found")
		return
	}

	o, err := app.orders.ByID(id)
	if err != nil {
		app.handleError(w, r, err)
		return
	}
	if !canViewOrder(claims, o) {
		app.notFound(w, "resource not found")
		return
	}

	rawStatus, rawCourierID, ok := app.decodeOrderPatch(w, r, claims.Role)
	if !ok {
		return
	}

	v := validator.New()
	v.Check(rawStatus != nil && *rawStatus != "", "status", "must be provided")
	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}

	var next order.Status
	if err := json.Unmarshal([]byte(`"`+*rawStatus+`"`), &next); err != nil {
		app.badRequest(w, "invalid order status")
		return
	}

	if !canModifyOrder(claims, o, next) {
		app.forbidden(w, "you do not have permission to perform this transition")
		return
	}

	if claims.Role == user.RoleCustomer && !canCancelOrder(claims, o) {
		app.conflict(w, "orders can only be cancelled while placed")
		return
	}

	if rawCourierID != nil {
		courier, err := app.users.ByID(strings.TrimSpace(*rawCourierID))
		if err != nil || courier.Role != user.RoleCourier {
			app.failedValidation(w, map[string]string{"courier_id": "must be an active courier user"})
			return
		}
		o.CourierID = courier.ID
	}

	if err := o.TransitionTo(next); err != nil {
		app.handleError(w, r, err)
		return
	}

	if err := app.orders.Update(&o); err != nil {
		app.handleError(w, r, err)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, envelope{"data": o})
}
