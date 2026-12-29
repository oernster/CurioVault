package application

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/reading"

	"curiovault/internal/domain"
)

// Wording of the page that finds (FR-040 to FR-045).
const (
	FindTitle  = "Find"
	FindHint   = "Tap the letters of a subject"
	FindHow    = "Tap with the pen or a finger. Handwriting is not read here."
	FindKept   = "Kept: ready to read offline"
	FindBefore = "Found before and kept"
	// WordsCredit is at the foot of a page of Wikipedia's words.
	WordsCredit = "Words: Wikipedia, CC BY-SA 4.0."

	builtIn    = "%d subjects are built in"
	answering  = "%d of %d subjects"
	first      = "%s: first %d here"
	alsoFound  = "%s, %d found before"
	noneStarts = "No subject has a word starting with %s."
)

// What a row says of its article.
const (
	MarkKept    = "Kept"
	MarkNotKept = "Not kept yet"
)

// Row is an article as a page of what was found lists it: Mark says whether it is kept, where that
// is worth telling.
type Row struct {
	domain.Entry
	Mark string
}

// Find is the page that finds, worded. With nothing typed its rows are the articles found before
// (FR-044); None is what it says when no title answers (FR-043).
type Find struct {
	Typed, Count, None string
	Rows               []Row
}

// Asks reports whether there are letters to send to Wikipedia.
func (f Find) Asks() bool { return strings.TrimSpace(f.Typed) != "" }

// MostTyped is how many letters the page takes.
const MostTyped = 30

// foundBefore are the articles kept that are no subject (FR-044): those read first, the latest of
// them first, then the others by title.
func (c Composer) foundBefore(history []string) (out []domain.Entry) {
	for _, e := range c.Library.Entries() {
		if _, built := c.Known.Subjects.Titled(e.Topic.Title); !built {
			out = append(out, e)
		}
	}
	read := func(e domain.Entry) int {
		if at := slices.Index(history, e.Topic.Title); at >= 0 {
			return at
		}
		return len(history)
	}
	slices.SortFunc(out, func(a, b domain.Entry) int {
		return cmp.Or(cmp.Compare(read(a), read(b)), cmp.Compare(a.Topic.Title, b.Topic.Title))
	})
	return out
}

// Find words the page for the letters typed so far, listing at most most (FR-041, FR-044).
func (c Composer) Find(typed string, history []string, most int) Find {
	f := Find{Typed: typed}
	subjects := c.Known.Subjects
	found := c.foundBefore(history)
	if !f.Asks() {
		f.Count = fmt.Sprintf(builtIn, len(subjects.All))
		for _, e := range found[:min(most, len(found))] {
			f.Rows = append(f.Rows, Row{Entry: c.entry(e)})
		}
		return f
	}
	var others []domain.Subject
	for _, e := range found {
		others = append(others, domain.Subject{Topic: e.Topic, Short: e.Short})
	}
	answer, built := subjects.With(others).Starting(typed), len(subjects.Starting(typed))
	f.Count = fmt.Sprintf(answering, built, len(subjects.All))
	if more := len(answer) - built; more > 0 {
		f.Count = fmt.Sprintf(alsoFound, f.Count, more)
	}
	if len(answer) > most {
		f.Count = fmt.Sprintf(first, f.Count, most)
	}
	if len(answer) == 0 {
		f.None = fmt.Sprintf(noneStarts, strings.TrimSpace(typed))
	}
	for _, s := range answer[:min(most, len(answer))] {
		f.Rows = append(f.Rows, c.row(s, ""))
	}
	return f
}

// row is a subject's row; otherwise is its mark when it is not kept.
func (c Composer) row(s domain.Subject, otherwise string) Row {
	r := Row{Entry: c.entry(domain.Entry{Topic: s.Topic, Name: s.Topic.Title, Short: s.Short}), Mark: otherwise}
	if c.Library.Has(s.Topic.Title) {
		r.Mark = MarkKept
	}
	return r
}

// Topic is what to fetch and keep for a title: the subject of that name where there is one
// (FR-052), else an article in no category.
func (k Known) Topic(title string) domain.Topic {
	if s, ok := k.Subjects.Titled(title); ok {
		return s.Topic
	}
	return domain.Topic{Title: title}
}

// ErrBusy is Wikipedia's search saying that it has too much to do (FR-049).
var ErrBusy = errors.New("wikipedia's search is busy")

// Finder is Wikipedia's own search (FR-046): the articles that answer words, from the one in place
// from on, in the order it gives them.
type Finder interface {
	Find(ctx context.Context, words string, from int) (Found, error)
}

// Found is an answer of the search: how many articles there are in all, some of them and the place
// of the next ones, 0 when there are no more.
type Found struct {
	Total   int
	Entries []domain.Entry
	Next    int
}

// Search is what was asked of Wikipedia and what it has answered so far. Err is why the last
// asking failed.
type Search struct {
	Words string
	Found
	Err error
}

// Took is the search with another answer.
func (s Search) Took(f Found, err error) Search {
	s.Err = err
	if err != nil {
		return s
	}
	held := slices.Clone(s.Entries)
	for _, e := range f.Entries {
		if !slices.ContainsFunc(held, func(h domain.Entry) bool { return h.Topic.Title == e.Topic.Title }) {
			held = append(held, e)
		}
	}
	s.Found = Found{Total: f.Total, Entries: held, Next: f.Next}
	return s
}

// Holds reports whether page, at per a page, can be shown whole without asking for more (FR-047).
func (s Search) Holds(page, per int) bool { return s.Next == 0 || (page+1)*per <= len(s.Entries) }

// Pages is how many pages there are so far, with one more while there is more to ask for.
func (s Search) Pages(per int) int {
	n := max(1, (len(s.Entries)+per-1)/per)
	if s.Next > 0 {
		n = len(s.Entries)/per + 1
	}
	return n
}

// Wording of the page of results (FR-046 to FR-050).
const (
	ResultsTitle  = "Wikipedia"
	ResultsCredit = "Titles, short descriptions and their order: Wikipedia's own search, CC BY-SA 4.0."

	articlesFound = "%s articles found for “%s”"
	oneFound      = "1 article found for “%s”"
	noArticle     = "Wikipedia has no article for “%s”."
	notReached    = "Not searched: Wikipedia could not be reached."
	busy          = "Wikipedia's search is busy."
	refused       = "Not searched: Wikipedia asked for a rest."
	offlineSays   = "The tablet may have no connection. What is kept can be read without one."
	busySays      = "It answers again after a while. What is kept can be read meanwhile."
	refusedSays   = "CurioVault leaves it alone for about 30 minutes. What is kept can be read meanwhile."
	hereFor       = "Here for “%s”"
	notBuiltIn    = "not one of the %d built in"
	// mostHere is how many titles held stand on the page when Wikipedia was not searched.
	mostHere = 4
)

// Results is the page of results, worded. Failed says that Under tells what went wrong: then Says
// goes on with it, Rows are the titles held that answer, headed Here; Again offers to ask once
// more.
type Results struct {
	Under, Says, Here, Key string
	Rows                   []Row
	Failed, Again          bool
}

// Results words what a search has come to (FR-046 to FR-050).
func (c Composer) Results(s Search) Results {
	r := Results{Key: fmt.Sprintf(notBuiltIn, len(c.Known.Subjects.All))}
	words := strings.TrimSpace(s.Words)
	if s.Err != nil {
		r.Failed = true
		r.Under = NoteForSearch(s.Err)
		r.Says = map[string]string{busy: busySays, refused: refusedSays, notReached: offlineSays}[r.Under]
		r.Again = r.Under != refused
		here := c.Known.Subjects.Starting(words)
		for _, h := range here[:min(mostHere, len(here))] {
			r.Rows = append(r.Rows, c.row(h, MarkNotKept))
		}
		if len(r.Rows) > 0 {
			r.Here = fmt.Sprintf(hereFor, words)
		}
		return r
	}
	switch len(s.Entries) {
	case 0:
		r.Under = fmt.Sprintf(noArticle, words)
	case 1:
		r.Under = fmt.Sprintf(oneFound, words)
	default:
		r.Under = fmt.Sprintf(articlesFound, thousands(max(s.Total, len(s.Entries))), words)
	}
	for _, e := range s.Entries {
		e.Topic = c.Known.Topic(e.Topic.Title) // a subject keeps its category's sign
		r.Rows = append(r.Rows, Row{Entry: c.entry(e)})
	}
	return r
}

// thousands is a count with its thousands parted.
func thousands(n int) string {
	const group = 1000
	if n < group {
		return fmt.Sprint(n)
	}
	return fmt.Sprintf("%s,%03d", thousands(n/group), n%group)
}

// Have makes sure an article is kept, fetching it when it is not (FR-045, FR-051).
func (s Stock) Have(ctx context.Context, t domain.Topic) error {
	if s.Library.Has(t.Title) {
		return nil
	}
	return s.shared().Fetch(ctx, t)
}

// Notes on an article that could not be had (FR-053).
const (
	NoteNoWiFi  = "Not fetched: Wikipedia could not be reached."
	NoteRefused = "Not fetched: Wikipedia asked for a rest."
	NoteGone    = "Wikipedia has no such article."
)

// NoteSearching is said while a search takes a while.
const NoteSearching = "Asking Wikipedia."

// NoteForSearch is what to say of more that could not be asked for.
func NoteForSearch(err error) string {
	switch {
	case errors.Is(err, ErrBusy):
		return busy
	case errors.Is(err, reading.ErrRefused):
		return refused
	}
	return notReached
}

// NoteFor is what to say of an article that could not be had.
func NoteFor(err error) string {
	switch {
	case errors.Is(err, reading.ErrNoArticle):
		return NoteGone
	case errors.Is(err, reading.ErrRefused):
		return NoteRefused
	case errors.Is(err, reading.ErrNotKept):
		return reading.SaysNotKept
	}
	return NoteNoWiFi
}
