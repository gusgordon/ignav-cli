package ignav

import "fmt"

// DefaultBaseURL is the production base URL for the [Ignav] REST API.
//
// [Ignav]: https://ignav.com
const DefaultBaseURL = "https://ignav.com"

// Version is the CLI release version. It may be overridden at build time via
// -ldflags "-X github.com/gusgordon/ignav-cli.Version=v0.1.0".
var Version = "v0.1.0"

// Cabin class constants accepted by fare search and cheapest-dates endpoints.
const (
	CabinEconomy        = "economy"
	CabinPremiumEconomy = "premium_economy"
	CabinBusiness       = "business"
	CabinFirst          = "first"
)

// HealthResponse is returned by GET /api/health.
type HealthResponse struct {
	Ok      bool   `json:"ok"`
	Release string `json:"release"`
}

// Airport represents a concrete airport entry returned by GET /api/airports.
type Airport struct {
	Code    string `json:"code"`
	Name    string `json:"name"`
	City    string `json:"city"`
	Country string `json:"country"`
}

// Price represents a whole-trip or per-offer fare quote.
// Status is "verified" or "unverified".
type Price struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
	Status   string  `json:"status"`
}

// BaggageAllowance reports the included bag allowance per adult when known.
type BaggageAllowance struct {
	CarryOn *int `json:"carry_on,omitempty"`
	Checked *int `json:"checked,omitempty"`
}

// BaggagePricing describes how requested party bag counts are reflected in a quote.
// Status is "estimated", "reported_included", or "unknown".
type BaggagePricing struct {
	CarryOnBags int    `json:"carry_on_bags"`
	CheckedBags int    `json:"checked_bags"`
	Status      string `json:"status"`
}

// TimeRange defines inclusive airport-local hour bounds (0-23).
// The full latest hour is included (for example, LatestHour=12 includes through 12:59).
type TimeRange struct {
	EarliestHour        *int `json:"earliest_hour,omitempty"`
	LatestHour          *int `json:"latest_hour,omitempty"`
	ArrivalEarliestHour *int `json:"arrival_earliest_hour,omitempty"`
	ArrivalLatestHour   *int `json:"arrival_latest_hour,omitempty"`
}

// Segment describes a single flight segment inside a [Leg].
type Segment struct {
	MarketingCarrierCode *string `json:"marketing_carrier_code"`
	FlightNumber         *string `json:"flight_number"`
	OperatingCarrierName *string `json:"operating_carrier_name"`
	DepartureAirport     string  `json:"departure_airport"`
	DepartureTimeLocal   string  `json:"departure_time_local"`
	DepartureTimezone    *string `json:"departure_timezone"`
	DepartureTimeUTC     *string `json:"departure_time_utc"`
	ArrivalAirport       string  `json:"arrival_airport"`
	ArrivalTimeLocal     string  `json:"arrival_time_local"`
	ArrivalTimezone      *string `json:"arrival_timezone"`
	ArrivalTimeUTC       *string `json:"arrival_time_utc"`
	DurationMinutes      int     `json:"duration_minutes"`
	Aircraft             *string `json:"aircraft"`
}

// Leg describes one directional journey consisting of one or more flight segments.
type Leg struct {
	Carrier         *string   `json:"carrier,omitempty"`
	DurationMinutes *int      `json:"duration_minutes,omitempty"`
	Segments        []Segment `json:"segments"`
}

// Stops returns the number of intermediate stops on this leg.
func (l Leg) Stops() int {
	if len(l.Segments) <= 1 {
		return 0
	}
	return len(l.Segments) - 1
}

// Itinerary is a priced flight itinerary returned by one-way or round-trip search.
// Pass IgnavID to [Client.BookingLinks] using the same account to retrieve booking URLs.
type Itinerary struct {
	Price            Price             `json:"price"`
	Outbound         Leg               `json:"outbound"`
	Inbound          *Leg              `json:"inbound,omitempty"`
	CabinClass       *string           `json:"cabin_class,omitempty"`
	Bags             *BaggageAllowance `json:"bags,omitempty"`
	BaggagePricing   *BaggagePricing   `json:"baggage_pricing,omitempty"`
	HasMixedCarriers *bool             `json:"has_mixed_carriers,omitempty"`
	IgnavID          string            `json:"ignav_id"`
}

// FareSearchResponse is returned by POST /api/fares/one-way and POST /api/fares/round-trip.
type FareSearchResponse struct {
	Origin        string      `json:"origin"`
	Destination   string      `json:"destination"`
	DepartureDate string      `json:"departure_date"`
	ReturnDate    *string     `json:"return_date,omitempty"`
	Itineraries   []Itinerary `json:"itineraries"`
	ObservedAt    *string     `json:"observed_at"`
}

// OneWayRequest is the JSON request body for POST /api/fares/one-way.
type OneWayRequest struct {
	Origin             string     `json:"origin"`
	Destination        string     `json:"destination"`
	DepartureDate      string     `json:"departure_date"`
	Adults             *int       `json:"adults,omitempty"`
	Children           *int       `json:"children,omitempty"`
	InfantsInSeat      *int       `json:"infants_in_seat,omitempty"`
	InfantsOnLap       *int       `json:"infants_on_lap,omitempty"`
	CabinClass         string     `json:"cabin_class,omitempty"`
	MaxStops           *int       `json:"max_stops,omitempty"`
	CheckedBags        *int       `json:"checked_bags,omitempty"`
	CarryOnBags        *int       `json:"carry_on_bags,omitempty"`
	MaxPrice           *int       `json:"max_price,omitempty"`
	DepartureTimeRange *TimeRange `json:"departure_time_range,omitempty"`
	AirlinesInclude    []string   `json:"airlines_include,omitempty"`
	AirlinesExclude    []string   `json:"airlines_exclude,omitempty"`
	AllowMixedCarriers *bool      `json:"allow_mixed_carriers,omitempty"`
	AllowThirdParty    *bool      `json:"allow_third_party,omitempty"`
	Market             string     `json:"market,omitempty"`
}

// RoundTripRequest is the JSON request body for POST /api/fares/round-trip.
type RoundTripRequest struct {
	Origin             string     `json:"origin"`
	Destination        string     `json:"destination"`
	DepartureDate      string     `json:"departure_date"`
	ReturnDate         string     `json:"return_date"`
	Adults             *int       `json:"adults,omitempty"`
	Children           *int       `json:"children,omitempty"`
	InfantsInSeat      *int       `json:"infants_in_seat,omitempty"`
	InfantsOnLap       *int       `json:"infants_on_lap,omitempty"`
	CabinClass         string     `json:"cabin_class,omitempty"`
	MaxStops           *int       `json:"max_stops,omitempty"`
	CheckedBags        *int       `json:"checked_bags,omitempty"`
	CarryOnBags        *int       `json:"carry_on_bags,omitempty"`
	MaxPrice           *int       `json:"max_price,omitempty"`
	DepartureTimeRange *TimeRange `json:"departure_time_range,omitempty"`
	ReturnTimeRange    *TimeRange `json:"return_time_range,omitempty"`
	AirlinesInclude    []string   `json:"airlines_include,omitempty"`
	AirlinesExclude    []string   `json:"airlines_exclude,omitempty"`
	AllowMixedCarriers *bool      `json:"allow_mixed_carriers,omitempty"`
	AllowThirdParty    *bool      `json:"allow_third_party,omitempty"`
	Market             string     `json:"market,omitempty"`
}

// SearchLegInput defines one ordered leg in a [FareSearchRequest].
type SearchLegInput struct {
	Origin             string     `json:"origin"`
	Destination        string     `json:"destination"`
	DepartureDate      string     `json:"departure_date"`
	MaxStops           *int       `json:"max_stops,omitempty"`
	DepartureTimeRange *TimeRange `json:"departure_time_range,omitempty"`
}

// FareSearchRequest is the JSON request body for POST /api/fares/search
// (1 to 4 ordered legs, or top-level origin/destination shorthand).
type FareSearchRequest struct {
	Legs               []SearchLegInput `json:"legs,omitempty"`
	Origin             string           `json:"origin,omitempty"`
	Destination        string           `json:"destination,omitempty"`
	DepartureDate      string           `json:"departure_date,omitempty"`
	ReturnDate         string           `json:"return_date,omitempty"`
	MaxStops           *int             `json:"max_stops,omitempty"`
	DepartureTimeRange *TimeRange       `json:"departure_time_range,omitempty"`
	ReturnTimeRange    *TimeRange       `json:"return_time_range,omitempty"`
	Adults             *int             `json:"adults,omitempty"`
	Children           *int             `json:"children,omitempty"`
	InfantsInSeat      *int             `json:"infants_in_seat,omitempty"`
	InfantsOnLap       *int             `json:"infants_on_lap,omitempty"`
	CabinClass         string           `json:"cabin_class,omitempty"`
	CheckedBags        *int             `json:"checked_bags,omitempty"`
	CarryOnBags        *int             `json:"carry_on_bags,omitempty"`
	MaxPrice           *int             `json:"max_price,omitempty"`
	AirlinesInclude    []string         `json:"airlines_include,omitempty"`
	AirlinesExclude    []string         `json:"airlines_exclude,omitempty"`
	AllowMixedCarriers *bool            `json:"allow_mixed_carriers,omitempty"`
	AllowThirdParty    *bool            `json:"allow_third_party,omitempty"`
	Market             string           `json:"market,omitempty"`
}

// SearchLeg echoes a requested leg in [MultiLegSearchResponse].
type SearchLeg struct {
	Origin        string `json:"origin"`
	Destination   string `json:"destination"`
	DepartureDate string `json:"departure_date"`
}

// SearchItinerary is a complete multi-leg itinerary returned by POST /api/fares/search.
type SearchItinerary struct {
	Price            Price             `json:"price"`
	Legs             []Leg             `json:"legs"`
	CabinClass       *string           `json:"cabin_class,omitempty"`
	Bags             *BaggageAllowance `json:"bags,omitempty"`
	BaggagePricing   *BaggagePricing   `json:"baggage_pricing,omitempty"`
	HasMixedCarriers *bool             `json:"has_mixed_carriers,omitempty"`
	IgnavID          *string           `json:"ignav_id,omitempty"`
}

// MultiLegSearchResponse is returned by POST /api/fares/search.
type MultiLegSearchResponse struct {
	Legs        []SearchLeg       `json:"legs"`
	Itineraries []SearchItinerary `json:"itineraries"`
	ObservedAt  *string           `json:"observed_at"`
}

// DepartureDateRange defines an inclusive window of 1 to 31 departure dates (YYYY-MM-DD).
type DepartureDateRange struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

// CheapestDatesRequest is the JSON request body for POST /api/fares/cheapest-dates.
// See the [cheapest-dates guide] for window limits and filter rules.
//
// [cheapest-dates guide]: https://ignav.com/docs/cheapest-dates
type CheapestDatesRequest struct {
	Origin             string             `json:"origin"`
	Destination        string             `json:"destination"`
	DepartureDateRange DepartureDateRange `json:"departure_date_range"`
	StayDays           *int               `json:"stay_days,omitempty"`
	Adults             *int               `json:"adults,omitempty"`
	Children           *int               `json:"children,omitempty"`
	InfantsInSeat      *int               `json:"infants_in_seat,omitempty"`
	InfantsOnLap       *int               `json:"infants_on_lap,omitempty"`
	CabinClass         string             `json:"cabin_class,omitempty"`
	MaxStops           *int               `json:"max_stops,omitempty"`
	CarryOnBags        *int               `json:"carry_on_bags,omitempty"`
	CheckedBags        *int               `json:"checked_bags,omitempty"`
	MaxPrice           *int               `json:"max_price,omitempty"`
	DepartureTimeRange *TimeRange         `json:"departure_time_range,omitempty"`
	ReturnTimeRange    *TimeRange         `json:"return_time_range,omitempty"`
	Market             string             `json:"market,omitempty"`
}

// CheapestDate is one departure date entry returned by POST /api/fares/cheapest-dates.
// Status is "priced" when a qualifying quote was found or "no_price" when Price is nil.
type CheapestDate struct {
	DepartureDate string  `json:"departure_date"`
	ReturnDate    *string `json:"return_date,omitempty"`
	Price         *Price  `json:"price"`
	Status        string  `json:"status"`
}

// CheapestDatesResponse is returned by POST /api/fares/cheapest-dates.
type CheapestDatesResponse struct {
	Origin      string         `json:"origin"`
	Destination string         `json:"destination"`
	Dates       []CheapestDate `json:"dates"`
	ObservedAt  *string        `json:"observed_at,omitempty"`
}

// BookingLinksRequest is the JSON request body for POST /api/fares/booking-links.
// Pass IgnavID (preferred) or manual flight details, but never both.
// See the [booking links guide] for details.
//
// [booking links guide]: https://ignav.com/docs/booking-links
type BookingLinksRequest struct {
	IgnavID             string `json:"ignav_id,omitempty"`
	Origin              string `json:"origin,omitempty"`
	Destination         string `json:"destination,omitempty"`
	DepartureDate       string `json:"departure_date,omitempty"`
	OutboundCarrierCode string `json:"outbound_carrier_code,omitempty"`
	OutboundFlightNum   string `json:"outbound_flight_number,omitempty"`
	ReturnDate          string `json:"return_date,omitempty"`
	InboundCarrierCode  string `json:"inbound_carrier_code,omitempty"`
	InboundFlightNum    string `json:"inbound_flight_number,omitempty"`
	Adults              *int   `json:"adults,omitempty"`
	Children            *int   `json:"children,omitempty"`
	InfantsInSeat       *int   `json:"infants_in_seat,omitempty"`
	InfantsOnLap        *int   `json:"infants_on_lap,omitempty"`
	Market              string `json:"market,omitempty"`
	AllowThirdParty     *bool  `json:"allow_third_party,omitempty"`
}

// BookingLink represents one airline or third-party booking URL option.
type BookingLink struct {
	ProviderName   string          `json:"provider_name"`
	ProviderType   *string         `json:"provider_type,omitempty"`
	Specificity    *string         `json:"specificity,omitempty"`
	FareName       *string         `json:"fare_name,omitempty"`
	Price          *Price          `json:"price,omitempty"`
	BaggagePricing *BaggagePricing `json:"baggage_pricing,omitempty"`
	URL            string          `json:"url"`
}

// BookingOption groups booking links covering a subset or all legs of an itinerary.
// One-way and round-trip lookups populate Legs (e.g. ["outbound"]); multi-leg
// search lookups populate zero-based LegIndexes.
type BookingOption struct {
	Legs       []string      `json:"legs,omitempty"`
	LegIndexes []int         `json:"leg_indexes,omitempty"`
	Links      []BookingLink `json:"links"`
}

// BookingItinerary describes the itinerary echoed in [BookingLinksResponse].
// One-way and round-trip responses populate Outbound (and optionally Inbound);
// multi-leg responses populate Legs.
type BookingItinerary struct {
	Price            Price             `json:"price"`
	Outbound         *Leg              `json:"outbound,omitempty"`
	Inbound          *Leg              `json:"inbound,omitempty"`
	Legs             []Leg             `json:"legs,omitempty"`
	CabinClass       *string           `json:"cabin_class,omitempty"`
	Bags             *BaggageAllowance `json:"bags,omitempty"`
	BaggagePricing   *BaggagePricing   `json:"baggage_pricing,omitempty"`
	HasMixedCarriers *bool             `json:"has_mixed_carriers,omitempty"`
}

// BookingLinksResponse is returned by POST /api/fares/booking-links.
type BookingLinksResponse struct {
	Itinerary      BookingItinerary `json:"itinerary"`
	BookingOptions []BookingOption  `json:"booking_options"`
}

type errorEnvelope struct {
	Error APIError `json:"error"`
}

// APIError represents a structured error response returned by the Ignav API.
// Failed requests are never billed. See the [error reference] for error types,
// HTTP status codes, and retry guidance.
//
// [error reference]: https://ignav.com/docs/errors
type APIError struct {
	StatusCode int    `json:"-"`
	Type       string `json:"type"`
	Code       string `json:"code"`
	Message    string `json:"message"`
	Field      string `json:"field,omitempty"`
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e.Field != "" {
		return fmt.Sprintf("ignav API error (HTTP %d, %s/%s, field %q): %s", e.StatusCode, e.Type, e.Code, e.Field, e.Message)
	}
	if e.Type != "" || e.Code != "" {
		return fmt.Sprintf("ignav API error (HTTP %d, %s/%s): %s", e.StatusCode, e.Type, e.Code, e.Message)
	}
	return fmt.Sprintf("ignav API error (HTTP %d): %s", e.StatusCode, e.Message)
}

// Retryable reports whether the request may succeed if retried with backoff
// according to the [error reference]: HTTP 503 billing_period_unavailable and
// HTTP 424 unable_to_complete_request are retryable; HTTP 429
// monthly_spend_limit_reached and HTTP 424 unsupported_search are not.
//
// [error reference]: https://ignav.com/docs/errors
func (e *APIError) Retryable() bool {
	if e.StatusCode == 503 {
		return true
	}
	return e.StatusCode == 424 && e.Code == "unable_to_complete_request"
}
