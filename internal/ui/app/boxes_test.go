package app

import (
	"image"
	"testing"
	"time"

	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"

	"wildfolio/internal/application"
	"wildfolio/internal/domain"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/paint"
	"wildfolio/testkit"
)

// saw is a new sighting of the winter moth, its page showing.
func saw(t *testing.T) *rig {
	r := moth(t)
	r.does(paint.Saw, testkit.Moth)
	r.sees("sighting Winter moth", "x1 ", "ink 0 and 0")
	return r
}

// across draws a line through a field's box with the pen, else its other end.
func (r *rig) across(f domain.Field, nib surface.Nib) {
	b := layout.For(r.screen.Layout()).Boxes[f].Area
	y := (b.Min.Y + b.Max.Y) / 2
	r.screen.Stroke(nib, image.Pt(b.Min.X+100, y), image.Pt(b.Min.X+250, y+3), image.Pt(b.Min.X+400, y))
	r.settled()
}

// FR-069: what the pen writes in a box takes the place of what was typed there,
// redraws no more than the box and is saved; the eraser end rubs it out; Clear
// empties the box.
func TestWritingInTheBoxes(t *testing.T) {
	t.Parallel()
	r := saw(t)
	if writes, quick := r.screen.Writing(); !writes || quick {
		t.Errorf("before a stroke the pen writes %v, quickly %v", writes, quick)
	}
	r.screen.Parts()
	r.across(domain.PlaceField, surface.Plain)
	r.across(domain.CountField, surface.Plain)
	r.across(domain.CountField, surface.Plain)
	commonkit.Eventually(t, "the quick refresh", func() bool { _, quick := r.screen.Writing(); return quick })
	r.again("x0 ", "ink 2 and 1")
	boxes := layout.Portrait.Boxes
	parts := r.screen.Parts()
	if len(parts) == 0 {
		t.Error("nothing was shown as the pen moved")
	}
	for _, p := range parts {
		if !p.In(boxes[domain.CountField].Area) && !p.In(boxes[domain.PlaceField].Area) {
			t.Errorf("%v was drawn again", p)
		}
	}
	if _, quick := r.screen.Writing(); quick {
		t.Error("the page is shown with the refresh for ink")
	}
	r.does(paint.Save, 0)
	r.sees("species Winter moth: " + application.NoteSaved)
	if kept := r.journal.Value[0]; kept.Count != 0 || len(kept.Ink[domain.CountField]) != 2 || len(kept.Ink[domain.PlaceField]) != 1 {
		t.Fatalf("kept %+v", kept)
	}
	if writes, quick := r.screen.Writing(); writes || quick {
		t.Errorf("elsewhere the pen writes %v, quickly %v", writes, quick)
	}
	r.does(paint.Go, layout.NavJournal)
	r.sees("journal 1 rows")
	r.does(paint.Entry, 0)
	r.sees("ink 2 and 1")
	r.across(domain.CountField, surface.Nib{Rubber: true})
	r.again("ink 0 and 1")
	r.does(paint.ClearIn, int(domain.PlaceField))
	r.sees("ink 0 and 0")
}

// FR-069: a number typed takes the place of what was written; the eraser end
// leaves what is typed.
func TestTypingOverWriting(t *testing.T) {
	t.Parallel()
	r := saw(t)
	r.across(domain.CountField, surface.Nib{Rubber: true})
	r.again("x1 ", "ink 0 and 0")
	r.across(domain.CountField, surface.Plain)
	r.does(paint.TypeIn, int(domain.CountField))
	r.sees("writing")
	r.does(paint.Back, 0)
	r.sees("x0 ", "ink 1 and 0")
	r.does(paint.TypeIn, int(domain.CountField))
	r.sees("writing")
	r.does(paint.Key, 2) // the third digit
	r.sees(`"3"`)
	r.does(paint.Back, 0)
	r.sees("x3 ", "ink 0 and 0")
}

// FR-069, FR-042: outside the boxes the pen taps; a stroke under way as the
// tablet turns or a finger taps is kept; both ways up hold the same writing.
func TestThePenBesideTheBoxes(t *testing.T) {
	t.Parallel()
	r := saw(t)
	unsure, _ := r.places.find(paint.Unsure, 0)
	r.stroke(unsure.Min.Add(unsure.Size().Div(2)))
	r.sees("sure false")
	at := layout.Portrait.Boxes[domain.PlaceField].Area.Min.Add(image.Pt(100, 100))
	press := func(phase surface.Phase, by int) {
		r.screen.Pen(surface.Pen{Phase: phase, At: at.Add(image.Pt(by, 0)), Nib: surface.Plain})
		r.settled()
	}
	press(surface.Down, 0)
	press(surface.Moved, 100)
	r.does(paint.Certain, 0)
	r.sees("sure true", "ink 0 and 1")
	press(surface.Moved, 200)
	press(surface.Up, 200)
	r.again("ink 0 and 1")
	press(surface.Down, 0)
	press(surface.Moved, 50)
	r.screen.Turn(t, surface.Landscape)
	r.sees("ink 0 and 2")
	press(surface.Up, 50)
	r.across(domain.PlaceField, surface.Plain)
	r.again("ink 0 and 3")
	r.does(paint.Menu, 0)
	r.sees("menu")
	if writes, _ := r.screen.Writing(); writes {
		t.Error("the pen writes on the menu")
	}
	r.screen.TapIn(layout.Landscape.Menu[layout.MenuBack])
	r.sees("ink 0 and 3")
}

// FR-055: after ink is rubbed out the screen is left to settle before it is
// told again; what was rubbed meanwhile is shown then.
func TestRubbingInABoxSettles(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	w := waits{make(chan time.Time), make(chan time.Time), make(chan time.Time), make(chan time.Time)}
	r.after = w.after
	r.start()
	r.sees(firstPage)
	r.does(paint.Species, testkit.Moth)
	r.sees("species")
	r.does(paint.Saw, testkit.Moth)
	r.sees("sighting")
	r.across(domain.PlaceField, surface.Plain)
	r.again("ink 0 and 1")
	r.screen.Parts()
	b := layout.Portrait.Boxes[domain.PlaceField].Area
	at := func(phase surface.Phase, x int) {
		r.screen.Pen(surface.Pen{Phase: phase, At: image.Pt(b.Min.X+x, (b.Min.Y+b.Max.Y)/2), Nib: surface.Nib{Rubber: true}})
		r.settled()
	}
	at(surface.Down, 100)
	at(surface.Moved, 200)
	at(surface.Up, 200)
	r.screen.Hand(1) // taken only once the lift has been
	if n := len(r.screen.Parts()); n != 1 {
		t.Errorf("the screen was told %d times before it settled", n)
	}
	w.settle <- time.Time{}
	r.screen.Hand(1)
	if told := r.screen.Parts(); len(told) != 1 || told[0].Max.X < b.Min.X+200 {
		t.Errorf("then it was told of %v", told)
	}
}
