package layout

import "image"

// Where is the page of where a species is recorded, of the WHERE mock-ups: two
// maps, their key, what the numbers mean and the list of the countries.
type Where struct {
	World, Europe image.Rectangle
	// Key are the places of the key's colours; empty where they stand in a row
	// from the first, each after the words of the last.
	Key []image.Point
	// Words is where the words start and how much room they and the list have.
	Words Words
	// Columns are the list's; Turn the foot of the page, for its arrows.
	Columns int
	Turn    image.Rectangle
}

// The parts of the list of countries and of the key.
const (
	KeySide     = 48
	KeyText     = 62 // from a colour's left edge to its words
	KeyDrop     = 43 // from its top to their baseline
	KeyApart    = 44 // from one's words to the next colour in a row
	WhereRow    = 72
	WhereColumn = 60 // between columns
	WhereArrow  = 110
)

const (
	whereTurn = 92 // the arrows' height
	whereUp   = 14 // from their foot to the rule over the controls
	keySteps  = 4
)

func (g *Geometry) turns(x int) image.Rectangle {
	return image.Rect(x, g.NavRule-whereUp-whereTurn, g.Right(), g.NavRule-whereUp)
}

func (g *Geometry) whereLandscape() {
	const (
		mapsW            = 1300
		worldH           = 520
		europeY, europeH = 694, 776
		listX            = 1380
		keyAcross        = 2
		keyStepX         = 390
		keyStepY         = 64
		wordsY           = 334
		noteLines        = 5
	)
	w := Where{World: rect(Margin, BodyTop, mapsW, worldH), Europe: rect(Margin, europeY, mapsW, europeH), Columns: 1, Turn: g.turns(listX)}
	for i := range keySteps {
		w.Key = append(w.Key, image.Pt(listX+i%keyAcross*keyStepX, BodyTop+i/keyAcross*keyStepY))
	}
	w.Words = Words{At: image.Pt(listX, wordsY), Room: g.Right() - listX, Lines: noteLines}
	g.Where = w
}

func (g *Geometry) wherePortrait() {
	const (
		worldH           = 510
		europeY, europeH = 684, 500
		keyY             = 1202
		wordsY           = 1308
		noteLines        = 2
	)
	g.Where = Where{
		World: rect(Margin, BodyTop, g.Room(), worldH), Europe: rect(Margin, europeY, g.Room(), europeH),
		Key: []image.Point{{X: Margin, Y: keyY}}, Words: Words{At: image.Pt(Margin, wordsY), Room: g.Room(), Lines: noteLines},
		Columns: 2, Turn: g.turns(Margin),
	}
}
