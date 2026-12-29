package app

import (
	"image"

	"remarkablepro-common/testkit"
	"remarkablepro-common/ui/screens"

	"curiovault/internal/application"
	"curiovault/internal/ui/paint"
)

// drawn is the real painter's geometry and measures, its frames naming what
// was drawn in place of the drawing. onPage keeps the places for a tap of the
// last page that carries its own.
type drawn struct {
	*paint.Painter
	onPage *spotted
}

func (p drawn) frame(format string, args ...any) *image.RGBA {
	g := p.Geometry()
	return testkit.Frame(g.Width, g.Height, format, args...)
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
func (p drawn) Menu(under *image.RGBA) *image.RGBA  { return p.frame("menu over %s", under.Pix) }

func (p drawn) Toggles(_ string, _ []string, on []bool, note string) *image.RGBA {
	return p.frame("toggles %v: %s", on, note)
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
