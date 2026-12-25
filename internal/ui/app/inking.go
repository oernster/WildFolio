package app

import (
	"time"

	"remarkablepro-common/domain/surface"

	"wildfolio/internal/application"
	"wildfolio/internal/domain/ink"
)

// inking is what the pen has changed and the screen does not show yet.
type inking struct {
	quick    bool             // the refresh is the one ink needs
	takes    bool             // the pen takes ink off where it was, rather than drawing
	held     ink.Box          // what changed since the screen was last told
	settling <-chan time.Time // until the screen is told again
}

// moves gives a notebook a movement of the pen, which is at that place on it.
func (k *inking) moves(n *application.Notebook, at ink.Point, p surface.Pen) ink.Box {
	_, drew := n.Drawing()
	defer func() {
		_, draws := n.Drawing()
		k.takes = !drew && !draws && n.Loop() == nil
	}()
	switch p.Phase {
	case surface.Down:
		return n.Down(at, p.Nib)
	case surface.Moved:
		return n.Moved(at, p.Nib)
	}
	return n.Up()
}

// now reports whether the screen may be told at once.
func (k *inking) now() bool { return !k.takes || k.settling == nil }

// due is what the screen has to be told.
func (k *inking) due() ink.Box {
	box := k.held
	k.held, k.settling = ink.Box{}, nil
	return box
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
