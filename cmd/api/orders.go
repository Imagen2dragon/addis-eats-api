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

type patchOrderRequest struct {
	Status *string `json:"status" example:"accepted"`
}

func (in patchOrderRequest) Validate(v *validator.Validator) {
	v.Check(in.Status != nil && *in.Status != "", "status", "must be provided")
}

// createOrder godoc
// @Summary      Place an order
// @Description  Creates a new order for the authenticated user and computes subtotal, service fee, and delivery fee in santim.
// @Tags         orders
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      createOrderRequest  true  "Order payload"
// @Success      201   {object}  OrderResponse
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      422   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /v1/orders [post]
func (app *application) createOrder(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFrom(r)
	if !ok {
		app.invalidToken(w)
		return
	}

	var in createOrderRequest
	if err := decodeJSON(w, r, &in); err != nil {
		app.badRequest(w, "malformed JSON body")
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

// showOrder godoc
// @Summary      Get an order
// @Description  Returns a single order by ID.
// @Tags         orders
// @Produce      json
// @Param        id   path      string  true  "Order ID"
// @Success      200  {object}  OrderResponse
// @Failure      404  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /v1/orders/{id} [get]
func (app *application) showOrder(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, "order not found")
		return
	}

	o, err := app.orders.ByID(id)
	if err != nil {
		app.handleError(w, r, err)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, envelope{"data": o})
}

// updateOrder godoc
// @Summary      Update order status
// @Description  Transitions an order status along its allowed lifecycle.
// @Tags         orders
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path      string             true  "Order ID"
// @Param        body  body      patchOrderRequest  true  "Target status"
// @Success      200   {object}  OrderResponse
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      404   {object}  ErrorResponse
// @Failure      409   {object}  ErrorResponse
// @Failure      422   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /v1/orders/{id} [patch]
func (app *application) updateOrder(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, "order not found")
		return
	}

	var in patchOrderRequest
	if err := decodeJSON(w, r, &in); err != nil {
		app.badRequest(w, "malformed JSON body")
		return
	}

	v := validator.New()
	in.Validate(v)
	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}

	var next order.Status
	if err := json.Unmarshal([]byte(`"`+*in.Status+`"`), &next); err != nil {
		app.badRequest(w, "invalid order status")
		return
	}

	o, err := app.orders.ByID(id)
	if err != nil {
		app.handleError(w, r, err)
		return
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
