package layout

import (
	"image"

	"remarkablepro-common/domain/surface"

	"wildfolio/internal/domain"
)

// Front is the front page of LAYOUT-MOCKUP.svg and PORTRAIT-MOCKUP.svg.
type Front struct {
	// Mark is the app's icon; NameY and TagY the baselines of its name and of
	// the line beneath, in the middle.
	Mark             image.Rectangle
	NameY, TagY      int
	Earlier, Later   image.Rectangle // either side of the month
	Month, Region    image.Rectangle
	Rules            []Rule
	Tiles            []image.Rectangle
	TallTiles        bool // a tile's sign over its name rather than beside it
	Lead             Lead
	Cards            []Card
	Lines            []image.Rectangle
	LineDrop, LineUp int // from a line's top to its baseline; its sign's top
}

// Rule is a line across or down a page.
type Rule struct {
	From, To image.Point
	Width    int
}

// Lead is where the species leading the page is told of. Opening is the box of
// its article's opening: straight after the other words when it is empty.
type Lead struct {
	Tap, Picture  image.Rectangle
	Words         image.Rectangle
	Opening       image.Rectangle
	OpeningAfter  bool
	OpeningLines  int
	SignSide      int
	NameX, NameY  int // from the words' corner
	WhyLines, Gap int
}

// Card is where another species is told of: its picture at the left of its
// place, else in its middle.
type Card struct {
	Tap, Picture image.Rectangle
	Left         bool
	Sign         image.Rectangle
	Name         image.Point
	NameRoom     int
	Why          image.Point
	WhyRoom      int
	WhyStep      int
	WhyLines     int
}

const (
	frontCards = 3
	frontLines = domain.FrontSize - 1 - frontCards
	rule       = 3
	cardSign   = 56
	lineSign   = 50
	// LineSign is the side of the sign before a line; LineText is from the
	// margin to its words.
	LineSign = lineSign
	LineText = 70
)

// masthead places what is above the groups, the same in both layouts.
func (g *Geometry) masthead() Front {
	const (
		markTop, mark = 12, 196
		nameY, tagY   = 124, 194
		mastRule      = 214
		arrowTop      = 227
		arrow         = 72
		month         = 330
		apart         = 12
		monthRule     = 312
		region        = 700
	)
	across := func(y int) Rule { return Rule{image.Pt(Margin, y), image.Pt(g.Right(), y), rule} }
	f := Front{
		Mark: rect(Margin, markTop, mark, mark), NameY: nameY, TagY: tagY,
		Earlier: rect(Margin, arrowTop, arrow, arrow),
		Region:  rect(g.Right()-region, arrowTop, region, arrow),
		Rules:   []Rule{across(mastRule), across(monthRule)},
	}
	f.Month = rect(f.Earlier.Max.X+apart, arrowTop, month, arrow)
	f.Later = rect(f.Month.Max.X+apart, arrowTop, arrow, arrow)
	return f
}

// tiles places the groups in two rows of four.
func (f *Front) tiles(g *Geometry, top, height int) {
	const across, apart = 4, 12
	w := (g.Room() - (across-1)*apart) / across
	for i := range domain.Groups {
		f.Tiles = append(f.Tiles, rect(Margin+i%across*(w+apart), top+i/across*(height+apart), w, height))
	}
}

// lines places the species told of in a line each.
func (f *Front) lines(g *Geometry, firstBaseline int) {
	const drop, signDrop = 48, 6
	f.LineDrop, f.LineUp = drop, signDrop
	for i := range frontLines {
		f.Lines = append(f.Lines, rect(Margin, firstBaseline-drop+i*Step, g.Room(), Step))
	}
}

// Species is a species' page of the SPECIES mock-ups.
type Species struct {
	Picture image.Rectangle
	// CreditY is the baseline of the first of CreditLines, NoteStep apart.
	CreditY int
	// Why is where the reason starts and how many lines it has; Places the
	// same for its habitats.
	Why, Places Words // Places in lines Close apart
	// Buttons are "I saw this", "Compare" and "Read more".
	Buttons []image.Rectangle
	// Text is where the opening is with what to look for beneath it.
	Text image.Rectangle
	// YearY is the baseline of the year's heading; NotesY of the first note.
	YearY, NotesY int
	// BorrowedLines are what a note on borrowed months may take.
	BorrowedLines int
	Year          Year
	// WarnY is the baseline of the first line of a warning in Text's column.
	WarnY, WarnLines int
}

// Words is a place for a few lines.
type Words struct {
	At          image.Point // the first baseline
	Room, Lines int
}

// NoteStep is from one note under a year or one line of a picture's credit to
// the next.
const (
	NoteStep    = 34
	CreditLines = 2
)

// Identify is the page of questions of the IDENTIFY mock-ups.
type Identify struct {
	Questions image.Rectangle
	// Matches is where the possible matches go: below the questions, wherever
	// those end, when Below is set.
	Matches image.Rectangle
	Below   bool
	Rule    Rule
	Buttons image.Rectangle // the row of arrows, Compare and Clear
	// WarnY is the baseline of the first of WarnLines of a warning.
	WarnY, WarnLines int
}

// The parts of a possible match (FR-026, FR-028).
const (
	MatchHeight  = 206
	MatchHead    = 72 // of the heading over them
	MatchPicture = 220
	MatchPicTall = 150
	MatchMark    = 72 // from the right edge to the box to mark
	ChipHeight   = 78
	ChipStep     = 90
	ChipGap      = 14
	ChipPad      = 44
	AskHead      = 66
	AskGap       = 10
)

// Landscape is the layout of the LAYOUT mock-ups, 2160 by 1620.
var Landscape = landscape()

func landscape() Geometry {
	const (
		tilesTop, tileH   = 326, 84
		leadTop           = 520
		leadW, leadH      = 630, 420
		wordsX, wordsEnd  = 694, 1270
		openTop           = 958
		openLines         = 4
		divide, divideEnd = 1285, 1210
		cardX, cardStep   = 1300, 232
		cardPicW          = 176
		cardPicH          = 212
		lineRule          = 1226
		linesY            = 1284
		half              = 960
		textX             = 1050
		buttonH           = 88
		buttonGap         = 15
		buttonTop         = 796
	)
	g := base(surface.Landscape)
	r := g.Right()
	f := g.masthead()
	f.tiles(&g, tilesTop, tileH)
	f.Rules = append(f.Rules, Rule{image.Pt(divide, leadTop), image.Pt(divide, divideEnd), 2}, Rule{image.Pt(Margin, lineRule), image.Pt(r, lineRule), rule})
	f.Lead = lead(image.Rect(Margin, leadTop, wordsEnd, divideEnd), rect(Margin, leadTop, leadW, leadH), image.Rect(wordsX, leadTop, wordsEnd, openTop))
	f.Lead.Opening, f.Lead.OpeningLines = image.Rect(Margin, openTop, wordsEnd, divideEnd), openLines
	for i := range frontCards {
		const signDrop, nameX, nameDrop, whyDrop, whyStep = 0, 72, 48, 114, 60
		y := leadTop + i*cardStep
		f.Cards = append(f.Cards, Card{
			Tap: image.Rect(cardX, y, r, y+cardPicH), Picture: rect(r-cardPicW, y, cardPicW, cardPicH),
			Sign: rect(cardX, y+signDrop, cardSign, cardSign), Name: image.Pt(cardX+nameX, y+nameDrop), NameRoom: r - cardPicW - gap - cardX - nameX,
			Why: image.Pt(cardX, y+whyDrop), WhyRoom: r - cardPicW - gap - cardX, WhyStep: whyStep, WhyLines: 2,
		})
		if i > 0 {
			const over = 10
			f.Rules = append(f.Rules, Rule{image.Pt(cardX, y-over), image.Pt(r, y-over), 2})
		}
	}
	f.lines(&g, linesY)
	g.Front = f

	s := Species{
		Picture: rect(Margin, 164, half, 538), CreditY: 736,
		Why:    Words{image.Pt(textX, 212), r - textX, 2},
		Places: Words{image.Pt(Margin, 944), half, 2},
		Text:   image.Rect(textX, 296, r, 1470),
		YearY:  1074, NotesY: 1372, BorrowedLines: 2, Year: Year{Bars: rect(Margin, 1098, half, 200)},
		WarnY: 1390, WarnLines: 2,
	}
	x := Margin
	for _, w := range [speciesButtons]int{300, 290, 340} {
		s.Buttons = append(s.Buttons, rect(x, buttonTop, w, buttonH))
		x += w + buttonGap
	}
	g.Species = s

	const askW, askRule, matchX, buttonsY, warnY = 960, 1030, 1060, 1290, 1446
	g.Identify = Identify{
		Questions: image.Rect(Margin, BodyTop, Margin+askW, warnY-Step),
		Matches:   image.Rect(matchX, BodyTop, r, buttonsY-gap),
		Rule:      Rule{image.Pt(askRule, BodyTop), image.Pt(askRule, warnY-Step), 2},
		Buttons:   image.Rect(matchX, buttonsY, r, buttonsY+buttonH), WarnY: warnY, WarnLines: 1,
	}
	g.Months, g.Tiles = g.grid(domain.Year, 4), g.grid(len(domain.Groups), 4)
	g.fields()
	return g
}

const speciesButtons = 3

// lead places the words beside the leading picture.
func lead(tap, picture, words image.Rectangle) Lead {
	return Lead{
		Tap: tap, Picture: picture, Words: words, SignSide: 66, NameX: 86, NameY: 56,
		WhyLines: 3, Gap: 4,
	}
}

// Portrait is the layout of the PORTRAIT mock-ups, 1620 by 2160.
var Portrait = portrait()

func portrait() Geometry {
	const (
		tilesTop, tileH  = 330, 144
		leadTop          = 650
		leadW, leadH     = 750, 500
		wordsX           = 814
		cardRule         = 1268
		cardTop          = 1286
		cardStep, cardW  = 520, 500
		cardPicH         = 210
		lineRule         = 1760
		linesY           = 1822
		pictureW         = 900
		sideX            = 970
		buttonH          = 84
		buttonTop, below = 540, 94
	)
	g := base(surface.Portrait)
	r := g.Right()
	f := g.masthead()
	f.TallTiles = true
	f.tiles(&g, tilesTop, tileH)
	f.Rules = append(f.Rules, Rule{image.Pt(Margin, cardRule), image.Pt(r, cardRule), rule}, Rule{image.Pt(Margin, lineRule), image.Pt(r, lineRule), rule})
	f.Lead = lead(image.Rect(Margin, leadTop, r, cardRule), rect(Margin, leadTop, leadW, leadH), image.Rect(wordsX, leadTop, r, cardRule-gap))
	f.Lead.OpeningAfter, f.Lead.OpeningLines = true, 5
	for i := range frontCards {
		const signTop, nameX, nameY, whyY = 1510, 72, 1558, 1622
		x := Margin + i*cardStep
		f.Cards = append(f.Cards, Card{
			Tap: image.Rect(x, cardTop, x+cardW, lineRule), Picture: rect(x, cardTop, cardW, cardPicH), Left: true,
			Sign: rect(x, signTop, cardSign, cardSign), Name: image.Pt(x+nameX, nameY), NameRoom: cardW - nameX,
			Why: image.Pt(x, whyY), WhyRoom: cardW, WhyStep: Close, WhyLines: 3,
		})
	}
	f.lines(&g, linesY)
	g.Front = f

	s := Species{
		Picture: rect(Margin, 164, pictureW, 566), CreditY: 764,
		Why:    Words{image.Pt(sideX, 212), r - sideX, 3},
		Places: Words{image.Pt(sideX, 404), r - sideX, 3},
		Text:   image.Rect(Margin, 834, r, 1610),
		YearY:  1656, NotesY: 1958, BorrowedLines: 1, Year: Year{Bars: rect(Margin, 1680, g.Room(), 194)},
		WarnY: 1530, WarnLines: 2,
	}
	for i := range speciesButtons {
		s.Buttons = append(s.Buttons, rect(sideX, buttonTop+i*below, r-sideX, buttonH))
	}
	g.Species = s

	const buttonsY, warnY = 1810, 1956
	g.Identify = Identify{
		Questions: image.Rect(Margin, BodyTop, r, buttonsY), Below: true,
		Matches: image.Rect(Margin, BodyTop, r, buttonsY-gap),
		Buttons: image.Rect(Margin, buttonsY, r, buttonsY+buttonH), WarnY: warnY, WarnLines: 2,
	}
	g.Months, g.Tiles = g.grid(domain.Year, 2), g.grid(len(domain.Groups), 2)
	g.fields()
	return g
}
