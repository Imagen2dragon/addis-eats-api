package main

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Imagen2dragon/addis-eats-api/internal/delivery"
	"github.com/Imagen2dragon/addis-eats-api/internal/menu"
	"github.com/Imagen2dragon/addis-eats-api/internal/order"
)

type createOrderRequest struct {
	Area    string   `json:"area"`
	Phone   string   `json:"phone"`
	DishIDs []string `json:"dish_ids"`
}

type patchOrderRequest struct {
	Status *order.Status `json:"status"`
}

func (app *application) createOrder(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)

	var in createOrderRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		app.badRequest(w, "malformed JSON body")
		return
	}

	if len(in.DishIDs) == 0 {
		app.badRequest(w, "dish_ids must not be empty")
		return
	}

	items := make([]menu.Dish, 0, len(in.DishIDs))
	for _, id := range in.DishIDs {
		d, err := app.dishes.ByID(id)
		switch {
		case errors.Is(err, menu.ErrNotFound):
			app.badRequest(w, "unknown dish "+id)
			return
		case err != nil:
			app.serverError(w, err)
			return
		}
		items = append(items, d)
	}

	o := order.New(in.Area, in.Phone, items)
	if _, err := o.TotalSantim(); err != nil {
		switch {
		case errors.Is(err, delivery.ErrUnservedArea):
			app.badRequest(w, "unserved delivery area")
		case errors.Is(err, order.ErrEmptyOrder):
			app.badRequest(w, "order has no items")
		default:
			app.serverError(w, err)
		}
		return
	}

	if err := app.orders.Create(&o); err != nil {
		app.serverError(w, err)
		return
	}

	w.Header().Set("Location", "/v1/orders/"+o.ID)
	writeJSON(w, http.StatusCreated, envelope{"data": o})
}

func (app *application) showOrder(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, "order not found")
		return
	}

	o, err := app.orders.ByID(id)
	switch {
	case errors.Is(err, order.ErrNotFound):
		app.notFound(w, "order not found")
	case err != nil:
		app.serverError(w, err)
	default:
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, envelope{"data": o})
	}
}

func (app *application) updateOrder(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, "order not found")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)

	var in patchOrderRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		app.badRequest(w, "malformed JSON body")
		return
	}
	if in.Status == nil {
		app.badRequest(w, "status is required")
		return
	}

	o, err := app.orders.ByID(id)
	if err != nil {
		switch {
		case errors.Is(err, order.ErrNotFound):
			app.notFound(w, "order not found")
		default:
			app.serverError(w, err)
		}
		return
	}

	if err := o.TransitionTo(*in.Status); err != nil {
		switch {
		case errors.Is(err, order.ErrIllegalTransition):
			app.conflict(w, "that transition is not allowed")
		default:
			app.serverError(w, err)
		}
		return
	}

	if err := app.orders.Update(&o); err != nil {
		app.serverError(w, err)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, envelope{"data": o})
}
