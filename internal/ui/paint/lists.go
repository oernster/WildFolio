package paint

import (
	"image"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/screens"

	"wildfolio/internal/application"
	"wildfolio/internal/domain"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/theme"
)

const (
	listEdge  = 2
	thisMonth = 8 // the edge of the month the reader came from
	rowInset  = 10
)

// List draws a page of a group's or a habitat's species (FR-014, FR-017).
// group has its sign in the head; empty for none.
func (p *Painter) List(title string, group domain.Group, items []application.Item, page, marked int) Drawn {
	s := p.sheet()
	s.head(title, group, s.g.Right())
	page, pages := held(page, len(items), len(s.g.Rows))
	s.rows(s.g.Rows, items, page)
	s.pageBar(page, pages, screens.BackLabel)
	return s.done(marked, application.FrontCredit)
}

// Find draws the search: what has been typed, what it found, else none and the
// keyboard (FR-018, FR-019).
func (p *Painter) Find(title, typed string, items []application.Item, none string, page, marked int) Drawn {
	s := p.sheet()
	s.head(title, "", s.g.Right())
	keys.Typed(s.Canvas, s.g.Typed, typed, layout.HeadPx)
	page, pages := held(page, len(items), len(s.g.Found))
	s.rows(s.g.Found, items, page)
	if none != "" {
		first := s.g.Found[0]
		s.warn(none, image.Pt(first.Min.X, first.Min.Y+layout.Step), first.Dx(), 2)
	}
	s.board(s.g.Keys)
	s.pageBar(page, pages, screens.BackLabel)
	return s.done(marked, application.FrontCredit)
}

func (s *sheet) board(board []keys.Key) {
	keys.Draw(s.Canvas, board)
	for i, k := range board {
		s.Spot(k.Box, Key, i)
	}
}

// rows draws a page's species in the places rows.
func (s *sheet) rows(rows []image.Rectangle, items []application.Item, page int) {
	from, to := screens.OnPage(len(items), len(rows), page)
	for i, it := range items[from:to] {
		s.species(rows[i], it)
	}
}

// species draws a species in a row: its picture, its names and its year.
func (s *sheet) species(r image.Rectangle, it application.Item) {
	const (
		textX   = 290
		barTop  = 24
		barFoot = 54
	)
	yearW := r.Dx() / 4 // the longest names need the rest
	years := image.Rect(r.Max.X-yearW, r.Min.Y+barTop, r.Max.X, r.Max.Y-barFoot)
	s.rowPicture(r, it)
	s.rowNames(r, it, textX, years.Min.X-rowInset)
	s.bars(years, it)
	s.underline(r)
	s.Spot(r, Species, it.At)
}

// rowPicture draws a species' picture at the left of a row.
func (s *sheet) rowPicture(r image.Rectangle, it application.Item) {
	const wide = 260
	s.picture(it.Key, screens.Rect(r.Min.X, r.Min.Y+rowInset, wide, r.Dy()-rowInset-rowInset), false)
}

// rowNames draws a species' names in a row, from its left edge up to end.
func (s *sheet) rowNames(r image.Rectangle, it application.Item, from, end int) {
	const nameY, latinY = 78, 146
	room := end - r.Min.X - from
	s.name(it.Name, r.Min.Add(image.Pt(from, nameY)), room, 1)
	s.Words(it.Scientific, r.Min.Add(image.Pt(from, latinY)), room, layout.ReadPx, canvas.SerifItalic)
}

// name draws a species' name in most lines of room, smaller when one line at
// its full size is not enough; it answers the next baseline.
func (s *sheet) name(words string, at image.Point, room, most int) int {
	px := layout.HeadPx
	if s.StyledWidth(words, px, canvas.SerifBold) > room {
		px = layout.ReadPx
	}
	return s.Block(words, at, room, layout.Step, most, px, canvas.SerifBold)
}

func (s *sheet) underline(r image.Rectangle) {
	s.Fill(image.Rect(r.Min.X, r.Max.Y-listEdge, r.Max.X, r.Max.Y), theme.Idle)
}

// Year draws the twelve months with their first highlights, the one the
// reader came from in a heavier edge (FR-009).
func (p *Painter) Year(title string, months [domain.Year]application.MonthNames, from domain.Month) Drawn {
	const pad, nameY = 24, 70
	s := p.sheet()
	s.head(title, "", s.g.Back().Min.X)
	s.Button(s.g.Back(), screens.BackLabel, false, Back, 0)
	for m, r := range s.g.Months {
		edge := float64(listEdge)
		if domain.Month(m) == from {
			edge = thisMonth
		}
		s.Panel(r, 0, edge, theme.White, theme.Black)
		at := r.Min.Add(image.Pt(pad, nameY))
		s.Words(months[m].Name, at, r.Dx()-pad-pad, layout.HeadPx, canvas.SerifBold)
		at.Y += layout.Step
		for _, name := range months[m].Three {
			at.Y = screens.Lines(s.Canvas, name, at.X, at.Y, layout.Step, r.Dx()-pad-pad, min(at.Y+layout.Step, r.Max.Y-pad), layout.ReadPx, canvas.Sans)
		}
		s.Spot(r, OneMonth, m)
	}
	return s.done(screens.NoControl, application.FrontCredit)
}

// tileName draws a tile's box and its name; it answers the room over that.
func (s *sheet) tileName(r image.Rectangle, name string) image.Rectangle {
	const up, pad, most = 30, 16, 2
	s.Panel(r, 0, listEdge, theme.White, theme.Black)
	lines := s.Wrapped(name, r.Dx()-pad, most, layout.HeadPx, canvas.SerifBold)
	y := r.Max.Y - up - (len(lines)-1)*layout.Step
	for i, l := range lines {
		s.StyledText(l, r.Min.X+r.Dx()/2, y+i*layout.Step, layout.HeadPx, canvas.SerifBold, theme.Black, canvas.Middle)
	}
	return image.Rect(r.Min.X+pad, r.Min.Y+pad, r.Max.X-pad, y-layout.HeadPx)
}

// Groups draws the groups to choose from for Identify (FR-023).
func (p *Painter) Groups(title string) Drawn {
	s := p.sheet()
	s.head(title, "", s.g.Right())
	for i, r := range s.g.Groups {
		g := domain.Groups[i]
		room := s.tileName(r, application.GroupName(g))
		side := min(room.Dx(), room.Dy())
		s.sign(g, screens.Rect(room.Min.X+(room.Dx()-side)/2, room.Min.Y+(room.Dy()-side)/2, side, side))
		s.Spot(r, Group, i)
	}
	return s.done(layout.NavIdentify, application.GuessCredit)
}

// Habitats draws the habitats to choose from, each with the picture of a
// species found there (FR-017).
func (p *Painter) Habitats(title string, of []application.Place) Drawn {
	s := p.sheet()
	s.head(title, "", s.g.Right())
	for i, r := range s.g.Habitats {
		room := s.tileName(r, of[i].Name)
		if of[i].Any {
			s.picture(of[i].Key, room, false)
		}
		s.Spot(r, Habitat, i)
	}
	return s.done(layout.NavHabitats, application.FrontCredit)
}
