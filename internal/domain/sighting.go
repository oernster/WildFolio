package domain

import (
	"strconv"

	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"
)

// What a sighting may hold (FR-032).
const (
	MostCount   = 999
	MostWritten = 200 // letters of a place or a note
)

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
	Date             dates.Date
	Count            int
	Sure             bool
	Place, Note      string
	Ink              [Fields][]ink.Stroke
}

// Number, Numbered and On tell the journal of s: its ID, s with another and
// its date.
func (s Sighting) Number() int { return s.ID }

func (s Sighting) Numbered(id int) Sighting {
	s.ID = id
	return s
}

func (s Sighting) On() dates.Date { return s.Date }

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

// Words are what is in a field; Holding is s with others there, digits for the count.
func (s Sighting) Words(f Field) ink.Words {
	return ink.Words{Typed: s.Typed(f), Strokes: s.Ink[f]}
}

func (s Sighting) Holding(f Field, w ink.Words) Sighting {
	s.Ink[f] = w.Strokes
	if f == PlaceField {
		s.Place = w.Typed
	} else {
		s.Count, _ = strconv.Atoi(w.Typed) // none for no digits
	}
	return s
}

// Typing is s with words, digits for the count, typed in a field in place of
// anything written there. Nothing typed leaves what was written.
func (s Sighting) Typing(f Field, words string) Sighting {
	return s.Holding(f, s.Words(f).Typing(words))
}

// Written is s with a field written by hand, in place of anything typed there
// once there is ink.
func (s Sighting) Written(f Field, strokes []ink.Stroke) Sighting {
	return s.Holding(f, s.Words(f).Written(strokes))
}

// Cleared is s with nothing in a field.
func (s Sighting) Cleared(f Field) Sighting { return s.Holding(f, ink.Words{}) }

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
func LastSeen(all []Sighting, key int) (last dates.Date, ever bool) {
	for _, s := range all {
		if s.Key == key && (!ever || s.Date.After(last)) {
			last, ever = s.Date, true
		}
	}
	return last, ever
}
