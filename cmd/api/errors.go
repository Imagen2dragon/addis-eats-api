package main

import "net/http"

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, envelope{
		"error": map[string]string{"message": msg},
	})
}

func (app *application) badRequest(w http.ResponseWriter, msg string) {
	writeError(w, http.StatusBadRequest, msg)
}

func (app *application) notFound(w http.ResponseWriter, msg string) {
	writeError(w, http.StatusNotFound, msg)
}

func (app *application) conflict(w http.ResponseWriter, msg string) {
	writeError(w, http.StatusConflict, msg)
}

func (app *application) serverError(w http.ResponseWriter, err error) {
	app.logger.Println(err)
	writeError(w, http.StatusInternalServerError, "internal error")
}

func (app *application) notFoundRoute(w http.ResponseWriter, r *http.Request) {
	app.notFound(w, "the requested resource was not found")
}
