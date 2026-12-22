package application

import (
	"slices"
	"testing"
	"time"

	"curiovault/internal/domain"
)

var day = time.Date(2026, time.December, 22, 9, 0, 0, 0, time.UTC)

func opened(t *testing.T, m *memory, c *choices, log *logLines) *Cabinet {
	t.Helper()
	cab, note := Open(m, c, lists(10), still, log)
	if note != "" {
		t.Fatalf("opening said %q", note)
	}
	return cab
}

func prepared(t *testing.T, c *Cabinet) domain.Prepared {
	t.Helper()
	p, err := stockOf(&web{}, newShelf(), newAlbum(), &logLines{}).Edition(t.Context(), c.Draft())
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// FR-010, FR-012: the prepared edition becomes the present one with today's
// date; its topics are then seen; all of it is there after a restart.
func TestAPreparedEditionIsShownAndRemembered(t *testing.T) {
	t.Parallel()
	m, c, log := &memory{}, &choices{}, &logLines{}
	cab := opened(t, m, c, log)
	if cab.Ready() || cab.Present.Shown() {
		t.Fatal("a new tablet has an edition")
	}
	p := prepared(t, cab)
	if !cab.Prepare(p) || !cab.Ready() || len(cab.Decks["astronomy"].Seen) != 0 {
		t.Error("the prepared edition was not kept, else counts as seen")
	}
	cab.Advance(day)
	again := opened(t, m, c, log)
	if again.Present.Number != 1 || again.Present.Date != "2026-12-22" || again.Ready() || len(again.Decks["astronomy"].Seen) != 1 {
		t.Errorf("after a restart %+v, seen %q", again.Present, again.Decks["astronomy"].Seen)
	}
	log.want(t)
}

// FR-037, FR-038: a category turned off leaves the prepared edition behind;
// the last one stays; the choice is saved, else holds with a note.
func TestTheChoiceOfCategories(t *testing.T) {
	t.Parallel()
	m, c, log := &memory{}, &choices{off: []string{"Geology"}}, &logLines{}
	cab := opened(t, m, c, log)
	p := prepared(t, cab)
	cab.Prepare(p)
	if note := cab.Toggle(1); note != "" || !slices.Equal(c.off, []string{"Astronomy"}) || cab.On()[1] || !cab.On()[0] {
		t.Errorf("turning astronomy off: %q, saved %q", note, c.off)
	}
	if cab.Ready() || cab.Prepare(p) {
		t.Error("an edition made for the old choice still counts")
	}
	last := len(domain.Categories) - 1
	for i := range last {
		if cab.On()[i] {
			cab.Toggle(i)
		}
	}
	if len(cab.Chosen()) != 1 || cab.Toggle(last) != NoteKeepOne || !cab.On()[last] {
		t.Error("the last category did not stay")
	}
	c.saveErr = errDown
	if note := cab.Toggle(0); note != NoteNotSaved || !cab.On()[0] {
		t.Errorf("a choice that cannot be saved: %q", note)
	}
	log.want(t, "Geology", "saving the categories")
}

// FR-032 to FR-034: bookmarks and history, latest first; a bookmark that
// cannot be saved holds and says so.
func TestBookmarksAndHistory(t *testing.T) {
	t.Parallel()
	m, log := &memory{}, &logLines{}
	cab := opened(t, m, &choices{}, log)
	for _, title := range []string{"A", "B", "A"} {
		cab.Opened(title)
	}
	if cab.Mark("B") != "" || !cab.Marked("B") || !slices.Equal(m.History, []string{"A", "B"}) || !slices.Equal(m.Bookmarks, []string{"B"}) {
		t.Errorf("saved %+v", m.State)
	}
	m.writeErr = errDown
	if note := cab.Mark("C"); note != NoteNotSaved || !cab.Marked("C") {
		t.Errorf("a bookmark that cannot be saved: %q", note)
	}
	m.writeErr = nil
	if cab.Mark("B") != "" || cab.Marked("B") {
		t.Error("a second tap did not take the bookmark out")
	}
	log.want(t, "saving the state")
}

// What cannot be read is said and logged; the app still opens.
func TestWhatCannotBeReadIsSaid(t *testing.T) {
	t.Parallel()
	log := &logLines{}
	if cab, note := Open(&memory{}, &choices{readErr: errDown}, lists(1), still, log); note != NoteSettings || len(cab.Chosen()) != len(domain.Categories) {
		t.Errorf("settings unread: %q", note)
	}
	if cab, note := Open(&memory{readErr: errDown}, &choices{}, lists(1), still, log); note != NoteUnread || len(cab.Decks) != len(domain.Categories) {
		t.Errorf("state unread: %q", note)
	}
	log.want(t, "settings", "state")
}
