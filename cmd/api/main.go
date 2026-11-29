package main

import (
	"errors"
	"fmt"

	"github.com/Imagen2dragon/addis-eats-api/internal/delivery"
	"github.com/Imagen2dragon/addis-eats-api/internal/menu"
	"github.com/Imagen2dragon/addis-eats-api/internal/order"
)

func main() {
	dishes := menu.Menu()

	// 1. Valid order with four dishes in a served area.
	validOrder := order.Order{ID: 1, Area: "Bole"}
	validOrder.AddItem(dishes[0])
	validOrder.AddItem(dishes[1])
	validOrder.AddItem(dishes[2])
	validOrder.AddItem(dishes[3])

	printOrderSummary(validOrder)

	// 2. Invalid order: empty items.
	emptyOrder := order.Order{ID: 2, Area: "Bole"}
	printOrderSummary(emptyOrder)

	// 3. Invalid order: unserved delivery area ("Ayat").
	unservedOrder := order.Order{ID: 3, Area: "Ayat"}
	unservedOrder.AddItem(dishes[1])
	printOrderSummary(unservedOrder)
}

func printOrderSummary(o order.Order) {
	total, err := o.TotalSantim()
	switch {
	case errors.Is(err, order.ErrEmptyOrder):
		fmt.Printf("Order #%d rejected: cannot total an empty order\n", o.ID)
	case errors.Is(err, delivery.ErrUnservedArea):
		fmt.Printf("Order #%d rejected: %s is outside our delivery zones (%v)\n", o.ID, o.Area, err)
	case err != nil:
		fmt.Printf("Order #%d failed: %v\n", o.ID, err)
	default:
		fmt.Printf("Order #%d (%s): subtotal=%d santim, total=%d santim (%.2f ETB)\n",
			o.ID, o.Area, o.SubtotalSantim(), total, float64(total)/100)
	}
}
