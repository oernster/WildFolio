package main

import (
	"testing"

	commonkit "remarkablepro-common/testkit"
)

// Every screen in both layouts over the guide built in, each inspected against
// its mock-up before it was kept (FR-002, FR-012, FR-016, FR-022, FR-023,
// FR-027, FR-028).
func TestTheScreensMatchTheirGoldens(t *testing.T) {
	shots, err := draw()
	if err != nil {
		t.Fatal(err)
	}
	commonkit.Goldens(t, shots)
}
