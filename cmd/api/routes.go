package main

import (
	"net/http"

	_ "github.com/Imagen2dragon/addis-eats-api/docs"
	httpSwagger "github.com/swaggo/http-swagger"
)

// Middleware chain execution order:
// request  -> recoverPanic -> requestID -> logRequest -> secureHeaders -> enableCORS -> mux
// response <- recoverPanic <- requestID <- logRequest <- secureHeaders <- enableCORS <- mux
func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	// system
	mux.HandleFunc("GET /v1/health", app.health)
	mux.Handle("GET /swagger/", httpSwagger.WrapHandler)

	// dishes
	mux.HandleFunc("GET /v1/dishes", app.listDishes)
	mux.HandleFunc("GET /v1/dishes/{id}", app.showDish)

	// orders
	mux.HandleFunc("POST /v1/orders", app.createOrder)
	mux.HandleFunc("GET /v1/orders/{id}", app.showOrder)
	mux.HandleFunc("PATCH /v1/orders/{id}", app.updateOrder)

	// catch-all JSON 404
	mux.HandleFunc("/", app.notFoundRoute)

	return chain(mux,
		app.recoverPanic,
		app.requestID,
		app.logRequest,
		app.secureHeaders,
		app.enableCORS,
	)
}
