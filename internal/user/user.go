package user

import (
	"errors"
	"log/slog"

	"golang.org/x/crypto/bcrypt"
)

// ErrNotFound is returned when a user lookup finds no match.
var ErrNotFound = errors.New("user not found")

// Role represents a user's authorization role in Addis Eats.
type Role string

const (
	RoleCustomer   Role = "customer"
	RoleCourier    Role = "courier"
	RoleRestaurant Role = "restaurant"
)

// Phone masks all but the last two digits in structured logs.
type Phone string

// LogValue implements slog.LogValuer so full mobile numbers never reach logs.
func (p Phone) LogValue() slog.Value {
	s := string(p)
	if len(s) <= 2 {
		return slog.StringValue("****")
	}
	return slog.StringValue("******" + s[len(s)-2:])
}

// User models an authenticated actor in Addis Eats.
type User struct {
	ID           string `json:"id"`
	Phone        Phone  `json:"-"`
	Role         Role   `json:"role"`
	PasswordHash []byte `json:"-"`
}

// PasswordMatches compares plaintext against the stored bcrypt hash in constant time.
func (u User) PasswordMatches(plaintext string) bool {
	return bcrypt.CompareHashAndPassword(u.PasswordHash, []byte(plaintext)) == nil
}

// Store defines lookup operations for user accounts.
type Store interface {
	ByPhone(phone string) (User, error)
	ByID(id string) (User, error)
}
