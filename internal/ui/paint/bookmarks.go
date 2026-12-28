package paint

import (
	"image"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"wildfolio/internal/application"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/theme"
)

// Bookmarks draws a page of the species kept, the last kept first; when none is
// it says how to keep one (FR-081). note, when there is one, takes the place of
// the order.
func (p *Painter) Bookmarks(items []application.Item, page int, note string) Drawn {
	s := p.sheet()
	s.head(application.BookmarksTitle, "", s.g.Right())
	page, pages := held(page, len(items), len(s.g.Rows))
	s.pageBar(page, pages, screens.BackLabel)
	if len(items) == 0 {
		const drop = 100 // from the head to the first line
		at := image.Pt(layout.Margin, layout.BodyTop+drop)
		at.Y = s.Block(application.NoBookmarks, at, s.g.Room(), layout.Step, 1, layout.ReadPx, canvas.SansBold)
		s.Block(application.HowToBookmark, at, s.g.Room(), layout.Step, 2, layout.ReadPx, canvas.Sans)
		return s.done(screens.NoControl, application.BookmarksHere)
	}
	if note != "" {
		s.noteAtEnd(note)
	} else {
		s.Text(application.BookmarksOrder, s.g.Right(), layout.TitleY, layout.ReadPx, false, theme.Black, canvas.End)
	}
	from, to := screens.OnPage(len(items), len(s.g.Rows), page)
	for i, it := range items[from:to] {
		s.kept(s.g.Rows[i], it)
	}
	return s.done(screens.NoControl, application.BookmarksCredit)
}

// noteAtEnd says something at the right of the head, in the colour of notes.
func (s *sheet) noteAtEnd(note string) {
	room := s.StyledWidth(note, layout.ReadPx, canvas.SansBold)
	screens.Note(s.Canvas, note, s.g.Right()-room, layout.TitleY, room, canvas.Start)
}

// kept draws a species kept in a row: its picture, sign and names with the
// button that lets it go.
func (s *sheet) kept(r image.Rectangle, it application.Item) {
	const (
		signX, signY   = 290, 34
		textX          = 380
		removeW, tall  = 280, 84
		besideTheNames = 20
	)
	s.rowPicture(r, it)
	s.sign(it.Group, screens.Rect(r.Min.X+signX, r.Min.Y+signY, s.g.Front.Lead.SignSide, s.g.Front.Lead.SignSide))
	remove := screens.Rect(r.Max.X-removeW, r.Min.Y+(r.Dy()-tall)/2, removeW, tall)
	s.rowNames(r, it, textX, remove.Min.X-besideTheNames)
	s.Button(remove, removeLabel, false, Forget, it.At)
	s.underline(r)
	s.Spot(image.Rect(r.Min.X, r.Min.Y, remove.Min.X-besideTheNames, r.Max.Y), Species, it.At)
}
