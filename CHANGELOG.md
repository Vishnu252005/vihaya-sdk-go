# Changelog

## v0.1.1 — 2026-04-11

**Changed**
- Expanded `README.md` into a comprehensive long-form guide with framework
  integration examples (`net/http`, Gin, Echo/Fiber/Chi, AWS Lambda), full
  API reference, mega events / sub-events guide, Razorpay payment flow,
  security best practices, FAQ, and cross-links to all seven Vihaya SDKs.

No code changes — this is a documentation-only release.

## v0.1.0 — 2026-04-08

First public release.

**Added**
- `Client` with `Events` and `Payments` service namespaces.
- `Events.List`, `Events.Get`, `Events.Register` methods.
- `Payments.Verify` method.
- Full typed models: `Event`, `CustomField`, `SpecialPrice`, `Contact`,
  `AgendaItem`, `Speaker`, `Sponsor`, `FAQItem`, `PromoCode`, `RegisterData`,
  `RegisterResponse`, `VerifyPaymentRequest`, `VerifyPaymentResponse`.
  Feature parity with the JavaScript, Flutter, and Python SDKs.
- `Option` pattern: `WithBaseURL`, `WithHTTPClient`, `WithHeader`,
  `WithUserAgent`.
- First-class `context.Context` support on every API call.
- Custom `*Error` type with `errors.As` unwrap support, carrying
  `Status` and raw response `Body`.
- `Raw` map fields on `RegisterResponse` and `VerifyPaymentResponse` for
  forward-compatible access to server fields not yet typed by the SDK.
- httptest-based test suite (client, events, payments) — zero test deps.
- godoc examples for pkg.go.dev.

**Dependencies**
- Zero. Built entirely on the Go standard library.
