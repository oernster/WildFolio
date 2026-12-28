package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"wildfolio/internal/domain"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/theme"
)

// Every group's sign is drawn about its centre in a square of signSpan units.
const (
	signSpan   = 100
	signStroke = 6
	signEdge   = 2
	footStroke = 5
)

type line = [][2]float64

func closed(l line) line { return append(l[:len(l):len(l)], l[0]) }

// The lines of the groups' signs.
var (
	bird = append(append(screens.Curve([2]float64{-34, 6}, [6]float64{-20, -14, 0, -22, 14, -14}, [6]float64{18, -26, 32, -24, 34, -12}),
		[2]float64{44, -8}), screens.Curve([2]float64{34, -4}, [6]float64{32, 16, 8, 28, -14, 18})...)
	birdTail = [2]float64{-38, 24}

	foxFace = closed(line{{-26, -30}, {-14, -14}, {14, -14}, {26, -30}, {28, 4}, {0, 32}, {-28, 4}})
	eyes    = line{{-11, 0}, {11, 0}}

	snake = []line{
		screens.Curve([2]float64{-32, 22}, [6]float64{-32, 4, -8, 6, -8, -8}, [6]float64{-8, -24, -30, -20, -30, -8}),
		screens.Curve([2]float64{-32, 22}, [6]float64{-10, 34, 30, 30, 30, 6}, [6]float64{30, -8, 14, -8, 14, 4}),
	}

	upperWing = screens.Curve([2]float64{0, -8}, [6]float64{-14, -34, -38, -26, -34, -8}, [6]float64{-32, 4, -12, 4, 0, 0})
	lowerWing = screens.Curve([2]float64{0, 4}, [6]float64{-20, 6, -26, 24, -14, 26}, [6]float64{-6, 26, 0, 14, 0, 8})
	butterfly = []line{{{0, -20}, {0, 26}}, upperWing, screens.Mirrored(upperWing), lowerWing, screens.Mirrored(lowerWing)}

	petals = line{{0, -20}, {19, -6}, {12, 16}, {-12, 16}, {-19, -6}}
	trunk  = []line{{{0, 34}, {0, 4}}, {{0, 14}, {12, 4}}}

	mushroom = []line{
		closed(screens.Curve([2]float64{-34, 0}, [6]float64{-30, -36, 30, -36, 34, 0})),
		{{-9, 2}, {-12, 32}, {12, 32}, {9, 2}},
	}
	shell = []line{
		closed(append(line{{0, 26}}, screens.Curve([2]float64{-32, -2}, [6]float64{-26, -34, 26, -34, 32, -2})...)),
		{{0, 26}, {-14, -22}}, {{0, 26}, {0, -26}}, {{0, 26}, {14, -22}},
	}

	frond = fronds()

	cushion = closed(screens.Curve([2]float64{-38, 34}, [6]float64{-34, 2, 34, 2, 38, 34}))
	stalks  = []line{{{-18, 12}, {-22, -18}}, {{0, 8}, {0, -28}}, {{18, 12}, {22, -18}}}
	caps    = line{{-22, -22}, {0, -32}, {22, -22}}

	die  = closed(line{{-30, -30}, {30, -30}, {30, 30}, {-30, 30}})
	pips = line{{-15, -15}, {15, -15}, {0, 0}, {-15, 15}, {15, 15}}
)

// fronds is a fern's stalk with its leaflets in pairs, shorter towards the tip.
func fronds() []line {
	const up = 12 // from where a pair leaves the stalk to its tips
	out := []line{{{0, 38}, {0, -36}}}
	for _, pair := range [][2]float64{{24, 30}, {9, 25}, {-6, 18}, {-21, 10}} {
		y, wide := pair[0], pair[1]
		out = append(out, line{{-wide, y - up}, {0, y}, {wide, y - up}})
	}
	return out
}

// rosette is the edge of a lichen seen from above.
func rosette() line {
	const (
		lobes, round, deep = 7, 29, 7
		corners            = 90
	)
	var out line
	for i := range corners {
		turn := 2 * math.Pi * float64(i) / corners
		r := round + deep*math.Cos(lobes*turn)
		out = append(out, [2]float64{r * math.Cos(turn), r * math.Sin(turn)})
	}
	return closed(out)
}

// circle draws a circle's line.
func circle(c canvas.Canvas, x, y, r, width float64, ink color.Color) {
	c.Ring(x, y, r+width/2, width, ink)
}

// sign draws a group's sign on its colour, filling r (FR-003).
func (s *sheet) sign(g domain.Group, r image.Rectangle) {
	look := theme.Group(g)
	ink := look.Ink
	s.Fill(r, look.Ground)
	if look.Corner != look.Ground {
		x0, y0, x1, y1 := float64(r.Min.X), float64(r.Min.Y), float64(r.Max.X), float64(r.Max.Y)
		s.Polygon([][2]float64{{x0, y1}, {x1, y1}, {x1, y0}}, look.Corner)
	}
	s.Panel(r, 0, signEdge, nil, theme.Black)
	c := s.Centred(r, signSpan)
	strokes := func(lines ...line) { screens.Strokes(c, ink, signStroke, lines...) }
	switch g {
	case domain.Birds:
		c.Polygon(append(bird[:len(bird):len(bird)], birdTail), ink)
	case domain.Mammals:
		const eye = 6
		strokes(foxFace)
		for _, e := range eyes {
			c.Disc(e[0], e[1], eye, ink)
		}
	case domain.Herps:
		strokes(snake...)
	case domain.Invertebrates:
		strokes(butterfly...)
	case domain.Flowers:
		const heart, petal = 11, 11
		c.Disc(0, 0, heart, ink)
		for _, p := range petals {
			circle(c, p[0], p[1], petal, signStroke, ink)
		}
	case domain.Trees:
		const crown, crownY = 22, -12
		strokes(trunk...)
		circle(c, 0, crownY, crown, signStroke, ink)
	case domain.Ferns:
		strokes(frond...)
	case domain.Mosses:
		const cap = 7
		strokes(append(stalks[:len(stalks):len(stalks)], cushion)...)
		for _, p := range caps {
			c.Disc(p[0], p[1], cap, ink)
		}
	case domain.Fungi:
		strokes(mushroom...)
	case domain.Lichens:
		strokes(rosette())
		for _, cup := range [][3]float64{{-10, -6, 7}, {11, -9, 6}, {3, 13, 8}} {
			circle(c, cup[0], cup[1], cup[2], signStroke, ink)
		}
	case domain.Seashore:
		strokes(shell...)
	}
}

// dieSign draws the sign of any species: a die.
func (s *sheet) dieSign(r image.Rectangle) {
	const pip = 6
	s.Panel(r, 0, signEdge, theme.White, theme.Black)
	c := s.Centred(r, signSpan)
	screens.Strokes(c, theme.Black, signStroke, die)
	for _, p := range pips {
		c.Disc(p[0], p[1], pip, theme.Black)
	}
}

// diamond is the mark of a country a plant was introduced in, about a point.
func (s *sheet) diamond(x, y int) {
	const reach = 15
	a, b := float64(x), float64(y)
	s.Polygon([][2]float64{{a, b - reach}, {a + reach, b}, {a, b + reach}, {a - reach, b}}, theme.Black)
}

// keep draws a button with the ribbon of bookmarks before its label.
func (s *sheet) keep(r image.Rectangle, label string, on bool, act Act, at int) {
	const ribbon, wide, span = 32, 56, 38 // wide is the room it takes with the space after
	s.Button(r, "", on, act, at)
	words := s.TextWidth(label, layout.ReadPx, true)
	s.Fit(label, r.Dx()-wide, 1, layout.ReadPx, canvas.SansBold)
	x, ink := r.Min.X+(r.Dx()-words-wide)/2, theme.Black
	if on {
		ink = theme.White
	}
	mark := s.Centred(image.Rect(x, r.Min.Y, x+ribbon, r.Max.Y), span)
	mark.Polygon(ribbonShape, theme.White)
	atlas.Bookmarks.Sign(mark)
	s.Text(label, x+wide, r.Min.Y+r.Dy()/2+screens.LabelDrop(layout.ReadPx), layout.ReadPx, true, ink, canvas.Start)
}

// ribbonShape is the inside of the shared sign of bookmarks, white on a black
// button too.
var ribbonShape = line{{-18, -28}, {18, -28}, {18, 28}, {0, 12}, {-18, 28}}

// The lines of the signs along the foot.
var (
	query = []line{
		screens.Curve([2]float64{-9, -7}, [6]float64{-9, -20, 10, -20, 10, -7}, [6]float64{10, 2, 0, 2, 0, 9}),
		{{0, 16}, {0, 20}},
	}
	hills = closed(line{{-28, 24}, {-8, -14}, {4, 8}, {12, -4}, {28, 24}})
	book  = []line{
		{{-20, -26}, {20, -26}, {20, 26}, {-20, 26}, {-20, -26}},
		{{-10, -12}, {10, -12}}, {{-10, 0}, {10, 0}}, {{-10, 12}, {4, 12}},
	}
)

// footSign draws the sign of a control along the foot about c's origin.
func footSign(c canvas.Canvas, control int, marked bool) {
	strokes := func(lines ...line) { screens.Strokes(c, theme.Black, footStroke, lines...) }
	switch control {
	case layout.NavHome:
		screens.HouseSign(c, footStroke, marked)
	case layout.NavFind:
		screens.GlassSign(c, footStroke)
	case layout.NavIdentify:
		const round = 26
		circle(c, 0, 0, round, footStroke, theme.Black)
		strokes(query...)
	case layout.NavHabitats:
		const sunX, sunY, sun = 16, -18, 7
		strokes(hills)
		circle(c, sunX, sunY, sun, footStroke, theme.Black)
	case layout.NavJournal:
		strokes(book...)
	}
}
