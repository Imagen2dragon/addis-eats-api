package main

import (
	"errors"
	"net/http"
	"runtime/debug"
	"strconv"

	"github.com/Imagen2dragon/addis-eats-api/internal/auth"
	"github.com/Imagen2dragon/addis-eats-api/internal/delivery"
	"github.com/Imagen2dragon/addis-eats-api/internal/menu"
	"github.com/Imagen2dragon/addis-eats-api/internal/order"
	"github.com/Imagen2dragon/addis-eats-api/internal/validator"
)

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, envelope{
		"error": map[string]string{"message": msg},
	})
}

func (app *application) badRequest(w http.ResponseWriter, msg string) {
	writeError(w, http.StatusBadRequest, msg)
}

func (app *application) payloadTooLarge(w http.ResponseWriter) {
	writeError(w, http.StatusRequestEntityTooLarge, "request body exceeds maximum allowed size")
}

func (app *application) unauthorized(w http.ResponseWriter, msg string) {
	writeError(w, http.StatusUnauthorized, msg)
}

func (app *application) invalidCredentials(w http.ResponseWriter) {
	app.unauthorized(w, "invalid credentials")
}

func (app *application) invalidToken(w http.ResponseWriter) {
	app.unauthorized(w, "invalid or missing authentication token")
}

func (app *application) forbidden(w http.ResponseWriter, msg string) {
	writeError(w, http.StatusForbidden, msg)
}

func (app *application) notFound(w http.ResponseWriter, msg string) {
	writeError(w, http.StatusNotFound, msg)
}

func (app *application) conflict(w http.ResponseWriter, msg string) {
	writeError(w, http.StatusConflict, msg)
}

func (app *application) rateLimitExceeded(w http.ResponseWriter, r *http.Request, key string, limit, retryAfter int) {
	loggerFrom(r).Warn("rate limit exceeded",
		"client_key", key,
		"method", r.Method,
		"path", r.URL.Path,
		"retry_after", retryAfter,
	)
	w.Header().Set("X-RateLimit-Limit", strconv.Itoa(limit))
	w.Header().Set("X-RateLimit-Remaining", "0")
	w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
	writeError(w, http.StatusTooManyRequests, "rate limit exceeded")
}

func (app *application) failedValidation(w http.ResponseWriter, fields map[string]string) {
	writeJSON(w, http.StatusUnprocessableEntity, envelope{
		"error": map[string]any{
			"message": "the request was not valid",
			"fields":  fields,
		},
	})
}

func (app *application) serverError(w http.ResponseWriter, r *http.Request, err error) {
	loggerFrom(r).Error("server error",
		"err", err,
		"method", r.Method,
		"path", r.URL.Path,
		"trace", string(debug.Stack()),
	)
	writeError(w, http.StatusInternalServerError, "internal error")
}

func (app *application) notFoundRoute(w http.ResponseWriter, r *http.Request) {
	app.notFound(w, "the requested resource was not found")
}

func (app *application) handleError(w http.ResponseWriter, r *http.Request, err error) {
	var vErr *validator.Error

	switch {
	case errors.As(err, &vErr):
		app.failedValidation(w, vErr.Fields)
	case errors.Is(err, auth.ErrInvalidToken):
		app.invalidToken(w)
	case errors.Is(err, auth.ErrInvalidRefreshToken):
		app.invalidCredentials(w)
	case errors.Is(err, menu.ErrNotFound), errors.Is(err, order.ErrNotFound):
		app.notFound(w, "resource not found")
	case errors.Is(err, order.ErrIllegalTransition):
		app.failedValidation(w, map[string]string{"status": "transition not allowed from current state"})
	case errors.Is(err, delivery.ErrUnservedArea):
		app.failedValidation(w, map[string]string{"area": "must be a served delivery area"})
	default:
		app.serverError(w, r, err)
	}
}
