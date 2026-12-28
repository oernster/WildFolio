package application

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"wildfolio/internal/domain"
	"wildfolio/testkit"
)

// FR-079 to FR-081: a species kept comes first, is let go again and is
// remembered.
func TestKeepingABookmark(t *testing.T) {
	t.Parallel()
	k := newKit()
	for _, i := range []int{testkit.Robin, testkit.Moth, testkit.Bracken} {
		if note := k.Bookmark(i); note != "" || !k.Page(i).Kept {
			t.Fatalf("keeping %d says %q", i, note)
		}
	}
	k.open()
	if got := names(k.Bookmarks()); !slices.Equal(got, []string{"Bracken", "Winter moth", "Robin"}) {
		t.Errorf("kept %v", got)
	}
	if note := k.Forget(testkit.Moth); note != "" || k.Page(testkit.Moth).Kept {
		t.Errorf("letting it go says %q", note)
	}
	if k.open(); !slices.Equal(names(k.Bookmarks()), []string{"Bracken", "Robin"}) {
		t.Errorf("left %v", names(k.Bookmarks()))
	}
}

// What cannot be saved is not shown as if it were.
func TestABookmarkThatCannotBeSaved(t *testing.T) {
	t.Parallel()
	k := newKit()
	k.Bookmark(testkit.Robin)
	k.state.WriteErr = errFull
	if note := k.Bookmark(testkit.Moth); note != NoteNoBookmark || k.Page(testkit.Moth).Kept {
		t.Errorf("a bookmark not saved says %q", note)
	}
	if note := k.Forget(testkit.Robin); note != NoteNoBookmark || !k.Page(testkit.Robin).Kept || !k.log.Says("the bookmarks") {
		t.Errorf("one not let go says %q", note)
	}
}

// FR-082: a bookmark of no species of the guide is left out and logged; what an
// earlier version kept opens as it was.
func TestTheBookmarksOfAnotherGuide(t *testing.T) {
	t.Parallel()
	k := newKit()
	k.state.Value.Bookmarks = []int{1, testkit.Key(testkit.Robin)}
	if k.open(); !slices.Equal(names(k.Bookmarks()), []string{"Robin"}) || !k.log.Says("no species has the key 1") {
		t.Errorf("kept %v", names(k.Bookmarks()))
	}
	var before State
	if err := json.Unmarshal([]byte(`{"Region":2}`), &before); err != nil {
		t.Fatal(err)
	}
	k.state.Value = before
	if k.open(); k.Region() != 2 || len(k.Bookmarks()) != 0 {
		t.Errorf("an earlier state opens in region %d with %d bookmarks", k.Region(), len(k.Bookmarks()))
	}
	if again, err := json.Marshal(before); err != nil || string(again) != `{"Region":2}` {
		t.Errorf("with no bookmarks the file says %s: %v", again, err)
	}
}

// FR-083, FR-084.
func TestAnySpecies(t *testing.T) {
	t.Parallel()
	k := newKit()
	k.pick = func(below int) (int, error) { return below - 1, nil }
	k.open()
	if got := k.AnySpecies(); got != testkit.Oakmoss {
		t.Errorf("chose %d", got)
	}
	k.pick = func(int) (int, error) { return 0, errFull }
	k.open()
	if a, b := k.AnySpecies(), k.AnySpecies(); a != 0 || b != 1 || !k.log.Says(errFull.Error()) {
		t.Errorf("with no number to be had %d then %d came", a, b)
	}
}

// FR-089, FR-091: a fern is never said to flower; the three groups say what
// their year is beside.
func TestWhatAYearIsBeside(t *testing.T) {
	t.Parallel()
	k := newKit()
	for i, want := range map[int]string{
		testkit.Bracken: "Beside all ferns recorded in the same month.", testkit.Starmoss: "Beside all mosses recorded in the same month.",
		testkit.Oakmoss: "Beside all lichens recorded in the same month.", testkit.Robin: "",
	} {
		p := k.Page(i)
		if p.Beside != want || strings.Contains(p.Why.Full, "flower") {
			t.Errorf("%s says %q and %q", p.Name, p.Beside, p.Why.Full)
		}
		if picked := p.Group != domain.Birds; picked != (p.Warning == NotFood) {
			t.Errorf("%s warns %q", p.Name, p.Warning)
		}
	}
}
