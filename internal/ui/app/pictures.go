package app

import (
	"context"
	"image"

	"remarkablepro-common/ui/reader"

	"curiovault/internal/application"
	"curiovault/internal/ui/paint"
)

// front is the front page last drawn: its articles' topics (a tap is read
// against them) and its pictures, held while another screen is over it.
type front struct {
	titles []string
	wants  map[reader.Want]bool
}

// readPicture is the picture w names, cut to its place when it has one.
func (d Deps) readPicture(ctx context.Context, w reader.Want) (image.Image, error) {
	img, err := d.Stock.Pictures.Picture(ctx, w.Link)
	if err != nil || w.Size == (image.Point{}) {
		return img, err
	}
	return paint.Fitted(img, w.Size), nil
}

// drawFront draws the front page, its pictures being read. A line said once
// comes before what is known of the next edition (FR-017).
func (a *App) drawFront(ctx context.Context, p Painter) *image.RGBA {
	cab := a.d.Cabinet
	f := a.d.Composer.Front(cab.Present, cab.Chosen(), a.d.Now())
	a.front = front{wants: map[reader.Want]bool{}}
	var group []reader.Want
	for i, it := range f.Items {
		a.titles = append(a.titles, it.Topic.Title)
		if space := p.FrontPicture(i, it.Picture); it.Picture.Usable() && !space.Empty() {
			w := reader.Want{Link: it.Picture.Link, Size: space.Size()}
			a.wants[w] = true
			group = append(group, w)
		}
	}
	a.pictures.Load(ctx, a.wants, group)
	pics := make([]paint.Picture, len(f.Items))
	for i, it := range f.Items {
		w := reader.Want{Link: it.Picture.Link, Size: p.FrontPicture(i, it.Picture).Size()}
		if a.wants[w] {
			img, tried := a.pictures.At(w)
			pics[i] = paint.Picture{Image: img, Pending: !tried}
		}
	}
	note := a.note
	switch {
	case note != "":
	case a.stuck:
		note = application.NoteForEdition(a.why)
	case a.first:
		note = application.NoteFetching
	}
	return p.Front(f, note, pics)
}

// tookPictures keeps a batch's pictures and draws again when one is on the
// page showing.
func (a *App) tookPictures(ctx context.Context, b reader.Batch) {
	if !a.pictures.Took(b) {
		return
	}
	if b.Fault != "" {
		a.fault(b.Fault)
		return
	}
	_, onPage := b.Pics[a.wanted]
	if top := a.top(); top == nil || top.kind == article && a.article.Shows(b, top.page) || top.kind == moment && onPage {
		a.draw(ctx)
	}
}
