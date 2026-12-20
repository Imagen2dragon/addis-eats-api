package order

import (
	"errors"
	"fmt"
	"time"

	"github.com/Imagen2dragon/addis-eats-api/internal/delivery"

	"github.com/Imagen2dragon/addis-eats-api/internal/user"
	"github.com/Imagen2dragon/addis-eats-api/internal/validator"
)

var (
	// ErrEmptyOrder indicates that an order contains no items.
	ErrEmptyOrder = errors.New("order has no items")
	// ErrNotFound indicates that an order ID does not exist.
	ErrNotFound = errors.New("order not found")
	// ErrIllegalTransition indicates that an order cannot move to the target status.
	ErrIllegalTransition = errors.New("illegal status transition")
)

// Filter scopes order listings at the store layer so callers never receive another actor's orders.
type Filter struct {
	UserID       string
	CourierID    string
	RestaurantID string
	Status       *Status
	Area         string
}

// Store defines the persistence contract for orders.
type Store interface {
	Create(o *Order) error
	ByID(id string) (Order, error)
	Page(f Filter, page, limit int) ([]Order, int, error)
	Update(o *Order, previous Status) error
}

// Item preserves the per-unit price at checkout.
type Item struct {
	DishID     string `json:"dish_id"`
	Quantity   int    `json:"quantity"`
	UnitSantim int    `json:"unit_santim"`
}

type Order struct {
	RestaurantID      string     `json:"restaurant_id"`
	ID                string     `json:"id"`
	UserID            string     `json:"user_id"`
	CourierID         string     `json:"courier_id,omitempty"`
	Area              string     `json:"area"`
	Phone             user.Phone `json:"-" swaggertype:"string"`
	Items             []Item     `json:"items"`
	Status            Status     `json:"status" swaggertype:"string" enums:"placed,accepted,cooking,on_the_way,delivered,cancelled"`
	SubtotalSantim    int        `json:"subtotal_santim"`
	ServiceFeeSantim  int        `json:"service_fee_santim"`
	DeliveryFeeSantim int        `json:"delivery_fee_santim"`
	TotalSantimValue  int        `json:"total_santim"`
	PlacedAt          time.Time  `json:"placed_at"`
}

func (o Order) HasRestaurant(id string) bool { return id != "" && o.RestaurantID == id }

func New(userID, restaurantID, area string, phone user.Phone, items []Item) (Order, error) {
	if len(items) == 0 {
		return Order{}, &validator.Error{Fields: map[string]string{
			"items": "must not be empty",
		}}
	}

	copied := make([]Item, len(items))
	copy(copied, items)
	o := Order{
		UserID: userID, RestaurantID: restaurantID,
		Area:   area,
		Phone:  phone,
		Items:  copied,
		Status: Placed,
	}
	if _, err := o.TotalSantim(); err != nil {
		return Order{}, err
	}
	return o, nil
}

// SubtotalSantimValue returns the sum of item prices in santim.
func (o Order) SubtotalSantimValue() int {
	total := 0
	for _, d := range o.Items {
		total += d.UnitSantim * d.Quantity
	}
	return total
}

func serviceFeeSantim(subtotal int) int {
	return subtotal / 20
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
	if total < 0 {
		return 0, errors.New("order total invariant violated: negative total")
	}

	o.SubtotalSantim = subtotal
	o.ServiceFeeSantim = service
	o.DeliveryFeeSantim = fee
	o.TotalSantimValue = total
	return total, nil
}

// TransitionTo validates and applies a status change according to the order lifecycle.
func (o *Order) TransitionTo(next Status, role user.Role) error {
	allowed := false
	switch o.Status {
	case Placed:
		allowed = next == Accepted || next == Cancelled
	case Accepted:
		allowed = next == Cooking || (next == Cancelled && role == user.RoleRestaurant)
	case Cooking:
		allowed = next == OnTheWay
	case OnTheWay:
		allowed = next == Delivered
	case Delivered, Cancelled:
		allowed = false
	}

	if !allowed {
		return fmt.Errorf("%w: %s -> %s", ErrIllegalTransition, o.Status, next)
	}
	o.Status = next
	return nil
}
