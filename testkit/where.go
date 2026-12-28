package testkit

import (
	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/geography"

	"wildfolio/internal/domain"
)

// The countries of the made-up guide's maps, squares whose south-west corners
// are at whole degrees. Atlantis is a land of the maps the guide does not name.
var lands = []struct {
	code, name        string
	west, south, side int16
}{
	{"GB", "United Kingdom", -8, 50, 8}, {"FR", "France", 0, 43, 6}, {"US", "United States", -120, 30, 20},
	{"NZ", "New Zealand", 170, -45, 5}, {"BR", "Brazil", -60, -20, 20}, {"XX", "", -40, 20, 5},
}

// ManyCountries is more than one page of the list holds.
const ManyCountries = 30

// recorded gives the guide its countries and where some species are recorded: a
// robin in many, a primrose brought to two of its four, a waxwing nowhere told.
func recorded(g *domain.Guide) {
	g.Countries = map[string]string{}
	for _, l := range lands {
		if l.name != "" {
			g.Countries[l.code] = l.name
		}
	}
	g.Species[Primrose].Where = []domain.RecordedIn{
		{Country: "FR", Records: 22_898}, {Country: "GB", Records: 12_388}, {Country: "NZ", Records: 10, Introduced: true}, {Country: "US", Records: 9, Introduced: true},
	}
	robin := []domain.RecordedIn{{Country: "GB", Records: 1_445_848}, {Country: "FR", Records: 999}}
	for i := range ManyCountries - len(robin) {
		code := string([]byte{byte('Q' + i/26), byte('A' + i%26)})
		g.Countries[code] = "Country " + code
		robin = append(robin, domain.RecordedIn{Country: code, Records: ManyCountries - i})
	}
	g.Species[Robin].Where = robin
}

// Outlines are the made-up maps.
func Outlines() *countries.Outlines {
	var rings geography.Rings
	var out []countries.Land
	for _, l := range lands {
		const u = geography.UnitsPerDegree
		w, s, d := l.west*u, l.south*u, l.side*u
		rings = append(rings, geography.NewRing([]geography.Point{{X: w, Y: s}, {X: w + d, Y: s}, {X: w + d, Y: s + d}, {X: w, Y: s + d}}))
		out = append(out, countries.Land{Code: l.code, Names: []string{l.name}, Land: rings.Land([]int{len(rings) - 1})})
	}
	return countries.NewOutlines(rings, out)
}
