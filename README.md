# ignav-cli

[![CI](https://github.com/gusgordon/ignav-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/gusgordon/ignav-cli/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/gusgordon/ignav-cli.svg)](https://pkg.go.dev/github.com/gusgordon/ignav-cli)
[![Docs](https://img.shields.io/badge/docs-docs.page-1847CE)](https://docs.page/gusgordon/ignav-cli)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

A zero-dependency Go CLI and library for the [Ignav Flight Prices & Booking Links API](https://ignav.com). Search live one-way, round-trip, and multi-city flight prices, compare 31-day cheapest-date fare calendars, resolve IATA airport codes, and retrieve direct booking links straight from your terminal.

Built strictly with the Go standard library (Go 1.22+) — zero external dependencies in `go.mod`.

## Install

```sh
go install github.com/gusgordon/ignav-cli/cmd/ignav@latest
```

Or build from source:

```sh
git clone https://github.com/gusgordon/ignav-cli.git
cd ignav-cli
go build -o ignav ./cmd/ignav
```

## Quickstart

1. Create a free account and verify your email via the [Ignav quickstart](https://ignav.com/docs/quickstart). Your first 1,000 successful requests are included free without a credit card; additional usage follows graduated [pricing](https://ignav.com/pricing).
2. Export your API key:

```sh
export IGNAV_API_KEY="your_api_key"
```

3. Run a search from the terminal:

```sh
# Public liveness check (no API key required, unmetered)
ignav health

# Look up concrete IATA airport codes
ignav airports --q "San Francisco" --limit 5

# Search one-way flights
ignav one-way --from SFO --to JFK --date 2027-02-15 --max-stops 0

# Search round-trip flights
ignav round-trip --from SFO --to JFK --date 2027-02-15 --return 2027-02-22

# Search multi-city or open-jaw trips (1 to 4 ordered legs)
ignav search --leg SFO:JFK:2027-02-18 --leg BOS:SFO:2027-02-25

# Compare up to 31 departure dates in a single request
ignav calendar --from SFO --to JFK --dates 2027-02-01..2027-02-28 --stay-days 7

# Fetch direct airline booking links for a returned itinerary
ignav links --id <ignav_id>
```

Add `--json` to any command to emit formatted JSON for `jq` and shell pipelines:

```sh
ignav one-way --from SFO --to JFK --date 2027-02-15 --json | jq '.itineraries[0] | {price, ignav_id}'
```

## Library usage

You can also import `github.com/gusgordon/ignav-cli` directly in Go programs with zero external dependencies. See the [Go package documentation on pkg.go.dev](https://pkg.go.dev/github.com/gusgordon/ignav-cli) for all exported request and response types.

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	ignav "github.com/gusgordon/ignav-cli"
)

func main() {
	client := ignav.NewClient(os.Getenv("IGNAV_API_KEY"))
	cal, err := client.CheapestDates(context.Background(), ignav.CheapestDatesRequest{
		Origin:             "SFO",
		Destination:        "JFK",
		DepartureDateRange: ignav.DepartureDateRange{Start: "2027-02-01", End: "2027-02-28"},
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, d := range cal.Dates {
		if d.Price != nil {
			fmt.Printf("%s  %s %.0f\n", d.DepartureDate, d.Price.Currency, d.Price.Amount)
		}
	}
}
```

## Documentation

- CLI guides: [docs.page/gusgordon/ignav-cli](https://docs.page/gusgordon/ignav-cli)
- Go package reference: [pkg.go.dev/github.com/gusgordon/ignav-cli](https://pkg.go.dev/github.com/gusgordon/ignav-cli)
- Ignav REST API docs: [API reference](https://ignav.com/docs/api-reference), [cheapest-dates guide](https://ignav.com/docs/cheapest-dates), [booking links](https://ignav.com/docs/booking-links), [errors](https://ignav.com/docs/errors)

## Development

All tests run offline against `net/http/httptest` mock servers — no live API key or paid requests required:

```sh
gofmt -l .
go vet ./...
go test -race -cover ./...
```

## License

[MIT](LICENSE)
