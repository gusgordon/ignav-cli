// Command ignav is a zero-dependency CLI for searching live flight prices,
// comparing 31-day cheapest-date calendars, resolving IATA airport codes, and
// retrieving direct booking links via the [Ignav] Flight API.
//
// Install with Go 1.22+:
//
//	go install github.com/gusgordon/ignav-cli/cmd/ignav@latest
//
// Set IGNAV_API_KEY in your environment (see the [Ignav quickstart]) and run:
//
//	ignav health
//	ignav airports --q "San Francisco"
//	ignav one-way --from SFO --to JFK --date 2027-02-15
//	ignav calendar --from SFO --to JFK --dates 2027-02-01..2027-02-28 --stay-days 7
//	ignav links --id <ignav_id>
//
// Full endpoint schemas and error codes are documented in the
// [Ignav API reference] and [error reference].
//
// [Ignav]: https://ignav.com
// [Ignav quickstart]: https://ignav.com/docs/quickstart
// [Ignav API reference]: https://ignav.com/docs/api-reference
// [error reference]: https://ignav.com/docs/errors
package main

import (
	"context"
	"os"

	ignav "github.com/gusgordon/ignav-cli"
)

var exit = os.Exit

func main() {
	exit(ignav.Run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}
