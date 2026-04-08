package vihaya

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPayments_Verify(t *testing.T) {
	var gotBody map[string]interface{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/payments/verify" {
			t.Errorf("path = %s, want /api/v1/payments/verify", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		_, _ = w.Write([]byte(`{
          "verified": true,
          "status": "captured",
          "amount": 2500,
          "currency": "INR",
          "method": "card"
        }`))
	}))
	defer srv.Close()

	c, _ := NewClient("vh_test", WithBaseURL(srv.URL))
	resp, err := c.Payments.Verify(context.Background(), VerifyPaymentRequest{
		PaymentID: "pay_abc",
		OrderID:   "ord_xyz",
		Signature: "sig_123",
		Amount:    2500,
	})
	if err != nil {
		t.Fatalf("verify: %v", err)
	}

	if !resp.Verified || resp.Status != "captured" || resp.Amount != 2500 {
		t.Errorf("unexpected response: %+v", resp)
	}
	if gotBody["paymentId"] != "pay_abc" || gotBody["orderId"] != "ord_xyz" || gotBody["signature"] != "sig_123" {
		t.Errorf("wire payload mismatch: %+v", gotBody)
	}
}

func TestPayments_Verify_RequiresAllFields(t *testing.T) {
	c, _ := NewClient("vh_test")

	cases := []VerifyPaymentRequest{
		{OrderID: "ord_1", Signature: "sig_1"},   // no paymentID
		{PaymentID: "pay_1", Signature: "sig_1"}, // no orderID
		{PaymentID: "pay_1", OrderID: "ord_1"},   // no signature
		{},                                       // empty
	}

	for i, req := range cases {
		_, err := c.Payments.Verify(context.Background(), req)
		if err == nil {
			t.Errorf("case %d: expected error for missing fields, got nil", i)
		}
	}
}
