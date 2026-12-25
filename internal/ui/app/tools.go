package app

import (
	"context"
	"image"

	"remarkablepro-common/ui/screens"

	"wildfolio/internal/application"
	"wildfolio/internal/domain/ink"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/paint"
)

// leave goes back to the sighting. When the ink cannot be saved it stays once
// to say so.
func (a *App) leave() {
	b := a.book
	if a.flush(); b.n.Unsaved() && !b.warned {
		b.warned = true
		return
	}
	a.d.Screen.Write(false)
	a.refresh(false)
	a.book = nil
	a.pop()
}

// aside runs a screen that is not the notebook's, in which the pen taps.
func (a *App) aside(show func()) {
	if a.book == nil {
		show()
		return
	}
	a.d.Screen.Write(false)
	show()
	a.d.Screen.Write(true)
}

// inks does what changes only part of the page; done is false for anything
// else.
func (a *App) inks(act paint.Act) (done bool) {
	if a.book == nil {
		return false
	}
	n := a.book.n
	var box ink.Box
	switch act {
	case paint.Undo:
		box = n.Undo()
	case paint.Redo:
		box = n.Redo()
	case paint.CopyInk:
		n.Copy()
	case paint.CutInk:
		box = n.Cut()
	case paint.DropInk:
		box = n.Delete()
	default:
		return false
	}
	a.redraw(box)
	a.changed()
	return true
}

// tools are what the pen does with each tool along the top, with its choices.
var tools = map[int]struct {
	does application.Tool
	open paint.Panel
}{
	layout.BarPen:         {application.Writes, paint.Pens},
	layout.BarHighlighter: {application.Highlights, paint.Highlighters},
	layout.BarEraser:      {application.Rubs, paint.Erasers},
	layout.BarSelect:      {application.Selects, paint.Selecting},
	layout.BarLayers:      {open: paint.Layers},
	layout.BarPaper:       {open: paint.Papers},
}

// tool takes a tool in hand; the one already in it opens its choices, else
// shuts them.
func (a *App) tool(i int) {
	b := a.book
	t, now := tools[i], b.n.Tools()
	opens := t.open == paint.Layers || t.open == paint.Papers
	switch again := paint.InHand(now, b.look) == i; {
	case again && b.look.Open != paint.Shut:
		b.look.Open = paint.Shut
	case again || opens:
		b.look.Open = t.open
	default:
		b.look.Open, now.Tool = paint.Shut, t.does
	}
	b.n.Take(now) // which lets go of what is selected
}

// notebook answers a tap on the notebook.
func (a *App) notebook(ctx context.Context, s paint.Spot) (gone bool) {
	b := a.book
	n, t := b.n, b.n.Tools()
	defer func() {
		if a.book != nil {
			a.changed()
		}
	}()
	switch s.Act {
	case paint.Finish:
		a.leave()
	case paint.Tool:
		a.tool(s.At)
	case paint.Turn:
		n.Turn(s.At)
		a.save()
	case paint.AddPage:
		n.AddPage()
		a.save()
	case paint.RemovePage:
		return a.sure(ctx, n.Page().Blank(), application.RemovePageAsk, application.RemovePageYes, n.RemovePage)
	case paint.Half:
		b.look.Lower = !b.look.Lower
	case paint.PickPen:
		n.Take(t.WithPen(ink.Pen(s.At)))
	case paint.PickThickness:
		n.Take(t.WithThickness(ink.Thickness(s.At)))
	case paint.PickHue:
		n.Take(t.WithHue(ink.Hue(s.At)))
	case paint.PickRubber:
		t.Tool, t.Rubber = application.Rubs, application.Rubber(s.At)
		n.Take(t)
	case paint.RubRound:
		t.Tool = application.RubsRound
		n.Take(t)
	case paint.EmptyPage:
		b.look.Open = paint.Shut
		n.Empty()
	case paint.Forget:
		b.look.Open = paint.Shut
		n.Forget()
	case paint.OnLayer:
		n.OnLayer(s.At)
	case paint.HideLayer:
		n.HideLayer(s.At)
	case paint.DoLayer:
		what := application.LayerDoes(s.At)
		blank := what != application.LayerDrop || len(n.Page().Layer().Strokes) == 0
		return a.sure(ctx, blank, application.DropLayerAsk, application.DropLayerYes, func() { n.Layer(what) })
	case paint.PickPaper:
		n.Rule(ink.Paper(s.At))
	}
	return false
}

// sure does something at once when it is safe, else once asked (FR-060).
func (a *App) sure(ctx context.Context, safe bool, asks, yes string, does func()) (gone bool) {
	c := 0
	if !safe {
		a.aside(func() { c = a.session().Choose(ctx, asks, []string{yes}, screens.NoControl) })
	}
	if c == 0 {
		does()
	}
	return c == screens.Gone
}

// missed answers a tap on nothing: beside a tool's choices it shuts them.
func (a *App) missed(ctx context.Context, at image.Point) {
	if b := a.book; b != nil && b.look.Open != paint.Shut && !at.In(b.panel) {
		b.look.Open = paint.Shut
		a.draw(ctx)
	}
}
