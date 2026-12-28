package application

import (
	"fmt"
	"image"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/figures"
	"remarkablepro-common/domain/geography"
)

// What the page of where a species is recorded says (FR-073). It never says
// that one lives in a country or not: a record tells neither.
const (
	WhereTitle = "Where it is recorded"
	WhereNote  = "Records from 2005 to 2025, not how many there are. Some may be strays or mistakes."
	// CountHeading is over the numbers of the list.
	CountHeading = "Records"

	countriesForm  = "Countries: %d"
	introducedForm = "Introduced (Kew): %d"
	oneForm        = "%s: %s"
	noRecords      = "none"

	recordsCredit    = "Records: GBIF.org. "
	introducedCredit = "Introduced: World Checklist of Vascular Plants, Kew. "
	outlinesCredit   = "Outlines: Natural Earth."
)

// The steps of shade by number of records (FR-072).
const (
	FewRecords  = 1
	SomeRecords = 10
	ManyRecords = 1000
)

// The two maps: the whole world but Antarctica and Europe closer. A map wider
// than its part of the world shows more of it.
var (
	World  = geography.Extent{West: -180, South: -57, East: 180, North: 84, Squeeze: 1}
	Europe = geography.Extent{West: -25, South: 34, East: 45, North: 72, Squeeze: 0.602}
)

// Country is a country with its records, a row of the list (FR-074).
type Country struct {
	Code, Name, Count string
	Records           int
	Introduced        bool
}

// Where is the page of where a species is recorded (FR-070).
type Where struct {
	Item
	Countries []Country
	// Total and Introduced are how many countries there are; nothing is said of
	// introduction where none is told (FR-076).
	Total, Introduced string
	Credit            string
	// Map has no frame yet: which part of the world is drawn how large is the
	// layout's to say.
	Map atlas.MapChart

	names map[string]string
}

// Recorded reports whether any country has a record of species i (FR-071).
func (d *Desk) Recorded(i int) bool { return len(d.Guide.Species[i].Where) > 0 }

// Where is the page of species i.
func (d *Desk) Where(i int) Where {
	w := Where{Item: d.item(i, d.ThisMonth()), Credit: recordsCredit, Map: atlas.MapChart{Outlines: d.ports.Outlines, Counts: map[string]int{}}, names: d.Guide.Countries}
	brought := 0
	for _, r := range w.Item.Where {
		w.Countries = append(w.Countries, Country{
			Code: r.Country, Name: d.Guide.Countries[r.Country], Count: counted(r.Records), Records: r.Records, Introduced: r.Introduced,
		})
		w.Map.Counts[r.Country] = r.Records
		if r.Introduced {
			brought++
		}
	}
	w.Total = fmt.Sprintf(countriesForm, len(w.Countries))
	if brought > 0 {
		w.Introduced = fmt.Sprintf(introducedForm, brought)
		w.Credit += introducedCredit
	}
	w.Credit += outlinesCredit
	return w
}

// counted is a number of records as the list has it: from a million on in
// millions to the nearest tenth.
func counted(n int) string {
	const million, tenth = 1_000_000, 100_000
	if n < million {
		return atlas.Count(n)
	}
	return figures.Decimal{Digits: int64((n + tenth/2) / tenth), Places: 1}.String() + "M"
}

// CountryAt is the letters of the country at a pixel of a map, else of one with
// records close to it, for a small island; empty at sea and on a land with no
// name in the guide (FR-092).
func (d *Desk) CountryAt(m atlas.MapChart, at image.Point) string {
	const exact = 0 // degrees
	if l := m.At(m.Place(float64(at.X), float64(at.Y)), exact, func(string) bool { return false }); l != nil && d.Guide.Countries[l.Code] != "" {
		return l.Code
	}
	return m.Tapped(at)
}

// One names a country with its records, for the one tapped; what the page says
// of them all when none is.
func (w Where) One(code string) string {
	if code == "" {
		return w.Total
	}
	for _, c := range w.Countries {
		if c.Code == code {
			return fmt.Sprintf(oneForm, c.Name, c.Count)
		}
	}
	return fmt.Sprintf(oneForm, w.names[code], noRecords)
}
