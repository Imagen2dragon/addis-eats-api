package main

import (
	"net/http"
	"strings"

	"github.com/Imagen2dragon/addis-eats-api/internal/menu"
	"github.com/Imagen2dragon/addis-eats-api/internal/validator"
)

type createDishRequest struct {
	Name        string `json:"name" example:"Chechebsa"`
	PriceSantim int    `json:"price_santim" example:"11500"`
	IsFasting   bool   `json:"is_fasting" example:"false"`
	Note        string `json:"note,omitempty" example:"Fried shredded flatbread with berbere and butter"`
}

func (in *createDishRequest) Normalize() {
	in.Name = strings.TrimSpace(in.Name)
	in.Note = strings.TrimSpace(in.Note)
}

func (in createDishRequest) Validate(v *validator.Validator) {
	validateDishName(v, in.Name)
	validateDishPrice(v, in.PriceSantim)
	validateDishNote(v, in.Note)
}

type patchDishRequest struct {
	Name        *string `json:"name,omitempty" example:"Special Chechebsa"`
	PriceSantim *int    `json:"price_santim,omitempty" example:"13500"`
	IsFasting   *bool   `json:"is_fasting,omitempty" example:"false"`
	Note        *string `json:"note,omitempty" example:"Served with honey"`
}

func (in *patchDishRequest) Normalize() {
	if in.Name != nil {
		trimmed := strings.TrimSpace(*in.Name)
		in.Name = &trimmed
	}
	if in.Note != nil {
		trimmed := strings.TrimSpace(*in.Note)
		in.Note = &trimmed
	}
}

func (in patchDishRequest) Validate(v *validator.Validator) {
	hasUpdate := in.Name != nil || in.PriceSantim != nil || in.IsFasting != nil || in.Note != nil
	v.Check(hasUpdate, "body", "at least one field must be provided")
	if in.Name != nil {
		validateDishName(v, *in.Name)
	}
	if in.PriceSantim != nil {
		validateDishPrice(v, *in.PriceSantim)
	}
	if in.Note != nil {
		validateDishNote(v, *in.Note)
	}
}

func validateDishName(v *validator.Validator, name string) {
	v.Check(name != "", "name", "must be provided")
	if name != "" {
		v.Check(len(name) <= 80, "name", "must not exceed 80 characters")
	}
}

func validateDishPrice(v *validator.Validator, price int) {
	v.Check(price > 0, "price_santim", "must be greater than zero")
	if price > 0 {
		v.Check(price <= validator.MaxOrderSantim, "price_santim", "must not exceed 500000 santim")
		v.Check(price%25 == 0, "price_santim", "must be a multiple of 25 santim")
	}
}

func validateDishNote(v *validator.Validator, note string) {
	v.Check(len(note) <= 240, "note", "must not exceed 240 characters")
}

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
// @Failure      429      {object}  ErrorResponse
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
// @Failure      429  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /v1/dishes/{id} [get]
func (app *application) showDish(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, "resource not found")
		return
	}

	dish, err := app.dishes.ByID(id)
	if err != nil {
		app.handleError(w, r, err)
		return
	}

	writeCacheableJSON(w, r, envelope{"data": dish}, "public, max-age=60")
}

// createDish godoc
// @Summary      Create a dish
// @Description  Adds a new menu dish owned by the authenticated restaurant.
// @Tags         dishes
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      createDishRequest  true  "Dish payload"
// @Success      201   {object}  DishResponse
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      403   {object}  ErrorResponse
// @Failure      413   {object}  ErrorResponse
// @Failure      422   {object}  ErrorResponse
// @Failure      429   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /v1/dishes [post]
func (app *application) createDish(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFrom(r)
	if !ok {
		app.invalidToken(w)
		return
	}

	var in createDishRequest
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

	d := menu.Dish{
		RestaurantID: claims.Sub,
		Name:         in.Name,
		PriceSantim:  in.PriceSantim,
		IsFasting:    in.IsFasting,
		Note:         in.Note,
	}
	if err := app.dishes.Create(&d); err != nil {
		app.handleError(w, r, err)
		return
	}

	w.Header().Set("Location", "/v1/dishes/"+d.ID)
	writeJSON(w, http.StatusCreated, envelope{"data": d})
}

// updateDish godoc
// @Summary      Update a dish
// @Description  Updates a dish owned by the authenticated restaurant.
// @Tags         dishes
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path      string            true  "Dish ID"
// @Param        body  body      patchDishRequest  true  "Fields to update"
// @Success      200   {object}  DishResponse
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      403   {object}  ErrorResponse
// @Failure      404   {object}  ErrorResponse
// @Failure      413   {object}  ErrorResponse
// @Failure      422   {object}  ErrorResponse
// @Failure      429   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /v1/dishes/{id} [patch]
func (app *application) updateDish(w http.ResponseWriter, r *http.Request) {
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

	d, err := app.dishes.ByID(id)
	if err != nil {
		app.handleError(w, r, err)
		return
	}
	if !canModifyDish(claims, d) {
		app.notFound(w, "resource not found")
		return
	}

	var in patchDishRequest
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

	if in.Name != nil {
		d.Name = *in.Name
	}
	if in.PriceSantim != nil {
		d.PriceSantim = *in.PriceSantim
	}
	if in.IsFasting != nil {
		d.IsFasting = *in.IsFasting
	}
	if in.Note != nil {
		d.Note = *in.Note
	}

	if err := app.dishes.Update(&d); err != nil {
		app.handleError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, envelope{"data": d})
}
