// Package application is what the encyclopaedia does: fill an edition and keep
// it, remember what the reader has seen, read and marked and word the front
// page, the lists and an article. It reaches the network and the disk only
// through the ports below.
package application

import (
	"context"
	"errors"
	"time"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/application/story"

	"curiovault/internal/domain"
)

// Subtitle is the line under the app's name.
const Subtitle = "A Cabinet of Knowledge and Discovery"

// The network's pace (NFR-NET-001 to NFR-NET-003).
const (
	FetchTimeout = 20 * time.Second
	// FetchGap is the least time between two requests to one source.
	FetchGap = 5 * time.Second
	// FetchPatience is the longest wait a source may ask for that is waited out
	// at once rather than taken as a refusal.
	FetchPatience = time.Minute
	// RetryAfter is how long a refusal or a failed edition waits.
	RetryAfter = 30 * time.Minute
)

// ErrNoArticle is a topic Wikipedia has no words for.
var ErrNoArticle = errors.New("no article")

// ErrRefused is a source asking to be left alone for a while.
var ErrRefused = errors.New("the source refused")

// Source reads a topic's article from the web, its pictures named but not
// fetched. A topic with none gives an error wrapping ErrNoArticle.
type Source interface {
	Article(ctx context.Context, t domain.Topic) (domain.Article, error)
}

// Library keeps articles on the tablet. It is used by the run loop and the
// fetching beside it at once.
type Library interface {
	Has(title string) bool
	Load(title string) (domain.Article, error)
	Save(a domain.Article) error
	// Entries are every kept article's line, in no order.
	Entries() []domain.Entry
}

// Pictures are the articles' pictures: kept ones read from the tablet, any
// other fetched and kept.
type Pictures interface {
	story.Pictures
	Has(link string) bool
}

// State is what the reader's tablet remembers (REQUIREMENTS.md 3.4): the edition
// showing, the one prepared, the decks and the titles read and marked,
// latest first.
type State struct {
	Present   domain.Edition
	Next      domain.Prepared
	Decks     domain.Decks
	History   []string
	Bookmarks []string
}

// StateStore keeps the state. A state never saved reads as the zero State.
type StateStore interface {
	Read() (State, error)
	Write(State) error
}

// SettingsStore keeps the names of the categories turned off.
type SettingsStore interface {
	CategoriesOff() ([]string, error)
	SaveCategoriesOff(off []string) error
}

// Logger is the shared one.
type Logger = logging.Logger
