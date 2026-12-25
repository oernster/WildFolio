package app

import (
	"context"
	"fmt"
	"image"
	"time"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/screens"

	"wildfolio/internal/application"
	"wildfolio/internal/domain/ink"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/paint"
)

// Screen is the shared one with a pen that writes on it (qtfb on the tablet).
type Screen interface {
	screens.Screen
	// ShowPart shows again the part of a frame that changed.
	ShowPart(frame *image.RGBA, part image.Rectangle) error
	// Quick asks for the refresh ink needs, else for the one colours do.
	Quick(on bool) error
	// Refresh clears the marks left where ink was taken away.
	Refresh() error
	// Write has the pen's movements go to Pens, else its taps to Taps; while
	// it is on, taps of two or three fingers go to Hands.
	Write(on bool)
	Pens() <-chan surface.Pen
	Hands() <-chan int
}

const (
	// stillFor is how long the pen is held to straighten a line (FR-054).
	stillFor = time.Second / 2
	// saveAfter is from the first change to its being saved (FR-064).
	saveAfter = 3 * time.Second
	// cleanAfter is how long the pen rests before the marks left are cleared:
	// the screen flashes and AppLoad waits, so never while writing.
	cleanAfter = time.Second

	undoFingers = 2
	redoFingers = 3
)

// open is the notebook being written in.
type open struct {
	n    *application.Notebook
	look paint.Look

	frame  *image.RGBA // what is showing; nil when it is another screen
	layout surface.Layout
	around image.Rectangle // what the selection takes on it
	panel  image.Rectangle
	marks  marks
	quick  bool

	pressing bool             // the pen is tapping rather than writing
	down     bool             // the pen is on the glass
	busy     bool             // something was done since the last wait to clean began
	worn     bool             // something was taken off the screen since it was cleaned
	clean    <-chan time.Time // until it may be cleaned
	still    <-chan time.Time // until the pen has been held still
	due      <-chan time.Time // until the next save
	saving   chan error       // answers the save under way; nil when none is
	warned   bool             // told on leaving that it is not saved
}

// marks are what the page shows beside its ink.
type marks struct {
	undo, redo, pastes bool
	note, where        string
}

func (b *open) marked() marks {
	return marks{b.n.CanUndo(), b.n.CanRedo(), paint.Pastes(b.n, b.look), b.n.Note(), b.n.Where()}
}

// write opens the notebook of the sighting showing (FR-050).
func (a *App) write(v *view) {
	var n *application.Notebook
	if v.sighting, n, v.note = a.d.Desk.Write(v.sighting); n == nil {
		return
	}
	a.push(view{kind: onNotebook})
	a.book = &open{n: n}
	a.d.Screen.Write(true)
}

// showing notes that a frame of the notebook is on the screen.
func (a *App) showing(d paint.Drawn) {
	b := a.book
	b.frame, b.panel, b.marks, b.layout = d.Frame, d.Panel, b.marked(), a.d.Screen.Layout()
	b.around = a.painter().Around(b.n, b.look)
	b.worn = b.quick // another screen or page was here
	a.changed()
	if !b.quick {
		b.quick = true
		a.refresh(true)
	}
}

func (a *App) refresh(quick bool) {
	if err := a.d.Screen.Quick(quick); err != nil {
		a.d.Log.Printf("the refresh mode: %v", err)
	}
}

// waits are what a notebook waits for; none without one.
func (a *App) waits() (still, due, clean <-chan time.Time, saving <-chan error) {
	if b := a.book; b != nil {
		return b.still, b.due, b.clean, b.saving
	}
	return nil, nil, nil, nil
}

// pen takes a movement of the pen with all that wait behind it, then redraws
// what they changed at once (FR-051, NFR-INK-001).
func (a *App) pen(ctx context.Context, p surface.Pen) (gone bool) {
	b := a.book
	if b == nil {
		return false // it came as the notebook was left
	}
	var box ink.Box
	for more := true; more; {
		b.down = p.Phase != surface.Up
		if p.Phase == surface.Down {
			b.pressing = a.presses(p.At)
			if !b.pressing && b.look.Open != paint.Shut {
				b.look.Open = paint.Shut
				a.retooled()
			}
		}
		if !b.pressing {
			box = box.With(b.moves(p))
		} else if p.Phase == surface.Up {
			b.pressing = false
			a.redraw(box)
			a.changed()
			return a.tap(ctx, p.At)
		}
		select {
		case p = <-a.d.Screen.Pens():
		default:
			more = false
		}
	}
	a.redraw(box)
	a.changed()
	return false
}

// presses reports whether the pen put down at p is on a button rather than on
// the page.
func (a *App) presses(at image.Point) bool {
	b := a.book
	if b.frame == nil || at.In(b.panel) || !at.In(b.geometry().Area) {
		return true
	}
	for _, s := range a.spots {
		if at.In(s.Box) {
			return true
		}
	}
	return false
}

func (b *open) geometry() layout.Notebook { return layout.For(b.layout).Notebook }

// moves gives the notebook a movement of the pen.
func (b *open) moves(p surface.Pen) ink.Box {
	at := b.geometry().OnPage(p.At, b.look.Lower)
	_, draws := b.n.Drawing()
	defer func() {
		if _, still := b.n.Drawing(); !draws && !still {
			b.worn = true // it rubs out, circles or drags
		}
	}()
	switch p.Phase {
	case surface.Down:
		return b.n.Down(at, p.Nib)
	case surface.Moved:
		return b.n.Moved(at, p.Nib)
	}
	b.still = nil
	return b.n.Up()
}

// redraw draws again what an area of the page takes on the screen, with the
// selection and the marks that are different now.
func (a *App) redraw(box ink.Box) {
	const edge = 2 // for the pixels at the edge of a line
	b := a.book
	if b.frame == nil {
		return
	}
	part := b.geometry().Pixels(box, b.look.Lower)
	if !part.Empty() {
		part = part.Inset(-edge)
	}
	if around := a.d.Painters.For(b.layout).Around(b.n, b.look); around != b.around {
		part = part.Union(around).Union(b.around)
		b.around = around
	}
	a.part(part)
	if now := b.marked(); now != b.marks {
		if now.note != b.marks.note {
			a.part(b.geometry().Note)
		}
		if now.pastes != b.marks.pastes {
			b.worn = true
			a.part(b.geometry().Paste)
		}
		if now.where != b.marks.where {
			a.part(b.geometry().Foot)
		}
		b.marks = now
		bar := b.geometry().Bar
		a.part(bar[layout.BarUndo].Union(bar[layout.BarRedo]))
	}
}

// part draws part of the notebook again and shows it.
func (a *App) part(r image.Rectangle) {
	b := a.book
	if r = r.Intersect(b.frame.Bounds()); r.Empty() {
		return
	}
	d := a.d.Painters.For(b.layout).NotebookPart(b.frame, b.n, b.look, r)
	a.spots, b.panel = d.Spots, d.Panel
	if err := a.d.Screen.ShowPart(b.frame, r); err != nil {
		a.d.Log.Printf("showing a part: %v", err)
	}
}

// changed sets the waits that what was just done calls for.
func (a *App) changed() {
	b := a.book
	b.busy = true
	if b.worn && b.clean == nil {
		b.busy, b.clean = false, a.d.After(cleanAfter)
	}
	if b.n.Stirred() {
		b.still = a.d.After(stillFor)
	}
	if b.n.Unsaved() && b.due == nil && b.saving == nil {
		b.due = a.d.After(saveAfter)
	}
}

// cleaned clears the marks left on the screen, once nothing has been done for a
// while.
func (a *App) cleaned() {
	b := a.book
	b.clean = nil
	if b.busy || b.down {
		b.busy, b.clean = false, a.d.After(cleanAfter)
		return
	}
	b.worn = false
	if err := a.d.Screen.Refresh(); err != nil {
		a.d.Log.Printf("clearing the screen: %v", err)
	}
}

// held straightens what the pen has drawn, held still long enough.
func (a *App) held() {
	a.book.still = nil
	if box := a.book.n.Still(); !box.Empty() {
		a.book.worn = true
		a.redraw(box)
	}
}

// hand answers fingers tapping together (FR-059).
func (a *App) hand(fingers int) {
	b := a.book
	if b == nil {
		return
	}
	switch fingers {
	case undoFingers:
		a.redraw(b.n.Undo())
	case redoFingers:
		a.redraw(b.n.Redo())
	default:
		return
	}
	b.worn = true
	a.changed()
}

// save saves the notebook beside the writing.
func (a *App) save() {
	b := a.book
	b.due = nil
	if b.saving != nil || !b.n.Unsaved() {
		return
	}
	work, done := b.n.Saving(), make(chan error, 1)
	b.saving = done
	go func() { done <- tried(work) }()
}

// tried is what work answers, a panic told as a failure.
func tried(work func() error) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("panic: %v", p)
		}
	}()
	return work()
}

// saved takes how a save went. One that failed is tried again at the next
// change (FR-065).
func (a *App) saved(err error) {
	b := a.book
	b.saving = nil
	b.n.Saved(err)
	a.redraw(ink.Box{})
	if err == nil {
		b.warned = false
		a.changed()
	}
}

// flush saves what is not saved yet and waits for it.
func (a *App) flush() {
	b := a.book
	b.n.Up()
	b.due, b.still = nil, nil
	if b.saving != nil {
		b.n.Saved(<-b.saving)
		b.saving = nil
	}
	if b.n.Unsaved() {
		b.n.Saved(tried(b.n.Saving()))
	}
}
