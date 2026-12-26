package application

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/ink"

	"wildfolio/internal/domain"
	"wildfolio/testkit"
)

// FR-030, FR-031, FR-034: two robins and one not named are one species.
func TestTheJournal(t *testing.T) {
	t.Parallel()
	k := newKit()
	yesterday := k.NewSighting(testkit.Robin)
	yesterday.Date = yesterday.Date.AddDays(-1)
	unsure := k.NewSighting(-1)
	unsure.Count, unsure.Sure = 3, false
	for _, s := range []domain.Sighting{k.NewSighting(testkit.Robin), yesterday, unsure} {
		if note, saved := k.Save(s); !saved || note != NoteSaved {
			t.Fatalf("saving says %q", note)
		}
	}
	k.open()
	j := k.Journal()
	if j.Summary != "1 species named" || j.Note != "" || len(j.Rows) != 3 {
		t.Fatalf("the journal is %+v", j)
	}
	first, last := j.Rows[0], j.Rows[2]
	if first.Title != NotNamed || first.Under != "22 December 2026, 3 seen, not sure" || first.Known {
		t.Errorf("the first row is %+v", first)
	}
	if last.Title != "Robin" || last.Date != yesterday.Date || !last.Known || last.Group != domain.Birds {
		t.Errorf("the last row is %+v", last)
	}
}

func TestChangingAndRemovingASighting(t *testing.T) {
	t.Parallel()
	k := newKit()
	k.Save(k.NewSighting(testkit.Robin))
	s := k.Journal().Rows[0].Sighting
	s.Count = 5
	if _, saved := k.Save(s); !saved || len(k.Journal().Rows) != 1 || k.Journal().Rows[0].Count != 5 {
		t.Errorf("after a change: %+v", k.Journal().Rows)
	}
	if got := RemoveQuestion(s); got != "Remove Robin, 22 December 2026?" {
		t.Errorf("asks %q", got)
	}
	if note, removed := k.Remove(s); !removed || note != NoteRemoved || len(k.Journal().Rows) != 0 || k.Journal().Summary != "0 species named" {
		t.Errorf("after removing: %q and %+v", note, k.Journal())
	}
}

// FR-033, FR-037: nothing is lost when a sighting cannot be saved; what is
// logged holds no place or note (NFR-LOG-001).
func TestASightingThatIsNotSaved(t *testing.T) {
	t.Parallel()
	k := newKit()
	s := k.NewSighting(testkit.Robin)
	s.Place, s.Note = "a secret pond", "a private note"
	tomorrow := s
	tomorrow.Date = s.Date.AddDays(1)
	if note, saved := k.Save(tomorrow); saved || note != NoteFuture {
		t.Errorf("tomorrow says %q", note)
	}
	k.journal.WriteErr = errFull
	if note, saved := k.Save(s); saved || note != NoteNotKept || len(k.Journal().Rows) != 0 {
		t.Errorf("a full disk says %q", note)
	}
	if !k.log.Says(errFull.Error()) || k.log.Says(s.Place) || k.log.Says(s.Note) {
		t.Error("the log lacks the reason or tells what the journal holds")
	}
	k.journal.ReadErr = errFull
	if k.open(); k.Journal().Note != NoteNotRead {
		t.Errorf("an unreadable journal says %q", k.Journal().Note)
	}
}

// FR-039: a species taken out of the guide keeps the name it was saved with.
func TestASpeciesNoLongerInTheGuide(t *testing.T) {
	t.Parallel()
	k := newKit()
	k.journal.Value = []domain.Sighting{{ID: 1, Key: 1, Name: "Great auk", Date: k.Today(), Count: 1, Sure: true}}
	k.open()
	if row := k.Journal().Rows[0]; row.Title != "Great auk" || row.Known {
		t.Errorf("the row is %+v", row)
	}
}

// FR-038: places are left out unless asked for.
func TestACopyOfTheJournal(t *testing.T) {
	t.Parallel()
	k := newKit()
	s := k.NewSighting(testkit.Robin)
	s.Place, s.Note = "the pond", "singing"
	k.Save(s)
	unsure := k.NewSighting(-1)
	unsure.Sure = false
	k.Save(unsure)
	if note := k.Copy(false); note != "A copy is at "+testkit.CopyPath {
		t.Errorf("copying says %q", note)
	}
	want := []string{"2026-12-22", "Robin", "Erithacus rubecula", "100", "1", "Sure", "singing"}
	if len(k.table.Rows) != 3 || !slices.Equal(k.table.Rows[2], want) || k.table.Rows[1][3] != "" || k.table.Rows[1][5] != NotSure {
		t.Errorf("the copy is %v", k.table.Rows)
	}
	for _, row := range k.table.Rows {
		if all := strings.Join(row, " "); strings.Contains(all, "place") || strings.Contains(all, s.Place) {
			t.Errorf("the copy tells a place: %q", all)
		}
	}
	if k.Copy(true); !slices.Equal(k.table.Rows[2], append(want, "the pond")) {
		t.Errorf("with places the copy is %v", k.table.Rows)
	}
	line := []ink.Stroke{ink.Drawn(ink.Ballpoint, ink.Black, []ink.Point{{X: 10, Y: 20, W: 4}})}
	k.Save(k.Journal().Rows[1].Written(domain.CountField, line).Written(domain.PlaceField, line))
	want[4] = ByHand
	if k.Copy(true); !slices.Equal(k.table.Rows[2], append(want, ByHand)) {
		t.Errorf("written by hand the copy is %v", k.table.Rows)
	}
	if row := k.Journal().Rows[1]; row.Under != "22 December 2026" {
		t.Errorf("a number written by hand reads %q", row.Under)
	}
	k.table.Err = errFull
	if note := k.Copy(false); note != NoteNotCopied || !k.log.Says(errFull.Error()) {
		t.Errorf("a copy that failed says %q", note)
	}
}

func TestTyping(t *testing.T) {
	t.Parallel()
	if got := Written("", "b", false); got != "B" {
		t.Errorf("a note starts %q", got)
	}
	if got := Written("By th", "e", false); got != "By the" {
		t.Errorf("a note goes on %q", got)
	}
	for _, c := range []struct {
		was, types string
		deletes    bool
		want       string
	}{{"", "3", false, "3"}, {"3", "0", false, "30"}, {"", "0", false, ""}, {"999", "9", false, "999"}, {"3", "x", false, "3"}, {"3", "", true, ""}} {
		if got := Counted(c.was, c.types, c.deletes); got != c.want {
			t.Errorf("%q and %q count as %q", c.was, c.types, got)
		}
	}
	if got := Sought("rob", "", true); got != "ro" {
		t.Errorf("the search is %q", got)
	}
}
