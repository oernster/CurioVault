package domain

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/domain/passage"
)

func on(year int, month time.Month, day int) Date { return Date{Year: year, Month: month, Day: day} }

// FR-058: a date is written only as finely as it is known.
func TestADateIsWrittenAsFinelyAsItIsKnown(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		of          Date
		full, short string
	}{
		{on(1610, time.January, 7), "7 January 1610", "7 Jan 1610"},
		{on(537, time.December, 27), "27 December AD 537", "27 Dec 537"},
		{on(1610, time.March, 0), "March 1610", "Mar 1610"},
		{on(1610, 0, 0), "1610", "1610"},
		{on(-7000, 0, 0), "7000 BC", "7000 BC"},
		{on(80, 0, 0), "AD 80", "AD 80"},
		{Date{Year: -2500, About: true}, "about 2500 BC", "c. 2500 BC"},
	} {
		if got := c.of.String(); got != c.full {
			t.Errorf("in full %q, want %q", got, c.full)
		}
		if got := c.of.Short(); got != c.short {
			t.Errorf("in short %q, want %q", got, c.short)
		}
	}
}

// FR-060: only a day of today's calendar leads to a day of the year.
func TestADayOfTheOldCalendarLeadsToNone(t *testing.T) {
	t.Parallel()
	if day, ok := on(1610, time.January, 7).OnDay(); !ok || day != (Day{time.January, 7}) {
		t.Errorf("it is on %v, %v", day, ok)
	}
	for _, d := range []Date{{Year: 537, Month: time.December, Day: 27, Julian: true}, on(1610, time.January, 0)} {
		if day, ok := d.OnDay(); ok {
			t.Errorf("%v leads to %v", d, day)
		}
	}
}

// FR-069: a sentence states a date when it has the day, the month and the year together, else
// the month and the year, else the year.
func TestASentenceStatesItsDate(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		of     Date
		says   string
		states bool
	}{
		{on(1801, time.January, 1), "He found it on 1 January 1801.", true},
		{on(1801, time.January, 1), "He found it on January 1st, 1801, at night.", true},
		{on(1801, time.January, 1), "He found it on the 1st of January 1801.", true},
		{on(1801, time.January, 1), "He found it on 11 January 1801.", false},
		{on(1801, time.January, 1), "He found it on 1 January 1802.", false},
		{on(1801, time.January, 0), "In January of the year 1801.", true},
		{on(1801, time.January, 0), "In March 1801.", false},
		{on(-776, 0, 0), "They are dated to 776 BC.", true},
		{on(1610, 0, 0), "In 16100 ways.", false},
		{Date{Year: -2500, About: true}, "Built c. 2500 BCE.", true},
	} {
		if got := c.of.StatedIn(c.says); got != c.states {
			t.Errorf("%q states %v: %v", c.says, c.of, got)
		}
	}
	good := Event{On: on(1610, 0, 0), Words: passage.Passage{Article: "Good", Sentences: []string{"In 1610."}}}
	bad := Event{On: on(1611, 0, 0), Words: passage.Passage{Article: "Bad", Sentences: []string{"In 1610."}}}
	if err := Unstated([]Event{good}); err != nil {
		t.Error(err)
	}
	if err := Unstated([]Event{good, bad}); !errors.Is(err, ErrUnstated) || !strings.HasPrefix(err.Error(), "Bad:") {
		t.Errorf("the changed line is told as %v", err)
	}
}

// FR-064: the days go round the year, 29 February among them.
func TestTheDaysGoRound(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		from Day
		by   int
		want string
	}{
		{Day{time.February, 28}, 1, "29 February"}, {Day{time.December, 31}, 1, "1 January"},
		{Day{time.January, 1}, -1, "31 December"}, {Day{time.March, 1}, -1, "29 February"},
	} {
		if got := c.from.Add(c.by).String(); got != c.want {
			t.Errorf("%v by %d is %s, want %s", c.from, c.by, got, c.want)
		}
	}
	if got := DayOf(time.Date(2026, time.December, 22, 9, 0, 0, 0, time.UTC)).Short(); got != "22 Dec" {
		t.Errorf("the day is %q", got)
	}
	if Days(time.February) != 29 || Days(time.December) != 31 || Days(time.April) != 30 {
		t.Error("a month has the wrong days")
	}
	if AddMonths(time.December, 1) != time.January || AddMonths(time.January, -1) != time.December {
		t.Error("the months do not go round")
	}
}

// whole is a year with an event on every day.
func whole() Events {
	var all []Event
	for day := (Day{time.January, 1}); ; {
		all = append(all, Event{On: on(1900, day.Month, day.Day)}, Event{On: on(1800, day.Month, day.Day)})
		if day = day.Add(1); day == (Day{time.January, 1}) {
			return ByDay(all)
		}
	}
}

// FR-063, FR-066, FR-067: a day's events stand by year; a day with none is told, with the nearest
// days that have some.
func TestADayWithNothingIsTold(t *testing.T) {
	t.Parallel()
	year := whole()
	if err := year.Check(); err != nil || year.Count() != 732 {
		t.Errorf("%d events, %v", year.Count(), err)
	}
	if first := year[Day{time.May, 4}][0]; first.On.Year != 1800 {
		t.Errorf("the first of a day is of %d", first.On.Year)
	}
	delete(year, Day{time.December, 8})
	delete(year, Day{time.December, 9})
	if err := year.Check(); !errors.Is(err, ErrDayless) || !strings.HasSuffix(err.Error(), "8 December") {
		t.Errorf("told %v", err)
	}
	before, after, ok := year.Beside(Day{time.December, 8})
	if !ok || before != (Day{time.December, 7}) || after != (Day{time.December, 10}) {
		t.Errorf("beside it are %v and %v, %v", before, after, ok)
	}
	if _, _, ok := (Events{}).Beside(Day{time.December, 8}); ok {
		t.Error("days are found in none")
	}
}

// FR-041: subjects are found by the start of any word, A to Z, whatever the marks on their
// letters; others can join them.
func TestSubjectsAreFoundByTheirWords(t *testing.T) {
	t.Parallel()
	titled := func(titles ...string) (out []Subject) {
		for _, title := range titles {
			out = append(out, Subject{Topic: Topic{Title: title}})
		}
		return out
	}
	all := NewSubjects(titled("Small Magellanic Cloud", "Magna Carta", "Galápagos Islands", "Cavity magnetron"))
	names := func(of []Subject) (out []string) {
		for _, s := range of {
			out = append(out, s.Topic.Title)
		}
		return out
	}
	if got, want := names(all.Starting("mag")), []string{"Cavity magnetron", "Magna Carta", "Small Magellanic Cloud"}; !slices.Equal(got, want) {
		t.Errorf("mag finds %q, want %q", got, want)
	}
	if got := names(all.Starting("GALA")); !slices.Equal(got, []string{"Galápagos Islands"}) {
		t.Errorf("gala finds %q", got)
	}
	more := all.With(titled("Magnet"))
	if len(more.Starting("mag")) != 4 || len(all.Starting("mag")) != 3 || len(all.With(nil).All) != 4 {
		t.Error("others did not join them alone")
	}
	if s, ok := all.Titled("Magna Carta"); !ok || s.Topic.Title != "Magna Carta" {
		t.Errorf("the title is of %+v", s)
	}
	for _, none := range []string{"Magna", "Galapagos Islands", ""} {
		if s, ok := all.Titled(none); ok {
			t.Errorf("%q is taken for %+v", none, s)
		}
	}
}
