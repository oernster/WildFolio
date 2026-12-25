// Package theme is where the guide's colours live: the shared module's, one
// pure hue or black for each group, since a muted shade reads as grey on the
// panel (NFR-COLOUR-001).
package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"

	"wildfolio/internal/domain"
	"wildfolio/internal/domain/ink"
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

var inks = [ink.Hues]color.RGBA{
	ink.Black: shared.Black, ink.Grey: shared.Grey, ink.White: shared.White, ink.Blue: shared.Blue, ink.Red: shared.Red,
	ink.Green: shared.Green, ink.Yellow: shared.Yellow, ink.Cyan: shared.Cyan, ink.Magenta: shared.Magenta, ink.Orange: shared.Orange,
}

// Ink is the colour a pen writes in (FR-052).
func Ink(h ink.Hue) color.RGBA { return inks[h] }

// Group is a group's colour and the one its sign is drawn in upon it.
func Group(g domain.Group) (ground, ink color.RGBA) { return groups[g], shared.On(groups[g]) }
