package main

import (
	"github.com/Imagen2dragon/addis-eats-api/internal/menu"
	"github.com/Imagen2dragon/addis-eats-api/internal/order"
	"github.com/Imagen2dragon/addis-eats-api/internal/user"
)

// HealthPayload holds the liveness status.
type HealthPayload struct {
	Status string `json:"status" example:"ok"`
}

// HealthResponse wraps the liveness check response.
type HealthResponse struct {
	Data HealthPayload `json:"data"`
}

// TokenUser holds safe public identity fields returned alongside tokens.
type TokenUser struct {
	ID   string    `json:"id" example:"u-cust1"`
	Role user.Role `json:"role" example:"customer"`
}

// TokenPayload holds an issued access and refresh token pair.
type TokenPayload struct {
	AccessToken  string    `json:"access_token"`
	TokenType    string    `json:"token_type" example:"Bearer"`
	ExpiresIn    int       `json:"expires_in" example:"900"`
	RefreshToken string    `json:"refresh_token"`
	User         TokenUser `json:"user"`
}

// TokenResponse wraps an authentication token pair.
type TokenResponse struct {
	Data TokenPayload `json:"data"`
}

// DishResponse wraps a single dish payload.
type DishResponse struct {
	Data menu.Dish `json:"data"`
}

// DishListMeta holds pagination and filter metadata for dish listings.
type DishListMeta struct {
	Page    int            `json:"page" example:"1"`
	Limit   int            `json:"limit" example:"20"`
	Total   int            `json:"total" example:"8"`
	Pages   int            `json:"pages" example:"1"`
	Sort    string         `json:"sort" example:"name"`
	Filters map[string]any `json:"filters"`
}

// DishListResponse wraps a paginated list of dishes.
type DishListResponse struct {
	Data []menu.Dish  `json:"data"`
	Meta DishListMeta `json:"meta"`
}

// OrderResponse wraps a single order payload.
type OrderResponse struct {
	Data order.Order `json:"data"`
}

// OrderListMeta holds pagination and filter metadata for order listings.
type OrderListMeta struct {
	Page    int            `json:"page" example:"1"`
	Limit   int            `json:"limit" example:"20"`
	Total   int            `json:"total" example:"1"`
	Pages   int            `json:"pages" example:"1"`
	Filters map[string]any `json:"filters"`
}

// OrderListResponse wraps a paginated list of orders.
type OrderListResponse struct {
	Data []order.Order `json:"data"`
	Meta OrderListMeta `json:"meta"`
}

// ErrorDetail describes a structured error response.
type ErrorDetail struct {
	Message string            `json:"message" example:"the request was not valid"`
	Fields  map[string]string `json:"fields,omitempty"`
}

// ErrorResponse wraps error responses across all endpoints.
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}
