package user

import (
	"sync"

	"github.com/Imagen2dragon/addis-eats-api/internal/validator"
	"golang.org/x/crypto/bcrypt"
)

// DummyHash is compared on unknown-phone logins so response timing matches real password verification.
var DummyHash = mustHash("dummy-constant-time-password")

func mustHash(pw string) []byte {
	h, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}
	return h
}

// MemoryStore holds seeded users in memory behind an RWMutex.
type MemoryStore struct {
	mu      sync.RWMutex
	byID    map[string]User
	byPhone map[string]User
}

// NewMemoryStore seeds test accounts across customer, courier, and restaurant roles.
func NewMemoryStore() *MemoryStore {
	seeded := []User{
		{
			ID:           "u-cust1",
			Phone:        "0911223344",
			Role:         RoleCustomer,
			PasswordHash: mustHash("almaz-pass-123"),
		},
		{
			ID:           "u-cust2",
			Phone:        "0944556677",
			Role:         RoleCustomer,
			PasswordHash: mustHash("abebe-pass-123"),
		},
		{
			ID:           "u-cour1",
			Phone:        "0922334455",
			Role:         RoleCourier,
			PasswordHash: mustHash("dawit-pass-123"),
		},
		{
			ID:           "u-cour2",
			Phone:        "0966778899",
			Role:         RoleCourier,
			PasswordHash: mustHash("samuel-pass-123"),
		},
		{
			ID:           "u-rest1",
			Phone:        "0933445566",
			Role:         RoleRestaurant,
			PasswordHash: mustHash("kategna-pass-123"),
		},
		{
			ID:           "u-rest2",
			Phone:        "0955667788",
			Role:         RoleRestaurant,
			PasswordHash: mustHash("yod-pass-123"),
		},
	}

	s := &MemoryStore{
		byID:    make(map[string]User, len(seeded)),
		byPhone: make(map[string]User, len(seeded)),
	}
	for _, u := range seeded {
		s.byID[u.ID] = u
		s.byPhone[string(u.Phone)] = u
	}
	return s
}

// ByPhone returns the user matching the normalized mobile number, or ErrNotFound.
func (s *MemoryStore) ByPhone(phone string) (User, error) {
	norm := validator.NormalizePhone(phone)
	s.mu.RLock()
	defer s.mu.RUnlock()

	u, ok := s.byPhone[norm]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}

// ByID returns the user matching id, or ErrNotFound.
func (s *MemoryStore) ByID(id string) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	u, ok := s.byID[id]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}
