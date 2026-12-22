package domain

import (
	"cmp"
	"slices"
	"time"
)

// What a sighting may hold (FR-032).
const (
	MostCount   = 999
	MostWritten = 200 // letters of a place or a note
)

// Date is a day with no time or zone.
type Date struct {
	Year  int
	Month time.Month
	Day   int
}

// DateOf is the day of t where t's clock stands.
func DateOf(t time.Time) Date {
	y, m, d := t.Date()
	return Date{y, m, d}
}

func (d Date) time() time.Time { return time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, time.UTC) }

// Format writes d in a layout of the time package.
func (d Date) Format(layout string) string { return d.time().Format(layout) }

// After reports whether d comes after o.
func (d Date) After(o Date) bool { return d.time().After(o.time()) }

// AddDays is the day n days after d.
func (d Date) AddDays(n int) Date { return DateOf(d.time().AddDate(0, 0, n)) }

// AddMonths is d n months on, the last day of a month too short for it.
func (d Date) AddMonths(n int) Date {
	first := Date{d.Year, d.Month, 1}.time().AddDate(0, n, 0)
	last := first.AddDate(0, 1, -1).Day()
	return Date{first.Year(), first.Month(), min(d.Day, last)}
}

// Sighting is one entry in the journal. Key is the species' number, 0 for one
// not named; Name and Scientific are its names when it was saved, so they
// outlive the guide (FR-039). ID tells sightings apart, a later one having the
// higher.
type Sighting struct {
	ID               int
	Key              int
	Name, Scientific string
	Date             Date
	Count            int
	Sure             bool
	Place, Note      string
}

// Named reports whether the species is known.
func (s Sighting) Named() bool { return s.Key != 0 }

// Of is s with its species set.
func (s Sighting) Of(sp Species) Sighting {
	s.Key, s.Name, s.Scientific = sp.Key, sp.Name, sp.Scientific
	return s
}

// Counting is s with by added to its count, inside what one may be.
func (s Sighting) Counting(by int) Sighting {
	s.Count = min(max(s.Count+by, 1), MostCount)
	return s
}

// LatestFirst puts sightings in the journal's order (FR-034).
func LatestFirst(all []Sighting) {
	slices.SortFunc(all, func(a, b Sighting) int {
		return cmp.Or(b.Date.time().Compare(a.Date.time()), cmp.Compare(b.ID, a.ID))
	})
}

// SpeciesSeen is how many different species are named.
func SpeciesSeen(all []Sighting) int {
	seen := map[int]bool{}
	for _, s := range all {
		if s.Named() {
			seen[s.Key] = true
		}
	}
	return len(seen)
}

// LastSeen is the latest day the species of a key was seen; false for never.
func LastSeen(all []Sighting, key int) (last Date, ever bool) {
	for _, s := range all {
		if s.Key == key && (!ever || s.Date.After(last)) {
			last, ever = s.Date, true
		}
	}
	return last, ever
}
