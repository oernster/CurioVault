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

	"remarkablepro-common/infrastructure/atomic"
	"remarkablepro-common/infrastructure/jsonkey"

	"curiovault/internal/application"
)

const (
	// Format versions the state file.
	Format = 1
	// CategoriesOffKey is the settings' key holding the categories turned off.
	CategoriesOffKey = "categoriesOff"
	// asideExt marks a state file that could not be read.
	asideExt = ".unread"
)

// ErrFormat refuses a state written in another format.
var ErrFormat = errors.New("state in another format")

// State implements the application's StateStore over one file.
type State struct{ path string }

// NewState keeps the state at path.
func NewState(path string) State { return State{path: path} }

type stateFile struct {
	Format int
	State  application.State
}

// Read is the state kept, the zero one when there is no file. A file that
// cannot be read is moved aside before the error is answered, so the next
// save does not write over what may still be saved from it by hand.
func (s State) Read() (application.State, error) {
	raw, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return application.State{}, nil
	}
	var f stateFile
	if err == nil {
		err = json.Unmarshal(raw, &f)
	}
	if err == nil && f.Format != Format {
		err = fmt.Errorf("%w: %d, want %d", ErrFormat, f.Format, Format)
	}
	if err != nil {
		return application.State{}, errors.Join(fmt.Errorf("state file %s: %w", s.path, err), os.Rename(s.path, s.path+asideExt))
	}
	return f.State, nil
}

// Write keeps st in place of the state before it.
func (s State) Write(st application.State) error {
	raw, err := json.Marshal(stateFile{Format: Format, State: st})
	if err != nil {
		return err
	}
	return atomic.Write(s.path, raw)
}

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
