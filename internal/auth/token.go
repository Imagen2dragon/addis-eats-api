package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/Imagen2dragon/addis-eats-api/internal/user"
	"github.com/golang-jwt/jwt/v5"
)

const (
	Issuer         = "addis-eats-api"
	Audience       = "addis-eats-clients"
	AccessTokenTTL = 15 * time.Minute
)

// ErrInvalidToken is returned for any missing, malformed, expired, or forged token.
var ErrInvalidToken = errors.New("invalid or expired token")

// Claims represents the verified identity claims carried inside an access token.
type Claims struct {
	Sub  string
	Role user.Role
}

// Manager signs and verifies HS256 JWT access tokens.
type Manager struct {
	secret []byte
	now    func() time.Time
}

// NewManager initializes a token Manager using secret.
func NewManager(secret string) (*Manager, error) {
	if len(secret) < 16 {
		return nil, errors.New("jwt secret must be at least 16 bytes")
	}
	return &Manager{
		secret: []byte(secret),
		now:    time.Now,
	}, nil
}

// NewAccessToken signs a short-lived HS256 JWT for u.
func (m *Manager) NewAccessToken(u user.User) (string, error) {
	now := m.now()
	claims := jwt.MapClaims{
		"sub":  u.ID,
		"role": string(u.Role),
		"iss":  Issuer,
		"aud":  Audience,
		"iat":  now.Unix(),
		"nbf":  now.Unix(),
		"exp":  now.Add(AccessTokenTTL).Unix(),
	}

	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("sign access token: %w", err)
	}
	return signed, nil
}

// Verify parses and validates an HS256 JWT, pinning algorithm, issuer, audience, and expiry.
func (m *Manager) Verify(raw string) (Claims, error) {
	tok, err := jwt.Parse(raw, func(t *jwt.Token) (any, error) {
		return m.secret, nil
	},
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithIssuer(Issuer),
		jwt.WithAudience(Audience),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(m.now),
	)
	if err != nil || !tok.Valid {
		return Claims{}, ErrInvalidToken
	}

	mapClaims, ok := tok.Claims.(jwt.MapClaims)
	if !ok {
		return Claims{}, ErrInvalidToken
	}
	sub, _ := mapClaims.GetSubject()
	roleStr, _ := mapClaims["role"].(string)
	if sub == "" || roleStr == "" {
		return Claims{}, ErrInvalidToken
	}

	return Claims{
		Sub:  sub,
		Role: user.Role(roleStr),
	}, nil
}
