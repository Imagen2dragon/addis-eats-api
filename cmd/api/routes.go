package main

import (
	"net/http"

	_ "github.com/Imagen2dragon/addis-eats-api/docs"
	"github.com/Imagen2dragon/addis-eats-api/internal/user"
	httpSwagger "github.com/swaggo/http-swagger"
)

// Middleware chain execution order:
// request  -> recoverPanic -> requestID -> logRequest -> secureHeaders -> enableCORS -> mux
// response <- recoverPanic <- requestID <- logRequest <- secureHeaders <- enableCORS <- mux
func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	authed := func(h http.HandlerFunc) http.Handler {
		return app.requireAuth(h)
	}
	role := func(h http.HandlerFunc, roles ...user.Role) http.Handler {
		return app.requireAuth(app.requireRole(roles...)(h))
	}

	// system
	mux.HandleFunc("GET /v1/health", app.health)
	mux.Handle("GET /swagger/", httpSwagger.WrapHandler)

	// auth
	mux.HandleFunc("POST /v1/auth/login", app.login)
	mux.HandleFunc("POST /v1/auth/refresh", app.refresh)

	// dishes
	mux.HandleFunc("GET /v1/dishes", app.listDishes)
	mux.HandleFunc("GET /v1/dishes/{id}", app.showDish)
	mux.Handle("POST /v1/dishes", role(app.createDish, user.RoleRestaurant))
	mux.Handle("PATCH /v1/dishes/{id}", role(app.updateDish, user.RoleRestaurant))

	// orders
	mux.Handle("POST /v1/orders", role(app.createOrder, user.RoleCustomer))
	mux.Handle("GET /v1/orders", authed(app.listOrders))
	mux.Handle("GET /v1/orders/{id}", authed(app.showOrder))
	mux.Handle("PATCH /v1/orders/{id}", authed(app.updateOrder))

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
