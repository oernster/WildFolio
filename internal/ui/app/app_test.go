package app

import (
	"testing"

	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/keys"

	"wildfolio/internal/application"
	"wildfolio/internal/domain"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/paint"
	"wildfolio/testkit"
)

// placeOf is a group's or a habitat's place among all there are.
func placeOf[T comparable](t *testing.T, all []T, one T) int {
	t.Helper()
	for i, o := range all {
		if o == one {
			return i
		}
	}
	t.Fatalf("no %v", one)
	return 0
}

// FR-001, FR-008, FR-009: other months, the year and the way back to now.
func TestTheMonths(t *testing.T) {
	t.Parallel()
	r := opened(t)
	r.does(paint.Month, 1)
	r.sees("front January")
	r.does(paint.Month, -1)
	r.sees("front December")
	r.does(paint.Month, -1)
	r.sees("front November")
	r.does(paint.TheYear, 0)
	r.sees("year from 10")
	r.does(paint.Back, 0)
	r.sees("front November")
	r.does(paint.TheYear, 0)
	r.sees("year")
	r.does(paint.OneMonth, testkit.April)
	r.sees("front April")
	r.does(paint.Go, layout.NavHome)
	r.sees(firstPage)
}

// FR-010: a region chosen is kept; going back keeps the one before.
func TestTheRegions(t *testing.T) {
	t.Parallel()
	r := opened(t)
	n := len(application.RegionNames())
	r.does(paint.Region, 0)
	r.sees("choose "+application.RegionTitle, "United Kingdom")
	r.chooses(int(domain.Wales), n)
	r.sees("front December, Wales")
	r.does(paint.Region, 0)
	r.sees("choose")
	r.chooses(n, n)
	r.sees("front December, Wales")
	if r.state.Value.Region != domain.Wales {
		t.Errorf("kept region %d", r.state.Value.Region)
	}
}

// FR-012, FR-014, FR-017, FR-040: the lists, a species from each and Back
// through all of them; the controls along the foot start afresh.
func TestGoingToASpeciesAndBack(t *testing.T) {
	t.Parallel()
	r := opened(t)
	r.does(paint.Group, placeOf(t, domain.Groups[:], domain.Birds))
	r.sees("list Birds 0:", "Robin")
	r.does(paint.Species, testkit.Robin)
	r.sees("species Robin")
	r.does(paint.Alike, testkit.Robin)
	r.sees("compare Robin, ")
	r.does(paint.Back, 0)
	r.sees("species Robin")
	r.does(paint.Back, 0)
	r.sees("list Birds")
	r.does(paint.Go, layout.NavHabitats)
	r.sees("habitats")
	r.does(paint.Habitat, placeOf(t, domain.Habitats[:], domain.Coast))
	r.sees("list Coast 0:", "Common limpet")
	r.does(paint.Species, testkit.Limpet)
	r.sees("species Common limpet")
	r.does(paint.Go, layout.NavFind)
	r.sees("find " + application.FindTitle + ` ""`)
}

// FR-018, FR-019: the search; the page found goes back to the letters.
func TestFindingASpecies(t *testing.T) {
	t.Parallel()
	r := opened(t)
	r.does(paint.Go, layout.NavFind)
	r.sees("find")
	r.types("wax")
	r.does(paint.Species, testkit.Waxwing)
	r.sees("species Waxwing")
	r.does(paint.Back, 0)
	r.sees(`"wax" 0: Waxwing`)
	for i, k := range layout.Portrait.Keys {
		if k.Does == keys.Delete {
			r.does(paint.Key, i)
		}
	}
	r.sees(`"wa" 0`)
}

// FR-023 to FR-028: questions, the matches marked and compared; a choice
// changed forgets the marks.
func TestIdentifying(t *testing.T) {
	t.Parallel()
	r := opened(t)
	r.does(paint.Go, layout.NavIdentify)
	r.sees("groups " + application.IdentifyTitle)
	r.does(paint.Group, placeOf(t, domain.Groups[:], domain.Birds))
	r.sees("identify", "chosen false, marked 0")
	first := application.Questions(domain.Birds, nil)[0].Options
	r.does(paint.Option, len(first)-1)
	r.sees("chosen true, marked 0, page 0:")
	r.does(paint.Clear, 0)
	r.sees("chosen false, marked 0")
	r.does(paint.Mark, testkit.Robin)
	r.sees("marked 1")
	r.does(paint.Mark, testkit.Robin)
	r.sees("marked 0")
	r.does(paint.Mark, testkit.Robin)
	r.sees("marked 1")
	r.does(paint.Turn, 1)
	r.sees("marked 1, page 1")
	r.does(paint.Turn, 0)
	r.sees("marked 1, page 0")
	var second int
	for i := range testkit.Guide().Species {
		if _, ok := r.places.Has(paint.Mark, i); ok && i != testkit.Robin {
			second = i
		}
	}
	r.does(paint.Mark, second)
	r.sees("marked 2")
	r.does(paint.Compare, 0)
	r.sees("compare Robin, " + testkit.Guide().Species[second].Name)
	r.does(paint.Back, 0)
	r.sees("marked 2")
	r.does(paint.Option, 1)
	r.sees("chosen true, marked 0, page 0")
}

// FR-024: nothing matching offers a way out of the last choice.
func TestNothingMatches(t *testing.T) {
	t.Parallel()
	r := opened(t)
	r.does(paint.Go, layout.NavIdentify)
	r.sees("groups")
	r.does(paint.Group, placeOf(t, domain.Groups[:], domain.Fungi))
	r.sees("identify")
	n := 0
	for _, q := range application.Questions(domain.Fungi, nil) {
		for _, o := range q.Options {
			if o.Answer == (domain.Choice{Question: domain.ColourKey, Answer: "blue"}) {
				r.does(paint.Option, n)
			}
			n++
		}
	}
	r.sees("chosen true, marked 0, page 0: ")
	r.does(paint.ClearLast, 0)
	r.sees("chosen false", "Velvet shank")
}

// FR-042: every screen turns with the tablet and still answers.
func TestTurningTheTablet(t *testing.T) {
	t.Parallel()
	r := opened(t)
	steps := []struct {
		act  paint.Act
		at   int
		sees string
	}{
		{paint.TheYear, 0, "year"}, {paint.Go, layout.NavFind, "find"}, {paint.Go, layout.NavIdentify, "groups"},
		{paint.Group, 0, "identify"}, {paint.Go, layout.NavHabitats, "habitats"}, {paint.Habitat, 0, "list"},
		{paint.Go, layout.NavJournal, "journal"}, {paint.Add, 0, "sighting"}, {paint.Note, 0, "writing"},
		{paint.Back, 0, "sighting"}, {paint.Go, layout.NavHome, "front"}, {paint.Species, testkit.Moth, "species"}, {paint.Alike, testkit.Moth, "compare"},
	}
	held := surface.Portrait
	for _, s := range steps {
		r.does(s.act, s.at)
		if got := r.sees(s.sees); got.Layout != held {
			t.Errorf("%s is drawn %s", s.sees, got.Layout)
		}
		if held = surface.Landscape; r.screen.Layout() == held {
			held = surface.Portrait
		}
		r.screen.Turn(t, held)
		if got := r.sees(s.sees); got.Layout != held {
			t.Errorf("%s turned is drawn %s", s.sees, got.Layout)
		}
	}
}

// FR-041, FR-042: the menu says what the app is and closes it.
func TestTheMenu(t *testing.T) {
	t.Parallel()
	r := opened(t)
	r.menu(layout.MenuAbout)
	r.sees("about")
	r.screen.Turn(t, surface.Portrait)
	r.sees("about")
	r.screen.TapIn(layout.Portrait.AboutBack)
	r.sees("menu over " + firstPage)
	r.screen.TurnsMenu(t, surface.Landscape, firstPage)
	r.screen.TurnsMenu(t, surface.Portrait, firstPage)
	r.screen.TapIn(layout.Portrait.Menu[layout.MenuBack])
	r.sees(firstPage)
	r.menu(layout.MenuClose)
	commonkit.Stopped(t, r.done)
	if !r.log.Says("closed from the menu") {
		t.Error("the log does not say it was closed")
	}
}

// A tap on nothing does nothing; the window closing ends the run.
func TestTheWindowCloses(t *testing.T) {
	t.Parallel()
	r := opened(t)
	r.screen.Tap(layout.Portrait.Front.Mark.Min)
	r.does(paint.Month, 1)
	r.sees("front January")
	r.screen.Close()
	commonkit.Stopped(t, r.done)
}

// The window may close while a list of choices waits.
func TestTheWindowClosesOnAChoice(t *testing.T) {
	t.Parallel()
	r := opened(t)
	r.does(paint.Region, 0)
	r.sees("choose")
	r.screen.Close()
	commonkit.Stopped(t, r.done)
}
