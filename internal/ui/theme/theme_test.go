package theme

import (
	"image/color"
	"slices"
	"testing"

	shared "remarkablepro-common/ui/theme"

	"wildfolio/internal/domain"
)

// NFR-COLOUR-001, NFR-COLOUR-002: each group has a look of its own in pure hues,
// black, white and the one grey, its sign in black or white; the shades of the
// maps are pure too, no two alike.
func TestOnlyPureHuesAndGreys(t *testing.T) {
	t.Parallel()
	pure := []color.RGBA{shared.Red, shared.Orange, shared.Yellow, shared.Green, shared.Cyan, shared.Blue, shared.Purple, shared.Black}
	seen := map[Look]bool{}
	for _, g := range domain.Groups {
		l := Group(g)
		for _, c := range []color.RGBA{l.Ground, l.Corner} {
			if !slices.Contains(append(pure, shared.White, shared.Idle), c) || l.Ink != shared.On(c) {
				t.Errorf("%s has a sign in %v on %v", g, l.Ink, c)
			}
		}
		if seen[l] {
			t.Errorf("%s looks as another does", g)
		}
		seen[l] = true
	}
	shades := map[color.RGBA]bool{}
	for _, s := range Shades {
		if !slices.Contains(append(pure, shared.White), s.Col) || shades[s.Col] || s.Words == "" {
			t.Errorf("the maps have a shade %v for %q", s.Col, s.Words)
		}
		shades[s.Col] = true
	}
	for _, c := range []color.RGBA{White, Black, Note, Idle} {
		if grey := c.R == c.G && c.G == c.B; !grey && !slices.Contains(pure, c) {
			t.Errorf("%v is neither a grey nor a pure hue", c)
		}
	}
}

// FR-072: the four steps, each at its ends.
func TestTheShadesOfTheMaps(t *testing.T) {
	t.Parallel()
	for n, want := range map[int]color.RGBA{0: shared.White, 1: shared.Yellow, 9: shared.Yellow, 10: shared.Orange, 999: shared.Orange, 1000: shared.Red, 5_000_000: shared.Red} {
		if got := Shades.Counted(n); got != want {
			t.Errorf("%d records are %v, want %v", n, got, want)
		}
	}
}
