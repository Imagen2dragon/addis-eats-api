package main

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/Imagen2dragon/addis-eats-api/internal/auth"
	"github.com/Imagen2dragon/addis-eats-api/internal/menu"
	"github.com/Imagen2dragon/addis-eats-api/internal/order"
	"github.com/Imagen2dragon/addis-eats-api/internal/user"
)

func loginAs(t *testing.T, h http.Handler, phone, password string) string {
	t.Helper()
	rr := doJSON(h, http.MethodPost, "/v1/auth/login", "", map[string]string{
		"phone":    phone,
		"password": password,
	})
	if rr.Code != http.StatusOK {
		t.Fatalf("login(%s) got %d: %s", phone, rr.Code, rr.Body.String())
	}
	var resp TokenResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	return resp.Data.AccessToken
}

func TestPolicyPredicates(t *testing.T) {
	cust1 := auth.Claims{Sub: "u-cust1", Role: user.RoleCustomer}
	cust2 := auth.Claims{Sub: "u-cust2", Role: user.RoleCustomer}
	cour1 := auth.Claims{Sub: "u-cour1", Role: user.RoleCourier}
	cour2 := auth.Claims{Sub: "u-cour2", Role: user.RoleCourier}
	rest1 := auth.Claims{Sub: "u-rest1", Role: user.RoleRestaurant}
	rest2 := auth.Claims{Sub: "u-rest2", Role: user.RoleRestaurant}

	o := order.Order{
		ID:           "o-test",
		UserID:       "u-cust1",
		CourierID:    "u-cour1",
		Status:       order.Placed,
		RestaurantID: "u-rest1",
	}

	if !canViewOrder(cust1, o) || canViewOrder(cust2, o) {
		t.Errorf("customer view policy failed")
	}
	if !canViewOrder(cour1, o) || canViewOrder(cour2, o) {
		t.Errorf("courier view policy failed")
	}
	if !canViewOrder(rest1, o) || canViewOrder(rest2, o) {
		t.Errorf("restaurant view policy failed")
	}

	if !canModifyOrder(cust1, o, order.Cancelled) || canModifyOrder(cust1, o, order.Accepted) {
		t.Errorf("customer cancel/modify policy failed")
	}
	if !canModifyOrder(rest1, o, order.Accepted) || canModifyOrder(rest1, o, order.Delivered) {
		t.Errorf("restaurant modify policy failed")
	}
	if !canModifyOrder(cour1, o, order.OnTheWay) || canModifyOrder(cour1, o, order.Cancelled) {
		t.Errorf("courier modify policy failed")
	}

	d := menu.Dish{ID: "d1", RestaurantID: "u-rest1"}
	if !canModifyDish(rest1, d) || canModifyDish(rest2, d) || canModifyDish(cust1, d) {
		t.Errorf("dish ownership policy failed")
	}
}

func TestPermissionMatrixAndBOLADefense(t *testing.T) {
	app := newTestApp(t)
	h := app.routes()

	cust1Tok := loginAs(t, h, "0911223344", "almaz-pass-123")
	cust2Tok := loginAs(t, h, "0944556677", "abebe-pass-123")
	cour1Tok := loginAs(t, h, "0922334455", "dawit-pass-123")
	cour2Tok := loginAs(t, h, "0966778899", "samuel-pass-123")
	rest1Tok := loginAs(t, h, "0933445566", "kategna-pass-123")
	rest2Tok := loginAs(t, h, "0955667788", "yod-pass-123")

	// 1. Only restaurants may POST/PATCH dishes (customer/courier get 403).
	dishBody := map[string]any{"name": "Chechebsa", "price_santim": 11500, "is_fasting": false}
	for _, tc := range []struct {
		name string
		tok  string
	}{
		{"customer", cust1Tok},
		{"courier", cour1Tok},
	} {
		rr := doJSON(h, http.MethodPost, "/v1/dishes", tc.tok, dishBody)
		if rr.Code != http.StatusForbidden {
			t.Errorf("%s POST /v1/dishes got %d, want 403", tc.name, rr.Code)
		}
	}

	createDishRR := doJSON(h, http.MethodPost, "/v1/dishes", rest2Tok, dishBody)
	if createDishRR.Code != http.StatusCreated {
		t.Fatalf("rest2 POST /v1/dishes got %d: %s", createDishRR.Code, createDishRR.Body.String())
	}
	var createdDish DishResponse
	_ = json.Unmarshal(createDishRR.Body.Bytes(), &createdDish)

	// Other restaurant gets 404 (not 403) when patching someone else's dish.
	otherRestPatch := doJSON(h, http.MethodPatch, "/v1/dishes/"+createdDish.Data.ID, rest1Tok, map[string]any{"price_santim": 12000})
	if otherRestPatch.Code != http.StatusNotFound {
		t.Fatalf("rest1 PATCH rest2 dish got %d, want 404", otherRestPatch.Code)
	}

	// Owner restaurant patches own dish -> 200.
	ownRestPatch := doJSON(h, http.MethodPatch, "/v1/dishes/"+createdDish.Data.ID, rest2Tok, map[string]any{"price_santim": 12000})
	if ownRestPatch.Code != http.StatusOK {
		t.Fatalf("rest2 PATCH own dish got %d: %s", ownRestPatch.Code, ownRestPatch.Body.String())
	}

	// 2. Only customers may place orders (restaurant/courier get 403).
	for _, tc := range []struct {
		name string
		tok  string
	}{
		{"restaurant", rest1Tok},
		{"courier", cour1Tok},
	} {
		rr := doJSON(h, http.MethodPost, "/v1/orders", tc.tok, map[string]any{"area": "Bole", "items": []orderItemRequest{{DishID: "d1", Quantity: 1}}})
		if rr.Code != http.StatusForbidden {
			t.Errorf("%s POST /v1/orders got %d, want 403", tc.name, rr.Code)
		}
	}

	// Place order for cust1 (dish d1 owned by u-rest1) and order for cust2 (dish from u-rest2).
	o1RR := doJSON(h, http.MethodPost, "/v1/orders", cust1Tok, map[string]any{"area": "Bole", "items": []orderItemRequest{{DishID: "d1", Quantity: 1}}})
	o2RR := doJSON(h, http.MethodPost, "/v1/orders", cust2Tok, map[string]any{"area": "Kazanchis", "items": []orderItemRequest{{DishID: createdDish.Data.ID, Quantity: 1}}})
	var o1, o2 OrderResponse
	_ = json.Unmarshal(o1RR.Body.Bytes(), &o1)
	_ = json.Unmarshal(o2RR.Body.Bytes(), &o2)

	// 3. GET /v1/orders returns strictly scoped lists per actor.
	listCust1 := doJSON(h, http.MethodGet, "/v1/orders", cust1Tok, nil)
	var listResp OrderListResponse
	_ = json.Unmarshal(listCust1.Body.Bytes(), &listResp)
	if len(listResp.Data) != 1 || listResp.Data[0].ID != o1.Data.ID {
		t.Fatalf("cust1 scoped GET /v1/orders = %+v, want only %s", listResp.Data, o1.Data.ID)
	}

	// 4. BOLA on GET /v1/orders/{id}: cust2 gets identical 404 as missing order.
	missingRR := doJSON(h, http.MethodGet, "/v1/orders/o-00000000", cust2Tok, nil)
	bolaRR := doJSON(h, http.MethodGet, "/v1/orders/"+o1.Data.ID, cust2Tok, nil)
	if missingRR.Code != http.StatusNotFound || bolaRR.Code != http.StatusNotFound {
		t.Fatalf("missing=%d, bola=%d, want 404 for both", missingRR.Code, bolaRR.Code)
	}
	if missingRR.Body.String() != bolaRR.Body.String() {
		t.Fatalf("BOLA response reveals existence:\nmissing: %s\nbola:    %s", missingRR.Body.String(), bolaRR.Body.String())
	}

	// Unrelated restaurant2 and unassigned courier1 cannot view or modify o1 (404).
	if rr := doJSON(h, http.MethodGet, "/v1/orders/"+o1.Data.ID, rest2Tok, nil); rr.Code != http.StatusNotFound {
		t.Errorf("rest2 viewing rest1 order got %d, want 404", rr.Code)
	}
	if rr := doJSON(h, http.MethodPatch, "/v1/orders/"+o1.Data.ID, rest2Tok, map[string]string{"status": "accepted"}); rr.Code != http.StatusNotFound {
		t.Errorf("rest2 patching rest1 order got %d, want 404", rr.Code)
	}

	// Cust1 cannot accept or deliver their own order (403).
	if rr := doJSON(h, http.MethodPatch, "/v1/orders/"+o1.Data.ID, cust1Tok, map[string]string{"status": "delivered"}); rr.Code != http.StatusForbidden {
		t.Errorf("cust1 marking own order delivered got %d, want 403", rr.Code)
	}

	// Rest1 accepts o1 and assigns courier u-cour1.
	acceptRR := doJSON(h, http.MethodPatch, "/v1/orders/"+o1.Data.ID, rest1Tok, map[string]string{
		"status":     "accepted",
		"courier_id": "u-cour1",
	})
	if acceptRR.Code != http.StatusOK {
		t.Fatalf("rest1 accept got %d: %s", acceptRR.Code, acceptRR.Body.String())
	}

	// Cust1 trying to cancel after order is Accepted gets 422.
	if rr := doJSON(h, http.MethodPatch, "/v1/orders/"+o1.Data.ID, cust1Tok, map[string]string{"status": "cancelled"}); rr.Code != http.StatusUnprocessableEntity {
		t.Errorf("cust1 cancelling Accepted order got %d, want 422", rr.Code)
	}

	// Courier2 (not assigned) gets 404; assigned Courier1 walks Accepted -> Cooking -> OnTheWay -> Delivered.
	if rr := doJSON(h, http.MethodPatch, "/v1/orders/"+o1.Data.ID, cour2Tok, map[string]string{"status": "cooking"}); rr.Code != http.StatusNotFound {
		t.Errorf("unassigned courier2 got %d, want 404", rr.Code)
	}

	for _, step := range []string{"cooking", "on_the_way", "delivered"} {
		rr := doJSON(h, http.MethodPatch, "/v1/orders/"+o1.Data.ID, cour1Tok, map[string]string{"status": step})
		if rr.Code != http.StatusOK {
			t.Fatalf("courier1 transition to %s got %d: %s", step, rr.Code, rr.Body.String())
		}
	}

	// Courier1 sees the delivered order in GET /v1/orders?status=delivered.
	courList := doJSON(h, http.MethodGet, "/v1/orders?status=delivered", cour1Tok, nil)
	var courResp OrderListResponse
	_ = json.Unmarshal(courList.Body.Bytes(), &courResp)
	if len(courResp.Data) != 1 || courResp.Data[0].ID != o1.Data.ID {
		t.Fatalf("courier1 listOrders got %+v", courResp.Data)
	}
}
