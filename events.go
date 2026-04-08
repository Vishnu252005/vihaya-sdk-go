package vihaya

import (
	"context"
	"encoding/json"
)

// EventsService exposes the /v1/events endpoints.
type EventsService struct {
	client *Client
}

// listEventsResponse is the shape the server returns for GET /v1/events:
// {"success": true, "data": [...], "count": N}.
type listEventsResponse struct {
	Success bool    `json:"success"`
	Data    []Event `json:"data"`
	Count   int     `json:"count"`
}

// getEventResponse wraps a single event in the same envelope used for lists.
type getEventResponse struct {
	Success bool   `json:"success"`
	Data    Event  `json:"data"`
	Error   string `json:"error,omitempty"`
}

// List returns all events on the authenticated account.
//
//	events, err := client.Events.List(ctx)
//	if err != nil {
//	    return err
//	}
//	for _, ev := range events {
//	    fmt.Println(ev.Title)
//	}
func (s *EventsService) List(ctx context.Context) ([]Event, error) {
	var out listEventsResponse
	if err := s.client.do(ctx, "GET", "/api/v1/events", nil, &out); err != nil {
		return nil, err
	}
	return out.Data, nil
}

// Get returns full metadata for one event by ID, including custom fields,
// pricing tiers, agenda, speakers, sponsors, FAQs, and sub-events for
// mega events.
func (s *EventsService) Get(ctx context.Context, eventID string) (*Event, error) {
	var out getEventResponse
	if err := s.client.do(ctx, "GET", "/api/v1/events/"+eventID, nil, &out); err != nil {
		return nil, err
	}
	return &out.Data, nil
}

// Register submits a new registration for the given event.
//
// For free events, the response's RegistrationID identifies the new
// registration. For paid events, OrderID is populated and the caller
// should launch a Razorpay checkout flow using that order ID, then call
// [PaymentsService.Verify] once payment completes.
func (s *EventsService) Register(
	ctx context.Context,
	eventID string,
	data RegisterData,
) (*RegisterResponse, error) {
	var rawBody json.RawMessage
	if err := s.client.do(ctx, "POST", "/api/v1/events/"+eventID+"/register", data, &rawBody); err != nil {
		return nil, err
	}

	var resp RegisterResponse
	if err := json.Unmarshal(rawBody, &resp); err != nil {
		return nil, &Error{Message: "decode register response: " + err.Error(), Body: rawBody}
	}

	// Also preserve the raw decoded body so callers can read forward-compatible
	// fields without waiting for an SDK release.
	var raw map[string]interface{}
	_ = json.Unmarshal(rawBody, &raw)
	resp.Raw = raw

	return &resp, nil
}
