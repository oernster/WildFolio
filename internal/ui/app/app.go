// Package app is the guide's run loop: it draws what is showing in the layout
// the tablet is held in, answers taps from the places the frame was drawn with
// and has the articles asked for fetched beside it.
package app

import (
	"context"
	"fmt"
	"image"
	"time"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/reading"
	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/reader"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/writing"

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
	Where(w application.Where, page int, picked string) paint.Drawn
	// OnMap is a map of that page and the pixel on it a tap on the frame is at.
	OnMap(w application.Where, which int, at image.Point) (atlas.MapChart, image.Point)
	Bookmarks(items []application.Item, page int, note string) paint.Drawn
	List(title string, group domain.Group, items []application.Item, page, marked int) paint.Drawn
	Find(title, typed string, items []application.Item, none string, page, marked int) paint.Drawn
	Groups(title string) paint.Drawn
	Habitats(title string, of []application.Place) paint.Drawn
	Identify(a paint.Asked) paint.Drawn
	Compare(title string, of []application.Compared) paint.Drawn
	Journal(j application.Journal, page int, note string) paint.Drawn
	Sighting(title, note string, s domain.Sighting) paint.Drawn
	// Jotted draws part of a field's box again on a frame drawn before.
	Jotted(frame *image.RGBA, f domain.Field, w ink.Words, part image.Rectangle)
	Writing(title, written string, board []keys.Key) paint.Drawn

	// Pad draws the notebooks.
	Pad() writing.Drawer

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
	Screen   writing.Screen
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
	onWhere
	onBookmarks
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
	// picked is the country tapped on the maps; empty for none.
	picked string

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
	// boxes are those of the sighting showing, written in with the pen.
	boxes *writing.Boxes

	pictures *reader.Loader
	article  reader.Article
	fetcher  *reader.Fetcher
	shown    screens.Showing // the page the menu opens over
}

// New builds the run loop, opening on this month (FR-001).
func New(d Deps) *App {
	read := func(ctx context.Context, w reader.Want) (image.Image, error) {
		return d.Stock.Pictures.Picture(ctx, w.Link)
	}
	a := &App{
		d: d, pictures: reader.NewLoader(read, d.Awake, d.Log), fetcher: reader.NewFetcher(d.Stock, d.Awake, d.Log),
		boxes: writing.NewBoxes(d.Screen, d.After, d.Log),
	}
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
	a.draw(ctx)
	for {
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
		case <-a.boxes.Settling:
			a.guard(a.boxes.Settle)
		case <-a.d.Screen.Hands(): // they undo in a notebook alone
		case p := <-a.d.Screen.Pens():
			taps := false
			if a.guard(func() { taps = a.boxes.Pen(p) }); taps && a.tap(ctx, p.At) {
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
		a.boxes.Turn(a.jots())
		d := a.frame(ctx)
		a.show(d)
		a.boxes.Shown(d.Frame)
	})
}

func (a *App) show(d paint.Drawn) {
	a.spots = d.Spots
	a.shown.Show(a.session(), d.Frame)
}

// over is the menu over the view showing. The boxes on it are left as they are, since the
// pen taps on the menu.
func (a *App) over(ctx context.Context) screens.Over {
	return a.shown.Over(func() { a.guard(func() { a.show(a.frame(ctx)) }) })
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
	case onWhere:
		return p.Where(desk.Where(v.at), v.page, v.picked)
	case onBookmarks:
		return p.Bookmarks(desk.Bookmarks(), v.page, v.note)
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
	a.boxes.Fault()
	a.show(a.faulted(detail))
}

// faulted logs that the app itself failed and draws the screen that says so.
func (a *App) faulted(detail string) paint.Drawn {
	a.d.Log.Printf("panic: %s", detail)
	return a.painter().Message(InternalFault, detail)
}
