// Package speed times the screens; it holds no checks (TESTING.md says how to
// run it on the tablet).
package speed

import (
	"fmt"
	"image"
	"log"
	"testing"
	"time"

	"remarkablepro-common/infrastructure/countries"
	"remarkablepro-common/infrastructure/qtfb"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"wildfolio/internal/application"
	"wildfolio/internal/domain"
	"wildfolio/internal/infrastructure/guide"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/paint"
	"wildfolio/testkit"
)

// NFR-SPEED-001: from a tap to the frame handed to AppLoad, every picture
// read afresh as on the first visit.
func BenchmarkScreens(b *testing.B) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		b.Fatal(err)
	}
	g, err := guide.Load()
	if err != nil {
		b.Fatal(err)
	}
	outlines, err := countries.Load()
	if err != nil {
		b.Fatal(err)
	}
	size := image.Pt(layout.Portrait.Width, layout.Portrait.Height)
	surface := make([]byte, qtfb.Bytes(size))
	d := application.Open(g, application.Ports{
		State: &testkit.Kept[application.State]{}, Journal: &testkit.Kept[[]domain.Sighting]{}, Notebooks: &testkit.Notebooks{}, Now: time.Now, Log: &commonkit.Log{}, Outlines: outlines.Apart(),
	})
	first, fern := g.In(domain.Birds)[0], g.In(domain.Ferns)[0]
	for i := range layout.Portrait.Rows {
		d.Bookmark(i)
	}
	screensOf := map[string]func(p *paint.Painter) paint.Drawn{
		"front":     func(p *paint.Painter) paint.Drawn { return p.Front(d.Front(d.ThisMonth())) },
		"year":      func(p *paint.Painter) paint.Drawn { return p.Year(application.YearTitle, d.Year(), d.ThisMonth()) },
		"species":   func(p *paint.Painter) paint.Drawn { return p.Species(d.Page(first), "") },
		"fern":      func(p *paint.Painter) paint.Drawn { return p.Species(d.Page(fern), "") },
		"where":     func(p *paint.Painter) paint.Drawn { return p.Where(d.Where(first), 0, "") },
		"bookmarks": func(p *paint.Painter) paint.Drawn { return p.Bookmarks(d.Bookmarks(), 0, "") },
		"habitats":  func(p *paint.Painter) paint.Drawn { return p.Habitats(application.HabitatsTitle, d.Places()) },
		"list": func(p *paint.Painter) paint.Drawn {
			return p.List(application.GroupName(domain.Birds), domain.Birds, d.Group(domain.Birds), 0, screens.NoControl)
		},
		"identify": func(p *paint.Painter) paint.Drawn {
			return p.Identify(paint.Asked{Group: domain.Birds, Questions: application.Questions(domain.Birds, nil), Matches: d.Matches(domain.Birds, nil)})
		},
		"compare": func(p *paint.Painter) paint.Drawn {
			return p.Compare(application.CompareTitle, d.Compare(append([]int{first}, g.Alike(first)...)))
		},
	}
	for turn, geo := range map[qtfb.Turn]layout.Geometry{qtfb.TurnNone: layout.Portrait, qtfb.TurnLeft: layout.Landscape} {
		for name, draw := range screensOf {
			b.Run(fmt.Sprintf("%s/%s", geo.Layout, name), func(b *testing.B) {
				for b.Loop() {
					p := paint.New(geo, fonts, screens.About{}, paint.NewAlbum(guide.Picture, log.Default()))
					if err := qtfb.Pack(surface, draw(p).Frame, size, turn); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}

// NFR-START-001: what is read before the first screen.
func BenchmarkLoad(b *testing.B) {
	for b.Loop() {
		if _, err := guide.Load(); err != nil {
			b.Fatal(err)
		}
		if _, err := canvas.NewFonts(); err != nil {
			b.Fatal(err)
		}
		outlines, err := countries.Load()
		if err != nil {
			b.Fatal(err)
		}
		outlines.Apart()
	}
}
