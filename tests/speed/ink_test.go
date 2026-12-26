package speed

import (
	"image"
	"math"
	"slices"
	"testing"
	"time"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/infrastructure/qtfb"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/writing"

	"wildfolio/internal/application"
	"wildfolio/internal/domain"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/paint"
	"wildfolio/testkit"
)

// NFR-INK-003: from a tap on a tool to its choices handed to AppLoad, beside
// the whole page drawn again.
func BenchmarkTool(b *testing.B) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		b.Fatal(err)
	}
	d := application.Open(testkit.Guide(), application.Ports{
		State: &testkit.Kept[application.State]{}, Journal: &testkit.Kept[[]domain.Sighting]{}, Notebooks: &testkit.Notebooks{}, Now: time.Now, Log: &commonkit.Log{},
	})
	_, n, _ := d.Write(d.NewSighting(testkit.Moth))
	size := image.Pt(layout.Portrait.Width, layout.Portrait.Height)
	shared := make([]byte, qtfb.Bytes(size))
	g, look := layout.Portrait, writing.Look{Open: writing.Pens}
	p := paint.New(g, fonts, screens.About{}, paint.NewAlbum(nil, &commonkit.Log{})).Pad()
	whole := p.Page(n, look)
	for name, parts := range map[string][]image.Rectangle{
		"tool": {image.Rect(0, 0, g.Width, g.Notebook.Area.Min.Y)}, "choices": {whole.Panel}, "page": {whole.Frame.Rect},
	} {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				for _, part := range parts {
					p.Part(whole.Frame, n, look, part)
					if _, err := qtfb.PackPart(shared, whole.Frame, part, size, qtfb.TurnNone); err != nil {
						b.Fatal(err)
					}
				}
			}
		})
	}
}

// NFR-INK-001: from a movement of the pen to the part it changed handed to
// AppLoad, on a page of 2,000 strokes, a long stroke under way.
func BenchmarkInk(b *testing.B) {
	const (
		strokes, points = 2000, 30
		lines, edge     = 20, 2
		percentile      = 95
	)
	fonts, err := canvas.NewFonts()
	if err != nil {
		b.Fatal(err)
	}
	d := application.Open(testkit.Guide(), application.Ports{
		State: &testkit.Kept[application.State]{}, Journal: &testkit.Kept[[]domain.Sighting]{}, Notebooks: &testkit.Notebooks{}, Now: time.Now, Log: &commonkit.Log{},
	})
	_, n, _ := d.Write(d.NewSighting(testkit.Moth))
	each := strokes / lines
	for i := range strokes {
		x := 60 + float64(i%each)*(ink.Width-120)/float64(each)
		y := 200 + float64(i/each)*(ink.Height-300)/lines
		n.Down(ink.Point{X: x, Y: y}, surface.Plain)
		for p := range points {
			n.Moved(ink.Point{X: x + float64(p), Y: y + 30*math.Sin(float64(p)/3)}, surface.Plain)
		}
		n.Up()
	}
	size := image.Pt(layout.Portrait.Width, layout.Portrait.Height)
	shared := make([]byte, qtfb.Bytes(size))
	for _, geo := range []struct {
		layout.Geometry
		turn qtfb.Turn
	}{{layout.Portrait, qtfb.TurnNone}, {layout.Landscape, qtfb.TurnLeft}} {
		b.Run(string(geo.Layout), func(b *testing.B) {
			p := paint.New(geo.Geometry, fonts, screens.About{}, paint.NewAlbum(nil, &commonkit.Log{})).Pad()
			frame := p.Page(n, writing.Look{}).Frame
			at := func(i int) ink.Point {
				turn := float64(i) / 40
				return ink.Point{X: ink.Width/2 + 600*math.Cos(turn), Y: ink.Height/4 + 300*math.Sin(turn)}
			}
			n.Down(at(0), surface.Plain)
			var took []time.Duration
			i := 0
			for b.Loop() {
				start := time.Now()
				i++
				part := geo.Notebook.Pixels(n.Moved(at(i), surface.Plain), false).Inset(-edge)
				p.Part(frame, n, writing.Look{}, part)
				if _, err := qtfb.PackPart(shared, frame, part, size, geo.turn); err != nil {
					b.Fatal(err)
				}
				took = append(took, time.Since(start))
			}
			n.Up()
			n.Undo()
			slices.Sort(took)
			b.ReportMetric(float64(took[len(took)*percentile/100].Microseconds()), "us-at-95th")
		})
	}
}
