package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sync"
	"time"
)

// RefreshTokenTTL is the lifetime of an opaque single-use refresh token.
const RefreshTokenTTL = 7 * 24 * time.Hour

// ErrInvalidRefreshToken is returned when a refresh token is missing, unknown, or expired.
var ErrInvalidRefreshToken = errors.New("invalid refresh token")

// RefreshRecord stores metadata for a hashed refresh token.
type RefreshRecord struct {
	ID        string
	UserID    string
	ExpiresAt time.Time
}

// RefreshStore manages opaque single-use refresh tokens stored by SHA-256 hash.
type RefreshStore struct {
	mu      sync.Mutex
	records map[string]RefreshRecord
}

// NewRefreshStore initializes an empty in-memory refresh token store.
func NewRefreshStore() *RefreshStore {
	return &RefreshStore{
		records: make(map[string]RefreshRecord),
	}
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// Issue creates a new opaque refresh token for userID and stores its hash.
func (s *RefreshStore) Issue(userID string) (string, error) {
	var b [24]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	raw := "rt_" + hex.EncodeToString(b[:])
	id := hashToken(raw)

	s.mu.Lock()
	defer s.mu.Unlock()

	s.records[id] = RefreshRecord{
		ID:        id,
		UserID:    userID,
		ExpiresAt: time.Now().Add(RefreshTokenTTL),
	}
	return raw, nil
}

// Lookup finds a refresh token by hashing the plaintext token.
func (s *RefreshStore) Lookup(raw string) (RefreshRecord, error) {
	id := hashToken(raw)

	s.mu.Lock()
	defer s.mu.Unlock()

	rec, ok := s.records[id]
	if !ok {
		return RefreshRecord{}, ErrInvalidRefreshToken
	}
	return rec, nil
}

// Delete removes a refresh token record after use (single-use rotation) or logout.
func (s *RefreshStore) Delete(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.records, id)
}
