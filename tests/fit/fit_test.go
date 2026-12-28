// Package fit lays every page the guide built in can show and holds its words
// to their places.
package fit

import (
	"errors"
	"fmt"
	"image"
	"testing"
	"time"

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

// Every page the guide built in can show, for every region in both layouts,
// says all of its words and has no two places to tap over each other
// (FR-013, FR-026, NFR-LEGIBLE-001).
func TestEveryPageOfTheGuideFits(t *testing.T) {
	t.Parallel()
	g, err := guide.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, geo := range []layout.Geometry{layout.Landscape, layout.Portrait} {
		for r := range application.RegionNames() {
			t.Run(fmt.Sprintf("%s %s", geo.Layout, application.RegionNames()[r]), func(t *testing.T) {
				t.Parallel()
				fonts, err := canvas.NewFonts()
				if err != nil {
					t.Fatal(err)
				}
				log := &commonkit.Log{}
				noPicture := func(int) (image.Image, error) { return nil, errors.New("not drawn here") }
				d := application.Open(g, application.Ports{
					State: &testkit.Kept[application.State]{Value: application.State{Region: domain.Region(r)}}, Journal: &testkit.Kept[[]domain.Sighting]{}, Notebooks: &testkit.Notebooks{},
					Now: now, Log: log,
				})
				everyPage(t, d, paint.New(geo, fonts, screens.About{Title: "WildFolio"}, paint.NewAlbum(noPicture, log)))
			})
		}
	}
}

func now() time.Time { return time.Date(2026, time.December, 22, 0, 0, 0, 0, time.UTC) }

// check fails when a page cuts any words or has two places to tap over each
// other or one off the frame.
func check(t *testing.T, what string, drawn paint.Drawn) {
	for _, words := range drawn.Cut {
		t.Errorf("%s cuts %q", what, words)
	}
	for i, s := range drawn.Spots {
		if !s.Box.In(drawn.Frame.Bounds()) {
			t.Errorf("%s has a place to tap at %v, off the frame", what, s.Box)
		}
		for _, o := range drawn.Spots[:i] {
			if s.Box.Overlaps(o.Box) {
				t.Errorf("%s has two places to tap over each other: %+v and %+v", what, s, o)
			}
		}
	}
}

func everyPage(t *testing.T, d *application.Desk, p *paint.Painter) {
	geo := p.Geometry()
	check := func(what string, drawn paint.Drawn) { check(t, what, drawn) }
	for m := range domain.Month(domain.Year) {
		check("the front page of "+application.MonthName(m), p.Front(d.Front(m)))
	}
	check("the year", p.Year(application.YearTitle, d.Year(), d.ThisMonth()))
	for i, s := range d.Guide.Species {
		check(s.Name, p.Species(d.Page(i), ""))
		check("comparing "+s.Name, p.Compare(application.CompareTitle, d.Compare(append([]int{i}, d.Guide.Alike(i)...))))
	}
	for i, h := range domain.Habitats {
		items := d.Habitat(h)
		for page := range screens.Pages(len(items), len(geo.Rows)) {
			check(fmt.Sprintf("page %d of habitat %d", page, i), p.List(application.HabitatName(h), "", items, page, layout.NavHabitats))
		}
	}
	check("the habitats", p.Habitats(application.HabitatsTitle, d.Places()))
	check("the groups", p.Groups(application.IdentifyTitle))
	for _, g := range domain.Groups {
		for page := range screens.Pages(len(d.Group(g)), len(geo.Rows)) {
			check(fmt.Sprintf("page %d of the list of %s", page, g), p.List(application.GroupName(g), g, d.Group(g), page, screens.NoControl))
		}
		asked := func(chosen []domain.Choice) {
			matches := d.Matches(g, chosen)
			for page := range max(1, len(matches)) {
				check(fmt.Sprintf("asking of %s, %v", g, chosen), p.Identify(paint.Asked{
					Group: g, Questions: application.Questions(g, chosen), Matches: matches, Chosen: len(chosen) > 0, Page: page,
				}))
			}
		}
		asked(nil)
		for _, q := range application.Questions(g, nil) {
			for _, o := range q.Options {
				asked(application.Choose(g, nil, o))
			}
		}
	}
}
