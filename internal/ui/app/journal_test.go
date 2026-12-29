package app

import (
	"errors"
	"strings"
	"testing"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/domain/article"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/reader"

	"wildfolio/internal/application"
	"wildfolio/internal/domain"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/paint"
	"wildfolio/testkit"
)

var errFull = errors.New("no room")

// moth is the app with the winter moth's page showing.
func moth(t *testing.T) *rig {
	r := opened(t)
	r.does(paint.Species, testkit.Moth)
	r.sees("species Winter moth")
	return r
}

// FR-030 to FR-036: a sighting made from a page, changed, saved, changed again
// and removed.
func TestASighting(t *testing.T) {
	t.Parallel()
	r := moth(t)
	r.does(paint.Saw, testkit.Moth)
	r.sees("sighting Winter moth 2026-12-22 x1 sure true")
	r.does(paint.Day, -1)
	r.sees("2026-12-21")
	r.does(paint.MonthOn, -1)
	r.sees("2026-11-21")
	r.does(paint.YearOn, -1)
	r.sees("2025-11-21")
	r.does(paint.TypeIn, int(domain.CountField))
	r.sees(`writing Number seen ""`)
	r.does(paint.Back, 0)
	r.sees("x1 ")
	r.does(paint.TypeIn, int(domain.CountField))
	r.sees(`writing Number seen ""`)
	r.does(paint.Key, 1) // the second digit
	r.sees(`"2"`)
	r.does(paint.Back, 0)
	r.sees("x2")
	r.does(paint.Unsure, 0)
	r.sees("sure false")
	r.does(paint.Certain, 0)
	r.sees("sure true")
	r.does(paint.TypeIn, int(domain.PlaceField))
	r.sees(`writing Place ""`)
	r.does(paint.Key, 0)
	r.sees("writing Place")
	r.does(paint.Back, 0)
	r.sees("sighting Winter moth")
	r.does(paint.Note, 0)
	r.sees(`writing Note ""`)
	r.does(paint.Key, 1)
	r.sees("writing Note")
	r.does(paint.Back, 0)
	r.sees("sighting Winter moth")
	r.does(paint.Save, 0)
	r.sees("species Winter moth: "+application.NoteSaved, "21 November 2025")
	kept := r.journal.Value
	if len(kept) != 1 || kept[0].Place == "" || kept[0].Note == "" || kept[0].Place == kept[0].Note {
		t.Fatalf("kept %+v", kept)
	}

	r.does(paint.Go, layout.NavJournal)
	r.sees("journal 1 rows")
	r.does(paint.Entry, 0)
	r.sees("sighting Winter moth 2025-11-21")
	r.does(paint.Name, 0)
	r.sees("find " + application.PickTitle)
	r.types("wax")
	r.does(paint.Species, testkit.Waxwing)
	r.sees("sighting Waxwing 2025-11-21 x2")
	r.does(paint.Remove, 0)
	r.sees("choose Remove", application.RemoveYes)
	r.chooses(1, 1)
	r.sees("sighting Waxwing")
	r.does(paint.Remove, 0)
	r.sees("choose Remove")
	r.chooses(0, 1)
	r.sees("journal 0 rows, page 0: " + application.NoteRemoved)
}

// FR-031, FR-033, FR-037: one not named is kept; a day to come and a journal
// that cannot be written are said, with what was entered still there.
func TestASightingNotSaved(t *testing.T) {
	t.Parallel()
	r := opened(t)
	r.does(paint.Go, layout.NavJournal)
	r.sees("journal 0 rows")
	r.does(paint.Add, 0)
	r.sees("sighting " + application.NotNamed)
	r.does(paint.Day, 1)
	r.sees("2026-12-23")
	r.does(paint.Save, 0)
	r.sees("2026-12-23", application.NoteFuture)
	r.does(paint.Day, -1)
	r.sees("2026-12-22")
	r.journal.WriteErr = errFull
	r.does(paint.Save, 0)
	r.sees("2026-12-22", application.NoteNotKept)
	r.journal.WriteErr = nil
	r.does(paint.Save, 0)
	r.sees("journal 1 rows, page 0: " + application.NoteSaved)
}

// FR-038: a copy has places only when asked for them.
func TestCopyingTheJournal(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.journal.Value = []domain.Sighting{{ID: 1, Date: dates.Date{Year: 2026, Month: 3, Day: 2}, Count: 1, Place: "Somewhere"}}
	r.start()
	r.sees(firstPage)
	r.does(paint.Go, layout.NavJournal)
	r.sees("journal 1 rows")
	n := len(application.CopyChoices)
	copied := func(choice int) []string {
		r.does(paint.Copy, 0)
		r.sees("choose " + application.CopyTitle)
		r.chooses(choice, n)
		r.sees("journal 1 rows, page 0: A copy is at " + testkit.CopyPath)
		return r.table.Rows[1]
	}
	if with, without := copied(application.CopyWithPlaces), copied(0); len(with) != len(without)+1 || with[len(with)-1] != "Somewhere" {
		t.Errorf("copies %q and %q", with, without)
	}
	r.does(paint.Copy, 0)
	r.sees("choose")
	r.chooses(n, n)
	r.sees("journal 1 rows, page 0: ")
}

// FR-020, NFR-NET-001: nothing is asked of the network until an article is; it
// opens, turns its pages, goes back to the species and opens again with the
// network off.
func TestReadingMore(t *testing.T) {
	t.Parallel()
	r := moth(t)
	if n := r.web.Requests(); n != 0 {
		t.Errorf("%d requests before any was asked for", n)
	}
	r.does(paint.Read, testkit.Moth)
	r.sees("article Winter moth 0/")
	r.does(paint.Turn, 1)
	r.sees("article Winter moth 1/")
	r.screen.Turn(t, surface.Landscape)
	r.sees("article Winter moth 1/")
	r.screen.Turn(t, surface.Portrait)
	r.sees("article Winter moth 1/")
	last := commonkit.PictureLink("Winter moth" + commonkit.LastPicture)
	commonkit.Eventually(t, "the last picture", func() bool { return r.web.Has(last) })
	commonkit.Eventually(t, "the tablet let go", func() bool { return r.holds.Held() == 0 })
	r.web.Set(func(w *commonkit.Web) { w.Err = commonkit.ErrDown })
	r.does(paint.Back, 0)
	r.sees("species Winter moth")
	r.does(paint.Read, testkit.Moth)
	r.sees("article Winter moth 0/")
}

// FR-021: why an article cannot be had is said on the page and forgotten with
// it.
func TestAnArticleThatCannotBeHad(t *testing.T) {
	t.Parallel()
	r := moth(t)
	for want, err := range map[string]error{
		reader.SaysOffline: commonkit.ErrDown, reader.SaysNone: reading.ErrNoArticle, reader.SaysRefused: reading.ErrRefused,
	} {
		r.web.Set(func(w *commonkit.Web) { w.Err = err })
		r.does(paint.Read, testkit.Moth)
		r.sees("species Winter moth: " + reader.SaysFetching)
		r.sees("species Winter moth: " + want)
	}
	r.does(paint.Back, 0)
	r.sees(firstPage)
	r.does(paint.Species, testkit.Moth)
	r.sees("species Winter moth: ; ")
}

// An article that comes once the reader has gone elsewhere is kept and leaves
// the screen alone.
func TestAnArticleComesLate(t *testing.T) {
	t.Parallel()
	r := moth(t)
	gate := make(chan struct{})
	r.web.Set(func(w *commonkit.Web) { w.Held = gate })
	r.does(paint.Read, testkit.Moth)
	r.sees(reader.SaysFetching)
	r.does(paint.Go, layout.NavJournal)
	r.sees("journal")
	close(gate)
	commonkit.Eventually(t, "the article", func() bool { return r.lib.Has("Winter moth") })
	r.does(paint.Add, 0)
	r.sees("sighting")
}

// A panic in the loop, beside it or in what is kept is a screen that stays and
// a line in the log; the app goes on.
func TestAFaultIsAScreen(t *testing.T) {
	t.Parallel()
	r := moth(t)
	r.web.Set(func(w *commonkit.Web) { w.Boom = true })
	r.does(paint.Read, testkit.Moth)
	r.sees("message " + InternalFault + ": web bug")
	r.screen.Turn(t, surface.Portrait)
	r.sees("species Winter moth")
	_ = r.lib.Save(article.Article{Topic: article.Topic{Title: "Winter moth"}})
	r.lib.Boom("Winter moth")
	r.does(paint.Read, testkit.Moth)
	r.sees("message " + InternalFault + ": library bug")
	r.lib.Boom("")
	r.screen.Turn(t, surface.Portrait)
	r.sees("species Winter moth")

	r.does(paint.Saw, testkit.Moth)
	r.sees("sighting")
	r.journal.boom = true
	r.does(paint.Save, 0)
	r.sees("message " + InternalFault + ": journal bug")
	r.journal.boom = false
	r.does(paint.Menu, 0)
	if next := r.screen.Wait(t); !strings.HasPrefix(next.Kind, "menu over message") {
		t.Errorf("the problem was drawn over by %s", next.Kind)
	}
	r.screen.TapIn(layout.Portrait.Menu[layout.MenuBack])
	r.sees("sighting Winter moth")
	if !r.log.Says("panic: journal bug") {
		t.Error("the log does not say why")
	}
}
