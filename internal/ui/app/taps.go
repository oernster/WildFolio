package app

import (
	"context"
	"image"
	"slices"

	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/spots"

	"wildfolio/internal/application"
	"wildfolio/internal/domain"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/paint"
)

// tap answers a tap; gone reports that the run is over. A tap on nothing is
// ignored.
func (a *App) tap(ctx context.Context, at image.Point) (gone bool) {
	a.guard(a.boxes.Lift)
	s, ok := a.spot(at)
	if !ok {
		return false
	}
	if s.Act == paint.Menu {
		a.boxes.Aside(func() { gone = a.menu(ctx, a.over(ctx)) })
	} else {
		faulted := true
		a.guard(func() { gone, faulted = a.answer(ctx, s, at), false })
		if faulted {
			return false // the screen that says so stays
		}
	}
	if !gone {
		a.draw(ctx)
	}
	return gone
}

// spot is the place drawn at a pixel. The controls along the foot and the menu
// answer a little beyond their edges too.
func (a *App) spot(at image.Point) (paint.Spot, bool) {
	return spots.Hit(a.spots, at, func(act paint.Act) bool { return act == paint.Go || act == paint.Menu })
}

// answer does what a tap asks.
func (a *App) answer(ctx context.Context, s paint.Spot, at image.Point) (gone bool) {
	v := a.top()
	v.note = ""
	switch s.Act {
	case paint.Go:
		a.navigate(s.At)
	case paint.Back:
		a.back()
	case paint.Turn:
		v.page = s.At
	case paint.Month:
		v.month = v.month.Next(s.At)
	case paint.TheYear:
		a.push(view{kind: onYear, month: v.month})
	case paint.OneMonth:
		a.home(domain.Month(s.At))
	case paint.Region:
		return a.region(ctx)
	case paint.Group:
		k := onGroup
		if v.kind == onGroups {
			k = onIdentify
		}
		a.push(view{kind: k, at: s.At})
	case paint.Habitat:
		a.push(view{kind: onHabitat, at: s.At})
	case paint.Species:
		a.species(s.At)
	case paint.Any:
		a.species(a.d.Desk.AnySpecies())
	case paint.Bookmarks:
		a.push(view{kind: onBookmarks})
	case paint.Keep:
		v.note = a.d.Desk.Bookmark(s.At)
	case paint.Forget:
		v.note = a.d.Desk.Forget(s.At)
	case paint.Where:
		a.push(view{kind: onWhere, at: s.At})
	case paint.Country:
		w := a.d.Desk.Where(v.at)
		v.picked = a.d.Desk.CountryAt(a.painter().OnMap(w, s.At, at))
	case paint.Read:
		a.read(ctx, s.At)
	case paint.Alike:
		a.push(view{kind: onCompare, compare: append([]int{s.At}, a.d.Desk.Guide.Alike(s.At)...)})
	case paint.Option, paint.Mark, paint.Compare, paint.Clear, paint.ClearLast:
		a.identify(v, s)
	case paint.Key:
		a.key(v, s.At)
	default:
		return a.journal(ctx, v, s)
	}
	return false
}

// navigate answers a control along the foot: each screen starts afresh with
// the front page before it.
func (a *App) navigate(control int) {
	a.home(a.d.Desk.ThisMonth())
	switch control {
	case layout.NavFind:
		a.push(view{kind: onFind})
	case layout.NavIdentify:
		a.push(view{kind: onGroups})
	case layout.NavHabitats:
		a.push(view{kind: onHabitats})
	case layout.NavJournal:
		a.push(view{kind: onJournal})
	}
}

// back leaves the screen showing. What was written goes into its sighting.
func (a *App) back() {
	left := *a.top()
	a.pop()
	if left.kind == onWriting {
		s := &a.top().sighting
		f := domain.Field(left.at)
		switch {
		case left.writing == paint.Note:
			s.Note = left.typed
		case left.typed != "" || f != domain.CountField: // no number typed changes nothing
			*s = s.Typing(f, left.typed)
		}
	}
}

// species opens a species' page, else gives the sighting being changed its
// species.
func (a *App) species(i int) {
	if a.top().kind == onPick {
		a.pop()
		v := a.top()
		v.sighting = v.sighting.Of(a.d.Desk.Guide.Species[i])
		return
	}
	a.fetcher.Forget()
	a.push(view{kind: onSpecies, at: i})
}

// identify answers the questions and what is done with the matches (FR-023 to
// FR-028).
func (a *App) identify(v *view, s paint.Spot) {
	g := domain.Groups[v.at]
	switch s.Act {
	case paint.Option:
		n := s.At
		for _, q := range application.Questions(g, v.chosen) {
			if n < len(q.Options) {
				v.chosen = application.Choose(g, v.chosen, q.Options[n])
				break
			}
			n -= len(q.Options)
		}
	case paint.Mark:
		if i := slices.Index(v.marked, s.At); i >= 0 {
			v.marked = slices.Delete(v.marked, i, i+1)
		} else if len(v.marked) < domain.MostCompared {
			v.marked = append(v.marked, s.At)
		}
		return
	case paint.Compare:
		a.push(view{kind: onCompare, compare: slices.Clone(v.marked)})
		return
	case paint.Clear:
		v.chosen = nil
	case paint.ClearLast:
		v.chosen = v.chosen[:len(v.chosen)-1]
	}
	// The matches are others now.
	v.page, v.marked = 0, nil
}

// key answers a key of the keyboard showing.
func (a *App) key(v *view, at int) {
	if v.kind == onWriting {
		k, enters := a.board(v)[at], application.Written
		if counts(v) {
			enters = application.Counted
		}
		v.typed = enters(v.typed, types(k), k.Does == keys.Delete)
		return
	}
	k := a.painter().Geometry().Keys[at]
	v.typed, v.page = application.Sought(v.typed, types(k), k.Does == keys.Delete), 0
}

// board is what v is typed on: digits for a number.
func (a *App) board(v *view) []keys.Key {
	g := a.painter().Geometry()
	if counts(v) {
		return g.Digits
	}
	return g.Letters
}

func counts(v *view) bool {
	return v.writing == paint.TypeIn && domain.Field(v.at) == domain.CountField
}

// types is what a key enters.
func types(k keys.Key) string {
	if k.Does == keys.Space {
		return " "
	}
	return k.Types
}

// region offers the regions (FR-010).
func (a *App) region(ctx context.Context) (gone bool) {
	desk := a.d.Desk
	c := a.session().Choose(ctx, application.RegionTitle, application.RegionNames(), int(desk.Region()))
	if c >= 0 {
		desk.SetRegion(domain.Region(c))
	}
	return c == screens.Gone
}

// journal answers the journal and a sighting (FR-030 to FR-038).
func (a *App) journal(ctx context.Context, v *view, s paint.Spot) (gone bool) {
	desk, sighting := a.d.Desk, &v.sighting
	switch s.Act {
	case paint.Saw:
		a.push(view{kind: onSighting, sighting: desk.NewSighting(s.At)})
	case paint.Add:
		a.push(view{kind: onSighting, sighting: desk.NewSighting(-1)})
	case paint.Entry:
		a.push(view{kind: onSighting, sighting: desk.Journal().Rows[s.At].Sighting})
	case paint.Name:
		a.push(view{kind: onPick})
	case paint.TypeIn:
		to := view{kind: onWriting, writing: paint.TypeIn, at: s.At, typed: sighting.Place}
		if counts(&to) {
			to.typed = "" // a number is typed afresh
		}
		a.push(to)
	case paint.ClearIn:
		*sighting = sighting.Cleared(domain.Field(s.At))
	case paint.Note:
		a.push(view{kind: onWriting, writing: paint.Note, typed: sighting.Note})
	case paint.Write:
		return a.write(ctx, v)
	case paint.Day:
		sighting.Date = sighting.Date.AddDays(s.At)
	case paint.MonthOn:
		sighting.Date = sighting.Date.AddMonths(s.At)
	case paint.YearOn:
		sighting.Date = sighting.Date.AddMonths(s.At * domain.Year)
	case paint.Certain, paint.Unsure:
		sighting.Sure = s.Act == paint.Certain
	case paint.Save:
		a.finish(desk.Save(*sighting))
	case paint.Remove:
		var c int
		a.boxes.Aside(func() {
			c = a.session().Choose(ctx, application.RemoveQuestion(*sighting), []string{desk.RemoveLabel(*sighting)}, screens.NoControl)
		})
		if c == 0 {
			a.finish(desk.Remove(*sighting))
		}
		return c == screens.Gone
	case paint.Copy:
		c := a.session().Choose(ctx, application.CopyTitle, application.CopyChoices[:], screens.NoControl)
		if c >= 0 {
			v.note = desk.Copy(c == application.CopyWithPlaces)
		}
		return c == screens.Gone
	}
	return false
}

// finish leaves a sighting once it is done with; else it stays as it was
// entered. note says which.
func (a *App) finish(note string, done bool) {
	if done {
		a.pop()
	}
	a.top().note = note
}

// menu shows the corner menu over a page and does what was chosen (FR-041).
func (a *App) menu(ctx context.Context, over screens.Over) (gone bool) {
	c, _ := over(a.session()).MenuWith(ctx, a.d.Info, layout.MenuAbout, layout.MenuLicence, nil, nil)
	if c == layout.MenuClose {
		a.d.Log.Printf("closed from the menu")
	}
	return c == screens.Gone || c == layout.MenuClose
}
