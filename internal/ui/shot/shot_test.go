package shot

import (
	"context"
	"errors"
	"image"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/domain/passage"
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
	moment := domain.Event{On: domain.Date{Year: 1900}, Category: "history", Words: passage.Passage{Article: "history 1", Sentences: []string{"In 1900."}}}
	known := application.Known{Moments: []domain.Moment{{Event: moment, Label: "A moment", Sort: "made"}}}
	return Deps{Stock: application.Stock{Source: s, Library: shelf{}, Pictures: s, Log: quiet{}}, Lists: lists, Titles: titles, Known: known, Moment: "A moment",
		Now: time.Date(2026, time.December, 22, 9, 0, 0, 0, time.UTC), About: screens.About{}, Emblems: paint.Emblems{}}
}

var eight = []string{"instruments 2", "astronomy 1", "archaeology 1", "geography 1", "microscopy 1", "inventions 1", "history 1", "extremes 1"}

// The pictures the README and the site use, each the size of its layout, with
// the credits of the pictures shown, the lead's first and the moment's last.
func TestDrawPaintsThePictures(t *testing.T) {
	t.Parallel()
	shots, credits, err := Draw(context.Background(), deps(source{}, eight...))
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		name string
		g    layout.Geometry
	}{{"curiovault-landscape.png", layout.Landscape}, {"curiovault-portrait.png", layout.Portrait}, {"curiovault-article.png", layout.Portrait},
		{"curiovault-find-landscape.png", layout.Landscape}, {"curiovault-day-landscape.png", layout.Landscape}, {"curiovault-timeline-landscape.png", layout.Landscape}, {"curiovault-moment-landscape.png", layout.Landscape},
		{"curiovault-find-portrait.png", layout.Portrait}, {"curiovault-day-portrait.png", layout.Portrait}, {"curiovault-timeline-portrait.png", layout.Portrait}, {"curiovault-moment-portrait.png", layout.Portrait}}
	if len(shots) != len(want) || len(credits) != domain.Pictured+1 {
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
	nowhere := deps(source{}, eight...)
	nowhere.Moment = "Another"
	for name, c := range map[string]struct {
		d    Deps
		want error
		says string
	}{
		"unknown": {deps(source{}, "Gardening"), ErrTitles, "Gardening"},
		"few":     {deps(source{}, eight[:3]...), ErrTitles, "3 given"},
		"picture": {deps(source{bad: "instruments 2"}, eight...), errDown, "instruments 2"},
		"moment":  {nowhere, ErrTitles, "Another"},
		"its own": {deps(source{bad: "history 1"}, eight...), errDown, "A moment"},
	} {
		if _, _, err := Draw(context.Background(), c.d); !errors.Is(err, c.want) || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
