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
	Mark           image.Rectangle
	NameY, TagY    int
	Earlier, Later image.Rectangle // either side of the month
	Month, Region  image.Rectangle
	Bookmarks      image.Rectangle
	Rules          []Rule
	// Tiles are the groups' with that of any species after them.
	Tiles            []image.Rectangle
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
		region        = 500
		bookmarks     = 420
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
	f.Bookmarks = rect((f.Later.Max.X+f.Region.Min.X-bookmarks)/2, arrowTop, bookmarks, arrow)
	return f
}

// tiles places the groups with any species after them, across in a row.
func (f *Front) tiles(g *Geometry, across int) {
	const top, height, apart, under = 326, 70, 12, 10
	w := (g.Room() - (across-1)*apart) / across
	for i := range len(domain.Groups) + 1 {
		f.Tiles = append(f.Tiles, rect(Margin+i%across*(w+apart), top+i/across*(height+under), w, height))
	}
}

// lines places the species told of in a line each.
func (f *Front) lines(g *Geometry, firstBaseline, frontLines int) {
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
	// Beside is how tall the reason and the habitats may be together before the
	// reason takes its shorter form; 0 where they are not one above the other.
	Beside  int
	Buttons SpeciesButtons
	// Text is where the opening is with what to look for beneath it.
	Text image.Rectangle
	// YearY is the baseline of the year's heading; NotesY of the first note.
	YearY, NotesY int
	// BorrowedLines are what a note on borrowed months may take; NoteLines all
	// the notes before the year gives up room for one more.
	BorrowedLines, NoteLines int
	Year                     Year
	// WarnY is the baseline of the first line of a warning in Text's column.
	WarnY, WarnLines int
}

// SpeciesButtons are the buttons of a species' page: "I saw this", "Compare",
// "Read more", "Where" and "Bookmark". AlikeAlone is that of "Compare" for a
// species with no page of where.
type SpeciesButtons struct {
	Saw, Alike, AlikeAlone, Read, Where, Keep image.Rectangle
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
		leadTop           = 574
		leadW, leadH      = 630, 410
		wordsX, wordsEnd  = 694, 1270
		openTop           = 990
		openLines         = 4
		divide, divideEnd = 1285, 1266
		cardX, cardStep   = 1300, 232
		cardPicW          = 176
		cardPicH          = 212
		lineRule          = 1282
		linesY, linesN    = 1342, 3
		half              = 960
		textX             = 1050
		buttonH           = 88
		buttonGap         = 12
		buttonTop         = 738
		whereTop, whereW  = 842, 230
		keepW, keepGap    = 410, 16
	)
	g := base(surface.Landscape)
	r := g.Right()
	f := g.masthead()
	f.tiles(&g, 4)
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
	f.lines(&g, linesY, linesN)
	g.Front = f

	s := Species{
		Picture: rect(Margin, 164, half, 480), CreditY: 678,
		Why:    Words{image.Pt(textX, 212), r - textX, 2},
		Places: Words{image.Pt(Margin, 886), half, 3},
		Text:   image.Rect(textX, 296, r, 1470),
		YearY:  1074, NotesY: 1372, BorrowedLines: 2, NoteLines: 4, Year: Year{Bars: rect(Margin, 1098, half, 200)},
		WarnY: 1390, WarnLines: 2,
	}
	x, back := Margin, g.Back()
	button := func(w int) image.Rectangle {
		at := rect(x, buttonTop, w, buttonH)
		x += w + buttonGap
		return at
	}
	s.Buttons = SpeciesButtons{Saw: button(310), Alike: button(285), Read: button(341), Where: rect(Margin+half-whereW, whereTop, whereW, buttonH)}
	s.Buttons.AlikeAlone = s.Buttons.Alike
	s.Buttons.Keep = rect(back.Min.X-keepGap-keepW, back.Min.Y, keepW, back.Dy())
	g.Species = s

	const askW, askRule, matchX, buttonsY, warnY = 960, 1030, 1060, 1290, 1446
	g.Identify = Identify{
		Questions: image.Rect(Margin, BodyTop, Margin+askW, warnY-Step),
		Matches:   image.Rect(matchX, BodyTop, r, buttonsY-gap),
		Rule:      Rule{image.Pt(askRule, BodyTop), image.Pt(askRule, warnY-Step), 2},
		Buttons:   image.Rect(matchX, buttonsY, r, buttonsY+buttonH), WarnY: warnY, WarnLines: 1,
	}
	g.Months, g.Groups, g.Habitats = g.grid(domain.Year, 4), g.grid(len(domain.Groups), 4), g.grid(len(domain.Habitats), 4)
	g.whereLandscape()
	g.fields()
	return g
}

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
		leadTop          = 650
		leadW, leadH     = 750, 500
		wordsX           = 814
		cardRule         = 1268
		cardTop          = 1286
		cardStep, cardW  = 520, 500
		cardPicH         = 210
		lineRule         = 1760
		linesY, linesN   = 1822, 4
		pictureW         = 900
		sideX            = 970
		buttonH          = 84
		tall, below      = 70, 78 // of a species' buttons
		buttonTop        = 520
		whereW, whereGap = 250, 10
	)
	g := base(surface.Portrait)
	r := g.Right()
	f := g.masthead()
	f.tiles(&g, 3)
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
	f.lines(&g, linesY, linesN)
	g.Front = f

	s := Species{
		Picture: rect(Margin, 164, pictureW, 566), CreditY: 764,
		Why:    Words{image.Pt(sideX, 212), r - sideX, 3},
		Places: Words{image.Pt(sideX, 400), r - sideX, 3}, Beside: 340,
		Text:  image.Rect(Margin, 834, r, 1610),
		YearY: 1656, NotesY: 1958, BorrowedLines: 1, NoteLines: 3, Year: Year{Bars: rect(Margin, 1680, g.Room(), 194)},
		WarnY: 1530, WarnLines: 2,
	}
	row := func(i int) image.Rectangle { return rect(sideX, buttonTop+i*below, r-sideX, tall) }
	s.Buttons = SpeciesButtons{Saw: row(0), Alike: row(1), AlikeAlone: row(1), Where: row(1), Read: row(2), Keep: row(3)}
	s.Buttons.Where.Min.X = r - whereW
	s.Buttons.Alike.Max.X = r - whereW - whereGap
	g.Species = s

	const buttonsY, warnY = 1810, 1956
	g.Identify = Identify{
		Questions: image.Rect(Margin, BodyTop, r, buttonsY), Below: true,
		Matches: image.Rect(Margin, BodyTop, r, buttonsY-gap),
		Buttons: image.Rect(Margin, buttonsY, r, buttonsY+buttonH), WarnY: warnY, WarnLines: 2,
	}
	g.Months, g.Groups, g.Habitats = g.grid(domain.Year, 2), g.grid(len(domain.Groups), 3), g.grid(len(domain.Habitats), 2)
	g.wherePortrait()
	g.fields()
	return g
}
