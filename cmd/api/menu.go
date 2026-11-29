package main

import (
	"errors"
	"net/http"

	"github.com/Imagen2dragon/addis-eats-api/internal/menu"
)

func (app *application) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, envelope{
		"data": map[string]string{"status": "ok"},
	})
}

func (app *application) listDishes(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()

	var fastingPtr *bool
	fasting, ok := readBool(qs, "fasting")
	if qs.Has("fasting") {
		if !ok {
			app.badRequest(w, "fasting must be true or false")
			return
		}
		fastingPtr = &fasting
	}

	sort, ok := readSort(qs, "sort", "name", "name", "price", "-price")
	if !ok {
		app.badRequest(w, "unknown sort: "+readString(qs, "sort", ""))
		return
	}

	dishes, err := app.dishes.Filter(menu.Query{
		Fasting: fastingPtr,
		Sort:    sort,
	})
	if err != nil {
		app.serverError(w, err)
		return
	}

	filters := map[string]any{}
	if fastingPtr != nil {
		filters["fasting"] = *fastingPtr
	}

	writeJSON(w, http.StatusOK, envelope{
		"data": dishes,
		"meta": map[string]any{
			"count":   len(dishes),
			"sort":    sort,
			"filters": filters,
		},
	})
}

func (app *application) showDish(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, "dish not found")
		return
	}

	dish, err := app.dishes.ByID(id)
	switch {
	case errors.Is(err, menu.ErrNotFound):
		app.notFound(w, "dish not found")
	case err != nil:
		app.serverError(w, err)
	default:
		writeJSON(w, http.StatusOK, envelope{"data": dish})
	}
}
