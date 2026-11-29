package order

import (
	"errors"
	"fmt"
	"time"

	"github.com/Imagen2dragon/addis-eats-api/internal/delivery"
	"github.com/Imagen2dragon/addis-eats-api/internal/menu"
)

// Status tracks an order through its lifecycle.
type Status int

const (
	Placed Status = iota
	Accepted
	Cooking
	OnTheWay
	Delivered
)

// ErrEmptyOrder indicates that an order contains no items.
var ErrEmptyOrder = errors.New("order has no items")

// Store defines the persistence contract for orders.
type Store interface {
	Create(o *Order) error
}

// Order models a customer food order in Addis Eats.
type Order struct {
	ID                string      `json:"id"`
	Area              string      `json:"area"`
	Phone             string      `json:"phone"`
	Items             []menu.Dish `json:"items"`
	Status            Status      `json:"status"`
	SubtotalSantim    int         `json:"subtotal_santim"`
	ServiceFeeSantim  int         `json:"service_fee_santim"`
	DeliveryFeeSantim int         `json:"delivery_fee_santim"`
	TotalSantimValue  int         `json:"total_santim"`
	PlacedAt          time.Time   `json:"placed_at"`
}

// New constructs an Order in the Placed state from validated domain inputs.
func New(area, phone string, items []menu.Dish) Order {
	copied := make([]menu.Dish, len(items))
	copy(copied, items)
	return Order{
		Area:   area,
		Phone:  phone,
		Items:  copied,
		Status: Placed,
	}
}

// SubtotalSantim returns the sum of item prices in santim.
func (o Order) SubtotalSantimValue() int {
	total := 0
	for _, d := range o.Items {
		total += d.PriceSantim
	}
	return total
}

func serviceFeeSantim(subtotal int) int {
	return int(float64(subtotal) * 0.05)
}

// TotalSantim computes subtotal, 5% service fee, and delivery fee, storing them on o.
func (o *Order) TotalSantim() (int, error) {
	if len(o.Items) == 0 {
		return 0, ErrEmptyOrder
	}

	fee, err := delivery.FeeSantim(o.Area)
	if err != nil {
		return 0, fmt.Errorf("order total: %w", err)
	}

	subtotal := o.SubtotalSantimValue()
	service := serviceFeeSantim(subtotal)
	if subtotal >= delivery.FreeDeliveryThresholdSantim {
		fee = 0
	}

	total := subtotal + service + fee
	o.SubtotalSantim = subtotal
	o.ServiceFeeSantim = service
	o.DeliveryFeeSantim = fee
	o.TotalSantimValue = total
	return total, nil
}
