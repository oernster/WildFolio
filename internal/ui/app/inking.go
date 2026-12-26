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
	a.aside(func() { gone = pad.Run(ctx, n) })
	return gone
}

// aside runs a screen beside the one showing, in which the pen taps.
func (a *App) aside(show func()) {
	wields := a.wields
	a.colours()
	a.wield(false)
	show()
	a.wield(wields)
}

// refresh asks for the refresh ink needs, else for the one colours do.
func (a *App) refresh(quick bool) {
	if err := a.d.Screen.Quick(quick); err != nil {
		a.d.Log.Printf("the refresh mode: %v", err)
	}
}

// wield has the pen write, else tap.
func (a *App) wield(writes bool) {
	if a.wields != writes {
		a.wields = writes
		a.d.Screen.Write(writes)
	}
}

// colours goes back from the refresh ink needs on a sighting to the one that
// shows colours.
func (a *App) colours() {
	if a.jots != nil && a.jots.quick {
		a.jots.quick = false
		a.refresh(false)
	}
}
