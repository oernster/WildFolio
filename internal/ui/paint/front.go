package paint

import (
	"image"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"wildfolio/internal/application"
	"wildfolio/internal/domain"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/theme"
)

// Front draws the front page of a month (FR-002 to FR-008).
func (p *Painter) Front(f application.Front) Drawn {
	s := p.sheet()
	at := s.g.Front
	s.masthead(f)
	for _, r := range at.Rules {
		s.rule(r)
	}
	for i, g := range domain.Groups {
		s.tile(at.Tiles[i], application.GroupName(g), func(r image.Rectangle) { s.sign(g, r) })
		s.Spot(at.Tiles[i], Group, i)
	}
	last := at.Tiles[len(domain.Groups)]
	s.tile(last, application.AnyName, s.dieSign)
	s.Spot(last, Any, 0)
	for i, it := range f.Items {
		switch rest := i - 1; {
		case i == 0:
			s.lead(at.Lead, it)
		case rest < len(at.Cards):
			s.card(at.Cards[rest], it)
		case rest-len(at.Cards) < len(at.Lines):
			s.short(at.Lines[rest-len(at.Cards)], it)
		}
	}
	return s.done(layout.NavHome, application.FrontCredit)
}

// masthead draws the app's name over the month and the region.
func (s *sheet) masthead(f application.Front) {
	at, mid := s.g.Front, s.g.Width/2
	if s.p.icon != nil {
		size := s.p.icon.Bounds().Size()
		s.Picture(s.p.icon, screens.Rect(at.Mark.Min.X+(at.Mark.Dx()-size.X)/2, at.Mark.Min.Y+(at.Mark.Dy()-size.Y)/2, size.X, size.Y))
	}
	s.StyledText(s.p.about.Title, mid, at.NameY, layout.AppPx, canvas.SerifBold, theme.Black, canvas.Middle)
	s.StyledText(application.Subtitle, mid, at.TagY, layout.ReadPx, canvas.SerifItalic, theme.Black, canvas.Middle)

	baseline := at.Month.Min.Y + at.Month.Dy()/2 + screens.LabelDrop(layout.ReadPx)
	s.Arrow(at.Earlier, -1, true, Month, -1)
	s.Text(f.Month, at.Month.Min.X+at.Month.Dx()/2, baseline, layout.ReadPx, true, theme.Black, canvas.Middle)
	s.Spot(at.Month, TheYear, 0)
	s.Arrow(at.Later, 1, true, Month, 1)

	s.keep(at.Bookmarks, application.BookmarksTitle, false, Bookmarks, 0)

	const side, tall, apart = 40, 24, 56
	x, y := at.Region.Max.X, at.Region.Min.Y+at.Region.Dy()/2
	s.Text(f.Region, x-apart, baseline, layout.ReadPx, false, theme.Black, canvas.End)
	s.Polygon([][2]float64{{float64(x - side), float64(y - tall/2)}, {float64(x), float64(y - tall/2)}, {float64(x - side/2), float64(y + tall/2)}}, theme.Black)
	s.Spot(at.Region, Region, 0)
}

// tile draws a tile: its sign beside its name.
func (s *sheet) tile(r image.Rectangle, name string, sign func(image.Rectangle)) {
	const edge = 2
	s.Panel(r, 0, edge, theme.White, theme.Black)
	side := screens.Rect(r.Min.X, r.Min.Y, r.Dy(), r.Dy())
	sign(side)
	s.Fit(name, r.Max.X-side.Max.X, 1, layout.ReadPx, canvas.SansBold)
	s.Text(name, side.Max.X+(r.Max.X-side.Max.X)/2, r.Min.Y+r.Dy()/2+screens.LabelDrop(layout.ReadPx), layout.ReadPx, true, theme.Black, canvas.Middle)
}

// lead draws the species leading the page.
func (s *sheet) lead(at layout.Lead, it application.Item) {
	s.picture(it.Key, at.Picture, true)
	x, y, room := at.Words.Min.X, at.Words.Min.Y, at.Words.Dx()
	s.sign(it.Group, screens.Rect(x, y, at.SignSide, at.SignSide))
	px := layout.LeadPx
	if s.StyledWidth(it.Name, px, canvas.SerifBold) > room-at.NameX {
		px = layout.HeadPx
	}
	const names = 2 // lines a long name may take
	next := s.Block(it.Name, image.Pt(x+at.NameX, y+at.NameY), room-at.NameX, layout.Step, names, px, canvas.SerifBold)
	next = s.Block(it.Scientific, image.Pt(x, next+at.Gap), room, layout.Close, names, layout.ReadPx, canvas.SerifItalic)
	why := s.whole(it.Why, room, at.WhyLines, layout.ReadPx, canvas.SansBold)
	next = s.Block(why, image.Pt(x, next+at.Gap), room, layout.Step, at.WhyLines, layout.ReadPx, canvas.SansBold)
	open := image.Pt(at.Opening.Min.X, at.Opening.Min.Y+layout.ReadPx-at.Gap)
	lines := at.OpeningLines
	if at.OpeningAfter {
		open = image.Pt(x, next+at.Gap)
		lines = min(lines, (at.Words.Max.Y-open.Y)/layout.Step+1) // above the rule
	} else {
		room = at.Opening.Dx()
	}
	s.Start(it.Opening, open, room, layout.Step, lines, layout.ReadPx, canvas.Sans)
	s.Spot(at.Tap, Species, it.At)
}

// card draws a species in a card, whose picture gives way to a long name; so
// does a line of the reason to a longer one.
func (s *sheet) card(at layout.Card, it application.Item) {
	px, lines := layout.HeadPx, 1
	if s.StyledWidth(it.Name, px, canvas.SerifBold) > at.NameRoom {
		if at.Left {
			at.Picture.Max.Y -= layout.Step
			at.Sign = at.Sign.Sub(image.Pt(0, layout.Step))
			at.Name.Y -= layout.Step
			lines = 2
			if len(s.Wrapped(it.Name, at.NameRoom, lines+1, px, canvas.SerifBold)) > lines {
				lines++
				at.Why.Y += layout.Step
				at.WhyLines--
			}
		} else {
			at.Picture.Min.Y += layout.Step
			at.NameRoom = at.Tap.Max.X - at.Name.X
			if s.StyledWidth(it.Name, px, canvas.SerifBold) > at.NameRoom {
				px = layout.ReadPx
			}
		}
	}
	s.picture(it.Key, at.Picture, at.Left)
	s.sign(it.Group, at.Sign)
	s.Block(it.Name, at.Name, at.NameRoom, layout.Step, lines, px, canvas.SerifBold)
	why := s.whole(it.Why, at.WhyRoom, at.WhyLines, layout.ReadPx, canvas.Sans)
	s.Block(why, at.Why, at.WhyRoom, at.WhyStep, at.WhyLines, layout.ReadPx, canvas.Sans)
	s.Spot(at.Tap, Species, it.At)
}

// short draws a species in a line.
func (s *sheet) short(r image.Rectangle, it application.Item) {
	const apart = 24
	at := s.g.Front
	s.sign(it.Group, screens.Rect(r.Min.X, r.Min.Y+at.LineUp, layout.LineSign, layout.LineSign))
	x, y := r.Min.X+layout.LineText, r.Min.Y+at.LineDrop
	x = s.Words(it.Name, image.Pt(x, y), r.Max.X-x, layout.ReadPx, canvas.SerifBold) + apart
	why := s.whole(it.Why, r.Max.X-x, 1, layout.ReadPx, canvas.Sans)
	s.Words(why, image.Pt(x, y), r.Max.X-x, layout.ReadPx, canvas.Sans)
	s.Spot(r, Species, it.At)
}
