package domain

import (
	"cmp"
	"slices"
	"strconv"
	"time"

	"remarkablepro-common/domain/ink"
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

// Field is a part of a sighting that is typed or written by hand.
type Field int

const (
	CountField Field = iota
	PlaceField
	Fields // the number of them
)

// Sighting is one entry in the journal. Key is the species' number, 0 for one
// not named; Name and Scientific are its names when it was saved, so they
// outlive the guide (FR-039). ID tells sightings apart, a later one having the
// higher. A Count of 0 is one not told. Ink is what was written by hand, in the
// units of the box it was written in; a field is never both typed and written.
type Sighting struct {
	ID               int
	Key              int
	Name, Scientific string
	Date             Date
	Count            int
	Sure             bool
	Place, Note      string
	Ink              [Fields][]ink.Stroke
}

// Named reports whether the species is known.
func (s Sighting) Named() bool { return s.Key != 0 }

// Of is s with its species set.
func (s Sighting) Of(sp Species) Sighting {
	s.Key, s.Name, s.Scientific = sp.Key, sp.Name, sp.Scientific
	return s
}

// Typed is what was typed in a field, empty for nothing.
func (s Sighting) Typed(f Field) string {
	if f == PlaceField {
		return s.Place
	}
	if s.Count == 0 {
		return ""
	}
	return strconv.Itoa(s.Count)
}

// Typing is s with words, digits for the count, typed in a field in place of
// anything written there. Nothing typed leaves what was written.
func (s Sighting) Typing(f Field, words string) Sighting {
	if words != "" {
		s.Ink[f] = nil
	}
	if f == PlaceField {
		s.Place = words
	} else {
		s.Count, _ = strconv.Atoi(words) // none for no digits
	}
	return s
}

// Written is s with a field written by hand, in place of anything typed there
// once there is ink.
func (s Sighting) Written(f Field, strokes []ink.Stroke) Sighting {
	if len(strokes) > 0 {
		s = s.Typing(f, "")
	}
	s.Ink[f] = strokes
	return s
}

// Cleared is s with nothing in a field.
func (s Sighting) Cleared(f Field) Sighting {
	s.Ink[f] = nil
	return s.Typing(f, "")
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
