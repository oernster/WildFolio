package paint

import (
	"image"
	"slices"
	"testing"

	"remarkablepro-common/domain/ink"
	commonkit "remarkablepro-common/testkit"

	"wildfolio/internal/application"
	"wildfolio/internal/domain"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/theme"
	"wildfolio/testkit"
)

// scrawl is a stroke over the whole of a field's box and past its edges.
func scrawl(f domain.Field) []ink.Stroke {
	b := layout.Whole(f)
	const past, wide = 60, 12
	return []ink.Stroke{ink.Drawn(ink.Ballpoint, ink.Black, []ink.Point{
		{X: b.X0 - past, Y: b.Y0 - past, W: wide}, {X: b.X1 + past, Y: b.Y1 + past, W: wide}, {X: b.X0, Y: b.Y1 + past, W: wide},
	})}
}

// blot is ink over the whole of a field's box.
func blot(f domain.Field) []ink.Stroke {
	b := layout.Whole(f)
	middle := b.Centre()
	return []ink.Stroke{ink.Drawn(ink.Ballpoint, ink.Black, []ink.Point{{X: b.X0, Y: middle.Y, W: b.Y1}, {X: b.X1, Y: middle.Y, W: b.Y1}})}
}

// FR-069: a box drawn again part by part is the box drawn whole, typed or
// written; nothing is drawn past its edge.
func TestABoxPartByPartIsTheWhole(t *testing.T) {
	t.Parallel()
	d := desk()
	const step = 90
	for _, g := range both {
		p := painterIn(t, g, NewAlbum(noPicture, &commonkit.Log{}))
		draw := func(s domain.Sighting) *image.RGBA { return p.Sighting(application.SightingTitle, "", s).Frame }
		empty := d.NewSighting(testkit.Moth).Cleared(domain.CountField)
		for f := range domain.Fields {
			for _, s := range []domain.Sighting{empty.Typing(f, "123 456 789"), empty.Written(f, scrawl(f))} {
				frame, area := draw(empty), g.Boxes[f].Area
				for y := area.Min.Y - step; y < area.Max.Y; y += step {
					for x := area.Min.X - step; x < area.Max.X; x += step {
						p.Jotted(frame, f, s.Words(f), image.Rect(x, y, x+step, y+step))
					}
				}
				if !slices.Equal(frame.Pix, draw(s).Pix) {
					t.Errorf("%s: the parts of box %d are not the whole", g.Layout, f)
				}
				p.Jotted(frame, f, empty.Words(f), frame.Rect)
				if edge := frame.RGBAAt(area.Min.X+1, area.Min.Y+area.Dy()/2); edge != theme.Black {
					t.Errorf("%s: the edge of box %d is drawn over", g.Layout, f)
				}
				if !slices.Equal(frame.Pix, draw(empty).Pix) {
					t.Errorf("%s: box %d is not empty again", g.Layout, f)
				}
			}
		}
	}
}

// FR-034: what was written by hand stays in its row, whatever its size,
// clear of the words and of the other field.
func TestWritingFitsItsRow(t *testing.T) {
	t.Parallel()
	d := desk()
	s := d.NewSighting(testkit.Moth)
	s.Sure = false
	for f := range domain.Fields {
		s = s.Written(f, blot(f))
	}
	if note, saved := d.Save(s); !saved {
		t.Fatal(note)
	}
	for _, g := range both {
		p := painterIn(t, g, NewAlbum(noPicture, &commonkit.Log{}))
		j := d.Journal()
		with := p.Journal(j, 0, "")
		if len(with.Cut) > 0 {
			t.Errorf("%s: cut %q", g.Layout, with.Cut)
		}
		j.Rows[0].Ink = [domain.Fields][]ink.Stroke{}
		without := p.Journal(j, 0, "").Frame
		row, changed := g.Entries[0], image.Rectangle{}
		for y := range g.Height {
			for x := range g.Width {
				now, before := with.Frame.RGBAAt(x, y), without.RGBAAt(x, y)
				if now == before {
					continue
				}
				at := image.Pt(x, y)
				changed = changed.Union(image.Rectangle{Min: at, Max: at.Add(image.Pt(1, 1))})
				if before != theme.White {
					t.Fatalf("%s: writing covers what is printed at %v", g.Layout, at)
				}
			}
		}
		if changed.Empty() || !changed.In(row) {
			t.Errorf("%s: writing takes %v of the row %v", g.Layout, changed, row)
		}
	}
}
