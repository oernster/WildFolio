package paint

import (
	"image"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"wildfolio/internal/application"
	"wildfolio/internal/domain/ink"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/theme"
)

// The names of what a tool's choices offer.
var (
	penNames = [ink.Pens]string{
		ink.Ballpoint: "Ballpoint", ink.Fineliner: "Fineliner", ink.Marker: "Marker", ink.Pencil: "Pencil",
		ink.Mechanical: "Mechanical pencil", ink.Paintbrush: "Paintbrush", ink.Calligraphy: "Calligraphy",
		ink.Highlighter: "Highlighter", ink.Shader: "Shader",
	}
	thicknessNames = [ink.Thicknesses]string{ink.Thin: "Thin", ink.Medium: "Medium", ink.Thick: "Thick"}
	hueNames       = [ink.Hues]string{
		ink.Black: "Black", ink.Grey: "Grey", ink.White: "White", ink.Blue: "Blue", ink.Red: "Red", ink.Green: "Green",
		ink.Yellow: "Yellow", ink.Cyan: "Cyan", ink.Magenta: "Magenta", ink.Orange: "Orange",
	}
	rubberNames = [application.Rubbers]string{application.SmallRubber: "Small", application.MiddleRubber: "Medium", application.LargeRubber: "Large"}
	paperNames  = [ink.Papers]string{ink.Lined: "Lined", ink.Squared: "Squared", ink.Dotted: "Dotted", ink.Plain: "Plain"}
	layerNames  = []string{
		application.LayerAdd: "Add a layer", application.LayerUp: "Move up", application.LayerDown: "Move down",
		application.LayerMerge: "Merge down", application.LayerDrop: "Delete",
	}
)

const (
	roundLabel  = "Erase what I circle"
	emptyLabel  = "Erase the page"
	forgetLabel = "Clear clipboard"
	howToSelect = "Draw round ink to select it. Then Paste puts it on any page, as a tap there does."
	hideLabel   = "Hide"
	showLabel   = "Show"
)

// Of a panel, in pixels.
const (
	panelIn   = 24 // from its edge to what is in it
	panelGap  = 12
	penAcross = 3
	penTall   = 164
	rowTall   = 100
	hueTall   = 160
)

// panel draws the choices of the tool that is open; it answers their box with
// the white round it.
func (s *sheet) panel(n *application.Notebook, l Look) image.Rectangle {
	r := s.choices(n, l)
	if r.Empty() {
		return r
	}
	return r.Inset(-panelGap)
}

func (s *sheet) choices(n *application.Notebook, l Look) image.Rectangle {
	t := n.Tools()
	switch l.Open {
	case Pens:
		down := (int(ink.Pens) + penAcross - 1) / penAcross
		f := s.open(down*(penTall+panelGap) + rowTall + panelGap + hueTall)
		s.pens(f, t)
		s.hues(f, t)
		return f.box
	case Highlighters:
		f := s.open(rowTall + panelGap + hueTall)
		s.thicknesses(f, t)
		s.hues(f, t)
		return f.box
	case Erasers:
		f := s.open(rowTall + panelGap + rowTall)
		var sizes []choice
		for r, name := range rubberNames {
			sizes = append(sizes, choice{name, t.Tool == application.Rubs && int(t.Rubber) == r, PickRubber, r})
		}
		s.across(f.row(rowTall), sizes...)
		s.across(f.row(rowTall), choice{roundLabel, t.Tool == application.RubsRound, RubRound, 0}, choice{emptyLabel, false, EmptyPage, 0})
		return f.box
	case Selecting:
		tall := 2 * layout.Step
		if n.Pastes() {
			tall += panelGap + rowTall
		}
		f := s.open(tall)
		r := f.row(2 * layout.Step)
		s.block(howToSelect, r.Min.Add(image.Pt(0, layout.ReadPx)), r.Dx(), layout.Step, 2, layout.ReadPx, canvas.Sans)
		if n.Pastes() {
			s.across(f.row(rowTall), choice{forgetLabel, false, Forget, 0})
		}
		return f.box
	case Layers:
		return s.layers(n)
	case Papers:
		f := s.open(rowTall)
		var of []choice
		for p, name := range paperNames {
			of = append(of, choice{name, int(n.Page().Paper) == p, PickPaper, p})
		}
		s.across(f.row(rowTall), of...)
		return f.box
	}
	return image.Rectangle{}
}

// filling is a panel being filled from its top.
type filling struct {
	box image.Rectangle
	y   int
}

// open draws an empty panel with room for tall pixels.
func (s *sheet) open(tall int) *filling {
	r := s.g.Notebook.Panel
	r.Max.Y = r.Min.Y + tall + panelIn + panelIn
	if s.shows(r) {
		// Clear of the page, whose title starts a hair outside its margin.
		s.Fill(r.Inset(-panelGap).Intersect(s.Img.Bounds()), theme.White)
		s.Panel(r, 0, screens.ButtonEdge, theme.White, theme.Black)
	}
	return &filling{r, r.Min.Y + panelIn}
}

// row is the next tall pixels of the panel.
func (f *filling) row(tall int) image.Rectangle {
	r := image.Rect(f.box.Min.X+panelIn, f.y, f.box.Max.X-panelIn, f.y+tall)
	f.y += tall + panelGap
	return r
}

// cells splits r in n.
func cells(r image.Rectangle, n int) []image.Rectangle {
	out := make([]image.Rectangle, n)
	x := func(i int) int { return r.Min.X + i*(r.Dx()+panelGap)/n }
	for i := range out {
		out[i] = image.Rect(x(i), r.Min.Y, x(i+1)-panelGap, r.Max.Y)
	}
	return out
}

// across draws choices side by side, filling r.
func (s *sheet) across(r image.Rectangle, of ...choice) {
	for i, b := range cells(r, len(of)) {
		s.button(b, of[i].label, of[i].on, of[i].act, of[i].at)
	}
}

// ground draws the box of a choice, black when it is the one chosen; it
// answers the colours to draw on it in.
func (s *sheet) ground(r image.Rectangle, on bool, act Act, at int) (ink.Hue, canvas.Style) {
	const edge = 2
	s.spot(r, act, at)
	if on {
		s.Fill(r, theme.Black)
		return ink.White, canvas.SansBold
	}
	s.Panel(r, 0, edge, nil, theme.Black)
	return ink.Black, canvas.Sans
}

// pens draws the nine pens, each with a stroke of its own, over the
// thicknesses.
func (s *sheet) pens(f *filling, t application.Tools) {
	const nameY, sampleIn, small = 134, 60, 48
	chosen, _, _ := t.Draws()
	for p := ink.Pen(0); p < ink.Pens; p += penAcross {
		for i, r := range cells(f.row(penTall), penAcross) {
			pen := p + ink.Pen(i)
			hue, style := s.ground(r, pen == chosen, PickPen, int(pen))
			if pen == ink.Highlighter {
				hue = ink.Yellow
			}
			s.sampled(pen, ink.Medium, hue, image.Rect(r.Min.X+sampleIn, r.Min.Y+panelIn, r.Max.X-sampleIn, r.Min.Y+nameY-layout.ReadPx))
			col := theme.Black
			if pen == chosen {
				col = theme.White
			}
			px := layout.ReadPx
			if s.StyledWidth(penNames[pen], px, style) > r.Dx()-panelGap {
				px = small
			}
			s.fits(penNames[pen], r.Dx()-panelGap, 1, px, style)
			s.StyledText(penNames[pen], (r.Min.X+r.Max.X)/2, r.Min.Y+nameY, px, style, col, canvas.Middle)
		}
	}
	s.thicknesses(f, t)
}

func (s *sheet) thicknesses(f *filling, t application.Tools) {
	const sample = 130
	_, chosen, _ := t.Draws()
	for i, r := range cells(f.row(rowTall), int(ink.Thicknesses)) {
		size := ink.Thickness(i)
		hue, style := s.ground(r, size == chosen, PickThickness, i)
		s.sampled(ink.Ballpoint, size, hue, image.Rect(r.Min.X+panelIn, r.Min.Y, r.Min.X+panelIn+sample, r.Max.Y))
		s.StyledText(thicknessNames[i], r.Min.X+panelIn+sample+panelIn, r.Min.Y+r.Dy()/2+screens.LabelDrop(layout.ReadPx),
			layout.ReadPx, style, theme.Ink(hue), canvas.Start)
	}
}

func (s *sheet) hues(f *filling, t application.Tools) {
	const side, down, nameUp, thick, edge = 92, 14, 14, 8, 2
	_, _, chosen := t.Draws()
	for i, r := range cells(f.row(hueTall), int(ink.Hues)) {
		s.spot(r, PickHue, i)
		style := canvas.Sans
		if ink.Hue(i) == chosen {
			style = canvas.SansBold
			s.Panel(r, 0, thick, nil, theme.Black)
		}
		middle := (r.Min.X + r.Max.X) / 2
		s.Panel(screens.Rect(middle-side/2, r.Min.Y+down, side, side), 0, edge, theme.Ink(ink.Hue(i)), theme.Black)
		s.caption(hueNames[i], image.Pt(middle, r.Max.Y-nameUp), r.Dx(), style, theme.Black)
	}
}

// layers draws a page's layers, the uppermost first, over what can be done with
// the one written on (FR-061).
func (s *sheet) layers(n *application.Notebook) image.Rectangle {
	const hide = 220
	p := n.Page()
	rows := len(p.Layers)
	f := s.open((rows+2)*(rowTall+panelGap) - panelGap)
	for i := rows - 1; i >= 0; i-- {
		r := f.row(rowTall)
		label := hideLabel
		if p.Layers[i].Hidden {
			label = showLabel
		}
		s.button(image.Rect(r.Min.X, r.Min.Y, r.Max.X-hide-panelGap, r.Max.Y), application.LayerName(i), i == p.On, OnLayer, i)
		s.button(image.Rect(r.Max.X-hide, r.Min.Y, r.Max.X, r.Max.Y), label, false, HideLayer, i)
	}
	does := func(of ...application.LayerDoes) {
		row := cells(f.row(rowTall), len(of))
		for i, what := range of {
			s.offer(row[i], layerNames[what], n.LayerCan(what), DoLayer, int(what))
		}
	}
	does(application.LayerAdd, application.LayerMerge, application.LayerDrop)
	does(application.LayerUp, application.LayerDown)
	return f.box
}

// offer draws a button, grey and doing nothing when it cannot be done.
func (s *sheet) offer(r image.Rectangle, label string, can bool, act Act, at int) {
	if can {
		s.button(r, label, false, act, at)
		return
	}
	s.Panel(r, 0, screens.ButtonEdge, nil, theme.Idle)
	s.StyledText(label, (r.Min.X+r.Max.X)/2, r.Min.Y+r.Dy()/2+screens.LabelDrop(layout.ReadPx), layout.ReadPx, canvas.SansBold, theme.Idle, canvas.Middle)
}
