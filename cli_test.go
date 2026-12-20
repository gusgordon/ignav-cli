package ignav

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func mockIgnavServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/health":
			_, _ = w.Write([]byte(`{"ok":true,"release":"2026.12.20"}`))
		case "/api/airports":
			if r.URL.Query().Get("q") == "empty" {
				_, _ = w.Write([]byte(`[]`))
				return
			}
			_, _ = w.Write([]byte(`[
				{"code":"SFO","name":"San Francisco International Airport","city":"San Francisco","country":"United States"},
				{"code":"SJC","name":"Norman Y. Mineta San Jose International Airport","city":"San Jose","country":"United States"}
			]`))
		case "/api/fares/one-way":
			var req OneWayRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Fatalf("decode one-way: %v", err)
			}
			if req.Destination == "ZZZ" {
				_, _ = w.Write([]byte(`{"origin":"SFO","destination":"ZZZ","departure_date":"2027-02-15","itineraries":[],"observed_at":null}`))
				return
			}
			_, _ = w.Write([]byte(`{
				"origin":"SFO","destination":"JFK","departure_date":"2027-02-15",
				"observed_at":"2026-12-20T12:00:00Z",
				"itineraries":[
					{
						"price":{"amount":249,"currency":"USD","status":"verified"},
						"outbound":{
							"carrier":"UA","duration_minutes":330,
							"segments":[{
								"marketing_carrier_code":"UA","flight_number":"101",
								"operating_carrier_name":"United Airlines",
								"departure_airport":"SFO","departure_time_local":"2027-02-15T08:00:00",
								"departure_timezone":"America/Los_Angeles","departure_time_utc":"2027-02-15T16:00:00Z",
								"arrival_airport":"JFK","arrival_time_local":"2027-02-15T16:30:00",
								"arrival_timezone":"America/New_York","arrival_time_utc":"2027-02-15T21:30:00Z",
								"duration_minutes":330,"aircraft":"Boeing 757-200"
							}]
						},
						"cabin_class":"economy",
						"baggage_pricing":{"carry_on_bags":1,"checked_bags":0,"status":"estimated"},
						"ignav_id":"ow_123"
					},
					{
						"price":{"amount":299.50,"currency":"USD","status":"verified"},
						"outbound":{
							"duration_minutes":455,
							"segments":[
								{
									"marketing_carrier_code":"AS","flight_number":"20",
									"operating_carrier_name":"Alaska Airlines",
									"departure_airport":"SFO","departure_time_local":"2027-02-15T09:00:00",
									"departure_timezone":"America/Los_Angeles","departure_time_utc":"2027-02-15T17:00:00Z",
									"arrival_airport":"SEA","arrival_time_local":"2027-02-15T11:10:00",
									"arrival_timezone":"America/Los_Angeles","arrival_time_utc":"2027-02-15T19:10:00Z",
									"duration_minutes":130,"aircraft":"Boeing 737-900"
								},
								{
									"marketing_carrier_code":"AS","flight_number":"22",
									"operating_carrier_name":"Alaska Airlines",
									"departure_airport":"SEA","departure_time_local":"2027-02-15T12:15:00",
									"departure_timezone":"America/Los_Angeles","departure_time_utc":"2027-02-15T20:15:00Z",
									"arrival_airport":"JFK","arrival_time_local":"2027-02-15T20:35:00",
									"arrival_timezone":"America/New_York","arrival_time_utc":"2027-02-16T01:35:00Z",
									"duration_minutes":320,"aircraft":"Boeing 737 MAX 9"
								}
							]
						},
						"cabin_class":"economy",
						"ignav_id":"ow_456"
					}
				]
			}`))
		case "/api/fares/round-trip":
			_, _ = w.Write([]byte(`{
				"origin":"SFO","destination":"JFK","departure_date":"2027-02-15","return_date":"2027-02-22",
				"observed_at":"2026-12-20T12:00:00Z",
				"itineraries":[{
					"price":{"amount":412,"currency":"USD","status":"verified"},
					"outbound":{"carrier":"DL","duration_minutes":335,"segments":[{"marketing_carrier_code":"DL","flight_number":"401","operating_carrier_name":"Delta","departure_airport":"SFO","departure_time_local":"2027-02-15T07:30:00","departure_timezone":"America/Los_Angeles","departure_time_utc":"2027-02-15T15:30:00Z","arrival_airport":"JFK","arrival_time_local":"2027-02-15T16:05:00","arrival_timezone":"America/New_York","arrival_time_utc":"2027-02-15T21:05:00Z","duration_minutes":335,"aircraft":"767"}]},
					"inbound":{"carrier":"DL","duration_minutes":390,"segments":[{"marketing_carrier_code":"DL","flight_number":"402","operating_carrier_name":"Delta","departure_airport":"JFK","departure_time_local":"2027-02-22T18:00:00","departure_timezone":"America/New_York","departure_time_utc":"2027-02-22T23:00:00Z","arrival_airport":"SFO","arrival_time_local":"2027-02-22T21:30:00","arrival_timezone":"America/Los_Angeles","arrival_time_utc":"2027-02-23T05:30:00Z","duration_minutes":390,"aircraft":"767"}]},
					"cabin_class":"economy",
					"baggage_pricing":{"carry_on_bags":2,"checked_bags":1,"status":"estimated"},
					"ignav_id":"rt_789"
				}]
			}`))
		case "/api/fares/search":
			_, _ = w.Write([]byte(`{
				"legs":[
					{"origin":"SFO","destination":"JFK","departure_date":"2027-02-18"},
					{"origin":"BOS","destination":"SFO","departure_date":"2027-02-25"}
				],
				"observed_at":"2026-12-20T12:00:00Z",
				"itineraries":[{
					"price":{"amount":495,"currency":"USD","status":"verified"},
					"legs":[
						{"carrier":"B6","duration_minutes":330,"segments":[{"marketing_carrier_code":"B6","flight_number":"16","operating_carrier_name":"JetBlue","departure_airport":"SFO","departure_time_local":"2027-02-18T09:00:00","departure_timezone":null,"departure_time_utc":null,"arrival_airport":"JFK","arrival_time_local":"2027-02-18T17:30:00","arrival_timezone":null,"arrival_time_utc":null,"duration_minutes":330,"aircraft":null}]},
						{"carrier":"B6","duration_minutes":385,"segments":[{"marketing_carrier_code":"B6","flight_number":"133","operating_carrier_name":"JetBlue","departure_airport":"BOS","departure_time_local":"2027-02-25T16:00:00","departure_timezone":null,"departure_time_utc":null,"arrival_airport":"SFO","arrival_time_local":"2027-02-25T19:25:00","arrival_timezone":null,"arrival_time_utc":null,"duration_minutes":385,"aircraft":null}]}
					],
					"cabin_class":"economy",
					"baggage_pricing":{"carry_on_bags":1,"checked_bags":1,"status":"unknown"},
					"ignav_id":"ms_321"
				}]
			}`))
		case "/api/fares/cheapest-dates":
			var req CheapestDatesRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Fatalf("decode calendar: %v", err)
			}
			if req.Origin == "ERR" {
				w.WriteHeader(424)
				_, _ = w.Write([]byte(`{"error":{"type":"upstream_error","code":"unable_to_complete_request","message":"calendar incomplete"}}`))
				return
			}
			_, _ = w.Write([]byte(`{
				"origin":"SFO","destination":"JFK",
				"observed_at":"2026-12-20T12:00:00Z",
				"dates":[
					{"departure_date":"2027-02-01","return_date":"2027-02-08","price":{"amount":345,"currency":"USD","status":"unverified"},"status":"priced"},
					{"departure_date":"2027-02-02","return_date":"2027-02-09","price":{"amount":289,"currency":"USD","status":"unverified"},"status":"priced"},
					{"departure_date":"2027-02-03","return_date":"2027-02-10","price":null,"status":"no_price"}
				]
			}`))
		case "/api/fares/booking-links":
			var req BookingLinksRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Fatalf("decode links: %v", err)
			}
			if req.IgnavID == "ms_321" {
				_, _ = w.Write([]byte(`{
					"itinerary":{"price":{"amount":495,"currency":"USD","status":"verified"},"legs":[],"cabin_class":"economy"},
					"booking_options":[{
						"leg_indexes":[0,1],
						"links":[{
							"provider_name":"JetBlue",
							"provider_type":"airline",
							"specificity":"exact_flight",
							"fare_name":"Blue",
							"price":{"amount":495,"currency":"USD","status":"verified"},
							"baggage_pricing":{"carry_on_bags":1,"checked_bags":0,"status":"reported_included"},
							"url":"https://www.jetblue.com/booking"
						}]
					}]
				}`))
				return
			}
			if req.Origin != "" {
				// Manual placeholder response
				_, _ = w.Write([]byte(`{
					"itinerary":{"price":{"amount":0,"currency":"USD","status":"unverified"},"outbound":{"segments":[]}},
					"booking_options":[{
						"legs":["outbound"],
						"links":[{
							"provider_name":"United Airlines",
							"provider_type":"airline",
							"specificity":"search_results",
							"url":"https://www.united.com/en/us/fsr/choose-flights"
						}]
					}]
				}`))
				return
			}
			_, _ = w.Write([]byte(`{
				"itinerary":{
					"price":{"amount":249,"currency":"USD","status":"verified"},
					"outbound":{"carrier":"UA","duration_minutes":330,"segments":[]},
					"cabin_class":"economy",
					"baggage_pricing":{"carry_on_bags":1,"checked_bags":0,"status":"reported_included"}
				},
				"booking_options":[{
					"legs":["outbound"],
					"links":[{
						"provider_name":"United Airlines",
						"provider_type":"airline",
						"specificity":"exact_flight",
						"fare_name":"Economy",
						"price":{"amount":249,"currency":"USD","status":"verified"},
						"url":"https://www.united.com/en/us/fsr/choose-flights"
					}]
				}]
			}`))
		default:
			w.WriteHeader(404)
		}
	}))
}

func runCLI(env map[string]string, args ...string) (int, string, string) {
	var out, errBuf bytes.Buffer
	code := runWithEnv(context.Background(), args, &out, &errBuf, func(k string) string {
		return env[k]
	})
	return code, out.String(), errBuf.String()
}

func TestCLIHealthAndVersionAndHelp(t *testing.T) {
	srv := mockIgnavServer(t)
	defer srv.Close()

	code, out, errOut := runCLI(map[string]string{"IGNAV_BASE_URL": srv.URL}, "health")
	if code != 0 || errOut != "" || !strings.Contains(out, "ok=true release=2026.12.20") {
		t.Fatalf("health failed: code=%d out=%q err=%q", code, out, errOut)
	}

	code, out, _ = runCLI(map[string]string{"IGNAV_BASE_URL": srv.URL}, "health", "--json")
	if code != 0 || !strings.Contains(out, `"release": "2026.12.20"`) {
		t.Fatalf("health --json failed: code=%d out=%q", code, out)
	}

	code, out, _ = runCLI(nil, "--version")
	if code != 0 || !strings.Contains(out, "ignav ") {
		t.Fatalf("--version failed: code=%d out=%q", code, out)
	}

	code, out, _ = runCLI(nil, "version")
	if code != 0 || !strings.Contains(out, "ignav ") {
		t.Fatalf("version failed: code=%d out=%q", code, out)
	}

	code, out, _ = runCLI(nil, "help")
	if code != 0 || !strings.Contains(out, "Commands:") {
		t.Fatalf("help failed: code=%d out=%q", code, out)
	}

	code, _, errOut = runCLI(nil)
	if code != 2 || !strings.Contains(errOut, "Usage:") {
		t.Fatalf("no-args expected exit 2, got %d err=%q", code, errOut)
	}

	code, _, errOut = runCLI(nil, "bogus")
	if code != 2 || !strings.Contains(errOut, "unknown command") {
		t.Fatalf("unknown cmd expected exit 2, got %d err=%q", code, errOut)
	}
}

func TestCLIAirports(t *testing.T) {
	srv := mockIgnavServer(t)
	defer srv.Close()
	env := map[string]string{"IGNAV_API_KEY": "k_test", "IGNAV_BASE_URL": srv.URL}

	code, out, errOut := runCLI(env, "airports", "--q", "San Francisco", "--limit", "5")
	if code != 0 || errOut != "" || !strings.Contains(out, "SFO") || !strings.Contains(out, "SJC") {
		t.Fatalf("airports failed: code=%d out=%q err=%q", code, out, errOut)
	}

	code, out, _ = runCLI(env, "airports", "--json", "San", "Francisco")
	if code != 0 || !strings.Contains(out, `"code": "SFO"`) {
		t.Fatalf("airports positional --json failed: code=%d out=%q", code, out)
	}

	code, out, _ = runCLI(env, "airports", "--q", "San Francisco", "--json")
	if code != 0 || !strings.Contains(out, `"code": "SFO"`) {
		t.Fatalf("airports --q --json failed: code=%d out=%q", code, out)
	}

	code, out, _ = runCLI(env, "airports", "--q", "empty")
	if code != 0 || !strings.Contains(out, "No airports found") {
		t.Fatalf("airports empty failed: code=%d out=%q", code, out)
	}

	code, _, errOut = runCLI(env, "airports")
	if code != 2 || !strings.Contains(errOut, "--q") {
		t.Fatalf("airports missing --q expected exit 2, got %d err=%q", code, errOut)
	}
}

func TestCLIOneWayRoundTripAndSearch(t *testing.T) {
	srv := mockIgnavServer(t)
	defer srv.Close()
	env := map[string]string{"IGNAV_API_KEY": "k_test", "IGNAV_BASE_URL": srv.URL}

	// One-way full filter set + table view
	code, out, errOut := runCLI(env, "one-way",
		"--from", "sfo", "--to", "jfk", "--date", "2027-02-15",
		"--adults", "2", "--children", "1", "--cabin", "economy",
		"--max-stops", "1", "--carry-on-bags", "2", "--checked-bags", "1",
		"--max-price", "500", "--depart-hours", "6-12", "--arrive-hours", "14-23",
		"--include-airlines", "ua,as", "--exclude-airlines", "nk",
		"--no-mixed-carriers", "--allow-third-party", "--market", "us",
	)
	if code != 0 || errOut != "" {
		t.Fatalf("one-way failed: code=%d err=%q", code, errOut)
	}
	if !strings.Contains(out, "ow_123") || !strings.Contains(out, "nonstop") || !strings.Contains(out, "1 stop") || !strings.Contains(out, "bags(1c/0k:estimated)") {
		t.Fatalf("unexpected one-way output:\n%s", out)
	}

	// One-way with --limit 1 and --json global flag
	code, out, _ = runCLI(env, "one-way", "--from", "SFO", "--to", "JFK", "--date", "2027-02-15", "--limit", "1")
	if code != 0 || strings.Contains(out, "ow_456") {
		t.Fatalf("expected --limit 1 to omit ow_456:\n%s", out)
	}

	code, out, _ = runCLI(env, "--json", "one-way", "--from", "SFO", "--to", "JFK", "--date", "2027-02-15")
	if code != 0 || !strings.Contains(out, `"ignav_id": "ow_123"`) {
		t.Fatalf("global --json one-way failed: code=%d out=%q", code, out)
	}

	// Empty itineraries
	code, out, _ = runCLI(env, "one-way", "--from", "SFO", "--to", "ZZZ", "--date", "2027-02-15")
	if code != 0 || !strings.Contains(out, "No itineraries found") {
		t.Fatalf("empty itineraries failed: %s", out)
	}

	// Round-trip
	code, out, errOut = runCLI(env, "round-trip",
		"--from", "SFO", "--to", "JFK", "--date", "2027-02-15", "--return", "2027-02-22",
		"--depart-hours", "7", "--return-depart-hours", "16-20", "--return-arrive-hours", "18-23",
		"--no-mixed-carriers", "--allow-third-party",
	)
	if code != 0 || errOut != "" || !strings.Contains(out, "rt_789") || !strings.Contains(out, "2027-02-22") {
		t.Fatalf("round-trip failed: code=%d out=%q err=%q", code, out, errOut)
	}

	code, out, _ = runCLI(env, "round-trip", "--from", "SFO", "--to", "JFK", "--date", "2027-02-15", "--return", "2027-02-22", "--json")
	if code != 0 || !strings.Contains(out, `"return_date": "2027-02-22"`) {
		t.Fatalf("round-trip --json failed: code=%d out=%q", code, out)
	}

	// Multi-leg search
	code, out, errOut = runCLI(env, "search",
		"--leg", "SFO:JFK:2027-02-18", "--leg", "BOS:SFO:2027-02-25",
		"--max-stops", "0", "--no-mixed-carriers", "--allow-third-party",
	)
	if code != 0 || errOut != "" || !strings.Contains(out, "ms_321") || !strings.Contains(out, "BOS->SFO") {
		t.Fatalf("search failed: code=%d out=%q err=%q", code, out, errOut)
	}

	code, out, _ = runCLI(env, "search", "--leg", "SFO:JFK:2027-02-18", "--json")
	if code != 0 || !strings.Contains(out, `"ignav_id": "ms_321"`) {
		t.Fatalf("search --json failed: code=%d out=%q", code, out)
	}
}

func TestCLICalendarAndLinks(t *testing.T) {
	srv := mockIgnavServer(t)
	defer srv.Close()
	env := map[string]string{"IGNAV_API_KEY": "k_test", "IGNAV_BASE_URL": srv.URL}

	// Calendar with --dates range
	code, out, errOut := runCLI(env, "calendar",
		"--from", "SFO", "--to", "JFK", "--dates", "2027-02-01..2027-02-28",
		"--stay-days", "7", "--depart-hours", "6-12", "--return-depart-hours", "12-20",
	)
	if code != 0 || errOut != "" {
		t.Fatalf("calendar failed: code=%d err=%q", code, errOut)
	}
	if !strings.Contains(out, "Cheapest: 2027-02-02 .. 2027-02-09 at USD 289 (est)") || !strings.Contains(out, "no_price") {
		t.Fatalf("unexpected calendar output:\n%s", out)
	}

	// Calendar single date + --json
	code, out, _ = runCLI(env, "calendar", "--from", "SFO", "--to", "JFK", "--dates", "2027-02-01", "--json")
	if code != 0 || !strings.Contains(out, `"departure_date": "2027-02-01"`) {
		t.Fatalf("calendar --json failed: code=%d out=%q", code, out)
	}

	// Calendar --start / --end
	code, _, errOut = runCLI(env, "calendar", "--from", "SFO", "--to", "JFK", "--start", "2027-02-01", "--end", "2027-02-05")
	if code != 0 || errOut != "" {
		t.Fatalf("calendar --start/--end failed: code=%d err=%q", code, errOut)
	}

	// Calendar retryable 424 error prints hint and exits 1
	code, _, errOut = runCLI(env, "calendar", "--from", "ERR", "--to", "JFK", "--dates", "2027-02-01..2027-02-05")
	if code != 1 || !strings.Contains(errOut, "unable_to_complete_request") || !strings.Contains(errOut, "hint:") {
		t.Fatalf("expected retryable 424 hint, got code=%d err=%q", code, errOut)
	}

	// Links by ignav_id (one-way)
	code, out, errOut = runCLI(env, "links", "--id", "ow_123", "--allow-third-party=true")
	if code != 0 || errOut != "" || !strings.Contains(out, "United Airlines") || !strings.Contains(out, "exact_flight") {
		t.Fatalf("links --id failed: code=%d out=%q err=%q", code, out, errOut)
	}

	// Links by ignav_id (multi-leg with leg_indexes)
	code, out, errOut = runCLI(env, "links", "--id", "ms_321")
	if code != 0 || errOut != "" || !strings.Contains(out, "legs[0,1]") || !strings.Contains(out, "JetBlue") {
		t.Fatalf("links multi-leg failed: code=%d out=%q err=%q", code, out, errOut)
	}

	// Links manual lookup (placeholder price 0 unverified)
	code, out, errOut = runCLI(env, "links",
		"--from", "SFO", "--to", "JFK", "--date", "2027-02-15", "--carrier", "UA", "--flight", "101",
		"--return", "2027-02-22", "--return-carrier", "UA", "--return-flight", "102",
		"--adults", "1", "--market", "US",
	)
	if code != 0 || errOut != "" || !strings.Contains(out, "unverified") || strings.Contains(out, "USD 0") {
		t.Fatalf("manual links failed: code=%d out=%q err=%q", code, out, errOut)
	}

	// Links --json
	code, out, _ = runCLI(env, "links", "--id", "ow_123", "--json")
	if code != 0 || !strings.Contains(out, `"provider_name": "United Airlines"`) {
		t.Fatalf("links --json failed: code=%d out=%q", code, out)
	}
}

func TestCLIValidationErrors(t *testing.T) {
	env := map[string]string{"IGNAV_API_KEY": "k_test"}
	cases := []struct {
		name    string
		env     map[string]string
		args    []string
		wantSub string
	}{
		{"missing api key", map[string]string{}, []string{"airports", "--q", "SFO"}, "missing API key"},
		{"one-way missing flags", env, []string{"one-way", "--from", "SFO"}, "one-way requires"},
		{"one-way bad date", env, []string{"one-way", "--from", "SFO", "--to", "JFK", "--date", "02/15/2027"}, "expected YYYY-MM-DD"},
		{"one-way bad hours", env, []string{"one-way", "--from", "SFO", "--to", "JFK", "--date", "2027-02-15", "--depart-hours", "18-6"}, "end hour"},
		{"one-way hour out of bounds", env, []string{"one-way", "--from", "SFO", "--to", "JFK", "--date", "2027-02-15", "--arrive-hours", "25"}, "0-23"},
		{"round-trip missing return", env, []string{"round-trip", "--from", "SFO", "--to", "JFK", "--date", "2027-02-15"}, "round-trip requires"},
		{"search missing legs", env, []string{"search"}, "1 to 4 --leg"},
		{"search bad leg format", env, []string{"search", "--leg", "SFO-JFK"}, "expected ORIGIN:DEST:YYYY-MM-DD"},
		{"calendar > 31 days", env, []string{"calendar", "--from", "SFO", "--to", "JFK", "--dates", "2027-02-01..2027-03-10"}, "maximum is 31"},
		{"calendar end before start", env, []string{"calendar", "--from", "SFO", "--to", "JFK", "--dates", "2027-02-10..2027-02-01"}, "cannot be before"},
		{"calendar return hours without stay-days", env, []string{"calendar", "--from", "SFO", "--to", "JFK", "--dates", "2027-02-01..2027-02-05", "--return-depart-hours", "8-12"}, "require --stay-days"},
		{"links mixing id and manual", env, []string{"links", "--id", "abc", "--from", "SFO"}, "cannot combine --id"},
		{"links missing args", env, []string{"links"}, "links requires --id"},
		{"links manual return missing carrier", env, []string{"links", "--from", "SFO", "--to", "JFK", "--date", "2027-02-15", "--carrier", "UA", "--flight", "101", "--return", "2027-02-22"}, "--return-carrier"},
		{"unknown flag", env, []string{"health", "--nope"}, "flag provided but not defined"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, _, errOut := runCLI(tc.env, tc.args...)
			if code != 2 {
				t.Fatalf("expected exit 2, got %d (err=%q)", code, errOut)
			}
			if !strings.Contains(errOut, tc.wantSub) {
				t.Fatalf("stderr %q does not contain %q", errOut, tc.wantSub)
			}
		})
	}
}

func TestRunPublicEntryPoint(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := Run(context.Background(), []string{"version"}, &out, &errBuf)
	if code != 0 || !strings.Contains(out.String(), Version) {
		t.Fatalf("Run version failed: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}
}

func TestFormatHelpersEdgeCases(t *testing.T) {
	if got := formatDuration(nil); got != "-" {
		t.Fatalf("nil duration=%q", got)
	}
	if got := formatDuration(intPtr(45)); got != "45m" {
		t.Fatalf("45m duration=%q", got)
	}
	if got := formatStops(Leg{Segments: make([]Segment, 3)}); got != "2 stops" {
		t.Fatalf("2 stops=%q", got)
	}
	if got := legRoute(Leg{}); got != "-" {
		t.Fatalf("empty route=%q", got)
	}
	if dep, arr := legTimes(Leg{}); dep != "-" || arr != "-" {
		t.Fatalf("empty times=%q %q", dep, arr)
	}
	if got := legCarrier(Leg{}); got != "-" {
		t.Fatalf("empty carrier=%q", got)
	}
	if got := shortLocalTime("2027-02-15"); got != "2027-02-15" {
		t.Fatalf("shortLocalTime=%q", got)
	}
	var buf bytes.Buffer
	printCalendar(&buf, &CheapestDatesResponse{Origin: "SFO", Destination: "JFK"})
	if !strings.Contains(buf.String(), "No dates returned.") {
		t.Fatalf("empty calendar=%q", buf.String())
	}
	buf.Reset()
	printMultiLegSearch(&buf, &MultiLegSearchResponse{Legs: []SearchLeg{{Origin: "SFO", Destination: "JFK", DepartureDate: "2027-02-15"}}}, 0)
	if !strings.Contains(buf.String(), "No itineraries found.") {
		t.Fatalf("empty multi-leg=%q", buf.String())
	}
}
