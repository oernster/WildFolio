// Package app is the guide's run loop: it draws what is showing in the layout
// the tablet is held in, answers taps from the places the frame was drawn with
// and has the articles asked for fetched beside it.
package app

import (
	"context"
	"fmt"
	"image"
	"time"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/reader"
	"remarkablepro-common/ui/screens"

	"wildfolio/internal/application"
	"wildfolio/internal/domain"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/paint"
)

// InternalFault titles the screen that says the app itself failed.
const InternalFault = "WildFolio hit a problem"

// Painter draws the guide's frames in one layout.
type Painter interface {
	screens.Drawer
	Geometry() layout.Geometry
	Message(title, detail string) paint.Drawn

	Front(f application.Front) paint.Drawn
	Year(title string, months [domain.Year]application.MonthNames, from domain.Month) paint.Drawn
	Species(p application.Page, says string) paint.Drawn
	List(title string, group domain.Group, items []application.Item, page, marked int) paint.Drawn
	Find(title, typed string, items []application.Item, none string, page, marked int) paint.Drawn
	Groups(title string) paint.Drawn
	Habitats(title string, of []application.Place) paint.Drawn
	Identify(a paint.Asked) paint.Drawn
	Compare(title string, of []application.Compared) paint.Drawn
	Journal(j application.Journal, page int, note string) paint.Drawn
	Sighting(title, note string, s domain.Sighting) paint.Drawn
	// Jotted draws part of a field's box again on a frame drawn before.
	Jotted(frame *image.RGBA, f domain.Field, s domain.Sighting, part image.Rectangle)
	Writing(title, written string, board []keys.Key) paint.Drawn

	Notebook(n *application.Notebook, l paint.Look) paint.Drawn
	// NotebookPart draws part of a notebook again on a frame drawn before.
	NotebookPart(frame *image.RGBA, n *application.Notebook, l paint.Look, part image.Rectangle) paint.Drawn
	// Around is every pixel what is selected takes with its buttons.
	Around(n *application.Notebook, l paint.Look) image.Rectangle

	Lay(v story.View) screens.StoryLayout
	Article(r reading.Reading, l screens.StoryLayout, page int) paint.Drawn
}

// Painters are the painters for both layouts (FR-042).
type Painters struct{ Landscape, Portrait Painter }

// For is the painter for layout l.
func (p Painters) For(l surface.Layout) Painter {
	if l == surface.Portrait {
		return p.Portrait
	}
	return p.Landscape
}

// Deps are the collaborators the composition root hands over.
type Deps struct {
	Desk  *application.Desk
	Stock reading.Stock
	// Has reports whether the font has a letter.
	Has      func(rune) bool
	Log      application.Logger
	Painters Painters
	Screen   Screen
	// After waits; time.After in production.
	After func(time.Duration) <-chan time.Time
	// Awake keeps the tablet from sleeping until release is called.
	Awake func() (release func())
	Info  screens.Info
}

// kind is what a view shows.
type kind int

const (
	onFront kind = iota
	onYear
	onSpecies
	onGroup
	onHabitat
	onFind
	onPick // the search for a sighting's species
	onGroups
	onHabitats
	onIdentify
	onCompare
	onJournal
	onSighting
	onWriting
	onNotebook
	onArticle
)

// view is a screen with all it needs to be drawn again as it was left.
type view struct {
	kind kind
	page int
	note string // said until the next tap
	// at is the species, the group or the habitat shown, else the field typed.
	at    int
	month domain.Month
	typed string

	chosen  []domain.Choice
	marked  []int
	compare []int

	sighting domain.Sighting
	writing  paint.Act // TypeIn the field At or Note
}

// App runs one session. Only the run loop's goroutine touches it; the work
// beside the loop answers through channels.
type App struct {
	d Deps
	// views are the screens the reader came through, the one showing last.
	views []view
	spots []paint.Spot
	// book is the notebook being written in; nil when none is.
	book *open
	// jots is the sighting showing; nil when none is.
	jots *jotting
	// wields says that the pen writes rather than taps.
	wields bool

	pictures *reader.Loader
	article  reader.Article
	fetcher  *reader.Fetcher
}

// New builds the run loop, opening on this month (FR-001).
func New(d Deps) *App {
	read := func(ctx context.Context, w reader.Want) (image.Image, error) {
		return d.Stock.Pictures.Picture(ctx, w.Link)
	}
	a := &App{d: d, pictures: reader.NewLoader(read, d.Awake, d.Log), fetcher: reader.NewFetcher(d.Stock, d.Awake, d.Log)}
	a.home(d.Desk.ThisMonth())
	return a
}

// home shows the front page of a month with nothing to go back to.
func (a *App) home(m domain.Month) { a.views = []view{{kind: onFront, month: m}} }

func (a *App) top() *view { return &a.views[len(a.views)-1] }

func (a *App) push(v view) { a.views = append(a.views, v) }

// pop goes back to what was showing before. The front page is never left.
func (a *App) pop() { a.views = a.views[:max(1, len(a.views)-1)] }

// Run shows the guide until ctx ends, the window closes or the menu closes it.
func (a *App) Run(ctx context.Context) {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	defer func() {
		if a.book != nil {
			a.flush()
		}
	}()
	a.draw(ctx)
	for {
		on := a.waiting()
		select {
		case <-ctx.Done():
			return
		case <-a.d.Screen.Closed():
			return
		case <-a.d.Screen.Turns():
			a.draw(ctx)
		case f := <-a.fetcher.Fetched():
			a.tookArticle(ctx, f)
		case b := <-a.pictures.Loaded():
			a.tookPictures(ctx, b)
		case <-on.still:
			a.guard(a.held)
		case <-on.unsaved:
			a.save()
		case <-on.settling:
			a.guard(a.settle)
		case err := <-on.saving:
			a.guard(func() { a.saved(err) })
		case n := <-a.d.Screen.Hands():
			a.guard(func() { a.hand(n) })
		case p := <-a.d.Screen.Pens():
			gone := false
			if a.guard(func() { gone = a.pen(ctx, p) }); gone {
				return
			}
		case p := <-a.d.Screen.Taps():
			if a.tap(ctx, p) {
				return
			}
		}
	}
}

// draw shows what is showing in the layout the screen is in.
func (a *App) draw(ctx context.Context) {
	a.guard(func() {
		a.lift()
		jots := a.top().kind == onSighting
		a.colours()
		a.wield(jots || a.book != nil)
		a.jots = nil
		if jots {
			a.jots = &jotting{layout: a.painter().Geometry()}
		}
		d := a.frame(ctx)
		a.show(d)
		if a.book != nil {
			a.showing(d)
		} else if jots {
			a.jots.frame = d.Frame
		}
	})
}

func (a *App) show(d paint.Drawn) {
	a.spots = d.Spots
	a.session().Show(d.Frame)
}

// frame is the view showing, drawn.
func (a *App) frame(ctx context.Context) paint.Drawn {
	p, desk, v := a.painter(), a.d.Desk, a.top()
	switch v.kind {
	case onYear:
		return p.Year(application.YearTitle, desk.Year(), v.month)
	case onSpecies:
		pg := desk.Page(v.at)
		says := v.note
		if says == "" {
			says = a.fetcher.Says(pg.Article)
		}
		return p.Species(pg, says)
	case onGroup:
		g := domain.Groups[v.at]
		return p.List(application.GroupName(g), g, desk.Group(g), v.page, screens.NoControl)
	case onHabitat:
		h := domain.Habitats[v.at]
		return p.List(application.Capital(application.HabitatName(h)), "", desk.Habitat(h), v.page, layout.NavHabitats)
	case onFind, onPick:
		title, marked := application.FindTitle, layout.NavFind
		if v.kind == onPick {
			title, marked = application.PickTitle, layout.NavJournal
		}
		found, none := desk.Find(v.typed)
		return p.Find(title, v.typed, found, none, v.page, marked)
	case onGroups:
		return p.Groups(application.IdentifyTitle)
	case onHabitats:
		return p.Habitats(application.HabitatsTitle, desk.Places())
	case onIdentify:
		g := domain.Groups[v.at]
		return p.Identify(paint.Asked{
			Group: g, Questions: application.Questions(g, v.chosen), Matches: desk.Matches(g, v.chosen),
			Marked: v.marked, Chosen: len(v.chosen) > 0, Page: v.page,
		})
	case onCompare:
		return p.Compare(application.CompareTitle, desk.Compare(v.compare))
	case onJournal:
		return p.Journal(desk.Journal(), v.page, v.note)
	case onSighting:
		return p.Sighting(application.SightingTitle, v.note, v.sighting)
	case onWriting:
		title := application.NoteField
		if v.writing == paint.TypeIn {
			title = application.FieldNames[v.at]
		}
		return p.Writing(title, v.typed, a.board(v))
	case onNotebook:
		return p.Notebook(a.book.n, a.book.look)
	case onArticle:
		v.page = a.article.Turn(ctx, a.pictures, nil, a.d.Screen.Layout(), p.Lay, v.page)
		return p.Article(a.article.Reading, a.article.Laid, v.page)
	}
	return p.Front(desk.Front(v.month))
}

// painter is the painter for the layout the screen is in now.
func (a *App) painter() Painter { return a.d.Painters.For(a.d.Screen.Layout()) }

// session runs the shared screens on this app's screen.
func (a *App) session() screens.Session {
	return screens.Session{
		Screen: a.d.Screen, Drawer: func() screens.Drawer { return a.painter() },
		After: a.d.After, Guard: a.guard, Log: a.d.Log,
	}
}

// guard runs work, turning a panic into a log line and a screen that says so.
func (a *App) guard(work func()) {
	defer func() {
		if p := recover(); p != nil {
			a.fault(fmt.Sprint(p))
		}
	}()
	work()
}

func (a *App) fault(detail string) {
	a.d.Log.Printf("panic: %s", detail)
	if a.book != nil {
		a.book.frame = nil
	}
	if a.jots != nil {
		a.jots = &jotting{inking: inking{quick: a.jots.quick}}
	}
	a.show(a.painter().Message(InternalFault, detail))
}
