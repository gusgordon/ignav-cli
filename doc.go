// Package ignav provides a zero-dependency Go client and command-line interface
// for the [Ignav] Flight Prices and Booking Links API.
//
// Use the ignav CLI binary (cmd/ignav) to search live one-way, round-trip, and
// multi-city flight prices, compare up to 31 departure dates in a single fare
// calendar request, resolve IATA airport codes, and retrieve direct booking
// links from the terminal. You can also import this package directly in Go
// programs with zero third-party dependencies.
//
// # Installation
//
// Install the ignav binary with Go 1.22 or later:
//
//	go install github.com/gusgordon/ignav-cli/cmd/ignav@latest
//
// # Authentication
//
// Airport lookups, fare searches, fare calendars, and booking-link requests
// require an API key in the X-Api-Key header. Follow the [Ignav quickstart] to
// create an account, verify your email, and copy your key, then export it:
//
//	export IGNAV_API_KEY="your_api_key"
//
// The health check (ignav health / [Client.Health]) is public, unauthenticated,
// and unmetered. Your first 1,000 successful requests are included free without
// a credit card; additional usage follows graduated [Ignav pricing].
//
// # CLI Commands
//
// Every command prints aligned tabular output by default and accepts --json
// for structured output suitable for piping into jq or shell scripts:
//
//	ignav health
//	ignav airports --q "San Francisco" --limit 5
//	ignav one-way --from SFO --to JFK --date 2027-02-15
//	ignav round-trip --from SFO --to JFK --date 2027-02-15 --return 2027-02-22
//	ignav search --leg SFO:JFK:2027-02-18 --leg BOS:SFO:2027-02-25
//	ignav calendar --from SFO --to JFK --dates 2027-02-01..2027-02-28 --stay-days 7
//	ignav links --id <ignav_id>
//
// # API Reference
//
// Request and response types mirror the live [Ignav API reference]:
//
//   - Airport lookups: [Client.SearchAirports] (GET /api/airports)
//   - Exact fare searches: [Client.OneWay], [Client.RoundTrip], and [Client.SearchFares]
//   - 31-day fare calendars: [Client.CheapestDates] (see the [cheapest-dates guide])
//   - Direct booking URLs: [Client.BookingLinks] (see the [booking links guide])
//   - Structured errors: [APIError] (see the [error reference])
//
// [Ignav]: https://ignav.com
// [Ignav quickstart]: https://ignav.com/docs/quickstart
// [Ignav API reference]: https://ignav.com/docs/api-reference
// [cheapest-dates guide]: https://ignav.com/docs/cheapest-dates
// [booking links guide]: https://ignav.com/docs/booking-links
// [error reference]: https://ignav.com/docs/errors
// [Ignav pricing]: https://ignav.com/pricing
package ignav
