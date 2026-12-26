package app

import (
	"image"
	"testing"
	"time"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/writing"

	"wildfolio/internal/application"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/paint"
	"wildfolio/testkit"
)

// waits are those a notebook makes, each over when the test says so.
type waits struct{ still, save, settle, dark chan time.Time }

func (w waits) after(d time.Duration) <-chan time.Time {
	switch d {
	case writing.StillFor:
		return w.still
	case writing.SaveAfter:
		return w.save
	case writing.SettleFor:
		return w.settle
	case writing.DarkFor:
		return w.dark
	}
	return time.After(d)
}

const written = "notebook Winter moth, 22 December 2026, Page 1 of 1, "

// noting is a new sighting of the winter moth with its notebook open.
func noting(t *testing.T) (*rig, waits) {
	r, w := newRig(t), waits{make(chan time.Time), make(chan time.Time), make(chan time.Time), make(chan time.Time)}
	r.after = w.after
	r.start()
	r.sees(firstPage)
	r.does(paint.Species, testkit.Moth)
	r.sees("species Winter moth")
	r.does(paint.Saw, testkit.Moth)
	r.sees("sighting Winter moth")
	r.does(paint.Write, 0)
	r.sees(written + "0 strokes")
	commonkit.Eventually(t, "the pen to write", func() bool { writes, quick := r.screen.Writing(); return writes && quick })
	return r, w
}

// line is a stroke across the page y pixels down it.
func (r *rig) line(y int) {
	r.stroke(image.Pt(300, y), image.Pt(500, y+4), image.Pt(700, y), image.Pt(900, y+3))
}

func (r *rig) stroke(through ...image.Point) {
	r.screen.Stroke(surface.Plain, through...)
	r.settled()
}

// settled waits until the app has taken all the pen did.
func (r *rig) settled() {
	r.t.Helper()
	commonkit.Eventually(r.t, "the pen's movements taken", func() bool { return len(r.screen.Pens()) == 0 })
}

// again has the screen drawn whole again, to see what is on it.
func (r *rig) again(parts ...string) {
	r.t.Helper()
	r.settled()
	r.screen.Turn(r.t, r.screen.Layout())
	r.sees(parts...)
}

func (r *rig) kept() ink.Book {
	r.t.Helper()
	b, err := r.books.Read(1)
	if err != nil {
		r.t.Fatal(err)
	}
	return b
}

// FR-050, FR-051, FR-064, FR-066: writing on a new sighting saves it, draws
// only what changed, is kept by itself and is there when opened again.
func TestWritingWithThePen(t *testing.T) {
	t.Parallel()
	r, w := noting(t)
	if len(r.journal.Value) != 1 {
		t.Fatalf("%d sightings kept", len(r.journal.Value))
	}
	r.screen.Parts()
	r.line(600)
	r.again(written + "1 strokes")
	for i, p := range r.screen.Parts() {
		if p.Empty() || p.Dx()*p.Dy() > layout.Portrait.Width*layout.Portrait.Height/10 {
			t.Errorf("part %d is %v", i, p)
		}
	}
	w.save <- time.Time{}
	commonkit.Eventually(t, "the ink kept", func() bool { return r.books.Writes() == 1 })
	r.pens(writing.Finish, 0)
	r.sees("sighting Winter moth")
	if writes, quick := r.screen.Writing(); !writes || quick {
		t.Errorf("on the sighting the pen writes %v, quickly %v", writes, quick)
	}
	r.does(paint.Write, 0)
	r.sees(written + "1 strokes")
	r.pens(writing.Finish, 0)
	r.sees("sighting")
	r.does(paint.Remove, 0)
	r.sees("choose Remove", "Remove it with its written page")
	r.chooses(0, 1)
	r.sees(application.NoteRemoved)
	if r.books.Highest() != 0 {
		t.Error("the notebook is still kept")
	}
}

// FR-065: ink that cannot be saved is said to be so and stays; leaving takes a
// second tap.
func TestInkThatCannotBeSaved(t *testing.T) {
	t.Parallel()
	r, w := noting(t)
	r.books.Set(nil, errFull, nil)
	r.line(600)
	w.save <- time.Time{}
	commonkit.Eventually(t, "the failure in the log", func() bool { return r.log.Says("saving a notebook: " + errFull.Error()) })
	r.again("1 strokes", notebook.NotKept)
	r.pens(writing.Finish, 0)
	r.sees("1 strokes", notebook.NotKept)
	r.pens(writing.Finish, 0)
	r.sees("sighting")
}

// FR-064: what was written last is kept as the window closes; the menu opens
// from a notebook by the pen and comes back to it.
func TestTheEndKeepsTheInk(t *testing.T) {
	t.Parallel()
	r, _ := noting(t)
	menu := layout.Portrait.MenuControl
	r.stroke(menu.Min.Add(menu.Size().Div(2)))
	r.sees("menu")
	if writes, _ := r.screen.Writing(); writes {
		t.Error("the pen writes on the menu")
	}
	r.screen.TapIn(layout.Portrait.Menu[layout.MenuBack])
	r.sees(written + "0 strokes")
	r.line(600)
	r.settled()
	r.screen.Close()
	commonkit.Stopped(t, r.done)
	if n := r.kept().Written(); n != 1 {
		t.Errorf("%d pages kept", n)
	}
}

// FR-050: a sighting that cannot be saved is not written on.
func TestNoNotebookWithoutItsSighting(t *testing.T) {
	t.Parallel()
	r := moth(t)
	r.does(paint.Saw, testkit.Moth)
	r.sees("sighting")
	r.journal.WriteErr = errFull
	r.does(paint.Write, 0)
	r.sees("sighting Winter moth", application.NoteNotKept)
	if s := r.journal.Value; len(s) != 0 && s[0].ID != 0 {
		t.Errorf("kept %+v", s)
	}
}
