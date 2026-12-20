package ignav

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func strPtr(s string) *string { return &s }
func intPtr(i int) *int       { return &i }
func boolPtr(b bool) *bool    { return &b }

func TestClientHealthUnauthenticated(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/health" {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("X-Api-Key"); got != "" {
			t.Fatalf("expected no X-Api-Key on /api/health, got %q", got)
		}
		if !strings.HasPrefix(r.Header.Get("User-Agent"), "ignav-cli/") {
			t.Fatalf("unexpected User-Agent: %q", r.Header.Get("User-Agent"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"release":"2026-12-20.1"}`))
	}))
	defer srv.Close()

	c := NewClient("", WithBaseURL(srv.URL), WithTimeout(5*time.Second))
	resp, err := c.Health(context.Background())
	if err != nil {
		t.Fatalf("Health failed: %v", err)
	}
	if !resp.Ok || resp.Release != "2026-12-20.1" {
		t.Fatalf("unexpected health response: %+v", resp)
	}
}

func TestClientMissingAPIKey(t *testing.T) {
	c := NewClient("", WithBaseURL("http://127.0.0.1:1"))
	_, err := c.SearchAirports(context.Background(), "SFO", 5)
	if !errors.Is(err, ErrMissingAPIKey) {
		t.Fatalf("expected ErrMissingAPIKey, got %v", err)
	}
}

func TestClientSearchAirports(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/airports" {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("X-Api-Key") != "test-key" {
			t.Fatalf("unexpected API key %q", r.Header.Get("X-Api-Key"))
		}
		if r.URL.Query().Get("q") != "San Francisco" || r.URL.Query().Get("limit") != "5" {
			t.Fatalf("unexpected query: %s", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[
			{"code":"SFO","name":"San Francisco International Airport","city":"San Francisco","country":"United States"},
			{"code":"OAK","name":"Oakland International Airport","city":"Oakland","country":"United States"}
		]`))
	}))
	defer srv.Close()

	c := NewClient("test-key", WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))
	airports, err := c.SearchAirports(context.Background(), "San Francisco", 5)
	if err != nil {
		t.Fatalf("SearchAirports failed: %v", err)
	}
	if len(airports) != 2 || airports[0].Code != "SFO" || airports[1].Code != "OAK" {
		t.Fatalf("unexpected airports: %+v", airports)
	}
}

func TestClientOneWayRoundTripAndSearchFares(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Key") != "sk_test" {
			t.Fatalf("missing key")
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Fatalf("expected JSON content-type, got %q", r.Header.Get("Content-Type"))
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/fares/one-way":
			var body OneWayRequest
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode one-way: %v", err)
			}
			if body.Origin != "SFO" || body.Destination != "JFK" || body.MaxStops == nil || *body.MaxStops != 0 {
				t.Fatalf("unexpected one-way body: %+v", body)
			}
			_, _ = w.Write([]byte(`{
				"origin":"SFO","destination":"JFK","departure_date":"2027-02-15",
				"observed_at":"2026-12-20T10:00:00Z",
				"itineraries":[{
					"price":{"amount":219,"currency":"USD","status":"verified"},
					"outbound":{
						"carrier":"UA","duration_minutes":335,
						"segments":[{
							"marketing_carrier_code":"UA","flight_number":"512",
							"operating_carrier_name":"United Airlines",
							"departure_airport":"SFO","departure_time_local":"2027-02-15T08:15:00",
							"departure_timezone":"America/Los_Angeles","departure_time_utc":"2027-02-15T16:15:00Z",
							"arrival_airport":"JFK","arrival_time_local":"2027-02-15T16:50:00",
							"arrival_timezone":"America/New_York","arrival_time_utc":"2027-02-15T21:50:00Z",
							"duration_minutes":335,"aircraft":"Boeing 757-200"
						}]
					},
					"cabin_class":"economy",
					"bags":{"carry_on":1,"checked":0},
					"baggage_pricing":{"carry_on_bags":1,"checked_bags":0,"status":"reported_included"},
					"has_mixed_carriers":false,
					"ignav_id":"id_oneway_1"
				}]
			}`))
		case "/api/fares/round-trip":
			var body RoundTripRequest
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode round-trip: %v", err)
			}
			if body.ReturnDate != "2027-02-22" {
				t.Fatalf("unexpected return_date: %s", body.ReturnDate)
			}
			_, _ = w.Write([]byte(`{
				"origin":"SFO","destination":"JFK","departure_date":"2027-02-15","return_date":"2027-02-22",
				"observed_at":"2026-12-20T10:05:00Z",
				"itineraries":[{
					"price":{"amount":389.50,"currency":"USD","status":"verified"},
					"outbound":{
						"carrier":"DL","duration_minutes":340,
						"segments":[{
							"marketing_carrier_code":"DL","flight_number":"401",
							"operating_carrier_name":"Delta Air Lines",
							"departure_airport":"SFO","departure_time_local":"2027-02-15T07:00:00",
							"departure_timezone":"America/Los_Angeles","departure_time_utc":"2027-02-15T15:00:00Z",
							"arrival_airport":"JFK","arrival_time_local":"2027-02-15T15:40:00",
							"arrival_timezone":"America/New_York","arrival_time_utc":"2027-02-15T20:40:00Z",
							"duration_minutes":340,"aircraft":"Boeing 767-300"
						}]
					},
					"inbound":{
						"carrier":"DL","duration_minutes":385,
						"segments":[{
							"marketing_carrier_code":"DL","flight_number":"402",
							"operating_carrier_name":"Delta Air Lines",
							"departure_airport":"JFK","departure_time_local":"2027-02-22T17:30:00",
							"departure_timezone":"America/New_York","departure_time_utc":"2027-02-22T22:30:00Z",
							"arrival_airport":"SFO","arrival_time_local":"2027-02-22T20:55:00",
							"arrival_timezone":"America/Los_Angeles","arrival_time_utc":"2027-02-23T04:55:00Z",
							"duration_minutes":385,"aircraft":"Boeing 767-300"
						}]
					},
					"cabin_class":"economy",
					"ignav_id":"id_rt_1"
				}]
			}`))
		case "/api/fares/search":
			var body FareSearchRequest
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode search: %v", err)
			}
			if len(body.Legs) != 2 {
				t.Fatalf("expected 2 legs, got %d", len(body.Legs))
			}
			_, _ = w.Write([]byte(`{
				"legs":[
					{"origin":"SFO","destination":"JFK","departure_date":"2027-02-18"},
					{"origin":"BOS","destination":"SFO","departure_date":"2027-02-25"}
				],
				"observed_at":"2026-12-20T10:10:00Z",
				"itineraries":[{
					"price":{"amount":455,"currency":"USD","status":"verified"},
					"legs":[
						{"carrier":"B6","duration_minutes":330,"segments":[{"marketing_carrier_code":"B6","flight_number":"16","operating_carrier_name":"JetBlue","departure_airport":"SFO","departure_time_local":"2027-02-18T09:00:00","departure_timezone":"America/Los_Angeles","departure_time_utc":"2027-02-18T17:00:00Z","arrival_airport":"JFK","arrival_time_local":"2027-02-18T17:30:00","arrival_timezone":"America/New_York","arrival_time_utc":"2027-02-18T22:30:00Z","duration_minutes":330,"aircraft":"Airbus A321"}]},
						{"carrier":"B6","duration_minutes":390,"segments":[{"marketing_carrier_code":"B6","flight_number":"133","operating_carrier_name":"JetBlue","departure_airport":"BOS","departure_time_local":"2027-02-25T16:00:00","departure_timezone":"America/New_York","departure_time_utc":"2027-02-25T21:00:00Z","arrival_airport":"SFO","arrival_time_local":"2027-02-25T19:30:00","arrival_timezone":"America/Los_Angeles","arrival_time_utc":"2027-02-26T03:30:00Z","duration_minutes":390,"aircraft":"Airbus A321"}]}
					],
					"cabin_class":"economy",
					"ignav_id":"id_multi_1"
				}]
			}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	c := NewClient("sk_test", WithBaseURL(srv.URL))

	ow, err := c.OneWay(context.Background(), OneWayRequest{
		Origin:        "SFO",
		Destination:   "JFK",
		DepartureDate: "2027-02-15",
		MaxStops:      intPtr(0),
		CarryOnBags:   intPtr(1),
	})
	if err != nil {
		t.Fatalf("OneWay: %v", err)
	}
	if len(ow.Itineraries) != 1 || ow.Itineraries[0].IgnavID != "id_oneway_1" {
		t.Fatalf("unexpected one-way resp: %+v", ow)
	}
	if ow.Itineraries[0].Outbound.Stops() != 0 {
		t.Fatalf("expected 0 stops")
	}

	rt, err := c.RoundTrip(context.Background(), RoundTripRequest{
		Origin:        "SFO",
		Destination:   "JFK",
		DepartureDate: "2027-02-15",
		ReturnDate:    "2027-02-22",
	})
	if err != nil {
		t.Fatalf("RoundTrip: %v", err)
	}
	if len(rt.Itineraries) != 1 || rt.Itineraries[0].Inbound == nil {
		t.Fatalf("unexpected round-trip resp: %+v", rt)
	}

	ms, err := c.SearchFares(context.Background(), FareSearchRequest{
		Legs: []SearchLegInput{
			{Origin: "SFO", Destination: "JFK", DepartureDate: "2027-02-18"},
			{Origin: "BOS", Destination: "SFO", DepartureDate: "2027-02-25"},
		},
	})
	if err != nil {
		t.Fatalf("SearchFares: %v", err)
	}
	if len(ms.Itineraries) != 1 || len(ms.Itineraries[0].Legs) != 2 {
		t.Fatalf("unexpected multi-leg resp: %+v", ms)
	}
}

func TestClientCheapestDatesAndBookingLinks(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/fares/cheapest-dates":
			var body CheapestDatesRequest
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode cheapest-dates: %v", err)
			}
			if body.DepartureDateRange.Start != "2027-02-01" || body.StayDays == nil || *body.StayDays != 7 {
				t.Fatalf("unexpected cheapest-dates request: %+v", body)
			}
			_, _ = w.Write([]byte(`{
				"origin":"SFO","destination":"JFK",
				"observed_at":"2026-12-20T10:15:00Z",
				"dates":[
					{"departure_date":"2027-02-01","return_date":"2027-02-08","price":{"amount":310,"currency":"USD","status":"unverified"},"status":"priced"},
					{"departure_date":"2027-02-02","return_date":"2027-02-09","price":null,"status":"no_price"}
				]
			}`))
		case "/api/fares/booking-links":
			var body BookingLinksRequest
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode booking-links: %v", err)
			}
			if body.IgnavID != "id_oneway_1" {
				t.Fatalf("unexpected booking-links req: %+v", body)
			}
			_, _ = w.Write([]byte(`{
				"itinerary":{
					"price":{"amount":219,"currency":"USD","status":"verified"},
					"outbound":{"carrier":"UA","duration_minutes":335,"segments":[]},
					"cabin_class":"economy"
				},
				"booking_options":[{
					"legs":["outbound"],
					"links":[{
						"provider_name":"United Airlines",
						"provider_type":"airline",
						"specificity":"exact_flight",
						"fare_name":"Economy",
						"price":{"amount":219,"currency":"USD","status":"verified"},
						"url":"https://www.united.com/en/us/fsr/choose-flights"
					}]
				}]
			}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	c := NewClient("sk_test", WithBaseURL(srv.URL))
	cal, err := c.CheapestDates(context.Background(), CheapestDatesRequest{
		Origin:             "SFO",
		Destination:        "JFK",
		DepartureDateRange: DepartureDateRange{Start: "2027-02-01", End: "2027-02-02"},
		StayDays:           intPtr(7),
	})
	if err != nil {
		t.Fatalf("CheapestDates: %v", err)
	}
	if len(cal.Dates) != 2 || cal.Dates[0].Price == nil || cal.Dates[1].Price != nil {
		t.Fatalf("unexpected calendar response: %+v", cal)
	}

	links, err := c.BookingLinks(context.Background(), BookingLinksRequest{IgnavID: "id_oneway_1"})
	if err != nil {
		t.Fatalf("BookingLinks: %v", err)
	}
	if len(links.BookingOptions) != 1 || links.BookingOptions[0].Links[0].ProviderName != "United Airlines" {
		t.Fatalf("unexpected booking links: %+v", links)
	}
}

func TestClientAPIErrorsAndRetryable(t *testing.T) {
	cases := []struct {
		name      string
		status    int
		body      string
		wantRetry bool
		wantSub   string
	}{
		{
			name:      "400 field error",
			status:    400,
			body:      `{"error":{"type":"invalid_request","code":"invalid_airport_code","message":"origin must be a supported 3-letter code","field":"origin"}}`,
			wantRetry: false,
			wantSub:   `field "origin"`,
		},
		{
			name:      "424 retryable",
			status:    424,
			body:      `{"error":{"type":"upstream_error","code":"unable_to_complete_request","message":"temporary failure"}}`,
			wantRetry: true,
			wantSub:   "unable_to_complete_request",
		},
		{
			name:      "424 unsupported_search non-retryable",
			status:    424,
			body:      `{"error":{"type":"upstream_error","code":"unsupported_search","message":"date out of range"}}`,
			wantRetry: false,
			wantSub:   "unsupported_search",
		},
		{
			name:      "429 spend limit non-retryable",
			status:    429,
			body:      `{"error":{"type":"billing_error","code":"monthly_spend_limit_reached","message":"spend cap reached"}}`,
			wantRetry: false,
			wantSub:   "monthly_spend_limit_reached",
		},
		{
			name:      "503 retryable",
			status:    503,
			body:      `{"error":{"type":"billing_error","code":"billing_period_unavailable","message":"retry shortly"}}`,
			wantRetry: true,
			wantSub:   "billing_period_unavailable",
		},
		{
			name:      "plain text error",
			status:    502,
			body:      "Bad Gateway",
			wantRetry: false,
			wantSub:   "Bad Gateway",
		},
		{
			name:      "empty error body",
			status:    500,
			body:      "",
			wantRetry: false,
			wantSub:   "Internal Server Error",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			c := NewClient("sk_test", WithBaseURL(srv.URL))
			_, err := c.Health(context.Background())
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("expected *APIError, got %T: %v", err, err)
			}
			if apiErr.StatusCode != tc.status {
				t.Fatalf("status=%d want %d", apiErr.StatusCode, tc.status)
			}
			if apiErr.Retryable() != tc.wantRetry {
				t.Fatalf("Retryable()=%v want %v", apiErr.Retryable(), tc.wantRetry)
			}
			if !strings.Contains(apiErr.Error(), tc.wantSub) {
				t.Fatalf("Error()=%q does not contain %q", apiErr.Error(), tc.wantSub)
			}
		})
	}
}

func TestClientDecodeErrorAndLegStops(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`not-json`))
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL}
	_, err := c.Health(context.Background())
	if err == nil || !strings.Contains(err.Error(), "decode response") {
		t.Fatalf("expected decode error, got %v", err)
	}

	if got := (Leg{}).Stops(); got != 0 {
		t.Fatalf("empty leg stops=%d", got)
	}
	if got := (Leg{Segments: make([]Segment, 3)}).Stops(); got != 2 {
		t.Fatalf("3-segment leg stops=%d", got)
	}
}
