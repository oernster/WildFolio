// Command screenshot draws the guide's screens on a computer, for the pictures
// in the README and on the project site:
//
//	go run ./cmd/screenshot -out docs
//
// The folder must exist.
package main

import (
	"fmt"
	"log"

	"remarkablepro-common/infrastructure/countries"
	"remarkablepro-common/infrastructure/pngfile"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/screens"

	"wildfolio"
	"wildfolio/internal/infrastructure/guide"
	"wildfolio/internal/ui/shot"
)

func main() { pngfile.Command(draw) }

// draw draws every screen over the guide built in.
func draw() ([]shots.Shot, error) {
	about, err := screens.NewAbout(wildfolio.Manifest, wildfolio.Logo)
	if err != nil {
		return nil, fmt.Errorf("about: %w", err)
	}
	g, err := guide.Load()
	if err != nil {
		return nil, err
	}
	outlines, err := countries.Load()
	if err != nil {
		return nil, err
	}
	return shot.Draw(g, outlines.Apart(), guide.Picture, about, log.Default())
}
