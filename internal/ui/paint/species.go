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
	sawLabel   = "I saw this"
	alikeLabel = "Compare"
	readLabel  = "Read more"
	lookTitle  = "What to look for"
	yearTitle  = "Its year"
	bloomLabel = "Flower"
	sporeLabel = "Spores"
	leafLabel  = "Leaf"
	yearLabel  = "Records"
	whereLabel = "Where"
	keepLabel  = "Bookmark"
	keptLabel  = "Kept"
)

// Species draws a species' page (FR-012 to FR-016, FR-022, FR-035, FR-079).
// says, when there is anything to say, takes the place of its habitats.
func (p *Painter) Species(pg application.Page, says string) Drawn {
	s := p.sheet()
	at := s.g.Species
	head := s.g.Back().Min.X
	if at.Buttons.Keep.Min.Y == s.g.Back().Min.Y {
		head = at.Buttons.Keep.Min.X
	}
	s.names(pg.Item, pg.Scientific, head)
	s.Button(s.g.Back(), screens.BackLabel, false, Back, 0)
	s.picture(pg.Key, at.Picture, true)
	s.Block(pg.Credit, image.Pt(at.Picture.Min.X, at.CreditY), at.Picture.Dx(), layout.NoteStep, layout.CreditLines, layout.CreditPx, canvas.Sans)

	under := pg.Places
	if says != "" {
		under = says
	}
	lines := s.reasonLines(at, pg.Why, under)
	why := s.whole(pg.Why, at.Why.Room, lines, layout.ReadPx, canvas.SansBold)
	next := s.Block(why, at.Why.At, at.Why.Room, layout.Step, lines, layout.ReadPx, canvas.SansBold)
	// What is below the reason moves up into the lines it left.
	spare := at.Why.At.Y + at.Why.Lines*layout.Step - next
	words := at.Text
	if words.Min.X == at.Why.At.X {
		words.Min.Y -= spare
	} else {
		at.Places.At.Y -= spare
	}
	if where := at.Buttons.Where; pg.Recorded && where.Min.Y < at.Places.At.Y && where.Max.X == at.Places.At.X+at.Places.Room {
		at.Places.Room = where.Min.X - gap - at.Places.At.X
	}
	if says != "" {
		s.warn(says, at.Places.At, at.Places.Room, at.Places.Lines)
	} else {
		s.Block(pg.Places, at.Places.At, at.Places.Room, layout.Close, at.Places.Lines, layout.ReadPx, canvas.Sans)
	}
	s.speciesButtons(at.Buttons, pg)

	if pg.Warning != "" {
		words.Max.Y = at.WarnY - layout.Step
		s.warn(pg.Warning, image.Pt(words.Min.X, at.WarnY), words.Dx(), at.WarnLines)
	}
	s.told(words, pg.Item)

	left, right := at.Year.Bars.Min.X, at.Year.Bars.Max.X
	s.Words(yearTitle, image.Pt(left, at.YearY), right-left, layout.HeadPx, canvas.SerifBold)
	s.Text(pg.LastSeen, right, at.YearY, layout.ReadPx, false, theme.Black, canvas.End)
	notes := append(slices.Clone(application.YearNotes[:]), pg.Beside)
	if pg.Borrowed.Full != "" {
		notes = append(notes, s.whole(pg.Borrowed, right-left, at.BorrowedLines, layout.CreditPx, canvas.Sans))
	}
	notes = slices.DeleteFunc(notes, func(n string) bool { return n == "" })
	// A note more than there is room for takes it from the bars.
	taken := 0
	for _, n := range notes {
		taken += len(s.Wrapped(n, right-left, at.BorrowedLines, layout.CreditPx, canvas.Sans))
	}
	up := max(0, taken-at.NoteLines) * layout.NoteStep
	at.Year.Bars.Max.Y -= up
	y := at.NotesY - up
	s.year(at.Year, pg.Item)
	for _, n := range notes {
		y = s.Block(n, image.Pt(left, y), right-left, layout.NoteStep, at.BorrowedLines, layout.CreditPx, canvas.Sans)
	}
	return s.done(screens.NoControl, pg.Words)
}

// reasonLines is how many lines the reason may take over what is under it.
func (s *sheet) reasonLines(at layout.Species, why application.Said, under string) int {
	tall := len(s.Wrapped(why.Full, at.Why.Room, at.Why.Lines, layout.ReadPx, canvas.SansBold))*layout.Step +
		len(s.Wrapped(under, at.Places.Room, at.Places.Lines, layout.ReadPx, canvas.Sans))*layout.Close
	if at.Beside > 0 && tall > at.Beside {
		return at.Why.Lines - 1
	}
	return at.Why.Lines
}

// speciesButtons draws the buttons of a species' page; "Where" only where there
// is something to show (FR-071).
func (s *sheet) speciesButtons(at layout.SpeciesButtons, pg application.Page) {
	s.Button(at.Saw, sawLabel, true, Saw, pg.At)
	alike := at.AlikeAlone
	if pg.Recorded {
		alike = at.Alike
		s.Button(at.Where, whereLabel, false, Where, pg.At)
	}
	s.Button(alike, alikeLabel, false, Alike, pg.At)
	s.Button(at.Read, readLabel, false, Read, pg.At)
	if pg.Kept {
		s.keep(at.Keep, keptLabel, true, Forget, pg.At)
	} else {
		s.keep(at.Keep, keepLabel, false, Keep, pg.At)
	}
}

// names draws a species' name in the head with what is under it, stopping
// before end: side by side, else one above the other.
func (s *sheet) names(it application.Item, under string, end int) {
	const (
		apart  = 36
		wideY  = 100
		upperY = 72
		lowerY = 126
	)
	x, right := layout.Margin+layout.SignRoom, end-apart
	s.sign(it.Group, screens.Rect(layout.Margin, layout.SignTop, layout.SignSide, layout.SignSide))
	name := s.StyledWidth(it.Name, layout.TitlePx, canvas.SerifBold)
	if x+name+apart+s.StyledWidth(under, layout.ReadPx, canvas.SerifItalic) <= right {
		s.Words(it.Name, image.Pt(x, wideY), right-x, layout.TitlePx, canvas.SerifBold)
		s.Words(under, image.Pt(x+name+apart, wideY), right-x-name-apart, layout.ReadPx, canvas.SerifItalic)
	} else {
		s.Words(it.Name, image.Pt(x, upperY), right-x, layout.LeadPx, canvas.SerifBold)
		s.Words(under, image.Pt(x, lowerY), right-x, layout.ReadPx, canvas.SerifItalic)
	}
	s.headRule()
}

// warn draws words that must be read, in the colour of notes.
func (s *sheet) warn(words string, at image.Point, room, most int) {
	s.Fit(words, room, most, layout.ReadPx, canvas.SansBold)
	for i, l := range s.Wrapped(words, room, most, layout.ReadPx, canvas.SansBold) {
		screens.Note(s.Canvas, l, at.X, at.Y+i*layout.Close, room, canvas.Start)
	}
}

// The opening has as many lines as what to look for leaves it, within these.
const (
	openMost  = 6
	openLeast = 2
)

// told draws a species' opening with what to look for beneath, whole: the
// opening gives up its lines first, since "Read more" has the rest of it.
func (s *sheet) told(r image.Rectangle, it application.Item) {
	const (
		dot, dotX, dotUp = 8, 12, 18
		indent           = 44
		between          = 10
		above, below     = 82, 62 // of the heading's baseline
	)
	room := r.Dx() - indent
	need := above + below
	looks := make([][]string, len(it.Looks))
	for i, l := range it.Looks {
		looks[i] = s.Wrapped(l, room, s.g.Height, layout.ReadPx, canvas.Sans)
		need += len(looks[i])*layout.Close + between
	}
	most := min(openMost, max(openLeast, (r.Dy()-need)/layout.Close+1))
	y := s.Start(it.Opening, image.Pt(r.Min.X, r.Min.Y+layout.ReadPx), r.Dx(), layout.Close, most, layout.ReadPx, canvas.Sans)
	y += above - layout.Close
	s.Words(lookTitle, image.Pt(r.Min.X, y), r.Dx(), layout.HeadPx, canvas.SerifBold)
	y += below
	for i, lines := range looks {
		if y+(len(lines)-1)*layout.Close > r.Max.Y {
			s.Cut = append(s.Cut, it.Looks[i:]...)
			return
		}
		s.Disc(float64(r.Min.X+dotX), float64(y-dotUp), dot, theme.Black)
		for _, l := range lines {
			s.Words(l, image.Pt(r.Min.X+indent, y), room, layout.ReadPx, canvas.Sans)
			y += layout.Close
		}
		y += between
	}
}

// year draws a species' year under its heading: a plant's with a label beside
// each row, of which there are only those with a month (FR-015, FR-089, FR-090).
func (s *sheet) year(at layout.Year, it application.Item) {
	rows := []struct {
		label  string
		months domain.Months
	}{{bloomLabel, it.Flowering}, {sporeLabel, it.Spores}, {leafLabel, it.Leaf}}
	n := 0
	for _, r := range rows {
		if r.months.Any() {
			rows[n] = r
			n++
		}
	}
	if n == 0 {
		s.bars(at.Bars, it)
		return
	}
	at = at.Plant(n)
	s.bars(at.Bars, it)
	label := func(words string, r image.Rectangle) {
		s.Words(words, image.Pt(at.Label, r.Min.Y+r.Dy()/2+screens.LabelDrop(layout.ReadPx)), layout.PlantLabel, layout.ReadPx, canvas.Sans)
	}
	label(yearLabel, at.Bars)
	for i, r := range rows[:n] {
		label(r.label, at.Rows[i])
		s.row(at.Rows[i], r.months, it.Group)
	}
}

const barEdge = 2

// row draws the months of a plant's flowering or leaf.
func (s *sheet) row(r image.Rectangle, months domain.Months, g domain.Group) {
	const side = 2
	hue := theme.Group(g).Ground
	for m, on := range months {
		cell := layout.Month(r, domain.Month(m))
		cell.Min.X, cell.Max.X = cell.Min.X+side, cell.Max.X-side
		if on {
			s.Panel(cell, 0, barEdge, hue, theme.Black)
		} else {
			s.Panel(cell, 0, 1, theme.White, theme.Idle)
		}
	}
}

// bars draws the twelve bars of a species' year in r over the months' initials
// (FR-015): what they say is in their height alone.
func (s *sheet) bars(r image.Rectangle, it application.Item) {
	const base = 3
	hue := theme.Group(it.Group).Ground
	low := r.Dy() / 10
	for m := range domain.Month(domain.Year) {
		cell := layout.Month(r, m)
		inset := cell.Dx() / 12
		mid := cell.Min.X + cell.Dx()/2
		s.Text(application.MonthName(m)[:1], mid, r.Max.Y+layout.InitialDrop, initialPx(r), false, theme.Black, canvas.Middle)
		tall, fill := low, theme.White
		switch it.Year.Bars[m] {
		case domain.Unknown:
			const mark = "?"
			s.Text(mark, mid, r.Max.Y-low, min(layout.ReadPx, r.Dy()), true, theme.Black, canvas.Middle)
			continue
		case domain.Middling:
			tall, fill = r.Dy()/2, hue
		case domain.Tall:
			tall, fill = r.Dy(), hue
		}
		s.Panel(image.Rect(cell.Min.X+inset, r.Max.Y-tall, cell.Max.X-inset, r.Max.Y), 0, barEdge, fill, theme.Black)
	}
	s.Fill(image.Rect(r.Min.X, r.Max.Y, r.Max.X, r.Max.Y+base), theme.Black)
}

// initialPx is the size of the initials under bars in r: smaller in a list.
func initialPx(r image.Rectangle) int {
	const wide = 800
	if r.Dx() < wide {
		return layout.CreditPx
	}
	return layout.InitialPx
}
