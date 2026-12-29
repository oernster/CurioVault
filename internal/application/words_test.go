package application

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/application/story"

	"curiovault/internal/domain"
)

func composer(lib Library, log Logger) Composer {
	return Composer{Library: lib, Has: func(r rune) bool { return r < 0x3000 }, Log: log}
}

// FR-001, FR-007, FR-019: the front page's words; an article that cannot be
// read is left out.
func TestTheFrontPageIsWorded(t *testing.T) {
	t.Parallel()
	l := lists(2)
	lead := sample(l["astronomy"][0])
	lead.Name, lead.Short = "Crab Nebula 蟹", "Supernova remnant"
	lead.Parts = []domain.Part{{Text: "The Crab Nebula (M1) is a remnant."}}
	log := &logLines{}
	f := composer(newShelf(lead, sample(l["astronomy"][1])), log).Front(
		domain.Edition{Number: 14, Topics: []domain.Topic{l["astronomy"][0], {Title: "Lost"}, l["astronomy"][1]}}, domain.Categories, day)
	if f.Date != "Tuesday 22 December 2026" || f.Edition != "Edition 14" || len(f.Tiles) != len(domain.Categories) {
		t.Errorf("masthead %q, %q, %d tiles", f.Date, f.Edition, len(f.Tiles))
	}
	if len(f.Items) != 2 || f.Items[0].Name != "Crab Nebula" || f.Items[0].Opening != "The Crab Nebula is a remnant." || !f.Items[0].Picture.Usable() {
		t.Errorf("items %+v", f.Items)
	}
	log.want(t, "Lost")
}

func names(l List) []string {
	out := make([]string, len(l.Entries))
	for i, e := range l.Entries {
		out[i] = e.Name
	}
	return out
}

// FR-030, FR-032, FR-034, FR-035: each list in its own order; an empty one
// says how to fill it.
func TestTheLists(t *testing.T) {
	t.Parallel()
	named := func(title, name, cat string) domain.Article {
		return domain.Article{Topic: domain.Topic{Title: title, Category: cat}, Name: name}
	}
	c := composer(newShelf(named("1", "vega", "astronomy"), named("2", "Antares", "astronomy"), named("4", "Vega", "astronomy"), named("3", "Astrolabe", "instruments")), &logLines{})
	if got := names(c.Category(domain.Categories[1])); !slices.Equal(got, []string{"Antares", "vega", "Vega"}) {
		t.Errorf("astronomy lists %q", got)
	}
	if got := names(c.Bookmarks([]string{"3", "gone", "1"})); !slices.Equal(got, []string{"Astrolabe", "vega"}) {
		t.Errorf("bookmarks list %q", got)
	}
	if got := names(c.Recent([]string{"2"})); !slices.Equal(got, []string{"Antares"}) {
		t.Errorf("recent lists %q", got)
	}
	empty := c.Category(domain.Categories[2])
	if len(empty.Entries) != 0 || !strings.Contains(empty.Empty, "No archaeology articles yet.") {
		t.Errorf("an empty category says %q", empty.Empty)
	}
}

// FR-023, FR-027, FR-028: an article's parts in order, pictures holding their
// places, then its credits.
func TestAnArticleIsWordedWithItsCredits(t *testing.T) {
	t.Parallel()
	first := domain.Picture{Name: "Crab.jpg", Link: "https://example.com/1", Licence: "Public domain", Author: "NASA.", Caption: "The nebula", Width: 40, Height: 30}
	second := domain.Picture{Name: "Pulsar.png", Link: "https://example.com/2", Licence: "CC BY 4.0", Width: 20, Height: 20}
	a := domain.Article{Topic: domain.Topic{Title: "Crab Nebula"}, Name: "Crab Nebula", Short: "Remnant", Address: "en.wikipedia.org/?oldid=7", Revision: 7, Main: first,
		Parts: []domain.Part{{Text: "Opening."}, {Text: "History", Heading: true}, {Text: "蟹状星雲"}, {Picture: second}, {Picture: domain.Picture{Link: "https://example.com/3"}}}}
	log := &logLines{}
	c := composer(newShelf(a), log)
	r, ok := c.Article("Crab Nebula")
	if !ok || r.View.Title != "Crab Nebula" || r.Short != "Remnant" || len(r.Pictures) != 2 || r.Pictures[0] != first || r.Pictures[3] != second {
		t.Fatalf("reading %+v", r)
	}
	want := []story.Block{
		{Size: r.View.Body[0].Size, Caption: "The nebula"},
		{Text: "Opening."},
		{Text: "History", Heading: true},
		{Size: r.View.Body[3].Size},
		{Text: "Credits", Heading: true},
		{Text: `Words: "Crab Nebula", Wikipedia, revision 7, CC BY-SA 4.0. en.wikipedia.org/?oldid=7`},
		{Text: `Picture: "Crab". NASA. Public domain.`},
		{Text: `Picture: "Pulsar". author not stated. CC BY 4.0.`},
	}
	if !slices.Equal(r.View.Body, want) || r.View.Body[0].Size.X != 40 {
		t.Errorf("body %+v", r.View.Body)
	}
	if _, ok := c.Article("Lost"); ok {
		t.Error("an article not kept was read")
	}
	log.want(t, "Lost")
}

// FR-071: only what came and could not be saved is told as a tablet that may be full.
func TestWhyAnEditionIsMissing(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		err         error
		note, title string
	}{{errDown, NoteNoEdition, OfflineTitle}, {fmt.Errorf("%w: %w", reading.ErrNotKept, errDown), reading.SaysNotKept, FullTitle}} {
		title, detail := NoFirst(c.err)
		if note := NoteForEdition(c.err); note != c.note || title != c.title || detail == "" {
			t.Errorf("%v is told as %q and %q", c.err, note, title)
		}
	}
}
