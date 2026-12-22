package application

import (
	"slices"
	"time"

	"remarkablepro-common/domain/choice"

	"curiovault/internal/domain"
)

// Notes: what a screen says in red when something did not work.
const (
	NoteUnread      = "Your lists could not be read."
	NoteSettings    = "Categories could not be read."
	NoteNotSaved    = "Not saved: kept until closing."
	NoteKeepOne     = "At least one category stays on."
	NoteNoEdition   = "No new edition could be fetched."
	NoteNoRandom    = "No other article could be had."
	NoteNoArticle   = "That article could not be read."
	NoteFetching    = "Fetching the next edition."
	NoteFindingMore = "Fetching an article."
)

// Cabinet is what the tablet remembers, saved at every change. Only the run
// loop uses it. What cannot be saved holds until the app closes.
type Cabinet struct {
	state    StateStore
	settings SettingsStore
	shuffle  domain.Shuffle
	log      Logger

	State
	Lists domain.Lists
	// Off are the names of the categories turned off.
	Off []string
}

// Open reads what the tablet remembers, matching the decks to lists. note is
// what to tell the reader when something could not be read.
func Open(state StateStore, settings SettingsStore, lists domain.Lists, shuffle domain.Shuffle, log Logger) (c *Cabinet, note string) {
	c = &Cabinet{state: state, settings: settings, shuffle: shuffle, log: log, Lists: lists}
	off, err := settings.CategoriesOff()
	if err != nil {
		log.Printf("settings: %v", err)
		note = NoteSettings
	}
	var ignored []string
	if c.Off, ignored = choice.Usable(domain.CategoryNames(), off); len(ignored) > 0 {
		log.Printf("settings: categories turned off but ignored: %v", ignored)
	}
	if c.State, err = state.Read(); err != nil {
		log.Printf("state: %v", err)
		note = NoteUnread
	}
	c.Decks = c.Decks.Matched(lists, shuffle)
	return c, note
}

// Chosen are the categories chosen.
func (c *Cabinet) Chosen() []domain.Category { return domain.Chosen(c.Off) }

// Ready reports whether the next edition is kept, for the categories chosen.
func (c *Cabinet) Ready() bool { return c.Next.For(c.Chosen()) }

// Draft starts the edition after the present one.
func (c *Cabinet) Draft() domain.Draft {
	return domain.NewDraft(c.Present.Number+1, c.Chosen(), c.Lists, c.Decks)
}

// Prepare keeps p as the next edition; it reports whether p was made for the
// categories chosen now.
func (c *Cabinet) Prepare(p domain.Prepared) bool {
	if !p.For(c.Chosen()) {
		return false
	}
	c.Next = p
	c.save()
	return true
}

// Advance shows the prepared edition, dated now; its topics count as seen
// from then on (FR-010, FR-012).
func (c *Cabinet) Advance(now time.Time) {
	c.Present, c.Decks = c.Next.Edition, c.Next.Decks
	c.Present.Date = now.Format(domain.DateForm)
	c.Next = domain.Prepared{}
	c.save()
}

// Opened puts title at the head of the history (FR-034).
func (c *Cabinet) Opened(title string) {
	c.History = domain.Remember(c.History, title)
	c.save()
}

// Marked reports whether title is bookmarked.
func (c *Cabinet) Marked(title string) bool { return slices.Contains(c.Bookmarks, title) }

// Mark adds title to the bookmarks, else takes it out (FR-032); note says so
// when that could not be saved (FR-033).
func (c *Cabinet) Mark(title string) (note string) {
	c.Bookmarks = domain.Mark(c.Bookmarks, title)
	if !c.save() {
		return NoteNotSaved
	}
	return ""
}

func (c *Cabinet) save() bool {
	if err := c.state.Write(c.State); err != nil {
		c.log.Printf("saving the state: %v", err)
		return false
	}
	return true
}

// On reports, in the categories' order, which are chosen.
func (c *Cabinet) On() []bool { return choice.On(domain.CategoryNames(), c.Off) }

// Toggle turns the i-th category off, else on, saving the choice (FR-037);
// the last one chosen stays (FR-038). note is what to say of it.
func (c *Cabinet) Toggle(i int) (note string) {
	names := domain.CategoryNames()
	off, refused := choice.Toggle(names, c.Off, names[i])
	if refused {
		return NoteKeepOne
	}
	c.Off = off
	if err := c.settings.SaveCategoriesOff(off); err != nil {
		c.log.Printf("saving the categories: %v", err)
		return NoteNotSaved
	}
	return ""
}
