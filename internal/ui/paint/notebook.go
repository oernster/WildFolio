package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"wildfolio/internal/application"
	"wildfolio/internal/domain/ink"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/theme"
)

// Look is how a notebook is being looked at: the half of the page shown on its
// side and the tool whose choices are open.
type Look struct {
	Lower bool
	Open  Panel
}

// Panel is the choices of a tool.
type Panel int

const (
	Shut Panel = iota
	Pens
	Highlighters
	Erasers
	Selecting
	Layers
	Papers
)

// toolNames are the words beneath the tools.
var toolNames = [layout.BarTools]string{
	layout.BarDone: "Done", layout.BarPen: "Pen", layout.BarHighlighter: "Highlighter", layout.BarEraser: "Eraser",
	layout.BarSelect: "Select", layout.BarUndo: "Undo", layout.BarRedo: "Redo", layout.BarLayers: "Layers", layout.BarPaper: "Paper",
}

// The lines of the tools' signs.
var (
	loopSign = curve([2]float64{0, -26}, [6]float64{34, -26, 38, 20, 2, 22}, [6]float64{-36, 24, -36, -26, 0, -26})
	undoSign = append(append(line{{-26, -8}}, curve([2]float64{8, -8}, [6]float64{32, -8, 32, 24, 8, 24})...), [2]float64{-10, 24})
	undoHead = line{{-10, -24}, {-26, -8}, {-10, 8}}

	toolSigns = [layout.BarTools][]line{
		layout.BarDone:        {{{-26, 2}, {-8, 20}, {28, -20}}},
		layout.BarPen:         {{{-26, 26}, {-20, 6}, {14, -28}, {28, -14}, {-6, 20}, {-26, 26}}},
		layout.BarHighlighter: {{{-20, 26}, {20, 26}}, {{-12, 14}, {-12, -4}, {-6, -26}, {6, -26}, {12, -4}, {12, 14}, {-12, 14}}},
		layout.BarEraser:      {{{-28, 8}, {2, -22}, {26, 2}, {4, 24}, {-12, 24}, {-28, 8}}, {{-14, -6}, {10, 18}}},
		layout.BarUndo:        {undoSign, undoHead},
		layout.BarRedo:        {mirrored(undoSign), mirrored(undoHead)},
		layout.BarLayers:      {{{0, -26}, {30, -10}, {0, 6}, {-30, -10}, {0, -26}}, {{-30, 4}, {0, 20}, {30, 4}}, {{-30, 16}, {0, 32}, {30, 16}}},
		layout.BarPaper:       {{{-22, -28}, {22, -28}, {22, 28}, {-22, 28}, {-22, -28}}, {{-12, -12}, {12, -12}}, {{-12, 2}, {12, 2}}, {{-12, 16}, {12, 16}}},
	}
)

// Notebook draws a page of a sighting's notebook (FR-050 to FR-065).
func (p *Painter) Notebook(n *application.Notebook, l Look) Drawn {
	return p.NotebookPart(image.NewRGBA(image.Rect(0, 0, p.g.Width, p.g.Height)), n, l, image.Rect(0, 0, p.g.Width, p.g.Height))
}

// NotebookPart draws part of it again on a frame drawn before (FR-051).
func (p *Painter) NotebookPart(frame *image.RGBA, n *application.Notebook, l Look, part image.Rectangle) Drawn {
	s := &sheet{Canvas: canvas.Over(p.fonts, frame.SubImage(part).(*image.RGBA)), p: p, g: p.g}
	s.Fill(part, theme.White)
	s.page(n, l)
	s.bar(n, l)
	s.bookFoot(n, l)
	if note := n.Note(); note != "" && s.shows(p.g.Notebook.Note) {
		const inside, base = 24, 62
		r := p.g.Notebook.Note
		screens.Boxed(s.Canvas, r, screens.ButtonEdge)
		s.warn(note, r.Min.Add(image.Pt(inside, base)), r.Dx()-inside-inside, 1)
	}
	d := Drawn{Frame: frame, Cut: s.cut}
	d.Panel = s.panel(n, l)
	d.Spots, d.Cut = s.spots, s.cut
	return d
}

// shows reports whether any of r is on the part being drawn.
func (s *sheet) shows(r image.Rectangle) bool { return r.Overlaps(s.Img.Bounds()) }

// page draws the paper, the ink that shows and what is selected.
func (s *sheet) page(n *application.Notebook, l Look) {
	g := s.g.Notebook
	area := s.Img.Bounds().Intersect(g.Area)
	if !area.Empty() {
		on := *s
		on.Canvas = canvas.Over(s.p.fonts, s.Img.SubImage(area).(*image.RGBA))
		on.paper(n.Page().Paper, n.Title, l)
		on.written(n, l)
		s.cut = on.cut
	}
	s.selected(n, l)
}

// written draws the ink over the paper; the stroke being drawn lies over the
// layer written on.
func (s *sheet) written(n *application.Notebook, l Look) {
	g := s.g.Notebook
	to := func(p ink.Point) ink.Point { return g.OnScreen(p, l.Lower) }
	draw := func(st ink.Stroke) {
		if s.shows(g.Pixels(st.Box(), l.Lower)) {
			s.ink(st, to)
		}
	}
	if st, drawing := n.Drawing(); drawing {
		n.Page().Seen(draw, st)
	} else {
		n.Page().Seen(draw)
	}
	if loop := n.Loop(); loop != nil {
		const thin = 4
		pt := func(p ink.Point) ink.Point { p = to(p); p.W = thin; return p }
		trace(loop, pt, s.Img.Bounds(), func(y, x0, x1 int) { solid(s.Img, theme.Black, y, x0, x1) })
	}
}

// Of the paper, in the page's units.
const (
	titleY   = 84
	titlePx  = 56
	firstRow = 190
	rowStep  = 92
	square   = 46
	dotSide  = 4
)

// paper rules the page and heads it (FR-050, FR-062).
func (s *sheet) paper(p ink.Paper, title string, l Look) {
	g, clip := s.g.Notebook, s.Img.Bounds()
	at := func(x, y float64) (int, int) {
		q := g.OnScreen(ink.Point{X: x, Y: y}, l.Lower)
		return int(q.X), int(q.Y)
	}
	left, right := float64(layout.Margin), float64(ink.Width-layout.Margin)
	step := float64(rowStep)
	if p == ink.Squared || p == ink.Dotted {
		step = square
	}
	for y := float64(firstRow); y < ink.Height && p != ink.Plain; y += step {
		x0, row := at(left, y)
		if x1, _ := at(right, y); p != ink.Dotted {
			s.Fill(image.Rect(x0, row, x1, row+1).Intersect(clip), theme.Black)
			continue
		}
		for x := left; x <= right; x += step {
			dot, _ := at(x, y)
			s.Fill(screens.Rect(dot, row, dotSide, dotSide).Intersect(clip), theme.Black)
		}
	}
	for x := left; x <= right && p == ink.Squared; x += step {
		col, y0 := at(x, firstRow)
		_, y1 := at(x, ink.Height)
		s.Fill(image.Rect(col, y0, col+1, y1).Intersect(clip), theme.Black)
	}
	x, y := at(left, titleY)
	px := int(titlePx * g.Scale)
	if s.shows(image.Rect(x, y-px, s.g.Right(), y+px/2)) {
		s.line(title, image.Pt(x, y), s.g.Room(), px, canvas.SerifBold)
	}
}

// Of what is selected, in pixels.
const (
	gripSide   = 36
	gripEdge   = 4
	gripRound  = 20
	dash       = 16
	underDrop  = 36 // from the box to its buttons
	selectWide = 230
	selectTall = 84
)

// selectActs are the buttons of what is selected (FR-058).
var selectActs = []choice{{"Copy", false, CopyInk, 0}, {"Cut", false, CutInk, 0}, {"Delete", false, DropInk, 0}}

// Around is every pixel the box round what is selected takes with its buttons;
// none when nothing is.
func (p *Painter) Around(n *application.Notebook, l Look) image.Rectangle {
	r, row, any := p.selection(n, l)
	if !any {
		return image.Rectangle{}
	}
	turner := int(application.TurnerUp*p.g.Notebook.Scale) + gripRound
	return image.Rect(r.Min.X, r.Min.Y-turner, r.Max.X, r.Max.Y).Inset(-gripSide).Union(row).Intersect(p.g.Notebook.Area)
}

// selection is the box round what is selected on the screen and the row of its
// buttons, which goes beneath it, else over it, else inside; any is false when
// nothing selected is on the half that shows.
func (p *Painter) selection(n *application.Notebook, l Look) (box, row image.Rectangle, any bool) {
	g := p.g.Notebook
	b, any := n.Selected()
	if !any || g.Pixels(b, l.Lower).Empty() {
		return box, row, false
	}
	from, to := g.OnScreen(ink.Point{X: b.X0, Y: b.Y0}, l.Lower), g.OnScreen(ink.Point{X: b.X1, Y: b.Y1}, l.Lower)
	box = image.Rect(int(from.X), int(from.Y), int(to.X), int(to.Y))
	wide := len(selectActs)*(selectWide+buttonApart) - buttonApart
	over := int(application.TurnerUp*g.Scale) + gripRound + underDrop/2
	y := box.Max.Y + underDrop
	if y+selectTall > g.Area.Max.Y {
		y = box.Min.Y - over - selectTall
	}
	y = max(y, g.Area.Min.Y)
	x := min(max((box.Min.X+box.Max.X-wide)/2, layout.Margin), g.Area.Max.X-layout.Margin-wide)
	return box, screens.Rect(x, y, wide, selectTall), true
}

// selected draws the box round what is selected with what drags it.
func (s *sheet) selected(n *application.Notebook, l Look) {
	r, row, any := s.p.selection(n, l)
	if !any {
		return
	}
	g := s.g.Notebook
	area := *s
	area.Canvas = canvas.Over(s.p.fonts, s.Img.SubImage(s.Img.Bounds().Intersect(g.Area)).(*image.RGBA))
	for x := r.Min.X; x < r.Max.X; x += 2 * dash {
		for _, y := range []int{r.Min.Y, r.Max.Y} {
			area.Fill(screens.Rect(x, y, min(dash, r.Max.X-x), gripEdge), theme.Black)
		}
	}
	for y := r.Min.Y; y < r.Max.Y; y += 2 * dash {
		for _, x := range []int{r.Min.X, r.Max.X} {
			area.Fill(screens.Rect(x, y, gripEdge, min(dash, r.Max.Y-y)), theme.Black)
		}
	}
	for _, x := range []int{r.Min.X, r.Max.X} {
		for _, y := range []int{r.Min.Y, r.Max.Y} {
			area.Panel(screens.Rect(x-gripSide/2, y-gripSide/2, gripSide, gripSide), 0, gripEdge, theme.White, theme.Black)
		}
	}
	x, y := (r.Min.X+r.Max.X)/2, r.Min.Y-int(application.TurnerUp*g.Scale)
	area.Fill(image.Rect(x, y, x+gripEdge, r.Min.Y), theme.Black)
	area.Disc(float64(x), float64(y), gripRound, theme.Black)
	area.Disc(float64(x), float64(y), gripRound-gripEdge, theme.White)
	area.buttons(row, selectWide, selectActs...)
	s.spots, s.cut = area.spots, area.cut
}

// barActs are what the tools ask for, in their places.
var barActs = [layout.BarTools]Act{
	layout.BarDone: Finish, layout.BarPen: Tool, layout.BarHighlighter: Tool, layout.BarEraser: Tool, layout.BarSelect: Tool,
	layout.BarUndo: Undo, layout.BarRedo: Redo, layout.BarLayers: Tool, layout.BarPaper: Tool,
}

// InHand is the tool that is black: the one whose choices are open, else the
// one the pen has.
func InHand(t application.Tools, l Look) int {
	switch l.Open {
	case Layers:
		return layout.BarLayers
	case Papers:
		return layout.BarPaper
	}
	switch t.Tool {
	case application.Highlights:
		return layout.BarHighlighter
	case application.Rubs, application.RubsRound:
		return layout.BarEraser
	case application.Selects:
		return layout.BarSelect
	}
	return layout.BarPen
}

// bar draws the tools.
func (s *sheet) bar(n *application.Notebook, l Look) {
	const side, edge, signY, wordY, span, ruleWidth = 2, 6, 56, 128, 100, 3
	cells := s.g.Notebook.Bar
	on := InHand(n.Tools(), l)
	for i, r := range cells {
		leads := (i != layout.BarUndo || n.CanUndo()) && (i != layout.BarRedo || n.CanRedo())
		if leads {
			s.spot(r, barActs[i], i)
		}
		if !s.shows(r) {
			continue
		}
		col, box := screens.InkOf(leads), image.Rect(r.Min.X+side, r.Min.Y+edge, r.Max.X-side, r.Max.Y-edge)
		if i == on {
			s.Fill(box, theme.Black)
			col = theme.White
		}
		middle := (r.Min.X + r.Max.X) / 2
		s.tool(i, screens.Rect(middle-span/2, r.Min.Y+signY-span/2, span, span), col)
		s.caption(toolNames[i], image.Pt(middle, r.Min.Y+wordY), box.Dx(), canvas.Sans, col)
	}
	s.Fill(screens.Rect(0, s.g.Notebook.Area.Min.Y-ruleWidth, s.g.Width, ruleWidth), theme.Black)
}

// caption draws a word in the middle of room.
func (s *sheet) caption(word string, at image.Point, room int, st canvas.Style, col color.Color) {
	s.fits(word, room, 1, layout.CaptionPx, st)
	s.StyledText(word, at.X, at.Y, layout.CaptionPx, st, col, canvas.Middle)
}

// tool draws the sign of a tool in r.
func (s *sheet) tool(i int, r image.Rectangle, col color.Color) {
	c := s.Centred(r, signSpan)
	if i != layout.BarSelect {
		screens.Strokes(c, col, footStroke, toolSigns[i]...)
		return
	}
	for n := 0; n+1 < len(loopSign); n += 3 { // dashes
		screens.Strokes(c, col, footStroke, loopSign[n:n+2])
	}
}

// bookFoot draws what turns, adds and removes pages.
func (s *sheet) bookFoot(n *application.Notebook, l Look) {
	const ruleWidth, inside = 3, 20
	g := s.g.Notebook
	r := g.Buttons
	x := r.Min.X
	at, pages := n.At(), n.Pages()
	s.Fill(screens.Rect(0, g.Foot.Min.Y, s.g.Width, ruleWidth), theme.Black)
	next := func(w int) image.Rectangle {
		b := screens.Rect(x, r.Min.Y, w, r.Dy())
		x += w + buttonApart
		return b
	}
	wide := func(words string) int { return s.StyledWidth(words, layout.ReadPx, canvas.Sans) }
	s.arrow(next(r.Dy()), -1, at > 0, Turn, at-1)
	label := next(wide(n.Where()))
	s.line(n.Where(), image.Pt(label.Min.X, r.Min.Y+r.Dy()/2+screens.LabelDrop(layout.ReadPx)), label.Dx()+1, layout.ReadPx, canvas.Sans)
	s.arrow(next(r.Dy()), 1, at < pages-1, Turn, at+1)
	offered := []choice{{"Add page", false, AddPage, 0}, {"Remove page", false, RemovePage, 0}}
	if g.Lower > 0 {
		half := "Lower half"
		if l.Lower {
			half = "Upper half"
		}
		offered = append(offered, choice{half, false, Half, 0})
	}
	for _, c := range offered {
		s.button(next(s.StyledWidth(c.label, layout.ReadPx, canvas.SansBold)+inside+inside), c.label, c.on, c.act, c.at)
	}
	if x-buttonApart > r.Max.X {
		s.cut = append(s.cut, n.Where())
	}
	screens.MenuControl(s.Canvas, s.g.MenuControl)
	s.spot(s.g.MenuControl, Menu, 0)
}

// sampled is a wave of a pen through the middle of r, for its choice.
func (s *sheet) sampled(p ink.Pen, t ink.Thickness, h ink.Hue, r image.Rectangle) {
	const steps, swing = 40, 0.25
	var points []ink.Point
	last := ink.Point{X: float64(r.Min.X), Y: float64(r.Min.Y+r.Max.Y) / 2}
	for i := range steps + 1 {
		way := float64(i) / steps
		at := ink.Point{X: float64(r.Min.X) + way*float64(r.Dx()), Y: float64(r.Min.Y+r.Max.Y)/2 - swing*float64(r.Dy())*math.Sin(2*math.Pi*way)}
		at.W = p.Width(t, way, way/2, last, at)
		points, last = append(points, at), at
	}
	s.ink(ink.Drawn(p, h, points), func(p ink.Point) ink.Point { return p })
}
