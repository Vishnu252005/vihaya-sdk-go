# Vihaya Events — Go SDK

[![Go Reference](https://pkg.go.dev/badge/github.com/Vishnu252005/vihaya-sdk-go.svg)](https://pkg.go.dev/github.com/Vishnu252005/vihaya-sdk-go)
[![Go Report Card](https://goreportcard.com/badge/github.com/Vishnu252005/vihaya-sdk-go)](https://goreportcard.com/report/github.com/Vishnu252005/vihaya-sdk-go)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

The official Go SDK for the [Vihaya Events](https://vihaya.app) platform.
**Zero dependencies** — built entirely on the Go standard library. Feature
parity with the JavaScript, Flutter, and Python SDKs.

## Install

```bash
go get github.com/Vishnu252005/vihaya-sdk-go
```

Requires Go 1.21 or later.

## Quick start

```go
package main

import (
    "context"
    "fmt"
    "log"

    vihaya "github.com/Vishnu252005/vihaya-sdk-go"
)

func main() {
    client, err := vihaya.NewClient("vh_live_...")
    if err != nil {
        log.Fatal(err)
    }

    events, err := client.Events.List(context.Background())
    if err != nil {
        log.Fatal(err)
    }

    for _, event := range events {
        fmt.Printf("%s — %s\n", event.Title, event.Location)
    }
}
```

Get your API key from the [developer dashboard](https://events.vihaya.app/profile/developer).

## Configuration

```go
client, err := vihaya.NewClient("vh_live_...",
    vihaya.WithBaseURL("https://staging.vihaya.app"),
    vihaya.WithHeader("X-Trace-Id", "abc123"),
    vihaya.WithHTTPClient(&http.Client{Timeout: 10 * time.Second}),
)
```

## Fetch a full event

`Events.Get` returns the complete `Event` struct — speakers, agenda, sponsors,
FAQs, pricing tiers, custom fields, and `SubEvents` for mega events.

```go
event, err := client.Events.Get(ctx, "evt_8x42j9")
if err != nil {
    return err
}

fmt.Println("Title:", event.Title)
fmt.Println("Mode:", event.EventMode, "Timezone:", event.Timezone)

for _, speaker := range event.SpeakerList {
    fmt.Printf("- %s (%s)\n", speaker.Name, speaker.Role)
}

for _, item := range event.AgendaList {
    fmt.Printf("[%s] %s\n", item.Time, item.Title)
}
```

### Mega events

```go
if event.EventType == "megaEvent" {
    for _, sub := range event.SubEvents {
        price := "Free"
        if !sub.IsFree {
            price = fmt.Sprintf("₹%.0f", sub.Price)
        }
        fmt.Printf("- %s (%s)\n", sub.Title, price)
    }
}
```

## Register an attendee

```go
resp, err := client.Events.Register(ctx, "evt_8x42j9", vihaya.RegisterData{
    Name:  "Anjali Mehta",
    Email: "anjali@example.com",
    Phone: "+919820012345",
    CustomFields: map[string]interface{}{
        "T-Shirt Size": "L",
        "College":      "Vihaya Institute",
    },
})
if err != nil {
    return err
}

if resp.IsPaid {
    // Launch Razorpay checkout on the frontend with resp.OrderID,
    // then verify server-side:
    _, err := client.Payments.Verify(ctx, vihaya.VerifyPaymentRequest{
        PaymentID: razorpayPaymentID,
        OrderID:   resp.OrderID,
        Signature: razorpaySignature,
    })
    if err != nil {
        return err
    }
} else {
    fmt.Println("Registered. ID:", resp.RegistrationID)
}
```

## Error handling

All API failures return `*vihaya.Error` which carries the HTTP status and
raw response body. Use `errors.As` to inspect them:

```go
_, err := client.Events.Get(ctx, "evt_does_not_exist")
if err != nil {
    var apiErr *vihaya.Error
    if errors.As(err, &apiErr) {
        fmt.Println("status:", apiErr.Status)
        fmt.Println("message:", apiErr.Message)
        if apiErr.Status == 404 {
            // handle not-found specifically
        }
    }
    return err
}
```

## API reference

See the full API on [pkg.go.dev](https://pkg.go.dev/github.com/Vishnu252005/vihaya-sdk-go).

### `Client.Events`

| Method | Description |
| --- | --- |
| `List(ctx)` | List all events on the authenticated account. |
| `Get(ctx, id)` | Full event metadata including tiers, speakers, agenda, sponsors, FAQs. |
| `Register(ctx, id, data)` | Submit a registration. Returns `OrderID` for paid events. |

### `Client.Payments`

| Method | Description |
| --- | --- |
| `Verify(ctx, req)` | Server-side Razorpay signature verification. |

## Security

**Never** hard-code a live API key in code that ships to end-user devices.
Use environment variables and call verification endpoints only from trusted
backend environments.

## Development

```bash
git clone https://github.com/Vishnu252005/vihaya-sdk-go.git
cd vihaya-sdk-go
go test ./...
go vet ./...
```

## License

MIT — see [LICENSE](LICENSE).
