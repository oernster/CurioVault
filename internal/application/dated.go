package application

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"remarkablepro-common/domain/article"
	"remarkablepro-common/domain/dates"

	"curiovault/internal/domain"
)

// Known is what is built into the app beside the lists: the subjects by title, what happened on
// each day and the moments of the timeline in order.
type Known struct {
	Subjects domain.Subjects
	Events   domain.Events
	Moments  []domain.Moment
}

// Pace is the line of time every moment stands on, with more room to a year where they crowd
// (FR-055).
var Pace = dates.Pace{
	{From: -7000, To: 1, Step: 1000, Share: 21},
	{From: 1, To: 1500, Step: 250, Share: 14},
	{From: 1500, To: 1700, Step: 50, Share: 14},
	{From: 1700, To: 1900, Step: 20, Share: 24},
	{From: 1900, To: 2030, Step: 10, Share: 27},
}

// Wording of the pages of what happened.
const (
	DayWay        = "On this day"
	TimelineTitle = "Timeline"
	AnotherTitle  = "Another day"
	TodayLabel    = "Today"
	TapEvent      = "Tap an event to read its article."
	BlackToday    = "Black: today."
	ReadLabel     = "Read the article"
	OldCalendar   = "In the old Julian calendar, as the article gives it."

	EventsCredit  = "Words: Wikipedia, CC BY-SA 4.0. Each date is in the article and in Wikidata, CC0."
	MomentCredit  = "Words: Wikipedia, CC BY-SA 4.0. The date is in the article and in Wikidata, CC0."
	PictureCredit = " Picture: its article."

	onDay      = "On %s"
	moments    = "%d moments"
	events     = "%d events"
	oneEvent   = "1 event"
	span       = "%s, %s to %s"
	yearOf     = "%d: %s"
	nothingOn  = "Nothing is held for this day."
	julian     = "Julian calendar"
	revisionOf = "Wikipedia, article %s, revision %d"
	among      = "Among the %d moments held here"
)

// Way is a button of the front page: its name over a line of what is behind it.
type Way struct{ Label, Under string }

// ways are the front page's two (FR-054, FR-062), for the day now is.
func (k Known) ways(now time.Time) (out []Way) {
	var today []string
	for _, e := range k.Events[domain.DayOf(now)] {
		today = append(today, fmt.Sprintf(yearOf, e.On.Year, e.Words.Article))
	}
	out = append(out, Way{DayWay, strings.Join(today, "; ")})
	if n := len(k.Moments); n > 0 {
		from, to := k.Moments[0].On.Year, k.Moments[n-1].On.Year
		out = append(out, Way{TimelineTitle, fmt.Sprintf(span, fmt.Sprintf(moments, n), domain.YearName(from), domain.YearName(to))})
	}
	return out
}

// Happening is an event of a day, worded: Article is what a tap on it opens.
type Happening struct {
	Year, Category, Article, Sentence string
}

// OnDay is what happened on a day, worded (FR-063). None is what it says when nothing is held;
// Before and After are the days its buttons lead to, the nearest that hold something (FR-067).
type OnDay struct {
	Title, None   string
	Today         bool
	Events        []Happening
	Before, After domain.Day
}

// OnDay words a day's page.
func (c Composer) OnDay(day domain.Day, now time.Time) OnDay {
	v := OnDay{Title: fmt.Sprintf(onDay, day), Today: day == domain.DayOf(now)}
	for _, e := range c.Known.Events[day] {
		v.Events = append(v.Events, Happening{
			Year: domain.YearName(e.On.Year), Category: e.Category, Article: e.Words.Article, Sentence: e.Words.Text(),
		})
	}
	if len(v.Events) == 0 {
		v.None = nothingOn
	}
	v.Before, v.After, _ = c.Known.Events.Beside(day)
	return v
}

// DayCell is a day of a month's page.
type DayCell struct {
	domain.Day
	Events string
	Today  bool
}

// Month is a month's page of days, worded (FR-064).
type Month struct {
	Name, Count   string
	Before, After time.Month
	Days          []DayCell
}

// Month words the page of a month.
func (c Composer) Month(m time.Month, now time.Time) Month {
	v := Month{Name: m.String(), Count: fmt.Sprintf(events, c.Known.Events.Count()), Before: domain.AddMonths(m, -1), After: domain.AddMonths(m, 1)}
	for d := range domain.Days(m) {
		cell := DayCell{Day: domain.Day{Month: m, Day: d + 1}}
		cell.Today = cell.Day == domain.DayOf(now)
		if cell.Events = oneEvent; len(c.Known.Events[cell.Day]) != 1 {
			cell.Events = fmt.Sprintf(events, len(c.Known.Events[cell.Day]))
		}
		v.Days = append(v.Days, cell)
	}
	return v
}

// TimeLine is a category's line of time: the years of its moments (FR-055).
type TimeLine struct {
	domain.Category
	Years []int
	On    bool
}

// Told is a moment as the timeline lists it: Of is its place among all of them, Line that of its
// category.
type Told struct {
	Of, Line, Year                  int
	Category, Date, Sort, Label, By string
}

// Timeline is the page of moments, worded: Rows are those of the category chosen, else all.
type Timeline struct {
	Count string
	Lines []TimeLine
	Rows  []Told
}

// Timeline words the timeline; the category of the key only is listed, unless it is empty (FR-056).
func (c Composer) Timeline(only string) Timeline {
	v := Timeline{Count: fmt.Sprintf(moments, len(c.Known.Moments))}
	for _, cat := range domain.Categories {
		v.Lines = append(v.Lines, TimeLine{Category: cat, On: cat.Key == only})
	}
	for i, m := range c.Known.Moments {
		line := slices.IndexFunc(domain.Categories, func(cat domain.Category) bool { return cat.Key == m.Category })
		v.Lines[line].Years = append(v.Lines[line].Years, m.On.Year)
		if only != "" && m.Category != only {
			continue
		}
		t := Told{Of: i, Line: line, Year: m.On.Year, Category: m.Category, Date: m.On.Short(), Sort: m.Sort, Label: m.Label, By: julian}
		if !m.On.Julian {
			s, _ := c.Known.Subjects.Titled(m.Words.Article)
			t.By = article.Drawable(s.Short, c.Has)
		}
		v.Rows = append(v.Rows, t)
	}
	return v
}

// Moment is one moment's page, worded (FR-057). Day is the page of what happened that day, where
// WayDay names one (FR-060); Picture is its article's when that is kept with its picture (FR-061).
type Moment struct {
	Category, Label, Date, Sort string
	Calendar, Sentence, Source  string
	Among, WayDay, Article      string
	Day                         domain.Day
	Year                        int
	Years                       []int
	Picture                     domain.Picture
}

// Moment words the moment in place at.
func (c Composer) Moment(at int, pictures Pictures) Moment {
	m := c.Known.Moments[at]
	v := Moment{
		Category: m.Category, Label: m.Label, Date: m.On.String(), Sort: m.Sort, Sentence: m.Words.Text(),
		Source: fmt.Sprintf(revisionOf, m.Words.Article, m.Words.Revision), Among: fmt.Sprintf(among, len(c.Known.Moments)),
		Article: m.Words.Article, Year: m.On.Year,
	}
	if m.On.Julian {
		v.Calendar = OldCalendar
	}
	if day, ok := m.On.OnDay(); ok {
		v.Day, v.WayDay = day, fmt.Sprintf(onDay, day)
	}
	for _, other := range c.Known.Moments {
		v.Years = append(v.Years, other.On.Year)
	}
	if !c.Library.Has(v.Article) {
		return v
	}
	if a, err := c.Library.Load(v.Article); err != nil {
		c.Log.Printf("the picture of %q: %v", v.Article, err)
	} else if a.Main.Usable() && pictures.Has(a.Main.Link) {
		v.Picture = a.Main
	}
	return v
}
