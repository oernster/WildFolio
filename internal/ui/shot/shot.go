// Package shot draws the guide's screens as the tablet shows them, one of each
// in both layouts. They are the pictures in the README and on the project
// site, written by cmd/screenshot; they are also how a change to a screen is
// looked at.
package shot

import (
	"fmt"
	"image"
	"slices"
	"time"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/writing"

	"wildfolio/internal/application"
	"wildfolio/internal/domain"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/paint"
)

// memory keeps a thing while the shots are drawn.
type memory[T any] struct{ kept T }

func (m *memory[T]) Read() (T, error) { return m.kept, nil }
func (m *memory[T]) Write(v T) error  { m.kept = v; return nil }

// today is the day the screens are drawn for.
var today = time.Date(2026, time.December, 22, 12, 0, 0, 0, time.UTC)

const (
	bird, flower = "Waxwing", "Primrose"
	other, third = "Redwing", "Robin"
	sought       = "wax"
	unknown      = "zzz"
	seen         = "14"
	written      = "Rowans by the lake"
	place        = "Hyde Park"
	fern, moss   = "Bracken", "Common haircap"
	lichen       = "Oakmoss"
	remark       = "A flock in the rowan trees beside the lake, feeding on the berries."
)

// Draw draws the screens over a guide with the pictures read answers.
func Draw(g *domain.Guide, outlines *countries.Outlines, read func(key int) (image.Image, error), about screens.About, log application.Logger) ([]shots.Shot, error) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		return nil, err
	}
	at := map[string]int{}
	for _, name := range []string{bird, flower, other, third, fern, moss, lichen} {
		i := slices.IndexFunc(g.Species, func(s domain.Species) bool { return s.Name == name })
		if i < 0 {
			return nil, fmt.Errorf("the guide has no %s to draw", name)
		}
		at[name] = i
	}
	var out []shots.Shot
	for _, geo := range []layout.Geometry{layout.Landscape, layout.Portrait} {
		p := paint.New(geo, fonts, about, paint.NewAlbum(read, log))
		d := application.Open(g, application.Ports{
			State: &memory[application.State]{}, Journal: &memory[[]domain.Sighting]{}, Notebooks: shelf{},
			Outlines: outlines, Now: func() time.Time { return today }, Log: log,
		})
		add := func(name string, drawn paint.Drawn) {
			out = append(out, shots.Shot{Name: "wildfolio-" + name + "-" + string(geo.Layout) + ".png", Image: drawn.Frame})
		}
		add("front", p.Front(d.Front(d.ThisMonth())))
		add("year", p.Year(application.YearTitle, d.Year(), d.ThisMonth()))
		add("species", p.Species(d.Page(at[bird]), ""))
		add("list", p.List(application.GroupName(domain.Birds), domain.Birds, d.Group(domain.Birds), 0, screens.NoControl))
		for name, typed := range map[string]string{"find": sought, "find-none": unknown} {
			found, none := d.Find(typed)
			add(name, p.Find(application.FindTitle, typed, found, none, 0, layout.NavFind))
		}
		add("groups", p.Groups(application.IdentifyTitle))
		add("habitats", p.Habitats(application.HabitatsTitle, d.Places()))

		identify := func(name string, group domain.Group, marked []int, chosen ...domain.Choice) {
			add(name, p.Identify(paint.Asked{
				Group: group, Questions: application.Questions(group, chosen), Matches: d.Matches(group, chosen), Marked: marked, Chosen: len(chosen) > 0,
			}))
		}
		red := domain.Choice{Question: domain.ColourKey, Answer: "red"}
		identify("identify", domain.Birds, []int{at[other], at[third]}, red)
		green := domain.Choice{Question: domain.ColourKey, Answer: "green"}
		identify("identify-none", domain.Fungi, nil, domain.Choice{Question: "shape", Answer: "bracket"}, green)
		add("compare", p.Compare(application.CompareTitle, d.Compare([]int{at[bird], at[other]})))
		add("compare-three", p.Compare(application.CompareTitle, d.Compare([]int{at[bird], at[other], at[third]})))

		first := d.NewSighting(at[flower])
		first.Date = first.Date.AddMonths(-9)
		d.Save(first)
		unnamed := d.NewSighting(-1)
		unnamed.Date, unnamed.Sure = unnamed.Date.AddDays(-1), false
		d.Save(unnamed)
		sighting := d.NewSighting(at[bird])
		sighting.Note = remark
		typed := sighting.Typing(domain.CountField, seen).Typing(domain.PlaceField, place)
		add("sighting-typed", p.Sighting(application.SightingTitle, "", typed))
		sighting = jots(d, jots(d, sighting, domain.CountField, seen), domain.PlaceField, written)
		note, _ := d.Save(sighting)
		add("journal", p.Journal(d.Journal(), 0, ""))
		add("journal-saved", p.Journal(d.Journal(), 0, note))
		add("sighting", p.Sighting(application.SightingTitle, "", d.Journal().Rows[0].Sighting))
		add("writing", p.Writing(application.NoteField, remark, geo.Letters))
		add("counting", p.Writing(application.FieldNames[domain.CountField], seen, geo.Digits))
		_, book, _ := d.Write(d.Journal().Rows[0].Sighting)
		write(book)
		page := func(l writing.Look) paint.Drawn { return paint.Drawn{Frame: p.Pad().Page(book, l).Frame} }
		add("notebook", page(writing.Look{}))
		if geo.Layout == surface.Landscape {
			add("notebook-lower", page(writing.Look{Lower: true}))
		}
		for _, tool := range []struct {
			name string
			open writing.Panel
			does notebook.Tool
		}{
			{"pens", writing.Pens, notebook.Writes}, {"highlighter", writing.Highlighters, notebook.Highlights},
			{"eraser", writing.Erasers, notebook.Rubs}, {"select", writing.Selecting, notebook.Selects},
			{"layers", writing.Layers, notebook.Writes}, {"paper", writing.Papers, notebook.Writes},
		} {
			held := book.Tools()
			held.Tool = tool.does
			book.Take(held)
			add(tool.name, page(writing.Look{Open: tool.open}))
		}
		circles(book)
		book.Copy()
		add("paste", page(writing.Look{}))
		add("plant", p.Species(d.Page(at[flower]), ""))
		later(p, d, at, add)
	}
	return out, nil
}

// later draws the pages of ferns, mosses and lichens, of where a species is
// recorded and of the bookmarks.
func later(p *paint.Painter, d *application.Desk, at map[string]int, add func(string, paint.Drawn)) {
	add("bookmarks-empty", p.Bookmarks(d.Bookmarks(), 0, ""))
	for _, name := range []string{lichen, moss, fern, flower, bird} {
		d.Bookmark(at[name])
	}
	add("bookmarks", p.Bookmarks(d.Bookmarks(), 0, ""))
	add("where", p.Where(d.Where(at[bird]), 0, ""))
	add("where-plant", p.Where(d.Where(at[flower]), 0, ""))
	add("where-picked", p.Where(d.Where(at[flower]), 0, "GB"))
	add("where-fern", p.Where(d.Where(at[fern]), 1, ""))
	for _, plant := range []struct {
		name, of string
		group    domain.Group
	}{{"fern", fern, domain.Ferns}, {"moss", moss, domain.Mosses}, {"lichen", lichen, domain.Lichens}} {
		add(plant.name, p.Species(d.Page(at[plant.of]), ""))
		add("list-"+plant.name, p.List(application.GroupName(plant.group), plant.group, d.Group(plant.group), 0, screens.NoControl))
		add("identify-"+plant.name, p.Identify(paint.Asked{
			Group: plant.group, Questions: application.Questions(plant.group, nil), Matches: d.Matches(plant.group, nil),
		}))
	}
}
