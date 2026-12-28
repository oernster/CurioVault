// Package shot draws an edition of named topics as the tablet shows it: the
// front page in both layouts, the lead article, then the pages that find and
// that tell what happened. They are the pictures in
// the README and on the project site, written by cmd/screenshot.
package shot

import (
	"context"
	"errors"
	"fmt"
	"image"
	"slices"
	"time"

	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"curiovault/internal/application"
	"curiovault/internal/domain"
	"curiovault/internal/ui/layout"
	"curiovault/internal/ui/paint"
)

// Deps are what the shots need: the app's own ports. Titles are the topics
// shown; the categories take turns at the front page's places, each giving
// its topics in this order. Moment is the label of the moment shown.
type Deps struct {
	Stock   application.Stock
	Lists   domain.Lists
	Titles  []string
	Known   application.Known
	Moment  string
	Now     time.Time
	About   screens.About
	Emblems paint.Emblems
}

// ErrTitles are titles that do not fill an edition.
var ErrTitles = errors.New("the titles do not fill an edition")

// named are the topics of lists titled titles, in that order.
func named(lists domain.Lists, titles []string) (domain.Lists, error) {
	out := domain.Lists{}
	for _, title := range titles {
		found := false
		for key, topics := range lists {
			if i := slices.IndexFunc(topics, func(t domain.Topic) bool { return t.Title == title }); i >= 0 {
				out[key] = append(out[key], topics[i])
				found = true
			}
		}
		if !found {
			return nil, fmt.Errorf("%w: no topic is titled %q", ErrTitles, title)
		}
	}
	if len(titles) != domain.Slots {
		return nil, fmt.Errorf("%w: %d given, %d wanted", ErrTitles, len(titles), domain.Slots)
	}
	return out, nil
}

// inOrder leaves the topics as they are given.
func inOrder(int, func(i, j int)) {}

// Draw fetches the edition and paints it. credits name the author and the
// licence of each picture shown.
func Draw(ctx context.Context, d Deps) (out []shots.Shot, credits []string, err error) {
	lists, err := named(d.Lists, d.Titles)
	if err != nil {
		return nil, nil, err
	}
	stock := d.Stock
	stock.Shuffle = inOrder
	next, err := stock.Edition(ctx, domain.NewDraft(1, domain.Categories, lists, domain.Decks(nil).Matched(lists, inOrder)))
	if err != nil {
		return nil, nil, err
	}
	fonts, err := canvas.NewFonts()
	if err != nil {
		return nil, nil, err
	}
	words := application.Composer{Library: stock.Library, Has: paint.Has(fonts), Log: stock.Log, Known: d.Known}
	front := words.Front(next.Edition, domain.Categories, d.Now)
	var pics []image.Image
	for _, it := range front.Items[:domain.Pictured] {
		var img image.Image
		if it.Picture.Usable() {
			if img, err = stock.Pictures.Picture(ctx, it.Picture.Link); err != nil {
				return nil, nil, fmt.Errorf("the picture of %q: %w", it.Name, err)
			}
			credits = append(credits, credited(it.Name, it.Picture))
		}
		pics = append(pics, img)
	}
	for _, l := range []struct {
		name string
		g    layout.Geometry
	}{{"curiovault-landscape.png", layout.Landscape}, {"curiovault-portrait.png", layout.Portrait}} {
		p := paint.New(l.g, fonts, d.About, d.Emblems)
		fitted := make([]paint.Picture, len(pics))
		for i, img := range pics {
			if img != nil {
				fitted[i].Image = paint.Fitted(img, p.FrontPicture(i, front.Items[i].Picture).Size())
			}
		}
		out = append(out, shots.Shot{Name: l.name, Image: p.Front(front, "", fitted)})
	}
	lead := front.Items[0].Topic.Title
	reading, _ := words.Article(lead) // the front page has just read it
	for i, pic := range reading.Pictures {
		if pic.Link == front.Items[0].Picture.Link {
			reading.View.Body[i].Picture = pics[0]
		}
	}
	painter := func(g layout.Geometry) *paint.Painter { return paint.New(g, fonts, d.About, d.Emblems) }
	p := painter(layout.Portrait)
	out = append(out, shots.Shot{Name: "curiovault-article.png", Image: p.Article(reading, p.Lay(reading.View), 0, "", false)})
	pages, credit, err := found(ctx, d, words, painter)
	if err != nil {
		return nil, nil, err
	}
	return append(out, pages...), append(credits, credit), nil
}
