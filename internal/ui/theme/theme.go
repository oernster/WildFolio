// Package theme is where the guide's colours live: the shared module's, pure
// hues, black or grey alone, since a muted shade reads as grey on the panel
// (NFR-COLOUR-001).
package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"

	"wildfolio/internal/application"
	"wildfolio/internal/domain"
)

// The page's ground and its ink, its notes and a button that does nothing.
var (
	White = shared.White
	Black = shared.Black
	Note  = shared.Red
	Idle  = shared.Idle
)

// Look is how a group's sign is coloured. Ground is the hue of its bars too;
// Corner is that of the lower right half of a sign split from corner to corner,
// the same as Ground where it is not.
type Look struct{ Ground, Corner, Ink color.RGBA }

func plain(c color.RGBA) Look { return Look{Ground: c, Corner: c, Ink: shared.On(c)} }

// The pure hues and black are the first eight groups'; the three plants without
// flowers have the split grounds and the grey.
var groups = map[domain.Group]Look{
	domain.Birds: plain(shared.Blue), domain.Mammals: plain(shared.Orange), domain.Herps: plain(shared.Yellow), domain.Invertebrates: plain(shared.Red),
	domain.Flowers: plain(shared.Purple), domain.Trees: plain(shared.Green), domain.Fungi: plain(shared.Black), domain.Seashore: plain(shared.Cyan),
	domain.Ferns: {Ground: shared.Green, Corner: shared.White, Ink: shared.Black}, domain.Mosses: {Ground: shared.Green, Corner: shared.Yellow, Ink: shared.Black},
	domain.Lichens: plain(shared.Idle),
}

// Group is a group's look.
func Group(g domain.Group) Look { return groups[g] }

// Shades are those of a country by its number of records, with the words of the
// key (FR-072).
var Shades = shared.Tints{
	{Least: application.FewRecords, Col: shared.Yellow, Words: "Few: 1 to 9"},
	{Least: application.SomeRecords, Col: shared.Orange, Words: "10 to 999"},
	{Least: application.ManyRecords, Col: shared.Red, Words: "1,000 up"},
	{Col: shared.White, Words: "None"},
}
