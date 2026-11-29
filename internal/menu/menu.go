package menu

import (
	"errors"
	"slices"
)

// ErrNotFound is returned when a dish cannot be found in the store.
var ErrNotFound = errors.New("dish not found")

var validSorts = []string{"name", "price", "-price"}

// ValidSort reports whether sort is one of the allowed menu sort keys.
func ValidSort(sort string) bool {
	return slices.Contains(validSorts, sort)
}

// Query specifies optional filtering and sorting for listing dishes.
type Query struct {
	Fasting *bool
	Sort    string
}

// Dish represents a menu item on Addis Eats.
type Dish struct {
	ID           string `json:"id"`
	RestaurantID string `json:"restaurant_id"`
	Name         string `json:"name"`
	PriceSantim  int    `json:"price_santim"`
	IsFasting    bool   `json:"is_fasting"`
	Note         string `json:"note,omitempty"`
	ImageKey     string `json:"-"`
	ImageType    string `json:"-"`
	ImageURL     string `json:"image_url,omitempty"`
}

// DishReader defines the read contract for the menu store.
type DishReader interface {
	All() ([]Dish, error)
	Filter(q Query) ([]Dish, error)
	Page(q Query, page, limit int) ([]Dish, int, error)
	ByID(id string) (Dish, error)
}

// DishStore defines read and write operations for the menu store.
type DishStore interface {
	DishReader
	Create(d *Dish) error
	Update(d *Dish) error
	SetImage(id, key, contentType, url string) (prevKey string, err error)
}
