package main

import (
	"fmt"
	"strings"
)

func main() {
	// Step 1: Four dishes with names and prices in santim.
	names := []string{"Doro Wat", "Shiro", "Tibs", "Injera basket"}
	pricesSantim := []int{18500, 12000, 24000, 4500}

	// Step 2 & 3: Loop over dishes, format each in ETB, and sum subtotal in santim.
	subtotalSantim := 0
	fmt.Println("=== Addis Eats Receipt ===")
	for i, price := range pricesSantim {
		fmt.Printf("%-15s %.2f ETB\n", names[i], float64(price)/100)
		subtotalSantim += price
	}

	// 5% service fee calculated with explicit float64 conversion and truncated to int.
	serviceFeeSantim := int(float64(subtotalSantim) * 5 / 100)

	// Step 4: Switch on delivery area for delivery fee in santim.
	area := "Bole"
	var deliveryFeeSantim int
	switch area {
	case "Bole":
		deliveryFeeSantim = 3000
	case "Kazanchis":
		deliveryFeeSantim = 3500
	case "Piassa":
		deliveryFeeSantim = 4000
	case "Megenagna":
		deliveryFeeSantim = 4500
	default:
		deliveryFeeSantim = 5000
	}

	// Step 5: Free delivery when subtotal reaches 50000 santim (500.00 ETB).
	if subtotalSantim >= 50000 {
		deliveryFeeSantim = 0
	}

	grandTotalSantim := subtotalSantim + serviceFeeSantim + deliveryFeeSantim

	// Step 6: Print totals and customer phone only if it starts with "09".
	fmt.Printf("Subtotal:       %.2f ETB\n", float64(subtotalSantim)/100)
	fmt.Printf("Service Fee:    %.2f ETB\n", float64(serviceFeeSantim)/100)
	fmt.Printf("Delivery (%s): %.2f ETB\n", area, float64(deliveryFeeSantim)/100)
	fmt.Printf("Grand Total:    %.2f ETB\n", float64(grandTotalSantim)/100)

	customerPhone := "0911223344"
	if strings.HasPrefix(customerPhone, "09") {
		fmt.Printf("Customer Phone: %s\n", customerPhone)
	}
}
