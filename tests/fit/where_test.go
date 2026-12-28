package fit

import (
	"errors"
	"image"
	"testing"

	"remarkablepro-common/infrastructure/countries"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"wildfolio/internal/application"
	"wildfolio/internal/domain"
	"wildfolio/internal/infrastructure/guide"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/paint"
	"wildfolio/testkit"
)

// Every page of where every species is recorded and of the bookmarks, all the
// guide kept, says all of its words in both layouts (FR-074, FR-081); so does
// every country tapped with the most records any species has in it (FR-092).
// The countries are the same in every region.
func TestEveryPageOfWhereFits(t *testing.T) {
	t.Parallel()
	g, err := guide.Load()
	if err != nil {
		t.Fatal(err)
	}
	outlines, err := countries.Load()
	if err != nil {
		t.Fatal(err)
	}
	log := &commonkit.Log{}
	d := application.Open(g, application.Ports{
		State: &testkit.Kept[application.State]{}, Journal: &testkit.Kept[[]domain.Sighting]{}, Notebooks: &testkit.Notebooks{}, Now: now, Log: log, Outlines: outlines.Apart(),
	})
	most := map[string]int{} // the species with the most records in a country
	for i, s := range g.Species {
		d.Bookmark(i)
		for _, r := range s.Where {
			if of, told := most[r.Country]; !told || r.Records > d.Where(of).Map.Counts[r.Country] {
				most[r.Country] = i
			}
		}
	}
	noPicture := func(int) (image.Image, error) { return nil, errors.New("not drawn here") }
	painter := func(t *testing.T, geo layout.Geometry) *paint.Painter {
		fonts, err := canvas.NewFonts()
		if err != nil {
			t.Fatal(err)
		}
		return paint.New(geo, fonts, screens.About{Title: "WildFolio"}, paint.NewAlbum(noPicture, log))
	}
	for _, geo := range []layout.Geometry{layout.Landscape, layout.Portrait} {
		p := painter(t, geo)
		for page := range screens.Pages(len(g.Species), len(geo.Rows)) {
			check(t, "the bookmarks", p.Bookmarks(d.Bookmarks(), page, ""))
		}
		for i, s := range g.Species {
			t.Run(string(geo.Layout)+" "+s.Name, func(t *testing.T) {
				t.Parallel()
				p, w := painter(t, geo), d.Where(i)
				for page, more := 0, true; more; page++ {
					drawn := p.Where(w, page, "")
					check(t, "where "+s.Name+" is", drawn)
					more = false
					for _, spot := range drawn.Spots {
						more = more || spot.Act == paint.Turn && spot.At > page
					}
				}
				for code, of := range most {
					if of == i {
						check(t, "picking "+g.Countries[code], p.Where(w, 0, code))
					}
				}
			})
		}
		for code := range g.Countries {
			if _, told := most[code]; !told {
				check(t, "picking "+g.Countries[code], p.Where(d.Where(0), 0, code))
			}
		}
	}
}
