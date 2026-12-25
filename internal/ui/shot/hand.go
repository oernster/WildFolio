package shot

import (
	"remarkablepro-common/domain/surface"

	"wildfolio/internal/application"
	"wildfolio/internal/domain"
	"wildfolio/internal/domain/ink"
)

// shelf keeps no notebook: each is written for its picture.
type shelf struct{}

func (shelf) Read(int) (ink.Book, error) { return ink.Book{}, nil }
func (shelf) Write(int, ink.Book) error  { return nil }
func (shelf) Remove(int) error           { return nil }
func (shelf) Highest() int               { return 0 }

// letters are the strokes of a plain hand, x to the right and y down from the
// line, ten units to a small letter; each ends with how wide it is.
var letters = map[rune]struct {
	strokes [][][2]float64
	wide    float64
}{
	'1': {[][][2]float64{{{2, -16}, {7, -20}, {7, -10}, {7, 0}}}, 11},
	'4': {[][][2]float64{{{8, -20}, {0, -6}, {12, -6}}, {{9, -12}, {9, 0}}}, 14},
	'R': {[][][2]float64{{{1, 0}, {1, -10}, {1, -20}, {9, -18}, {8, -11}, {1, -10}, {10, 0}}}, 12},
	'S': {[][][2]float64{{{10, -17}, {6, -20}, {1, -17}, {2, -12}, {9, -8}, {10, -3}, {5, 0}, {0, -3}}}, 12},
	'a': {[][][2]float64{{{8, -9}, {4, -10}, {0, -5}, {3, 0}, {8, -5}, {8, -10}, {8, -2}, {10, 0}}}, 11},
	'b': {[][][2]float64{{{1, -20}, {1, -9}, {1, 0}, {1, -6}, {5, -10}, {9, -5}, {5, 0}, {1, -2}}}, 11},
	'e': {[][][2]float64{{{0, -5}, {5, -5}, {8, -7}, {5, -10}, {0, -5}, {4, 0}, {9, -2}}}, 10},
	'f': {[][][2]float64{{{8, -19}, {4, -19}, {3, -12}, {3, 0}}, {{0, -10}, {7, -11}}}, 8},
	'g': {[][][2]float64{{{8, -9}, {4, -10}, {0, -5}, {3, 0}, {8, -5}, {8, -10}, {8, 3}, {5, 8}, {0, 6}}}, 11},
	'h': {[][][2]float64{{{1, -20}, {1, -10}, {1, 0}, {1, -6}, {5, -10}, {8, -7}, {8, 0}}}, 11},
	'i': {[][][2]float64{{{1, -10}, {1, -3}, {3, 0}}, {{2, -15}}}, 5},
	'k': {[][][2]float64{{{1, -20}, {1, 0}}, {{8, -10}, {1, -4}, {9, 0}}}, 10},
	'l': {[][][2]float64{{{1, -20}, {1, -3}, {4, 0}}}, 5},
	'n': {[][][2]float64{{{1, -10}, {1, 0}, {1, -6}, {5, -10}, {8, -7}, {8, 0}}}, 11},
	'o': {[][][2]float64{{{5, -10}, {0, -5}, {4, 0}, {9, -5}, {5, -10}}}, 11},
	'r': {[][][2]float64{{{1, -10}, {1, 0}, {1, -6}, {5, -10}, {8, -9}}}, 9},
	's': {[][][2]float64{{{7, -9}, {3, -10}, {1, -7}, {7, -4}, {5, 0}, {0, -1}}}, 9},
	't': {[][][2]float64{{{3, -17}, {3, -3}, {7, 0}}, {{0, -11}, {7, -12}}}, 8},
	'v': {[][][2]float64{{{0, -10}, {4, 0}, {9, -11}}}, 10},
	'w': {[][][2]float64{{{0, -10}, {3, 0}, {7, -8}, {10, 0}, {14, -11}}}, 15},
	'y': {[][][2]float64{{{0, -10}, {4, -1}}, {{9, -10}, {4, 2}, {0, 8}}}, 10},
	',': {[][][2]float64{{{2, -1}, {0, 4}}}, 5},
	' ': {nil, 8},
}

// size is how many units of the page one of a letter's takes.
const size = 4.6

// says writes words from (x, y) on the page with the tools in hand.
func says(n *application.Notebook, words string, x, y float64) {
	for _, r := range words {
		l := letters[r]
		for _, stroke := range l.strokes {
			at := func(p [2]float64) ink.Point { return ink.Point{X: x + p[0]*size, Y: y + p[1]*size} }
			passes(n, smooth(stroke), at)
		}
		x += l.wide * size
	}
}

// passes draws a stroke, pressed less as it starts and ends.
func passes(n *application.Notebook, through [][2]float64, at func([2]float64) ink.Point) {
	const least, more = 0.35, 0.5
	n.Down(at(through[0]), surface.Nib{Pressure: least})
	for i, p := range through {
		way := float64(i) / float64(len(through))
		n.Moved(at(p), surface.Nib{Pressure: least + more*4*way*(1-way)})
	}
	n.Up()
}

// smooth rounds a stroke through its points.
func smooth(p [][2]float64) (out [][2]float64) {
	const steps = 8
	if len(p) < 3 {
		return p
	}
	end := func(i int) [2]float64 { return p[min(max(i, 0), len(p)-1)] }
	for i := range p[1:] {
		a, b, c, d := end(i-1), end(i), end(i+1), end(i+2)
		for s := range steps {
			t := float64(s) / steps
			var q [2]float64
			for n := range q {
				q[n] = 0.5 * (2*b[n] + (c[n]-a[n])*t + (2*a[n]-5*b[n]+4*c[n]-d[n])*t*t + (3*b[n]-a[n]-3*c[n]+d[n])*t*t*t)
			}
			out = append(out, q)
		}
	}
	return append(out, p[len(p)-1])
}

// jots writes words by hand in a field of a sighting.
func jots(d *application.Desk, s domain.Sighting, f domain.Field, words string) domain.Sighting {
	const left, foot = 40, 190
	n := d.Jot(s, f)
	says(n, words, left, foot)
	return s.Written(f, n.Strokes())
}

// write fills a page as a watcher might and circles some of it.
func write(n *application.Notebook) {
	const left, firstLine, line = 70.0, 270.0, 92.0
	first := n.Tools()
	draws := func(p ink.Pen, h ink.Hue) { n.Take(first.WithPen(p).WithHue(h)) }

	draws(ink.Highlighter, ink.Yellow)
	passes(n, [][2]float64{{left, firstLine - 20}, {left + 860, firstLine - 20}}, func(p [2]float64) ink.Point { return ink.Point{X: p[0], Y: p[1]} })
	draws(ink.Ballpoint, ink.Black)
	says(n, "Seven in the rowan", left, firstLine)
	draws(ink.Paintbrush, ink.Red)
	says(n, "by the gate,", left, firstLine+line)
	draws(ink.Pencil, ink.Black)
	says(n, "on the berries, as they often are", left, firstLine+line+line)
	draws(ink.Marker, ink.Blue)
	says(n, "a soft trill", left+500, firstLine+5*line)
	draws(ink.Fineliner, ink.Black)
	says(n, "seven yet to go by noon", left, firstLine+10*line)
	n.Layer(application.LayerAdd)
	n.OnLayer(0)
	circles(n)
}

// circles selects the words "a soft trill".
func circles(n *application.Notebook) {
	t := n.Tools()
	t.Tool = application.Selects
	n.Take(t)
	round := [][2]float64{{510, 618}, {1170, 618}, {1170, 770}, {510, 770}}
	passes(n, round, func(p [2]float64) ink.Point { return ink.Point{X: p[0], Y: p[1]} })
}
