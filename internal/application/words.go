package application

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/domain/article"

	"curiovault/internal/domain"
)

// Wording of the front page.
const (
	dateForm    = "Monday 2 January 2006"
	editionForm = "Edition %d"
	FrontCredit = "Words: Wikipedia, CC BY-SA 4.0. Each picture is credited with its article."
)

// What the screen says while there is no edition to show (FR-018).
const (
	FirstTitle    = "Fetching the first edition"
	FirstDetail   = "This takes about two minutes. Later editions are fetched ahead."
	OfflineTitle  = "CurioVault needs Wi-Fi"
	OfflineDetail = "The first edition could not be fetched. Turn Wi-Fi on, then choose New edition in the menu. CurioVault also tries again every 30 minutes."
)

// What it says when the first edition came but could not be saved.
const (
	FullTitle  = "CurioVault could not save"
	FullDetail = "The first edition came but the tablet could not save it. Is the tablet full? Make room, then choose New edition in the menu. CurioVault also tries again every 30 minutes."
)

// NoteForEdition is what the front page says of a next edition that err kept away.
func NoteForEdition(err error) string {
	if errors.Is(err, reading.ErrNotKept) {
		return reading.SaysNotKept
	}
	return NoteNoEdition
}

// NoFirst words the screen shown while err keeps the first edition away.
func NoFirst(err error) (title, detail string) {
	if errors.Is(err, reading.ErrNotKept) {
		return FullTitle, FullDetail
	}
	return OfflineTitle, OfflineDetail
}

// Titles of the lists and what each says when it holds nothing (FR-035).
const (
	BookmarksTitle = "Bookmarks"
	RecentTitle    = "Recent"
	noBookmarks    = "No bookmarks yet. Tap the bookmark sign in an article to keep it here."
	noRecent       = "Nothing read yet. Tap an article on the front page to open it."
	noneKept       = "No %s articles yet. They gather here as editions are fetched."
)

// Item is an article as the front page shows it. Picture is unusable when
// the article has none.
type Item struct {
	domain.Entry
	Opening string
	Picture domain.Picture
}

// Front is the front page, worded. Items are the lead, the cards, then the
// links.
type Front struct {
	Date, Edition string
	Tiles         []domain.Category
	Items         []Item
	Ways          []Way
}

// List is a list screen, worded: Empty is what it says when it has no entry.
type List struct {
	Title   string
	Empty   string
	Entries []domain.Entry
}

// Composer words the screens from kept articles, leaving out the letters Has
// says the font lacks (FR-027).
type Composer struct {
	Library Library
	Has     func(rune) bool
	Log     Logger
	Known   Known
}

func (c Composer) entry(e domain.Entry) domain.Entry { return reading.Entry(e, c.Has) }

// Front words e's front page on now's date. An article that cannot be read
// is left out, those after it moving up.
func (c Composer) Front(e domain.Edition, chosen []domain.Category, now time.Time) Front {
	f := Front{Date: now.Format(dateForm), Edition: fmt.Sprintf(editionForm, e.Number), Tiles: chosen, Ways: c.Known.ways(now)}
	for _, t := range e.Topics {
		a, ok := reading.Load(c.Library, c.Log, t.Title)
		if !ok {
			continue
		}
		f.Items = append(f.Items, Item{Entry: c.entry(a.Entry()), Opening: article.Drawable(article.WithoutAside(a.Opening()), c.Has), Picture: a.Main})
	}
	return f
}

// Category lists the kept articles of a category by name (FR-030).
func (c Composer) Category(cat domain.Category) List {
	l := List{Title: cat.Name, Empty: fmt.Sprintf(noneKept, strings.ToLower(cat.Name))}
	for _, e := range c.Library.Entries() {
		if e.Topic.Category == cat.Key {
			l.Entries = append(l.Entries, c.entry(e))
		}
	}
	slices.SortFunc(l.Entries, func(a, b domain.Entry) int {
		return cmp.Or(cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), cmp.Compare(a.Topic.Title, b.Topic.Title))
	})
	return l
}

// Bookmarks lists the articles marked, the latest first (FR-032).
func (c Composer) Bookmarks(titles []string) List {
	return List{Title: BookmarksTitle, Empty: noBookmarks, Entries: c.named(titles)}
}

// Recent lists the articles read, the latest first (FR-034).
func (c Composer) Recent(titles []string) List {
	return List{Title: RecentTitle, Empty: noRecent, Entries: c.named(titles)}
}

// named are the kept articles titled titles, in that order.
func (c Composer) named(titles []string) []domain.Entry {
	held := map[string]domain.Entry{}
	for _, e := range c.Library.Entries() {
		held[e.Topic.Title] = e
	}
	var out []domain.Entry
	for _, t := range titles {
		if e, ok := held[t]; ok {
			out = append(out, c.entry(e))
		}
	}
	return out
}

// Article words the kept article titled title (FR-023, FR-027, FR-028), its
// pictures holding their places until they are read; false when it cannot be
// read.
func (c Composer) Article(title string) (Reading, bool) {
	a, ok := reading.Load(c.Library, c.Log, title)
	if !ok {
		return Reading{}, false
	}
	return reading.Word(a, c.Has), true
}
