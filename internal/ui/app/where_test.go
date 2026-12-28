package app

import (
	"errors"
	"slices"
	"testing"

	"remarkablepro-common/domain/geography"

	"wildfolio/internal/application"
	"wildfolio/internal/domain"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/paint"
	"wildfolio/testkit"
)

// FR-070, FR-074, FR-078, FR-092: the page of where, its list turned, a country
// tapped and the way back to the species.
func TestWhereASpeciesIsRecorded(t *testing.T) {
	t.Parallel()
	r := opened(t)
	r.does(paint.Group, placeOf(t, domain.Groups[:], domain.Birds))
	r.sees("list Birds")
	r.does(paint.Species, testkit.Robin)
	r.sees("species Robin")
	r.does(paint.Where, testkit.Robin)
	r.sees("where Robin 0: Countries: 30")
	r.does(paint.Turn, 1)
	r.sees("where Robin 1: Countries: 30")
	world := layout.Portrait.Where.World
	x, y := application.World.On(application.World.Whole(), world.Dx(), world.Dy()).Pixel(geography.Place{Lon: 3, Lat: 46})
	at := world.Min
	at.X, at.Y = at.X+int(x), at.Y+int(y)
	r.screen.Tap(at)
	r.sees("where Robin 1: France: 999")
	r.screen.Tap(world.Min)
	r.sees("where Robin 1: Countries: 30")
	r.does(paint.Back, 0)
	r.sees("species Robin")
}

// FR-079 to FR-081: kept from its page, opened and let go from the list; what
// cannot be saved says so.
func TestBookmarks(t *testing.T) {
	t.Parallel()
	r := opened(t)
	r.does(paint.Bookmarks, 0)
	r.sees("bookmarks 0: ; ")
	r.does(paint.Back, 0)
	r.sees(firstPage)
	r.does(paint.Species, testkit.Moth)
	r.sees("species Winter moth", "kept false")
	r.does(paint.Keep, testkit.Moth)
	r.sees("species Winter moth", "kept true")
	if !slices.Equal(r.state.Value.Bookmarks, []int{testkit.Key(testkit.Moth)}) {
		t.Errorf("kept %v", r.state.Value.Bookmarks)
	}
	r.does(paint.Back, 0)
	r.sees(firstPage)
	r.does(paint.Bookmarks, 0)
	r.sees("bookmarks 0: Winter moth")
	r.does(paint.Species, testkit.Moth)
	r.sees("species Winter moth")
	r.does(paint.Back, 0)
	r.sees("bookmarks 0: Winter moth")
	r.state.WriteErr = errors.New("no room")
	r.does(paint.Forget, testkit.Moth)
	r.sees("bookmarks 0: Winter moth; " + application.NoteNoBookmark)
	r.state.WriteErr = nil
	r.does(paint.Forget, testkit.Moth)
	r.sees("bookmarks 0: ; ")
}

// FR-083: a species by chance, the front page behind it.
func TestAnySpecies(t *testing.T) {
	t.Parallel()
	r := opened(t)
	r.does(paint.Any, 0)
	r.sees("species Swallow")
	r.does(paint.Back, 0)
	r.sees(firstPage)
	r.does(paint.Any, 0)
	r.sees("species Primrose")
}
