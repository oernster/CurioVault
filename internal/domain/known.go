package domain

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"remarkablepro-common/domain/letters"
	"remarkablepro-common/domain/passage"
)

// Event is one dated line of what happened on a day (FR-063): what it is about and the whole
// sentence of its article that states the date. Category is the key of the one it is told under.
type Event struct {
	On       Date
	Category string
	Words    passage.Passage
}

// Moment is one dated line of the timeline (FR-057). Sort is what sort of moment it was, as its
// sentence has it (FR-059).
type Moment struct {
	Event
	Label, Sort string
}

// Days are the events of each day of the year, the earliest first.
type Events map[Day][]Event

// ErrDayless is a day of the year with no event (FR-066).
var ErrDayless = errors.New("no event is held for")

// ErrUnstated is a date its sentence does not state (FR-069).
var ErrUnstated = errors.New("the sentence does not state")

// ByDay are some events by their day.
func ByDay(all []Event) Events {
	out := Events{}
	for _, e := range all {
		on, _ := e.On.OnDay()
		out[on] = append(out[on], e)
	}
	for _, some := range out {
		slices.SortStableFunc(some, func(a, b Event) int { return cmp.Compare(a.On.Year, b.On.Year) })
	}
	return out
}

// Check tells the first day of the year that holds no event (FR-066).
func (e Events) Check() error {
	first := Day{time.January, 1}
	for day := first; ; {
		if len(e[day]) == 0 {
			return fmt.Errorf("%w %s", ErrDayless, day)
		}
		if day = day.Add(1); day == first {
			return nil
		}
	}
}

// Count is how many events there are.
func (e Events) Count() (n int) {
	for _, some := range e {
		n += len(some)
	}
	return n
}

// Beside are the nearest days before and after one that hold an event (FR-067); ok is false when
// no day does.
func (e Events) Beside(day Day) (before, after Day, ok bool) {
	if len(e) == 0 {
		return before, after, false
	}
	held := func(step int) Day {
		at := day.Add(step)
		for len(e[at]) == 0 {
			at = at.Add(step)
		}
		return at
	}
	return held(-1), held(1), true
}

// Unstated tells each of some events whose sentence does not state its date (FR-069).
func Unstated(of []Event) (faults error) {
	for _, e := range of {
		if !e.On.StatedIn(e.Words.Text()) {
			faults = errors.Join(faults, fmt.Errorf("%s: %w %s: %q", e.Words.Article, ErrUnstated, e.On, e.Words.Text()))
		}
	}
	return faults
}

// Subject is a title that can be found by its letters, with its short description where one is
// held.
type Subject struct {
	Topic Topic
	Short string
}

// Subjects are those built in, by title (FR-041).
type Subjects struct {
	All    []Subject
	folded []string
}

// NewSubjects are the subjects of some lists with the short descriptions held by title, then
// others that are in none, each once.
func NewSubjects(of []Subject) Subjects {
	s := Subjects{All: slices.Clone(of)}
	slices.SortStableFunc(s.All, func(a, b Subject) int {
		return cmp.Compare(letters.Fold(a.Topic.Title), letters.Fold(b.Topic.Title))
	})
	for _, one := range s.All {
		s.folded = append(s.folded, letters.Fold(one.Topic.Title))
	}
	return s
}

// With is s with others among them.
func (s Subjects) With(others []Subject) Subjects {
	if len(others) == 0 {
		return s
	}
	return NewSubjects(append(slices.Clone(s.All), others...))
}

// Starting are the subjects with a word that starts with the letters typed, by title (FR-041).
func (s Subjects) Starting(typed string) (out []Subject) {
	places := letters.Find(s.folded, typed)
	slices.Sort(places)
	for _, at := range places {
		out = append(out, s.All[at])
	}
	return out
}

// Titled is the subject of a title; ok is false when it is none of them.
func (s Subjects) Titled(title string) (of Subject, ok bool) {
	fold := letters.Fold(title)
	at, found := slices.BinarySearch(s.folded, fold)
	for ; found && at < len(s.All) && s.folded[at] == fold; at++ {
		if strings.EqualFold(s.All[at].Topic.Title, title) {
			return s.All[at], true
		}
	}
	return of, false
}
