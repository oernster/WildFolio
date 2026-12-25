// Command wildfolio is the composition root: it builds every adapter, hands
// them to the run loop and owns nothing else.
package main

import (
	"context"
	"image"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"remarkablepro-common/infrastructure/awake"
	"remarkablepro-common/infrastructure/launch"
	"remarkablepro-common/infrastructure/marker"
	"remarkablepro-common/infrastructure/shelf"
	"remarkablepro-common/infrastructure/statefile"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"wildfolio"
	"wildfolio/internal/application"
	"wildfolio/internal/infrastructure/guide"
	"wildfolio/internal/infrastructure/notebooks"
	"wildfolio/internal/infrastructure/table"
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
	// stateFormat and journalFormat version those files.
	stateFormat   = 1
	journalFormat = 1
)

func main() {
	os.Exit(run())
}

func run() int {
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
	painter := func(g layout.Geometry) app.Painter {
		return paint.New(g, fonts, info.About, paint.NewAlbum(guide.Picture, log))
	}
	app.New(app.Deps{
		Desk: application.Open(kept, application.Ports{
			State:     statefile.New[application.State](filepath.Join(session.Config, stateFile), stateFormat),
			Journal:   statefile.New[application.Sightings](filepath.Join(session.Config, journalFile), journalFormat),
			Notebooks: notebooks.In(filepath.Join(session.Config, notebookDir), log),
			Copier:    table.File(filepath.Join(home, copyFile)),
			Now:       time.Now,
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
