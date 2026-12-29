package application

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/reading"

	"curiovault/internal/domain"
)

// knowing are some subjects of two categories, each with its short description.
func knowing(titles ...string) Known {
	var of []domain.Subject
	for i, title := range titles {
		of = append(of, domain.Subject{Topic: domain.Topic{Title: title, Category: domain.Categories[i%2].Key}, Short: "Short of " + title})
	}
	return Known{Subjects: domain.NewSubjects(of)}
}

func finding(lib *shelf, titles ...string) Composer {
	return Composer{Library: lib, Has: func(rune) bool { return true }, Log: &logLines{}, Known: knowing(titles...)}
}

func rowed(rows []Row) string {
	var out []string
	for _, r := range rows {
		out = append(out, strings.TrimSpace(fmt.Sprintf("%s/%s %s", r.Name, r.Topic.Category, r.Mark)))
	}
	return strings.Join(out, ", ")
}

const most = 3

// FR-041, FR-043: the letters typed find subjects and articles found before, A to Z, each told as
// kept if it is; when nothing answers the page says so.
func TestLettersFindWhatIsHeld(t *testing.T) {
	t.Parallel()
	c := finding(newShelf(sample(domain.Topic{Title: "Magna Carta", Category: "astronomy"}), sample(domain.Topic{Title: "Magnet"})),
		"Cavity magnetron", "Magna Carta", "Small Magellanic Cloud", "Rubber")
	f := c.Find("mag", nil, 9)
	if got, want := rowed(f.Rows), "Cavity magnetron/instruments, Magna Carta/astronomy Kept, Magnet/ Kept, Small Magellanic Cloud/instruments"; got != want {
		t.Errorf("the rows are %q, want %q", got, want)
	}
	if f.Count != "3 of 4 subjects, 1 found before" || !f.Asks() || f.None != "" {
		t.Errorf("the page says %+v", f)
	}
	if f = c.Find("mag", nil, most); len(f.Rows) != most || f.Count != "3 of 4 subjects, 1 found before: first 3 here" {
		t.Errorf("cut short it says %q over %d rows", f.Count, len(f.Rows))
	}
	if f = c.Find("zzz", nil, most); f.None != "No subject has a word starting with zzz." || len(f.Rows) > 0 || !f.Asks() {
		t.Errorf("with no answer it says %+v", f)
	}
}

// FR-042, FR-044: with nothing typed the articles found before are listed, the latest read first,
// then those never opened; subjects are not among them.
func TestWhatWasFoundBeforeIsListed(t *testing.T) {
	t.Parallel()
	lib := newShelf()
	for _, title := range []string{"Rubber", "Alpha", "Beta", "Gamma", "Delta"} {
		lib.held[title] = sample(domain.Topic{Title: title})
	}
	c := finding(lib, "Rubber")
	f := c.Find(" ", []string{"Gamma", "Rubber", "Alpha"}, 9)
	if got := rowed(f.Rows); got != "Gamma/, Alpha/, Beta/, Delta/" {
		t.Errorf("found before are %q", got)
	}
	if f.Count != "1 subjects are built in" || f.Asks() {
		t.Errorf("the page says %+v", f)
	}
	if f = c.Find("", nil, most); len(f.Rows) != most {
		t.Errorf("%d rows where %d have room", len(f.Rows), most)
	}
	if f = finding(newShelf(), "Rubber").Find("", nil, most); len(f.Rows) != 0 {
		t.Errorf("a new tablet lists %q", rowed(f.Rows))
	}
}

func entries(titles ...string) (out []domain.Entry) {
	for _, title := range titles {
		out = append(out, domain.Entry{Topic: domain.Topic{Title: title}, Name: title})
	}
	return out
}

// FR-046, FR-047, FR-050: what Wikipedia answers is worded with a subject under its own sign; more
// is asked for only when a page cannot be filled from what is in hand.
func TestASearchGoesOn(t *testing.T) {
	t.Parallel()
	c := finding(newShelf(), "Sundial")
	s := Search{Words: "sundial "}.Took(Found{Total: 4324, Entries: entries("Sundial", "Dial", "Cannon", "Bridge", "Weapon"), Next: 5}, nil)
	r := c.Results(s)
	if r.Under != "4,324 articles found for “sundial”" || r.Failed || r.Again || r.Key != "not one of the 1 built in" {
		t.Errorf("the page says %+v", r)
	}
	if got := rowed(r.Rows); got != "Sundial/instruments, Dial/, Cannon/, Bridge/, Weapon/" {
		t.Errorf("the rows are %q", got)
	}
	if !s.Holds(1, 2) || s.Holds(2, 2) || s.Pages(2) != 3 || s.Pages(5) != 2 {
		t.Errorf("with more to come: %v, %v, %d pages, %d pages", s.Holds(1, 2), s.Holds(2, 2), s.Pages(2), s.Pages(5))
	}
	failed := s.Took(Found{}, errDown)
	if !errors.Is(failed.Err, errDown) || len(failed.Entries) != 5 || failed.Next != 5 {
		t.Errorf("a failure loses what was held: %+v", failed)
	}
	s = failed.Took(Found{Total: 4324, Entries: entries("Weapon", "Clock")}, nil)
	if len(s.Entries) != 6 || s.Err != nil || !s.Holds(9, 2) || s.Pages(2) != 3 || s.Pages(4) != 2 {
		t.Errorf("the rest makes it %+v", s)
	}
	if got := c.Results(Search{Words: "x"}.Took(Found{}, nil)); got.Under != "Wikipedia has no article for “x”." || got.Failed {
		t.Errorf("nothing found is told as %+v", got)
	}
	if got := c.Results(Search{Words: "x"}.Took(Found{Total: 1, Entries: entries("X")}, nil)).Under; got != "1 article found for “x”" {
		t.Errorf("one found is told as %q", got)
	}
	if thousands(999) != "999" || thousands(1002003) != "1,002,003" {
		t.Errorf("counts read %s and %s", thousands(999), thousands(1002003))
	}
}

// FR-048, FR-049: a search that failed never says that nothing was found: it says why, lists what
// is held and offers to ask again where that is of use.
func TestAFailedSearchSaysWhy(t *testing.T) {
	t.Parallel()
	c := finding(newShelf(sample(domain.Topic{Title: "Sundial A"})), "Sundial A", "Sundial B", "Sundial C", "Sundial D", "Sundial E")
	for _, f := range []struct {
		err   error
		under string
		again bool
	}{
		{errDown, "Not searched: Wikipedia could not be reached.", true},
		{fmt.Errorf("asked: %w", ErrBusy), "Wikipedia's search is busy.", true},
		{fmt.Errorf("asked: %w", reading.ErrRefused), "Not searched: Wikipedia asked for a rest.", false},
	} {
		r := c.Results(Search{Words: "sundial"}.Took(Found{}, f.err))
		if r.Under != f.under || r.Again != f.again || !r.Failed || r.Says == "" || r.Here != "Here for “sundial”" {
			t.Errorf("%v is told as %+v", f.err, r)
		}
		if got := rowed(r.Rows); !strings.HasPrefix(got, "Sundial A/instruments Kept, Sundial B/astronomy Not kept yet") || len(r.Rows) != mostHere {
			t.Errorf("held are %q", got)
		}
	}
	if r := c.Results(Search{Words: "zzz"}.Took(Found{}, errDown)); r.Here != "" || len(r.Rows) > 0 {
		t.Errorf("with nothing held it says %+v", r)
	}
}

// FR-045, FR-051 to FR-053: an article is fetched once and kept, a subject under its category; one
// that cannot be had is told by why and leaves nothing.
func TestAnArticleIsHadByItsTitle(t *testing.T) {
	t.Parallel()
	k := knowing("Sundial")
	if got := k.Topic("Sundial"); got.Category != "instruments" {
		t.Errorf("a subject is had as %+v", got)
	}
	other := k.Topic("Other")
	if other != (domain.Topic{Title: "Other"}) {
		t.Errorf("another article is had as %+v", other)
	}
	src, lib := &web{errs: map[string]error{"Lost": errDown}}, newShelf()
	s := Stock{Source: src, Library: lib, Log: &logLines{}}
	for range 2 {
		if err := s.Have(t.Context(), other); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Have(t.Context(), domain.Topic{Title: "Lost"}); !errors.Is(err, errDown) || lib.Has("Lost") || !lib.Has("Other") {
		t.Errorf("%v; kept %v", err, lib.held)
	}
	if !slices.Equal(src.asked, []string{"Other", "Lost"}) {
		t.Errorf("asked for %q", src.asked)
	}
	for err, want := range map[error]string{errDown: NoteNoWiFi, reading.ErrNoArticle: NoteGone, reading.ErrRefused: NoteRefused, reading.ErrNotKept: reading.SaysNotKept} {
		if got := NoteFor(err); got != want {
			t.Errorf("%v is told as %q", err, got)
		}
	}
}
