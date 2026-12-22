// Package memory keeps what the tablet remembers: the state (editions, decks,
// history and bookmarks) in one file of the app's own and the categories
// turned off under one key of the settings file, the rest of which is kept
// as written.
package memory

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"remarkablepro-common/infrastructure/jsonkey"
	"remarkablepro-common/infrastructure/statefile"

	"curiovault/internal/application"
)

const (
	// format versions the state file.
	format = 1
	// CategoriesOffKey is the settings' key holding the categories turned off.
	CategoriesOffKey = "categoriesOff"
)

// State implements the application's StateStore over one file.
type State = statefile.File[application.State]

// NewState keeps the state at path.
func NewState(path string) State { return statefile.New[application.State](path, format) }

// Settings implements the application's SettingsStore over the settings file.
type Settings struct{ path string }

// NewSettings reads and writes the settings file at path.
func NewSettings(path string) Settings { return Settings{path: path} }

// CategoriesOff are the names of the categories turned off: none when there
// is no file.
func (s Settings) CategoriesOff() ([]string, error) {
	raw, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("settings file %s: %w", s.path, err)
	}
	var f struct {
		CategoriesOff []string `json:"categoriesOff"`
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		return nil, fmt.Errorf("settings file %s is not valid: %w", s.path, err)
	}
	return f.CategoriesOff, nil
}

// SaveCategoriesOff rewrites only the categories turned off, an empty list
// when every one is on, making the file when there is none.
func (s Settings) SaveCategoriesOff(off []string) error {
	if off == nil {
		off = []string{}
	}
	return jsonkey.Set(s.path, CategoriesOffKey, off)
}
