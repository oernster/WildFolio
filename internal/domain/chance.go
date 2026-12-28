package domain

import "slices"

// Drawn are the places in the guide of the species opened by chance, in the
// order they came, since every one last had its turn (FR-083).
type Drawn []int

// Next draws one of the n species of the guide: none again until every one has
// come, nor the last one twice running even then. pick answers a number below
// the one it is given, false when it can have none; then the species after the
// last in the guide's order comes (FR-084). It answers -1 for a guide of none.
func (d Drawn) Next(n int, pick func(int) (int, bool)) (at int, now Drawn) {
	last := -1
	if len(d) > 0 {
		last = d[len(d)-1]
	}
	left := d.left(n, d)
	if len(left) == 0 {
		// Every one has come: all may again, save the last where there is another.
		if d, left = nil, d.left(n, Drawn{last}); len(left) == 0 {
			left = d.left(n, nil)
		}
	}
	if len(left) == 0 {
		return -1, nil
	}
	if i, ok := pick(len(left)); ok {
		at = left[i]
	} else {
		at = left[max(0, slices.IndexFunc(left, func(i int) bool { return i > last }))]
	}
	return at, append(slices.Clone(d), at)
}

// left are the places below n that are not among those come.
func (Drawn) left(n int, come Drawn) []int {
	var out []int
	for i := range n {
		if !slices.Contains(come, i) {
			out = append(out, i)
		}
	}
	return out
}
