package application

import (
	"image"
	"testing"

	"remarkablepro-common/domain/geography"

	"wildfolio/testkit"
)

// FR-071, FR-073 to FR-076.
func TestWhereASpeciesIsRecorded(t *testing.T) {
	t.Parallel()
	d := newKit()
	if !d.Page(testkit.Robin).Recorded || d.Page(testkit.Waxwing).Recorded {
		t.Error("a page of where is offered for the wrong species")
	}
	robin := d.Where(testkit.Robin)
	if len(robin.Countries) != testkit.ManyCountries || robin.Total != "Countries: 30" || robin.Introduced != "" || robin.Credit != "Records: GBIF.org. Outlines: Natural Earth." {
		t.Errorf("the robin's page says %q, %q and %q of %d", robin.Total, robin.Introduced, robin.Credit, len(robin.Countries))
	}
	if first := robin.Countries[0]; first != (Country{Code: "GB", Name: "United Kingdom", Count: "1.4M", Records: 1_445_848}) {
		t.Errorf("first comes %+v", first)
	}
	primrose := d.Where(testkit.Primrose)
	if primrose.Introduced != "Introduced (Kew): 2" || primrose.Credit != "Records: GBIF.org. Introduced: World Checklist of Vascular Plants, Kew. Outlines: Natural Earth." {
		t.Errorf("the primrose's page says %q and %q", primrose.Introduced, primrose.Credit)
	}
	if last := primrose.Countries[3]; !last.Introduced || primrose.Countries[0].Introduced || primrose.Countries[0].Count != "22,898" || primrose.Map.Counts["US"] != 9 {
		t.Errorf("the primrose is in %+v", primrose.Countries)
	}
}

func TestHowANumberIsWritten(t *testing.T) {
	t.Parallel()
	for n, want := range map[int]string{7: "7", 1_000: "1,000", 999_999: "999,999", 1_000_000: "1.0M", 1_949_999: "1.9M", 1_950_000: "2.0M", 28_240_001: "28.2M"} {
		if got := counted(n); got != want {
			t.Errorf("%d is written %q, want %q", n, got, want)
		}
	}
}

// FR-092: a tap names the country under it with its records, none too; a tap
// beside a small island with records finds it; the sea has no name.
func TestACountryTapped(t *testing.T) {
	t.Parallel()
	d := newKit()
	w := d.Where(testkit.Primrose)
	m := w.Map
	const wide, tall = 1300, 520
	m.Frame = World.On(World.Whole(), wide, tall)
	at := func(lon, lat float64) image.Point {
		x, y := m.Pixel(geography.Place{Lon: lon, Lat: lat})
		return image.Pt(int(x), int(y))
	}
	for name, c := range map[string]struct {
		at         image.Point
		code, says string
	}{
		"in France":        {at(3, 46), "FR", "France: 22,898"},
		"in Brazil":        {at(-50, -10), "BR", "Brazil: none"},
		"off New Zealand":  {at(177, -42), "NZ", "New Zealand: 10"},
		"at sea":           {at(80, -20), "", "Countries: 4"},
		"on one not named": {at(-38, 22), "", "Countries: 4"},
	} {
		code := d.CountryAt(m, c.at)
		if code != c.code || w.One(code) != c.says {
			t.Errorf("%s: %q says %q, want %q and %q", name, code, w.One(code), c.code, c.says)
		}
	}
}
