package main

import (
	"net/http"

	"github.com/Imagen2dragon/addis-eats-api/internal/menu"
)

// health godoc
// @Summary      Health check
// @Description  Returns liveness status for the API.
// @Tags         system
// @Produce      json
// @Success      200  {object}  HealthResponse
// @Router       /v1/health [get]
func (app *application) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, envelope{
		"data": map[string]string{"status": "ok"},
	})
}

// listDishes godoc
// @Summary      List dishes
// @Description  Returns a paginated, filtered, and sorted list of Addis Eats dishes.
// @Tags         dishes
// @Produce      json
// @Param        fasting  query     bool    false  "Filter by fasting flag"
// @Param        sort     query     string  false  "Sort field (name, price, -price)"  default(name)
// @Param        page     query     int     false  "Page number"                      default(1)
// @Param        limit    query     int     false  "Page size (max 100)"              default(20)
// @Success      200      {object}  DishListResponse
// @Failure      400      {object}  ErrorResponse
// @Failure      500      {object}  ErrorResponse
// @Router       /v1/dishes [get]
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
		app.handleError(w, r, err)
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

// showDish godoc
// @Summary      Get a dish
// @Description  Fetches a single dish by ID.
// @Tags         dishes
// @Produce      json
// @Param        id   path      string  true  "Dish ID"
// @Success      200  {object}  DishResponse
// @Failure      404  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /v1/dishes/{id} [get]
func (app *application) showDish(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, "dish not found")
		return
	}

	dish, err := app.dishes.ByID(id)
	if err != nil {
		app.handleError(w, r, err)
		return
	}

	writeCacheableJSON(w, r, envelope{"data": dish}, "public, max-age=60")
}
