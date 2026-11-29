package delivery

import (
	"errors"
	"fmt"
)

// FreeDeliveryThresholdSantim is the subtotal at or above which delivery is free.
const FreeDeliveryThresholdSantim = 50000

// ErrUnservedArea indicates that Addis Eats does not deliver to the requested area.
var ErrUnservedArea = errors.New("unserved delivery area")

// ServedAreas lists every delivery zone currently supported by Addis Eats.
var ServedAreas = []string{"Bole", "Kazanchis", "Piassa", "Megenagna"}

var areaFeesSantim = map[string]int{
	"Bole":      3000,
	"Kazanchis": 3500,
	"Piassa":    4000,
	"Megenagna": 4500,
}

// FeeSantim returns the delivery fee in santim for a served area.
func FeeSantim(area string) (int, error) {
	fee, ok := areaFeesSantim[area]
	if !ok {
		return 0, fmt.Errorf("%w %q", ErrUnservedArea, area)
	}
	return fee, nil
}
