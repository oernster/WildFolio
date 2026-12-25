// Package paint draws the guide's frames in one layout, each with the places on
// it that answer a tap, so that what is drawn and what answers cannot differ.
// It places what the application worded; it words nothing itself but its own
// buttons.
package paint

import (
	"image"
	"slices"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/text"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/reader"
	"remarkablepro-common/ui/screens"

	"wildfolio/internal/application"
	"wildfolio/internal/domain"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/theme"
)

// Act is what a tap asks for. The comment beside one that needs it says what a
// Spot's At is.
type Act int

const (
	Go        Act = iota + 1 // the control along the foot
	Menu                     // the corner menu
	Back                     // to what was showing before
	Turn                     // the page to turn to
	Month                    // how many months on
	TheYear                  // the twelve months
	OneMonth                 // the month
	Region                   // the regions
	Group                    // the group's place among them
	Habitat                  // the habitat's place among them
	Species                  // the species' place in the guide
	Saw                      // a sighting of the species showing
	Alike                    // compare the species showing with those most like it
	Read                     // its article
	Option                   // the option's place among all a group is asked
	Mark                     // the species to compare
	Compare                  // those marked
	Clear                    // every choice
	ClearLast                // the last choice
	Key                      // the key's place on the keyboard showing
	Entry                    // the sighting's row
	Add                      // a sighting not named
	Copy                     // the journal
	Name                     // a species for the sighting
	Day                      // how many days on
	MonthOn                  // how many months on
	YearOn                   // how many years on
	TypeIn                   // the field to type in
	ClearIn                  // the field to empty
	Certain                  // the sighting is sure
	Unsure                   // it is not
	Note                     // type a note
	Write                    // write with the pen
	Save                     // the sighting
	Remove                   // the sighting

	Finish        // leave the notebook
	Tool          // the tool's place along the top
	Undo          // the last change
	Redo          // the last undone
	AddPage       // after the one showing
	RemovePage    // the one showing
	Half          // the other half of the page
	PickPen       // the pen
	PickThickness // the thickness
	PickHue       // the colour
	PickRubber    // the eraser's size
	RubRound      // erase what is circled
	EmptyPage     // erase the page
	CopyInk       // what is selected
	CutInk        // what is selected
	DropInk       // what is selected
	PasteInk      // what was copied
	Forget        // what was copied
	OnLayer       // the layer to write on
	HideLayer     // the layer to hide, else show
	DoLayer       // what to do with the layer written on
	PickPaper     // the paper
)

// Spot is a place on a frame that answers a tap.
type Spot struct {
	Box image.Rectangle
	Act Act
	At  int
}

// Drawn is a frame with the places on it that answer. Cut are the words that
// had to be shortened to fit; only what a reader wrote may be among them. Panel
// is where a notebook's open choices are, so that no ink is drawn through them.
type Drawn struct {
	Frame *image.RGBA
	Spots []Spot
	Cut   []string
	Panel image.Rectangle
}

// menuButtons are the menu's buttons in their places; Close is named by Menu.
var menuButtons = []string{
	layout.MenuAbout: screens.AboutLabel, layout.MenuLicence: screens.LicenceLabel, layout.MenuBack: screens.BackLabel,
}

// navLabels name the controls along the foot.
var navLabels = []string{
	layout.NavHome: "Home", layout.NavFind: "Find", layout.NavIdentify: "Identify", layout.NavHabitats: "Habitats", layout.NavJournal: "Journal",
}

// Painter draws frames in one layout's geometry.
type Painter struct {
	g       layout.Geometry
	fonts   *canvas.Fonts
	screens *screens.Painter
	reader  *screens.Painter
	about   screens.About
	album   *Album
	icon    image.Image // the app's icon at the size it is drawn; nil for none
}

// New is a painter drawing in g with fonts and the pictures of album, for the
// app about describes.
func New(g layout.Geometry, fonts *canvas.Fonts, about screens.About, album *Album) *Painter {
	p := &Painter{g: g, fonts: fonts, about: about, album: album,
		screens: screens.NewPainter(g.Geometry, fonts), reader: screens.NewPainter(g.Reader, fonts)}
	if about.Mark != nil {
		p.icon = canvas.Fit(about.Mark, canvas.Inside(about.Mark.Bounds().Size(), g.Front.Mark.Size()))
	}
	return p
}

// Has reports whether every style an article is drawn in has a letter for r.
func Has(fonts *canvas.Fonts) func(rune) bool {
	return func(r rune) bool { return fonts.Has(r, canvas.Sans, canvas.SansBold, canvas.SerifItalic) }
}

// Geometry is where everything sits.
func (p *Painter) Geometry() layout.Geometry { return p.g }

// Shared is where the shared screens' parts sit.
func (p *Painter) Shared() screens.Geometry { return p.g.Geometry }

// Menu draws the corner menu (FR-041).
func (p *Painter) Menu() *image.RGBA {
	labels := slices.Clone(menuButtons)
	labels[layout.MenuClose] = screens.CloseLabel(p.about.Title)
	return p.screens.Menu(labels)
}

// About draws the About screen.
func (p *Painter) About(a screens.About) *image.RGBA { return p.screens.About(a) }

// Choices draws a list of choices: the regions and what to do with a sighting
// or a copy.
func (p *Painter) Choices(title string, labels []string, marked int) *image.RGBA {
	return p.screens.Choices(title, labels, marked)
}

// Story and Licence draw a page of the licence, whose Back goes back to the
// menu.
func (p *Painter) Story(v story.View, page int) *image.RGBA {
	return p.screens.Story(v, page, screens.BackLabel)
}

func (p *Painter) Licence(v story.View, page int) *image.RGBA { return p.Story(v, page) }

// StoryPages is how many pages the licence takes.
func (p *Painter) StoryPages(v story.View) int { return p.screens.StoryPages(v) }

// Message draws a screen that says something in words, with the menu's
// button.
func (p *Painter) Message(title, detail string) Drawn {
	return Drawn{Frame: p.screens.Fault(title, detail, p.g.MenuControl), Spots: []Spot{{Box: p.g.MenuControl, Act: Menu}}}
}

// Lay splits an article into this layout's pages.
func (p *Painter) Lay(v story.View) screens.StoryLayout { return p.reader.LayStory(v) }

// Article draws a page of an article laid out by Lay (FR-020).
func (p *Painter) Article(r reading.Reading, l screens.StoryLayout, page int) Drawn {
	s := &sheet{Canvas: reader.Page(p.reader, p.g.Reader, p.fonts, r, l, page, ""), p: p, g: p.g}
	s.turns(page, l.Pages())
	return s.done(screens.NoControl, "")
}

// sheet is a frame being drawn.
type sheet struct {
	canvas.Canvas
	p     *Painter
	g     layout.Geometry
	spots []Spot
	cut   []string
	hung  []hung
}

// hung is a picture's place on a sheet.
type hung struct {
	want
	box  image.Rectangle
	left bool
}

func (p *Painter) sheet() *sheet {
	return &sheet{Canvas: canvas.NewWhite(p.fonts, p.g.Width, p.g.Height), p: p, g: p.g}
}

func (s *sheet) spot(box image.Rectangle, act Act, at int) {
	s.spots = append(s.spots, Spot{box, act, at})
}

// done draws the foot, marked being the control that led here, with credit
// beneath it; it answers the frame.
func (s *sheet) done(marked int, credit string) Drawn {
	const ruleWidth = 3
	s.hang()
	s.Fill(image.Rect(0, s.g.NavRule, s.g.Width, s.g.NavRule+ruleWidth), theme.Black)
	foot := screens.Foot{Labels: navLabels, Sign: footSign, Left: layout.Margin, Top: s.g.NavY, Menu: s.g.MenuControl}
	s.p.screens.Foot(s.Canvas, foot, marked)
	for i, r := range s.p.screens.FootCells(foot, marked) {
		s.spot(r, Go, i)
	}
	s.spot(s.g.MenuControl, Menu, 0)
	s.line(credit, image.Pt(layout.Margin, s.g.CreditY), s.g.Room(), layout.CreditPx, canvas.Sans)
	return Drawn{Frame: s.Img, Spots: s.spots, Cut: s.cut}
}

// line draws a line cut to room and answers where it ends.
func (s *sheet) line(words string, at image.Point, room, px int, st canvas.Style) int {
	fitted := text.FitWords(words, s.StyledFits(room, px, st))
	if fitted != words {
		s.cut = append(s.cut, words)
	}
	return s.StyledText(fitted, at.X, at.Y, px, st, theme.Black, canvas.Start)
}

// block draws words in most lines of room; it answers the next baseline.
func (s *sheet) block(words string, at image.Point, room, step, most, px int, st canvas.Style) int {
	s.fits(words, room, most, px, st)
	return s.start(words, at, room, step, most, px, st)
}

// start draws as much of words as most lines hold, for words whose rest is
// told elsewhere.
func (s *sheet) start(words string, at image.Point, room, step, most, px int, st canvas.Style) int {
	return screens.Lines(s.Canvas, words, at.X, at.Y, step, room, at.Y+(most-1)*step, px, st)
}

// fits reports whether most lines of room hold words, which are cut if not.
func (s *sheet) fits(words string, room, most, px int, st canvas.Style) bool {
	whole := len(s.wrapped(words, room, most+1, px, st)) <= most
	if !whole {
		s.cut = append(s.cut, words)
	}
	return whole
}

// rule draws a line across or down the page.
func (s *sheet) rule(r layout.Rule) {
	s.Fill(image.Rect(r.From.X, r.From.Y, max(r.To.X, r.From.X+r.Width), max(r.To.Y, r.From.Y+r.Width)), theme.Black)
}

// button draws a button that asks for act; on is one that stands out.
func (s *sheet) button(r image.Rectangle, label string, on bool, act Act, at int) {
	const inside = 10 // from a button's edge to its label
	s.fits(label, r.Dx()-inside-inside, 1, layout.ReadPx, canvas.SansBold)
	if on {
		screens.ButtonOn(s.Canvas, r, label, layout.ReadPx)
	} else {
		screens.Button(s.Canvas, r, label, layout.ReadPx)
	}
	s.spot(r, act, at)
}

// arrow draws an arrow that asks for act; one that leads nowhere is grey.
func (s *sheet) arrow(r image.Rectangle, points int, leads bool, act Act, at int) {
	screens.Arrow(s.Canvas, r, float64(points), leads)
	if leads {
		s.spot(r, act, at)
	}
}

// head draws the head of a page: the sign of a group, else none, with a title
// that stops before right.
func (s *sheet) head(title string, group domain.Group, right int) {
	x := layout.Margin
	if group != "" {
		s.sign(group, screens.Rect(x, layout.SignTop, layout.SignSide, layout.SignSide))
		x += layout.SignRoom
	}
	s.line(title, image.Pt(x, layout.TitleY), right-x, layout.LeadPx, canvas.SerifBold)
	s.headRule()
}

func (s *sheet) headRule() {
	s.rule(layout.Rule{From: image.Pt(layout.Margin, layout.HeadRule), To: image.Pt(s.g.Right(), layout.HeadRule), Width: 3})
}

// turns answers the buttons that turn pages.
func (s *sheet) turns(page, pages int) {
	bar := s.g.Reader
	s.spot(bar.StoryBack, Back, 0)
	if page > 0 {
		s.spot(bar.StoryPrev, Turn, page-1)
	}
	if page < pages-1 {
		s.spot(bar.StoryNext, Turn, page+1)
	}
}

// pageBar draws the buttons that turn pages, the way back worded back.
func (s *sheet) pageBar(page, pages int, back string) {
	s.p.reader.PageBar(s.Canvas, page, pages, back)
	s.turns(page, pages)
}

// held is page, else the last of those n entries take at per a page.
func held(page, n, per int) (at, pages int) {
	pages = screens.Pages(n, per)
	return min(page, pages-1), pages
}

// picture gives a species' picture its place r, drawn once the sheet is done.
func (s *sheet) picture(key int, r image.Rectangle, left bool) {
	s.hung = append(s.hung, hung{want{key, r.Size()}, r, left})
}

// hang draws the pictures given places, all made at once.
func (s *sheet) hang() {
	wants := make([]want, len(s.hung))
	for i, h := range s.hung {
		wants[i] = h.want
	}
	for i, img := range s.p.album.All(wants) {
		s.show(img, s.hung[i].box, s.hung[i].left)
	}
}

// show draws a picture whole inside r (FR-012), at its left or in its middle,
// with a line round it; a grey box for none.
func (s *sheet) show(img image.Image, r image.Rectangle, left bool) {
	const edge = 2
	if img == nil {
		s.Panel(r, 0, edge, theme.Idle, theme.Black)
		return
	}
	size := img.Bounds().Size()
	at := screens.Rect(r.Min.X+(r.Dx()-size.X)/2, r.Min.Y+(r.Dy()-size.Y)/2, size.X, size.Y)
	if left {
		at = at.Add(image.Pt(r.Min.X-at.Min.X, 0))
	}
	s.Picture(img, at)
	s.Panel(at, 0, edge, nil, theme.Black)
}

// whole is what is said as fully as most lines of room hold.
func (s *sheet) whole(said application.Said, room, most, px int, st canvas.Style) string {
	holds := func(words string) bool { return len(s.wrapped(words, room, most+1, px, st)) <= most }
	if holds(said.Full) {
		return said.Full
	}
	if said.Months != "" && !holds(said.Short) {
		return said.Months
	}
	return said.Short
}

func (s *sheet) wrapped(words string, room, most, px int, st canvas.Style) []string {
	return screens.Wrapped(s.Canvas, words, room, most, px, st)
}
