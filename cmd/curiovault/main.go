// Command curiovault is the composition root: it builds every adapter, hands
// them to the run loop and owns nothing else.
package main

import (
	"context"
	"fmt"
	"image"
	"math/rand/v2"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"remarkablepro-common/infrastructure/awake"
	"remarkablepro-common/infrastructure/kept"
	"remarkablepro-common/infrastructure/picture"
	"remarkablepro-common/infrastructure/qtfb"
	"remarkablepro-common/infrastructure/runtime"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"curiovault"
	"curiovault/internal/application"
	"curiovault/internal/infrastructure/library"
	"curiovault/internal/infrastructure/memory"
	"curiovault/internal/infrastructure/pace"
	"curiovault/internal/infrastructure/topics"
	"curiovault/internal/infrastructure/wikipedia"
	"curiovault/internal/ui/app"
	"curiovault/internal/ui/layout"
	"curiovault/internal/ui/paint"
)

const (
	appName      = "curiovault"
	settingsFile = "settings.json"
	stateFile    = "state.json"
	articlesDir  = "articles"
	picturesDir  = "pictures"
	logFile      = "curiovault.log"
	pictureKind  = "image/"
	keyVariable  = "QTFB_KEY"
	keyBits      = 32
)

func main() {
	os.Exit(run())
}

func run() int {
	configDir, cacheDir, err := dirs()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	log, err := runtime.OpenLog(filepath.Join(cacheDir, logFile))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer log.Close()
	if err := log.KeepStderr(); err != nil {
		log.Printf("keeping stderr: %v", err)
	}
	log.Printf("%s %s starting", appName, strings.TrimSpace(curiovault.Version))

	// Without the key there is no window to say anything in, so the log is
	// the only place this can be read.
	key, err := strconv.ParseInt(os.Getenv(keyVariable), 10, keyBits)
	if err != nil {
		log.Printf("%s is missing or not a number (%v); start the app from AppLoad", keyVariable, err)
		return 1
	}
	// The surface keeps the portrait size, the panel's own shape, for the
	// whole run; qtfb turns each frame to the way the tablet is held (FR-020).
	screen, err := qtfb.Open(int32(key), image.Pt(layout.Portrait.Width, layout.Portrait.Height), log)
	if err != nil {
		log.Printf("opening the screen: %v", err)
		return 1
	}
	defer screen.Close()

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

	paced := pace.New(http.DefaultTransport, pace.Rules{Gap: application.FetchGap, Limit: application.FetchTimeout, Patience: application.FetchPatience, Rest: application.RetryAfter}, pace.SystemClock{}, curiovault.Agent())
	shelf := library.Open(filepath.Join(cacheDir, articlesDir), log)
	cabinet, note := application.Open(memory.NewState(filepath.Join(configDir, stateFile)), memory.NewSettings(filepath.Join(configDir, settingsFile)), lists, rand.Shuffle, log)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	app.New(app.Deps{
		Cabinet: cabinet,
		Note:    note,
		Stock: application.Stock{
			Source:   wikipedia.New(paced.Client(wikipedia.Kind), wikipedia.API, log),
			Library:  shelf,
			Pictures: kept.New(filepath.Join(cacheDir, picturesDir), picture.New(paced.Client(pictureKind)), picture.Standard(), log),
			Shuffle:  rand.Shuffle,
			Log:      log,
		},
		Composer: application.Composer{Library: shelf, Has: paint.Has(fonts), Log: log},
		Now:      time.Now,
		Log:      log,
		Painters: app.Painters{
			Landscape: paint.New(layout.Landscape, fonts, info.About, emblems),
			Portrait:  paint.New(layout.Portrait, fonts, info.About, emblems),
		},
		Screen: screen,
		After:  time.After,
		Awake:  awake.New(appName, log).Hold,
		Info:   info,
	}).Run(ctx)
	log.Printf("%s stopping", appName)
	return 0
}

// dirs finds the settings and cache folders under the user's own config and
// cache homes, so no path is fixed in the code.
func dirs() (config, cache string, err error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", "", fmt.Errorf("config folder: %w", err)
	}
	cacheBase, err := os.UserCacheDir()
	if err != nil {
		return "", "", fmt.Errorf("cache folder: %w", err)
	}
	return filepath.Join(base, appName), filepath.Join(cacheBase, appName), nil
}
