package domain

import (
	"slices"
	"time"
)

// An edition's articles: one lead, then the cards, then the links.
const (
	Cards = 3
	Links = 4
	// Slots is how many articles an edition holds.
	Slots = 1 + Cards + Links
	// Pictured is how many of them, from the lead on, the front page shows
	// with a picture.
	Pictured = 1 + Cards
)

// DateForm writes an edition's date so that a later one sorts after it.
const DateForm = "2006-01-02"

// Edition is one front page: its number, counted from 1, the date it was
// first shown and its topics, the lead first. The zero Edition is none.
type Edition struct {
	Number int
	Date   string
	Topics []Topic
}

// Shown reports whether there is an edition.
func (e Edition) Shown() bool { return e.Number > 0 }

// Due reports whether now is on a later date than the edition's; so it is
// when there is none (FR-010). A clock set back changes nothing.
func (e Edition) Due(now time.Time) bool { return now.Format(DateForm) > e.Date }

// Has reports whether the edition shows title.
func (e Edition) Has(title string) bool {
	return slices.ContainsFunc(e.Topics, func(t Topic) bool { return t.Title == title })
}

// Prepared is an edition wholly fetched but not yet shown, with the choice of
// categories it was made for and the decks as they stand once it is shown.
type Prepared struct {
	Edition Edition
	Chosen  []string
	Decks   Decks
}

// For reports whether the edition is there and was made for the categories
// chosen now (FR-037).
func (p Prepared) For(chosen []Category) bool {
	return p.Edition.Shown() && slices.Equal(p.Chosen, keys(chosen))
}

func keys(categories []Category) []string {
	out := make([]string, len(categories))
	for i, c := range categories {
		out[i] = c.Key
	}
	return out
}

// Draft is an edition being filled (FR-013): each step proposes a topic,
// which is then taken or refused. A Draft is a value; each step answers the
// next one.
type Draft struct {
	number  int
	chosen  []string
	lists   Lists
	decks   Decks
	topics  []Topic
	refused []string
	// after is the decks once the topic proposed has been taken.
	proposed Topic
	after    Decks
}

// NewDraft starts edition number from the categories chosen.
func NewDraft(number int, chosen []Category, lists Lists, decks Decks) Draft {
	return Draft{number: number, chosen: keys(chosen), lists: lists, decks: decks}
}

// Full reports whether every slot is filled.
func (d Draft) Full() bool { return len(d.topics) == Slots }

// Propose offers a topic for the next slot: the slot's category takes its
// turn, the category that starts moving on by one each edition; no topic
// comes twice in one edition nor once it was refused. A category with none
// left gives way to the next; ok is false when no category has one.
func (d Draft) Propose(by Shuffle) (next Draft, t Topic, ok bool) {
	skip := func(title string) bool {
		return slices.Contains(d.refused, title) || Edition{Topics: d.topics}.Has(title)
	}
	for turn := range d.chosen {
		key := d.chosen[(d.number-1+len(d.topics)+turn)%len(d.chosen)]
		title, deck, found := d.decks[key].Next(skip, by)
		if !found {
			continue
		}
		at := slices.IndexFunc(d.lists[key], func(t Topic) bool { return t.Title == title })
		if at < 0 {
			continue
		}
		d.proposed, d.after = d.lists[key][at], d.decks.with(key, deck)
		return d, d.proposed, true
	}
	return d, Topic{}, false
}

// Take puts the topic proposed into its slot.
func (d Draft) Take() Draft {
	d.topics, d.decks = append(slices.Clone(d.topics), d.proposed), d.after
	return d
}

// Refuse leaves the topic proposed out of this edition and unseen (FR-016).
func (d Draft) Refuse() Draft {
	d.refused = append(slices.Clone(d.refused), d.proposed.Title)
	return d
}

// Prepared is the full edition, not yet dated.
func (d Draft) Prepared() Prepared {
	return Prepared{Edition: Edition{Number: d.number, Topics: d.topics}, Chosen: d.chosen, Decks: d.decks}
}
