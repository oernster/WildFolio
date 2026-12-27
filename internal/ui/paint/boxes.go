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
)

// box draws a field of a sighting that is written by hand: what it is, its
// buttons and what is in it (FR-069).
func (s *sheet) box(f domain.Field, sighting domain.Sighting) {
	b := s.g.Boxes[f]
	s.Words(application.FieldNames[f], b.Label, b.Type.Min.X-buttonApart-b.Label.X, layout.ReadPx, canvas.SansBold)
	s.Button(b.Type, "Type", false, TypeIn, int(f))
	s.Button(b.Clear, "Clear", false, ClearIn, int(f))
	screens.Boxed(s.Canvas, b.Area, screens.ButtonEdge)
	b.Fill(s.Img, s.p.fonts, sighting.Words(f), b.Area)
}

// Jotted draws part of a field's box again on a frame drawn before (FR-069).
func (p *Painter) Jotted(frame *image.RGBA, f domain.Field, w ink.Words, part image.Rectangle) {
	p.g.Boxes[f].Fill(frame, p.fonts, w, part)
}

// jotted draws what was written by hand in a field, all of it and no larger
// than it was written, from the left of r. It answers where it ends.
func (s *sheet) jotted(f domain.Field, strokes []ink.Stroke, r image.Rectangle) int {
	return writing.Small(s.Img, strokes, layout.Whole(f), r, 1, false)
}
