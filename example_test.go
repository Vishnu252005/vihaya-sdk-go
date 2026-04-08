package vihaya_test

import (
	"context"
	"errors"
	"fmt"
	"log"

	vihaya "github.com/Vishnu252005/vihaya-sdk-go"
)

func ExampleNewClient() {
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

func ExampleEventsService_Get() {
	client, _ := vihaya.NewClient("vh_live_...")

	event, err := client.Events.Get(context.Background(), "evt_8x42j9")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Title:", event.Title)
	fmt.Println("Mode:", event.EventMode)

	for _, speaker := range event.SpeakerList {
		fmt.Printf("- %s (%s)\n", speaker.Name, speaker.Role)
	}
}

func ExampleEventsService_Register() {
	client, _ := vihaya.NewClient("vh_live_...")

	resp, err := client.Events.Register(context.Background(), "evt_8x42j9", vihaya.RegisterData{
		Name:  "Anjali Mehta",
		Email: "anjali@example.com",
		Phone: "+919820012345",
		CustomFields: map[string]interface{}{
			"T-Shirt Size": "L",
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	if resp.IsPaid {
		fmt.Println("Launch Razorpay checkout for order:", resp.OrderID)
	} else {
		fmt.Println("Registered. ID:", resp.RegistrationID)
	}
}

func ExamplePaymentsService_Verify() {
	client, _ := vihaya.NewClient("vh_live_...")

	resp, err := client.Payments.Verify(context.Background(), vihaya.VerifyPaymentRequest{
		PaymentID: "pay_O8K2abcd",
		OrderID:   "order_N3h4xyz",
		Signature: razorpaySignatureFromFrontend(),
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Verified:", resp.Verified)
}

// Handling API errors with errors.As.
func ExampleError() {
	client, _ := vihaya.NewClient("vh_live_...")

	_, err := client.Events.Get(context.Background(), "evt_does_not_exist")
	if err != nil {
		var apiErr *vihaya.Error
		if errors.As(err, &apiErr) && apiErr.Status == 404 {
			fmt.Println("not found")
			return
		}
		log.Fatal(err)
	}
}

// razorpaySignatureFromFrontend is a stand-in for however your application
// obtains the Razorpay signature at payment-verification time.
func razorpaySignatureFromFrontend() string {
	return "sig_xxx"
}
