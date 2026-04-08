// Package vihaya is the official Go SDK for the Vihaya Events platform.
//
// It provides a fully-typed, zero-dependency client for fetching events,
// registering attendees, and verifying Razorpay payments — with feature
// parity across the JavaScript, Flutter, and Python SDKs.
//
// # Quick start
//
//	package main
//
//	import (
//	    "context"
//	    "fmt"
//	    "log"
//
//	    vihaya "github.com/Vishnu252005/vihaya-sdk-go"
//	)
//
//	func main() {
//	    client, err := vihaya.NewClient("vh_live_...")
//	    if err != nil {
//	        log.Fatal(err)
//	    }
//
//	    events, err := client.Events.List(context.Background())
//	    if err != nil {
//	        log.Fatal(err)
//	    }
//
//	    for _, event := range events {
//	        fmt.Printf("%s — %s\n", event.Title, event.Location)
//	    }
//	}
//
// Get an API key from the developer dashboard at
// https://events.vihaya.app/profile/developer.
package vihaya

// Version is the current version of the vihaya Go SDK.
const Version = "0.1.0"

// DefaultBaseURL is the production API base URL for Vihaya Events.
const DefaultBaseURL = "https://events.vihaya.app"
