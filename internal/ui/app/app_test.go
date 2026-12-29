package app

import (
	"fmt"
	"image"
	"slices"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"

	"curiovault/internal/application"
	"curiovault/internal/domain"
	"curiovault/internal/ui/layout"
)

const (
	tomorrow = 24 * time.Hour
	card     = 0 // the first card, which shows astronomy 1
	link     = 0 // the first link, which shows microscopy 1
)

func (r *rig) menu(button int) {
	r.t.Helper()
	r.tap(geo.MenuControl)
	r.sees("menu")
	r.tap(geo.Menu[button])
}

// toggled is the choice of categories with those at off turned off.
func toggled(off ...int) string {
	on := make([]bool, len(domain.Categories))
	for i := range on {
		on[i] = !slices.Contains(off, i)
	}
	return fmt.Sprintf("toggles %v", on)
}

// pass moves the clock on and has the app look at the clock.
func (r *rig) pass(d time.Duration) {
	r.mu.Lock()
	r.now = r.now.Add(d)
	r.mu.Unlock()
	r.fire(LookEvery)
}

// FR-010, FR-015: a new tablet fetches its first edition; the next one, kept
// ahead, takes its place on the next day with the network off.
func TestEachDayBringsAnEdition(t *testing.T) {
	t.Parallel()
	r := used(t)
	r.web.Set(func(w *testkit.Web) { w.Err = testkit.ErrDown })
	r.pass(time.Hour)
	r.pass(tomorrow)
	r.sees("front Edition 2,", "8 items")
	r.sees("front Edition 2,", "4 held, 0 pending")
}

// FR-011: an article or a list open at midnight stays; the edition changes on
// the way back to the front page.
func TestReadingIsNotInterrupted(t *testing.T) {
	t.Parallel()
	r := used(t)
	r.tap(geo.Cards[card].Box)
	r.sees("article astronomy 1 0/")
	r.pass(tomorrow)
	r.screen.Turn(t, surface.Portrait)
	if f := r.screen.Wait(t); !strings.HasPrefix(f.Kind, "article astronomy 1") {
		t.Errorf("at midnight the reader saw %q", f.Kind)
	}
	r.tap(geo.Reader.StoryBack)
	r.sees("front Edition 2,")
}

// FR-012, FR-017: New edition shows the kept one at once; the one after it,
// not kept and not to be had, leaves the edition there and says so, then is
// tried again.
func TestANewEditionByHand(t *testing.T) {
	t.Parallel()
	r := used(t)
	r.web.Set(func(w *testkit.Web) { w.Err = testkit.ErrDown })
	r.menu(layout.MenuNewEdition)
	r.sees("front Edition 2,")
	r.menu(layout.MenuNewEdition)
	r.sees("front Edition 2,", ": "+application.NoteFetching)
	r.sees("front Edition 2,", ": "+application.NoteNoEdition)
	r.web.Set(func(w *testkit.Web) { w.Err = nil })
	r.pass(application.RetryAfter - time.Second)
	if r.lib.Has("archaeology 3") {
		t.Error("tried again too soon")
	}
	r.pass(time.Second)
	r.sees("front Edition 3,")
}

// A next edition that failed ahead of time is said to be missing once its day
// comes.
func TestAnEditionDueWhileARetryWaits(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	gate := make(chan struct{})
	r.start()
	r.sees("front Edition 1,", "4 held")
	r.web.Set(func(w *testkit.Web) { w.Held = gate })
	r.menu(layout.MenuCategories) // a change of categories has it fetched afresh
	r.sees(toggled())
	r.tap(geo.ChoiceButtons(len(domain.Categories))[0])
	r.sees(toggled(0))
	r.web.Set(func(w *testkit.Web) { w.Err = testkit.ErrDown })
	r.tap(geo.ChoiceButtons(len(domain.Categories))[len(domain.Categories)])
	r.sees("front Edition 1, 7 tiles")
	close(gate)
	r.eventually("the failure", func() bool { return r.log.Says("next edition:") })
	r.pass(tomorrow)
	r.sees("front Edition 1,", application.NoteNoEdition)
}

// NFR-AWAKE-001: the tablet is held awake while anything is being fetched, no
// longer: a sleeping one fetches nothing.
func TestTheTabletIsHeldAwakeWhileFetching(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	gate := make(chan struct{})
	r.web.Held = gate
	r.start()
	r.sees("message " + application.FirstTitle)
	if r.holds.Held() == 0 {
		t.Error("asleep while the first edition is fetched")
	}
	close(gate)
	r.sees("front Edition 1,", "4 held")
	r.eventually("the tablet let go", func() bool { return r.holds.Held() == 0 })
	for _, topics := range lists(20) {
		for _, topic := range topics {
			r.lib.Drop(topic.Title)
		}
	}
	again := make(chan struct{})
	r.web.Set(func(w *testkit.Web) { w.Held = again })
	r.control(layout.NavRandom)
	r.eventually("a hold for Random", func() bool { return r.holds.Held() == 1 })
	close(again)
	r.sees("article ")
	r.eventually("the tablet let go", func() bool { return r.holds.Held() == 0 })
}

// NFR-AWAKE-001: an edition is fetched to its last picture and the tablet let go
// while the menu, whose loop takes no answers, is open.
func TestAnEditionIsFetchedBehindTheMenu(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	gate := make(chan struct{})
	r.web.Held = gate
	r.start()
	r.sees("message " + application.FirstTitle)
	r.tap(geo.MenuControl)
	r.sees("menu")
	close(gate)
	last := testkit.PictureLink("instruments 1" + testkit.LastPicture)
	r.eventually("the last picture", func() bool { return r.web.Has(last) })
	r.eventually("the tablet let go", func() bool { return r.holds.Held() == 0 })
	r.tap(geo.Menu[layout.MenuBack])
	r.sees("front Edition 1,", "4 held")
}

// FR-018: a first start with no network says so, keeps its menu and tries
// again; taps elsewhere do nothing.
func TestAFirstStartWithNoNetwork(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.web.Err = testkit.ErrDown
	r.start()
	r.sees("message " + application.FirstTitle)
	r.sees("message " + application.OfflineTitle)
	r.tap(geo.Lead.Box)
	r.web.Set(func(w *testkit.Web) { w.Err = nil })
	r.menu(layout.MenuNewEdition)
	r.sees("message " + application.FirstTitle)
	r.sees("front Edition 1,")
}

// FR-008, FR-022, FR-029, FR-030, FR-032, FR-034: every way into an article,
// Back to where it was opened from, the lists and the bookmark.
func TestTheWaysAround(t *testing.T) {
	t.Parallel()
	r := used(t)
	r.tap(geo.Lead.Box)
	r.sees("article instruments 1 0/")
	r.tap(geo.Reader.StoryNext)
	r.sees("article instruments 1 1/")
	r.tap(geo.Bookmark)
	r.sees("article instruments 1 1/", "marked true: ")
	r.tap(geo.Reader.StoryPrev)
	r.sees("article instruments 1 0/")
	r.tap(geo.Reader.StoryBack)
	r.sees("front Edition 1,")
	r.tap(geo.Links[link].Box)
	r.sees("article microscopy 1 0/")
	r.control(layout.NavBookmarks)
	r.sees("list Bookmarks 0, 1 entries")
	r.control(layout.NavRecent)
	r.sees("list Recent 0, 2 entries")
	r.tap(geo.Rows[1])
	r.sees("article instruments 1 0/", "marked true")
	r.tap(geo.Reader.StoryBack)
	r.sees("list Recent 0, 2 entries")
	r.control(layout.NavHome)
	r.sees("front")
	r.tap(geo.Tile(1, len(domain.Categories)))
	r.sees("list Astronomy 0, 2 entries")
	r.tap(geo.Reader.StoryBack)
	r.sees("front")
}

// A list of more than a page keeps its page while an article is read; the
// buttons stop at each end.
func TestAListKeepsItsPage(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	for _, topic := range lists(20)["archaeology"] {
		a, err := r.web.Article(t.Context(), topic)
		if err != nil {
			t.Fatal(err)
		}
		_ = r.lib.Save(a)
	}
	r.start()
	r.sees("front Edition 1,", "4 held")
	r.tap(geo.Tile(2, len(domain.Categories)))
	r.sees("list Archaeology 0, 20 entries")
	r.tap(geo.Reader.StoryPrev) // nothing before the first page
	r.tap(geo.Reader.StoryNext)
	r.sees("list Archaeology 1,")
	r.tap(geo.Reader.StoryNext) // nor after the last
	r.tap(geo.Rows[0])
	r.sees("article archaeology ")
	r.tap(geo.Reader.StoryBack)
	r.sees("list Archaeology 1,")
	r.lib.Drop("archaeology 9")
	r.screen.Turn(t, surface.Landscape)
	if f := r.sees("list Archaeology 1, 19"); f.Layout != surface.Landscape {
		t.Error("the list did not turn")
	}
	r.tap(layout.Landscape.MenuControl)
	r.sees("menu over list Archaeology 1")
	r.screen.TurnsMenu(t, surface.Portrait, "list Archaeology 1")
}

// FR-020, FR-021: the article is laid out again for the way the tablet is
// held, on a page it has there.
func TestTurningKeepsThePlace(t *testing.T) {
	t.Parallel()
	r := used(t)
	r.tap(geo.Lead.Box)
	r.sees("article instruments 1 0/")
	r.tap(geo.Reader.StoryNext)
	r.sees("article instruments 1 1/")
	r.screen.Turn(t, surface.Landscape)
	if f := r.sees("article instruments 1 1/"); f.Layout != surface.Landscape {
		t.Error("the article did not turn")
	}
	r.tap(layout.Landscape.Reader.StoryNext)
	r.sees("article instruments 1 2/")
	r.tap(layout.Landscape.Reader.StoryNext)
	r.sees("article instruments 1 3/")
	r.screen.Turn(t, surface.Portrait)
	r.sees("article instruments 1 ")
}

// FR-019, FR-023: the pictures of an article are read a page ahead; one that
// cannot be had gives its space to the words and is tried again when the
// article is opened again.
func TestAnArticlesPictures(t *testing.T) {
	t.Parallel()
	r := used(t)
	r.web.Set(func(w *testkit.Web) { w.Bad = testkit.LastPicture })
	r.tap(geo.Lead.Box)
	r.sees("article instruments 1 0/", "1 of 2 pictures")
	// Turned this fast, the pages may leave the picture's behind before it has
	// been tried; going back tries it again.
	kind := ""
	for !strings.Contains(kind, " 9/10") && !strings.Contains(kind, "of 1 pictures") {
		r.tap(geo.Reader.StoryNext)
		kind = r.sees("article instruments 1").Kind
	}
	if !strings.Contains(kind, "of 1 pictures") {
		r.tap(geo.Reader.StoryPrev)
		r.sees("of 1 pictures")
	}
	r.web.Set(func(w *testkit.Web) { w.Bad = "" })
	r.tap(geo.Reader.StoryBack)
	r.sees("front")
	r.tap(geo.Lead.Box)
	r.sees("article instruments 1 0/", "of 2 pictures")
}

// FR-031: Random opens a fetched article, saying so when it takes a while; a
// tap meanwhile gives it up; with nothing to open it says so.
func TestRandom(t *testing.T) {
	t.Parallel()
	r := used(t)
	r.control(layout.NavRandom)
	r.sees("article instruments 2 0/")
	r.control(layout.NavHome)
	r.sees("front")

	for _, topics := range lists(20) {
		for _, topic := range topics[1:] { // all but the front page's
			r.lib.Drop(topic.Title)
		}
	}
	gate := make(chan struct{})
	r.web.Set(func(w *testkit.Web) { w.Held = gate })
	r.forget(NoteDelay)
	r.control(layout.NavRandom)
	r.fire(NoteDelay)
	r.sees("front", ": "+application.NoteFindingMore)
	r.screen.Tap(image.Pt(1, 1)) // a tap on nothing does not give it up
	r.control(layout.NavRecent)
	r.sees("list Recent")
	r.web.Set(func(w *testkit.Web) { w.Err = testkit.ErrDown }) // before the tap: a request notes it as it starts
	r.control(layout.NavRandom)
	close(gate)
	r.sees("list Recent", ": "+application.NoteNoRandom)
}

// FR-037, FR-038: the choice of categories, its last one staying.
func TestChoosingCategories(t *testing.T) {
	t.Parallel()
	r := used(t)
	buttons := geo.ChoiceButtons(len(domain.Categories))
	r.menu(layout.MenuCategories)
	r.sees(toggled())
	last := len(domain.Categories) - 1
	var off []int
	for i := range last {
		r.tap(buttons[i])
		off = append(off, i)
	}
	r.sees(toggled(off...))
	r.tap(buttons[last])
	r.sees(toggled(off...) + ": " + application.NoteKeepOne)
	r.tap(buttons[len(domain.Categories)])
	r.sees("front Edition 1, 1 tiles, 8 items")
	r.menu(layout.MenuNewEdition)
	r.sees("front Edition 2, 1 tiles")
}
