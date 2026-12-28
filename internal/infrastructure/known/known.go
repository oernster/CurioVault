// Package known holds what is built into the app beside the lists of topics (REQUIREMENTS.md 3.4):
// a short description of each, what happened on each day of the year and the moments of the
// timeline. Every sentence is Wikipedia's own, at the revision kept with it; every date is also
// Wikidata's, by the item and the property kept with it. cmd/checkdates holds each to its revision.
package known

import (
	"embed"
	"errors"
	"time"

	"remarkablepro-common/domain/passage"
	"remarkablepro-common/infrastructure/packing"

	"curiovault/internal/application"
	"curiovault/internal/domain"
)

//go:embed *.json
var files embed.FS

// The files built in.
const (
	eventsFile  = "on-this-day.json"
	momentsFile = "timeline.json"
	shortsFile  = "shorts.json"
)

// ErrData is built-in data that cannot be read, which is a build defect.
var ErrData = errors.New("known: the data built in")

// The ways a moment's file says how finely its date is known and in which calendar.
const (
	aboutWhen = "century"
	oldStyle  = "Julian"
	dayForm   = "01-02"
	leapYear  = 2000 // time.Parse takes 29 February only in one
)

// line is what every dated line has.
type line struct {
	Category, Article, Sentence string
	Revision                    int64
	Item, Property              string
	Year                        int
}

func (l line) event(on domain.Date) domain.Event {
	return domain.Event{On: on, Category: l.Category, Words: passage.Passage{Article: l.Article, Revision: l.Revision, Sentences: []string{l.Sentence}}}
}

type eventLine struct {
	line
	Day string
}

type momentLine struct {
	line
	Label, Sort         string
	Month               time.Month
	Day                 int
	Precision, Calendar string
}

// Events are what happened on each day, in the order of the year.
func Events() ([]domain.Event, error) {
	var lines []eventLine
	if err := packing.List(files, eventsFile, &lines, ErrData); err != nil {
		return nil, err
	}
	out := make([]domain.Event, len(lines))
	for i, l := range lines {
		day, err := time.Parse("2006-"+dayForm, time.Date(leapYear, 1, 1, 0, 0, 0, 0, time.UTC).Format("2006-")+l.Day)
		if err != nil {
			return nil, errors.Join(ErrData, err)
		}
		out[i] = l.event(domain.Date{Year: l.Year, Month: day.Month(), Day: day.Day()})
	}
	return out, nil
}

// Moments are those of the timeline, the earliest first.
func Moments() ([]domain.Moment, error) {
	var lines []momentLine
	if err := packing.List(files, momentsFile, &lines, ErrData); err != nil {
		return nil, err
	}
	out := make([]domain.Moment, len(lines))
	for i, l := range lines {
		on := domain.Date{Year: l.Year, Month: l.Month, Day: l.Day, About: l.Precision == aboutWhen, Julian: l.Calendar == oldStyle}
		out[i] = domain.Moment{Event: l.event(on), Label: l.Label, Sort: l.Sort}
	}
	return out, nil
}

// Load is all of it, with the subjects of some lists.
func Load(lists domain.Lists) (application.Known, error) {
	shorts := map[string]string{}
	events, eventsErr := Events()
	moments, momentsErr := Moments()
	if err := errors.Join(packing.List(files, shortsFile, &shorts, ErrData), eventsErr, momentsErr); err != nil {
		return application.Known{}, err
	}
	var subjects []domain.Subject
	for _, c := range domain.Categories {
		for _, t := range lists[c.Key] {
			subjects = append(subjects, domain.Subject{Topic: t, Short: shorts[t.Title]})
		}
	}
	return application.Known{Subjects: domain.NewSubjects(subjects), Events: domain.ByDay(events), Moments: moments}, nil
}

// Passages are every sentence built in, by the date and the article it is of, for the command that
// checks them.
func Passages() (map[string]passage.Passage, error) {
	events, err := Events()
	if err != nil {
		return nil, err
	}
	moments, err := Moments()
	if err != nil {
		return nil, err
	}
	out := map[string]passage.Passage{}
	add := func(what string, e domain.Event) {
		out[what+e.On.String()+" "+e.Words.Article+" "+e.Category] = e.Words
	}
	for _, e := range events {
		add("event ", e)
	}
	for _, m := range moments {
		add("moment "+m.Label+" ", m.Event)
	}
	return out, domain.Unstated(append(events, eventsOf(moments)...))
}

func eventsOf(of []domain.Moment) (out []domain.Event) {
	for _, m := range of {
		out = append(out, m.Event)
	}
	return out
}
