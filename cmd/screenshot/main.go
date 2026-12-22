// Command screenshot draws an edition of named topics on a computer, for the
// pictures in the README and on the project site: it wires the app's own
// adapters and hands them to ui/shot. It prints the credits to give with the
// pictures.
//
//	go run ./cmd/screenshot -out docs -titles "Astrolabe|Orion Nebula|..."
package main

import (
	"context"
	"flag"
	"fmt"
	"image/png"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"remarkablepro-common/infrastructure/kept"
	"remarkablepro-common/infrastructure/picture"
	"remarkablepro-common/ui/screens"

	"curiovault"
	"curiovault/internal/application"
	"curiovault/internal/infrastructure/library"
	"curiovault/internal/infrastructure/pace"
	"curiovault/internal/infrastructure/topics"
	"curiovault/internal/infrastructure/wikipedia"
	"curiovault/internal/ui/paint"
	"curiovault/internal/ui/shot"
)

const separator = "|"

func main() {
	out := flag.String("out", ".", "the folder the pictures are written to")
	titles := flag.String("titles", "", "the eight topics shown, by title, separated by |")
	keep := flag.String("keep", "", "a folder that keeps what is fetched for the next run; none when not named")
	flag.Parse()
	if err := run(*out, *keep, strings.Split(*titles, separator)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(out, keep string, titles []string) error {
	if keep == "" {
		scratch, err := os.MkdirTemp("", "curiovault-screenshot")
		if err != nil {
			return err
		}
		defer os.RemoveAll(scratch)
		keep = scratch
	}
	info, err := screens.NewInfo(screens.Files{Manifest: curiovault.Manifest, Logo: curiovault.Logo, Subtitle: application.Subtitle, Version: curiovault.Version, Licence: curiovault.Licence, Address: curiovault.LicenceAddress})
	if err != nil {
		return fmt.Errorf("about: %w", err)
	}
	emblems, err := paint.NewEmblems(curiovault.Kraken, curiovault.Astrolabe)
	if err != nil {
		return fmt.Errorf("emblems: %w", err)
	}
	lists, err := topics.Lists()
	if err != nil {
		return err
	}
	lg := log.Default()
	paced := pace.New(http.DefaultTransport, pace.Rules{Gap: application.FetchGap, Limit: application.FetchTimeout, Patience: application.FetchPatience, Rest: application.RetryAfter}, pace.SystemClock{}, curiovault.Agent())
	shots, credits, err := shot.Draw(context.Background(), shot.Deps{
		Stock: application.Stock{
			Source:   wikipedia.New(paced.Client(wikipedia.Kind), wikipedia.API, lg),
			Library:  library.Open(filepath.Join(keep, "articles"), lg),
			Pictures: kept.New(filepath.Join(keep, "pictures"), picture.New(paced.Client("image/")), picture.Standard(), lg),
			Log:      lg,
		},
		Lists: lists, Titles: titles, Now: time.Now(), About: info.About, Emblems: emblems,
	})
	if err != nil {
		return err
	}
	for _, sh := range shots {
		if err := save(filepath.Join(out, sh.Name), sh); err != nil {
			return err
		}
	}
	for _, c := range credits {
		fmt.Println(c)
	}
	return nil
}

func save(path string, sh shot.Shot) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, sh.Image); err != nil {
		f.Close()
		return err
	}
	fmt.Println("wrote", path)
	return f.Close()
}
