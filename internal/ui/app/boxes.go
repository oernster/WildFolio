package app

import (
	"context"
	"image"

	"remarkablepro-common/domain/surface"

	"wildfolio/internal/application"
	"wildfolio/internal/domain"
	"wildfolio/internal/domain/ink"
	"wildfolio/internal/ui/layout"
)

// jotting is a sighting showing, whose boxes are written in with the pen
// (FR-069).
type jotting struct {
	inking
	frame  *image.RGBA // what is showing; nil when it is another screen
	layout layout.Geometry

	n        *application.Notebook // the box written in while the pen is in it
	field    domain.Field
	pressing bool // the pen is tapping
}

// jot takes a movement of the pen on a sighting with all of the same stroke
// that wait behind it, then shows what they changed. Put down outside the
// boxes the pen taps.
func (a *App) jot(ctx context.Context, p surface.Pen) (gone bool) {
	j := a.jots
	if p.Phase == surface.Down {
		a.lift()
		a.begin(p)
	}
	if j.n == nil {
		if p.Phase == surface.Up && j.pressing {
			j.pressing = false
			return a.tap(ctx, p.At)
		}
		return false
	}
	box := j.layout.Boxes[j.field].Sheet
	for more := true; more; {
		j.held = j.held.With(j.moves(j.n, box.OnPage(p.At, false), p))
		if p.Phase == surface.Up {
			a.jotted()
			break
		}
		select {
		case p = <-a.d.Screen.Pens():
		default:
			more = false
		}
	}
	if j.now() {
		a.settle()
	}
	return false
}

// begin opens the box the pen was put down in. Writing takes the place of what
// was typed there; the eraser leaves that be.
func (a *App) begin(p surface.Pen) {
	j := a.jots
	j.pressing = true
	if j.frame == nil {
		return
	}
	for f, b := range j.layout.Boxes {
		if !p.At.In(b.Area) {
			continue
		}
		if a.settle(); !j.quick {
			j.quick = true
			a.refresh(true)
		}
		v := a.top()
		j.pressing, j.field = false, domain.Field(f)
		if !p.Nib.Rubber && v.sighting.Typed(j.field) != "" {
			v.sighting = v.sighting.Typing(j.field, "")
			j.held = layout.Whole(j.field)
		}
		j.n = a.d.Desk.Jot(v.sighting, j.field)
	}
}

// lift ends a stroke in a box as though the pen had been taken up.
func (a *App) lift() {
	if j := a.jots; j != nil && j.n != nil {
		j.held = j.held.With(j.n.Up())
		a.jotted()
		a.settle()
	}
}

// jotted puts what was written in the box into the sighting.
func (a *App) jotted() {
	j, v := a.jots, a.top()
	v.sighting = v.sighting.Written(j.field, j.n.Strokes())
	j.n = nil
}

// rejot shows again an area of the box last written in.
func (a *App) rejot(box ink.Box) {
	const edge = 2 // for the pixels at the edge of a line
	j := a.jots
	if j.frame == nil || box.Empty() {
		return
	}
	s := a.top().sighting
	if j.n != nil {
		s = s.Written(j.field, j.n.Strokes())
	}
	b := j.layout.Boxes[j.field]
	part := b.Pixels(box, false).Inset(-edge).Intersect(b.Area)
	a.d.Painters.For(j.layout.Layout).Jotted(j.frame, j.field, s, part)
	if err := a.d.Screen.ShowPart(j.frame, part); err != nil {
		a.d.Log.Printf("showing a part: %v", err)
	}
}
