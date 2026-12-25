package paint

import (
	"image"
	"slices"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"wildfolio/internal/application"
	"wildfolio/internal/domain"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/theme"
)

const (
	otherLabel = "Other groups"
	twoLabel   = "Compare these two"
	threeLabel = "Compare these three"
	clearLabel = "Clear"
)

// Asked is what Identify shows of a group: its questions with the matches they
// leave and those marked to compare.
type Asked struct {
	Group     domain.Group
	Questions []application.Asked
	Matches   []application.Match
	Marked    []int
	// Chosen says that a choice has been made, so that it can be cleared.
	Chosen bool
	Page   int
}

// Identify draws a group's questions with its possible matches (FR-022 to
// FR-028).
func (p *Painter) Identify(a Asked) Drawn {
	s := p.sheet()
	at := s.g.Identify
	other := s.g.HeadButton(layout.OtherWidth)
	s.head(application.Asking(a.Group), a.Group, other.Min.X)
	s.Button(other, otherLabel, false, Go, layout.NavIdentify)
	end := s.questions(at.Questions, a.Questions)
	matches := at.Matches
	if at.Below {
		matches.Min.Y = end
	} else {
		s.rule(at.Rule)
	}
	s.matches(matches, a)
	if a.Group.Picked() {
		s.warn(application.NotFood, image.Pt(layout.Margin, at.WarnY), s.g.Room(), at.WarnLines)
	}
	return s.done(layout.NavIdentify, application.GuessCredit)
}

// questions draws the questions from the top of r and answers where they end.
// An option's At is its place among those of every question.
func (s *sheet) questions(r image.Rectangle, asked []application.Asked) int {
	const baseline = 46
	y, n := r.Min.Y, 0
	for _, q := range asked {
		s.Words(q.Heading, image.Pt(r.Min.X, y+baseline), r.Dx(), layout.HeadPx, canvas.SerifBold)
		y += layout.AskHead
		x := r.Min.X
		for _, o := range q.Options {
			w := s.TextWidth(o.Label, layout.ReadPx, true) + layout.ChipPad
			if x+w > r.Max.X {
				x, y = r.Min.X, y+layout.ChipStep
			}
			s.Button(screens.Rect(x, y, w, layout.ChipHeight), o.Label, o.On, Option, n)
			x += w + layout.ChipGap
			n++
		}
		y += layout.ChipStep + layout.AskGap
	}
	return y
}

// matches draws the possible matches in r over their buttons.
func (s *sheet) matches(r image.Rectangle, a Asked) {
	const baseline = 46
	bar := s.g.Identify.Buttons
	s.Words(application.MatchesTitle, image.Pt(r.Min.X, r.Min.Y+baseline), r.Dx(), layout.HeadPx, canvas.SerifBold)
	r.Min.Y += layout.MatchHead
	if len(a.Matches) == 0 {
		y := s.Block(application.NoMatch, image.Pt(r.Min.X, r.Min.Y+baseline), r.Dx(), layout.Step, 2, layout.ReadPx, canvas.SansBold)
		s.Block(application.NotEvery, image.Pt(r.Min.X, y), r.Dx(), layout.Step, 2, layout.ReadPx, canvas.Sans)
		s.Button(bar, application.ClearLast, true, ClearLast, 0)
		return
	}
	if len(a.Matches) > 1 {
		s.Text(application.MarkHint, r.Max.X, r.Min.Y-layout.MatchHead+baseline, layout.ReadPx, false, theme.Black, canvas.End)
	}
	per := max(1, r.Dy()/layout.MatchHeight)
	page, pages := held(a.Page, len(a.Matches), per)
	from, to := screens.OnPage(len(a.Matches), per, page)
	for i, m := range a.Matches[from:to] {
		row := screens.Rect(r.Min.X, r.Min.Y+i*layout.MatchHeight, r.Dx(), layout.MatchHeight)
		s.match(row, m, slices.Contains(a.Marked, m.At), len(a.Matches) > 1)
	}

	const clearW, apart = 200, 20
	x := bar.Min.X
	if pages > 1 {
		for i, points := range []int{-1, 1} {
			to := page + points
			s.Arrow(screens.Rect(x+i*(bar.Dy()+apart), bar.Min.Y, bar.Dy(), bar.Dy()), points, to >= 0 && to < pages, Turn, to)
		}
		x += 2 * (bar.Dy() + apart)
	}
	clearBox := image.Rect(bar.Max.X-clearW, bar.Min.Y, bar.Max.X, bar.Max.Y)
	if a.Chosen || len(a.Marked) > 0 {
		s.Button(clearBox, clearLabel, false, Clear, 0)
	}
	if n := len(a.Marked); n > 1 {
		label := twoLabel
		if n == domain.MostCompared {
			label = threeLabel
		}
		s.Button(image.Rect(x, bar.Min.Y, clearBox.Min.X-apart, bar.Max.Y), label, true, Compare, 0)
	}
}

// match draws a possible match with a box to mark it by; its picture gives way
// to a long name.
func (s *sheet) match(r image.Rectangle, m application.Match, marked, markable bool) {
	const (
		apart          = 24
		nameY, reasonY = 54, 116
		boxTop, tick   = 30, 7
	)
	pic := screens.Rect(r.Min.X, r.Min.Y+(r.Dy()-layout.MatchPicTall)/2, layout.MatchPicture, layout.MatchPicTall)
	right := r.Max.X - layout.MatchMark - apart
	pic.Max.X = min(pic.Max.X, right-apart-s.StyledWidth(m.Name, layout.ReadPx, canvas.SerifBold))
	s.picture(m.Key, pic, false)
	x := pic.Max.X + apart
	s.name(m.Name, image.Pt(x, r.Min.Y+nameY), right-x, 1)
	s.Block(m.Reason, image.Pt(x, r.Min.Y+reasonY), right-x, layout.Close, 2, layout.ReadPx, canvas.Sans)
	if markable {
		box := screens.Rect(r.Max.X-layout.MatchMark, r.Min.Y+boxTop, layout.MatchMark, layout.MatchMark)
		if marked {
			s.Fill(box, theme.Black)
			screens.Strokes(s.Centred(box, signSpan), theme.White, tick, line{{-28, 2}, {-8, 24}, {30, -24}})
		} else {
			screens.Boxed(s.Canvas, box, screens.ButtonEdge)
		}
		s.Spot(image.Rect(right, r.Min.Y, r.Max.X, r.Max.Y), Mark, m.At)
	}
	s.underline(r)
	s.Spot(image.Rect(r.Min.X, r.Min.Y, right, r.Max.Y), Species, m.At)
}

// Compare draws two or three species side by side (FR-028), what is told of
// each on the same lines as the others'.
func (p *Painter) Compare(title string, of []application.Compared) Drawn {
	const (
		apart    = 40
		yearTall = 110
		yearDrop = 130 // from the bars' foot to the next baseline
		most     = 5   // lines of anything told
		share    = 4   // the part of the page's height a picture may take
	)
	s := p.sheet()
	group := of[0].Group
	s.head(title, group, s.g.Back().Min.X)
	s.Button(s.g.Back(), screens.BackLabel, false, Back, 0)
	w := (s.g.Room() - (len(of)-1)*apart) / len(of)
	tall := min(w*5/8, (s.g.NavRule-layout.BodyTop)/share)
	x := func(i int) int { return layout.Margin + i*(w+apart) }
	y := layout.BodyTop + tall + layout.Step
	told := func(step, px int, st canvas.Style, words func(c application.Compared) string) {
		next := y
		for i, c := range of {
			next = max(next, s.Block(words(c), image.Pt(x(i), y), w, step, most, px, st))
		}
		y = next
	}

	for i, c := range of {
		s.picture(c.Key, screens.Rect(x(i), layout.BodyTop, w, tall), true)
	}
	told(layout.Step, layout.HeadPx, canvas.SerifBold, func(c application.Compared) string { return c.Name })
	told(layout.Close, layout.ReadPx, canvas.SerifItalic, func(c application.Compared) string { return c.Scientific })
	y -= layout.ReadPx / 2
	for i, c := range of {
		s.Spot(image.Rect(x(i), layout.BodyTop, x(i)+w, y), Species, c.At)
		s.bars(screens.Rect(x(i), y, w, yearTall), c.Item)
	}
	y += yearTall + yearDrop - layout.ReadPx/2
	for f := range of[0].Features {
		told(layout.Close, layout.ReadPx, canvas.SansBold, func(c application.Compared) string { return c.Features[f].Name })
		told(layout.Close, layout.ReadPx, canvas.Sans, func(c application.Compared) string { return c.Features[f].Value })
		y += layout.AskGap
	}
	foot := s.g.NavRule
	if group.Picked() {
		foot = s.g.Identify.WarnY - layout.ReadPx
		s.warn(application.NotFood, image.Pt(layout.Margin, s.g.Identify.WarnY), s.g.Room(), s.g.Identify.WarnLines)
	}
	if y-layout.Close-layout.AskGap > foot {
		s.Cut = append(s.Cut, title)
	}
	return s.done(layout.NavIdentify, application.GuessCredit)
}
