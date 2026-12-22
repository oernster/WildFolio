package paint

import (
	"image"
	"image/color"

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

// curve is the line from a point through cubic curves, each given by its two
// handles and its end.
func curve(from [2]float64, bends ...[6]float64) line {
	const steps = 12
	out := line{from}
	for _, b := range bends {
		p := out[len(out)-1]
		for i := 1; i <= steps; i++ {
			t := float64(i) / steps
			u := 1 - t
			var at [2]float64
			for axis := range at {
				at[axis] = u*u*u*p[axis] + 3*u*u*t*b[axis] + 3*u*t*t*b[axis+2] + t*t*t*b[axis+4]
			}
			out = append(out, at)
		}
	}
	return out
}

func mirrored(l line) line {
	out := make(line, len(l))
	for i, p := range l {
		out[i] = [2]float64{-p[0], p[1]}
	}
	return out
}

func closed(l line) line { return append(l[:len(l):len(l)], l[0]) }

// The lines of the groups' signs.
var (
	bird = append(append(curve([2]float64{-34, 6}, [6]float64{-20, -14, 0, -22, 14, -14}, [6]float64{18, -26, 32, -24, 34, -12}),
		[2]float64{44, -8}), curve([2]float64{34, -4}, [6]float64{32, 16, 8, 28, -14, 18})...)
	birdTail = [2]float64{-38, 24}

	foxFace = closed(line{{-26, -30}, {-14, -14}, {14, -14}, {26, -30}, {28, 4}, {0, 32}, {-28, 4}})
	eyes    = line{{-11, 0}, {11, 0}}

	snake = []line{
		curve([2]float64{-32, 22}, [6]float64{-32, 4, -8, 6, -8, -8}, [6]float64{-8, -24, -30, -20, -30, -8}),
		curve([2]float64{-32, 22}, [6]float64{-10, 34, 30, 30, 30, 6}, [6]float64{30, -8, 14, -8, 14, 4}),
	}

	upperWing = curve([2]float64{0, -8}, [6]float64{-14, -34, -38, -26, -34, -8}, [6]float64{-32, 4, -12, 4, 0, 0})
	lowerWing = curve([2]float64{0, 4}, [6]float64{-20, 6, -26, 24, -14, 26}, [6]float64{-6, 26, 0, 14, 0, 8})
	butterfly = []line{{{0, -20}, {0, 26}}, upperWing, mirrored(upperWing), lowerWing, mirrored(lowerWing)}

	petals = line{{0, -20}, {19, -6}, {12, 16}, {-12, 16}, {-19, -6}}
	trunk  = []line{{{0, 34}, {0, 4}}, {{0, 14}, {12, 4}}}

	mushroom = []line{
		closed(curve([2]float64{-34, 0}, [6]float64{-30, -36, 30, -36, 34, 0})),
		{{-9, 2}, {-12, 32}, {12, 32}, {9, 2}},
	}
	shell = []line{
		closed(append(line{{0, 26}}, curve([2]float64{-32, -2}, [6]float64{-26, -34, 26, -34, 32, -2})...)),
		{{0, 26}, {-14, -22}}, {{0, 26}, {0, -26}}, {{0, 26}, {14, -22}},
	}
)

// circle draws a circle's line.
func circle(c canvas.Canvas, x, y, r, width float64, ink color.Color) {
	c.Ring(x, y, r+width/2, width, ink)
}

// sign draws a group's sign on its colour, filling r (FR-003).
func (s *sheet) sign(g domain.Group, r image.Rectangle) {
	ground, ink := theme.Group(g)
	s.Fill(r, ground)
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
	case domain.Fungi:
		strokes(mushroom...)
	case domain.Seashore:
		strokes(shell...)
	}
}

// The lines of the signs along the foot.
var (
	query = []line{
		curve([2]float64{-9, -7}, [6]float64{-9, -20, 10, -20, 10, -7}, [6]float64{10, 2, 0, 2, 0, 9}),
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
