package topics

import (
	"slices"
	"testing"

	"curiovault/internal/domain"
)

// leastTopics is how many topics each list holds at least (REQUIREMENTS.md
// 3.4).
const leastTopics = 80

// Every category has a list long enough; no topic is in the lists twice.
func TestTheListsAreLongAndHoldNoTopicTwice(t *testing.T) {
	t.Parallel()
	lists, err := Lists()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]string{}
	for _, c := range domain.Categories {
		if n := len(lists[c.Key]); n < leastTopics {
			t.Errorf("%s has %d topics, want at least %d", c.Name, n, leastTopics)
		}
		for _, topic := range lists[c.Key] {
			if in, twice := seen[topic.Title]; twice {
				t.Errorf("%q is in %s and %s", topic.Title, in, c.Key)
			}
			seen[topic.Title] = c.Key
		}
	}
}

func TestALineMayNameAPicture(t *testing.T) {
	t.Parallel()
	got := read("astronomy", "Vega\n\n  Sirius | Sirius A and B.jpg\r\n")
	want := []domain.Topic{{Title: "Vega", Category: "astronomy"}, {Title: "Sirius", Category: "astronomy", Picture: "Sirius A and B.jpg"}}
	if !slices.Equal(got, want) {
		t.Errorf("read %+v", got)
	}
}
