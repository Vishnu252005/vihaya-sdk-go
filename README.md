# Vihaya SDK for Go — Official `vihaya-sdk-go` Client

[![Go Reference](https://pkg.go.dev/badge/github.com/Vishnu252005/vihaya-sdk-go.svg)](https://pkg.go.dev/github.com/Vishnu252005/vihaya-sdk-go)
[![Go Report Card](https://goreportcard.com/badge/github.com/Vishnu252005/vihaya-sdk-go)](https://goreportcard.com/report/github.com/Vishnu252005/vihaya-sdk-go)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/go-%3E%3D1.21-blue)](https://go.dev/)

> **`vihaya-sdk-go`** is the official Go SDK for the **[Vihaya Events](https://vihaya.app)** platform. Build event listings, attendee registration flows, Razorpay payment verification, ticketing backends, microservices, CLI tools, and data pipelines in any Go 1.21+ application. **Zero runtime dependencies** — built entirely on the Go standard library.

**Vihaya** is the modern events platform for India — a single stack for event organisers, ticketing, sponsor management, attendee registration, live check-in, and real-time analytics. This SDK is the fastest way to integrate the Vihaya Events API (`https://events.vihaya.app`) into any Go codebase.

---

## Table of contents

- [What is Vihaya?](#-what-is-vihaya)
- [Why the Vihaya Go SDK?](#-why-the-vihaya-go-sdk)
- [The Vihaya SDK family](#-the-vihaya-sdk-family-7-languages)
- [Installation](#-installation)
- [Get your Vihaya API key](#-get-your-vihaya-api-key)
- [Quick start](#-quick-start)
- [Configuration & options](#-configuration--options)
- [Core concepts](#-core-concepts)
- [Usage guide](#-usage-guide)
- [Framework integrations](#-framework-integrations)
- [Mega events & sub-events](#-mega-events--sub-events)
- [Razorpay payment flow](#-razorpay-payment-flow)
- [API reference](#-api-reference)
- [Error handling](#-error-handling)
- [Security best practices](#-security-best-practices)
- [FAQ](#-faq)
- [Keywords](#-keywords)
- [Development](#-development)
- [Contributing](#-contributing)
- [License](#-license)

---

## 🇮🇳 What is Vihaya?

**Vihaya** is an all-in-one events platform for India, built for organisers who run college fests, hackathons, conferences, workshops, meetups, bootcamps, summits, and corporate events. The Vihaya platform provides:

- 🎟️ **Event creation & ticketing** with pricing tiers, promo codes, and a fully-hosted checkout.
- 🏢 **Mega events** — bundle dozens of sub-events under one parent fest.
- 💳 **Razorpay payments** — end-to-end with server-side signature verification.
- 📋 **Custom registration fields** — T-shirt size, college, team members, dietary preferences, accommodation.
- 👥 **Attendee management** — real-time registrations, broadcasts, CSV exports.
- 📱 **Live check-in** — mobile QR scanning with offline-first sync.
- 👩‍🏫 **Speakers, agenda, sponsors, FAQs.**
- 📊 **Analytics** — registrations, revenue, funnel tracking.

This **`vihaya-sdk-go`** package lets Go developers embed the Vihaya Events API into their own backend services, CLI tools, microservices, API gateways, ticketing systems, and data pipelines.

Production URL: **`https://events.vihaya.app`** · Marketing site: **`https://vihaya.app`** · Developer dashboard: **`https://events.vihaya.app/profile/developer`**

---

## ✨ Why the Vihaya Go SDK?

- **📦 Zero runtime dependencies** — pure Go standard library. No `net/http` replacement, no JSON library, no dependency tree to audit.
- **🧭 Idiomatic Go** — functional options (`WithBaseURL`, `WithHeader`, `WithHTTPClient`), first-class `context.Context` on every method, `*vihaya.Error` with `errors.As` support.
- **🚀 Fast** — uses `http.Client` with keep-alive connection pooling out of the box.
- **🔐 Type-safe** — every response is a concrete struct, zero `interface{}` guesswork.
- **🧪 Tested** — unit tests, integration tests, and example tests for [pkg.go.dev](https://pkg.go.dev/github.com/Vishnu252005/vihaya-sdk-go).
- **⚙️ Configurable** — inject your own `*http.Client` for custom timeouts, retries, tracing, or middleware.
- **🧩 Works everywhere Go runs** — servers, CLIs, Lambda, Cloud Run, Fargate, K8s, embedded, edge.
- **💳 Razorpay ready** — `Events.Register(ctx, id, data)` → Razorpay → `Payments.Verify(ctx, req)`.

---

## 🌍 The Vihaya SDK family (7 languages)

| Language | Package | Repository | Install |
| --- | --- | --- | --- |
| 🦫 **Go** | [`vihaya-sdk-go`](https://pkg.go.dev/github.com/Vishnu252005/vihaya-sdk-go) | [Vishnu252005/vihaya-sdk-go](https://github.com/Vishnu252005/vihaya-sdk-go) | `go get github.com/Vishnu252005/vihaya-sdk-go` |
| 🟨 **JavaScript / TypeScript** | [`vihaya-sdk`](https://www.npmjs.com/package/vihaya-sdk) | [Vishnu252005/vihaya-sdk](https://github.com/Vishnu252005/vihaya-sdk) | `npm install vihaya-sdk` |
| 🐍 **Python** | [`vihaya-events`](https://pypi.org/project/vihaya-events/) | [Vishnu252005/vihaya-sdk-python](https://github.com/Vishnu252005/vihaya-sdk-python) | `pip install vihaya-events` |
| ☕ **Java** | [`vihaya-sdk-java`](https://jitpack.io/#Vishnu252005/vihaya-sdk-java) | [Vishnu252005/vihaya-sdk-java](https://github.com/Vishnu252005/vihaya-sdk-java) | JitPack / Gradle / Maven |
| 💎 **Ruby** | [`vihaya-events`](https://rubygems.org/gems/vihaya-events) | [Vishnu252005/vihaya-sdk-ruby](https://github.com/Vishnu252005/vihaya-sdk-ruby) | `gem install vihaya-events` |
| 🐘 **PHP** | [`vihaya/events`](https://packagist.org/packages/vihaya/events) | [Vishnu252005/vihaya-sdk-php](https://github.com/Vishnu252005/vihaya-sdk-php) | `composer require vihaya/events` |
| 📱 **Flutter / Dart** | [`vihaya_sdk_flutter`](https://pub.dev/packages/vihaya_sdk_flutter) | [Vishnu252005/vihaya-sdk-flutter](https://github.com/Vishnu252005/vihaya-sdk-flutter) | `flutter pub add vihaya_sdk_flutter` |

All Vihaya SDKs target the same API base URL (`https://events.vihaya.app`), authenticate with the same `x-api-key` header, and expose the same methods: `events.list()`, `events.get()`, `events.register()`, `payments.verify()`.

---

## 📦 Installation

```bash
go get github.com/Vishnu252005/vihaya-sdk-go
```

Requires **Go 1.21+**. The module lives at `github.com/Vishnu252005/vihaya-sdk-go` and the package name is `vihaya`:

```go
import vihaya "github.com/Vishnu252005/vihaya-sdk-go"
```

The SDK is indexed on [pkg.go.dev](https://pkg.go.dev/github.com/Vishnu252005/vihaya-sdk-go) — full godoc, examples, and type reference.

---

## 🔑 Get your Vihaya API key

1. Sign up or log in at **[events.vihaya.app](https://events.vihaya.app)**.
2. Open the **[Developer Dashboard](https://events.vihaya.app/profile/developer)**.
3. Click **Generate API Key** and copy the `vh_live_...` token.
4. Store it in an environment variable — `VIHAYA_API_KEY`.

---

## 🚀 Quick start

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    vihaya "github.com/Vishnu252005/vihaya-sdk-go"
)

func main() {
    client, err := vihaya.NewClient(os.Getenv("VIHAYA_API_KEY"))
    if err != nil {
        log.Fatal(err)
    }

    events, err := client.Events.List(context.Background())
    if err != nil {
        log.Fatal(err)
    }

    for _, event := range events {
        fmt.Printf("%s — %s on %s\n", event.Title, event.Location, event.Date)
    }
}
```

### Register an attendee

```go
ctx := context.Background()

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
    log.Fatal(err)
}

if resp.IsPaid {
    fmt.Println("Razorpay order ID:", resp.OrderID)
} else {
    fmt.Println("Free registration:", resp.RegistrationID)
}
```

### Verify a Razorpay payment

```go
_, err := client.Payments.Verify(ctx, vihaya.VerifyPaymentRequest{
    PaymentID: razorpayPaymentID,
    OrderID:   razorpayOrderID,
    Signature: razorpaySignature,
})
```

---

## ⚙️ Configuration & options

The Go SDK uses the **functional options pattern** for configuration:

```go
import (
    "net/http"
    "time"

    vihaya "github.com/Vishnu252005/vihaya-sdk-go"
)

client, err := vihaya.NewClient("vh_live_...",
    vihaya.WithBaseURL("https://staging.vihaya.app"),
    vihaya.WithHeader("X-Trace-Id", "abc123"),
    vihaya.WithHeader("X-Request-Source", "cli"),
    vihaya.WithHTTPClient(&http.Client{
        Timeout: 10 * time.Second,
        Transport: &http.Transport{
            MaxIdleConns:        100,
            MaxIdleConnsPerHost: 10,
        },
    }),
)
```

### Available options

| Option | Description |
| --- | --- |
| `WithBaseURL(url string)` | Override the API base URL (default `https://events.vihaya.app`). Use for staging or testing. |
| `WithHeader(key, value string)` | Attach a custom header to every request. Useful for tracing, request IDs, feature flags. |
| `WithHTTPClient(*http.Client)` | Inject your own HTTP client — useful for custom timeouts, middleware, OpenTelemetry, retries, or testing. |

---

## 🧭 Core concepts

- **Events** — the root record. Title, description, date, venue, tiers, custom fields, speakers, agenda, sponsors, FAQs, sub-events.
- **Mega events** — parent events containing sub-events. Access via `event.SubEvents`.
- **Registrations** — attendee entries, free or paid, with optional custom fields and team members.
- **Payments** — Razorpay orders created during `Events.Register()`, verified via `Payments.Verify()`.
- **API key** — `vh_live_...` token from the [developer dashboard](https://events.vihaya.app/profile/developer), sent via the `x-api-key` header.

---

## 📚 Usage guide

### Fetch a full event

```go
event, err := client.Events.Get(ctx, "evt_8x42j9")
if err != nil {
    return err
}

fmt.Println("Title:", event.Title)
fmt.Println("Mode:", event.EventMode, "Timezone:", event.Timezone)
fmt.Println("Location:", event.Location)

for _, speaker := range event.SpeakerList {
    fmt.Printf("- %s (%s) @ %s\n", speaker.Name, speaker.Role, speaker.Company)
}

for _, item := range event.AgendaList {
    fmt.Printf("[%s] %s — %s\n", item.Time, item.Title, item.Speaker)
}

for _, sponsor := range event.Sponsors {
    fmt.Printf("%s (%s)\n", sponsor.Name, sponsor.Tier)
}

for _, faq := range event.FAQs {
    fmt.Printf("Q: %s\nA: %s\n\n", faq.Question, faq.Answer)
}

for _, tier := range event.SpecialPrices {
    fmt.Printf("  %s: ₹%.2f\n", tier.Name, tier.Amount)
}

for _, field := range event.CustomFields {
    fmt.Printf("  %s [%s] required=%t\n", field.Name, field.Type, field.Required)
}
```

### List & filter events

```go
events, err := client.Events.List(ctx)
if err != nil {
    return err
}

var mega []vihaya.Event
for _, e := range events {
    if e.EventType == "megaEvent" {
        mega = append(mega, e)
    }
}

var free []vihaya.Event
for _, e := range events {
    if e.IsFree {
        free = append(free, e)
    }
}
```

### Register a paid attendee with tiers, promo codes, and custom fields

```go
resp, err := client.Events.Register(ctx, "evt_conf_2026", vihaya.RegisterData{
    Name:      "Priya Raj",
    Email:     "priya@example.com",
    Phone:     "+919820012345",
    Tier:      "Early Bird",
    PromoCode: "LAUNCH10",
    CustomFields: map[string]interface{}{
        "College":       "IIT Bombay",
        "T-Shirt Size":  "M",
        "Year of Study": "3rd",
    },
})
```

### Register a team for a hackathon

```go
resp, err := client.Events.Register(ctx, "evt_hackathon_2026", vihaya.RegisterData{
    Name:     "Team Lead",
    Email:    "lead@example.com",
    Phone:    "+919820012345",
    TeamName: "Byte Squad",
    TeamMembers: []vihaya.TeamMember{
        {Name: "Alice", Email: "alice@example.com", Phone: "+91..."},
        {Name: "Bob",   Email: "bob@example.com",   Phone: "+91..."},
        {Name: "Carol", Email: "carol@example.com", Phone: "+91..."},
    },
})
```

---

## 🎨 Framework integrations

### net/http

```go
package main

import (
    "context"
    "encoding/json"
    "log"
    "net/http"
    "os"

    vihaya "github.com/Vishnu252005/vihaya-sdk-go"
)

func main() {
    client, _ := vihaya.NewClient(os.Getenv("VIHAYA_API_KEY"))

    http.HandleFunc("/events", func(w http.ResponseWriter, r *http.Request) {
        events, err := client.Events.List(r.Context())
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        json.NewEncoder(w).Encode(events)
    })

    log.Fatal(http.ListenAndServe(":8080", nil))
}
```

### Gin

```go
package main

import (
    "os"

    "github.com/gin-gonic/gin"
    vihaya "github.com/Vishnu252005/vihaya-sdk-go"
)

func main() {
    client, _ := vihaya.NewClient(os.Getenv("VIHAYA_API_KEY"))
    r := gin.Default()

    r.GET("/events", func(c *gin.Context) {
        events, err := client.Events.List(c.Request.Context())
        if err != nil {
            c.JSON(500, gin.H{"error": err.Error()})
            return
        }
        c.JSON(200, events)
    })

    r.GET("/events/:id", func(c *gin.Context) {
        event, err := client.Events.Get(c.Request.Context(), c.Param("id"))
        if err != nil {
            c.JSON(500, gin.H{"error": err.Error()})
            return
        }
        c.JSON(200, event)
    })

    r.POST("/events/:id/register", func(c *gin.Context) {
        var data vihaya.RegisterData
        if err := c.BindJSON(&data); err != nil {
            c.JSON(400, gin.H{"error": err.Error()})
            return
        }
        resp, err := client.Events.Register(c.Request.Context(), c.Param("id"), data)
        if err != nil {
            c.JSON(500, gin.H{"error": err.Error()})
            return
        }
        c.JSON(200, resp)
    })

    r.Run(":8080")
}
```

### Echo, Fiber, Chi, Gorilla Mux

The client is stateless and safe to share across goroutines — drop `*vihaya.Client` into any web framework as a long-lived dependency. All methods take `context.Context`, so request cancellation and timeouts propagate naturally.

### AWS Lambda

```go
package main

import (
    "context"
    "os"

    "github.com/aws/aws-lambda-go/events"
    "github.com/aws/aws-lambda-go/lambda"
    vihaya "github.com/Vishnu252005/vihaya-sdk-go"
)

var client *vihaya.Client

func init() {
    client, _ = vihaya.NewClient(os.Getenv("VIHAYA_API_KEY"))
}

func handler(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
    eventList, err := client.Events.List(ctx)
    if err != nil {
        return events.APIGatewayProxyResponse{StatusCode: 500, Body: err.Error()}, nil
    }
    // ... marshal and return
    _ = eventList
    return events.APIGatewayProxyResponse{StatusCode: 200}, nil
}

func main() { lambda.Start(handler) }
```

---

## 🏢 Mega events & sub-events

```go
fest, err := client.Events.Get(ctx, "evt_mega_fest_2026")
if err != nil {
    return err
}

if fest.EventType == "megaEvent" {
    fmt.Printf("%s — %d sub-events\n", fest.Title, len(fest.SubEvents))

    for _, sub := range fest.SubEvents {
        price := "Free"
        if !sub.IsFree {
            price = fmt.Sprintf("₹%.0f", sub.Price)
        }
        fmt.Printf("  - %s (%s)\n", sub.Title, price)

        for _, field := range sub.CustomFields {
            fmt.Printf("    * %s [%s]\n", field.Name, field.Type)
        }
    }
}
```

---

## 💳 Razorpay payment flow

Vihaya uses Razorpay under the hood. The flow:

1. **Backend** — `client.Events.Register(ctx, id, data)` → Vihaya creates a Razorpay order and returns `OrderID`.
2. **Frontend** — launch Razorpay Checkout with that `OrderID`.
3. **Razorpay callback** — hands back `razorpay_payment_id`, `razorpay_order_id`, `razorpay_signature`.
4. **Backend** — `client.Payments.Verify(ctx, req)` confirms the signature and marks the registration paid.

```go
resp, err := client.Events.Register(ctx, "evt_conf_2026", vihaya.RegisterData{
    Name: "Attendee", Email: "a@example.com", Phone: "+91...",
})
if err != nil {
    return err
}

// Frontend: launch Razorpay Checkout with resp.OrderID ...

verified, err := client.Payments.Verify(ctx, vihaya.VerifyPaymentRequest{
    PaymentID: razorpayPaymentID,
    OrderID:   razorpayOrderID,
    Signature: razorpaySignature,
})
```

> **⚠️ Always verify payments on the server.** A signature check performed only in the browser can be spoofed.

---

## 📖 API reference

Full godoc: **[pkg.go.dev/github.com/Vishnu252005/vihaya-sdk-go](https://pkg.go.dev/github.com/Vishnu252005/vihaya-sdk-go)**.

### `NewClient(apiKey string, opts ...Option) (*Client, error)`

Creates a new Vihaya client. Safe to share across goroutines.

### `Client.Events`

| Method | Signature | Description |
| --- | --- | --- |
| `List` | `List(ctx context.Context) ([]Event, error)` | All events on the authenticated account. |
| `Get` | `Get(ctx context.Context, id string) (*Event, error)` | Full metadata for one event. |
| `Register` | `Register(ctx context.Context, id string, data RegisterData) (*RegisterResponse, error)` | Submit a registration. Returns `OrderID` for paid events. |

### `Client.Payments`

| Method | Signature | Description |
| --- | --- | --- |
| `Verify` | `Verify(ctx context.Context, req VerifyPaymentRequest) (*VerifyPaymentResponse, error)` | Server-side Razorpay signature verification. |

### Types

- `Event` — root event struct with all metadata
- `Speaker`, `Sponsor`, `AgendaItem`, `FAQItem`, `Contact`
- `CustomField`, `SpecialPrice`, `PromoCode`
- `RegisterData`, `TeamMember`
- `RegisterResponse`, `VerifyPaymentRequest`, `VerifyPaymentResponse`
- `Error` — returned on every API failure, use `errors.As`

---

## 🚨 Error handling

All API failures return `*vihaya.Error` which carries the HTTP status and raw response body. Use `errors.As` to inspect:

```go
import "errors"

_, err := client.Events.Get(ctx, "evt_does_not_exist")
if err != nil {
    var apiErr *vihaya.Error
    if errors.As(err, &apiErr) {
        fmt.Println("status:",  apiErr.Status)
        fmt.Println("message:", apiErr.Message)
        fmt.Println("body:",    string(apiErr.Body))

        switch apiErr.Status {
        case 404:
            // not found
        case 401, 403:
            // auth error
        case 429:
            // rate limited — back off
        }
    }
    return err
}
```

Common status codes: `401`, `403`, `404`, `409`, `422`, `429`, `500`.

---

## 🛡️ Security best practices

> **Never hard-code a `vh_live_...` key in code that ships to end-user devices.**

- Use environment variables, AWS Secrets Manager, GCP Secret Manager, HashiCorp Vault, or systemd credentials.
- Call `Events.Register` and `Payments.Verify` from backend code only.
- Always verify Razorpay signatures server-side before trusting any `payment_id`.
- Rotate keys via the [Vihaya developer dashboard](https://events.vihaya.app/profile/developer) if you suspect a leak.
- Use separate keys for staging and production.

---

## ❓ FAQ

### What is Vihaya?

Vihaya is an events platform for India — ticketing, registrations, payments, check-in, analytics, and attendee management. Platform: [vihaya.app](https://vihaya.app). Dashboard: [events.vihaya.app](https://events.vihaya.app).

### Why zero dependencies?

Pure stdlib means no dependency tree to audit, no transitive vulnerabilities, tiny binaries, and instant `go build` with no module cache warmup. It's the Go way.

### Does the SDK support context cancellation and timeouts?

Yes. Every method takes `context.Context`. Pass a `context.WithTimeout(...)` or `context.WithCancel(...)` and the underlying HTTP request cancels immediately.

### Is the client safe to share across goroutines?

Yes. `*vihaya.Client` is stateless and safe to share — create one at startup and reuse it across every handler.

### Can I use my own `*http.Client` for retries and middleware?

Yes — `WithHTTPClient(&http.Client{...})`. Wrap the `Transport` with your own `http.RoundTripper` to add retries, OpenTelemetry tracing, circuit breaking, or custom logging.

### Does the Go SDK support Razorpay test mode?

Yes — use a test API key from the Vihaya developer dashboard.

---

## 🔎 Keywords

`vihaya` · `vihaya sdk` · `vihaya go` · `vihaya golang` · `vihaya sdk go` · `vihaya-sdk-go` · `vihaya events go` · `vihaya events sdk go` · `vihaya api go` · `golang events api` · `go events sdk` · `go ticketing sdk` · `go razorpay events` · `vihaya razorpay go` · `events api india go` · `event management sdk golang` · `gin vihaya` · `echo vihaya` · `fiber vihaya` · `aws lambda vihaya` · `vihaya microservice go` · `events.vihaya.app go` · `vihaya official go sdk` · `vihaya client go`

---

## 🛠️ Development

```bash
git clone https://github.com/Vishnu252005/vihaya-sdk-go.git
cd vihaya-sdk-go
go test ./...
go vet ./...
go build ./...
```

The test suite uses the standard `testing` package — no external mocking libraries.

---

## 🤝 Contributing

Contributions to the Vihaya Go SDK are very welcome. The project is open source and MIT-licensed.

1. Fork [Vishnu252005/vihaya-sdk-go](https://github.com/Vishnu252005/vihaya-sdk-go).
2. Create a feature branch.
3. Run `go test ./...` and `go vet ./...`.
4. Commit, push, and open a Pull Request.

### Reporting issues

Found a bug or have a feature request? Open an issue at [github.com/Vishnu252005/vihaya-sdk-go/issues](https://github.com/Vishnu252005/vihaya-sdk-go/issues).

---

## 📄 License

MIT © Vihaya. See [LICENSE](LICENSE).

---

## 💬 Support

- 📧 Email: **support@vihaya.app**
- 🌐 Website: **[vihaya.app](https://vihaya.app)**
- 🛠️ Dashboard: **[events.vihaya.app](https://events.vihaya.app)**
- 👨‍💻 Developer docs: **[events.vihaya.app/profile/developer/docs](https://events.vihaya.app/profile/developer/docs)**
- 📚 Godoc: **[pkg.go.dev/github.com/Vishnu252005/vihaya-sdk-go](https://pkg.go.dev/github.com/Vishnu252005/vihaya-sdk-go)**
- 🐛 Issues: **[github.com/Vishnu252005/vihaya-sdk-go/issues](https://github.com/Vishnu252005/vihaya-sdk-go/issues)**

Built with ❤️ by the Vihaya team.

---

### Related Vihaya SDK repositories

- **Go:** [vihaya-sdk-go](https://github.com/Vishnu252005/vihaya-sdk-go) — *you are here*
- **JavaScript / TypeScript:** [vihaya-sdk](https://github.com/Vishnu252005/vihaya-sdk)
- **Python:** [vihaya-sdk-python](https://github.com/Vishnu252005/vihaya-sdk-python)
- **Java:** [vihaya-sdk-java](https://github.com/Vishnu252005/vihaya-sdk-java)
- **Ruby:** [vihaya-sdk-ruby](https://github.com/Vishnu252005/vihaya-sdk-ruby)
- **PHP:** [vihaya-sdk-php](https://github.com/Vishnu252005/vihaya-sdk-php)
- **Flutter:** [vihaya-sdk-flutter](https://github.com/Vishnu252005/vihaya-sdk-flutter)
