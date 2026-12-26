package application

import (
	"testing"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"

	"wildfolio/internal/domain"
	"wildfolio/testkit"
)

// written opens the notebook of a robin seen today.
func written(t *testing.T) (*kit, *notebook.Notebook) {
	t.Helper()
	k := newKit()
	_, n, note := k.Write(k.NewSighting(testkit.Robin))
	if n == nil || note != "" {
		t.Fatalf("no notebook: %q", note)
	}
	return k, n
}

func at(x, y float64) ink.Point { return ink.Point{X: x, Y: y} }

// draws draws the pen through places; it answers where the page changed.
func draws(n *notebook.Notebook, through ...ink.Point) (box ink.Box) {
	box = n.Down(through[0], surface.Plain)
	for _, p := range through[1:] {
		box = box.With(n.Moved(p, surface.Plain))
	}
	return box.With(n.Up())
}

func count(n *notebook.Notebook) int { return len(n.Page().Layer().Strokes) }

// FR-050, FR-064: a new sighting is saved first; its pages are there again.
func TestWritingInANewSighting(t *testing.T) {
	t.Parallel()
	k := newKit()
	s, n, _ := k.Write(k.NewSighting(testkit.Robin))
	if s.ID == 0 || len(k.Journal().Rows) != 1 || n.Title != "Robin, 22 December 2026" || n.Where() != "Page 1 of 1" || n.Unsaved() {
		t.Fatalf("sighting %d has the notebook %q, %q", s.ID, n.Title, n.Where())
	}
	box := draws(n, at(100, 100), at(200, 100), at(200.5, 100))
	if count(n) != 1 || box.Empty() || !n.Unsaved() || len(n.Page().Layer().Strokes[0].Points) != 2 {
		t.Fatalf("%d strokes, changed in %v", count(n), box)
	}
	if n.Saved(n.Saving()()) || n.Unsaved() {
		t.Error("it is not saved")
	}
	k.open()
	if _, again, _ := k.Write(k.Journal().Rows[0].Sighting); count(again) != 1 {
		t.Errorf("%d strokes when opened again", count(again))
	}
}

func TestANotebookThatCannotBeKept(t *testing.T) {
	t.Parallel()
	k := newKit()
	k.journal.WriteErr = errFull
	if _, n, note := k.Write(k.NewSighting(testkit.Robin)); n != nil || note != NoteNotKept {
		t.Errorf("a sighting that is not saved has a notebook; it says %q", note)
	}
	k.journal.WriteErr = nil
	k.books.Set(errFull, nil, errFull)
	s, n, _ := k.Write(k.NewSighting(testkit.Robin))
	if n.Note() != notebook.NotRead || n.Pages() != 1 {
		t.Errorf("an unreadable notebook says %q", n.Note())
	}
	if k.RemoveLabel(s) != RemoveYes {
		t.Errorf("its button is %q", k.RemoveLabel(s))
	}
	if _, removed := k.Remove(s); !removed || !k.log.Says("removing a notebook") {
		t.Error("a notebook that stays is not logged")
	}
}

// FR-066.
func TestRemovingSaysWhatGoes(t *testing.T) {
	t.Parallel()
	k, n := written(t)
	s := k.Journal().Rows[0].Sighting
	for _, want := range []string{"Remove it with its written page", "Remove it with its 2 written pages"} {
		draws(n, at(100, 100), at(200, 100))
		n.Saved(n.Saving()())
		if got := k.RemoveLabel(s); got != want {
			t.Errorf("the button is %q, want %q", got, want)
		}
		n.AddPage()
	}
	k.Remove(s)
	if b, _ := k.books.Read(s.ID); len(b.Pages) != 0 {
		t.Error("the notebook stays")
	}
}

// FR-052: the pens are kept beside the region.
func TestTheToolsAreKept(t *testing.T) {
	t.Parallel()
	k, n := written(t)
	n.Take(n.Tools().WithPen(ink.Paintbrush).WithHue(ink.Red))
	k.SetRegion(domain.Wales)
	k.open()
	if got := k.kit.Tools(); got.Pen != ink.Paintbrush || got.Hue != ink.Red || k.Region() != domain.Wales {
		t.Errorf("opened again the tools are %+v", got)
	}
	k.state.WriteErr = errFull
	_, n, _ = k.Write(k.NewSighting(testkit.Robin))
	if n.Take(n.Tools().WithHue(ink.Blue)); !k.log.Says("keeping the pens") {
		t.Error("tools that are not kept are not logged")
	}
}

// FR-069: a box is written in from what its field holds.
func TestWritingInABox(t *testing.T) {
	t.Parallel()
	k := newKit()
	s := k.NewSighting(testkit.Robin)
	n := k.Jot(s, domain.PlaceField)
	draws(n, at(100, 100), at(200, 100))
	n = k.Jot(s.Written(domain.PlaceField, n.Strokes()), domain.PlaceField)
	if draws(n, at(100, 200), at(200, 200)); len(n.Strokes()) != 2 {
		t.Errorf("%d strokes", len(n.Strokes()))
	}
}
