package theme

import (
	"testing"

	shared "remarkablepro-common/ui/theme"

	"curiovault/internal/domain"
)

// FR-003: every category has the colour set for it, one of its own.
func TestEveryCategoryHasItsColour(t *testing.T) {
	t.Parallel()
	want := map[string]any{"instruments": shared.Orange, "astronomy": shared.Blue, "archaeology": shared.Yellow,
		"geography": shared.Green, "microscopy": shared.Purple, "inventions": shared.Cyan, "history": shared.Black, "extremes": shared.Red}
	if len(categories) != len(domain.Categories) {
		t.Errorf("%d colours for %d categories", len(categories), len(domain.Categories))
	}
	for _, c := range domain.Categories {
		ground, ink := Category(c.Key)
		if ground != want[c.Key] {
			t.Errorf("%s is %v", c.Name, ground)
		}
		if ink != shared.On(ground) {
			t.Errorf("%s is signed in %v", c.Name, ink)
		}
	}
	if ground, ink := Category("other"); ground != White || ink != Black {
		t.Error("a category not known has a colour")
	}
}
