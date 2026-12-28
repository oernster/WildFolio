package domain

import "slices"

// Year is how many months one has.
const Year = 12

// Month is a month, 0 for January.
type Month int

// Next is the month by months after m, December being followed by January.
func (m Month) Next(by int) Month { return Month(((int(m)+by)%Year + Year) % Year) }

// Months is a set of months.
type Months [Year]bool

// Any reports whether it holds one.
func (m Months) Any() bool { return m != Months{} }

// Span is the months from first up to and including last, round the year's
// end when last comes before first.
func Span(first, last Month) Months {
	var out Months
	for m := first; ; m = m.Next(1) {
		out[m] = true
		if m == last {
			return out
		}
	}
}

// Run is months that follow one another.
type Run struct{ First, Last Month }

// Runs are the runs of m in the order of the year, one round the year's end
// first. All twelve are one from January.
func (m Months) Runs() []Run {
	var out []Run
	for i := range Month(Year) {
		if !m[i] || m[i.Next(-1)] {
			continue
		}
		last := i
		for m[last.Next(1)] {
			last = last.Next(1)
		}
		r := Run{First: i, Last: last}
		if last < i {
			out = slices.Insert(out, 0, r)
			continue
		}
		out = append(out, r)
	}
	if len(out) == 0 && m.Any() {
		return []Run{{First: 0, Last: Year - 1}}
	}
	return out
}

// Bar is how tall a month stands in a species' year (FR-015).
type Bar int

const (
	Unknown Bar = iota
	Low
	Middling
	Tall
)

// The rules of a season (FR-004, FR-011, FR-015).
const (
	// Peak is the least season figure of a peak month; Half that of a middling
	// one.
	Peak = 1.5
	Half = 0.5
	// LeastPeers is how many records of its peers a month needs for its figure
	// to be worth anything; LeastRecords how many of the species make it a
	// highlight.
	LeastPeers   = 1000
	LeastRecords = 20
)

// figures are the season figures of a species' counts: each month's share of
// its peers' records over the average of the twelve shares. known are the
// months its peers have records enough in; the others count for nothing in
// the average.
func figures(own, peers [Year]int) (out [Year]float64, known Months) {
	var sum float64
	months := 0
	for m := range Year {
		if known[m] = peers[m] >= LeastPeers; known[m] {
			out[m] = float64(own[m]) / float64(peers[m])
			sum += out[m]
			months++
		}
	}
	if sum == 0 {
		return out, known
	}
	mean := sum / float64(months)
	for m := range out {
		out[m] /= mean
	}
	return out, known
}

// Season is a species' year in a region. Borrowed are the months whose figure
// is the United Kingdom's, there being too few records in the region (FR-011).
type Season struct {
	Figures  [Year]float64
	Bars     [Year]Bar
	Borrowed Months
	Counted  [Year]int // the species' records behind each figure
}

// Season works out the year of species i in a region.
func (g *Guide) Season(i int, r Region) Season {
	s := g.Species[i]
	peers := g.Peers[s.Peers]
	whole, wholeKnown := figures(s.Records[UnitedKingdom], peers[UnitedKingdom])
	part, partKnown := figures(s.Records[r], peers[r])
	var out Season
	for m := range Year {
		figure, counted, known := part[m], s.Records[r][m], true
		if !partKnown[m] {
			figure, counted, known = whole[m], s.Records[UnitedKingdom][m], wholeKnown[m]
			out.Borrowed[m] = known
		}
		out.Figures[m], out.Counted[m] = figure, counted
		switch {
		case !known:
			out.Bars[m] = Unknown
		case figure >= Peak:
			out.Bars[m] = Tall
		case figure >= Half:
			out.Bars[m] = Middling
		default:
			out.Bars[m] = Low
		}
	}
	return out
}

// Peaks are the months a species is most recorded in.
func (s Season) Peaks() Months {
	var out Months
	for m, b := range s.Bars {
		out[m] = b == Tall
	}
	return out
}

// highlight reports whether a species is worth looking for in month m: a fern's
// spores do not make it so (FR-004).
func (s Species) highlight(year Season, m Month) bool {
	return s.Flowering[m] || year.Bars[m] == Tall && year.Counted[m] >= LeastRecords
}
