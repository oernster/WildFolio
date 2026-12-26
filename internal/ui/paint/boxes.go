package paint

import (
	"image"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/writing"

	"wildfolio/internal/application"
	"wildfolio/internal/domain"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/theme"
)

// box draws a field of a sighting that is written by hand: what it is, its
// buttons and what is in it (FR-069).
func (s *sheet) box(f domain.Field, sighting domain.Sighting) {
	b := s.g.Boxes[f]
	s.Words(application.FieldNames[f], b.Label, b.Type.Min.X-buttonApart-b.Label.X, layout.ReadPx, canvas.SansBold)
	s.Button(b.Type, "Type", false, TypeIn, int(f))
	s.Button(b.Clear, "Clear", false, ClearIn, int(f))
	screens.Boxed(s.Canvas, b.Area, screens.ButtonEdge)
	s.filled(f, sighting, b.Area)
}

// Jotted draws part of a field's box again on a frame drawn before (FR-069).
func (p *Painter) Jotted(frame *image.RGBA, f domain.Field, sighting domain.Sighting, part image.Rectangle) {
	s := p.on(canvas.Over(p.fonts, frame))
	s.filled(f, sighting, part)
}

// filled draws what is in a field's box as far as part of it shows.
func (s *sheet) filled(f domain.Field, sighting domain.Sighting, part image.Rectangle) {
	const inside, ruleUp, wordsUp, most = 24, 50, 12, 3
	b := s.g.Boxes[f]
	part = part.Intersect(b.Area.Inset(screens.ButtonEdge))
	if part.Empty() {
		return
	}
	in := s.within(part)
	in.Fill(part, theme.White)
	left, right, foot := b.Area.Min.X+inside, b.Area.Max.X-inside, b.Area.Max.Y-ruleUp
	in.Fill(image.Rect(left, foot, right, foot+1).Intersect(part), theme.Black)
	px := layout.ReadPx
	if f == domain.CountField {
		px = layout.LeadPx
	}
	lines := in.Wrapped(sighting.Typed(f), right-left, most, px, canvas.Sans)
	for i, words := range lines {
		in.StyledText(words, left, foot-wordsUp-(len(lines)-1-i)*layout.Step, px, canvas.Sans, theme.Black, canvas.Start)
	}
	for _, st := range sighting.Ink[f] {
		writing.Ink(in.Img, st, func(p ink.Point) ink.Point { return b.OnScreen(p, false) })
	}
}

// within is s with nothing drawn outside r.
func (s *sheet) within(r image.Rectangle) *sheet {
	in := *s
	in.Canvas = canvas.Over(s.p.fonts, s.Img.SubImage(r).(*image.RGBA))
	return &in
}

// jotted draws what was written by hand in a field, all of it and no larger
// than it was written, from the left of r. It answers where it ends.
func (s *sheet) jotted(f domain.Field, strokes []ink.Stroke, r image.Rectangle) int {
	b := ink.Covered(strokes).Shared(layout.Whole(f))
	if b.Empty() || r.Empty() {
		return r.Min.X
	}
	wide, tall := b.X1-b.X0, b.Y1-b.Y0
	by := min(1, float64(r.Dx())/wide, float64(r.Dy())/tall)
	top := float64(r.Min.Y) + (float64(r.Dy())-tall*by)/2
	in := s.within(r)
	for _, st := range strokes {
		writing.Ink(in.Img, st, func(p ink.Point) ink.Point {
			return ink.Point{X: float64(r.Min.X) + (p.X-b.X0)*by, Y: top + (p.Y-b.Y0)*by, W: p.W * by}
		})
	}
	return r.Min.X + int(wide*by)
}
