package application

import (
	"slices"
	"testing"
	"time"

	"remarkablepro-common/domain/passage"

	"curiovault/internal/domain"
)

func event(year int, month time.Month, day int, category, article string) domain.Event {
	return domain.Event{On: domain.Date{Year: year, Month: month, Day: day}, Category: category,
		Words: passage.Passage{Article: article, Revision: 7, Sentences: []string{"Sentence of " + article + "."}}}
}

var day22 = time.Date(2026, time.December, 22, 9, 0, 0, 0, time.UTC)

// dated is a composer that knows three events on two days and three moments.
func dated(lib *shelf) Composer {
	k := knowing("Knossos", "Orion Nebula", "Great Fire")
	k.Events = domain.ByDay([]domain.Event{
		event(2006, time.December, 22, "astronomy", "STS-116"), event(1964, time.December, 22, "inventions", "Blackbird"),
		event(1900, time.December, 25, "history", "Other"),
	})
	fire := event(1666, time.September, 2, "history", "Great Fire")
	fire.On.Julian = true
	k.Moments = []domain.Moment{
		{Event: event(-7000, 0, 0, "archaeology", "Knossos"), Label: "Knossos", Sort: "settled"},
		{Event: event(1610, time.November, 26, "astronomy", "Orion Nebula"), Label: "Orion Nebula", Sort: "discovered"},
		{Event: fire, Label: "Fire", Sort: "burned"},
	}
	return Composer{Library: lib, Has: func(rune) bool { return true }, Log: &logLines{}, Known: k}
}

// FR-054, FR-062: the front page names today's events by year and counts the moments.
func TestTheFrontPageLeadsToWhatHappened(t *testing.T) {
	t.Parallel()
	c := dated(newShelf())
	want := []Way{{DayWay, "1964: Blackbird; 2006: STS-116"}, {TimelineTitle, "3 moments, 7000 BC to 1666"}}
	if got := c.Front(domain.Edition{}, nil, day22).Ways; !slices.Equal(got, want) {
		t.Errorf("the ways are %q, want %q", got, want)
	}
	if got := (Known{}).ways(day22); len(got) != 1 {
		t.Errorf("with no moment the ways are %q", got)
	}
}

// FR-063, FR-064, FR-067: a day's events with the days that hold some on both sides; a day with
// none says so.
func TestADaysPage(t *testing.T) {
	t.Parallel()
	c := dated(newShelf())
	v := c.OnDay(domain.DayOf(day22), day22)
	if v.Title != "On 22 December" || !v.Today || v.None != "" || len(v.Events) != 2 {
		t.Fatalf("the page is %+v", v)
	}
	if v.Events[0] != (Happening{"1964", "inventions", "Blackbird", "Sentence of Blackbird."}) {
		t.Errorf("the first event is %+v", v.Events[0])
	}
	if v.Before.Day != 25 || v.After.Day != 25 {
		t.Errorf("beside it are %v and %v", v.Before, v.After)
	}
	if v = c.OnDay(domain.Day{Month: time.December, Day: 23}, day22); v.None != "Nothing is held for this day." || v.Today || v.Before.Day != 22 || v.After.Day != 25 {
		t.Errorf("a day with nothing is %+v", v)
	}
}

// FR-064: a month's page has all its days with how many events each holds.
func TestAMonthsPage(t *testing.T) {
	t.Parallel()
	v := dated(newShelf()).Month(time.December, day22)
	if v.Name != "December" || v.Count != "3 events" || v.Before != time.November || v.After != time.January || len(v.Days) != 31 {
		t.Fatalf("the page is %+v", v)
	}
	for day, want := range map[int]string{1: "0 events", 22: "2 events", 25: "1 event"} {
		if cell := v.Days[day-1]; cell.Events != want || cell.Today != (day == 22) || cell.Day.Day != day {
			t.Errorf("day %d is %+v, want %q", day, cell, want)
		}
	}
}

// FR-055, FR-056, FR-060: every category has its line; the moments of one chosen are listed alone.
func TestTheTimeline(t *testing.T) {
	t.Parallel()
	c := dated(newShelf())
	v := c.Timeline("")
	if v.Count != "3 moments" || len(v.Lines) != len(domain.Categories) || len(v.Rows) != 3 {
		t.Fatalf("the page is %+v", v)
	}
	if want := (Told{Of: 1, Line: 1, Year: 1610, Category: "astronomy", Date: "26 Nov 1610", Sort: "discovered", Label: "Orion Nebula", By: "Short of Orion Nebula"}); v.Rows[1] != want {
		t.Errorf("a moment is %+v, want %+v", v.Rows[1], want)
	}
	if v.Rows[2].By != "Julian calendar" {
		t.Errorf("a day of the old calendar is %+v", v.Rows[2])
	}
	v = c.Timeline("history")
	if len(v.Rows) != 1 || v.Rows[0].Of != 2 {
		t.Errorf("history alone lists %+v", v.Rows)
	}
	for _, l := range v.Lines {
		if l.On != (l.Key == "history") || (l.Key == "astronomy") != (len(l.Years) == 1 && l.Years[0] == 1610) {
			t.Errorf("a line is %+v", l)
		}
	}
}

// FR-057, FR-060, FR-061: a moment tells its date, its sentence and where it is from; its picture
// only when that is kept; the way to its day only for a day of today's calendar.
func TestAMomentsPage(t *testing.T) {
	t.Parallel()
	lib, pictures := newShelf(sample(domain.Topic{Title: "Orion Nebula"})), newAlbum()
	c := dated(lib)
	v := c.Moment(1, pictures)
	if v.Date != "26 November 1610" || v.WayDay != "On 26 November" || v.Day.Day != 26 || v.Calendar != "" || v.Picture.Usable() {
		t.Errorf("the moment is %+v", v)
	}
	if v.Source != "Wikipedia, article Orion Nebula, revision 7" || v.Among != "Among the 3 moments held here" || !slices.Equal(v.Years, []int{-7000, 1610, 1666}) {
		t.Errorf("it is from %q, %q, %v", v.Source, v.Among, v.Years)
	}
	pictures.held[lib.held["Orion Nebula"].Main.Link] = true
	if v = c.Moment(1, pictures); !v.Picture.Usable() {
		t.Error("the picture kept is not shown")
	}
	if v = c.Moment(2, pictures); v.WayDay != "" || v.Calendar != OldCalendar || v.Picture.Usable() {
		t.Errorf("a day of the old calendar is %+v", v)
	}
}

// broken has every article and can read none.
type broken struct{ *shelf }

func (broken) Has(string) bool { return true }

// An article that cannot be read leaves its moment in words alone, with a line in the log.
func TestAMomentWithoutItsArticle(t *testing.T) {
	t.Parallel()
	log := &logLines{}
	c := dated(newShelf())
	c.Library, c.Log = broken{newShelf()}, log
	if v := c.Moment(1, newAlbum()); v.Picture.Usable() || v.Sentence == "" {
		t.Errorf("the moment is %+v", v)
	}
	log.want(t, "Orion Nebula")
}
