package main

import "github.com/Imagen2dragon/addis-eats-api/internal/menu"
import "github.com/Imagen2dragon/addis-eats-api/internal/order"

// HealthPayload holds the liveness status.
type HealthPayload struct {
	Status string `json:"status" example:"ok"`
}

// HealthResponse wraps the liveness check response.
type HealthResponse struct {
	Data HealthPayload `json:"data"`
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

// ErrorDetail describes a structured error response.
type ErrorDetail struct {
	Message string            `json:"message" example:"the request was not valid"`
	Fields  map[string]string `json:"fields,omitempty"`
}

// ErrorResponse wraps error responses across all endpoints.
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}
