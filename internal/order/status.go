package order

import (
	"encoding/json"
	"errors"
	"fmt"
)

// ErrInvalidStatus is returned when decoding an unrecognized order status string.
var ErrInvalidStatus = errors.New("invalid order status")

// Status tracks an order through the Addis Eats lifecycle.
type Status int

const (
	Placed Status = iota
	Accepted
	Cooking
	OnTheWay
	Delivered
	Cancelled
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
	case Cancelled:
		return "cancelled"
	default:
		return "unknown"
	}
}

// MarshalJSON encodes Status as its string label.
func (s Status) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

// UnmarshalJSON parses a string label into Status.
func (s *Status) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	switch raw {
	case "placed":
		*s = Placed
	case "accepted":
		*s = Accepted
	case "cooking":
		*s = Cooking
	case "on_the_way":
		*s = OnTheWay
	case "delivered":
		*s = Delivered
	case "cancelled":
		*s = Cancelled
	default:
		return fmt.Errorf("%w: %q", ErrInvalidStatus, raw)
	}
	return nil
}
