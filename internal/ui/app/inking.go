package app

import (
	"context"
	"image"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/writing"
)

// write opens the notebook of the sighting showing to be written in until the
// reader leaves it (FR-050).
func (a *App) write(ctx context.Context, v *view) (gone bool) {
	s, n, note := a.d.Desk.Write(v.sighting)
	v.sighting, v.note = s, note
	if n == nil {
		return false
	}
	pad := writing.Pad{
		Screen: a.d.Screen, Session: a.session(), Menu: a.menu,
		Drawer: func(l surface.Layout) writing.Drawer { return a.d.Painters.For(l).Pad() },
		Fault:  func(detail string) *image.RGBA { return a.faulted(detail).Frame },
	}
	a.boxes.Aside(func() { gone = pad.Run(ctx, n) })
	return gone
}
