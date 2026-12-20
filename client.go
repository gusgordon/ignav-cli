package ignav

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// DefaultTimeout is the default HTTP client timeout for fare searches and calendar requests.
const DefaultTimeout = 60 * time.Second

// Client calls the [Ignav] REST API using only the Go standard library.
//
// Construct a client with [NewClient]. The zero value is not valid; set at
// least BaseURL and HTTPClient or use [NewClient].
//
// [Ignav]: https://ignav.com
type Client struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
	UserAgent  string
}

// ClientOption configures a [Client].
type ClientOption func(*Client)

// WithBaseURL overrides the API base URL (default [DefaultBaseURL]).
func WithBaseURL(baseURL string) ClientOption {
	return func(c *Client) {
		if baseURL != "" {
			c.BaseURL = strings.TrimRight(baseURL, "/")
		}
	}
}

// WithHTTPClient sets a custom *http.Client for requests.
func WithHTTPClient(hc *http.Client) ClientOption {
	return func(c *Client) {
		if hc != nil {
			c.HTTPClient = hc
		}
	}
}

// WithTimeout sets the timeout on the client's HTTPClient.
func WithTimeout(d time.Duration) ClientOption {
	return func(c *Client) {
		if d > 0 {
			c.HTTPClient.Timeout = d
		}
	}
}

// NewClient creates a new Ignav API client with the given API key.
// Pass an empty apiKey when calling only the unauthenticated [Client.Health] endpoint.
// See the [Ignav quickstart] to obtain an API key.
//
// [Ignav quickstart]: https://ignav.com/docs/quickstart
func NewClient(apiKey string, opts ...ClientOption) *Client {
	c := &Client{
		BaseURL: DefaultBaseURL,
		APIKey:  strings.TrimSpace(apiKey),
		HTTPClient: &http.Client{
			Timeout: DefaultTimeout,
		},
		UserAgent: "ignav-cli/" + Version,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	return c
}

// Health checks API availability via GET /api/health.
// No API key is required and health checks are unmetered.
func (c *Client) Health(ctx context.Context) (*HealthResponse, error) {
	var resp HealthResponse
	if err := c.do(ctx, http.MethodGet, "/api/health", nil, false, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SearchAirports resolves a place name, city, country, or code into concrete
// 3-letter IATA airport codes via GET /api/airports.
// Set limit to 0 to use the server default (10; maximum 20).
// See the [Ignav API reference] for details.
//
// [Ignav API reference]: https://ignav.com/docs/api-reference
func (c *Client) SearchAirports(ctx context.Context, query string, limit int) ([]Airport, error) {
	params := url.Values{}
	params.Set("q", query)
	if limit > 0 {
		params.Set("limit", strconv.Itoa(limit))
	}
	var resp []Airport
	if err := c.do(ctx, http.MethodGet, "/api/airports?"+params.Encode(), nil, true, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// OneWay searches one-way flights for one departure date via POST /api/fares/one-way.
// See the [Ignav API reference] for supported filter fields.
//
// [Ignav API reference]: https://ignav.com/docs/api-reference
func (c *Client) OneWay(ctx context.Context, req OneWayRequest) (*FareSearchResponse, error) {
	var resp FareSearchResponse
	if err := c.do(ctx, http.MethodPost, "/api/fares/one-way", req, true, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RoundTrip searches round-trip flights via POST /api/fares/round-trip.
// Choose a returned itinerary and pass its IgnavID to [Client.BookingLinks].
func (c *Client) RoundTrip(ctx context.Context, req RoundTripRequest) (*FareSearchResponse, error) {
	var resp FareSearchResponse
	if err := c.do(ctx, http.MethodPost, "/api/fares/round-trip", req, true, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SearchFares searches 1 to 4 ordered flight legs (including open-jaw and
// multi-city trips) via POST /api/fares/search.
func (c *Client) SearchFares(ctx context.Context, req FareSearchRequest) (*MultiLegSearchResponse, error) {
	var resp MultiLegSearchResponse
	if err := c.do(ctx, http.MethodPost, "/api/fares/search", req, true, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CheapestDates compares the lowest available fares across an inclusive window
// of 1 to 31 departure dates via POST /api/fares/cheapest-dates.
// Each successful call counts as one request regardless of date count.
// See the [cheapest-dates guide] and [Ignav pricing].
//
// [cheapest-dates guide]: https://ignav.com/docs/cheapest-dates
// [Ignav pricing]: https://ignav.com/pricing
func (c *Client) CheapestDates(ctx context.Context, req CheapestDatesRequest) (*CheapestDatesResponse, error) {
	var resp CheapestDatesResponse
	if err := c.do(ctx, http.MethodPost, "/api/fares/cheapest-dates", req, true, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// BookingLinks retrieves direct airline (and optionally third-party agency)
// booking URLs for an itinerary via POST /api/fares/booking-links.
// Pass an IgnavID from a prior fare search or manual flight details.
// See the [booking links guide] for details.
//
// [booking links guide]: https://ignav.com/docs/booking-links
func (c *Client) BookingLinks(ctx context.Context, req BookingLinksRequest) (*BookingLinksResponse, error) {
	var resp BookingLinksResponse
	if err := c.do(ctx, http.MethodPost, "/api/fares/booking-links", req, true, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ErrMissingAPIKey is returned when an authenticated endpoint is called without an API key.
var ErrMissingAPIKey = errors.New("missing API key: set IGNAV_API_KEY or pass --api-key (get a free key at https://ignav.com/docs/quickstart)")

func (c *Client) do(ctx context.Context, method, path string, body any, requireAuth bool, out any) error {
	if requireAuth && c.APIKey == "" {
		return ErrMissingAPIKey
	}
	base := strings.TrimRight(c.BaseURL, "/")
	if base == "" {
		base = DefaultBaseURL
	}
	var reqBody io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode request: %w", err)
		}
		reqBody = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, base+path, reqBody)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if requireAuth {
		req.Header.Set("X-Api-Key", c.APIKey)
	}

	hc := c.HTTPClient
	if hc == nil {
		hc = http.DefaultClient
	}
	resp, err := hc.Do(req)
	if err != nil {
		return fmt.Errorf("request %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var env errorEnvelope
		if json.Unmarshal(raw, &env) == nil && (env.Error.Message != "" || env.Error.Code != "") {
			env.Error.StatusCode = resp.StatusCode
			return &env.Error
		}
		msg := strings.TrimSpace(string(raw))
		if msg == "" {
			msg = http.StatusText(resp.StatusCode)
		}
		return &APIError{
			StatusCode: resp.StatusCode,
			Message:    msg,
		}
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}
