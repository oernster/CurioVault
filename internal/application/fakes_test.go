package application

import (
	"context"
	"errors"
	"fmt"
	"image"
	"strings"
	"testing"

	"curiovault/internal/domain"
)

var errDown = errors.New("down")

func still(int, func(i, j int)) {}

type logLines struct{ lines []string }

func (l *logLines) Printf(format string, args ...any) {
	l.lines = append(l.lines, fmt.Sprintf(format, args...))
}

func (l *logLines) want(t *testing.T, parts ...string) {
	t.Helper()
	if len(l.lines) != len(parts) {
		t.Fatalf("log %q, want %d lines", l.lines, len(parts))
	}
	for i, p := range parts {
		if !strings.Contains(l.lines[i], p) {
			t.Errorf("line %q does not say %q", l.lines[i], p)
		}
	}
}

// shelf is a library in memory.
type shelf struct {
	held    map[string]domain.Article
	saveErr error
}

func newShelf(articles ...domain.Article) *shelf {
	s := &shelf{held: map[string]domain.Article{}}
	for _, a := range articles {
		s.held[a.Topic.Title] = a
	}
	return s
}

func (s *shelf) Has(title string) bool { _, ok := s.held[title]; return ok }

func (s *shelf) Load(title string) (domain.Article, error) {
	a, ok := s.held[title]
	if !ok {
		return a, errDown
	}
	return a, nil
}

func (s *shelf) Save(a domain.Article) error {
	if s.saveErr == nil {
		s.held[a.Topic.Title] = a
	}
	return s.saveErr
}

func (s *shelf) Entries() []domain.Entry {
	var out []domain.Entry
	for _, a := range s.held {
		out = append(out, a.Entry())
	}
	return out
}

// web answers each topic with an article, else the error under its title.
type web struct {
	errs  map[string]error
	asked []string
}

func (w *web) Article(_ context.Context, t domain.Topic) (domain.Article, error) {
	w.asked = append(w.asked, t.Title)
	if err := w.errs[t.Title]; err != nil {
		return domain.Article{}, err
	}
	return sample(t), nil
}

func sample(t domain.Topic) domain.Article {
	pic := func(n string) domain.Picture {
		return domain.Picture{Name: t.Title + n, Link: "https://example.com/" + t.Title + n, Licence: "CC0", Width: 40, Height: 30}
	}
	return domain.Article{Topic: t, Name: t.Title, Short: "About " + t.Title, Main: pic(".jpg"),
		Parts: []domain.Part{{Text: "Words of " + t.Title + "."}, {Picture: pic(" 2.jpg")}}}
}

// album is the pictures in memory.
type album struct {
	held  map[string]bool
	errs  map[string]error
	asked []string
}

func newAlbum() *album { return &album{held: map[string]bool{}, errs: map[string]error{}} }

func (a *album) Has(link string) bool { return a.held[link] }

func (a *album) Picture(_ context.Context, link string) (image.Image, error) {
	a.asked = append(a.asked, link)
	if err := a.errs[link]; err != nil {
		return nil, err
	}
	a.held[link] = true
	return image.NewRGBA(image.Rect(0, 0, 1, 1)), nil
}

type memory struct {
	State
	readErr, writeErr error
	writes            int
}

func (m *memory) Read() (State, error) { return m.State, m.readErr }

func (m *memory) Write(s State) error {
	m.writes++
	if m.writeErr == nil {
		m.State = s
	}
	return m.writeErr
}

type choices struct {
	off              []string
	readErr, saveErr error
}

func (c *choices) CategoriesOff() ([]string, error) { return c.off, c.readErr }

func (c *choices) SaveCategoriesOff(off []string) error {
	if c.saveErr == nil {
		c.off = off
	}
	return c.saveErr
}

// lists has n topics a category: "instruments 1" and so on.
func lists(n int) domain.Lists {
	l := domain.Lists{}
	for _, c := range domain.Categories {
		for i := range n {
			l[c.Key] = append(l[c.Key], domain.Topic{Title: fmt.Sprintf("%s %d", c.Key, i+1), Category: c.Key})
		}
	}
	return l
}

func draft(l domain.Lists) domain.Draft {
	return domain.NewDraft(1, domain.Categories, l, domain.Decks(nil).Matched(l, still))
}
