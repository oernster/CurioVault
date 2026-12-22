// Command checktopics checks the built-in topic lists against Wikipedia
// (REQUIREMENTS.md 3.4) and names each topic with no article of that title,
// no opening, no short description or no picture the app can show large:
//
//	go run ./cmd/checktopics
//	go run ./cmd/checktopics -category astronomy
//
// The exit code is 1 when any topic is named.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"maps"
	"net/http"
	"os"
	"slices"
	"strings"

	"curiovault"
	"curiovault/internal/application"
	"curiovault/internal/infrastructure/pace"
	"curiovault/internal/infrastructure/topics"
	"curiovault/internal/infrastructure/wikipedia"
)

// slower stretches the app's own gap between requests: the check asks far
// more of the wiki at once than the app does.
const slower = 2

func main() {
	category := flag.String("category", "", "the one category checked, by its key; all when none is named")
	flag.Parse()
	found, err := run(*category)
	for _, f := range found {
		fmt.Printf("%s: %s: %s\n", f.Topic.Category, f.Topic.Title, strings.Join(f.Wrong, "; "))
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	if err != nil || len(found) > 0 {
		os.Exit(1)
	}
}

func run(category string) ([]wikipedia.Finding, error) {
	lists, err := topics.Lists()
	if err != nil {
		return nil, err
	}
	rules := pace.Rules{Gap: slower * application.FetchGap, Limit: application.FetchTimeout, Patience: application.FetchPatience, Rest: application.RetryAfter}
	client := pace.New(http.DefaultTransport, rules, pace.SystemClock{}, curiovault.Agent()).Client(wikipedia.Kind)
	source := wikipedia.New(client, wikipedia.API, log.Default())
	var out []wikipedia.Finding
	for _, key := range slices.Sorted(maps.Keys(lists)) {
		if category != "" && category != key {
			continue
		}
		fmt.Printf("%s: %d topics\n", key, len(lists[key]))
		found, err := source.Survey(context.Background(), lists[key])
		out = append(out, found...)
		if err != nil {
			return out, err
		}
	}
	return out, nil
}
