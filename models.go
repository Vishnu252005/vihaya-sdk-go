package vihaya

// CustomField is a custom input field on an event registration form.
type CustomField struct {
	ID              string   `json:"id,omitempty"`
	Name            string   `json:"name"`
	Type            string   `json:"type"` // text | email | phone | dropdown | number | date | textarea | info | file
	Required        bool     `json:"required"`
	Options         []string `json:"options,omitempty"`
	ReplacesDefault string   `json:"replacesDefault,omitempty"`
}

// SpecialPrice is a pricing tier (e.g. VIP, Early Bird, Student).
type SpecialPrice struct {
	Name            string        `json:"name"`
	Amount          float64       `json:"amount"`
	EarlyBirdAmount *float64      `json:"earlyBirdAmount,omitempty"`
	RequiresValidID *bool         `json:"requiresValidId,omitempty"`
	ValidIDs        []string      `json:"validIds,omitempty"`
	CustomFields    []CustomField `json:"customFields,omitempty"`
}

// Contact is a contact person for an event.
type Contact struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Email string `json:"email,omitempty"`
}

// AgendaItem is a session / time slot in the event schedule.
type AgendaItem struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Time        string `json:"time"`
	Description string `json:"description"`
	SpeakerID   string `json:"speakerId,omitempty"`
}

// Speaker is a speaker appearing at an event.
type Speaker struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Role        string `json:"role"`
	Bio         string `json:"bio"`
	ImageURL    string `json:"imageUrl,omitempty"`
	LinkedinURL string `json:"linkedinUrl,omitempty"`
	TwitterURL  string `json:"twitterUrl,omitempty"`
	WebsiteURL  string `json:"websiteUrl,omitempty"`
}

// Sponsor is an event sponsor.
type Sponsor struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	LogoURL    string `json:"logoUrl"`
	Category   string `json:"category"` // Gold | Silver | Bronze | Media | Other
	WebsiteURL string `json:"websiteUrl,omitempty"`
}

// FAQItem is a frequently-asked question entry for an event.
type FAQItem struct {
	ID       string `json:"id"`
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// PromoCode is a discount code applied at registration time.
type PromoCode struct {
	Code       string  `json:"code"`
	Type       string  `json:"type"` // fixed | percentage
	Value      float64 `json:"value"`
	UsageLimit int     `json:"usageLimit"` // -1 for unlimited
	UsedCount  int     `json:"usedCount"`
	IsActive   *bool   `json:"isActive,omitempty"`
}

// Event is a Vihaya event with all metadata the organizer has configured.
// Mirrors VihayaEvent in the JS/Flutter SDKs and Event in the Python SDK.
type Event struct {
	// Identity
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	EventType   string  `json:"eventType,omitempty"` // singleEvent | megaEvent
	Description string  `json:"description"`
	Date        string  `json:"date"`
	EndDate     string  `json:"endDate,omitempty"`
	Location    string  `json:"location"`
	Price       float64 `json:"price"`
	IsFree      bool    `json:"isFree"`
	CreatorID   string  `json:"creatorId"`
	CreatedAt   string  `json:"createdAt,omitempty"`

	// Rich content
	AgendaList  []AgendaItem `json:"agendaList,omitempty"`
	SpeakerList []Speaker    `json:"speakerList,omitempty"`
	SponsorList []Sponsor    `json:"sponsorList,omitempty"`
	FAQList     []FAQItem    `json:"faqList,omitempty"`
	ContactList []Contact    `json:"contactList,omitempty"`

	// Registration form metadata
	CustomFields     []CustomField  `json:"customFields,omitempty"`
	SpecialPrices    []SpecialPrice `json:"specialPrices,omitempty"`
	HasSpecialPrices *bool          `json:"hasSpecialPrices,omitempty"`
	PromoCodes       []PromoCode    `json:"promoCodes,omitempty"`

	// Platform fees
	HasPlatformFee        *bool    `json:"hasPlatformFee,omitempty"`
	PlatformFee           *float64 `json:"platformFee,omitempty"`
	PlatformFeeType       string   `json:"platformFeeType,omitempty"` // fixed | percentage
	PassPlatformFeeToUser *bool    `json:"passPlatformFeeToUser,omitempty"`

	// Default collection flags
	CollectDietaryPreferences *bool `json:"collectDietaryPreferences,omitempty"`
	CollectAccessibilityNeeds *bool `json:"collectAccessibilityNeeds,omitempty"`
	CollectEmergencyContact   *bool `json:"collectEmergencyContact,omitempty"`
	CollectAffiliation        *bool `json:"collectAffiliation,omitempty"`
	CollectResearchInterests  *bool `json:"collectResearchInterests,omitempty"`
	CollectTShirtSize         *bool `json:"collectTShirtSize,omitempty"`
	EnableFoodScanning        *bool `json:"enableFoodScanning,omitempty"`
	FoodScanLimit             *int  `json:"foodScanLimit,omitempty"`

	// Team registration
	IsTeamEvent *bool `json:"isTeamEvent,omitempty"`
	MinTeamSize *int  `json:"minTeamSize,omitempty"`
	MaxTeamSize *int  `json:"maxTeamSize,omitempty"`

	// Venue
	VenueName         string `json:"venueName,omitempty"`
	FullAddress       string `json:"fullAddress,omitempty"`
	City              string `json:"city,omitempty"`
	Country           string `json:"country,omitempty"`
	GoogleMapLink     string `json:"googleMapLink,omitempty"`
	ContactPhone      string `json:"contactPhone,omitempty"`
	ContactEmail      string `json:"contactEmail,omitempty"`
	ContactPersonName string `json:"contactPersonName,omitempty"`
	EventMode         string `json:"eventMode,omitempty"` // In-Person | Online | Hybrid
	Timezone          string `json:"timezone,omitempty"`
	Currency          string `json:"currency,omitempty"`

	// Registration logistics
	RegistrationDeadline string `json:"registrationDeadline,omitempty"`
	RequiresApproval     *bool  `json:"requiresApproval,omitempty"`
	WaitlistAvailable    *bool  `json:"waitlistAvailable,omitempty"`

	// Mega events
	SubEvents []Event `json:"subEvents,omitempty"`
}

// RegisterData is the payload for EventsService.Register.
type RegisterData struct {
	// Core identity (required)
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`

	// Razorpay confirmation phase fields
	PaymentID      string `json:"paymentId,omitempty"`
	OrderID        string `json:"orderId,omitempty"`
	RegistrationID string `json:"registrationId,omitempty"`

	// Pricing selection
	SpecialPrice       string `json:"specialPrice,omitempty"`
	PromoCode          string `json:"promoCode,omitempty"`
	IsEarlyBirdApplied *bool  `json:"isEarlyBirdApplied,omitempty"`

	// Team events
	TeamName    string                   `json:"teamName,omitempty"`
	TeamMembers []map[string]interface{} `json:"teamMembers,omitempty"`

	// Convenience + misc
	Accommodation     *bool                  `json:"accommodation,omitempty"`
	DietaryPreference string                 `json:"dietaryPreference,omitempty"`
	Preferences       map[string]interface{} `json:"preferences,omitempty"`
	CustomFields      map[string]interface{} `json:"customFields,omitempty"`
	UserID            string                 `json:"userId,omitempty"`
	Source            string                 `json:"source,omitempty"`
}

// RegisterResponse is the server's reply to EventsService.Register.
// For paid events, OrderID is set and the client should launch a Razorpay
// flow. For free events, RegistrationID is set directly.
type RegisterResponse struct {
	Success        bool   `json:"success"`
	IsPaid         bool   `json:"isPaid"`
	OrderID        string `json:"orderId,omitempty"`
	RegistrationID string `json:"registrationId,omitempty"`

	// Raw holds the full decoded body so callers can read extra fields
	// the server may add in future without requiring an SDK update.
	Raw map[string]interface{} `json:"-"`
}

// VerifyPaymentRequest is the payload for PaymentsService.Verify.
type VerifyPaymentRequest struct {
	PaymentID string  `json:"paymentId"`
	OrderID   string  `json:"orderId"`
	Signature string  `json:"signature"`
	Amount    float64 `json:"amount,omitempty"`
}

// VerifyPaymentResponse is the server's reply to PaymentsService.Verify.
type VerifyPaymentResponse struct {
	Verified bool    `json:"verified"`
	Status   string  `json:"status,omitempty"`
	Amount   float64 `json:"amount,omitempty"`
	Currency string  `json:"currency,omitempty"`
	Method   string  `json:"method,omitempty"`
	Email    string  `json:"email,omitempty"`
	Contact  string  `json:"contact,omitempty"`

	// Raw holds the full decoded body, as with RegisterResponse.
	Raw map[string]interface{} `json:"-"`
}
