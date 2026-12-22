// Package application is what the encyclopaedia does: fill an edition and keep
// it, remember what the reader has seen, read and marked and word the front
// page, the lists and an article. It reaches the network and the disk only
// through the ports below.
package application

import (
	"remarkablepro-common/application/logging"
	"remarkablepro-common/application/reading"

	"curiovault/internal/domain"
)

// Subtitle is the line under the app's name.
const Subtitle = "A Cabinet of Knowledge and Discovery"

// RetryAfter is how long a refusal or a failed edition waits (NFR-NET-003).
const RetryAfter = reading.RetryAfter

// Reading and keeping articles is the shared module's: these are its ports
// and its worded article.
type (
	Source   = reading.Source
	Library  = reading.Library
	Pictures = reading.Pictures
	Reading  = reading.Reading
)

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
