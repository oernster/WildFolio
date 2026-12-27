package app

import (
	"image"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/writing"

	"wildfolio/internal/domain"
)

// jotting is the sighting showing as the shared boxes write in it (FR-069): its fields by
// their numbers.
type jotting struct {
	a       *App
	painter Painter
}

// jots is the sighting showing; nil while another screen is.
func (a *App) jots() writing.Boxed {
	if a.top().kind != onSighting {
		return nil
	}
	return jotting{a, a.painter()}
}

func (j jotting) Boxes() []writing.Box {
	boxes := j.painter.Geometry().Boxes
	return boxes[:]
}

func (j jotting) sighting() *domain.Sighting { return &j.a.top().sighting }

func (j jotting) Words(i int) ink.Words { return j.sighting().Words(domain.Field(i)) }

func (j jotting) Put(i int, w ink.Words) {
	s := j.sighting()
	*s = s.Holding(domain.Field(i), w)
}

func (j jotting) Jot(i int) *notebook.Notebook {
	return j.a.d.Desk.Jot(*j.sighting(), domain.Field(i))
}

func (j jotting) Draw(frame *image.RGBA, i int, w ink.Words, part image.Rectangle) {
	j.painter.Jotted(frame, domain.Field(i), w, part)
}
