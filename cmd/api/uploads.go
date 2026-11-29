package main

import (
	"errors"
	"io"
	"net/http"

	"github.com/Imagen2dragon/addis-eats-api/internal/storage"
	"github.com/Imagen2dragon/addis-eats-api/internal/upload"
)

// uploadDishImage godoc
// @Summary      Upload a dish photo
// @Description  Validates and stores a JPEG, PNG, or WebP photo (max 4000x4000, bounded by MAX_UPLOAD_BYTES) for an owned dish.
// @Tags         dishes
// @Security     BearerAuth
// @Accept       mpfd
// @Produce      json
// @Param        id     path      string  true  "Dish ID"
// @Param        image  formData  file    true  "Dish photo (JPEG, PNG, or WebP)"
// @Success      200    {object}  DishResponse
// @Failure      400    {object}  ErrorResponse
// @Failure      401    {object}  ErrorResponse
// @Failure      403    {object}  ErrorResponse
// @Failure      404    {object}  ErrorResponse
// @Failure      413    {object}  ErrorResponse
// @Failure      422    {object}  ErrorResponse
// @Failure      429    {object}  ErrorResponse
// @Failure      500    {object}  ErrorResponse
// @Router       /v1/dishes/{id}/image [post]
func (app *application) uploadDishImage(w http.ResponseWriter, r *http.Request) {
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

	r.Body = http.MaxBytesReader(w, r.Body, app.config.maxUploadBytes)
	if err := r.ParseMultipartForm(2 << 20); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			app.payloadTooLarge(w)
			return
		}
		app.badRequest(w, "invalid multipart upload")
		return
	}
	defer func() {
		if r.MultipartForm != nil {
			_ = r.MultipartForm.RemoveAll()
		}
	}()

	file, _, err := r.FormFile("image")
	if err != nil {
		if errors.Is(err, http.ErrMissingFile) {
			app.failedValidation(w, map[string]string{"image": "must be provided"})
			return
		}
		app.badRequest(w, "unable to read uploaded image")
		return
	}
	defer file.Close()

	meta, err := upload.ValidateAndPrepareImage(file)
	if err != nil {
		app.handleError(w, r, err)
		return
	}

	if err := app.files.Save(r.Context(), meta.Key, file); err != nil {
		app.serverError(w, r, err)
		return
	}

	imageURL := "/v1/dishes/" + d.ID + "/image"
	prevKey, err := app.dishes.SetImage(d.ID, meta.Key, meta.ContentType, imageURL)
	if err != nil {
		_ = app.files.Delete(r.Context(), meta.Key)
		app.handleError(w, r, err)
		return
	}
	if prevKey != "" && prevKey != meta.Key {
		if err := app.files.Delete(r.Context(), prevKey); err != nil {
			loggerFrom(r).Warn("failed to remove superseded dish image", "dish_id", d.ID, "key", prevKey, "err", err)
		}
	}

	updated, err := app.dishes.ByID(d.ID)
	if err != nil {
		app.handleError(w, r, err)
		return
	}

	loggerFrom(r).Info("stored dish image",
		"dish_id", d.ID,
		"key", meta.Key,
		"content_type", meta.ContentType,
		"size", meta.Size,
		"width", meta.Width,
		"height", meta.Height,
	)

	writeJSON(w, http.StatusOK, envelope{"data": updated})
}

// showDishImage godoc
// @Summary      Download dish photo
// @Description  Streams the stored image for a dish with strict MIME type and nosniff protection.
// @Tags         dishes
// @Produce      image/jpeg
// @Produce      image/png
// @Produce      image/webp
// @Param        id   path      string  true  "Dish ID"
// @Success      200  {file}    binary
// @Failure      404  {object}  ErrorResponse
// @Failure      429  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /v1/dishes/{id}/image [get]
func (app *application) showDishImage(w http.ResponseWriter, r *http.Request) {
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
	if d.ImageKey == "" {
		app.notFound(w, "resource not found")
		return
	}

	rc, err := app.files.Open(r.Context(), d.ImageKey)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			app.notFound(w, "resource not found")
			return
		}
		app.serverError(w, r, err)
		return
	}
	defer rc.Close()

	w.Header().Set("Content-Type", d.ImageType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, rc)
}
