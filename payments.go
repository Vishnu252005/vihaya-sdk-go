package vihaya

import (
	"context"
	"encoding/json"
	"errors"
)

// PaymentsService exposes the /v1/payments endpoints.
type PaymentsService struct {
	client *Client
}

// Verify performs server-side verification of a Razorpay payment signature.
//
// Call this from a trusted backend after the frontend Razorpay checkout
// succeeds — never from an untrusted client, since verification requires
// your API key. The request must include PaymentID, OrderID, and
// Signature; Amount is optional but recommended for auditing.
//
//	resp, err := client.Payments.Verify(ctx, vihaya.VerifyPaymentRequest{
//	    PaymentID: "pay_O8K2...",
//	    OrderID:   "order_N3h4...",
//	    Signature: razorpaySignature,
//	    Amount:    2500,
//	})
func (s *PaymentsService) Verify(
	ctx context.Context,
	req VerifyPaymentRequest,
) (*VerifyPaymentResponse, error) {
	if req.PaymentID == "" || req.OrderID == "" || req.Signature == "" {
		return nil, errors.New("vihaya: PaymentID, OrderID, and Signature are required")
	}

	var rawBody json.RawMessage
	if err := s.client.do(ctx, "POST", "/api/v1/payments/verify", req, &rawBody); err != nil {
		return nil, err
	}

	var resp VerifyPaymentResponse
	if err := json.Unmarshal(rawBody, &resp); err != nil {
		return nil, &Error{Message: "decode verify response: " + err.Error(), Body: rawBody}
	}

	var raw map[string]interface{}
	_ = json.Unmarshal(rawBody, &raw)
	resp.Raw = raw

	return &resp, nil
}
