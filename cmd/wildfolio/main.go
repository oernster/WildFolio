// Command wildfolio is the composition root: it builds every adapter, hands
// them to the run loop and owns nothing else.
package main

import (
	"context"
	"crypto/rand"
	"image"
	"math/big"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"syscall"
	"time"

	"remarkablepro-common/infrastructure/awake"
	"remarkablepro-common/infrastructure/countries"
	"remarkablepro-common/infrastructure/launch"
	"remarkablepro-common/infrastructure/marker"
	"remarkablepro-common/infrastructure/notebooks"
	"remarkablepro-common/infrastructure/shelf"
	"remarkablepro-common/infrastructure/statefile"
	"remarkablepro-common/infrastructure/table"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"wildfolio"
	"wildfolio/internal/application"
	"wildfolio/internal/infrastructure/guide"
	"wildfolio/internal/infrastructure/journal"
	"wildfolio/internal/ui/app"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/paint"
)

const (
	appName     = "wildfolio"
	stateFile   = "state.json"
	journalFile = "journal.json"
	// notebookDir holds the handwritten pages, a file to a sighting (FR-064).
	notebookDir = "notebooks"
	// copyFile is the journal's copy, in the home folder (FR-038).
	copyFile = "wildfolio-journal.csv"
	// stateFormat versions the state's file.
	stateFormat = 1
	// memoryLimit is where the runtime clears up rather than ask the tablet for
	// more, in bytes: under the 150 MB of NFR-MEMORY-001. About 40 MB is in use.
	memoryLimit = 120e6
)

func main() {
	os.Exit(run())
}

func run() int {
	debug.SetMemoryLimit(memoryLimit)
	// The window keeps the portrait size, the panel's own shape (FR-042).
	session, ok := launch.Start(appName, wildfolio.Version, image.Pt(layout.Portrait.Width, layout.Portrait.Height))
	if !ok {
		return 1
	}
	defer session.End()
	log := session.Log
	session.Screen.Held(marker.Open(log).Nib)

	// From here only what is built into the binary can end the run.
	kept, err := guide.Load()
	if err != nil {
		log.Printf("the guide: %v", err)
		return 1
	}
	outlines, err := countries.Load()
	if err != nil {
		log.Printf("the maps: %v", err)
		return 1
	}
	fonts, err := canvas.NewFonts()
	if err != nil {
		log.Printf("%v", err)
		return 1
	}
	info, err := screens.NewInfo(screens.Files{
		Manifest: wildfolio.Manifest, Logo: wildfolio.Logo, Subtitle: application.Subtitle, Version: wildfolio.Version,
		Licence: wildfolio.Licence, Address: wildfolio.LicenceAddress, Credits: paint.Credits(kept),
	})
	if err != nil {
		log.Printf("about: %v", err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		log.Printf("the home folder: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	album := paint.NewAlbum(guide.Picture, log) // one for both layouts
	painter := func(g layout.Geometry) app.Painter {
		return paint.New(g, fonts, info.About, album)
	}
	app.New(app.Deps{
		Desk: application.Open(kept, application.Ports{
			State:     statefile.New[application.State](filepath.Join(session.Config, stateFile), stateFormat),
			Journal:   journal.At(filepath.Join(session.Config, journalFile)),
			Notebooks: notebooks.ByNumber(filepath.Join(session.Config, notebookDir), log),
			Copier:    table.File(filepath.Join(home, copyFile)),
			Now:       time.Now,
			Pick:      pick,
			Outlines:  outlines.Apart(),
			Log:       log,
		}),
		Stock:    shelf.Open(session.Cache, wildfolio.Agent(), log),
		Has:      paint.Has(fonts),
		Log:      log,
		Painters: app.Painters{Landscape: painter(layout.Landscape), Portrait: painter(layout.Portrait)},
		Screen:   session.Screen,
		After:    time.After,
		Awake:    awake.New(appName, log).Hold,
		Info:     info,
	}).Run(ctx)
	return 0
}

// pick is a random number from 0 up to below n, each as likely as the next.
func pick(n int) (int, error) {
	at, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		return 0, err
	}
	return int(at.Int64()), nil
}
