package vihaya

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const sampleEventsListBody = `{
  "success": true,
  "data": [
    {
      "id": "evt_1",
      "title": "Demo Day",
      "description": "A demo",
      "date": "2026-05-01T10:00:00Z",
      "location": "Bangalore",
      "price": 0,
      "isFree": true,
      "creatorId": "usr_1"
    },
    {
      "id": "evt_2",
      "title": "Launch Night",
      "description": "Product launch",
      "date": "2026-05-15T19:00:00Z",
      "location": "Mumbai",
      "price": 1500,
      "isFree": false,
      "creatorId": "usr_1",
      "eventMode": "In-Person",
      "timezone": "Asia/Kolkata"
    }
  ],
  "count": 2
}`

func TestEvents_List(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/events" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodGet {
			t.Errorf("unexpected method: %s", r.Method)
		}
		_, _ = w.Write([]byte(sampleEventsListBody))
	}))
	defer srv.Close()

	c, _ := NewClient("vh_test", WithBaseURL(srv.URL))
	events, err := c.Events.List(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	if len(events) != 2 {
		t.Fatalf("got %d events, want 2", len(events))
	}
	if events[0].ID != "evt_1" || events[0].Title != "Demo Day" || !events[0].IsFree {
		t.Errorf("first event mismatch: %+v", events[0])
	}
	if events[1].EventMode != "In-Person" || events[1].Timezone != "Asia/Kolkata" {
		t.Errorf("second event missing expected fields: %+v", events[1])
	}
}

func TestEvents_Get_WithNestedModels(t *testing.T) {
	body := `{
  "success": true,
  "data": {
    "id": "evt_1",
    "title": "Sharma Wedding",
    "description": "A wedding",
    "date": "2026-04-12T17:00:00Z",
    "location": "Bangalore Palace",
    "price": 0,
    "isFree": true,
    "creatorId": "usr_1",
    "specialPrices": [
      {"name": "VIP", "amount": 5000},
      {"name": "Regular", "amount": 2500, "earlyBirdAmount": 2000}
    ],
    "speakerList": [
      {"id": "spk_1", "name": "Anjali", "role": "CEO", "bio": "Founder"}
    ],
    "customFields": [
      {"name": "T-Shirt", "type": "dropdown", "required": true, "options": ["S","M","L"]}
    ]
  }
}`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/v1/events/evt_1") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	c, _ := NewClient("vh_test", WithBaseURL(srv.URL))
	event, err := c.Events.Get(context.Background(), "evt_1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if event.Title != "Sharma Wedding" {
		t.Errorf("title mismatch: %s", event.Title)
	}
	if len(event.SpecialPrices) != 2 {
		t.Fatalf("got %d special prices, want 2", len(event.SpecialPrices))
	}
	if event.SpecialPrices[1].EarlyBirdAmount == nil || *event.SpecialPrices[1].EarlyBirdAmount != 2000 {
		t.Errorf("expected earlyBirdAmount=2000")
	}
	if len(event.SpeakerList) != 1 || event.SpeakerList[0].Name != "Anjali" {
		t.Errorf("speaker list mismatch: %+v", event.SpeakerList)
	}
	if len(event.CustomFields) != 1 || event.CustomFields[0].Type != "dropdown" {
		t.Errorf("custom fields mismatch: %+v", event.CustomFields)
	}
}

func TestEvents_Register_FreeEvent(t *testing.T) {
	var gotBody map[string]interface{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		_, _ = w.Write([]byte(`{"success":true,"isPaid":false,"registrationId":"reg_abc"}`))
	}))
	defer srv.Close()

	c, _ := NewClient("vh_test", WithBaseURL(srv.URL))
	resp, err := c.Events.Register(context.Background(), "evt_1", RegisterData{
		Name:         "Test User",
		Email:        "test@example.com",
		Phone:        "+919820012345",
		CustomFields: map[string]interface{}{"T-Shirt Size": "L"},
	})
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	if !resp.Success || resp.IsPaid || resp.RegistrationID != "reg_abc" {
		t.Errorf("unexpected response: %+v", resp)
	}
	if gotBody["name"] != "Test User" {
		t.Errorf("body name mismatch: %v", gotBody["name"])
	}
	cf, ok := gotBody["customFields"].(map[string]interface{})
	if !ok || cf["T-Shirt Size"] != "L" {
		t.Errorf("customFields not sent correctly: %v", gotBody["customFields"])
	}
}

func TestEvents_Register_PaidEvent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"isPaid":true,"orderId":"ord_xyz","amount":2500}`))
	}))
	defer srv.Close()

	c, _ := NewClient("vh_test", WithBaseURL(srv.URL))
	resp, err := c.Events.Register(context.Background(), "evt_1", RegisterData{
		Name:  "Foo",
		Email: "foo@bar.com",
		Phone: "+919999999999",
	})
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	if !resp.IsPaid || resp.OrderID != "ord_xyz" {
		t.Errorf("unexpected response: %+v", resp)
	}
	// Raw should preserve the server's "amount" field (not a typed SDK field).
	if resp.Raw["amount"] != float64(2500) {
		t.Errorf("raw amount not preserved: %v", resp.Raw["amount"])
	}
}
