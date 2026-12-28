package app

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"

	"curiovault/internal/application"
	"curiovault/internal/domain"
	"curiovault/internal/ui/layout"
	"curiovault/internal/ui/paint"
)

func others(n int) (out []domain.Entry) {
	for i := range n {
		title := fmt.Sprintf("other %d", i+1)
		out = append(out, domain.Entry{Topic: domain.Topic{Title: title}, Name: title})
	}
	return out
}

// FR-040 to FR-045: the letters tapped find subjects; one not kept is fetched
// with its category and opened; Back leads to the page as it was left.
func TestFindingASubject(t *testing.T) {
	t.Parallel()
	r := used(t)
	r.drop()
	r.control(layout.NavFind)
	r.sees(`find "", 0 rows, 160 subjects are built in`)
	r.types("his")
	r.press(paint.Tap{Act: paint.Open, Title: "history 10"})
	r.sees("article history 10 0/")
	if a, err := r.lib.Load("history 10"); err != nil || a.Topic.Category != "history" {
		t.Errorf("kept as %+v, %v", a.Topic, err)
	}
	r.tap(geo.Reader.StoryBack)
	r.sees(`find "his"`)
	r.press(paint.Tap{Act: paint.Press, At: len(r.painter().Keys()) - 1})
	r.sees(`find "hi"`)
	r.press(paint.Tap{Act: paint.Back})
	r.sees("front")
}

// FR-046, FR-047, FR-051, FR-052: a search lists what Wikipedia has and asks
// for more only when a page needs it; an article found is kept with its
// pictures and listed on the page that finds.
func TestSearchingWikipedia(t *testing.T) {
	t.Parallel()
	r := used(t)
	r.finder.all = others(30)
	r.control(layout.NavFind)
	r.sees("find")
	r.types("o")
	r.press(paint.Tap{Act: paint.AskWiki})
	r.sees("results 30 articles found for “o”, 20 rows, 0/2")
	r.press(paint.Tap{Act: paint.Turn, At: 1})
	r.sees("30 rows, 1/3")
	r.screen.Turn(t, surface.Landscape) // the first row there stays on the page
	r.sees("30 rows, 0/3")
	r.screen.Turn(t, surface.Portrait)
	r.sees("30 rows, 1/3")
	r.press(paint.Tap{Act: paint.Turn, At: 2})
	r.sees("30 rows, 2/3")
	r.finder.set(func(f *finder) {
		if !slices.Equal(f.asked, []int{0, each}) {
			t.Errorf("asked from %v", f.asked)
		}
	})
	r.press(paint.Tap{Act: paint.Open, Title: "other 30"})
	r.sees("article other 30 0/")
	r.eventually("its last picture", func() bool { return r.web.Has(testkit.PictureLink("other 30" + testkit.LastPicture)) })
	r.control(layout.NavFind)
	r.sees(`find "", 1 rows`)
}

// FR-048, FR-049: a search that fails says so on its page, from where it can be
// asked again; more that cannot be had leaves what is there.
func TestASearchThatFails(t *testing.T) {
	t.Parallel()
	r := used(t)
	r.finder.all, r.finder.err = others(30), errDown
	r.control(layout.NavFind)
	r.sees("find")
	r.types("o")
	r.press(paint.Tap{Act: paint.AskWiki})
	r.sees("results " + application.NoteForSearch(errDown))
	r.finder.set(func(f *finder) { f.err = nil })
	r.press(paint.Tap{Act: paint.AskWiki})
	r.sees("results 30 articles")
	r.finder.set(func(f *finder) { f.err = application.ErrBusy })
	r.press(paint.Tap{Act: paint.Turn, At: 1})
	r.sees("20 rows, 0/2: " + application.NoteForSearch(application.ErrBusy))
	r.press(paint.Tap{Act: paint.Back})
	r.sees(`find "o"`)
}

// A search that takes a while says so; a tap meanwhile gives it up and lets the
// tablet go.
func TestASearchCanBeGivenUp(t *testing.T) {
	t.Parallel()
	r := used(t)
	r.finder.held = make(chan struct{})
	r.control(layout.NavFind)
	r.sees("find")
	r.types("o")
	r.eventually("the tablet let go", func() bool { return r.holds.Held() == 0 })
	r.press(paint.Tap{Act: paint.AskWiki})
	r.fire(NoteDelay)
	r.sees(`find "o"`, application.NoteSearching)
	r.press(paint.Tap{Act: paint.Back})
	r.sees("front")
	r.eventually("the tablet let go", func() bool { return r.holds.Held() == 0 })
}

// FR-053: an article that cannot be had says so where it was asked for; nothing
// of it is kept.
func TestAnArticleThatCannotBeHad(t *testing.T) {
	t.Parallel()
	r := used(t)
	r.drop()
	r.web.Set(func(w *testkit.Web) { w.Err = errDown })
	r.tap(geo.Ways[0])
	r.sees("day On 22 December, today true, 1 events")
	r.press(paint.Tap{Act: paint.Open, Title: "history 9"})
	r.sees("day On 22 December", application.NoteNoWiFi)
	if r.lib.Has("history 9") {
		t.Error("something of it is kept")
	}
}

// FR-062 to FR-064, FR-067: the days one after another and by month, with a way
// back to today.
func TestTheDays(t *testing.T) {
	t.Parallel()
	r := used(t)
	christmas := domain.Day{Month: time.December, Day: 25}
	r.tap(geo.Ways[0])
	r.sees("day On 22 December, today true")
	r.press(paint.Tap{Act: paint.ShowDay, Day: christmas})
	r.sees("day On 25 December, today false")
	r.press(paint.Tap{Act: paint.Months})
	r.sees("month December")
	r.press(paint.Tap{Act: paint.Months, Month: time.January})
	r.sees("month January")
	r.press(paint.Tap{Act: paint.ShowDay, Day: domain.Day{Month: time.January, Day: 3}})
	r.sees("day On 3 January, today false, 0 events")
	r.press(paint.Tap{Act: paint.ShowDay})
	r.sees("day On 22 December, today true")
	r.press(paint.Tap{Act: paint.Back})
	r.sees("front")
}

// FR-068: a day that ends while its page is showing is no longer called today.
func TestADayEnds(t *testing.T) {
	t.Parallel()
	r := used(t)
	r.tap(geo.Ways[0])
	r.sees("day On 22 December, today true")
	r.pass(tomorrow)
	r.sees("day On 22 December, today false")
}

// FR-055 to FR-057, FR-060, FR-061: the timeline by page and by category; a
// moment, the one after it and its day; the timeline goes with the moment.
func TestTheTimelineAndItsMoments(t *testing.T) {
	t.Parallel()
	r := used(t)
	r.tap(geo.Ways[1])
	r.sees("timeline 0, 20 rows")
	r.press(paint.Tap{Act: paint.Turn, At: 1})
	r.sees("timeline 1, 20 rows")
	second := domain.Categories[1].Key
	r.press(paint.Tap{Act: paint.Choose, Title: second})
	r.sees("timeline 0, 10 rows")
	r.press(paint.Tap{Act: paint.ShowMoment, At: 6})
	r.sees("moment Moment N, picture true, 5 7")
	r.press(paint.Tap{Act: paint.ShowMoment, At: 7})
	r.sees("moment Moment P, picture true, 6 8")
	r.press(paint.Tap{Act: paint.ShowDay, Day: domain.Day{Month: time.December, Day: 22}})
	r.sees("day On 22 December")
	r.press(paint.Tap{Act: paint.Back})
	r.sees("moment Moment P")
	r.press(paint.Tap{Act: paint.Open, Title: second + " 1"})
	r.sees("article " + second + " 1")
	r.tap(geo.Reader.StoryBack)
	r.sees("moment Moment P")
	r.press(paint.Tap{Act: paint.Back})
	r.sees("timeline 1, 10 rows")
	r.press(paint.Tap{Act: paint.Choose, Title: second})
	r.sees("timeline 0, 20 rows")
	r.lib.Drop("instruments 1")
	r.press(paint.Tap{Act: paint.ShowMoment, At: 0})
	r.sees("moment Moment A, picture false, -1 1")
}

// The last moment has none after it.
func TestTheLastMoment(t *testing.T) {
	t.Parallel()
	r := used(t)
	r.tap(geo.Ways[1])
	r.sees("timeline 0")
	r.press(paint.Tap{Act: paint.Turn, At: 1})
	r.sees("timeline 1")
	r.press(paint.Tap{Act: paint.Turn, At: 2})
	r.sees("timeline 2")
	r.press(paint.Tap{Act: paint.ShowMoment, At: momentsHeld - 1})
	r.sees("moment Moment T", "18 -1")
	r.screen.Tap(geo.Reader.StoryNext.Min) // nothing is there
	r.press(paint.Tap{Act: paint.Back})
	r.sees("timeline 2")
}

// A panic in what the reader waits for is a fault on the screen; one in the
// pictures kept beside the loop is a line in the log.
func TestAFaultInAnErrand(t *testing.T) {
	t.Parallel()
	r := used(t)
	r.web.Set(func(w *testkit.Web) { w.Boom = true })
	r.control(layout.NavFind)
	r.sees("find")
	r.finder.set(func(f *finder) { f.all = others(1) })
	r.types("o")
	r.press(paint.Tap{Act: paint.AskWiki})
	r.sees("results 1 article")
	r.press(paint.Tap{Act: paint.Open, Title: "other 1"})
	r.sees("message " + InternalFault)
}
