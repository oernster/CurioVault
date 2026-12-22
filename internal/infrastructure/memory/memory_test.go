package memory

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"curiovault/internal/application"
	"curiovault/internal/domain"
)

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestTheStateIsKeptWhole(t *testing.T) {
	t.Parallel()
	s := NewState(filepath.Join(t.TempDir(), "made", "state.json"))
	if st, err := s.Read(); err != nil || st.Present.Shown() {
		t.Fatalf("with no file: %+v, %v", st, err)
	}
	topics := []domain.Topic{{Title: "Vega", Category: "astronomy"}}
	decks := domain.Decks{"astronomy": {Order: []string{"Vega", "Sirius"}, Seen: []string{"Vega"}}}
	want := application.State{
		Present: domain.Edition{Number: 14, Date: "2026-12-22", Topics: topics},
		Next:    domain.Prepared{Edition: domain.Edition{Number: 15, Topics: topics}, Chosen: []string{"astronomy"}, Decks: decks},
		Decks:   decks, History: []string{"Vega"}, Bookmarks: []string{"Sirius"},
	}
	if err := s.Write(want); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Read(); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("read back %+v, %v", got, err)
	}
}

// A state that cannot be read is said and moved aside, never written over.
func TestAStateThatCannotBeReadIsMovedAside(t *testing.T) {
	t.Parallel()
	for name, text := range map[string]string{"damaged": "{", "another format": `{"Format": 99}`} {
		path := filepath.Join(t.TempDir(), "state.json")
		write(t, path, text)
		s := NewState(path)
		_, err := s.Read()
		if err == nil || name == "another format" && !errors.Is(err, ErrFormat) {
			t.Errorf("%s: %v", name, err)
		}
		if err := s.Write(application.State{}); err != nil {
			t.Fatal(err)
		}
		if aside, err := os.ReadFile(path + asideExt); err != nil || string(aside) != text {
			t.Errorf("%s: set aside %q, %v", name, aside, err)
		}
	}
}

// The settings keep what else the file holds; a damaged file is said and not
// written over.
func TestTheCategoriesTurnedOff(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "settings.json")
	s := NewSettings(path)
	if off, err := s.CategoriesOff(); err != nil || off != nil {
		t.Errorf("with no file: %q, %v", off, err)
	}
	write(t, path, `{"mine": 1}`)
	if err := s.SaveCategoriesOff([]string{"Astronomy"}); err != nil {
		t.Fatal(err)
	}
	if off, err := s.CategoriesOff(); err != nil || !slices.Equal(off, []string{"Astronomy"}) {
		t.Errorf("read back %q, %v", off, err)
	}
	if err := s.SaveCategoriesOff(nil); err != nil {
		t.Fatal(err)
	}
	if raw, err := os.ReadFile(path); err != nil || !strings.Contains(string(raw), "mine") || !strings.Contains(string(raw), "[]") {
		t.Errorf("the file holds %s, %v", raw, err)
	}
	write(t, path, "{")
	if _, err := s.CategoriesOff(); err == nil {
		t.Error("a damaged file was read")
	}
	if err := s.SaveCategoriesOff(nil); err == nil {
		t.Error("a damaged file was written over")
	}
	if _, err := NewSettings(t.TempDir()).CategoriesOff(); err == nil {
		t.Error("a folder was read as settings")
	}
}
