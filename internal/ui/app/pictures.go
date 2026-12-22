package app

import (
	"context"
	"fmt"
	"image"
	"sync"

	"remarkablepro-common/ui/canvas"

	"curiovault/internal/application"
	"curiovault/internal/domain"
	"curiovault/internal/ui/paint"
)

// want names a picture as a screen shows it: cut and scaled to size, else
// whole when size is empty.
type want struct {
	link string
	size image.Point
}

func wholeOf(p domain.Picture) want { return want{link: p.Link} }

// front is the front page last drawn: its articles' topics (a tap is read
// against them) and its pictures, held while another screen is over it.
type front struct {
	titles []string
	wants  map[want]bool
}

// batch is pictures read together; nil marks one that could not be had. fault
// is a panic one stopped on.
type batch struct {
	run   int
	pics  map[want]image.Image
	fault string
}

// pictures are those at hand. asked are the ones being read by the load under
// way, whose answers carry its run.
type pictures struct {
	pics      map[want]image.Image
	asked     map[want]bool
	loaded    chan batch
	loadRun   int
	stopLoads context.CancelFunc
}

func newPictures() pictures {
	return pictures{pics: map[want]image.Image{}, loaded: make(chan batch)}
}

// drawFront draws the front page, its pictures being read. A line said once
// comes before what is known of the next edition (FR-017).
func (a *App) drawFront(ctx context.Context, p Painter) *image.RGBA {
	cab := a.d.Cabinet
	f := a.d.Composer.Front(cab.Present, cab.Chosen(), a.d.Now())
	a.front = front{wants: map[want]bool{}}
	var group []want
	for i, it := range f.Items {
		a.titles = append(a.titles, it.Topic.Title)
		if space := p.FrontPicture(i); it.Picture.Usable() && !space.Empty() {
			w := want{link: it.Picture.Link, size: space.Size()}
			a.wants[w] = true
			group = append(group, w)
		}
	}
	a.load(ctx, group)
	pics := make([]paint.Picture, len(f.Items))
	for i, it := range f.Items {
		w := want{link: it.Picture.Link, size: p.FrontPicture(i).Size()}
		if a.wants[w] {
			img, tried := a.pics[w]
			pics[i] = paint.Picture{Image: img, Pending: !tried}
		}
	}
	note := a.note
	switch {
	case note != "":
	case a.stuck:
		note = application.NoteNoEdition
	case a.first:
		note = application.NoteFetching
	}
	return p.Front(f, note, pics)
}

// load has the pictures of groups read, a group at a time, dropping those no
// longer shown but the front page's; one of those that could not be had goes
// too, so it is tried again on the way back. When every one missing is being read already, that goes on.
func (a *App) load(ctx context.Context, groups ...[]want) {
	shown := map[want]bool{}
	var todo [][]want
	underWay := true
	for _, g := range groups {
		var missing []want
		for _, w := range g {
			_, tried := a.pics[w]
			if !tried && !shown[w] {
				missing = append(missing, w)
				underWay = underWay && a.asked[w]
			}
			shown[w] = true
		}
		if len(missing) > 0 {
			todo = append(todo, missing)
		}
	}
	for w, img := range a.pics {
		if !shown[w] && (!a.wants[w] || img == nil) {
			delete(a.pics, w)
		}
	}
	if underWay && len(todo) > 0 {
		return
	}
	if a.stopLoads != nil {
		a.stopLoads()
	}
	a.loadRun++
	a.asked = map[want]bool{}
	for _, g := range todo {
		for _, w := range g {
			a.asked[w] = true
		}
	}
	ctx, a.stopLoads = context.WithCancel(ctx)
	if len(todo) > 0 {
		go a.readAll(ctx, a.loadRun, todo, a.d.Awake())
	}
}

// readAll reads each group's pictures at once and answers a group at a time,
// then lets the tablet sleep.
func (a *App) readAll(ctx context.Context, run int, groups [][]want, release func()) {
	defer release()
	for _, g := range groups {
		got := make([]image.Image, len(g))
		faults := make([]string, len(g))
		var wg sync.WaitGroup
		for i, w := range g {
			wg.Add(1)
			go func() {
				defer wg.Done()
				defer func() {
					if p := recover(); p != nil {
						faults[i] = fmt.Sprint(p)
					}
				}()
				got[i] = a.read(ctx, w)
			}()
		}
		wg.Wait()
		b := batch{run: run, pics: map[want]image.Image{}}
		for i, w := range g {
			b.pics[w] = got[i]
			b.fault += faults[i]
		}
		select {
		case a.loaded <- b:
		case <-ctx.Done():
			return
		}
	}
}

// read is the picture w names; nil, with a line in the log, when it cannot be
// had.
func (a *App) read(ctx context.Context, w want) image.Image {
	img, err := a.d.Stock.Pictures.Picture(ctx, w.link)
	if err != nil {
		if ctx.Err() == nil {
			a.d.Log.Printf("picture %s: %v", w.link, err)
		}
		return nil
	}
	if w.size == (image.Point{}) {
		return img
	}
	return canvas.Fit(img, w.size)
}

// tookPictures keeps a batch's pictures and draws again when one is on the
// page showing.
func (a *App) tookPictures(ctx context.Context, b batch) {
	if b.run != a.loadRun {
		return
	}
	for w, img := range b.pics {
		a.pics[w] = img
		delete(a.asked, w)
	}
	if b.fault != "" {
		a.fault(b.fault)
		return
	}
	if a.showsAny(b.pics) {
		a.draw(ctx)
	}
}

func (a *App) showsAny(pics map[want]image.Image) bool {
	top := a.top()
	if top == nil || top.kind != article {
		return top == nil
	}
	for i, pic := range a.reading.Pictures {
		if _, ok := pics[wholeOf(pic)]; ok && a.laid.Holds(top.page, i) {
			return true
		}
	}
	return false
}
