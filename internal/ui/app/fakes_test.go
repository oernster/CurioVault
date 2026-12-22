package app

import (
	"context"
	"errors"
	"fmt"
	"image"
	"slices"
	"strings"
	"sync"

	"remarkablepro-common/ui/screens"

	"curiovault/internal/application"
	"curiovault/internal/domain"
	"curiovault/internal/ui/paint"
)

var errDown = errors.New("down")

// drawn is the real painter's geometry and measures, its frames naming what
// was drawn in place of the drawing.
type drawn struct{ *paint.Painter }

func (p drawn) frame(format string, args ...any) *image.RGBA {
	g := p.Geometry()
	return &image.RGBA{Pix: fmt.Appendf(nil, format, args...), Rect: image.Rect(0, 0, g.Width, g.Height)}
}

func (p drawn) Front(f application.Front, note string, pics []paint.Picture) *image.RGBA {
	held, pending := 0, 0
	for _, pic := range pics {
		if pic.Image != nil {
			held++
		}
		if pic.Pending {
			pending++
		}
	}
	return p.frame("front %s, %d tiles, %d items, %d held, %d pending: %s", f.Edition, len(f.Tiles), len(f.Items), held, pending, note)
}

func (p drawn) List(l application.List, page int, note string, _ int) *image.RGBA {
	return p.frame("list %s %d, %d entries: %s", l.Title, page, len(l.Entries), note)
}

func (p drawn) Article(r application.Reading, l screens.StoryLayout, page int, note string, marked bool) *image.RGBA {
	spaces, held := 0, 0
	for _, b := range r.View.Body {
		if b.Size != (image.Point{}) {
			spaces++
		}
		if b.Picture != nil {
			held++
		}
	}
	return p.frame("article %s %d/%d, %d of %d pictures, marked %v: %s", r.Topic.Title, page, l.Pages(), held, spaces, marked, note)
}

func (p drawn) Message(title, _ string) *image.RGBA { return p.frame("message %s", title) }
func (p drawn) Menu() *image.RGBA                   { return p.frame("menu") }

func (p drawn) Toggles(_ string, _ []string, on []bool, note string) *image.RGBA {
	return p.frame("toggles %v: %s", on, note)
}

// library keeps articles in memory; Load panics on the title in boom.
type library struct {
	mu   sync.Mutex
	held map[string]domain.Article
	boom string
}

func (l *library) Has(title string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	_, ok := l.held[title]
	return ok
}

func (l *library) Load(title string) (domain.Article, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if title == l.boom {
		panic("library bug")
	}
	a, ok := l.held[title]
	if !ok {
		return a, errDown
	}
	return a, nil
}

func (l *library) Save(a domain.Article) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.held[a.Topic.Title] = a
	return nil
}

func (l *library) Entries() []domain.Entry {
	l.mu.Lock()
	defer l.mu.Unlock()
	var out []domain.Entry
	for _, a := range l.held {
		out = append(out, a.Entry())
	}
	return out
}

func (l *library) drop(title string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.held, title)
}

// web is Wikipedia and its pictures: down it answers errors, a request made
// while held waits; boom panics.
type web struct {
	mu   sync.Mutex
	down bool
	held chan struct{}
	boom bool
	bad  string // the end of a link that has no picture
	kept map[string]bool
}

func (w *web) set(change func(*web)) {
	w.mu.Lock()
	defer w.mu.Unlock()
	change(w)
}

func (w *web) wait(ctx context.Context) error {
	w.mu.Lock()
	down, held, boom := w.down, w.held, w.boom
	w.mu.Unlock()
	if boom {
		panic("web bug")
	}
	if held != nil {
		select {
		case <-held:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if down {
		return errDown
	}
	return ctx.Err()
}

const paragraph = "Words of the article that go on for long enough to fill several lines of the page it is read on, whichever way the tablet is held."

func (w *web) Article(ctx context.Context, t domain.Topic) (domain.Article, error) {
	if err := w.wait(ctx); err != nil {
		return domain.Article{}, err
	}
	pic := func(n string) domain.Picture {
		return domain.Picture{Name: t.Title + n, Link: "https://example.com/" + t.Title + n, Licence: "CC0", Width: 40, Height: 30}
	}
	a := domain.Article{Topic: t, Name: t.Title, Short: "About it", Main: pic(".jpg")}
	const paragraphs = 40
	for range paragraphs {
		a.Parts = append(a.Parts, domain.Part{Text: paragraph})
	}
	a.Parts = append(a.Parts, domain.Part{Picture: pic(" last.jpg")})
	return a, nil
}

func (w *web) Has(link string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.kept[link]
}

func (w *web) Picture(ctx context.Context, link string) (image.Image, error) {
	if !w.Has(link) {
		if err := w.wait(ctx); err != nil {
			return nil, err
		}
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.bad != "" && strings.HasSuffix(link, w.bad) {
		return nil, errDown
	}
	w.kept[link] = true
	return image.NewRGBA(image.Rect(0, 0, 4, 3)), nil
}

// store keeps the state and the settings.
type store struct {
	application.State
	off      []string
	readErr  error
	writeErr error
}

func (s *store) Read() (application.State, error)   { return s.State, s.readErr }
func (s *store) Write(st application.State) error   { s.State = st; return s.writeErr }
func (s *store) CategoriesOff() ([]string, error)   { return s.off, nil }
func (s *store) SaveCategoriesOff(o []string) error { s.off = o; return nil }

type logger struct {
	mu    sync.Mutex
	lines []string
}

func (l *logger) Printf(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, fmt.Sprintf(format, args...))
}

func (l *logger) says(part string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.ContainsFunc(l.lines, func(s string) bool { return strings.Contains(s, part) })
}
