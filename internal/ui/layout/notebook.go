package layout

import (
	"image"
	"math"

	"remarkablepro-common/ui/screens"

	"wildfolio/internal/domain/ink"
)

// The tools along the top of a notebook, left to right.
const (
	BarDone = iota
	BarPen
	BarHighlighter
	BarEraser
	BarSelect
	BarUndo
	BarRedo
	BarLayers
	BarPaper
	BarTools
)

const (
	barHeight  = 150
	bookFootH  = 120
	bookFootIn = 16 // from the foot's rule to its buttons
)

// CaptionPx is the size of the words beneath a tool or a colour.
const CaptionPx = 30

// Sheet is where handwriting sits on the screen.
type Sheet struct {
	Area image.Rectangle
	// Scale is how many pixels a unit of the page takes; Lower is the first
	// unit down the page that its lower half shows, 0 when all of it shows.
	Scale, Lower float64
}

// Notebook is where a page of handwriting sits: the whole of it upright, a
// half at a time on its side (FR-063).
type Notebook struct {
	Sheet
	Bar  []image.Rectangle
	Foot image.Rectangle
	// Panel is the box a tool's choices are in, as tall as it may be; Note
	// the line that says something is wrong.
	Panel, Note image.Rectangle
	// Paste is the button that puts what was copied on the page.
	Paste image.Rectangle
	// Buttons is the row along the foot.
	Buttons image.Rectangle
}

func (g *Geometry) notebook() {
	const noteHeight, pasteWide, pasteTall = 90, 300, 100
	n := &g.Notebook
	each := func(i int) int { return Margin + i*g.Room()/BarTools }
	for i := range BarTools {
		n.Bar = append(n.Bar, image.Rect(each(i), 0, each(i+1), barHeight))
	}
	n.Area = image.Rect(0, barHeight, g.Width, g.Height-bookFootH)
	n.Foot = image.Rect(0, n.Area.Max.Y, g.Width, g.Height)
	n.Scale = float64(g.Width) / ink.Width
	n.Lower = max(0, ink.Height-float64(n.Area.Dy())/n.Scale)
	n.Panel = image.Rect(Margin, barHeight+bookFootIn, g.Right(), n.Area.Max.Y-bookFootIn)
	n.Note = rect(Margin, barHeight+bookFootIn, g.Room(), noteHeight)
	n.Paste = rect((g.Width-pasteWide)/2, n.Area.Max.Y-bookFootIn-pasteTall, pasteWide, pasteTall)
	n.Buttons = image.Rect(Margin, n.Foot.Min.Y+bookFootIn, g.MenuControl.Min.X-screens.MenuMargin, n.Foot.Min.Y+bookFootIn+headButH)
}

// top is the first unit down the page that shows.
func (n Sheet) top(lower bool) float64 {
	if lower {
		return n.Lower
	}
	return 0
}

// Shown is the part of the page that shows.
func (n Sheet) Shown(lower bool) ink.Box {
	from, to := n.OnPage(n.Area.Min, lower), n.OnPage(n.Area.Max, lower)
	return ink.Box{X0: from.X, Y0: from.Y, X1: to.X, Y1: to.Y}
}

// OnPage is where on the page a pixel is.
func (n Sheet) OnPage(p image.Point, lower bool) ink.Point {
	return ink.Point{X: float64(p.X-n.Area.Min.X) / n.Scale, Y: float64(p.Y-n.Area.Min.Y)/n.Scale + n.top(lower)}
}

// OnScreen is where a point of the page is on the screen, its width in pixels.
func (n Sheet) OnScreen(p ink.Point, lower bool) ink.Point {
	return ink.Point{X: float64(n.Area.Min.X) + p.X*n.Scale, Y: float64(n.Area.Min.Y) + (p.Y-n.top(lower))*n.Scale, W: p.W * n.Scale}
}

// Pixels are those an area of the page takes, as far as it shows.
func (n Sheet) Pixels(b ink.Box, lower bool) image.Rectangle {
	if b.Empty() {
		return image.Rectangle{}
	}
	from, to := n.OnScreen(ink.Point{X: b.X0, Y: b.Y0}, lower), n.OnScreen(ink.Point{X: b.X1, Y: b.Y1}, lower)
	return image.Rect(int(math.Floor(from.X)), int(math.Floor(from.Y)), int(math.Ceil(to.X)), int(math.Ceil(to.Y))).Intersect(n.Area)
}
