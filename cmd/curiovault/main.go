// Command curiovault is the composition root: it builds every adapter, hands
// them to the run loop and owns nothing else.
package main

import (
	"context"
	"image"
	"math/rand/v2"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"remarkablepro-common/infrastructure/awake"
	"remarkablepro-common/infrastructure/launch"
	"remarkablepro-common/infrastructure/shelf"
	"remarkablepro-common/infrastructure/wikipedia"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"curiovault"
	"curiovault/internal/application"
	"curiovault/internal/infrastructure/known"
	"curiovault/internal/infrastructure/memory"
	"curiovault/internal/infrastructure/search"
	"curiovault/internal/infrastructure/topics"
	"curiovault/internal/ui/app"
	"curiovault/internal/ui/layout"
	"curiovault/internal/ui/paint"
)

const (
	appName      = "curiovault"
	settingsFile = "settings.json"
	stateFile    = "state.json"
)

func main() {
	os.Exit(run())
}

func run() int {
	// The window keeps the portrait size, the panel's own shape (FR-020).
	session, ok := launch.Start(appName, curiovault.Version, image.Pt(layout.Portrait.Width, layout.Portrait.Height))
	if !ok {
		return 1
	}
	defer session.End()
	log := session.Log

	// From here only what is built into the binary can end the run.
	info, err := screens.NewInfo(screens.Files{Manifest: curiovault.Manifest, Logo: curiovault.Logo, Subtitle: application.Subtitle, Version: curiovault.Version, Licence: curiovault.Licence, Address: curiovault.LicenceAddress})
	if err != nil {
		log.Printf("about: %v", err)
	}
	emblems, err := paint.NewEmblems(curiovault.Kraken, curiovault.Astrolabe)
	if err != nil {
		log.Printf("emblems: %v", err)
	}
	fonts, err := canvas.NewFonts()
	if err != nil {
		log.Printf("%v", err)
		return 1
	}
	lists, err := topics.Lists()
	if err != nil {
		log.Printf("topics: %v", err)
		return 1
	}

	known, err := known.Load(lists)
	if err != nil {
		log.Printf("what is built in: %v", err)
		return 1
	}
	stock, asking := shelf.OpenAsking(session.Cache, curiovault.Agent(), log)
	cabinet, note := application.Open(memory.NewState(filepath.Join(session.Config, stateFile)), memory.NewSettings(filepath.Join(session.Config, settingsFile)), lists, rand.Shuffle, log)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	app.New(app.Deps{
		Cabinet:  cabinet,
		Note:     note,
		Stock:    application.Stock{Source: stock.Source, Library: stock.Library, Pictures: stock.Pictures, Shuffle: rand.Shuffle, Log: log},
		Composer: application.Composer{Library: stock.Library, Has: paint.Has(fonts), Log: log, Known: known},
		Finder:   search.New(asking, wikipedia.API),
		Now:      time.Now,
		Log:      log,
		Painters: app.Painters{
			Landscape: paint.New(layout.Landscape, fonts, info.About, emblems),
			Portrait:  paint.New(layout.Portrait, fonts, info.About, emblems),
		},
		Screen: session.Screen,
		After:  time.After,
		Awake:  awake.New(appName, log).Hold,
		Info:   info,
	}).Run(ctx)
	return 0
}
