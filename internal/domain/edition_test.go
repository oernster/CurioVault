package domain

import (
	"fmt"
	"slices"
	"testing"
	"time"
)

// still leaves the order as it is; backwards turns it round.
func still(int, func(i, j int)) {}

func backwards(n int, swap func(i, j int)) {
	for i := range n / 2 {
		swap(i, n-1-i)
	}
}

// lists has n topics in each category: "instruments 1" and so on.
func lists(n int) Lists {
	l := Lists{}
	for _, c := range Categories {
		for i := range n {
			l[c.Key] = append(l[c.Key], Topic{Title: fmt.Sprintf("%s %d", c.Key, i+1), Category: c.Key})
		}
	}
	return l
}

func titles(topics []Topic) []string {
	out := make([]string, len(topics))
	for i, t := range topics {
		out[i] = t.Title
	}
	return out
}

// fill takes every topic proposed but those in bad.
func fill(t *testing.T, d Draft, by Shuffle, bad ...string) Prepared {
	t.Helper()
	for !d.Full() {
		next, topic, ok := d.Propose(by)
		if !ok {
			t.Fatalf("no topic for slot %d", len(d.topics))
		}
		if d = next.Take(); slices.Contains(bad, topic.Title) {
			d = next.Refuse()
		}
	}
	return d.Prepared()
}

// FR-013: one article from each of eight categories, else three from two of
// three and two from the third; the category that starts moves on by one each
// edition.
func TestAnEditionTakesTheCategoriesInTurn(t *testing.T) {
	t.Parallel()
	l := lists(20)
	decks := Decks(nil).Matched(l, still)
	for name, c := range map[string]struct {
		chosen        []Category
		first, second []string
	}{
		"all": {Categories,
			[]string{"instruments 1", "astronomy 1", "archaeology 1", "geography 1", "microscopy 1", "inventions 1", "history 1", "extremes 1"},
			[]string{"astronomy 2", "archaeology 2", "geography 2", "microscopy 2", "inventions 2", "history 2", "extremes 2", "instruments 2"}},
		"three": {Categories[:3],
			[]string{"instruments 1", "astronomy 1", "archaeology 1", "instruments 2", "astronomy 2", "archaeology 2", "instruments 3", "astronomy 3"},
			[]string{"astronomy 4", "archaeology 3", "instruments 4", "astronomy 5", "archaeology 4", "instruments 5", "astronomy 6", "archaeology 5"}},
	} {
		first := fill(t, NewDraft(1, c.chosen, l, decks), still)
		if got := titles(first.Edition.Topics); !slices.Equal(got, c.first) || first.Edition.Number != 1 {
			t.Errorf("%s: edition 1 holds %q", name, got)
		}
		second := fill(t, NewDraft(2, c.chosen, l, first.Decks), still)
		if got := titles(second.Edition.Topics); !slices.Equal(got, c.second) {
			t.Errorf("%s: edition 2 holds %q", name, got)
		}
	}
	if len(decks["astronomy"].Seen) != 0 {
		t.Error("filling an edition changed the decks it was given")
	}
}

// FR-014: nine topics in one category; the second edition holds the ninth and
// the rest come back shuffled afresh.
func TestEveryTopicShowsBeforeOneReturns(t *testing.T) {
	t.Parallel()
	l := lists(9)
	one := Chosen(CategoryNames()[1:])
	first := fill(t, NewDraft(1, one, l, Decks(nil).Matched(l, still)), still)
	second := fill(t, NewDraft(2, one, l, first.Decks), backwards)
	got := titles(second.Edition.Topics)
	if first.Edition.Has("instruments 9") || got[0] != "instruments 9" || got[1] != "instruments 8" {
		t.Errorf("the second edition holds %q", got)
	}
	slices.Sort(got)
	if len(slices.Compact(got)) != Slots {
		t.Errorf("a topic shows twice: %q", got)
	}
}

// FR-016: a refused topic gives way to its category's next and stays unseen.
func TestARefusedTopicStaysUnseen(t *testing.T) {
	t.Parallel()
	l := lists(10)
	p := fill(t, NewDraft(1, Categories, l, Decks(nil).Matched(l, still)), still, "astronomy 1")
	if p.Edition.Topics[1].Title != "astronomy 2" || slices.Contains(p.Decks["astronomy"].Seen, "astronomy 1") {
		t.Errorf("edition %q, seen %q", titles(p.Edition.Topics), p.Decks["astronomy"].Seen)
	}
}

// A category run dry gives way to the next; with none left nothing is
// proposed; a deck naming a topic its list lost is passed over.
func TestCategoriesRunningDry(t *testing.T) {
	t.Parallel()
	l := lists(8)
	l["instruments"] = l["instruments"][:1]
	p := fill(t, NewDraft(1, Categories[:3], l, Decks(nil).Matched(l, still)), still)
	if got := titles(p.Edition.Topics); got[3] != "astronomy 2" {
		t.Errorf("slot 4 holds %q", got[3])
	}
	few := Lists{"astronomy": {{Title: "Only", Category: "astronomy"}}}
	d, _, ok := NewDraft(1, Categories, few, Decks(nil).Matched(few, still)).Propose(still)
	if !ok {
		t.Fatal("the only topic was not proposed")
	}
	if _, _, ok = d.Take().Propose(still); ok {
		t.Error("a second topic was proposed from a list of one")
	}
	stale := Decks{"astronomy": {Order: []string{"Gone"}}}
	if _, _, ok = NewDraft(1, Categories, few, stale).Propose(still); ok {
		t.Error("a topic no list holds was proposed")
	}
}

// A changed list: topics gone leave the deck and what was seen; new ones go
// after those already in order.
func TestADeckFollowsItsList(t *testing.T) {
	t.Parallel()
	d := Deck{Order: []string{"C", "A", "B"}, Seen: []string{"C", "A"}}.Matched([]string{"A", "B", "D", "E"}, backwards)
	if !slices.Equal(d.Order, []string{"A", "B", "E", "D"}) || !slices.Equal(d.Seen, []string{"A"}) {
		t.Errorf("deck %+v", d)
	}
}

// FR-010: an edition is due on a later date only; there being none is due.
func TestAnEditionIsDueOnALaterDate(t *testing.T) {
	t.Parallel()
	e := Edition{Number: 14, Date: "2026-12-22"}
	at := func(d, h, m int) time.Time { return time.Date(2026, time.December, d, h, m, 0, 0, time.UTC) }
	if e.Due(at(22, 23, 59)) || !e.Due(at(23, 0, 1)) || e.Due(at(21, 12, 0)) || !(Edition{}).Due(at(1, 0, 0)) {
		t.Error("due on the wrong date")
	}
}

// FR-037: an edition prepared for another choice does not count.
func TestAPreparedEditionIsForItsChoice(t *testing.T) {
	t.Parallel()
	p := Prepared{Edition: Edition{Number: 2}, Chosen: keys(Categories)}
	if !p.For(Categories) || p.For(Chosen([]string{"Astronomy"})) || (Prepared{Chosen: p.Chosen}).For(Categories) {
		t.Error("the prepared edition was taken for the wrong choice")
	}
}

func TestTopicsAndTitles(t *testing.T) {
	t.Parallel()
	if !slices.Equal(CategoryNames(), []string{"Instruments", "Astronomy", "Archaeology", "Geography", "Microscopy", "Inventions", "History", "Extremes"}) {
		t.Errorf("names %q", CategoryNames())
	}
	l := lists(2)
	if got, ok := l.Find("astronomy 2"); !ok || got.Category != "astronomy" {
		t.Errorf("found %+v, %v", got, ok)
	}
	if _, ok := l.Find("nothing"); ok {
		t.Error("found a topic no list holds")
	}
	read := []string{"B", "A"}
	if got := Remember(read, "A"); !slices.Equal(got, []string{"A", "B"}) || !slices.Equal(read, []string{"B", "A"}) {
		t.Errorf("history %q from %q", got, read)
	}
	marked := Mark(nil, "A")
	if !slices.Equal(marked, []string{"A"}) || len(Mark(marked, "A")) != 0 {
		t.Errorf("bookmarks %q", marked)
	}
}
