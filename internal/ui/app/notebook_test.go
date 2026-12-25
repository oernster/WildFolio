package app

import (
	"image"
	"testing"
	"time"

	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"

	"wildfolio/internal/application"
	"wildfolio/internal/domain"
	"wildfolio/internal/domain/ink"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/paint"
	"wildfolio/testkit"
)

// waits are the two a notebook makes, each over when the test says so.
type waits struct{ still, save chan time.Time }

func (w waits) after(d time.Duration) <-chan time.Time {
	switch d {
	case stillFor:
		return w.still
	case saveAfter:
		return w.save
	}
	return time.After(d)
}

const written = "notebook Winter moth, 22 December 2026, Page 1 of 1, "

// writing is a new sighting of the winter moth with its notebook open.
func writing(t *testing.T) (*rig, waits) {
	r, w := newRig(t), waits{make(chan time.Time), make(chan time.Time)}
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
	r, w := writing(t)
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
	r.does(paint.Finish, 0)
	r.sees("sighting Winter moth")
	if writes, quick := r.screen.Writing(); writes || quick {
		t.Error("the pen still writes")
	}
	r.does(paint.Write, 0)
	r.sees(written + "1 strokes")
	r.does(paint.Finish, 0)
	r.sees("sighting")
	r.does(paint.Remove, 0)
	r.sees("choose Remove", "Remove it with its written page")
	r.chooses(0, 1)
	r.sees(application.NoteRemoved)
	if r.books.Highest() != 0 {
		t.Error("the notebook is still kept")
	}
}

// FR-054: a line drawn and held still is made straight.
func TestHoldingStillStraightens(t *testing.T) {
	t.Parallel()
	r, w := writing(t)
	r.screen.Pen(surface.Pen{Phase: surface.Down, At: image.Pt(300, 600), Nib: surface.Plain})
	for x := 320; x <= 900; x += 20 {
		r.screen.Pen(surface.Pen{Phase: surface.Moved, At: image.Pt(x, 600+x%3), Nib: surface.Plain})
	}
	r.settled()
	w.still <- time.Time{}
	r.screen.Pen(surface.Pen{Phase: surface.Up, At: image.Pt(900, 600), Nib: surface.Plain})
	r.again("1 strokes")
	r.does(paint.Finish, 0)
	r.sees("sighting")
	if got := r.kept().Page().Layer().Strokes[0].Points; len(got) != 2 {
		t.Errorf("the line has %d points", len(got))
	}
}

// FR-056 to FR-059: circled ink is copied, cut and pasted; buttons and fingers
// undo and redo.
func TestSelectingAndUndoing(t *testing.T) {
	t.Parallel()
	r, _ := writing(t)
	r.line(600)
	r.line(900)
	r.does(paint.Tool, layout.BarSelect)
	r.sees("2 strokes, open 0")
	round := func() {
		r.stroke(image.Pt(250, 500), image.Pt(950, 500), image.Pt(950, 700), image.Pt(250, 700), image.Pt(250, 500))
	}
	round()
	r.again("2 strokes")
	r.does(paint.CopyInk, 0)
	r.does(paint.CutInk, 0)
	r.again("1 strokes")
	r.stroke(image.Pt(600, 1300)) // pastes
	r.again("2 strokes")
	r.does(paint.DropInk, 0)
	r.again("1 strokes")
	r.screen.Hand(undoFingers)
	r.again("2 strokes")
	r.screen.Hand(redoFingers)
	r.again("1 strokes")
	r.does(paint.Undo, layout.BarUndo)
	r.again("2 strokes")
	r.does(paint.Redo, layout.BarRedo)
	r.again("1 strokes")
	r.does(paint.Tool, layout.BarSelect)
	r.sees("open 4")
	r.does(paint.Forget, 0)
	r.sees("open 0")
}

// FR-052 to FR-055: a tool's choices open at a second tap, change what the pen
// does and shut as it writes.
func TestTheTools(t *testing.T) {
	t.Parallel()
	r, _ := writing(t)
	r.does(paint.Tool, layout.BarPen)
	r.sees("open 1")
	r.does(paint.PickPen, int(ink.Marker))
	r.sees("open 1")
	r.does(paint.PickThickness, int(ink.Thick))
	r.sees("open 1")
	r.does(paint.PickHue, int(ink.Red))
	r.sees("open 1")
	r.line(1700)
	r.sees("0 strokes, open 0")
	r.again("1 strokes, open 0")
	r.does(paint.Tool, layout.BarHighlighter)
	r.sees("open 0")
	r.does(paint.Tool, layout.BarHighlighter)
	r.sees("open 2")
	r.screen.Tap(image.Pt(800, 1800))
	r.sees("open 0")
	r.line(1200)
	r.does(paint.Tool, layout.BarEraser)
	r.sees("2 strokes, open 0")
	r.does(paint.Tool, layout.BarEraser)
	r.sees("open 3")
	r.does(paint.PickRubber, int(application.LargeRubber))
	r.sees("open 3")
	r.does(paint.Tool, layout.BarEraser)
	r.sees("open 0")
	r.stroke(image.Pt(290, 1200), image.Pt(910, 1200))
	r.again("1 strokes")
	r.does(paint.Tool, layout.BarEraser)
	r.sees("open 3")
	r.does(paint.RubRound, 0)
	r.sees("open 3")
	r.does(paint.EmptyPage, 0)
	r.sees("0 strokes, open 0")
	r.does(paint.Undo, layout.BarUndo)
	r.does(paint.Finish, 0)
	r.sees("sighting")
	if s := r.kept().Page().Layer().Strokes; len(s) != 1 || s[0].Pen != ink.Marker || s[0].Hue != ink.Red {
		t.Errorf("kept %+v", s)
	}
	if got := r.state.Value.Tools; got == nil || got.Pen != ink.Marker || got.Thickness != ink.Thick || got.Rubber != application.LargeRubber {
		t.Errorf("the tools kept are %+v", got)
	}
}

// FR-060 to FR-062: pages, layers and paper; what holds ink is asked about
// before it goes.
func TestPagesLayersAndPaper(t *testing.T) {
	t.Parallel()
	r, _ := writing(t)
	r.does(paint.AddPage, 0)
	r.sees("Page 2 of 2")
	r.does(paint.Undo, layout.BarUndo)
	r.again("Page 1 of 1")
	r.does(paint.Redo, layout.BarRedo)
	r.again("Page 2 of 2")
	r.does(paint.RemovePage, 0)
	r.sees("Page 1 of 1")
	r.line(600)
	r.does(paint.AddPage, 0)
	r.sees("Page 2 of 2, 0 strokes")
	r.does(paint.Turn, 0)
	r.sees("Page 1 of 2, 1 strokes")
	r.does(paint.RemovePage, 0)
	r.sees("choose "+application.RemovePageAsk, application.RemovePageYes)
	r.chooses(1, 1)
	r.sees("Page 1 of 2, 1 strokes")

	r.does(paint.Tool, layout.BarLayers)
	r.sees("open 5")
	r.does(paint.DoLayer, int(application.LayerAdd))
	r.sees("0 strokes, open 5")
	r.does(paint.OnLayer, 0)
	r.sees("1 strokes, open 5")
	r.does(paint.HideLayer, 1)
	r.sees("1 strokes, open 5")
	r.does(paint.DoLayer, int(application.LayerDrop))
	r.sees("choose " + application.DropLayerAsk)
	r.chooses(0, 1)
	r.sees("0 strokes, open 5")
	r.does(paint.Tool, layout.BarPaper)
	r.sees("open 6")
	r.does(paint.PickPaper, int(ink.Dotted))
	r.sees("open 6")
	r.does(paint.Finish, 0)
	r.sees("sighting")
	if p := r.kept().Pages[0]; p.Paper != ink.Dotted || len(p.Layers) != 1 {
		t.Errorf("the page kept is %+v", p)
	}
}

// FR-063: on its side a half shows at a time; the pen writes where it is put.
func TestWritingOnItsSide(t *testing.T) {
	t.Parallel()
	r, _ := writing(t)
	r.screen.Turn(t, surface.Landscape)
	r.sees("lower false")
	r.does(paint.Half, 0)
	r.sees("lower true")
	bottom := layout.Landscape.Notebook.Area.Max
	r.stroke(image.Pt(100, bottom.Y-1), image.Pt(bottom.X-100, bottom.Y-1))
	r.does(paint.Finish, 0)
	r.sees("sighting")
	const slack = 2
	if at := r.kept().Page().Layer().Strokes[0].Points[0]; at.Y < ink.Height-slack || at.Y > ink.Height {
		t.Errorf("written at %v", at)
	}
}

// FR-065: ink that cannot be saved is said to be so and stays; leaving takes a
// second tap. A panic while saving is told the same way.
func TestInkThatCannotBeSaved(t *testing.T) {
	t.Parallel()
	r, w := writing(t)
	r.books.Set(nil, errFull, nil)
	r.line(600)
	w.save <- time.Time{}
	commonkit.Eventually(t, "the failure in the log", func() bool { return r.log.Says("saving a notebook: " + errFull.Error()) })
	r.again("1 strokes", application.BookNotKept)
	r.does(paint.Finish, 0)
	r.sees("1 strokes", application.BookNotKept)
	r.does(paint.Finish, 0)
	r.sees("sighting")
	if err := tried(func() error { panic("pen bug") }); err == nil {
		t.Error("a panic while saving is not told")
	}
}

// FR-064: what was written last is kept as the window closes; the menu opens
// from a notebook by the pen and comes back to it.
func TestTheEndKeepsTheInk(t *testing.T) {
	t.Parallel()
	r, _ := writing(t)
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
	if s := r.journal.Value; len(s) != 0 && s[0] != (domain.Sighting{}) {
		t.Errorf("kept %+v", s)
	}
}
