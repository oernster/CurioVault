// Package search asks Wikipedia's own search for articles (FR-046). It sends the words typed and
// nothing else of the reader's.
package search

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"remarkablepro-common/infrastructure/webjson"

	"curiovault/internal/application"
	"curiovault/internal/domain"
)

const (
	service = "wikipedia's search"
	// Limit is how many articles one request brings.
	Limit = 50
	// longest is how many letters Wikipedia's search takes.
	longest = 300
	// tooBusy is the fault it names when it has too much to do, in an answer that is otherwise good.
	tooBusy = "cirrussearch-too-busy-error"
	// What is asked of each page: its short description and whether it only lists meanings.
	shortKey    = "wikibase-shortdesc"
	meaningsKey = "disambiguation"
	noShort     = "none" // what a page writes for having none
)

// ErrWords are words that cannot be searched for.
var ErrWords = errors.New("nothing to search for")

// ErrAnswer is a fault Wikipedia names.
var ErrAnswer = errors.New("wikipedia's search answered with a fault")

// Search implements the application's Finder.
type Search struct {
	client *http.Client
	api    string
}

// New asks the wiki whose address for programs is api.
func New(client *http.Client, api string) Search { return Search{client: client, api: api} }

type answer struct {
	Error struct{ Code string }
	// Continue is where the next ones start, if there are any.
	Continue struct{ Gsroffset int }
	Query    struct {
		Searchinfo struct{ Totalhits int }
		Pages      []page
	}
}

type page struct {
	Title     string
	Index     int
	Pageprops map[string]string
}

// Find answers the articles for words from the one in place from on, in the search's own order.
// Pages that only list meanings are left out.
func (s Search) Find(ctx context.Context, words string, from int) (application.Found, error) {
	words = strings.TrimSpace(words)
	if n := utf8.RuneCountInString(words); n == 0 || n > longest {
		return application.Found{}, fmt.Errorf("%w: %d letters", ErrWords, n)
	}
	ask := url.Values{
		"action": {"query"}, "format": {"json"}, "formatversion": {"2"}, "generator": {"search"},
		"gsrsearch": {words}, "gsrlimit": {strconv.Itoa(Limit)}, "gsroffset": {strconv.Itoa(from)}, "gsrinfo": {"totalhits"},
		"prop": {"pageprops"}, "ppprop": {shortKey + "|" + meaningsKey},
	}
	var got answer
	if err := webjson.Get(ctx, s.client, service, s.api+"?"+ask.Encode(), nil, &got); err != nil {
		return application.Found{}, err
	}
	switch code := got.Error.Code; code {
	case "":
	case tooBusy:
		return application.Found{}, application.ErrBusy
	default:
		return application.Found{}, fmt.Errorf("%w: %s", ErrAnswer, code)
	}
	out := application.Found{Total: got.Query.Searchinfo.Totalhits}
	if got.Continue.Gsroffset > from { // never the same ones again
		out.Next = got.Continue.Gsroffset
	}
	slices.SortStableFunc(got.Query.Pages, func(a, b page) int { return cmp.Compare(a.Index, b.Index) })
	for _, p := range got.Query.Pages {
		if _, lists := p.Pageprops[meaningsKey]; lists || p.Title == "" {
			continue
		}
		short := strings.TrimSpace(p.Pageprops[shortKey])
		if strings.EqualFold(short, noShort) {
			short = ""
		}
		out.Entries = append(out.Entries, domain.Entry{Topic: domain.Topic{Title: p.Title}, Name: p.Title, Short: short})
	}
	return out, nil
}
