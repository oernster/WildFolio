package layout

import (
	"image"
	"testing"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/keys"

	"wildfolio/internal/domain"
)

var both = []Geometry{Landscape, Portrait}

// apart fails when any two of the places named overlap or one leaves within.
func apart(t *testing.T, screen string, within image.Rectangle, places ...image.Rectangle) {
	t.Helper()
	for i, r := range places {
		if r.Empty() || !r.In(within) {
			t.Errorf("%s: place %d at %v leaves %v", screen, i, r, within)
		}
		for j, o := range places[:i] {
			if r.Overlaps(o) {
				t.Errorf("%s: places %d at %v and %d at %v overlap", screen, j, o, i, r)
			}
		}
	}
}

// Nothing on a screen lies on anything else or on the controls along the foot.
func TestThePartsOfEachScreenStayApart(t *testing.T) {
	t.Parallel()
	boxes := func(board []keys.Key) (out []image.Rectangle) {
		for _, k := range board {
			out = append(out, k.Box)
		}
		return out
	}
	join := func(all ...[]image.Rectangle) (out []image.Rectangle) {
		for _, a := range all {
			out = append(out, a...)
		}
		return out
	}
	for _, g := range both {
		name := string(g.Layout)
		page, body := image.Rect(0, 0, g.Width, g.NavRule), image.Rect(Margin, BodyTop, g.Right(), g.NavRule)
		bar := []image.Rectangle{g.Reader.StoryBack, g.Reader.StoryPrev, g.Reader.StoryNext}

		front := join([]image.Rectangle{g.Front.Mark, g.Front.Earlier, g.Front.Later, g.Front.Month, g.Front.Bookmarks, g.Front.Region, g.Front.Lead.Tap}, g.Front.Tiles, g.Front.Lines)
		for _, c := range g.Front.Cards {
			front = append(front, c.Tap)
			if !c.Picture.In(c.Tap) || !c.Sign.In(c.Tap) || c.Picture.Overlaps(c.Sign) {
				t.Errorf("%s: a card's picture %v and sign %v do not sit in %v", name, c.Picture, c.Sign, c.Tap)
			}
		}
		apart(t, name+" front", page, front...)
		if n := 1 + len(g.Front.Cards) + len(g.Front.Lines); n > domain.FrontSize || len(g.Front.Tiles) != len(domain.Groups)+1 {
			t.Errorf("%s: the front page has room for %d species and %d tiles", name, n, len(g.Front.Tiles))
		}

		apart(t, name+" year", body, g.Months...)
		apart(t, name+" groups", body, g.Groups...)
		apart(t, name+" habitats", body, g.Habitats...)
		apart(t, name+" where", body, g.Where.World, g.Where.Europe, g.Where.Turn, image.Rectangle{Min: g.Where.Words.At, Max: image.Pt(g.Right(), g.Where.Turn.Min.Y)})
		apart(t, name+" list", body, join(g.Rows, bar)...)
		apart(t, name+" find", body, join([]image.Rectangle{g.Typed}, g.Found, boxes(g.Keys))...)
		apart(t, name+" journal", body, join(g.Entries, bar)...)
		apart(t, name+" sighting", body, sightingParts(g)...)
		apart(t, name+" counting", body, join([]image.Rectangle{g.Page}, boxes(g.Digits))...)
		apart(t, name+" writing", body, join([]image.Rectangle{g.Page}, boxes(g.Letters))...)
		if !g.MenuControl.In(image.Rect(0, g.NavRule, g.Width, g.Height)) {
			t.Errorf("%s: the menu's button is at %v", name, g.MenuControl)
		}
		if len(g.Months) != domain.Year || len(g.Groups) != len(domain.Groups) || len(g.Habitats) != len(domain.Habitats) || len(g.Found) == 0 {
			t.Errorf("%s: %d months, %d groups, %d habitats and %d rows for what is found", name, len(g.Months), len(g.Groups), len(g.Habitats), len(g.Found))
		}
	}
}

func sightingParts(g Geometry) []image.Rectangle {
	parts := g.Fields
	for _, b := range g.Boxes {
		parts = append(parts, b.Type, b.Clear, b.Area)
	}
	return parts
}

// FR-069: a box holds the same writing whichever way the tablet is held.
func TestTheBoxesAreAlikeBothWaysUp(t *testing.T) {
	t.Parallel()
	const slack = 1.5
	for _, g := range both {
		for f, b := range g.Boxes {
			whole := Whole(domain.Field(f))
			foot := b.OnPage(b.Area.Max, false)
			if dx, dy := foot.X-whole.X1, foot.Y-whole.Y1; max(dx, -dx, dy, -dy) > slack {
				t.Errorf("%s: box %d holds %v, want %v", g.Layout, f, foot, whole)
			}
		}
	}
}

// A species' picture, year and buttons keep clear of each other; a plant's
// rows stay inside what its bars gave up.
func TestTheSpeciesPagesPartsStayApart(t *testing.T) {
	t.Parallel()
	for _, g := range both {
		s, name := g.Species, string(g.Layout)
		body := image.Rect(Margin, 0, g.Right(), g.NavRule)
		b := s.Buttons
		apart(t, name, body, s.Picture, s.Year.Bars, b.Saw, b.Alike, b.Read, b.Where, b.Keep, g.Back())
		apart(t, name+" recorded nowhere", body, s.Picture, s.Year.Bars, b.Saw, b.AlikeAlone, b.Read, b.Keep, g.Back())
		if foot := s.CreditY + (CreditLines-1)*NoteStep; foot >= min(s.YearY, s.Year.Bars.Min.Y) {
			t.Errorf("%s: the credit's last line at %d is on the year", name, foot)
		}
		for rows := range 3 {
			if rows > 0 {
				plant := s.Year.Plant(rows)
				apart(t, name+" plant", image.Rect(Margin, s.Year.Bars.Min.Y, g.Right(), s.Year.Bars.Max.Y+InitialDrop), append(plant.Rows, plant.Bars)...)
				if len(plant.Rows) != rows {
					t.Errorf("%s: %d rows for %d", name, len(plant.Rows), rows)
				}
			}
		}
		if notes := s.NotesY + (s.NoteLines-1)*NoteStep; notes >= g.NavRule || s.NoteLines < s.BorrowedLines+2 {
			t.Errorf("%s: the notes end at %d, past the rule at %d", name, notes, g.NavRule)
		}
	}
}

// The twelve months fill a row with none over another.
func TestTheMonthsOfARow(t *testing.T) {
	t.Parallel()
	row := image.Rect(7, 0, 1000, 10)
	x := row.Min.X
	for m := range domain.Month(domain.Year) {
		r := Month(row, m)
		if r.Min.X != x || r.Empty() {
			t.Errorf("month %d is at %v, not from %d", m, r, x)
		}
		x = r.Max.X
	}
	if x != row.Max.X {
		t.Errorf("the months end at %d", x)
	}
}

// Every letter has one key on each keyboard; the middle of each answers it.
func TestEveryKeyAnswers(t *testing.T) {
	t.Parallel()
	for _, g := range both {
		for _, board := range [][]keys.Key{g.Keys, g.Letters} {
			seen := map[string]int{}
			for _, k := range board {
				if got, ok := keys.Pressed(board, k.Box.Min.Add(k.Box.Size().Div(2))); !ok || got != k {
					t.Errorf("%s: %+v answers %+v", g.Layout, k, got)
				}
				seen[k.Types]++
			}
			for l := 'a'; l <= 'z'; l++ {
				if seen[string(l)] != 1 {
					t.Errorf("%s: %q has %d keys", g.Layout, l, seen[string(l)])
				}
			}
		}
	}
}

// FR-032: a number has the ten digits and Delete, nothing else.
func TestANumberHasDigitsAlone(t *testing.T) {
	t.Parallel()
	for _, g := range both {
		var types string
		for _, k := range g.Digits[:len(g.Digits)-1] {
			types += k.Types
		}
		if last := g.Digits[len(g.Digits)-1]; types != "1234567890" || last.Does != keys.Delete {
			t.Errorf("%s: the keys type %q and end in %+v", g.Layout, types, last)
		}
	}
}

// NFR-LEGIBLE-001.
func TestNoTextIsTooSmall(t *testing.T) {
	t.Parallel()
	const comfortable, least = 52, 30
	for _, px := range []int{ReadPx, HeadPx, LeadPx, TitlePx, AppPx, keys.Px} {
		if px < comfortable {
			t.Errorf("text of %d px", px)
		}
	}
	for _, px := range []int{InitialPx, CreditPx} {
		if px < least {
			t.Errorf("small text of %d px", px)
		}
	}
}

func TestEachLayoutHasItsGeometry(t *testing.T) {
	t.Parallel()
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		if For(l).Layout != l {
			t.Errorf("%s has the other's geometry", l)
		}
	}
}
