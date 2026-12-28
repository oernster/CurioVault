package domain

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Date is when something happened, as finely as its source tells it (FR-058): Month
// and Day are 0 where it does not. About is a year known only nearly, Julian a day of
// the old calendar.
type Date struct {
	Year          int
	Month         time.Month
	Day           int
	About, Julian bool
}

// shortMonth is how many letters a month's short name has.
const shortMonth = 3

// eraEnds is the year before which a year's era is written.
const eraEnds = 1000

// YearName is a year in words: "7000 BC", "AD 80", "1610".
func YearName(year int) string {
	switch {
	case year < 0:
		return strconv.Itoa(-year) + " BC"
	case year < eraEnds:
		return "AD " + strconv.Itoa(year)
	}
	return strconv.Itoa(year)
}

// String is the date in full: "7 January 1610", "about 1200".
func (d Date) String() string {
	if d.About {
		return "about " + YearName(d.Year)
	}
	return d.written(d.Month.String(), YearName(d.Year))
}

// Short is the date with its month cut short: "7 Jan 1610", "c. 1200". A year beside a day
// needs no era.
func (d Date) Short() string {
	year := YearName(d.Year)
	if d.About {
		return "c. " + year
	}
	if d.Day > 0 && d.Year > 0 {
		year = strconv.Itoa(d.Year)
	}
	return d.written(d.Month.String()[:shortMonth], year)
}

func (d Date) written(month, year string) string {
	switch {
	case d.Day > 0:
		return fmt.Sprintf("%d %s %s", d.Day, month, year)
	case d.Month > 0:
		return month + " " + year
	}
	return year
}

// OnDay is the day of the year it was, if its source tells one in today's calendar
// (FR-060).
func (d Date) OnDay() (on Day, ok bool) {
	return Day{d.Month, d.Day}, d.Day > 0 && !d.Julian
}

// The ways a sentence writes a day; %[1]s is the month, %[2]d the day and %[3]d the year.
const dayForm = `\b(?:%[1]s %[2]d(?:st|nd|rd|th)?,? %[3]d|%[2]d(?:st|nd|rd|th)?(?: of)? %[1]s,? %[3]d)\b`

// StatedIn reports whether a sentence states the date as finely as it is told (FR-058,
// FR-069).
func (d Date) StatedIn(sentence string) bool {
	year := max(d.Year, -d.Year)
	states := func(form string) bool { return regexp.MustCompile(form).MatchString(sentence) }
	switch {
	case d.Day > 0:
		return states(fmt.Sprintf(dayForm, d.Month, d.Day, year))
	}
	return states(fmt.Sprintf(`(?:^|[^0-9])%d(?:[^0-9]|$)`, year)) && (d.Month == 0 || strings.Contains(sentence, d.Month.String()))
}

// Day is a day of any year.
type Day struct {
	Month time.Month
	Day   int
}

// leap is a year that has every day there is.
const leap = 2000

// DayOf is the day now is.
func DayOf(now time.Time) Day { return Day{now.Month(), now.Day()} }

// Days is how many days a month has at most.
func Days(m time.Month) int { return time.Date(leap, m+1, 0, 0, 0, 0, 0, time.UTC).Day() }

// Add is the day n days after d; below 0 before it. The year's end leads to its start
// (FR-064).
func (d Day) Add(n int) Day {
	return DayOf(time.Date(leap, d.Month, d.Day, 0, 0, 0, 0, time.UTC).AddDate(0, 0, n))
}

// AddMonths is the month n months after m; below 0 before it.
func AddMonths(m time.Month, n int) time.Month {
	return time.Date(leap, m+time.Month(n), 1, 0, 0, 0, 0, time.UTC).Month()
}

// String is the day in full, "22 December"; Short with its month cut short.
func (d Day) String() string { return fmt.Sprintf("%d %s", d.Day, d.Month) }

// Short is the day with its month cut short: "22 Dec".
func (d Day) Short() string { return fmt.Sprintf("%d %s", d.Day, d.Month.String()[:shortMonth]) }
