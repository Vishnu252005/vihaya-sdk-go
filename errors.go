package vihaya

import "fmt"

// Error represents a failed Vihaya API response. It is returned by every
// method on [Client] when the server returns a non-2xx status or the
// response body cannot be parsed.
//
// Use errors.As to unwrap and inspect the status:
//
//	var apiErr *vihaya.Error
//	if errors.As(err, &apiErr) {
//	    if apiErr.Status == 404 {
//	        // handle not-found
//	    }
//	}
type Error struct {
	// Message is a human-readable description of the failure, extracted
	// from the response body when possible.
	Message string

	// Status is the HTTP status code, or 0 for transport-level failures
	// (DNS, connection refused, timeouts, etc.).
	Status int

	// Body is the raw response body as bytes, useful when the server
	// returned a non-JSON error payload.
	Body []byte
}

// Error implements the built-in error interface.
func (e *Error) Error() string {
	if e.Status == 0 {
		return fmt.Sprintf("vihaya: %s", e.Message)
	}
	return fmt.Sprintf("vihaya: %s (status %d)", e.Message, e.Status)
}
