// Command checkdates holds every dated sentence built into the app to the revision of its Wikipedia
// article it names (REQUIREMENTS.md FR-069): the sentence has to stand there word for word and
// state its date. Every answer is kept in build/sources, so a second run asks for nothing:
//
//	go run ./cmd/checkdates
//	go run ./cmd/checkdates -kept
package main

import (
	"context"

	"remarkablepro-common/infrastructure/sources"

	"curiovault"
	"curiovault/internal/infrastructure/known"
)

func main() {
	sources.Command(curiovault.Agent(), func(by sources.Holding) ([]sources.Part, error) {
		words, err := known.Passages()
		return []sources.Part{{Name: "articles", Do: func(ctx context.Context) (string, error) {
			return by.Articles(ctx, words)
		}}}, err
	})
}
