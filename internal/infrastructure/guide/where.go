package guide

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"wildfolio/internal/domain"
)

// The file of where species are recorded is lines of text: first two letters
// and the name of each country, then the key of each species and its countries,
// each the two letters, the number of records and a star where the plant was
// introduced. Nothing finer than a country is in it (NFR-PLACE-001).
const (
	letters     = 2
	broughtSign = "*"
)

var errWhere = errors.New("where species are recorded")

func writtenWhere(g *domain.Guide) string {
	var out strings.Builder
	for _, code := range slices.Sorted(maps.Keys(g.Countries)) {
		fmt.Fprintf(&out, "%s %s\n", code, g.Countries[code])
	}
	for _, s := range g.Species {
		fmt.Fprint(&out, s.Key)
		for _, r := range s.Where {
			fmt.Fprintf(&out, " %s%d", r.Country, r.Records)
			if r.Introduced {
				out.WriteString(broughtSign)
			}
		}
		out.WriteString("\n")
	}
	return out.String()
}

func readWhere(text string, g *domain.Guide) error {
	places := map[int]int{}
	for i, s := range g.Species {
		places[s.Key] = i
	}
	g.Countries = map[string]string{}
	for line := range strings.Lines(text) {
		line = strings.TrimRight(line, "\r\n")
		head, rest, _ := strings.Cut(line, " ")
		if len(head) == letters && rest != "" {
			g.Countries[head] = rest
			continue
		}
		key, err := strconv.Atoi(head)
		i, held := places[key]
		if err != nil || !held {
			return fmt.Errorf("%w: %q is of no species", errWhere, line)
		}
		for _, in := range strings.Fields(rest) {
			r, err := recorded(in, g.Countries)
			if err != nil {
				return err
			}
			g.Species[i].Where = append(g.Species[i].Where, r)
		}
	}
	return nil
}

func recorded(in string, names map[string]string) (domain.RecordedIn, error) {
	count, brought := strings.CutSuffix(in, broughtSign)
	if len(count) > letters {
		if n, err := strconv.Atoi(count[letters:]); err == nil && n > 0 && names[count[:letters]] != "" {
			return domain.RecordedIn{Country: count[:letters], Records: n, Introduced: brought}, nil
		}
	}
	return domain.RecordedIn{}, fmt.Errorf("%w: %q is no country with its records", errWhere, in)
}
