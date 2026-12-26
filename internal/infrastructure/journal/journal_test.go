package journal

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"

	"wildfolio/internal/domain"
)

var day = dates.Date{Year: 2026, Month: 12, Day: 22}

// FR-032, FR-069: what was typed and what was written are as they were left.
func TestTheJournalIsKeptWhole(t *testing.T) {
	t.Parallel()
	f := At(filepath.Join(t.TempDir(), "journal.json"))
	if all, err := f.Read(); err != nil || all != nil {
		t.Fatalf("with none kept: %+v, %v", all, err)
	}
	line := ink.Drawn(ink.Ballpoint, ink.Black, []ink.Point{{X: 100.5, Y: 200, W: 4.2}, {X: 90, Y: 210.7, W: 5}})
	typed := domain.Sighting{ID: 1, Key: 9, Name: "Robin", Date: day, Count: 14, Sure: true, Place: "The gate", Note: "Singing"}
	want := []domain.Sighting{typed, domain.Sighting{ID: 2, Date: day}.Written(domain.PlaceField, []ink.Stroke{line, line})}
	if err := f.Write(want); err != nil {
		t.Fatal(err)
	}
	if got, err := f.Read(); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("read back %+v, %v; want %+v", got, err, want)
	}
}

// A journal kept before sightings had ink is read as it was; one with ink no
// pen drew is set aside.
func TestOtherJournals(t *testing.T) {
	t.Parallel()
	const before = `{"Format":1,"State":[{"ID":3,"Key":9,"Name":"Robin","Scientific":"","Date":{"Year":2026,"Month":12,"Day":22},"Count":2,"Sure":true,"Place":"The gate","Note":""}]}`
	const damaged = `{"Format":1,"State":[{"ID":3,"Ink":[[{"Pen":0,"Points":[1,2]}],null]}]}`
	path := filepath.Join(t.TempDir(), "journal.json")
	read := func(text string) ([]domain.Sighting, error) {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return At(path).Read()
	}
	want := []domain.Sighting{{ID: 3, Key: 9, Name: "Robin", Date: day, Count: 2, Sure: true, Place: "The gate"}}
	if got, err := read(before); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("an old journal is %+v, %v", got, err)
	}
	if got, err := read(damaged); err == nil || got != nil {
		t.Errorf("a damaged one is %+v", got)
	}
	if _, err := os.Stat(path + ".unread"); err != nil {
		t.Errorf("it is not set aside: %v", err)
	}
}
