package table

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// FR-038: what was entered comes back as it was, commas, quotes and all.
func TestACopyReadsBack(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "copy.csv")
	want := [][]string{{"date", "note"}, {"2026-12-22", "two, on the \"old\" wall"}}
	for range 2 { // a second copy takes the place of the first
		if at, err := File(path).Copy(want); err != nil || at != path {
			t.Fatalf("written to %q: %v", at, err)
		}
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	got, err := csv.NewReader(f).ReadAll()
	if err != nil || !slices.EqualFunc(got, want, slices.Equal) {
		t.Errorf("read %q: %v", got, err)
	}
}

func TestACopyThatCannotBeWritten(t *testing.T) {
	t.Parallel()
	inTheWay := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(inTheWay, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := File(filepath.Join(inTheWay, "copy.csv")).Copy(nil); err == nil {
		t.Error("a copy under a file was written")
	}
}
