package order

import (
	"errors"
	"fmt"

	"github.com/Imagen2dragon/addis-eats-api/internal/delivery"
	"github.com/Imagen2dragon/addis-eats-api/internal/menu"
)

// Status tracks an order through the Addis Eats lifecycle.
type Status int

const (
	Placed Status = iota
	Accepted
	Cooking
	OnTheWay
	Delivered
)

// ErrEmptyOrder indicates that an order has no items.
var ErrEmptyOrder = errors.New("order has no items")

// Order represents a customer food order in Addis Eats.
type Order struct {
	ID     int
	Items  []menu.Dish
	Area   string
	Paid   bool
	Status Status
}

// AddItem appends a dish to the order.
func (o *Order) AddItem(d menu.Dish) {
	o.Items = append(o.Items, d)
}

// SubtotalSantim returns the sum of item prices in santim.
func (o Order) SubtotalSantim() int {
	total := 0
	for _, d := range o.Items {
		total += d.PriceSantim
	}
	return total
}

func serviceFeeSantim(subtotal int) int {
	return int(float64(subtotal) * 0.05)
}

// TotalSantim computes subtotal + 5% service fee + area delivery fee (free at 50000+ santim).
func (o Order) TotalSantim() (int, error) {
	if len(o.Items) == 0 {
		return 0, ErrEmptyOrder
	}

	fee, err := delivery.FeeSantim(o.Area)
	if err != nil {
		return 0, fmt.Errorf("order %d total: %w", o.ID, err)
	}

	subtotal := o.SubtotalSantim()
	if subtotal >= delivery.FreeDeliveryThresholdSantim {
		fee = 0
	}

	return subtotal + serviceFeeSantim(subtotal) + fee, nil
}
