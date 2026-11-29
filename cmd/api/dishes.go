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

	dishes, total, err := app.dishes.Page(menu.Query{
		Fasting: fastingPtr,
		Sort:    sort,
	}, page, limit)
	if err != nil {
		app.serverError(w, err)
		return
	}

	pages := (total + limit - 1) / limit
	filters := map[string]any{}
	if fastingPtr != nil {
		filters["fasting"] = *fastingPtr
	}

	writeCacheableJSON(w, r, envelope{
		"data": dishes,
		"meta": map[string]any{
			"page":    page,
			"limit":   limit,
			"total":   total,
			"pages":   pages,
			"sort":    sort,
			"filters": filters,
		},
	}, "public, max-age=60")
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
		writeCacheableJSON(w, r, envelope{"data": dish}, "public, max-age=60")
	}
}
