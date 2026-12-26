package shot

import (
	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/scrawl"

	"wildfolio/internal/application"
	"wildfolio/internal/domain"
)

// shelf keeps no notebook: each is written for its picture.
type shelf struct{}

func (shelf) Read(int) (ink.Book, error) { return ink.Book{}, nil }
func (shelf) Write(int, ink.Book) error  { return nil }
func (shelf) Remove(int) error           { return nil }
func (shelf) Highest() int               { return 0 }

// jots writes words by hand in a field of a sighting.
func jots(d *application.Desk, s domain.Sighting, f domain.Field, words string) domain.Sighting {
	const left, foot = 40, 190
	n := d.Jot(s, f)
	scrawl.Says(n, words, left, foot)
	return s.Written(f, n.Strokes())
}

// write fills a page as a watcher might and circles some of it.
func write(n *notebook.Notebook) {
	const left, firstLine, line = 70.0, 270.0, 92.0
	first := n.Tools()
	draws := func(p ink.Pen, h ink.Hue) { n.Take(first.WithPen(p).WithHue(h)) }

	draws(ink.Highlighter, ink.Yellow)
	scrawl.Pass(n, [][2]float64{{left, firstLine - 20}, {left + 860, firstLine - 20}}, func(p [2]float64) ink.Point { return ink.Point{X: p[0], Y: p[1]} })
	draws(ink.Ballpoint, ink.Black)
	scrawl.Says(n, "Seven in the rowan", left, firstLine)
	draws(ink.Paintbrush, ink.Red)
	scrawl.Says(n, "by the gate,", left, firstLine+line)
	draws(ink.Pencil, ink.Black)
	scrawl.Says(n, "on the berries, as they often are", left, firstLine+line+line)
	draws(ink.Marker, ink.Blue)
	scrawl.Says(n, "a soft trill", left+500, firstLine+5*line)
	draws(ink.Fineliner, ink.Black)
	scrawl.Says(n, "seven yet to go by noon", left, firstLine+10*line)
	n.Layer(notebook.LayerAdd)
	n.OnLayer(0)
	circles(n)
}

// circles selects the words "a soft trill".
func circles(n *notebook.Notebook) {
	t := n.Tools()
	t.Tool = notebook.Selects
	n.Take(t)
	round := [][2]float64{{510, 618}, {1170, 618}, {1170, 770}, {510, 770}}
	scrawl.Pass(n, round, func(p [2]float64) ink.Point { return ink.Point{X: p[0], Y: p[1]} })
}
