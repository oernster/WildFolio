package domain_test

import (
	"slices"
	"testing"

	"wildfolio/internal/domain"
)

// FR-083, FR-084: every species comes once before any comes again, the last not
// twice running; when no number can be had the next in the guide's order comes.
func TestASpeciesByChance(t *testing.T) {
	t.Parallel()
	const n = 5
	last := func(below int) (int, bool) { return below - 1, true }
	first := func(int) (int, bool) { return 0, true }
	none := func(int) (int, bool) { return 0, false }
	for name, pick := range map[string]func(int) (int, bool){"the last left": last, "the first left": first, "none to be had": none} {
		var (
			drawn domain.Drawn
			came  []int
		)
		for range 3 * n {
			var at int
			at, drawn = drawn.Next(n, pick)
			if len(came) > 0 && came[len(came)-1] == at {
				t.Fatalf("%s: %d came twice running", name, at)
			}
			came = append(came, at)
		}
		for from := 0; from < len(came); from += n {
			round := slices.Clone(came[from : from+n])
			slices.Sort(round)
			if !slices.Equal(round, []int{0, 1, 2, 3, 4}) {
				t.Errorf("%s: a round is %v", name, came[from:from+n])
			}
		}
	}
	if at, _ := (domain.Drawn{2}).Next(n, none); at != 3 {
		t.Errorf("after 2 comes %d", at)
	}
	if at, _ := (domain.Drawn{0, 4}).Next(n, none); at != 1 {
		t.Errorf("after the last comes %d", at)
	}
}

func TestAGuideOfOneOrNone(t *testing.T) {
	t.Parallel()
	first := func(int) (int, bool) { return 0, true }
	at, drawn := domain.Drawn(nil).Next(1, first)
	if again, _ := drawn.Next(1, first); at != 0 || again != 0 {
		t.Errorf("the only species comes as %d then %d", at, again)
	}
	if at, _ := drawn.Next(0, first); at != -1 {
		t.Errorf("a guide of none gives %d", at)
	}
}
