package sources

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/domain/letters"

	"wildfolio/internal/domain"
)

// ErrCountry is a country or an area of Kew's checklist the list of countries
// does not name (DATA-010, DATA-011).
var ErrCountry = errors.New("not in the list of countries")

// Country is a country or territory GBIF counts by, by its two letters: its
// name and the areas of Kew's checklist that lie in it.
type Country struct {
	Code, Name string
	Areas      []string
}

// Countries are all of them.
type Countries []Country

// ReadCountries reads the list: two letters, an equals sign and a name. The
// areas follow a semicolon.
func ReadCountries(text string) (Countries, error) {
	var out Countries
	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, comment) {
			continue
		}
		code, rest, ok := strings.Cut(line, " = ")
		if !ok || slices.ContainsFunc(out, func(c Country) bool { return c.Code == code }) {
			return nil, fmt.Errorf("%w: countries: %q", ErrList, line)
		}
		name, areas, some := strings.Cut(rest, "; ")
		c := Country{Code: code, Name: name}
		if some {
			c.Areas = parts(areas)
		}
		out = append(out, c)
	}
	return out, nil
}

// Names are the countries' names by their letters.
func (cs Countries) Names() map[string]string {
	out := map[string]string{}
	for _, c := range cs {
		out[c.Code] = c.Name
	}
	return out
}

// of are the letters of the countries an area lies in.
func (cs Countries) of(area string) (out []string, err error) {
	for _, c := range cs {
		if slices.Contains(c.Areas, area) {
			out = append(out, c.Code)
		}
	}
	if out == nil {
		err = fmt.Errorf("%w: the area %q", ErrCountry, area)
	}
	return out, err
}

// The records counted by country (DATA-007): neither fossils nor what is grown
// or kept, with no known fault in their position.
var wild = []string{"HUMAN_OBSERVATION", "OBSERVATION", "MACHINE_OBSERVATION", "PRESERVED_SPECIMEN", "MATERIAL_SAMPLE", "MATERIAL_CITATION", "OCCURRENCE"}

// nowhere are GBIF's letters for a country not known and for the high seas.
var nowhere = []string{"ZZ", "XZ"}

// mostCountries is more than there are.
const mostCountries = 300

// Recorded is how many records there are of a species in each country, by the
// country's letters. No other part of where they are is asked for.
func (g GBIF) Recorded(ctx context.Context, key int) (map[string]int, error) {
	counted, err := g.counts(ctx, url.Values{
		"license": licences, "year": {years}, "occurrenceStatus": {"PRESENT"}, "basisOfRecord": wild, "hasGeospatialIssue": {"false"},
		"taxonKey": {strconv.Itoa(key)}, "facet": {"country"}, "facetLimit": {strconv.Itoa(mostCountries)}, "limit": {"0"},
	})
	if err != nil {
		return nil, err
	}
	out := map[string]int{}
	for _, c := range counted {
		if !slices.Contains(nowhere, c.Name) {
			out[c.Name] = c.Count
		}
	}
	return out, nil
}

// kew is the World Checklist of Vascular Plants of the Royal Botanic Gardens,
// Kew, among GBIF's datasets.
const kew = "f382f0ce-323a-4091-bb9f-add557f3a9a2"

// What the checklist says of a plant in an area.
const (
	introduced = "INTRODUCED"
	doubtful   = "DOUBTFUL"
)

// listed is a plant in an area of the checklist.
type listed struct{ Locality, EstablishmentMeans, Status string }

// Introduced are the countries where every area of Kew's checklist that lists a
// plant says it was introduced; none for a plant it has no entry for (DATA-009).
func (g GBIF) Introduced(ctx context.Context, key int, all Countries) ([]string, error) {
	var known struct {
		Results []struct{ Key, AcceptedKey int }
	}
	if err := g.ask(ctx, fmt.Sprintf("/species/%d/related", key), url.Values{"datasetKey": {kew}}, &known); err != nil || len(known.Results) == 0 {
		return nil, err
	}
	entry := known.Results[0]
	areas, err := g.listed(ctx, cmp.Or(entry.AcceptedKey, entry.Key))
	if err != nil {
		return nil, err
	}
	brought := map[string]bool{}
	for _, a := range areas {
		if a.Status == doubtful {
			continue
		}
		in, err := all.of(a.Locality)
		if err != nil {
			return nil, err
		}
		for _, c := range in {
			before, told := brought[c]
			brought[c] = a.EstablishmentMeans == introduced && (before || !told)
		}
	}
	var out []string
	for c, so := range brought {
		if so {
			out = append(out, c)
		}
	}
	slices.Sort(out)
	return out, nil
}

// listed are the areas of an entry of the checklist, page after page.
func (g GBIF) listed(ctx context.Context, entry int) ([]listed, error) {
	const page = 500
	var out []listed
	for {
		var got struct {
			Results      []listed
			EndOfRecords bool
		}
		query := url.Values{"limit": {strconv.Itoa(page)}, "offset": {strconv.Itoa(len(out))}}
		if err := g.ask(ctx, fmt.Sprintf("/species/%d/distributions", entry), query, &got); err != nil {
			return nil, err
		}
		if out = append(out, got.Results...); got.EndOfRecords || len(got.Results) == 0 {
			return out, nil
		}
	}
}

// vascular are the groups Kew's checklist covers.
var vascular = []domain.Group{domain.Flowers, domain.Trees, domain.Ferns}

// Where is where a species is recorded, the most records first and by name
// where equal (FR-074).
func (m Maker) Where(ctx context.Context, key int, group domain.Group) ([]domain.RecordedIn, error) {
	records, err := m.GBIF.Recorded(ctx, key)
	if err != nil {
		return nil, err
	}
	var brought []string
	if slices.Contains(vascular, group) {
		if brought, err = m.GBIF.Introduced(ctx, key, m.Countries); err != nil {
			return nil, err
		}
	}
	names := m.Countries.Names()
	out := make([]domain.RecordedIn, 0, len(records))
	for code, n := range records {
		if names[code] == "" {
			return nil, fmt.Errorf("%w: %q", ErrCountry, code)
		}
		out = append(out, domain.RecordedIn{Country: code, Records: n, Introduced: slices.Contains(brought, code)})
	}
	slices.SortFunc(out, func(a, b domain.RecordedIn) int {
		return cmp.Or(b.Records-a.Records, cmp.Compare(letters.Fold(names[a.Country]), letters.Fold(names[b.Country])))
	})
	return out, nil
}
