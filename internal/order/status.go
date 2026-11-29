package order

import "encoding/json"

// Status tracks an order through the Addis Eats lifecycle.
type Status int

const (
	Placed Status = iota
	Accepted
	Cooking
	OnTheWay
	Delivered
)

// String returns the canonical snake_case wire representation of Status.
func (s Status) String() string {
	switch s {
	case Placed:
		return "placed"
	case Accepted:
		return "accepted"
	case Cooking:
		return "cooking"
	case OnTheWay:
		return "on_the_way"
	case Delivered:
		return "delivered"
	default:
		return "unknown"
	}
}

// MarshalJSON encodes Status as its string label rather than an integer.
func (s Status) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}
