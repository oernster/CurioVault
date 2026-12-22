// Package domain holds the encyclopaedia's rules: which topics fill an
// edition, what an article is made of and which of its words are shown. It
// does no I/O, reads no clock and draws no lots of its own: a shuffle is
// handed in.
package domain

import "slices"

// Category is a subject topics are grouped by. Key names it in files.
type Category struct{ Key, Name string }

// Categories are the subjects of this version, in the order their tiles show
// (FR-002).
var Categories = []Category{
	{Key: "instruments", Name: "Instruments"},
	{Key: "astronomy", Name: "Astronomy"},
	{Key: "archaeology", Name: "Archaeology"},
	{Key: "geography", Name: "Geography"},
	{Key: "microscopy", Name: "Microscopy"},
	{Key: "inventions", Name: "Inventions"},
	{Key: "history", Name: "History"},
	{Key: "extremes", Name: "Extremes"},
}

// CategoryNames are the categories' names in order, for the choice of them
// (FR-037).
func CategoryNames() []string {
	out := make([]string, len(Categories))
	for i, c := range Categories {
		out[i] = c.Name
	}
	return out
}

// Chosen are the categories whose names are not in off (FR-037).
func Chosen(off []string) []Category {
	var out []Category
	for _, c := range Categories {
		if !slices.Contains(off, c.Name) {
			out = append(out, c)
		}
	}
	return out
}

// Topic is one entry of a category's list: the title of a Wikipedia article,
// its category's key; Picture names the Wikimedia Commons file to use where the
// article's own main picture is not.
type Topic struct{ Title, Category, Picture string }

// Lists are every category's topics by the category's key.
type Lists map[string][]Topic

// Find is the topic titled title; false when no list holds it.
func (l Lists) Find(title string) (Topic, bool) {
	for _, topics := range l {
		for _, t := range topics {
			if t.Title == title {
				return t, true
			}
		}
	}
	return Topic{}, false
}

// Remember is titles with title first, held once (FR-034): the latest read
// leads the history. titles is left as it was.
func Remember(titles []string, title string) []string {
	return append([]string{title}, without(titles, title)...)
}

// Mark puts title first among the bookmarks, else takes it out when it is
// there (FR-032). titles is left as it was.
func Mark(titles []string, title string) []string {
	if slices.Contains(titles, title) {
		return without(titles, title)
	}
	return Remember(titles, title)
}

func without(titles []string, title string) []string {
	return slices.DeleteFunc(slices.Clone(titles), func(t string) bool { return t == title })
}
