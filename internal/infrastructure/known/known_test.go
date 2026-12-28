package known

import (
	"testing"
	"time"

	"curiovault/internal/application"
	"curiovault/internal/domain"
	"curiovault/internal/infrastructure/topics"
)

func load(t *testing.T) (application.Known, domain.Lists) {
	t.Helper()
	lists, err := topics.Lists()
	if err != nil {
		t.Fatal(err)
	}
	all, err := Load(lists)
	if err != nil {
		t.Fatal(err)
	}
	return all, lists
}

// FR-041, FR-054, FR-066: every subject can be found, all but one with a short description; every
// day of the year holds an event.
func TestWhatIsBuiltInIsWhole(t *testing.T) {
	t.Parallel()
	all, lists := load(t)
	const without = 1 // Wikipedia itself has no short description of the spectrohelioscope
	n, bare := 0, 0
	for _, some := range lists {
		n += len(some)
	}
	for _, s := range all.Subjects.All {
		if s.Short == "" {
			bare++
		}
	}
	if len(all.Subjects.All) != n || bare != without {
		t.Errorf("%d subjects of %d, %d with no short description", len(all.Subjects.All), n, bare)
	}
	if err := all.Events.Check(); err != nil {
		t.Error(err)
	}
}

// FR-055, FR-058, FR-059, FR-069: each date stands in its own sentence; the moments are in order
// on the line of time, each of a subject under one of the categories, with its sort named.
func TestEveryDateIsInItsSentence(t *testing.T) {
	t.Parallel()
	all, _ := load(t)
	words, err := Passages()
	if err != nil {
		t.Error(err)
	}
	if n := all.Events.Count() + len(all.Moments); len(words) != n {
		t.Errorf("%d sentences are checked, %d are built in", len(words), n)
	}
	keys := map[string]bool{}
	for _, c := range domain.Categories {
		keys[c.Key] = true
	}
	first, last := application.Pace[0].From, application.Pace[len(application.Pace)-1].To
	before, julian := first, 0
	for _, m := range all.Moments {
		if m.On.Year < before || m.On.Year > last {
			t.Errorf("%s is out of its place in %d", m.Label, m.On.Year)
		}
		before = m.On.Year
		if _, ok := all.Subjects.Titled(m.Words.Article); !ok || !keys[m.Category] || m.Sort == "" {
			t.Errorf("%s: %+v", m.Label, m)
		}
		if m.On.Julian {
			julian++
		}
	}
	for day, some := range all.Events {
		for _, e := range some {
			if !keys[e.Category] || e.Words.Article == "" || e.Words.Revision == 0 || e.On.Year < 1583 {
				t.Errorf("%v: %+v", day, e)
			}
		}
	}
	if julian == 0 {
		t.Error("no day of the old calendar is told as one")
	}
}

// FR-062: 22 December names 1964 and the Lockheed SR-71 Blackbird first.
func TestADayOfTheYear(t *testing.T) {
	t.Parallel()
	all, _ := load(t)
	first := all.Events[domain.Day{Month: time.December, Day: 22}][0]
	if first.On.Year != 1964 || first.Words.Article != "Lockheed SR-71 Blackbird" {
		t.Errorf("22 December starts with %+v", first)
	}
}
