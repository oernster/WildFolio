package paint

import (
	"bytes"
	"image"
	"image/color"
	"slices"
	"testing"

	"remarkablepro-common/domain/geography"
	commonkit "remarkablepro-common/testkit"

	"wildfolio/internal/application"
	"wildfolio/internal/domain"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/theme"
	"wildfolio/testkit"
)

// acts are the places drawn that do act.
func acts(d Drawn, act Act) (out []Spot) {
	for _, s := range d.Spots {
		if s.Act == act {
			out = append(out, s)
		}
	}
	return out
}

// FR-070, FR-072: each country is in the shade of its records on both maps, one
// with none white; the key shows every shade.
func TestTheMapsAreShaded(t *testing.T) {
	t.Parallel()
	d := desk()
	w := d.Where(testkit.Primrose)
	for _, g := range both {
		p := painterIn(t, g, NewAlbum(noPicture, &commonkit.Log{}))
		page := p.Where(w, 0, "")
		at := func(which int, lon, lat float64) color.RGBA {
			r, m := p.charted(w, which)
			x, y := m.Pixel(geography.Place{Lon: lon, Lat: lat})
			return page.Frame.RGBAAt(r.Min.X+int(x), r.Min.Y+int(y))
		}
		for name, c := range map[string]struct {
			got, want color.RGBA
		}{
			"France":              {at(worldMap, 3, 46), theme.Shades.Counted(application.ManyRecords)},
			"France, closer":      {at(europeMap, 3, 46), theme.Shades.Counted(application.ManyRecords)},
			"New Zealand":         {at(worldMap, 172, -42), theme.Shades.Counted(application.SomeRecords)},
			"the United States":   {at(worldMap, -110, 40), theme.Shades.Counted(application.FewRecords)},
			"Brazil":              {at(worldMap, -50, -10), theme.White},
			"a land with no name": {at(worldMap, -38, 22), theme.White},
		} {
			if c.got != c.want {
				t.Errorf("%s: %s is %v, want %v", g.Layout, name, c.got, c.want)
			}
		}
		key := g.Where.Key[0].Add(image.Pt(layout.KeySide/2, layout.KeySide/2))
		if got := page.Frame.RGBAAt(key.X, key.Y); got != theme.Shades[0].Col {
			t.Errorf("%s: the key starts with %v", g.Layout, got)
		}
	}
}

// FR-074: an arrow is drawn only where it leads; every page shows other
// countries.
func TestTheListOfCountriesTurns(t *testing.T) {
	t.Parallel()
	d := desk()
	for _, g := range both {
		p := painterIn(t, g, NewAlbum(noPicture, &commonkit.Log{}))
		if few := acts(p.Where(d.Where(testkit.Primrose), 0, ""), Turn); len(few) != 0 {
			t.Errorf("%s: four countries turn to %v", g.Layout, few)
		}
		var before []byte
		page := 0
		for {
			drawn := p.Where(d.Where(testkit.Robin), page, "")
			if bytes.Equal(before, drawn.Frame.Pix) || len(drawn.Cut) != 0 {
				t.Fatalf("%s: page %d is as the one before or cuts %q", g.Layout, page, drawn.Cut)
			}
			before = slices.Clone(drawn.Frame.Pix)
			to := acts(drawn, Turn)
			back := slices.ContainsFunc(to, func(s Spot) bool { return s.At == page-1 })
			if back != (page > 0) {
				t.Errorf("%s: page %d turns to %v", g.Layout, page, to)
			}
			if !slices.ContainsFunc(to, func(s Spot) bool { return s.At == page+1 }) {
				break
			}
			page++
		}
		if page == 0 {
			t.Errorf("%s: %d countries are on one page", g.Layout, testkit.ManyCountries)
		}
	}
}

// FR-092: the country picked has a thick line round it; where a tap falls is
// told in the pixels of its own map.
func TestACountryPickedIsMarked(t *testing.T) {
	t.Parallel()
	d := desk()
	w := d.Where(testkit.Primrose)
	for _, g := range both {
		p := painterIn(t, g, NewAlbum(noPicture, &commonkit.Log{}))
		dark := func(picked string) (n int) {
			frame := p.Where(w, 0, picked).Frame
			for y := g.Where.Europe.Min.Y; y < g.Where.Europe.Max.Y; y++ {
				for x := g.Where.Europe.Min.X; x < g.Where.Europe.Max.X; x++ {
					if frame.RGBAAt(x, y) == theme.Black {
						n++
					}
				}
			}
			return n
		}
		if dark("FR") <= dark("") {
			t.Errorf("%s: nothing marks the country picked", g.Layout)
		}
		r, m := p.charted(w, europeMap)
		x, y := m.Pixel(geography.Place{Lon: 3, Lat: 46})
		on, at := p.OnMap(w, europeMap, r.Min.Add(image.Pt(int(x), int(y))))
		if code := d.CountryAt(on, at); code != "FR" {
			t.Errorf("%s: a tap on France is on %q", g.Layout, code)
		}
	}
}

// FR-071, FR-079: "Where" only for a species recorded somewhere; the bookmark's
// button does what it says.
func TestTheButtonsOfASpecies(t *testing.T) {
	t.Parallel()
	d := desk()
	d.Bookmark(testkit.Primrose)
	for _, g := range both {
		p := painterIn(t, g, NewAlbum(noPicture, &commonkit.Log{}))
		for i, want := range map[int]map[Act]int{
			testkit.Primrose: {Where: 1, Forget: 1, Keep: 0, Alike: 1}, testkit.Waxwing: {Where: 0, Forget: 0, Keep: 1, Alike: 1},
		} {
			drawn := p.Species(d.Page(i), "")
			for act, n := range want {
				if got := len(acts(drawn, act)); got != n {
					t.Errorf("%s: species %d has %d places that do %d, want %d", g.Layout, i, got, act, n)
				}
			}
		}
	}
}

// FR-081: each bookmark opens its species or lets it go; with none the page
// says how to keep one.
func TestThePageOfBookmarks(t *testing.T) {
	t.Parallel()
	d := desk()
	for _, g := range both {
		p := painterIn(t, g, NewAlbum(noPicture, &commonkit.Log{}))
		if none := p.Bookmarks(nil, 0, ""); len(acts(none, Forget)) != 0 || len(none.Cut) != 0 || len(acts(none, Back)) != 1 {
			t.Errorf("%s: with no bookmarks the page has %v and cuts %q", g.Layout, none.Spots, none.Cut)
		}
		var all []application.Item
		for i := range d.Guide.Species {
			all = append(all, d.Page(i).Item)
		}
		for _, note := range []string{"", application.NoteNoBookmark} {
			full := p.Bookmarks(all, 0, note)
			if len(acts(full, Forget)) != len(g.Rows) || len(acts(full, Species)) != len(g.Rows) || len(full.Cut) != 0 {
				t.Errorf("%s: a full page has %d to let go and cuts %q", g.Layout, len(acts(full, Forget)), full.Cut)
			}
		}
	}
}

// FR-089, FR-090: a plant has a row for each thing known of it; none for what
// is not.
func TestTheRowsOfAPlantsYear(t *testing.T) {
	t.Parallel()
	d := desk()
	for _, g := range both {
		p := painterIn(t, g, NewAlbum(noPicture, &commonkit.Log{}))
		s := p.sheet()
		rows := func(i int, m domain.Month) int {
			before := slices.Clone(s.Canvas.Img.Pix)
			s.year(g.Species.Year, d.Page(i).Item)
			defer copy(s.Canvas.Img.Pix, before)
			n := 0
			for _, r := range g.Species.Year.Plant(2).Rows {
				cell := layout.Month(r, m)
				if s.Canvas.Img.RGBAAt(cell.Min.X+cell.Dx()/2, r.Min.Y+r.Dy()/2) == theme.Group(d.Guide.Species[i].Group).Ground {
					n++
				}
			}
			return n
		}
		for m, want := range map[domain.Month]int{testkit.July: 2, testkit.October: 1, testkit.January: 0} {
			if got := rows(testkit.Bracken, m); got != want {
				t.Errorf("%s: in month %d a fern is marked in %d rows, want %d", g.Layout, m, got, want)
			}
		}
	}
}
