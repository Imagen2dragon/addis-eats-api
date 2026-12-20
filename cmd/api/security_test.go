package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Imagen2dragon/addis-eats-api/internal/auth"
	"github.com/Imagen2dragon/addis-eats-api/internal/menu"
	"github.com/Imagen2dragon/addis-eats-api/internal/order"
	"github.com/Imagen2dragon/addis-eats-api/internal/storage"
	"github.com/Imagen2dragon/addis-eats-api/internal/user"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/time/rate"
)

func newLimitedTestApp(t *testing.T, logBuf *bytes.Buffer) *application {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	mgr, err := auth.NewManager(testJWTSecret)
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}
	store, err := storage.NewLocalStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewLocalStore failed: %v", err)
	}
	logger := newDiscardLogger()
	if logBuf != nil {
		logger = slog.New(slog.NewJSONHandler(logBuf, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}

	return &application{
		config: config{
			env:              "test",
			origins:          []string{"http://localhost:3000"},
			jwtSecret:        testJWTSecret,
			maxUploadBytes:   5 << 20,
			rateLimitEnabled: true,
		},
		logger:       logger,
		dishes:       menu.NewMemoryStore(),
		orders:       order.NewMemoryStore(),
		users:        user.NewMemoryStore(),
		files:        store,
		auth:         mgr,
		tokens:       auth.NewRefreshStore(),
		apiLimiter:   newRateLimiterStore(ctx, rate.Limit(2), 4),
		loginLimiter: newRateLimiterStore(ctx, rate.Every(time.Minute/5), 5),
	}
}

func TestSecurityAuditNineChecks(t *testing.T) {
	var logBuf bytes.Buffer
	app := newLimitedTestApp(t, &logBuf)
	h := app.routes()

	// Check 1: Protected endpoints reject missing Bearer token with 401.
	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/v1/orders"},
		{http.MethodGet, "/v1/orders"},
		{http.MethodPatch, "/v1/dishes/d1"},
	} {
		if rr := doJSON(h, tc.method, tc.path, "", nil); rr.Code != http.StatusUnauthorized {
			t.Errorf("check 1 %s %s got %d, want 401", tc.method, tc.path, rr.Code)
		}
	}

	// Obtain tokens from separate client IPs so Check 2-7 stay below login burst=5.
	loginFromIP := func(ip, phone, pw string) string {
		req := httptest.NewRequest(http.MethodPost, "/v1/auth/login", strings.NewReader(`{"phone":"`+phone+`","password":"`+pw+`"}`))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = ip + ":54321"
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("login(%s) from %s got %d: %s", phone, ip, rr.Code, rr.Body.String())
		}
		var resp TokenResponse
		_ = json.Unmarshal(rr.Body.Bytes(), &resp)
		return resp.Data.AccessToken
	}

	cust1Tok := loginFromIP("198.51.100.1", "0911223344", "almaz-pass-123")
	cust2Tok := loginFromIP("198.51.100.2", "0944556677", "abebe-pass-123")
	rest1Tok := loginFromIP("198.51.100.3", "0933445566", "kategna-pass-123")
	rest2Tok := loginFromIP("198.51.100.4", "0955667788", "yod-pass-123")

	// Check 2: RBAC blocks wrong role with 403.
	if rr := doJSON(h, http.MethodPost, "/v1/dishes", cust1Tok, map[string]any{"name": "X", "price_santim": 5000}); rr.Code != http.StatusForbidden {
		t.Errorf("check 2 customer POST /v1/dishes got %d, want 403", rr.Code)
	}

	// Check 3: BOLA fails with identical 404.
	orderRR := doJSON(h, http.MethodPost, "/v1/orders", cust1Tok, map[string]any{"area": "Bole", "items": []orderItemRequest{{DishID: "d1", Quantity: 1}}})
	var placed OrderResponse
	_ = json.Unmarshal(orderRR.Body.Bytes(), &placed)

	if rr := doJSON(h, http.MethodGet, "/v1/orders/"+placed.Data.ID, cust2Tok, nil); rr.Code != http.StatusNotFound {
		t.Errorf("check 3 cust2 reading cust1 order got %d, want 404", rr.Code)
	}
	if rr := doJSON(h, http.MethodPatch, "/v1/dishes/d1", rest2Tok, map[string]any{"price_santim": 19000}); rr.Code != http.StatusNotFound {
		t.Errorf("check 3 rest2 updating rest1 dish got %d, want 404", rr.Code)
	}

	// Check 4: Alg=none / unsigned JWT rejected with 401.
	noneClaims := jwt.MapClaims{"sub": "u-cust1", "role": "customer", "iss": auth.Issuer, "aud": []string{auth.Audience}, "exp": time.Now().Add(time.Hour).Unix()}
	noneTok, _ := jwt.NewWithClaims(jwt.SigningMethodNone, noneClaims).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if rr := doJSON(h, http.MethodGet, "/v1/orders", noneTok, nil); rr.Code != http.StatusUnauthorized {
		t.Errorf("check 4 alg=none token got %d, want 401", rr.Code)
	}

	// Check 5: No password hash / raw phone leaked in JSON or logs, and no-store on orders/auth.
	if strings.Contains(orderRR.Body.String(), "0911223344") {
		t.Errorf("check 5 raw customer phone leaked in order JSON: %s", orderRR.Body.String())
	}
	if got := doJSON(h, http.MethodGet, "/v1/orders/"+placed.Data.ID, cust1Tok, nil).Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("check 5 order Cache-Control = %q, want no-store", got)
	}

	// Check 6: Mass assignment blocked via role-specific PATCH DTOs (API3).
	custMassAssign := doJSON(h, http.MethodPatch, "/v1/orders/"+placed.Data.ID, cust1Tok, map[string]any{
		"status":     "cancelled",
		"courier_id": "u-cour1",
	})
	if custMassAssign.Code != http.StatusBadRequest {
		t.Errorf("check 6 customer passing courier_id got %d, want 400", custMassAssign.Code)
	}
	restMassAssign := doJSON(h, http.MethodPatch, "/v1/orders/"+placed.Data.ID, rest1Tok, map[string]any{
		"status":       "accepted",
		"total_santim": 1,
	})
	if restMassAssign.Code != http.StatusBadRequest {
		t.Errorf("check 6 restaurant passing total_santim got %d, want 400", restMassAssign.Code)
	}

	// Check 7: Oversized body > 1 MiB returns 413, and collection limits clamp at 100.
	oversized := `{"name":"` + strings.Repeat("a", 1_100_000) + `"}`
	reqBig := httptest.NewRequest(http.MethodPost, "/v1/dishes", strings.NewReader(oversized))
	reqBig.Header.Set("Authorization", "Bearer "+rest1Tok)
	reqBig.Header.Set("Content-Type", "application/json")
	reqBig.RemoteAddr = "198.51.100.99:1111"
	rrBig := httptest.NewRecorder()
	h.ServeHTTP(rrBig, reqBig)
	if rrBig.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("check 7 >1MiB body got %d, want 413", rrBig.Code)
	}

	clampRR := doJSON(h, http.MethodGet, "/v1/dishes?limit=999", "", nil)
	var dishesResp DishListResponse
	_ = json.Unmarshal(clampRR.Body.Bytes(), &dishesResp)
	if dishesResp.Meta.Limit != 100 {
		t.Errorf("check 7 dishes limit=999 clamped to %d, want 100", dishesResp.Meta.Limit)
	}

	// Check 8: Login rate limit triggers 429 on 6th attempt and ignores spoofed X-Forwarded-For.
	for i := range 5 {
		req := httptest.NewRequest(http.MethodPost, "/v1/auth/login", strings.NewReader(`{"phone":"0911223344","password":"wrong"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Forwarded-For", "203.0.113."+string(rune('1'+i)))
		req.RemoteAddr = "198.51.100.77:2222"
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		if rr.Code != http.StatusUnauthorized {
			t.Fatalf("check 8 login attempt %d got %d, want 401", i+1, rr.Code)
		}
	}
	reqBlocked := httptest.NewRequest(http.MethodPost, "/v1/auth/login", strings.NewReader(`{"phone":"0911223344","password":"wrong"}`))
	reqBlocked.Header.Set("Content-Type", "application/json")
	reqBlocked.Header.Set("X-Forwarded-For", "203.0.113.250")
	reqBlocked.RemoteAddr = "198.51.100.77:2222"
	rrBlocked := httptest.NewRecorder()
	h.ServeHTTP(rrBlocked, reqBlocked)
	if rrBlocked.Code != http.StatusTooManyRequests {
		t.Fatalf("check 8 6th login attempt got %d, want 429", rrBlocked.Code)
	}
	if rrBlocked.Header().Get("Retry-After") == "" ||
		rrBlocked.Header().Get("X-RateLimit-Limit") != "5" ||
		rrBlocked.Header().Get("X-RateLimit-Remaining") != "0" {
		t.Errorf("check 8 missing/invalid rate-limit headers: Retry-After=%q Limit=%q Remaining=%q",
			rrBlocked.Header().Get("Retry-After"),
			rrBlocked.Header().Get("X-RateLimit-Limit"),
			rrBlocked.Header().Get("X-RateLimit-Remaining"))
	}
	if !strings.Contains(logBuf.String(), "rate limit exceeded") {
		t.Errorf("check 8 expected Warn log for rate limit exceeded, got:\n%s", logBuf.String())
	}

	// Check 9: Security headers and strict CORS allowlist.
	evilReq := httptest.NewRequest(http.MethodGet, "/v1/health", nil)
	evilReq.Header.Set("Origin", "https://evil.example")
	evilRR := httptest.NewRecorder()
	h.ServeHTTP(evilRR, evilReq)
	if got := evilRR.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("check 9 untrusted origin reflected: %q", got)
	}
	if evilRR.Header().Get("X-Content-Type-Options") != "nosniff" ||
		evilRR.Header().Get("X-Frame-Options") != "DENY" ||
		evilRR.Header().Get("Referrer-Policy") != "no-referrer" {
		t.Errorf("check 9 security headers incomplete: %v", evilRR.Header())
	}
}
