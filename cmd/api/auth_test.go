package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/Imagen2dragon/addis-eats-api/internal/auth"
	"github.com/Imagen2dragon/addis-eats-api/internal/menu"
	"github.com/Imagen2dragon/addis-eats-api/internal/order"
	"github.com/Imagen2dragon/addis-eats-api/internal/storage"
	"github.com/Imagen2dragon/addis-eats-api/internal/user"
	"github.com/golang-jwt/jwt/v5"
)

const testJWTSecret = "test-secret-that-is-at-least-16-bytes"

func newTestApp(t *testing.T) *application {
	t.Helper()
	mgr, err := auth.NewManager(testJWTSecret)
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}
	store, err := storage.NewLocalStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewLocalStore failed: %v", err)
	}
	return &application{
		config: config{
			env:              "test",
			origins:          []string{"http://localhost:3000"},
			jwtSecret:        testJWTSecret,
			maxUploadBytes:   5 << 20,
			rateLimitEnabled: false,
		},
		logger: newDiscardLogger(),
		dishes: menu.NewMemoryStore(),
		orders: order.NewMemoryStore(),
		users:  user.NewMemoryStore(),
		files:  store,
		auth:   mgr,
		tokens: auth.NewRefreshStore(),
	}
}

func doJSON(h http.Handler, method, target, token string, body any) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, target, &buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func TestLoginUnknownPhoneVsWrongPasswordIndistinguishable(t *testing.T) {
	app := newTestApp(t)
	h := app.routes()

	unknownRR := doJSON(h, http.MethodPost, "/v1/auth/login", "", map[string]string{
		"phone":    "0999887766",
		"password": "wrong-password",
	})
	wrongPassRR := doJSON(h, http.MethodPost, "/v1/auth/login", "", map[string]string{
		"phone":    "0911223344",
		"password": "wrong-password",
	})

	if unknownRR.Code != http.StatusUnauthorized || wrongPassRR.Code != http.StatusUnauthorized {
		t.Fatalf("got statuses %d and %d, want 401 for both", unknownRR.Code, wrongPassRR.Code)
	}
	if unknownRR.Body.String() != wrongPassRR.Body.String() {
		t.Fatalf("responses differ:\nunknown: %s\nwrong:   %s", unknownRR.Body.String(), wrongPassRR.Body.String())
	}
}

func TestLoginAndRefreshRotation(t *testing.T) {
	app := newTestApp(t)
	h := app.routes()

	loginRR := doJSON(h, http.MethodPost, "/v1/auth/login", "", map[string]string{
		"phone":    "+251 911-22-33-44",
		"password": "almaz-pass-123",
	})
	if loginRR.Code != http.StatusOK {
		t.Fatalf("login got %d: %s", loginRR.Code, loginRR.Body.String())
	}
	if got := loginRR.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}

	var loginResp TokenResponse
	if err := json.Unmarshal(loginRR.Body.Bytes(), &loginResp); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	if loginResp.Data.AccessToken == "" || loginResp.Data.RefreshToken == "" {
		t.Fatalf("expected both access and refresh tokens")
	}
	if loginResp.Data.User.ID != "u-cust1" {
		t.Fatalf("user.id = %q, want u-cust1", loginResp.Data.User.ID)
	}

	// Single-use refresh succeeds once.
	refreshRR := doJSON(h, http.MethodPost, "/v1/auth/refresh", "", map[string]string{
		"refresh_token": loginResp.Data.RefreshToken,
	})
	if refreshRR.Code != http.StatusOK {
		t.Fatalf("refresh got %d: %s", refreshRR.Code, refreshRR.Body.String())
	}

	// Reusing the rotated token must fail with 401.
	replayRR := doJSON(h, http.MethodPost, "/v1/auth/refresh", "", map[string]string{
		"refresh_token": loginResp.Data.RefreshToken,
	})
	if replayRR.Code != http.StatusUnauthorized {
		t.Fatalf("replay refresh got %d, want 401", replayRR.Code)
	}
}

func TestProtectedOrderRoutesRequireValidJWT(t *testing.T) {
	app := newTestApp(t)
	h := app.routes()

	payload := map[string]any{
		"area":  "Bole",
		"items": []orderItemRequest{{DishID: "d1", Quantity: 1}},
	}

	// Public routes stay accessible without credentials.
	if rr := doJSON(h, http.MethodGet, "/v1/dishes", "", nil); rr.Code != http.StatusOK {
		t.Fatalf("GET /v1/dishes without auth got %d, want 200", rr.Code)
	}

	// Missing, malformed, wrong-secret, and expired tokens must fail with 401.
	wrongMgr, _ := auth.NewManager("different-secret-at-least-16")
	wrongTok, _ := wrongMgr.NewAccessToken(user.User{ID: "u-cust1", Role: user.RoleCustomer})

	expiredClaims := jwt.MapClaims{
		"sub":  "u-cust1",
		"role": "customer",
		"iss":  auth.Issuer,
		"aud":  []string{auth.Audience},
		"iat":  time.Now().Add(-time.Hour).Unix(),
		"nbf":  time.Now().Add(-time.Hour).Unix(),
		"exp":  time.Now().Add(-time.Minute).Unix(),
	}
	expiredTok, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, expiredClaims).SignedString([]byte(testJWTSecret))

	for _, tc := range []struct {
		name  string
		token string
	}{
		{"missing", ""},
		{"garbage", "not-a-jwt"},
		{"wrong_secret", wrongTok},
		{"expired", expiredTok},
	} {
		rr := doJSON(h, http.MethodPost, "/v1/orders", tc.token, payload)
		if rr.Code != http.StatusUnauthorized {
			t.Errorf("%s: POST /v1/orders got %d, want 401", tc.name, rr.Code)
		}
		if !slices.Contains(rr.Header().Values("Vary"), "Authorization") {
			t.Errorf("%s: expected Vary: Authorization header, got %v", tc.name, rr.Header().Values("Vary"))
		}
	}

	// Log in and obtain a valid token.
	loginRR := doJSON(h, http.MethodPost, "/v1/auth/login", "", map[string]string{
		"phone":    "0911223344",
		"password": "almaz-pass-123",
	})
	var loginResp TokenResponse
	_ = json.Unmarshal(loginRR.Body.Bytes(), &loginResp)

	// Creating an order with valid token succeeds and records user_id from claims.
	createRR := doJSON(h, http.MethodPost, "/v1/orders", loginResp.Data.AccessToken, payload)
	if createRR.Code != http.StatusCreated {
		t.Fatalf("POST /v1/orders with token got %d: %s", createRR.Code, createRR.Body.String())
	}
	var created OrderResponse
	_ = json.Unmarshal(createRR.Body.Bytes(), &created)
	if created.Data.UserID != "u-cust1" {
		t.Fatalf("created order user_id = %q, want u-cust1", created.Data.UserID)
	}

	// PATCH requires auth too.
	unauthPatch := doJSON(h, http.MethodPatch, "/v1/orders/"+created.Data.ID, "", map[string]string{"status": "accepted"})
	if unauthPatch.Code != http.StatusUnauthorized {
		t.Fatalf("PATCH without auth got %d, want 401", unauthPatch.Code)
	}

	authPatch := doJSON(h, http.MethodPatch, "/v1/orders/"+created.Data.ID, loginResp.Data.AccessToken, map[string]string{"status": "cancelled"})
	if authPatch.Code != http.StatusOK {
		t.Fatalf("PATCH with auth got %d: %s", authPatch.Code, authPatch.Body.String())
	}
}
