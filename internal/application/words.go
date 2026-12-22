package application

import (
	"cmp"
	"fmt"
	"image"
	"path"
	"slices"
	"strings"
	"time"

	"remarkablepro-common/application/story"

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

// Titles of the lists and what each says when it holds nothing (FR-035).
const (
	BookmarksTitle = "Bookmarks"
	HistoryTitle   = "History"
	noBookmarks    = "No bookmarks yet. Tap the bookmark sign in an article to keep it here."
	noHistory      = "Nothing read yet. Tap an article on the front page to open it."
	noneKept       = "No %s articles yet. They gather here as editions are fetched."
)

// An article's credits (FR-028).
const (
	creditsTitle    = "Credits"
	wordsCredit     = "Words: \"%s\", Wikipedia, revision %d, CC BY-SA 4.0. %s"
	pictureCredit   = "Picture: \"%s\". %s. %s."
	authorNotStated = "author not stated"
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
}

// List is a list screen, worded: Empty is what it says when it has no entry.
type List struct {
	Title   string
	Empty   string
	Entries []domain.Entry
}

// Reading is an article's page, worded. Pictures are the pictures of the
// view's body by their place in it.
type Reading struct {
	domain.Entry
	View     story.View
	Pictures map[int]domain.Picture
}

// Composer words the screens from kept articles, leaving out the letters Has
// says the font lacks (FR-027).
type Composer struct {
	Library Library
	Has     func(rune) bool
	Log     Logger
}

func (c Composer) drawable(s string) string { return domain.Drawable(s, c.Has) }

func (c Composer) entry(e domain.Entry) domain.Entry {
	e.Name, e.Short = c.drawable(e.Name), c.drawable(e.Short)
	return e
}

// Front words e's front page on now's date. An article that cannot be read
// is left out, those after it moving up.
func (c Composer) Front(e domain.Edition, chosen []domain.Category, now time.Time) Front {
	f := Front{Date: now.Format(dateForm), Edition: fmt.Sprintf(editionForm, e.Number), Tiles: chosen}
	for _, t := range e.Topics {
		a, ok := load(c.Library, c.Log, t.Title)
		if !ok {
			continue
		}
		f.Items = append(f.Items, Item{Entry: c.entry(a.Entry()), Opening: c.drawable(domain.WithoutAside(a.Opening())), Picture: a.Main})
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

// History lists the articles read, the latest first (FR-034).
func (c Composer) History(titles []string) List {
	return List{Title: HistoryTitle, Empty: noHistory, Entries: c.named(titles)}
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

// Article words the kept article titled title (FR-023), its pictures holding
// their places until they are read; false when it cannot be read.
func (c Composer) Article(title string) (Reading, bool) {
	a, ok := load(c.Library, c.Log, title)
	if !ok {
		return Reading{}, false
	}
	r := Reading{Entry: c.entry(a.Entry()), Pictures: map[int]domain.Picture{}}
	r.View.Title = r.Name
	for _, p := range a.Body() {
		switch {
		case p.Text != "":
			if t := c.drawable(p.Text); t != "" {
				r.View.Body = append(r.View.Body, story.Block{Text: t, Heading: p.Heading})
			}
		case p.Picture.Usable():
			r.Pictures[len(r.View.Body)] = p.Picture
			r.View.Body = append(r.View.Body, story.Block{Size: image.Pt(p.Picture.Width, p.Picture.Height), Caption: c.drawable(p.Picture.Caption)})
		}
	}
	r.View.Body = append(r.View.Body, c.credits(a)...)
	return r, true
}

// credits are an article's last paragraphs: where its words and each of its
// pictures come from (FR-028).
func (c Composer) credits(a domain.Article) []story.Block {
	out := []story.Block{
		{Text: creditsTitle, Heading: true},
		{Text: c.drawable(fmt.Sprintf(wordsCredit, a.Name, a.Revision, a.Address))},
	}
	for _, p := range a.Pictures() {
		author := c.drawable(p.Author)
		if author == "" {
			author = authorNotStated
		}
		name := strings.TrimSuffix(p.Name, path.Ext(p.Name))
		out = append(out, story.Block{Text: c.drawable(fmt.Sprintf(pictureCredit, name, strings.TrimSuffix(author, "."), p.Licence))})
	}
	return out
}
