// Command screenshot draws an edition of named topics on a computer, for the
// pictures in the README and on the project site: it wires the app's own
// adapters and hands them to ui/shot. It prints the credits to give with the
// pictures.
//
//	go run ./cmd/screenshot -out docs -moment "Orion Nebula" -titles "Astrolabe|Orion Nebula|..."
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"remarkablepro-common/infrastructure/pngfile"
	"remarkablepro-common/infrastructure/shelf"
	"remarkablepro-common/ui/screens"

	"curiovault"
	"curiovault/internal/application"
	"curiovault/internal/infrastructure/known"
	"curiovault/internal/infrastructure/topics"
	"curiovault/internal/ui/paint"
	"curiovault/internal/ui/shot"
)

const separator = "|"

func main() {
	out := flag.String("out", ".", "the folder the pictures are written to")
	titles := flag.String("titles", "", "the eight topics shown, by title, separated by |")
	moment := flag.String("moment", "", "the label of the moment shown")
	day := flag.String("day", time.Now().Format(time.DateOnly), "the day it is")
	keep := flag.String("keep", "", "a folder that keeps what is fetched for the next run; none when not named")
	flag.Parse()
	if err := run(*out, *keep, *day, *moment, strings.Split(*titles, separator)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(out, keep, day, moment string, titles []string) error {
	if keep == "" {
		scratch, err := os.MkdirTemp("", "curiovault-screenshot")
		if err != nil {
			return err
		}
		defer os.RemoveAll(scratch)
		keep = scratch
	}
	now, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return err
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
	built, err := known.Load(lists)
	if err != nil {
		return err
	}
	lg := log.Default()
	stock := shelf.Open(keep, curiovault.Agent(), lg)
	shots, credits, err := shot.Draw(context.Background(), shot.Deps{
		Stock: application.Stock{Source: stock.Source, Library: stock.Library, Pictures: stock.Pictures, Log: lg},
		Lists: lists, Titles: titles, Known: built, Moment: moment, Now: now, About: info.About, Emblems: emblems,
	})
	if err != nil {
		return err
	}
	if err := pngfile.Write(out, shots); err != nil {
		return err
	}
	for _, c := range credits {
		fmt.Println(c)
	}
	return nil
}
