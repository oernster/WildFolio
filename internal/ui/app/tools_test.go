package app

import (
	"image"
	"testing"
	"time"

	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"

	"wildfolio/internal/application"
	"wildfolio/internal/domain/ink"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/paint"
)

// quietFor is long enough to see that nothing waits.
const quietFor = 50 * time.Millisecond

// FR-067: the marks left where ink was rubbed out are cleared once the pen has
// rested; writing leaves none.
func TestMarksAreCleared(t *testing.T) {
	t.Parallel()
	r, w := writing(t)
	r.line(600)
	r.settled()
	select {
	case w.clean <- time.Time{}:
		t.Error("the screen is cleaned while writing")
	case <-time.After(quietFor):
	}
	r.does(paint.Tool, layout.BarEraser)
	r.stroke(image.Pt(600, 500), image.Pt(600, 700))
	r.settled()
	r.screen.Pen(surface.Pen{Phase: surface.Down, At: image.Pt(600, 900), Nib: surface.Plain})
	r.settled()
	for range 2 {
		w.clean <- time.Time{}
	}
	if n := r.screen.Refreshes(); n != 0 {
		t.Errorf("cleaned %d times with the pen down", n)
	}
	r.screen.Pen(surface.Pen{Phase: surface.Up, At: image.Pt(600, 900), Nib: surface.Plain})
	r.settled()
	for range 2 {
		w.clean <- time.Time{}
	}
	commonkit.Eventually(t, "the screen cleaned", func() bool { return r.screen.Refreshes() == 1 })
}

// NFR-INK-003: a tool taken up draws the tools and its choices, never the page.
func TestAToolAnswersAtOnce(t *testing.T) {
	t.Parallel()
	r, _ := writing(t)
	r.line(600)
	r.settled()
	r.screen.Parts()
	r.does(paint.Tool, layout.BarEraser)
	commonkit.Eventually(t, "the tools drawn", func() bool {
		parts := r.screen.Parts()
		for _, p := range parts {
			if p.Dy() > layout.Portrait.Notebook.Area.Min.Y {
				t.Errorf("%v is drawn", p)
			}
		}
		return len(parts) > 0
	})
}

// FR-056 to FR-059: circled ink is copied, cut and pasted; buttons and fingers
// undo and redo.
func TestSelectingAndUndoing(t *testing.T) {
	t.Parallel()
	r, _ := writing(t)
	r.line(600)
	r.line(900)
	r.does(paint.Tool, layout.BarSelect)
	r.again("2 strokes, open 0")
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
	r.does(paint.PasteInk, 0)
	r.again("3 strokes")
	r.does(paint.DropInk, 0)
	r.again("2 strokes")
	r.screen.Hand(undoFingers)
	r.again("3 strokes")
	r.screen.Hand(redoFingers)
	r.again("2 strokes")
	r.does(paint.Undo, layout.BarUndo)
	r.again("3 strokes")
	r.does(paint.Redo, layout.BarRedo)
	r.again("2 strokes")
	r.does(paint.Tool, layout.BarSelect)
	r.again("open 4")
	r.does(paint.Forget, 0)
	r.again("open 0")
}

// FR-052 to FR-055: a tool's choices open at a second tap, change what the pen
// does and shut as it writes.
func TestTheTools(t *testing.T) {
	t.Parallel()
	r, _ := writing(t)
	r.does(paint.Tool, layout.BarPen)
	r.again("open 1")
	r.does(paint.PickPen, int(ink.Marker))
	r.again("open 1")
	r.does(paint.PickThickness, int(ink.Thick))
	r.again("open 1")
	r.does(paint.PickHue, int(ink.Red))
	r.again("open 1")
	r.line(1700)
	r.again("1 strokes, open 0")
	r.does(paint.Tool, layout.BarHighlighter)
	r.again("open 0")
	r.does(paint.Tool, layout.BarHighlighter)
	r.again("open 2")
	r.screen.Tap(image.Pt(800, 1800))
	r.again("open 0")
	r.line(1200)
	r.does(paint.Tool, layout.BarEraser)
	r.again("2 strokes, open 0")
	r.does(paint.Tool, layout.BarEraser)
	r.again("open 3")
	r.does(paint.PickRubber, int(application.LargeRubber))
	r.again("open 3")
	r.does(paint.Tool, layout.BarEraser)
	r.again("open 0")
	r.stroke(image.Pt(290, 1200), image.Pt(910, 1200))
	r.again("1 strokes")
	r.does(paint.Tool, layout.BarEraser)
	r.again("open 3")
	r.does(paint.RubRound, 0)
	r.again("open 3")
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
