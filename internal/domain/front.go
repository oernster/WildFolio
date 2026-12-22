package domain

import (
	"cmp"
	"slices"
)

// FrontSize is how many species the front page shows (FR-005).
const FrontSize = 8

// Highlights are the species worth looking for in month m of region r, those
// with the highest season figures first (FR-004).
func (g *Guide) Highlights(m Month, r Region) []int {
	in, _ := g.ranked(m, r)
	return in
}

// ranked are the species of month m: its highlights, then the others with
// records in it, each part by season figure.
func (g *Guide) ranked(m Month, r Region) (highlights, others []int) {
	figure := make([]float64, len(g.Species))
	for i, s := range g.Species {
		year := g.Season(i, r)
		figure[i] = year.Figures[m]
		switch {
		case s.highlight(year, m):
			highlights = append(highlights, i)
		case year.Counted[m] > 0:
			others = append(others, i)
		}
	}
	for _, part := range [][]int{highlights, others} {
		slices.SortStableFunc(part, func(i, j int) int {
			return cmp.Or(cmp.Compare(figure[j], figure[i]), g.byName(i, j))
		})
	}
	return highlights, others
}

// spread is order with one of every group before a second of any, one group
// at a time in the order each is first met.
func (g *Guide) spread(order []int) []int {
	var out []int
	for left := slices.Clone(order); len(left) > 0; {
		taken := map[Group]bool{}
		left = slices.DeleteFunc(left, func(i int) bool {
			group := g.Species[i].Group
			if taken[group] {
				return false
			}
			taken[group] = true
			out = append(out, i)
			return true
		})
	}
	return out
}

// Front are the species on the front page on day of month m, the first of them
// leading: the next highlight leads each day; the rest follow, one from every
// group before a second from any. A month short of highlights is filled with
// the others recorded in it (FR-005, FR-006).
func (g *Guide) Front(m Month, r Region, day int) []int {
	highlights, others := g.ranked(m, r)
	pool := highlights
	var out []int
	if n := len(pool); n > 0 {
		lead := (day - 1) % n
		led := g.Species[pool[lead]].Group
		rest := slices.Concat(pool[lead+1:], pool[:lead])
		// The lead's own group waits until every other has had its turn.
		slices.SortStableFunc(rest, func(i, j int) int {
			return cmp.Compare(b2i(g.Species[i].Group == led), b2i(g.Species[j].Group == led))
		})
		out = append([]int{pool[lead]}, g.spread(rest)...)
	}
	out = append(out, g.spread(others)...)
	return out[:min(FrontSize, len(out))]
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// InHabitat are the species living in h, the highlights of month m first, each
// part by name (FR-017).
func (g *Guide) InHabitat(h Habitat, m Month, r Region) []int {
	in := g.named(func(s Species) bool { return slices.Contains(s.Habitats, h) })
	return g.highlightsFirst(in, m, r)
}

func (g *Guide) highlightsFirst(of []int, m Month, r Region) []int {
	now := g.Highlights(m, r)
	slices.SortStableFunc(of, func(i, j int) int {
		return cmp.Compare(b2i(slices.Contains(now, j)), b2i(slices.Contains(now, i)))
	})
	return of
}
