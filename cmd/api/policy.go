package main

import (
	"github.com/Imagen2dragon/addis-eats-api/internal/auth"
	"github.com/Imagen2dragon/addis-eats-api/internal/menu"
	"github.com/Imagen2dragon/addis-eats-api/internal/order"
	"github.com/Imagen2dragon/addis-eats-api/internal/user"
)

// canViewOrder reports whether the authenticated actor owns or participates in o.
// Non-participants receive 404 to prevent object enumeration (BOLA).
func canViewOrder(c auth.Claims, o order.Order) bool {
	switch c.Role {
	case user.RoleCustomer:
		return o.UserID == c.Sub
	case user.RoleCourier:
		return o.CourierID != "" && o.CourierID == c.Sub
	case user.RoleRestaurant:
		return o.HasRestaurant(c.Sub)
	default:
		return false
	}
}

// canCancelOrder reports whether c is permitted to cancel o.
func canCancelOrder(c auth.Claims, o order.Order) bool {
	switch c.Role {
	case user.RoleCustomer:
		return o.UserID == c.Sub && o.Status == order.Placed
	case user.RoleRestaurant:
		return o.HasRestaurant(c.Sub)
	default:
		return false
	}
}

// canModifyOrder reports whether c has role permission to drive o to next.
func canModifyOrder(c auth.Claims, o order.Order, next order.Status) bool {
	switch c.Role {
	case user.RoleCustomer:
		return o.UserID == c.Sub && next == order.Cancelled
	case user.RoleCourier:
		return o.CourierID != "" && o.CourierID == c.Sub &&
			(next == order.Cooking || next == order.OnTheWay || next == order.Delivered)
	case user.RoleRestaurant:
		return o.HasRestaurant(c.Sub) &&
			(next == order.Accepted || next == order.Cooking || next == order.Cancelled)
	default:
		return false
	}
}

// canModifyDish reports whether c owns d as its restaurant.
func canModifyDish(c auth.Claims, d menu.Dish) bool {
	return c.Role == user.RoleRestaurant && d.RestaurantID == c.Sub
}
