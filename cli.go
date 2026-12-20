package ignav

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

// Run executes the ignav CLI with the provided arguments and output streams,
// returning a process exit code (0 on success, 1 on API/network error, 2 on usage error).
//
// Pass os.Args[1:], os.Stdout, and os.Stderr in main(). Set IGNAV_API_KEY in
// the environment or pass --api-key for authenticated commands.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	return runWithEnv(ctx, args, stdout, stderr, os.Getenv)
}

type commonFlags struct {
	jsonOut bool
	apiKey  string
	baseURL string
	timeout time.Duration
}

func (cf *commonFlags) bind(fs *flag.FlagSet) {
	fs.BoolVar(&cf.jsonOut, "json", cf.jsonOut, "Output raw formatted JSON")
	fs.StringVar(&cf.apiKey, "api-key", cf.apiKey, "Ignav API key (defaults to IGNAV_API_KEY)")
	fs.StringVar(&cf.baseURL, "base-url", cf.baseURL, "Ignav API base URL (defaults to IGNAV_BASE_URL or https://ignav.com)")
	fs.DurationVar(&cf.timeout, "timeout", cf.timeout, "HTTP request timeout (e.g. 30s, 1m)")
}

func (cf *commonFlags) newClient() *Client {
	return NewClient(cf.apiKey, WithBaseURL(cf.baseURL), WithTimeout(cf.timeout))
}

func runWithEnv(ctx context.Context, args []string, stdout, stderr io.Writer, getenv func(string) string) int {
	defaults := commonFlags{
		apiKey:  getenv("IGNAV_API_KEY"),
		baseURL: getenv("IGNAV_BASE_URL"),
		timeout: DefaultTimeout,
	}
	if defaults.baseURL == "" {
		defaults.baseURL = DefaultBaseURL
	}

	root := flag.NewFlagSet("ignav", flag.ContinueOnError)
	root.SetOutput(stderr)
	defaults.bind(root)
	var showVersion bool
	root.BoolVar(&showVersion, "version", false, "Print version and exit")
	root.Usage = func() { printRootUsage(stderr) }

	if err := root.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if showVersion {
		fmt.Fprintf(stdout, "ignav %s\n", Version)
		return 0
	}

	rest := root.Args()
	if len(rest) == 0 {
		printRootUsage(stderr)
		return 2
	}

	cmd := rest[0]
	cmdArgs := rest[1:]

	var err error
	switch cmd {
	case "help", "-h", "--help":
		printRootUsage(stdout)
		return 0
	case "version":
		fmt.Fprintf(stdout, "ignav %s\n", Version)
		return 0
	case "health":
		err = runHealth(ctx, defaults, cmdArgs, stdout, stderr)
	case "airports":
		err = runAirports(ctx, defaults, cmdArgs, stdout, stderr)
	case "one-way":
		err = runOneWay(ctx, defaults, cmdArgs, stdout, stderr)
	case "round-trip":
		err = runRoundTrip(ctx, defaults, cmdArgs, stdout, stderr)
	case "search":
		err = runSearch(ctx, defaults, cmdArgs, stdout, stderr)
	case "calendar":
		err = runCalendar(ctx, defaults, cmdArgs, stdout, stderr)
	case "links":
		err = runLinks(ctx, defaults, cmdArgs, stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown command %q\n\n", cmd)
		printRootUsage(stderr)
		return 2
	}

	if err == nil {
		return 0
	}
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	var ue *usageError
	if errors.As(err, &ue) || errors.Is(err, ErrMissingAPIKey) {
		fmt.Fprintf(stderr, "error: %s\n", err)
		return 2
	}
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		fmt.Fprintf(stderr, "error: %s\n", apiErr)
		if apiErr.Retryable() {
			fmt.Fprintln(stderr, "hint: this error is transient and unbilled; retry after a short backoff")
		}
		return 1
	}
	fmt.Fprintf(stderr, "error: %s\n", err)
	return 1
}

type usageError struct {
	msg string
}

func (e *usageError) Error() string { return e.msg }

func usagef(format string, args ...any) error {
	return &usageError{msg: fmt.Sprintf(format, args...)}
}

func printRootUsage(w io.Writer) {
	fmt.Fprint(w, `ignav - Search live flight prices, 31-day fare calendars, and booking links.

Usage:
  ignav [global flags] <command> [command flags]

Commands:
  health       Check API liveness and deployed release (no API key required)
  airports     Look up concrete 3-letter IATA airport codes
  one-way      Search one-way flight itineraries and prices
  round-trip   Search round-trip flight itineraries and prices
  search       Search 1 to 4 ordered legs (multi-city or open-jaw)
  calendar     Compare cheapest fares across up to 31 departure dates
  links        Retrieve direct booking links by ignav_id or flight details
  version      Print the CLI version

Global flags (also accepted on any subcommand):
  --json               Output formatted JSON
  --api-key string     Ignav API key (default: IGNAV_API_KEY env var)
  --base-url string    API base URL (default: https://ignav.com)
  --timeout duration   HTTP timeout (default: 60s)

Examples:
  ignav health
  ignav airports --q "San Francisco" --limit 5
  ignav one-way --from SFO --to JFK --date 2027-02-15
  ignav round-trip --from SFO --to JFK --date 2027-02-15 --return 2027-02-22
  ignav calendar --from SFO --to JFK --dates 2027-02-01..2027-02-28 --stay-days 7
  ignav links --id <ignav_id>

Docs: https://ignav.com/docs/quickstart
`)
}

func runHealth(ctx context.Context, cf commonFlags, args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("ignav health", flag.ContinueOnError)
	fs.SetOutput(stderr)
	cf.bind(fs)
	if err := fs.Parse(args); err != nil {
		return wrapFlagErr(err)
	}
	resp, err := cf.newClient().Health(ctx)
	if err != nil {
		return err
	}
	if cf.jsonOut {
		return writeJSON(stdout, resp)
	}
	printHealth(stdout, resp)
	return nil
}

func runAirports(ctx context.Context, cf commonFlags, args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("ignav airports", flag.ContinueOnError)
	fs.SetOutput(stderr)
	cf.bind(fs)
	var query string
	var limit int
	fs.StringVar(&query, "q", "", "Airport code, airport name, city, or country (required)")
	fs.IntVar(&limit, "limit", 0, "Maximum results (1-20; default 10)")
	if err := fs.Parse(args); err != nil {
		return wrapFlagErr(err)
	}
	if query == "" && fs.NArg() > 0 {
		query = strings.Join(fs.Args(), " ")
	}
	if strings.TrimSpace(query) == "" {
		return usagef("airports requires --q <query>")
	}
	resp, err := cf.newClient().SearchAirports(ctx, query, limit)
	if err != nil {
		return err
	}
	if cf.jsonOut {
		return writeJSON(stdout, resp)
	}
	printAirports(stdout, resp)
	return nil
}

type searchFilterFlags struct {
	adults            int
	children          int
	infantsInSeat     int
	infantsOnLap      int
	cabin             string
	maxStops          int
	carryOnBags       int
	checkedBags       int
	maxPrice          int
	departHours       string
	arriveHours       string
	returnDepartHours string
	returnArriveHours string
	includeAirlines   string
	excludeAirlines   string
	noMixedCarriers   bool
	allowThirdParty   bool
	market            string
	limit             int
}

func (f *searchFilterFlags) bindCommon(fs *flag.FlagSet, includeDepartHours, includeReturnHours, includeAirlinesAndThirdParty bool) {
	fs.IntVar(&f.adults, "adults", 0, "Number of adult passengers (default 1)")
	fs.IntVar(&f.children, "children", 0, "Number of child passengers")
	fs.IntVar(&f.infantsInSeat, "infants-in-seat", 0, "Number of infants with own seat")
	fs.IntVar(&f.infantsOnLap, "infants-on-lap", 0, "Number of lap infants")
	fs.StringVar(&f.cabin, "cabin", "", "Cabin class: economy, premium_economy, business, first")
	fs.IntVar(&f.maxStops, "max-stops", -1, "Maximum stops per direction (0, 1, or 2)")
	fs.IntVar(&f.carryOnBags, "carry-on-bags", -1, "Total carry-on bags for the party (0-9)")
	fs.IntVar(&f.checkedBags, "checked-bags", -1, "Total checked bags for the party (0-9)")
	fs.IntVar(&f.maxPrice, "max-price", -1, "Maximum whole-trip price in market currency")
	if includeDepartHours {
		fs.StringVar(&f.departHours, "depart-hours", "", "Outbound departure local hours, e.g. 6-12")
		fs.StringVar(&f.arriveHours, "arrive-hours", "", "Outbound arrival local hours, e.g. 14-22")
	}
	if includeReturnHours {
		fs.StringVar(&f.returnDepartHours, "return-depart-hours", "", "Return departure local hours, e.g. 8-18")
		fs.StringVar(&f.returnArriveHours, "return-arrive-hours", "", "Return arrival local hours, e.g. 12-23")
	}
	if includeAirlinesAndThirdParty {
		fs.StringVar(&f.includeAirlines, "include-airlines", "", "Comma-separated 2-letter airline codes to include (e.g. UA,DL)")
		fs.StringVar(&f.excludeAirlines, "exclude-airlines", "", "Comma-separated 2-letter airline codes to exclude")
		fs.BoolVar(&f.noMixedCarriers, "no-mixed-carriers", false, "Exclude multi-carrier connections within a leg")
		fs.BoolVar(&f.allowThirdParty, "allow-third-party", false, "Include third-party agency (OTA) fares")
		fs.IntVar(&f.limit, "limit", 0, "Limit rows printed in table view (0 = all)")
	}
	fs.StringVar(&f.market, "market", "", "2-letter pricing market country code (e.g. US, GB)")
}

func runOneWay(ctx context.Context, cf commonFlags, args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("ignav one-way", flag.ContinueOnError)
	fs.SetOutput(stderr)
	cf.bind(fs)
	var from, to, date string
	var filters searchFilterFlags
	fs.StringVar(&from, "from", "", "3-letter IATA origin airport or metro code (required)")
	fs.StringVar(&to, "to", "", "3-letter IATA destination airport or metro code (required)")
	fs.StringVar(&date, "date", "", "Departure date in YYYY-MM-DD format (required)")
	filters.bindCommon(fs, true, false, true)
	if err := fs.Parse(args); err != nil {
		return wrapFlagErr(err)
	}
	if from == "" || to == "" || date == "" {
		return usagef("one-way requires --from, --to, and --date")
	}
	if err := validateDate("date", date); err != nil {
		return err
	}
	depTR, err := parseTimeRange(filters.departHours, filters.arriveHours)
	if err != nil {
		return err
	}

	req := OneWayRequest{
		Origin:             strings.ToUpper(strings.TrimSpace(from)),
		Destination:        strings.ToUpper(strings.TrimSpace(to)),
		DepartureDate:      date,
		Adults:             optPositiveInt(filters.adults),
		Children:           optPositiveInt(filters.children),
		InfantsInSeat:      optPositiveInt(filters.infantsInSeat),
		InfantsOnLap:       optPositiveInt(filters.infantsOnLap),
		CabinClass:         strings.ToLower(strings.TrimSpace(filters.cabin)),
		MaxStops:           optNonNegInt(filters.maxStops),
		CarryOnBags:        optNonNegInt(filters.carryOnBags),
		CheckedBags:        optNonNegInt(filters.checkedBags),
		MaxPrice:           optNonNegInt(filters.maxPrice),
		DepartureTimeRange: depTR,
		AirlinesInclude:    parseCodes(filters.includeAirlines),
		AirlinesExclude:    parseCodes(filters.excludeAirlines),
		Market:             strings.ToUpper(strings.TrimSpace(filters.market)),
	}
	if filters.noMixedCarriers {
		v := false
		req.AllowMixedCarriers = &v
	}
	if filters.allowThirdParty {
		v := true
		req.AllowThirdParty = &v
	}

	resp, err := cf.newClient().OneWay(ctx, req)
	if err != nil {
		return err
	}
	if cf.jsonOut {
		return writeJSON(stdout, resp)
	}
	printFareSearch(stdout, resp, filters.limit)
	return nil
}

func runRoundTrip(ctx context.Context, cf commonFlags, args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("ignav round-trip", flag.ContinueOnError)
	fs.SetOutput(stderr)
	cf.bind(fs)
	var from, to, date, retDate string
	var filters searchFilterFlags
	fs.StringVar(&from, "from", "", "3-letter IATA origin airport or metro code (required)")
	fs.StringVar(&to, "to", "", "3-letter IATA destination airport or metro code (required)")
	fs.StringVar(&date, "date", "", "Outbound departure date in YYYY-MM-DD format (required)")
	fs.StringVar(&retDate, "return", "", "Return date in YYYY-MM-DD format (required)")
	filters.bindCommon(fs, true, true, true)
	if err := fs.Parse(args); err != nil {
		return wrapFlagErr(err)
	}
	if from == "" || to == "" || date == "" || retDate == "" {
		return usagef("round-trip requires --from, --to, --date, and --return")
	}
	if err := validateDate("date", date); err != nil {
		return err
	}
	if err := validateDate("return", retDate); err != nil {
		return err
	}
	depTR, err := parseTimeRange(filters.departHours, filters.arriveHours)
	if err != nil {
		return err
	}
	retTR, err := parseTimeRange(filters.returnDepartHours, filters.returnArriveHours)
	if err != nil {
		return err
	}

	req := RoundTripRequest{
		Origin:             strings.ToUpper(strings.TrimSpace(from)),
		Destination:        strings.ToUpper(strings.TrimSpace(to)),
		DepartureDate:      date,
		ReturnDate:         retDate,
		Adults:             optPositiveInt(filters.adults),
		Children:           optPositiveInt(filters.children),
		InfantsInSeat:      optPositiveInt(filters.infantsInSeat),
		InfantsOnLap:       optPositiveInt(filters.infantsOnLap),
		CabinClass:         strings.ToLower(strings.TrimSpace(filters.cabin)),
		MaxStops:           optNonNegInt(filters.maxStops),
		CarryOnBags:        optNonNegInt(filters.carryOnBags),
		CheckedBags:        optNonNegInt(filters.checkedBags),
		MaxPrice:           optNonNegInt(filters.maxPrice),
		DepartureTimeRange: depTR,
		ReturnTimeRange:    retTR,
		AirlinesInclude:    parseCodes(filters.includeAirlines),
		AirlinesExclude:    parseCodes(filters.excludeAirlines),
		Market:             strings.ToUpper(strings.TrimSpace(filters.market)),
	}
	if filters.noMixedCarriers {
		v := false
		req.AllowMixedCarriers = &v
	}
	if filters.allowThirdParty {
		v := true
		req.AllowThirdParty = &v
	}

	resp, err := cf.newClient().RoundTrip(ctx, req)
	if err != nil {
		return err
	}
	if cf.jsonOut {
		return writeJSON(stdout, resp)
	}
	printFareSearch(stdout, resp, filters.limit)
	return nil
}

type legSliceFlag []string

func (l *legSliceFlag) String() string { return strings.Join(*l, ",") }
func (l *legSliceFlag) Set(v string) error {
	*l = append(*l, v)
	return nil
}

func runSearch(ctx context.Context, cf commonFlags, args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("ignav search", flag.ContinueOnError)
	fs.SetOutput(stderr)
	cf.bind(fs)
	var rawLegs legSliceFlag
	var filters searchFilterFlags
	fs.Var(&rawLegs, "leg", "Flight leg as ORIGIN:DEST:YYYY-MM-DD (repeatable, 1-4 legs)")
	filters.bindCommon(fs, false, false, true)
	if err := fs.Parse(args); err != nil {
		return wrapFlagErr(err)
	}
	if len(rawLegs) == 0 || len(rawLegs) > 4 {
		return usagef("search requires 1 to 4 --leg flags formatted as ORIGIN:DEST:YYYY-MM-DD")
	}

	legs := make([]SearchLegInput, 0, len(rawLegs))
	for _, spec := range rawLegs {
		parts := strings.Split(spec, ":")
		if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
			return usagef("invalid --leg %q: expected ORIGIN:DEST:YYYY-MM-DD", spec)
		}
		if err := validateDate("leg date", parts[2]); err != nil {
			return err
		}
		legs = append(legs, SearchLegInput{
			Origin:        strings.ToUpper(strings.TrimSpace(parts[0])),
			Destination:   strings.ToUpper(strings.TrimSpace(parts[1])),
			DepartureDate: parts[2],
		})
	}

	req := FareSearchRequest{
		Legs:            legs,
		Adults:          optPositiveInt(filters.adults),
		Children:        optPositiveInt(filters.children),
		InfantsInSeat:   optPositiveInt(filters.infantsInSeat),
		InfantsOnLap:    optPositiveInt(filters.infantsOnLap),
		CabinClass:      strings.ToLower(strings.TrimSpace(filters.cabin)),
		MaxStops:        optNonNegInt(filters.maxStops),
		CarryOnBags:     optNonNegInt(filters.carryOnBags),
		CheckedBags:     optNonNegInt(filters.checkedBags),
		MaxPrice:        optNonNegInt(filters.maxPrice),
		AirlinesInclude: parseCodes(filters.includeAirlines),
		AirlinesExclude: parseCodes(filters.excludeAirlines),
		Market:          strings.ToUpper(strings.TrimSpace(filters.market)),
	}
	if filters.noMixedCarriers {
		v := false
		req.AllowMixedCarriers = &v
	}
	if filters.allowThirdParty {
		v := true
		req.AllowThirdParty = &v
	}

	resp, err := cf.newClient().SearchFares(ctx, req)
	if err != nil {
		return err
	}
	if cf.jsonOut {
		return writeJSON(stdout, resp)
	}
	printMultiLegSearch(stdout, resp, filters.limit)
	return nil
}

func runCalendar(ctx context.Context, cf commonFlags, args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("ignav calendar", flag.ContinueOnError)
	fs.SetOutput(stderr)
	cf.bind(fs)
	var from, to, dates, start, end string
	stayDays := -1
	var filters searchFilterFlags
	fs.StringVar(&from, "from", "", "3-letter IATA origin airport or metro code (required)")
	fs.StringVar(&to, "to", "", "3-letter IATA destination airport or metro code (required)")
	fs.StringVar(&dates, "dates", "", "Inclusive departure date range YYYY-MM-DD..YYYY-MM-DD (1-31 days)")
	fs.StringVar(&start, "start", "", "Start departure date YYYY-MM-DD (alternative to --dates)")
	fs.StringVar(&end, "end", "", "End departure date YYYY-MM-DD (alternative to --dates)")
	fs.IntVar(&stayDays, "stay-days", -1, "Round-trip stay length in days (0-365; omit for one-way)")
	filters.bindCommon(fs, true, true, false)
	if err := fs.Parse(args); err != nil {
		return wrapFlagErr(err)
	}
	if from == "" || to == "" {
		return usagef("calendar requires --from, --to, and --dates (or --start and --end)")
	}
	if (filters.returnDepartHours != "" || filters.returnArriveHours != "") && stayDays < 0 {
		return usagef("--return-depart-hours and --return-arrive-hours require --stay-days")
	}
	dateRange, err := parseDateRange(dates, start, end)
	if err != nil {
		return err
	}
	depTR, err := parseTimeRange(filters.departHours, filters.arriveHours)
	if err != nil {
		return err
	}
	retTR, err := parseTimeRange(filters.returnDepartHours, filters.returnArriveHours)
	if err != nil {
		return err
	}

	req := CheapestDatesRequest{
		Origin:             strings.ToUpper(strings.TrimSpace(from)),
		Destination:        strings.ToUpper(strings.TrimSpace(to)),
		DepartureDateRange: dateRange,
		StayDays:           optNonNegInt(stayDays),
		Adults:             optPositiveInt(filters.adults),
		Children:           optPositiveInt(filters.children),
		InfantsInSeat:      optPositiveInt(filters.infantsInSeat),
		InfantsOnLap:       optPositiveInt(filters.infantsOnLap),
		CabinClass:         strings.ToLower(strings.TrimSpace(filters.cabin)),
		MaxStops:           optNonNegInt(filters.maxStops),
		CarryOnBags:        optNonNegInt(filters.carryOnBags),
		CheckedBags:        optNonNegInt(filters.checkedBags),
		MaxPrice:           optNonNegInt(filters.maxPrice),
		DepartureTimeRange: depTR,
		ReturnTimeRange:    retTR,
		Market:             strings.ToUpper(strings.TrimSpace(filters.market)),
	}

	resp, err := cf.newClient().CheapestDates(ctx, req)
	if err != nil {
		return err
	}
	if cf.jsonOut {
		return writeJSON(stdout, resp)
	}
	printCalendar(stdout, resp)
	return nil
}

type optionalBoolFlag struct {
	set bool
	val bool
}

func (b *optionalBoolFlag) String() string {
	if !b.set {
		return ""
	}
	return strconv.FormatBool(b.val)
}

func (b *optionalBoolFlag) Set(s string) error {
	v, err := strconv.ParseBool(s)
	if err != nil {
		return err
	}
	b.val = v
	b.set = true
	return nil
}

func (b *optionalBoolFlag) IsBoolFlag() bool { return true }

func runLinks(ctx context.Context, cf commonFlags, args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("ignav links", flag.ContinueOnError)
	fs.SetOutput(stderr)
	cf.bind(fs)

	var id string
	var from, to, date, carrier, flight string
	var retDate, retCarrier, retFlight string
	var adults, children, infantsInSeat, infantsOnLap int
	var market string
	var allowThirdParty optionalBoolFlag

	fs.StringVar(&id, "id", "", "Opaque ignav_id from a fare search (preferred)")
	fs.StringVar(&from, "from", "", "Manual lookup: 3-letter origin airport code")
	fs.StringVar(&to, "to", "", "Manual lookup: 3-letter destination airport code")
	fs.StringVar(&date, "date", "", "Manual lookup: outbound departure date (YYYY-MM-DD)")
	fs.StringVar(&carrier, "carrier", "", "Manual lookup: 2-character outbound airline code (e.g. UA)")
	fs.StringVar(&flight, "flight", "", "Manual lookup: outbound flight number (e.g. 101)")
	fs.StringVar(&retDate, "return", "", "Manual lookup: optional return date (YYYY-MM-DD)")
	fs.StringVar(&retCarrier, "return-carrier", "", "Manual lookup: 2-character inbound airline code")
	fs.StringVar(&retFlight, "return-flight", "", "Manual lookup: inbound flight number")
	fs.IntVar(&adults, "adults", 0, "Manual lookup: number of adult passengers")
	fs.IntVar(&children, "children", 0, "Manual lookup: number of child passengers")
	fs.IntVar(&infantsInSeat, "infants-in-seat", 0, "Manual lookup: number of seated infants")
	fs.IntVar(&infantsOnLap, "infants-on-lap", 0, "Manual lookup: number of lap infants")
	fs.StringVar(&market, "market", "", "Manual lookup: 2-letter market country code")
	fs.Var(&allowThirdParty, "allow-third-party", "Include third-party agency (OTA) links (true/false; omit to inherit search setting)")

	if err := fs.Parse(args); err != nil {
		return wrapFlagErr(err)
	}

	var req BookingLinksRequest
	if allowThirdParty.set {
		v := allowThirdParty.val
		req.AllowThirdParty = &v
	}

	if id != "" {
		if from != "" || to != "" || date != "" || carrier != "" || flight != "" {
			return usagef("cannot combine --id with manual flight flags (--from/--to/--date/--carrier/--flight)")
		}
		req.IgnavID = strings.TrimSpace(id)
	} else {
		if from == "" || to == "" || date == "" || carrier == "" || flight == "" {
			return usagef("links requires --id <ignav_id>, or manual flags --from, --to, --date, --carrier, and --flight")
		}
		if err := validateDate("date", date); err != nil {
			return err
		}
		if retDate != "" {
			if err := validateDate("return", retDate); err != nil {
				return err
			}
			if retCarrier == "" || retFlight == "" {
				return usagef("manual round-trip lookup with --return also requires --return-carrier and --return-flight")
			}
		}
		req.Origin = strings.ToUpper(strings.TrimSpace(from))
		req.Destination = strings.ToUpper(strings.TrimSpace(to))
		req.DepartureDate = date
		req.OutboundCarrierCode = strings.ToUpper(strings.TrimSpace(carrier))
		req.OutboundFlightNum = strings.TrimSpace(flight)
		req.ReturnDate = retDate
		req.InboundCarrierCode = strings.ToUpper(strings.TrimSpace(retCarrier))
		req.InboundFlightNum = strings.TrimSpace(retFlight)
		req.Adults = optPositiveInt(adults)
		req.Children = optPositiveInt(children)
		req.InfantsInSeat = optPositiveInt(infantsInSeat)
		req.InfantsOnLap = optPositiveInt(infantsOnLap)
		req.Market = strings.ToUpper(strings.TrimSpace(market))
	}

	resp, err := cf.newClient().BookingLinks(ctx, req)
	if err != nil {
		return err
	}
	if cf.jsonOut {
		return writeJSON(stdout, resp)
	}
	printBookingLinks(stdout, resp)
	return nil
}

func wrapFlagErr(err error) error {
	if errors.Is(err, flag.ErrHelp) {
		return err
	}
	return &usageError{msg: err.Error()}
}

func validateDate(name, v string) error {
	if _, err := time.Parse("2006-01-02", v); err != nil {
		return usagef("invalid %s %q: expected YYYY-MM-DD", name, v)
	}
	return nil
}

func parseDateRange(dates, start, end string) (DepartureDateRange, error) {
	if dates != "" {
		if strings.Contains(dates, "..") {
			parts := strings.Split(dates, "..")
			if len(parts) != 2 {
				return DepartureDateRange{}, usagef("invalid --dates %q: expected YYYY-MM-DD..YYYY-MM-DD", dates)
			}
			start, end = parts[0], parts[1]
		} else {
			start, end = dates, dates
		}
	}
	if start == "" || end == "" {
		return DepartureDateRange{}, usagef("calendar requires --dates START..END (or both --start and --end)")
	}
	sTime, err := time.Parse("2006-01-02", start)
	if err != nil {
		return DepartureDateRange{}, usagef("invalid start date %q: expected YYYY-MM-DD", start)
	}
	eTime, err := time.Parse("2006-01-02", end)
	if err != nil {
		return DepartureDateRange{}, usagef("invalid end date %q: expected YYYY-MM-DD", end)
	}
	if eTime.Before(sTime) {
		return DepartureDateRange{}, usagef("end date %s cannot be before start date %s", end, start)
	}
	days := int(eTime.Sub(sTime).Hours()/24) + 1
	if days > 31 {
		return DepartureDateRange{}, usagef("date range spans %d days; maximum is 31 inclusive departure dates", days)
	}
	return DepartureDateRange{Start: start, End: end}, nil
}

func parseHourBounds(spec string) (*int, *int, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return nil, nil, nil
	}
	parts := strings.Split(spec, "-")
	if len(parts) == 1 {
		h, err := parseHour(parts[0])
		if err != nil {
			return nil, nil, err
		}
		return &h, &h, nil
	}
	if len(parts) != 2 {
		return nil, nil, usagef("invalid hour range %q: expected H-H (0-23)", spec)
	}
	lo, err := parseHour(parts[0])
	if err != nil {
		return nil, nil, err
	}
	hi, err := parseHour(parts[1])
	if err != nil {
		return nil, nil, err
	}
	if hi < lo {
		return nil, nil, usagef("invalid hour range %q: end hour %d < start hour %d", spec, hi, lo)
	}
	return &lo, &hi, nil
}

func parseHour(s string) (int, error) {
	h, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || h < 0 || h > 23 {
		return 0, usagef("invalid hour %q: expected integer 0-23", s)
	}
	return h, nil
}

func parseTimeRange(departSpec, arriveSpec string) (*TimeRange, error) {
	if departSpec == "" && arriveSpec == "" {
		return nil, nil
	}
	tr := &TimeRange{}
	var err error
	if tr.EarliestHour, tr.LatestHour, err = parseHourBounds(departSpec); err != nil {
		return nil, err
	}
	if tr.ArrivalEarliestHour, tr.ArrivalLatestHour, err = parseHourBounds(arriveSpec); err != nil {
		return nil, err
	}
	return tr, nil
}

func parseCodes(csv string) []string {
	if strings.TrimSpace(csv) == "" {
		return nil
	}
	raw := strings.Split(csv, ",")
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		code := strings.ToUpper(strings.TrimSpace(item))
		if code != "" {
			out = append(out, code)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func optPositiveInt(v int) *int {
	if v <= 0 {
		return nil
	}
	return &v
}

func optNonNegInt(v int) *int {
	if v < 0 {
		return nil
	}
	return &v
}
