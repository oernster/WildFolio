package wildfolio

import (
	"strings"
	"testing"
)

// NFR-PRIV-001: a site is told the app's name, version and public page and
// nothing more. A line break would make the header unsendable.
func TestTheAppNamesItselfAndItsPage(t *testing.T) {
	t.Parallel()
	want := "WildFolio/" + strings.TrimSpace(Version) + " (https://github.com/oernster/WildFolio)"
	if got := Agent(); got != want || strings.ContainsAny(got, "\r\n") {
		t.Errorf("Agent() = %q, want %q", got, want)
	}
}
