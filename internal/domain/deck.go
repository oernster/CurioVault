package domain

import "slices"

// Shuffle puts n things in a new order through swap, as math/rand's does; the
// domain draws no lots of its own.
type Shuffle func(n int, swap func(i, j int))

func shuffled(titles []string, by Shuffle) []string {
	out := slices.Clone(titles)
	by(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

// Deck is one category's topics in the order this tablet shows them, with
// those already seen on a front page (FR-013).
type Deck struct{ Order, Seen []string }

// Matched is the deck made to hold exactly titles: a topic gone from the
// list leaves it; one new to the list is shuffled in after the rest. A new
// tablet's deck is every topic, shuffled.
func (d Deck) Matched(titles []string, by Shuffle) Deck {
	gone := func(t string) bool { return !slices.Contains(titles, t) }
	order := slices.DeleteFunc(slices.Clone(d.Order), gone)
	fresh := slices.DeleteFunc(slices.Clone(titles), func(t string) bool { return slices.Contains(order, t) })
	return Deck{Order: append(order, shuffled(fresh, by)...), Seen: slices.DeleteFunc(slices.Clone(d.Seen), gone)}
}

// Next is the first unseen topic skip does not refuse, with the deck once it
// has been seen. When there is none, every topic counts as unseen again and
// the deck is shuffled afresh (FR-014). ok is false when skip refuses all.
func (d Deck) Next(skip func(string) bool, by Shuffle) (title string, after Deck, ok bool) {
	for _, deck := range []Deck{d, {Order: shuffled(d.Order, by)}} {
		for _, t := range deck.Order {
			if !slices.Contains(deck.Seen, t) && !skip(t) {
				return t, Deck{Order: deck.Order, Seen: append(slices.Clone(deck.Seen), t)}, true
			}
		}
	}
	return "", d, false
}

// Decks are the decks by category key.
type Decks map[string]Deck

// Matched is every category of lists with its deck made to hold its topics.
func (d Decks) Matched(lists Lists, by Shuffle) Decks {
	out := Decks{}
	for key, topics := range lists {
		titles := make([]string, len(topics))
		for i, t := range topics {
			titles[i] = t.Title
		}
		out[key] = d[key].Matched(titles, by)
	}
	return out
}

func (d Decks) with(key string, deck Deck) Decks {
	out := Decks{key: deck}
	for k, v := range d {
		if k != key {
			out[k] = v
		}
	}
	return out
}
