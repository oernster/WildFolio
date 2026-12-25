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

// FR-067: the rubber moving on does not have the screen told again before it has
// settled; then it is told of all that was rubbed out at once.
func TestRubbingLetsTheScreenSettle(t *testing.T) {
	t.Parallel()
	const from, to, step, y = 300, 900, 4, 600
	r, w := writing(t)
	r.line(y)
	r.does(paint.Tool, layout.BarEraser)
	r.settled()
	r.onPage()
	at := func(phase surface.Phase, x int) {
		r.screen.Pen(surface.Pen{Phase: phase, At: image.Pt(x, y), Nib: surface.Plain})
	}
	at(surface.Down, from)
	r.settled()
	for x := from; x < to; x += step {
		at(surface.Moved, x)
		r.settled()
	}
	at(surface.Up, to)
	r.settled()
	r.does(paint.Tool, layout.BarEraser) // taken only once the lift has been
	if n := len(r.onPage()); n != 1 {
		t.Errorf("the screen was told %d times before it settled", n)
	}
	w.settle <- time.Time{}
	var told []image.Rectangle
	commonkit.Eventually(t, "the screen told of the rest", func() bool { told = append(told, r.onPage()...); return len(told) > 0 })
	if p := told[0]; p.Min.X > from || p.Max.X < to-step {
		t.Errorf("told of %v alone", p)
	}
}

// onPage are the parts of the page shown since it was last asked.
func (r *rig) onPage() (out []image.Rectangle) {
	area := layout.Portrait.Notebook.Area
	for _, p := range r.screen.Parts() {
		if p.In(area) {
			out = append(out, p)
		}
	}
	return out
}

// FR-067: a loop is left to finish turning black before it is taken away; so is
// what is dragged, each time it is drawn.
func TestInkTurnsBlackBeforeItGoes(t *testing.T) {
	t.Parallel()
	r, w := writing(t)
	r.line(600)
	r.does(paint.Tool, layout.BarSelect)
	round := func() {
		r.stroke(image.Pt(250, 500), image.Pt(950, 500), image.Pt(950, 700), image.Pt(250, 700), image.Pt(250, 510))
	}
	round()
	r.does(paint.Tool, layout.BarSelect) // taken only once the lift has been
	loop := image.Rect(250, 500, 950, 700)
	for _, p := range r.onPage() {
		if loop.In(p) {
			t.Fatalf("%v is taken away as the pen lifts", p)
		}
	}
	w.dark <- time.Time{}
	commonkit.Eventually(t, "the loop taken away", func() bool {
		for _, p := range r.onPage() {
			if loop.In(p) {
				return true
			}
		}
		return false
	})

	round() // the tap let go of what the first took
	w.dark <- time.Time{}
	w.settle <- time.Time{} // the wait after the loop went
	at := func(phase surface.Phase, y int) {
		r.screen.Pen(surface.Pen{Phase: phase, At: image.Pt(600, y), Nib: surface.Plain})
		r.settled()
	}
	const from, to, step = 600, 800, 20
	at(surface.Down, from)
	for y := from + step; y < to; y += step {
		at(surface.Moved, y)
	}
	select {
	case w.settle <- time.Time{}:
		t.Error("what is dragged waits no longer than the rubber")
	case w.dark <- time.Time{}:
	}
	commonkit.Eventually(t, "the drag shown", func() bool { return len(r.onPage()) > 0 })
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
