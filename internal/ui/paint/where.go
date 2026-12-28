package paint

import (
	"fmt"
	"image"
	"image/color"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/plot"
	"remarkablepro-common/ui/screens"

	"wildfolio/internal/application"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/theme"
)

// The maps of the page of where, which a spot's At names.
const (
	worldMap = iota
	europeMap
	whereMaps
)

const pageForm = "Page %d of %d"

// charted is a map of the page: its place and the part of the world on it.
func (p *Painter) charted(w application.Where, which int) (r image.Rectangle, m atlas.MapChart) {
	r, part := p.g.Where.World, application.World
	if which == europeMap {
		r, part = p.g.Where.Europe, application.Europe
	}
	m = w.Map
	m.Frame = part.On(part.Whole(), r.Dx(), r.Dy())
	return r, m
}

// OnMap is a map of the page of where and the pixel on it that a tap at a pixel
// of the frame is at.
func (p *Painter) OnMap(w application.Where, which int, at image.Point) (atlas.MapChart, image.Point) {
	r, m := p.charted(w, which)
	return m, at.Sub(r.Min)
}

// Where draws where a species is recorded (FR-070 to FR-078): the world, Europe
// closer, their key and a page of the countries. picked is the country tapped,
// told of by name with a thick line round it; empty for none (FR-092).
func (p *Painter) Where(w application.Where, page int, picked string) Drawn {
	s := p.sheet()
	s.names(w.Item, application.WhereTitle, s.g.Back().Min.X)
	s.Button(s.g.Back(), screens.BackLabel, false, Back, 0)
	for which := range whereMaps {
		r, m := p.charted(w, which)
		s.mapped(r, m, picked)
		s.Spot(r, Country, which)
	}
	s.closer(w)

	at := s.g.Where
	s.shades()
	next := s.Block(application.WhereNote, at.Words.At, at.Words.Room, layout.Close, at.Words.Lines, layout.ReadPx, canvas.Sans)
	x, right := at.Words.At.X, at.Words.At.X+at.Words.Room
	if w.Introduced != "" {
		const markX, up = 24, 18
		s.diamond(x+markX, next-up)
		s.Words(w.Introduced, image.Pt(x+layout.KeyText, next), at.Words.Room-layout.KeyText, layout.ReadPx, canvas.Sans)
		next += layout.Close
	}
	const above, under = 12, 16
	next += above
	// A long name takes the place of the heading over the numbers.
	end := s.Words(w.One(picked), image.Pt(x, next), at.Words.Room, layout.ReadPx, canvas.SansBold)
	if end+gap+s.TextWidth(application.CountHeading, layout.ReadPx, false) <= right {
		s.Text(application.CountHeading, right, next, layout.ReadPx, false, theme.Black, canvas.End)
	}
	s.countries(image.Rect(x, next+under, right, at.Turn.Min.Y), w.Countries, page)
	return s.done(screens.NoControl, w.Credit)
}

// mapped draws a map, each country in the shade of its records.
func (s *sheet) mapped(r image.Rectangle, m atlas.MapChart, picked string) {
	const border, edge = 2, 4
	lands := plot.Countries(s.Canvas, r, m.Frame, m.Outlines, border, func(code string) color.RGBA { return theme.Shades.Counted(m.Counts[code]) })
	for _, l := range lands {
		if picked != "" && l.Code == picked {
			plot.Encircle(s.Canvas, r, l)
		}
	}
	s.Panel(r, 0, edge, nil, theme.Black)
}

// closer draws the line on the world round what the map of Europe shows.
func (s *sheet) closer(w application.Where) {
	const wide = 4
	r, world := s.p.charted(w, worldMap)
	_, europe := s.p.charted(w, europeMap)
	shown := func(x, y float64) geography.Place { return europe.Place(x, y) }
	x0, y0 := world.Pixel(shown(0, 0))
	x1, y1 := world.Pixel(shown(float64(europe.Width), float64(europe.Height)))
	x0, x1, y0, y1 = x0+float64(r.Min.X), x1+float64(r.Min.X), y0+float64(r.Min.Y), y1+float64(r.Min.Y)
	screens.Dashed(s.Canvas, line{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}, {x0, y0}}, wide, screens.Dashes{On: 14, Off: 10}, theme.Black)
}

// shades draws the key of the maps.
func (s *sheet) shades() {
	const edge = 3
	at := s.g.Where.Key
	x := at[0].X
	for i, t := range theme.Shades {
		from := image.Pt(x, at[0].Y)
		if len(at) > 1 {
			from = at[i]
		}
		s.Panel(screens.Rect(from.X, from.Y, layout.KeySide, layout.KeySide), 0, edge, t.Col, theme.Black)
		x = s.Words(t.Words, from.Add(image.Pt(layout.KeyText, layout.KeyDrop)), s.g.Right()-from.X-layout.KeyText, layout.ReadPx, canvas.Sans) + layout.KeyApart
	}
}

// countries draws a page of the list in r with the arrows that turn it beneath
// (FR-074).
func (s *sheet) countries(r image.Rectangle, of []application.Country, page int) {
	at := s.g.Where
	down := r.Dy() / layout.WhereRow
	wide := (r.Dx() - (at.Columns-1)*layout.WhereColumn) / at.Columns
	per := down * at.Columns
	page, pages := held(page, len(of), per)
	from, to := screens.OnPage(len(of), per, page)
	for i, c := range of[from:to] {
		s.country(screens.Rect(r.Min.X+i/down*(wide+layout.WhereColumn), r.Min.Y+i%down*layout.WhereRow, wide, layout.WhereRow), c)
	}
	if pages == 1 {
		return
	}
	turn := at.Turn
	if page > 0 {
		s.Arrow(image.Rect(turn.Min.X, turn.Min.Y, turn.Min.X+layout.WhereArrow, turn.Max.Y), -1, true, Turn, page-1)
	}
	if page < pages-1 {
		s.Arrow(image.Rect(turn.Max.X-layout.WhereArrow, turn.Min.Y, turn.Max.X, turn.Max.Y), 1, true, Turn, page+1)
	}
	s.Text(fmt.Sprintf(pageForm, page+1, pages), turn.Min.X+turn.Dx()/2, turn.Min.Y+turn.Dy()/2+screens.LabelDrop(layout.ReadPx), layout.ReadPx, false, theme.Black, canvas.Middle)
}

// country draws a country in a row: its shade, its name and its number, with
// the diamond between where the plant was introduced (FR-075).
func (s *sheet) country(r image.Rectangle, c application.Country) {
	const (
		edge           = 3
		shadeY, shadeH = 14, 44
		baseline       = 55
		line           = 4 // from the row's foot
		apart          = 14
		mark, markY    = 32, 36 // from the number to the middle of the diamond
	)
	s.Panel(screens.Rect(r.Min.X, r.Min.Y+shadeY, layout.KeySide, shadeH), 0, edge, theme.Shades.Counted(c.Records), theme.Black)
	number := r.Max.X - s.TextWidth(c.Count, layout.ReadPx, true)
	s.Text(c.Count, r.Max.X, r.Min.Y+baseline, layout.ReadPx, true, theme.Black, canvas.End)
	end := number - apart
	if c.Introduced {
		s.diamond(number-mark, r.Min.Y+markY)
		end -= mark + apart
	}
	x := r.Min.X + layout.KeyText
	s.Words(c.Name, image.Pt(x, r.Min.Y+baseline), end-x, layout.ReadPx, canvas.Sans)
	s.Fill(image.Rect(r.Min.X, r.Max.Y-line, r.Max.X, r.Max.Y-line+listEdge), theme.Idle)
}
