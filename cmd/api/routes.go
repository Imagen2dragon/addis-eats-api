package main

import "net/http"

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	// system
	mux.HandleFunc("GET /health", app.health)

	// menu
	mux.HandleFunc("GET /menu", app.listDishes)
	mux.HandleFunc("GET /menu/{id}", app.showDish)

	// orders
	mux.HandleFunc("POST /orders", app.createOrder)
	mux.HandleFunc("GET /orders/{id}", app.showOrder)

	// catch-all JSON 404 for unmatched routes
	mux.HandleFunc("/", app.notFoundRoute)

	return mux
}
