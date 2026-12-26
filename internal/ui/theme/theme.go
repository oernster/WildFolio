// Package theme is where the guide's colours live: the shared module's, one
// pure hue or black for each group, since a muted shade reads as grey on the
// panel (NFR-COLOUR-001).
package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"

	"wildfolio/internal/domain"
)

// The page's ground and its ink, its notes and a button that does nothing.
var (
	White = shared.White
	Black = shared.Black
	Note  = shared.Red
	Idle  = shared.Idle
)

var groups = map[domain.Group]color.RGBA{
	domain.Birds: shared.Blue, domain.Mammals: shared.Orange, domain.Herps: shared.Yellow, domain.Invertebrates: shared.Red,
	domain.Flowers: shared.Purple, domain.Trees: shared.Green, domain.Fungi: shared.Black, domain.Seashore: shared.Cyan,
}

// Group is a group's colour and the one its sign is drawn in upon it.
func Group(g domain.Group) (ground, ink color.RGBA) { return groups[g], shared.On(groups[g]) }
