package sources

import (
	"errors"
	"slices"
	"testing"

	"wildfolio/internal/domain"
	"wildfolio/testkit"
)

// named are the countries of these tests; the Channel Islands' plants are listed
// under France, an area of both.
var named = Countries{
	{Code: "GB", Name: "United Kingdom", Areas: []string{"Great Britain", "Ireland"}}, {Code: "IE", Name: "Ireland", Areas: []string{"Ireland"}},
	{Code: "FR", Name: "France", Areas: []string{"France"}}, {Code: "AX", Name: "Åland"},
}

func TestTheListOfCountries(t *testing.T) {
	t.Parallel()
	got, err := ReadCountries("# a comment\n\nGB = United Kingdom; Great Britain, Ireland\nAX = Åland\n")
	if err != nil || len(got) != 2 || !slices.Equal(got[0].Areas, []string{"Great Britain", "Ireland"}) || got.Names()["AX"] != "Åland" || got[1].Areas != nil {
		t.Errorf("read %+v: %v", got, err)
	}
	for _, text := range []string{"GB United Kingdom", "GB = United Kingdom\nGB = Britain"} {
		if _, err := ReadCountries(text); !errors.Is(err, ErrList) {
			t.Errorf("%q: %v", text, err)
		}
	}
}

// DATA-007: what is counted by country is asked for by country alone, of the
// same years and licences; the high seas and no known country are no country.
func TestTheRecordsOfEachCountry(t *testing.T) {
	t.Parallel()
	g := newGBIF()
	got, err := g.serve(t).Recorded(t.Context(), 7)
	if err != nil || len(got) != 1 || got["GB"] != 30 {
		t.Errorf("counted %v: %v", got, err)
	}
	q := g.asked[0]
	if q.Get("facet") != "country" || q.Get("limit") != "0" || q.Get("year") != "2005,2025" || len(q["license"]) != 2 || q.Get("hasGeospatialIssue") != "false" || slices.Contains(q["basisOfRecord"], "LIVING_SPECIMEN") {
		t.Errorf("asked for %v", q)
	}
}

// DATA-009: a plant is introduced in a country when every area of it that lists
// the plant says so; an area told of doubtfully says nothing.
func TestWhereAPlantIsIntroduced(t *testing.T) {
	t.Parallel()
	const entry = `[{"key":3}]`
	area := func(name, means, status string) string {
		return `{"locality":"` + name + `","establishmentMeans":"` + means + `","status":"` + status + `"}`
	}
	britain, ireland := area("Great Britain", "INTRODUCED", "PRESENT"), area("Ireland", "INTRODUCED", "PRESENT")
	for name, c := range map[string]struct {
		related, areas string
		want           []string
	}{
		"no entry":        {`[]`, `[` + britain + `]`, nil},
		"one area":        {entry, `[` + britain + `]`, []string{"GB"}},
		"both areas":      {entry, `[` + britain + `,` + ireland + `]`, []string{"GB", "IE"}},
		"native in one":   {entry, `[` + britain + `,` + area("Ireland", "NATIVE", "PRESENT") + `]`, nil},
		"native first":    {entry, `[` + area("Ireland", "NATIVE", "PRESENT") + `,` + britain + `]`, nil},
		"doubtful in one": {entry, `[` + britain + `,` + area("Ireland", "NATIVE", "DOUBTFUL") + `]`, []string{"GB"}},
	} {
		g := newGBIF()
		g.related, g.areas = c.related, c.areas
		if got, err := g.serve(t).Introduced(t.Context(), 7, named); err != nil || !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v: %v", name, got, c.want, err)
		}
	}
	g := newGBIF()
	g.related, g.areas = entry, `[`+area("Lyonesse", "INTRODUCED", "PRESENT")+`]`
	if _, err := g.serve(t).Introduced(t.Context(), 7, named); !errors.Is(err, ErrCountry) {
		t.Errorf("an area of no country: %v", err)
	}
}

// FR-074, FR-075: the most records first, then by name; only plants are asked
// of at Kew.
func TestWhereASpeciesIs(t *testing.T) {
	t.Parallel()
	g := newGBIF()
	g.countries = `{"name":"GB","count":3},{"name":"FR","count":9},{"name":"AX","count":3},{"name":"IE","count":3}`
	g.related, g.areas = `[{"key":2,"acceptedKey":3}]`, `[{"locality":"France","establishmentMeans":"INTRODUCED"}]`
	m, _ := maker(t, g)
	for group, brought := range map[domain.Group]bool{domain.Ferns: true, domain.Birds: false} {
		got, err := m.Where(t.Context(), 7, group)
		want := []domain.RecordedIn{{Country: "FR", Records: 9, Introduced: brought}, {Country: "AX", Records: 3}, {Country: "IE", Records: 3}, {Country: "GB", Records: 3}}
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("%s: %v, want %v: %v", group, got, want, err)
		}
	}
	m.Countries = named[:3]
	if _, err := m.Where(t.Context(), 7, domain.Ferns); !errors.Is(err, ErrCountry) {
		t.Errorf("a country not named: %v", err)
	}
}

// FR-089: what the Plant Atlas calls a fern's flowering is its spores.
func TestAFernHasSporesAndNoFlowers(t *testing.T) {
	t.Parallel()
	m, _ := maker(t, newGBIF())
	months := domain.Span(testkit.July, testkit.August)
	e := entry(t)
	m.Plants[e.Scientific] = PlantMonths{Flowering: months}
	for group, fern := range map[domain.Group]bool{domain.Ferns: true, domain.Flowers: false} {
		e.Group = group
		got, err := m.Species(t.Context(), e)
		if err != nil || got.Spores.Any() != fern || got.Flowering.Any() == fern {
			t.Errorf("%s has spores in %v and flowers in %v: %v", group, got.Spores, got.Flowering, err)
		}
	}
}
