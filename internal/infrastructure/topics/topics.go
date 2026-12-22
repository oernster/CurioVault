// Package topics holds the lists of topics built into the app, one file per
// category, each line the title of a Wikipedia article (REQUIREMENTS.md 3.4);
// a line may go on with " | " and the name of a Wikimedia Commons file, to be
// used in place of the article's own main picture.
package topics

import (
	"embed"
	"fmt"
	"strings"

	"curiovault/internal/domain"
)

//go:embed *.txt
var files embed.FS

// pictureMark parts a title from its picture.
const pictureMark = " | "

// Lists are the topics of every category. A failure is a build defect, since
// the lists are part of the binary.
func Lists() (domain.Lists, error) {
	out := domain.Lists{}
	for _, c := range domain.Categories {
		raw, err := files.ReadFile(c.Key + ".txt")
		if err != nil {
			return nil, fmt.Errorf("topics: %w", err)
		}
		out[c.Key] = read(c.Key, string(raw))
	}
	return out, nil
}

func read(category, text string) []domain.Topic {
	var out []domain.Topic
	for line := range strings.Lines(text) {
		title, picture, _ := strings.Cut(strings.TrimSpace(line), pictureMark)
		if title != "" {
			out = append(out, domain.Topic{Title: title, Category: category, Picture: picture})
		}
	}
	return out
}
