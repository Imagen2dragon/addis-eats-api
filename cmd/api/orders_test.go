package main

import (
	"encoding/json"
	"testing"
)

func TestOrderContract(t *testing.T) {
	app := newTestApp(t)
	h := app.routes()
	token := loginAs(t, h, "0911223344", "almaz-pass-123")
	const path = "/v1/orders"
	for _, tc := range []struct {
		items []orderItemRequest
		code  int
	}{
		{nil, 422},
		{[]orderItemRequest{{"d2", 0}}, 422},
		{[]orderItemRequest{{"d2", 51}}, 422},
		{[]orderItemRequest{{"missing", 1}}, 422},
		{[]orderItemRequest{{"d2", 1}, {" d2 ", 2}}, 422},
	} {
		rr := doJSON(h, "POST", path, token, map[string]any{"area": "Bole", "items": tc.items})
		if rr.Code != tc.code {
			t.Fatalf("%v gave %d: %s", tc.items, rr.Code, rr.Body.String())
		}
	}
	body := map[string]any{"area": "Bole", "items": []orderItemRequest{{"d2", 2}}}
	for _, field := range []string{"phone", "total_santim", "dish_ids"} {
		body[field] = nil
		if rr := doJSON(h, "POST", path, token, body); rr.Code != 400 {
			t.Fatalf("%s gave %d", field, rr.Code)
		}
		delete(body, field)
	}
	rr := doJSON(h, "POST", path, token, body)
	var response OrderResponse
	if rr.Code != 201 || json.Unmarshal(rr.Body.Bytes(), &response) != nil {
		t.Fatal(rr.Code, rr.Body.String())
	}
	o := response.Data
	location := rr.Header().Get("Location")
	if o.ID == "" || location != path+"/"+o.ID || len(o.Items) != 1 || o.Items[0].Quantity != 2 || o.Items[0].UnitSantim != 12000 || o.SubtotalSantim != 24000 || o.ServiceFeeSantim != 1200 || o.DeliveryFeeSantim != 3000 || o.TotalSantimValue != 28200 {
		t.Fatalf("unexpected receipt %+v at %s", o, location)
	}
	dish, err := app.dishes.ByID("d2")
	if err != nil {
		t.Fatal(err)
	}
	dish.PriceSantim = 15000
	if err := app.dishes.Update(&dish); err != nil {
		t.Fatal(err)
	}
	stored, err := app.orders.ByID(o.ID)
	customer, userErr := app.users.ByID("u-cust1")
	if err != nil || userErr != nil || stored.Phone != customer.Phone || stored.UserID != customer.ID || stored.Items[0].UnitSantim != 12000 {
		t.Fatalf("bad stored order %v %v", err, userErr)
	}
	for _, want := range []int{200, 422} {
		result := doJSON(h, "PATCH", location, token, map[string]string{"status": "cancelled"})
		if result.Code != want {
			t.Fatalf("cancel got %d, want %d", result.Code, want)
		}
	}
}
