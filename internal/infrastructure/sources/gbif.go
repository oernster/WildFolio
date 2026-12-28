package sources

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/infrastructure/webjson"

	"wildfolio/internal/domain"
)

// GBIFAPI is where GBIF answers programs.
const GBIFAPI = "https://api.gbif.org/v1"

// ErrName is a name GBIF does not hold exactly as an accepted one (DATA-004).
var ErrName = errors.New("not an accepted name at GBIF")

// The records counted (DATA-001), which About names.
const (
	country = "GB"
	years   = "2005,2025"
)

var licences = []string{"CC0_1_0", "CC_BY_4_0"}

// nations are GBIF's own names for the parts of the United Kingdom, from the
// Database of Global Administrative Areas; none for the whole.
var nations = [domain.Regions]string{
	domain.England: "GBR.1_1", domain.NorthernIreland: "GBR.2_1", domain.Scotland: "GBR.3_1", domain.Wales: "GBR.4_1",
}

// GBIF asks the Global Biodiversity Information Facility.
type GBIF struct {
	client *http.Client
	api    string
}

// NewGBIF asks at api through client.
func NewGBIF(client *http.Client, api string) GBIF { return GBIF{client: client, api: api} }

func (g GBIF) ask(ctx context.Context, path string, query url.Values, into any) error {
	return webjson.Get(ctx, g.client, "GBIF", g.api+path+"?"+query.Encode(), nil, into)
}

const species = "SPECIES"

// Key is GBIF's number for a name at a rank.
func (g GBIF) Key(ctx context.Context, t Taxon) (int, error) {
	var got struct {
		UsageKey                int
		Status, MatchType, Rank string
	}
	if err := g.ask(ctx, "/species/match", url.Values{"name": {t.Name}, "rank": {t.Rank}, "strict": {"true"}}, &got); err != nil {
		return 0, err
	}
	if got.Status != "ACCEPTED" || got.MatchType != "EXACT" || got.Rank != t.Rank {
		return 0, fmt.Errorf("%w: %s %q is %s, %s, %s", ErrName, t.Rank, t.Name, got.Status, got.MatchType, got.Rank)
	}
	return got.UsageKey, nil
}

// Count is how many records there are of the branches of keys together, by
// region and month.
func (g GBIF) Count(ctx context.Context, keys ...int) (domain.Counts, error) {
	var out domain.Counts
	for r, nation := range nations {
		counted, err := g.facet(ctx, "month", domain.Year, nation, keys)
		if err != nil {
			return out, err
		}
		for _, c := range counted {
			month, err := strconv.Atoi(c.Name)
			if err != nil || month < 1 || month > domain.Year {
				return out, fmt.Errorf("GBIF: %q is no month", c.Name)
			}
			out[r][month-1] = c.Count
		}
	}
	return out, nil
}

// counted is how many records share one value of a facet.
type counted struct {
	Name  string
	Count int
}

// facet is the records of keys in a nation, else all four, counted by a facet:
// its most common values, most of them at most.
func (g GBIF) facet(ctx context.Context, name string, most int, nation string, keys []int) ([]counted, error) {
	query := url.Values{
		"country": {country}, "license": licences, "year": {years}, "occurrenceStatus": {"PRESENT"},
		"facet": {name}, "facetLimit": {strconv.Itoa(most)}, "limit": {"0"},
	}
	for _, k := range keys {
		query.Add("taxonKey", strconv.Itoa(k))
	}
	if nation != "" {
		query.Set("gadmGid", nation)
	}
	return g.counts(ctx, query)
}

// counts is what a search counts by its facet.
func (g GBIF) counts(ctx context.Context, query url.Values) ([]counted, error) {
	var got struct{ Facets []struct{ Counts []counted } }
	if err := g.ask(ctx, "/occurrence/search", query, &got); err != nil || len(got.Facets) == 0 {
		return nil, err
	}
	return got.Facets[0].Counts, nil
}

const (
	// credited is how many datasets are credited by name.
	credited = 3
	// together is how many species GBIF is asked about at once. It answers 200
	// and refuses 250.
	together = 100
	// datasets is more than hold records of so many species: 733 did.
	datasets = 1000
)

// Datasets are the titles of those that gave most records of keys.
func (g GBIF) Datasets(ctx context.Context, keys []int) ([]string, error) {
	records := map[string]int{}
	for some := range slices.Chunk(keys, together) {
		found, err := g.facet(ctx, "datasetKey", datasets, "", some)
		if err != nil {
			return nil, err
		}
		for _, c := range found {
			records[c.Name] += c.Count
		}
	}
	names := slices.SortedFunc(maps.Keys(records), func(a, b string) int {
		return cmp.Or(records[b]-records[a], strings.Compare(a, b))
	})
	var out []string
	for _, name := range names[:min(credited, len(names))] {
		var set struct{ Title string }
		if err := g.ask(ctx, "/dataset/"+url.PathEscape(name), nil, &set); err != nil {
			return nil, err
		}
		out = append(out, set.Title)
	}
	return out, nil
}
