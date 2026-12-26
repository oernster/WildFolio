package theme

import (
	"image/color"
	"slices"
	"testing"

	shared "remarkablepro-common/ui/theme"

	"wildfolio/internal/domain"
)

// NFR-COLOUR-001, NFR-COLOUR-002: each group has a pure hue or black of its
// own, its sign in whichever of black and white stands out more.
func TestOnlyPureHuesAndGreys(t *testing.T) {
	t.Parallel()
	pure := []color.RGBA{shared.Red, shared.Orange, shared.Yellow, shared.Green, shared.Cyan, shared.Blue, shared.Purple, shared.Black}
	seen := map[color.RGBA]bool{}
	for _, g := range domain.Groups {
		ground, ink := Group(g)
		if !slices.Contains(pure, ground) || seen[ground] {
			t.Errorf("%s is %v, which is no hue of its own", g, ground)
		}
		seen[ground] = true
		if ink != shared.On(ground) {
			t.Errorf("%s has a sign in %v", g, ink)
		}
	}
	for _, c := range []color.RGBA{White, Black, Note, Idle} {
		if grey := c.R == c.G && c.G == c.B; !grey && !slices.Contains(pure, c) {
			t.Errorf("%v is neither a grey nor a pure hue", c)
		}
	}
}
