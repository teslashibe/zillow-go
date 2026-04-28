package zillow

import "time"

// ListingStatus enumerates the search status filter.
type ListingStatus string

const (
	StatusForSale ListingStatus = "for_sale"
	StatusForRent ListingStatus = "for_rent"
	StatusSold    ListingStatus = "sold"
)

// HomeType enumerates the property-type search filter.
type HomeType string

const (
	HomeTypeHouse      HomeType = "house"
	HomeTypeCondo      HomeType = "condo"
	HomeTypeTownhouse  HomeType = "townhouse"
	HomeTypeMultiFam   HomeType = "multifamily"
	HomeTypeApartment  HomeType = "apartment"
	HomeTypeManufHome  HomeType = "manufactured"
	HomeTypeLot        HomeType = "lot"
)

// SearchFilter narrows a Search call. Zero-valued fields are ignored.
type SearchFilter struct {
	ListingStatus ListingStatus
	MinPrice      int
	MaxPrice      int
	MinBedrooms   int
	MaxBedrooms   int
	MinBathrooms  float64
	MaxBathrooms  float64
	MinSqft       int
	MaxSqft       int
	MinYearBuilt  int
	MaxYearBuilt  int
	HomeTypes     []HomeType
	HasGarage     bool
	OpenHouseOnly bool
	NewConstruct  bool
	PriceReduced  bool
}

// SearchParams configures Search.
type SearchParams struct {
	// Query is a free-form location string (e.g. "Austin, TX",
	// "94110", "94110, CA"). Zillow geocodes it server-side.
	Query string
	// MapBounds optionally constrains by lat/long box (overrides Query
	// when set). All four fields must be non-zero.
	MapBounds MapBounds
	Filter    SearchFilter
	Page      int
	// SortBy is one of: "globalrelevanceex", "priorityscore",
	// "days", "beds", "baths", "size_sqft", "lot_size", "price",
	// "price_high", "zest_high", "zest_low", "saves" (default empty).
	SortBy string
}

// MapBounds is a lat/long bounding box.
type MapBounds struct {
	North float64
	East  float64
	South float64
	West  float64
}

// Listing is one search hit.
type Listing struct {
	ZPID         string  `json:"zpid"`
	StreetAddr   string  `json:"streetAddress,omitempty"`
	City         string  `json:"city,omitempty"`
	State        string  `json:"state,omitempty"`
	ZIP          string  `json:"zip,omitempty"`
	Latitude     float64 `json:"latitude,omitempty"`
	Longitude    float64 `json:"longitude,omitempty"`
	Price        int     `json:"price,omitempty"`
	PriceText    string  `json:"priceText,omitempty"`
	Beds         int     `json:"beds,omitempty"`
	Baths        float64 `json:"baths,omitempty"`
	Sqft         int     `json:"sqft,omitempty"`
	HomeType     string  `json:"homeType,omitempty"`
	HomeStatus   string  `json:"homeStatus,omitempty"`
	URL          string  `json:"url,omitempty"`
	ImageURL     string  `json:"imageUrl,omitempty"`
	DaysOnZillow int     `json:"daysOnZillow,omitempty"`
}

// SearchResult is the return shape for Search.
type SearchResult struct {
	Listings    []Listing `json:"listings"`
	Total       int       `json:"total"`
	Page        int       `json:"page"`
	HasMore     bool      `json:"hasMore"`
	MapBounds   MapBounds `json:"mapBounds,omitempty"`
}

// Property is a deep property record returned by GetProperty.
type Property struct {
	ZPID          string    `json:"zpid"`
	StreetAddr    string    `json:"streetAddress,omitempty"`
	City          string    `json:"city,omitempty"`
	State         string    `json:"state,omitempty"`
	ZIP           string    `json:"zip,omitempty"`
	Latitude      float64   `json:"latitude,omitempty"`
	Longitude     float64   `json:"longitude,omitempty"`
	HomeType      string    `json:"homeType,omitempty"`
	HomeStatus    string    `json:"homeStatus,omitempty"`
	Price         int       `json:"price,omitempty"`
	Zestimate     int       `json:"zestimate,omitempty"`
	RentZestimate int       `json:"rentZestimate,omitempty"`
	Beds          int       `json:"beds,omitempty"`
	Baths         float64   `json:"baths,omitempty"`
	Sqft          int       `json:"sqft,omitempty"`
	LotSize       int       `json:"lotSize,omitempty"`
	YearBuilt     int       `json:"yearBuilt,omitempty"`
	Description   string    `json:"description,omitempty"`
	URL           string    `json:"url,omitempty"`
	Photos        []string  `json:"photos,omitempty"`
	DateListed    time.Time `json:"dateListed,omitempty"`
}

// SavedHome is one entry on the user's "Saved Homes" list.
type SavedHome struct {
	ZPID       string    `json:"zpid"`
	StreetAddr string    `json:"streetAddress,omitempty"`
	City       string    `json:"city,omitempty"`
	State      string    `json:"state,omitempty"`
	SavedAt    time.Time `json:"savedAt,omitempty"`
	Note       string    `json:"note,omitempty"`
}

// SavedSearch is a stored search query that can fire alerts.
type SavedSearch struct {
	ID            string        `json:"id"`
	Name          string        `json:"name,omitempty"`
	Query         string        `json:"query,omitempty"`
	Filter        SearchFilter  `json:"filter,omitempty"`
	AlertCadence  string        `json:"alertCadence,omitempty"` // "instant", "daily", "weekly", "off"
	CreatedAt     time.Time     `json:"createdAt,omitempty"`
}

// InboxThread is a conversation in the consumer messaging inbox.
type InboxThread struct {
	ID            string    `json:"id"`
	Subject       string    `json:"subject,omitempty"`
	Counterparty  string    `json:"counterparty,omitempty"`
	ListingZPID   string    `json:"listingZpid,omitempty"`
	UnreadCount   int       `json:"unreadCount"`
	LastMessageAt time.Time `json:"lastMessageAt,omitempty"`
	Preview       string    `json:"preview,omitempty"`
}

// InboxMessage is a single message in a thread.
type InboxMessage struct {
	ID        string    `json:"id"`
	ThreadID  string    `json:"threadId"`
	Sender    string    `json:"sender,omitempty"`
	IsFromMe  bool      `json:"isFromMe"`
	Body      string    `json:"body,omitempty"`
	SentAt    time.Time `json:"sentAt"`
	IsRead    bool      `json:"isRead"`
}

// RentalListing is a property the authenticated user manages on Zillow
// Rental Manager.
type RentalListing struct {
	ID         string  `json:"id"`
	ZPID       string  `json:"zpid,omitempty"`
	StreetAddr string  `json:"streetAddress,omitempty"`
	City       string  `json:"city,omitempty"`
	State      string  `json:"state,omitempty"`
	Status     string  `json:"status,omitempty"` // "active", "draft", "rented", "archived"
	Rent       int     `json:"rent,omitempty"`
	Beds       int     `json:"beds,omitempty"`
	Baths      float64 `json:"baths,omitempty"`
	Sqft       int     `json:"sqft,omitempty"`
}

// RentalApplication is a tenant's submitted application for a unit.
type RentalApplication struct {
	ID          string    `json:"id"`
	ListingID   string    `json:"listingId"`
	ApplicantID string    `json:"applicantId"`
	Name        string    `json:"name,omitempty"`
	Email       string    `json:"email,omitempty"`
	Phone       string    `json:"phone,omitempty"`
	Status      string    `json:"status,omitempty"` // "submitted", "approved", "rejected", "withdrawn"
	SubmittedAt time.Time `json:"submittedAt,omitempty"`
	Income      int       `json:"income,omitempty"`
	CreditScore int       `json:"creditScore,omitempty"`
}

// RentalThread is a conversation in the Rental Manager inbox.
type RentalThread struct {
	ID            string    `json:"id"`
	ListingID     string    `json:"listingId,omitempty"`
	Counterparty  string    `json:"counterparty,omitempty"`
	UnreadCount   int       `json:"unreadCount"`
	LastMessageAt time.Time `json:"lastMessageAt,omitempty"`
	Preview       string    `json:"preview,omitempty"`
}

// StatusReport is the return shape for Status.
type StatusReport struct {
	Authenticated bool   `json:"authenticated"`
	ZUID          string `json:"zuid,omitempty"`
	UserName      string `json:"userName,omitempty"`
	UserEmail     string `json:"userEmail,omitempty"`
	CookieCount   int    `json:"cookieCount"`
	HasZSID       bool   `json:"hasZillowSid"`
	HasZSSID      bool   `json:"hasZillowSsid"`
	UserAgent     string `json:"userAgent,omitempty"`
	DryRun        bool   `json:"dryRun"`
}

// --- write-side params ---

type SaveHomeParams struct {
	ZPID    string
	Note    string
	Confirm bool
}

type UnsaveHomeParams struct {
	ZPID    string
	Confirm bool
}

type CreateSavedSearchParams struct {
	Name         string
	Query        string
	Filter       SearchFilter
	AlertCadence string
	Confirm      bool
}

type DeleteSavedSearchParams struct {
	ID      string
	Confirm bool
}

type InboxListParams struct {
	Limit       int
	Cursor      string
	OnlyUnread  bool
}

type InboxThreadParams struct {
	ThreadID string
	Limit    int
}

type InboxSendParams struct {
	ThreadID string
	Body     string
	Confirm  bool
}

type InboxMarkReadParams struct {
	ThreadID string
	Confirm  bool
}

type ContactAgentParams struct {
	ZPID    string
	Name    string
	Email   string
	Phone   string
	Body    string
	Confirm bool
}

type RentalApplicationsParams struct {
	ListingID string
	Status    string
	Limit     int
}

type RentalAppDecisionParams struct {
	ApplicationID string
	Decision      string // "approve" | "reject"
	Reason        string
	Confirm       bool
}

type RentalInboxSendParams struct {
	ThreadID string
	Body     string
	Confirm  bool
}
