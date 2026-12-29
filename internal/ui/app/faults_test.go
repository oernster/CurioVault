package app

import (
	"testing"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/ui/screens"

	"curiovault/internal/application"
	"curiovault/internal/ui/layout"
	"curiovault/internal/ui/paint"
)

// FR-033 and the state that could not be read: each said in red until the
// next tap.
func TestWhatIsNotKeptIsSaid(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.store.readErr, r.store.writeErr = testkit.ErrDown, testkit.ErrDown
	r.start()
	r.sees("front Edition 1,", "4 held", application.NoteUnread)
	r.tap(geo.Lead.Box)
	r.sees("article instruments 1 0/", "marked false: ")
	r.tap(geo.Bookmark)
	r.sees("article instruments 1 0/", "marked true: "+application.NoteNotSaved)
	r.lib.Drop("astronomy 1")
	r.tap(geo.Reader.StoryBack)
	r.sees("front Edition 1, 8 tiles, 7 items")
}

// FR-019: a front picture that could not be had leaves its article without
// one; it is tried again on the way back from another screen.
func TestAFrontPictureIsTriedAgain(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.web.Bad = "instruments 1.jpg"
	r.start()
	r.sees("front Edition 1,", "3 held, 0 pending")
	r.web.Set(func(w *testkit.Web) { w.Bad = "" })
	r.control(layout.NavRecent)
	r.sees("list Recent")
	r.control(layout.NavHome)
	r.sees("front Edition 1,", "4 held")
}

// What the tablet remembers is there after a restart, with no network.
func TestARestart(t *testing.T) {
	t.Parallel()
	before := used(t)
	before.menu(layout.MenuClose)
	before.stopped()
	r := newRig(t)
	r.store, r.lib, r.web = before.store, before.lib, before.web
	r.web.Set(func(w *testkit.Web) { w.Err = testkit.ErrDown })
	r.start()
	r.sees("front Edition 1,", "4 held, 0 pending")
	r.pass(tomorrow)
	r.sees("front Edition 2,")
}

// Back to an article since gone goes on to the screen before it.
func TestBackToAnArticleGone(t *testing.T) {
	t.Parallel()
	r := used(t)
	r.tap(geo.Lead.Box)
	r.sees("article instruments 1 0/")
	r.control(layout.NavRandom)
	r.sees("article instruments 2 0/")
	r.lib.Drop("instruments 1")
	r.tap(geo.Reader.StoryBack)
	r.sees("front Edition 1,", application.NoteNoArticle)
}

// An article gone from the tablet is said to be; the screen stays.
func TestAnArticleThatCannotBeRead(t *testing.T) {
	t.Parallel()
	r := used(t)
	r.lib.Drop("instruments 1")
	r.tap(geo.Lead.Box)
	r.sees("front Edition 1,", application.NoteNoArticle)
}

// A panic beside the loop, else in a drawing, is a screen that says so and a
// line in the log; the app goes on.
func TestAFaultIsAScreen(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.web.Boom = true
	r.start()
	r.sees("message " + InternalFault)
	r.web.Set(func(w *testkit.Web) { w.Boom = false })
	r.pass(application.RetryAfter)
	r.sees("front Edition 1,", "4 held")
	if !r.log.Says("panic: web bug") {
		t.Error("the log does not say why")
	}
	r.lib.Boom("instruments 1")
	r.screen.Turn(t, surface.Portrait)
	r.sees("message " + InternalFault)
	r.lib.Boom("")
	r.control(layout.NavHome)
	r.sees("front Edition 1,")
}

// A picture that panics is a fault too; so is a random article that does.
func TestAFaultInAPictureOrRandom(t *testing.T) {
	t.Parallel()
	r := used(t)
	r.web.Set(func(w *testkit.Web) { w.Boom, w.Kept = true, map[string]bool{} })
	r.pass(tomorrow)
	r.sees("message " + InternalFault)
	for _, topics := range lists(20) {
		for _, topic := range topics {
			r.lib.Drop(topic.Title)
		}
	}
	r.control(layout.NavRandom)
	r.sees("message " + InternalFault)
}

// The three ways a run ends.
func TestTheRunEnds(t *testing.T) {
	t.Parallel()
	r := used(t)
	r.menu(layout.MenuClose)
	r.stopped()

	r = used(t)
	r.screen.Close()
	r.stopped()

	r = used(t)
	r.tap(geo.MenuControl)
	r.sees("menu")
	r.screen.Close()
	r.stopped()

	r = used(t)
	r.menu(layout.MenuCategories)
	r.sees("toggles")
	r.screen.Close()
	r.stopped()
}

func TestAPainterForEachLayout(t *testing.T) {
	t.Parallel()
	l, p := drawn{Painter: &paint.Painter{}}, drawn{Painter: &paint.Painter{}}
	both := Painters{Landscape: l, Portrait: p}
	if both.For(surface.Landscape) != Painter(l) || both.For(surface.Portrait) != Painter(p) {
		t.Error("a layout has the other's painter")
	}
	var _ screens.Drawer = both.For(surface.Portrait)
}

// FR-071: an edition that came but could not be saved is told as that, never as a want of
// Wi-Fi, on the first start as on a later day.
func TestATabletThatCannotSaveAnEdition(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.lib.Fill(testkit.ErrDown)
	r.start()
	r.sees("message " + application.FullTitle)
	r.lib.Fill(nil)
	r.menu(layout.MenuNewEdition)
	r.sees("front Edition 1,")
	r.eventually("the next edition", func() bool { return r.holds.Held() == 0 })
	r.menu(layout.MenuNewEdition)
	r.sees("front Edition 2,")
	r.lib.Fill(testkit.ErrDown)
	r.menu(layout.MenuNewEdition)
	r.sees("front", ": "+reading.SaysNotKept)
}
