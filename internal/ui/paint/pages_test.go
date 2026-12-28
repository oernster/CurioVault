package paint

import (
	"fmt"
	"image"
	"testing"
	"time"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/testkit"

	"curiovault/internal/application"
	"curiovault/internal/domain"
)

func rows(n int, mark string) (out []application.Row) {
	for i := range n {
		e := entry(fmt.Sprintf("Sample article %d", i+1), "Short description that runs on past the far edge of the page it is listed on", "")
		if i%2 == 0 {
			e.Topic.Category = domain.Categories[i%len(domain.Categories)].Key
		}
		out = append(out, application.Row{Entry: e, Mark: mark})
	}
	return out
}

// FR-040 to FR-044: the page that finds with nothing typed, with letters some
// titles answer and with letters none do.
func TestThePageThatFindsMatchesItsGoldens(t *testing.T) {
	for name, g := range layouts {
		p := painterIn(t, g)
		testkit.Golden(t, "find-"+name, p.Find(application.Find{Count: "881 subjects are built in", Rows: rows(2, "")}, "").Frame)
		testkit.Golden(t, "find-"+name+"-typed", p.Find(application.Find{Typed: "sam", Count: "8 of 881 subjects", Rows: rows(8, application.MarkKept)}, "").Frame)
		none := p.Find(application.Find{Typed: "zzz", Count: "0 of 881 subjects", None: "No subject has a word starting with zzz."}, application.NoteSearching)
		testkit.Golden(t, "find-"+name+"-none", none.Frame)
		if fewer, more := p.FindRows(false), p.FindRows(true); fewer > more || fewer == 0 {
			t.Errorf("%s: %d rows with nothing typed, %d with letters", name, fewer, more)
		}
	}
}

// FR-046 to FR-050: a page of results in the middle, the last one, nothing
// found and each way a search fails; one that Wikipedia refused has no way to
// ask again.
func TestResultsMatchTheirGoldens(t *testing.T) {
	r := application.Results{Under: "4,324 articles found for “sample”", Key: "not one of the 881 built in", Rows: rows(40, "")}
	for name, g := range layouts {
		p := painterIn(t, g)
		testkit.Golden(t, "results-"+name, p.Results(r, 1, 4, "").Frame)
		testkit.Golden(t, "results-"+name+"-note", p.Results(r, 0, 4, application.NoteSearching).Frame)
		none := p.Results(application.Results{Under: "Wikipedia has no article for “zzz”."}, 0, 1, "")
		testkit.Golden(t, "results-"+name+"-none", none.Frame)
		failed := application.Results{Under: "Not searched: Wikipedia could not be reached.", Says: "The tablet may have no connection. What is kept can be read without one.",
			Here: "Here for “sample”", Rows: rows(4, application.MarkNotKept), Failed: true, Again: true}
		again := p.Results(failed, 0, 1, "")
		testkit.Golden(t, "results-"+name+"-failed", again.Frame)
		failed.Again = false
		if n, m := len(again.Spots), len(p.Results(failed, 0, 1, "").Spots); n != m+1 {
			t.Errorf("%s: %d places with a way to ask again, %d without", name, n, m)
		}
	}
}

// FR-063, FR-064, FR-067: a day with events, one with none and the choice of
// days.
func TestTheDaysMatchTheirGoldens(t *testing.T) {
	day := domain.Day{Month: time.December, Day: 22}
	v := application.OnDay{Title: "On 22 December", Today: true, Before: day.Add(-1), After: day.Add(1)}
	for i, c := range []string{"extremes", "astronomy", "history"} {
		v.Events = append(v.Events, application.Happening{Year: fmt.Sprint(1700 + i), Category: c, Article: "Sample subject", Sentence: words})
	}
	m := application.Month{Name: "December", Count: "601 events", Before: time.November, After: time.January}
	for i := range 31 {
		m.Days = append(m.Days, application.DayCell{Day: domain.Day{Month: time.December, Day: i + 1}, Events: "2 events", Today: i == 21})
	}
	for name, g := range layouts {
		p := painterIn(t, g)
		testkit.Golden(t, "day-"+name, p.OnDay(v, "").Frame)
		testkit.Golden(t, "day-"+name+"-none", p.OnDay(application.OnDay{Title: "On 3 January", None: "Nothing is held for this day.", Before: day, After: day}, application.NoteNoWiFi).Frame)
		testkit.Golden(t, "month-"+name, p.Month(m).Frame)
	}
}

func sampleTimeline(only string) application.Timeline {
	v := application.Timeline{Count: "40 moments"}
	for _, c := range domain.Categories {
		v.Lines = append(v.Lines, application.TimeLine{Category: c, On: c.Key == only})
	}
	for i := range 40 {
		at := i % len(v.Lines)
		year := -7000 + i*230
		v.Lines[at].Years = append(v.Lines[at].Years, year)
		v.Rows = append(v.Rows, application.Told{Of: i, Line: at, Year: year, Category: v.Lines[at].Key, Date: "26 Nov 1610", Sort: "discovered", Label: "Sample moment of a long name", By: "Short description of a sample subject"})
	}
	return v
}

// FR-055, FR-056: the timeline's first page, one in the middle and its last
// with a category chosen.
func TestTheTimelineMatchesItsGoldens(t *testing.T) {
	for name, g := range layouts {
		p := painterIn(t, g)
		testkit.Golden(t, "timeline-"+name, p.Timeline(sampleTimeline(""), 1).Frame)
		testkit.Golden(t, "timeline-"+name+"-one", p.Timeline(sampleTimeline("history"), 40/p.MomentRows()).Frame)
	}
}

// FR-057 to FR-061: a moment with its picture, one of the old calendar with
// none and one whose picture is on its way.
func TestAMomentMatchesItsGoldens(t *testing.T) {
	m := application.Moment{Category: "astronomy", Label: "Sample nebula", Date: "26 November 1610", Sort: "discovered", Sentence: words,
		Source: "Wikipedia, article Sample nebula, revision 123456789", Among: "Among the 40 moments held here", Article: "Sample nebula",
		Day: domain.Day{Month: time.November, Day: 26}, WayDay: "On 26 November", Year: 1610, Years: []int{-7000, 100, 1610, 1900},
		Picture: domain.Picture{Name: "a", Link: "a", Licence: "CC0", Width: 960, Height: 720}}
	bare := m
	bare.Picture, bare.WayDay, bare.Calendar = domain.Picture{}, "", application.OldCalendar
	for name, g := range layouts {
		p := painterIn(t, g)
		testkit.Golden(t, "moment-"+name, p.Moment(m, Picture{Image: Fitted(generated(960, 720), p.MomentPicture(m).Size())}, 3, 5, "").Frame)
		testkit.Golden(t, "moment-"+name+"-bare", p.Moment(bare, Picture{}, -1, 1, application.NoteFor(reading.ErrRefused)).Frame)
		testkit.Golden(t, "moment-"+name+"-pending", p.Moment(m, Picture{Pending: true}, 3, -1, "").Frame)
	}
}

// What has no room is told, never drawn over what is beside it unseen.
func TestWordsWithNoRoomAreTold(t *testing.T) {
	for name, g := range layouts {
		p := painterIn(t, g)
		s := p.sheet()
		s.button(image.Rect(0, 0, 100, 100), "A label too long", buttonPx, false, Tap{})
		s.warn("A note too long", image.Point{}, 10, sidePx, 0)
		if len(s.Cut) != 2 {
			t.Errorf("%s: %q are told", name, s.Cut)
		}
		if _, ok := s.finish(0, "").Hit(image.Pt(500, 500)); ok {
			t.Errorf("%s: a tap on nothing answers", name)
		}
		long := application.OnDay{Title: "On 1 January"}
		for range 9 {
			long.Events = append(long.Events, application.Happening{Year: "1900", Article: "A", Sentence: words})
		}
		if d := p.OnDay(long, ""); len(d.Cut) == 0 {
			t.Errorf("%s: events past the foot of the page are not told", name)
		}
	}
}
