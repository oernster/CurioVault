package shot

import (
	"context"
	"errors"
	"image"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/ui/screens"

	"curiovault/internal/application"
	"curiovault/internal/domain"
	"curiovault/internal/ui/layout"
	"curiovault/internal/ui/paint"
)

var errDown = errors.New("down")

// source answers each topic with a short article and each picture with a
// blank one; the picture of the article titled bad fails.
type source struct{ bad string }

func (source) Article(_ context.Context, t domain.Topic) (domain.Article, error) {
	pic := domain.Picture{Name: t.Title + ".jpg", Link: t.Title, Author: "Someone", Licence: "CC0", Width: 40, Height: 30}
	return domain.Article{Topic: t, Name: t.Title, Short: "Short", Main: pic, Parts: []domain.Part{{Text: "Words."}}}, nil
}

func (s source) Picture(_ context.Context, link string) (image.Image, error) {
	if link == s.bad {
		return nil, errDown
	}
	return image.NewRGBA(image.Rect(0, 0, 40, 30)), nil
}

func (source) Has(string) bool { return false }

type shelf map[string]domain.Article

func (s shelf) Has(title string) bool                     { _, ok := s[title]; return ok }
func (s shelf) Load(title string) (domain.Article, error) { return s[title], nil }
func (s shelf) Save(a domain.Article) error               { s[a.Topic.Title] = a; return nil }
func (shelf) Entries() []domain.Entry                     { return nil }

type quiet struct{}

func (quiet) Printf(string, ...any) {}

func deps(s source, titles ...string) Deps {
	lists := domain.Lists{}
	for _, c := range domain.Categories {
		for _, n := range "123" {
			lists[c.Key] = append(lists[c.Key], domain.Topic{Title: c.Key + " " + string(n), Category: c.Key})
		}
	}
	return Deps{Stock: application.Stock{Source: s, Library: shelf{}, Pictures: s, Log: quiet{}}, Lists: lists, Titles: titles,
		Now: time.Date(2026, time.December, 22, 9, 0, 0, 0, time.UTC), About: screens.About{}, Emblems: paint.Emblems{}}
}

var eight = []string{"instruments 2", "instruments 1", "instruments 3", "astronomy 1", "astronomy 2", "astronomy 3", "archaeology 1", "archaeology 2"}

// The three pictures the README uses, each the size of its layout, with the
// credits of the four pictures shown, the lead's first.
func TestDrawPaintsTheThreePictures(t *testing.T) {
	t.Parallel()
	shots, credits, err := Draw(context.Background(), deps(source{}, eight...))
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		name string
		g    layout.Geometry
	}{{"curiovault-landscape.png", layout.Landscape}, {"curiovault-portrait.png", layout.Portrait}, {"curiovault-article.png", layout.Portrait}}
	if len(shots) != len(want) || len(credits) != domain.Pictured {
		t.Fatalf("%d pictures with credits %q", len(shots), credits)
	}
	if !strings.HasPrefix(credits[0], "instruments 2: instruments 2.jpg, Someone, CC0") {
		t.Errorf("the lead's credit is %q", credits[0])
	}
	for i, w := range want {
		if shots[i].Name != w.name || shots[i].Image.Bounds() != image.Rect(0, 0, w.g.Width, w.g.Height) {
			t.Errorf("picture %d is %s %v", i, shots[i].Name, shots[i].Image.Bounds())
		}
	}
}

// A title no list has, too few titles and a picture that cannot be had are
// each refused by name rather than drawn around.
func TestDrawRefuses(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		d    Deps
		want error
		says string
	}{
		"unknown": {deps(source{}, "Gardening"), ErrTitles, "Gardening"},
		"few":     {deps(source{}, eight[:3]...), ErrTitles, "3 given"},
		"picture": {deps(source{bad: "instruments 2"}, eight...), errDown, "instruments 2"},
	} {
		if _, _, err := Draw(context.Background(), c.d); !errors.Is(err, c.want) || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
