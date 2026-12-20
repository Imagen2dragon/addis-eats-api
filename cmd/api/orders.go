package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/Imagen2dragon/addis-eats-api/internal/delivery"
	"github.com/Imagen2dragon/addis-eats-api/internal/menu"
	"github.com/Imagen2dragon/addis-eats-api/internal/order"
	"github.com/Imagen2dragon/addis-eats-api/internal/user"
	"github.com/Imagen2dragon/addis-eats-api/internal/validator"
)

type orderItemRequest struct {
	DishID   string `json:"dish_id" example:"d2"`
	Quantity int    `json:"quantity" example:"2" minimum:"1" maximum:"50"`
}
type createOrderRequest struct {
	Area  string             `json:"area" example:"Bole"`
	Items []orderItemRequest `json:"items"`
}

func (in *createOrderRequest) Normalize() {
	in.Area = strings.TrimSpace(in.Area)
	for i := range in.Items {
		in.Items[i].DishID = strings.TrimSpace(in.Items[i].DishID)
	}
}

func (in createOrderRequest) Validate(v *validator.Validator) {
	v.Check(validator.In(in.Area, delivery.ServedAreas...), "area", "must be a served delivery area")
	v.Check(len(in.Items) > 0 && len(in.Items) <= 50, "items", "provide 1 to 50 items")
	seen := make(map[string]bool)
	for i, item := range in.Items {
		key := fmt.Sprintf("items[%d].", i)
		v.Check(item.DishID != "", key+"dish_id", "must be provided")
		v.Check(!seen[item.DishID], key+"dish_id", "duplicate dish, use quantity instead")
		seen[item.DishID] = true
		v.Check(item.Quantity >= 1 && item.Quantity <= 50, key+"quantity", "must be between 1 and 50")
	}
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

	customer, err := app.users.ByID(claims.Sub)
	if errors.Is(err, user.ErrNotFound) {
		app.invalidToken(w)
		return
	}
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	items := make([]order.Item, 0, len(in.Items))
	var restaurantID string
	for i, line := range in.Items {
		d, err := app.dishes.ByID(line.DishID)
		if errors.Is(err, menu.ErrNotFound) {
			v.AddError(fmt.Sprintf("items[%d].dish_id", i), "unknown dish")
			continue
		}
		if err != nil {
			app.handleError(w, r, err)
			return
		}
		if len(items) == 0 {
			restaurantID = d.RestaurantID
		}
		v.Check(d.RestaurantID == restaurantID, "items", "all dishes must belong to one restaurant")
		items = append(items, order.Item{DishID: d.ID, Quantity: line.Quantity, UnitSantim: d.PriceSantim})
	}
	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}
	o, err := order.New(claims.Sub, restaurantID, in.Area, customer.Phone, items)
	if err != nil {
		app.handleError(w, r, err)
		return
	}

	if err := app.orders.Create(&o); err != nil {
		app.handleError(w, r, err)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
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
		app.failedValidation(w, map[string]string{"status": "unknown status"})
		return
	}

	if !canModifyOrder(claims, o, next) {
		app.forbidden(w, "you do not have permission to perform this transition")
		return
	}

	previous := o.Status
	if rawCourierID != nil {
		courier, err := app.users.ByID(strings.TrimSpace(*rawCourierID))
		if err != nil || courier.Role != user.RoleCourier {
			app.failedValidation(w, map[string]string{"courier_id": "must be an active courier user"})
			return
		}
		o.CourierID = courier.ID
	}

	if err := o.TransitionTo(next, claims.Role); err != nil {
		app.handleError(w, r, err)
		return
	}

	if err := app.orders.Update(&o, previous); err != nil {
		app.handleError(w, r, err)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, envelope{"data": o})
}
