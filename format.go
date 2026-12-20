package ignav

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"text/tabwriter"
)

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

func newTabWriter(w io.Writer) *tabwriter.Writer {
	return tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
}

func formatPrice(p *Price) string {
	if p == nil {
		return "-"
	}
	if p.Amount == 0 && p.Status == "unverified" {
		return "unverified"
	}
	var amt string
	if math.Mod(p.Amount, 1) == 0 {
		amt = fmt.Sprintf("%.0f", p.Amount)
	} else {
		amt = fmt.Sprintf("%.2f", p.Amount)
	}
	label := fmt.Sprintf("%s %s", p.Currency, amt)
	if p.Status == "unverified" {
		label += " (est)"
	}
	return label
}

func formatDuration(mins *int) string {
	if mins == nil {
		return "-"
	}
	h := *mins / 60
	m := *mins % 60
	if h == 0 {
		return fmt.Sprintf("%dm", m)
	}
	return fmt.Sprintf("%dh%02dm", h, m)
}

func formatStops(l Leg) string {
	switch s := l.Stops(); s {
	case 0:
		return "nonstop"
	case 1:
		return "1 stop"
	default:
		return fmt.Sprintf("%d stops", s)
	}
}

func legRoute(l Leg) string {
	if len(l.Segments) == 0 {
		return "-"
	}
	first := l.Segments[0]
	last := l.Segments[len(l.Segments)-1]
	return first.DepartureAirport + "->" + last.ArrivalAirport
}

func legTimes(l Leg) (string, string) {
	if len(l.Segments) == 0 {
		return "-", "-"
	}
	first := l.Segments[0]
	last := l.Segments[len(l.Segments)-1]
	return shortLocalTime(first.DepartureTimeLocal), shortLocalTime(last.ArrivalTimeLocal)
}

func shortLocalTime(s string) string {
	// Trim seconds when formatted as YYYY-MM-DDTHH:MM:SS.
	if len(s) >= 16 && s[10] == 'T' {
		return s[0:10] + " " + s[11:16]
	}
	return s
}

func legCarrier(l Leg) string {
	if l.Carrier != nil && *l.Carrier != "" {
		return *l.Carrier
	}
	if len(l.Segments) > 0 && l.Segments[0].MarketingCarrierCode != nil {
		return *l.Segments[0].MarketingCarrierCode
	}
	return "-"
}

func derefStr(s *string) string {
	if s == nil || *s == "" {
		return "-"
	}
	return *s
}

func formatBaggageStatus(bp *BaggagePricing) string {
	if bp == nil {
		return ""
	}
	return fmt.Sprintf("bags(%dc/%dk:%s)", bp.CarryOnBags, bp.CheckedBags, bp.Status)
}

func printHealth(w io.Writer, h *HealthResponse) {
	fmt.Fprintf(w, "ok=%t release=%s\n", h.Ok, h.Release)
}

func printAirports(w io.Writer, airports []Airport) {
	if len(airports) == 0 {
		fmt.Fprintln(w, "No airports found.")
		return
	}
	tw := newTabWriter(w)
	fmt.Fprintln(tw, "CODE\tNAME\tCITY\tCOUNTRY")
	for _, a := range airports {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", a.Code, a.Name, a.City, a.Country)
	}
	_ = tw.Flush()
}

func printFareSearch(w io.Writer, r *FareSearchResponse, limit int) {
	header := fmt.Sprintf("%s -> %s  %s", r.Origin, r.Destination, r.DepartureDate)
	if r.ReturnDate != nil && *r.ReturnDate != "" {
		header += " .. " + *r.ReturnDate
	}
	header += fmt.Sprintf("  (%d itineraries", len(r.Itineraries))
	if r.ObservedAt != nil && *r.ObservedAt != "" {
		header += ", observed " + *r.ObservedAt
	}
	header += ")"
	fmt.Fprintln(w, header)

	if len(r.Itineraries) == 0 {
		fmt.Fprintln(w, "No itineraries found.")
		return
	}

	items := r.Itineraries
	if limit > 0 && limit < len(items) {
		items = items[:limit]
	}

	isRoundTrip := r.ReturnDate != nil && *r.ReturnDate != ""
	tw := newTabWriter(w)
	if isRoundTrip {
		fmt.Fprintln(tw, "PRICE\tOUTBOUND\tINBOUND\tCABIN\tIGNAV_ID")
		for _, it := range items {
			outDep, outArr := legTimes(it.Outbound)
			outSummary := fmt.Sprintf("%s %s %s->%s (%s, %s)",
				legCarrier(it.Outbound), legRoute(it.Outbound), outDep, outArr,
				formatDuration(it.Outbound.DurationMinutes), formatStops(it.Outbound))
			inSummary := "-"
			if it.Inbound != nil {
				inDep, inArr := legTimes(*it.Inbound)
				inSummary = fmt.Sprintf("%s %s %s->%s (%s, %s)",
					legCarrier(*it.Inbound), legRoute(*it.Inbound), inDep, inArr,
					formatDuration(it.Inbound.DurationMinutes), formatStops(*it.Inbound))
			}
			price := formatPrice(&it.Price)
			if bp := formatBaggageStatus(it.BaggagePricing); bp != "" {
				price += " " + bp
			}
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n",
				price, outSummary, inSummary, derefStr(it.CabinClass), it.IgnavID)
		}
	} else {
		fmt.Fprintln(tw, "PRICE\tCARRIER\tROUTE\tDEPART\tARRIVE\tDURATION\tSTOPS\tCABIN\tIGNAV_ID")
		for _, it := range items {
			dep, arr := legTimes(it.Outbound)
			price := formatPrice(&it.Price)
			if bp := formatBaggageStatus(it.BaggagePricing); bp != "" {
				price += " " + bp
			}
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
				price,
				legCarrier(it.Outbound),
				legRoute(it.Outbound),
				dep,
				arr,
				formatDuration(it.Outbound.DurationMinutes),
				formatStops(it.Outbound),
				derefStr(it.CabinClass),
				it.IgnavID,
			)
		}
	}
	_ = tw.Flush()
}

func printMultiLegSearch(w io.Writer, r *MultiLegSearchResponse, limit int) {
	parts := make([]string, 0, len(r.Legs))
	for _, leg := range r.Legs {
		parts = append(parts, fmt.Sprintf("%s->%s (%s)", leg.Origin, leg.Destination, leg.DepartureDate))
	}
	header := fmt.Sprintf("%s  (%d itineraries", strings.Join(parts, " | "), len(r.Itineraries))
	if r.ObservedAt != nil && *r.ObservedAt != "" {
		header += ", observed " + *r.ObservedAt
	}
	header += ")"
	fmt.Fprintln(w, header)

	if len(r.Itineraries) == 0 {
		fmt.Fprintln(w, "No itineraries found.")
		return
	}

	items := r.Itineraries
	if limit > 0 && limit < len(items) {
		items = items[:limit]
	}

	tw := newTabWriter(w)
	fmt.Fprintln(tw, "PRICE\tLEGS\tCABIN\tIGNAV_ID")
	for _, it := range items {
		legSummaries := make([]string, 0, len(it.Legs))
		for _, leg := range it.Legs {
			legSummaries = append(legSummaries, fmt.Sprintf("%s %s (%s, %s)",
				legCarrier(leg), legRoute(leg), formatDuration(leg.DurationMinutes), formatStops(leg)))
		}
		price := formatPrice(&it.Price)
		if bp := formatBaggageStatus(it.BaggagePricing); bp != "" {
			price += " " + bp
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n",
			price, strings.Join(legSummaries, " ; "), derefStr(it.CabinClass), derefStr(it.IgnavID))
	}
	_ = tw.Flush()
}

func printCalendar(w io.Writer, r *CheapestDatesResponse) {
	header := fmt.Sprintf("%s -> %s  (%d dates", r.Origin, r.Destination, len(r.Dates))
	if r.ObservedAt != nil && *r.ObservedAt != "" {
		header += ", observed " + *r.ObservedAt
	}
	header += ")"
	fmt.Fprintln(w, header)

	if len(r.Dates) == 0 {
		fmt.Fprintln(w, "No dates returned.")
		return
	}

	tw := newTabWriter(w)
	fmt.Fprintln(tw, "DEPARTURE\tRETURN\tPRICE\tSTATUS")
	var best *CheapestDate
	for i := range r.Dates {
		d := &r.Dates[i]
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n",
			d.DepartureDate, derefStr(d.ReturnDate), formatPrice(d.Price), d.Status)
		if d.Price != nil && (best == nil || d.Price.Amount < best.Price.Amount) {
			best = d
		}
	}
	_ = tw.Flush()

	if best != nil {
		summary := fmt.Sprintf("Cheapest: %s", best.DepartureDate)
		if best.ReturnDate != nil && *best.ReturnDate != "" {
			summary += " .. " + *best.ReturnDate
		}
		summary += " at " + formatPrice(best.Price)
		fmt.Fprintln(w, summary)
	}
}

func printBookingLinks(w io.Writer, r *BookingLinksResponse) {
	price := formatPrice(&r.Itinerary.Price)
	if bp := formatBaggageStatus(r.Itinerary.BaggagePricing); bp != "" {
		price += " " + bp
	}
	fmt.Fprintf(w, "Itinerary quote: %s  cabin=%s\n", price, derefStr(r.Itinerary.CabinClass))

	tw := newTabWriter(w)
	fmt.Fprintln(tw, "LEGS\tPROVIDER\tTYPE\tSPECIFICITY\tFARE\tPRICE\tURL")
	for _, opt := range r.BookingOptions {
		legLabel := strings.Join(opt.Legs, ",")
		if legLabel == "" && len(opt.LegIndexes) > 0 {
			idxs := make([]string, 0, len(opt.LegIndexes))
			for _, idx := range opt.LegIndexes {
				idxs = append(idxs, strconv.Itoa(idx))
			}
			legLabel = "legs[" + strings.Join(idxs, ",") + "]"
		}
		if legLabel == "" {
			legLabel = "-"
		}
		for _, link := range opt.Links {
			linkPrice := formatPrice(link.Price)
			if bp := formatBaggageStatus(link.BaggagePricing); bp != "" {
				linkPrice += " " + bp
			}
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
				legLabel,
				link.ProviderName,
				derefStr(link.ProviderType),
				derefStr(link.Specificity),
				derefStr(link.FareName),
				linkPrice,
				link.URL,
			)
		}
	}
	_ = tw.Flush()
}
