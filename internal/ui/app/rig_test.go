package app

import (
	"context"
	"errors"
	"fmt"
	"image"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/application/reading"
	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/writing"

	"wildfolio/internal/application"
	"wildfolio/internal/domain"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/paint"
	"wildfolio/testkit"
)

// places are those the last frame drawn answers taps in: the guide's own and a
// notebook's.
type places struct {
	commonkit.Places[paint.Act]
	pad commonkit.Places[writing.Act]
}

// drawn is the real painter with the places it draws, its frames saying what
// was drawn in place of the drawing.
type drawn struct {
	*paint.Painter
	places *places
}

func (p drawn) frame(format string, args ...any) *image.RGBA {
	return commonkit.Frame(p.Geometry().Width, p.Geometry().Height, format, args...)
}

func (p drawn) said(d paint.Drawn, format string, args ...any) paint.Drawn {
	p.places.Set(d.Spots)
	d.Frame = p.frame(format, args...)
	return d
}

func namesOf(items []application.Item) string {
	var out []string
	for _, it := range items {
		out = append(out, it.Name)
	}
	return strings.Join(out, ", ")
}

func (p drawn) Message(title, detail string) paint.Drawn {
	return p.said(p.Painter.Message(title, detail), "message %s: %s", title, detail)
}

func (p drawn) Front(f application.Front) paint.Drawn {
	return p.said(p.Painter.Front(f), "front %s, %s: %s", f.Month, f.Region, namesOf(f.Items))
}

func (p drawn) Year(title string, months [domain.Year]application.MonthNames, from domain.Month) paint.Drawn {
	return p.said(p.Painter.Year(title, months, from), "year from %d", from)
}

func (p drawn) Species(pg application.Page, says string) paint.Drawn {
	return p.said(p.Painter.Species(pg, says), "species %s: %s; %s, kept %v", pg.Name, says, pg.LastSeen, pg.Kept)
}

func (p drawn) Where(w application.Where, page int, picked string) paint.Drawn {
	return p.said(p.Painter.Where(w, page, picked), "where %s %d: %s", w.Name, page, w.One(picked))
}

func (p drawn) Bookmarks(items []application.Item, page int, note string) paint.Drawn {
	return p.said(p.Painter.Bookmarks(items, page, note), "bookmarks %d: %s; %s", page, namesOf(items), note)
}

func (p drawn) List(title string, group domain.Group, items []application.Item, page, marked int) paint.Drawn {
	return p.said(p.Painter.List(title, group, items, page, marked), "list %s %d: %s", title, page, namesOf(items))
}

func (p drawn) Find(title, typed string, items []application.Item, none string, page, marked int) paint.Drawn {
	return p.said(p.Painter.Find(title, typed, items, none, page, marked), "find %s %q %d: %s%s", title, typed, page, namesOf(items), none)
}

func (p drawn) Groups(title string) paint.Drawn {
	return p.said(p.Painter.Groups(title), "groups %s", title)
}

func (p drawn) Habitats(title string, of []application.Place) paint.Drawn {
	return p.said(p.Painter.Habitats(title, of), "habitats")
}

func (p drawn) Identify(a paint.Asked) paint.Drawn {
	var matches []string
	for _, m := range a.Matches {
		matches = append(matches, m.Name)
	}
	return p.said(p.Painter.Identify(a), "identify %s chosen %v, marked %d, page %d: %s", a.Group, a.Chosen, len(a.Marked), a.Page, strings.Join(matches, ", "))
}

func (p drawn) Compare(title string, of []application.Compared) paint.Drawn {
	var names []string
	for _, c := range of {
		names = append(names, c.Name)
	}
	return p.said(p.Painter.Compare(title, of), "compare %s", strings.Join(names, ", "))
}

func (p drawn) Journal(j application.Journal, page int, note string) paint.Drawn {
	return p.said(p.Painter.Journal(j, page, note), "journal %d rows, page %d: %s", len(j.Rows), page, note)
}

func (p drawn) Sighting(title, note string, s domain.Sighting) paint.Drawn {
	return p.said(p.Painter.Sighting(title, note, s), "sighting %s %s x%d sure %v at %q note %q ink %d and %d: %s",
		application.NameOf(s), s.Date.Format(time.DateOnly), s.Count, s.Sure, s.Place, s.Note, len(s.Ink[domain.CountField]), len(s.Ink[domain.PlaceField]), note)
}

// Jotted is drawn beside the frame, which says what was drawn whole.
func (p drawn) Jotted(frame *image.RGBA, f domain.Field, w ink.Words, part image.Rectangle) {
	p.Painter.Jotted(image.NewRGBA(frame.Rect), f, w, part)
}

func (p drawn) Writing(title, written string, board []keys.Key) paint.Drawn {
	return p.said(p.Painter.Writing(title, written, board), "writing %s %q", title, written)
}

// Pad draws notebooks as they are, their frames saying what was drawn.
func (p drawn) Pad() writing.Drawer { return pad{p.Painter.Pad(), p} }

type pad struct {
	writing.Drawer
	on drawn
}

func (p pad) Page(n *notebook.Notebook, l writing.Look) writing.Drawn {
	d := p.Drawer.Page(n, l)
	p.on.places.pad.Set(d.Spots)
	d.Frame = p.on.frame("notebook %s, %s, %d strokes, open %d, lower %v: %s",
		n.Title, n.Where(), len(n.Page().Layer().Strokes), l.Open, l.Lower, n.Note())
	return d
}

func (p pad) Part(frame *image.RGBA, n *notebook.Notebook, l writing.Look, part image.Rectangle) writing.Drawn {
	d := p.Drawer.Part(image.NewRGBA(frame.Rect), n, l, part)
	p.on.places.pad.Set(d.Spots)
	return d
}

func (p drawn) Article(r reading.Reading, l screens.StoryLayout, page int) paint.Drawn {
	return p.said(p.Painter.Article(r, l, page), "article %s %d/%d", r.Topic.Title, page, l.Pages())
}

func (p drawn) Menu(under *image.RGBA) *image.RGBA  { return p.frame("menu over %s", under.Pix) }
func (p drawn) About(screens.About) *image.RGBA     { return p.frame("about") }
func (p drawn) Licence(story.View, int) *image.RGBA { return p.frame("licence") }
func (p drawn) Choices(title string, labels []string, marked int) *image.RGBA {
	return p.frame("choose %s: %s, %d", title, strings.Join(labels, ", "), marked)
}

// journal is a store of sightings that can be made to panic.
type journal struct {
	testkit.Kept[[]domain.Sighting]
	boom bool
}

func (j *journal) Write(all []domain.Sighting) error {
	if j.boom {
		panic("journal bug")
	}
	return j.Kept.Write(all)
}

// rig is the app over the made-up guide and the tablet it runs on. Its stores
// may be changed only between a frame seen and the next tap.
type rig struct {
	t       *testing.T
	screen  *commonkit.Screen
	places  *places
	lib     *commonkit.Library
	web     *commonkit.Web
	state   *testkit.Kept[application.State]
	journal *journal
	books   *testkit.Notebooks
	table   *testkit.Table
	after   func(time.Duration) <-chan time.Time
	holds   commonkit.Holds
	log     *commonkit.Log
	done    chan struct{}
}

func newRig(t *testing.T) *rig {
	return &rig{t: t, screen: commonkit.NewScreen(surface.Portrait), places: &places{}, lib: commonkit.NewLibrary(), web: commonkit.NewWeb(),
		state: &testkit.Kept[application.State]{}, journal: &journal{}, books: &testkit.Notebooks{}, after: time.After, table: &testkit.Table{}, log: &commonkit.Log{}, done: make(chan struct{})}
}

// start runs the app until the test ends.
func (r *rig) start() {
	r.t.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		r.t.Fatal(err)
	}
	album := paint.NewAlbum(func(int) (image.Image, error) { return nil, errors.New("not drawn here") }, r.log)
	painter := func(g layout.Geometry) Painter { return drawn{paint.New(g, fonts, screens.About{}, album), r.places} }
	ctx, cancel := context.WithCancel(context.Background())
	a := New(Deps{
		Desk: application.Open(testkit.Guide(), application.Ports{State: r.state, Journal: r.journal, Notebooks: r.books, Copier: r.table, Log: r.log,
			Pick: func(int) (int, error) { return testkit.Swallow, nil }, Outlines: testkit.Outlines(),
			Now: func() time.Time { return time.Date(2026, time.December, 22, 9, 0, 0, 0, time.UTC) }}),
		Stock: reading.Stock{Source: r.web, Library: r.lib, Pictures: r.web, Log: r.log},
		Has:   paint.Has(fonts), Log: r.log,
		Painters: Painters{Landscape: painter(layout.Landscape), Portrait: painter(layout.Portrait)},
		Screen:   r.screen, After: r.after, Awake: r.holds.Hold,
	})
	go func() {
		defer close(r.done)
		a.Run(ctx)
	}()
	r.t.Cleanup(func() { cancel(); commonkit.Stopped(r.t, r.done) })
}

const firstPage = "front December, United Kingdom: Winter moth"

// opened is the app running, this month's page shown.
func opened(t *testing.T) *rig {
	r := newRig(t)
	r.start()
	r.sees(firstPage)
	return r
}

func (r *rig) sees(parts ...string) commonkit.Shown {
	r.t.Helper()
	return r.screen.Sees(r.t, parts...)
}

// does taps the place that does act on the frame showing.
func (r *rig) does(act paint.Act, at int) {
	r.t.Helper()
	r.screen.TapIn(r.places.Find(r.t, act, at))
}

// pens taps the place that does act on the notebook showing.
func (r *rig) pens(act writing.Act, at int) {
	r.t.Helper()
	r.screen.TapIn(r.places.pad.Find(r.t, act, at))
}

// chooses taps choice i of n on a list of choices; the one after the last is
// Back.
func (r *rig) chooses(i, n int) { r.screen.TapIn(layout.Portrait.ChoiceButtons(n)[i]) }

// menu opens the corner menu and taps a button of it.
func (r *rig) menu(button int) {
	r.t.Helper()
	r.does(paint.Menu, 0)
	r.sees("menu")
	r.screen.TapIn(layout.Portrait.Menu[button])
}

// types taps the key at each place on the keyboard showing.
func (r *rig) types(word string) {
	r.t.Helper()
	board := layout.Portrait.Keys
	for _, l := range word {
		for i, k := range board {
			if k.Types == string(l) {
				r.does(paint.Key, i)
				break
			}
		}
		r.sees(fmt.Sprintf("%q", word[:strings.IndexRune(word, l)+1]))
	}
}
