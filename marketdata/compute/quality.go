package compute

// WHY compute is a separate package (01 boundary): quality rules know
// domain + reading ports only, never providers or storage layout.

import (
	"fmt"
	"time"

	"github.com/DawnKosmos/bybit-go5/marketdata/domain"
)

type MetricDef struct {
	ID      string
	Version int64
	Unit    string
	Kind    string // ratio|count
}

var Metrics = map[string]MetricDef{
	"slot-coverage":    {ID: "slot-coverage", Version: 1, Unit: "ratio", Kind: "ratio"},
	"field-missing":    {ID: "field-missing", Version: 1, Unit: "ratio", Kind: "ratio"},
	"ohlcv-violations": {ID: "ohlcv-violations", Version: 1, Unit: "count", Kind: "count"},
	"duplicate-count":  {ID: "duplicate-count", Version: 1, Unit: "count", Kind: "count"},
	"observed-count":   {ID: "observed-count", Version: 1, Unit: "count", Kind: "count"},
	"final-count":      {ID: "final-count", Version: 1, Unit: "count", Kind: "count"},
}

type QualityRow struct {
	SeriesID      string       `json:"seriesId"`
	Window        domain.Range `json:"window"`
	MetricID      string       `json:"metricId"`
	MetricVersion int64        `json:"metricVersion"`
	Value         any          `json:"value"` // string ratio | int64 count | nil
	Unit          string       `json:"unit"`
	ValidCount    int          `json:"validCount"`
	ExcludedCount int          `json:"excludedCount"`
	Reason        *string      `json:"reason"`
	EvidenceIDs   []string     `json:"evidenceIds"`
}

func strptr(s string) *string { return &s }

// ComputeQuality evaluates registered metrics over bar rows.
// fieldIDs applies to field-missing (default: turnover). Unknown metric
// IDs are an input error — never silently skipped (04 metric registry).
func ComputeQuality(bars []domain.Bar, window domain.Range, listingStart time.Time, listingKnown bool, metricIDs, fieldIDs []string, evidence []string) ([]QualityRow, error) {
	if len(fieldIDs) == 0 {
		fieldIDs = []string{"turnover"}
	}
	var rows []QualityRow
	inWindow := make([]domain.Bar, 0, len(bars))
	for _, b := range bars {
		if !b.OpenTime.Before(window.Start) && b.OpenTime.Before(window.End) {
			inWindow = append(inWindow, b)
		}
	}
	seriesID := ""
	if len(inWindow) > 0 {
		seriesID = inWindow[0].SeriesID
	}
	for _, id := range metricIDs {
		def, ok := Metrics[id]
		if !ok {
			return nil, fmt.Errorf("unknown metric id: %s", id)
		}
		row := QualityRow{
			SeriesID: seriesID, Window: window, MetricID: id,
			MetricVersion: def.Version, Unit: def.Unit, EvidenceIDs: evidence,
		}
		switch id {
		case "slot-coverage":
			rep := domain.CheckSlots(window, listingStart, time.Time{}, openTimes(inWindow))
			row.ValidCount = rep.Observed
			row.ExcludedCount = rep.Expected - rep.Observed
			if rep.Coverage != nil {
				row.Value = *rep.Coverage
			} else {
				row.Reason = strptr(rep.Reason)
			}
		case "field-missing":
			// Per first requested field; several fields are evaluated by
			// the caller issuing one metric row per field via fieldIDs[0]
			// semantics documented in the handler (04: beide Ursachen
			// getrennt — missing vs null counted in Reason detail).
			f := fieldIDs[0]
			missing, nulls := 0, 0
			for _, b := range inWindow {
				switch b.Presence[f] {
				case domain.Missing:
					missing++
				case domain.Null:
					nulls++
				}
			}
			row.ValidCount = len(inWindow) - missing - nulls
			row.ExcludedCount = missing + nulls
			if len(inWindow) > 0 {
				ratio := ratioOf(missing+nulls, len(inWindow))
				row.Value = ratio
				row.Reason = strptr(fmt.Sprintf("missing=%d null=%d field=%s", missing, nulls, f))
			} else {
				row.Reason = strptr("no observed rows")
			}
		case "ohlcv-violations":
			v := 0
			for _, b := range inWindow {
				if b.Presence["open"] == domain.Present && b.Presence["high"] == domain.Present &&
					b.Presence["low"] == domain.Present && b.Presence["close"] == domain.Present {
					if !(domain.DecimalLE(b.Low, b.Open) && domain.DecimalLE(b.Low, b.Close) &&
						domain.DecimalGE(b.High, b.Open) && domain.DecimalGE(b.High, b.Close)) {
						v++
					}
				}
			}
			row.Value = int64(v)
			row.ValidCount = len(inWindow) - v
			row.ExcludedCount = v
		case "duplicate-count":
			seen := map[time.Time]int{}
			dups := 0
			for _, b := range inWindow {
				seen[b.OpenTime]++
				if seen[b.OpenTime] > 1 {
					dups++
				}
			}
			row.Value = int64(dups)
			row.ValidCount = len(seen)
			row.ExcludedCount = dups
		case "observed-count":
			row.Value = int64(len(inWindow))
			row.ValidCount = len(inWindow)
		case "final-count":
			n := 0
			for _, b := range inWindow {
				if b.Final {
					n++
				}
			}
			row.Value = int64(n)
			row.ValidCount = n
			row.ExcludedCount = len(inWindow) - n
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func openTimes(bars []domain.Bar) []time.Time {
	out := make([]time.Time, 0, len(bars))
	for _, b := range bars {
		out = append(out, b.OpenTime)
	}
	return out
}

func ratioOf(num, den int) string {
	if den == 0 {
		return "0"
	}
	s, err := domain.CanonicalDecimal(fmt.Sprintf("%d.%010d", num*10000000000/den/10000000000, (num*10000000000/den)%10000000000))
	if err == nil {
		return s
	}
	// Fallback exact scaling (num/den < 1 in all metric uses).
	scaled := int64(num) * 10000000000 / int64(den)
	str := fmt.Sprintf("0.%010d", scaled)
	c, _ := domain.CanonicalDecimal(str)
	return c
}
