// Package paint draws the encyclopaedia's frames in one layout: the front
// page, the lists and the reader; the menu, About, Licence and the choice of
// categories come through the shared screens. It places what the application
// worded; it words nothing itself but its own buttons.
package paint

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	_ "image/png" // the emblems are PNGs
	"slices"

	"remarkablepro-common/application/story"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"curiovault/internal/application"
	"curiovault/internal/ui/layout"
	"curiovault/internal/ui/theme"
)

// CategoriesTitle titles the choice of categories and its button in the menu.
const (
	CategoriesTitle = "Choose categories"
	newEditionLabel = "New edition"
)

// menuButtons are the menu's buttons in their places but for the last, Close,
// which menuLabels names after the app.
var menuButtons = []string{
	layout.MenuNewEdition: newEditionLabel, layout.MenuCategories: CategoriesTitle,
	layout.MenuAbout: screens.AboutLabel, layout.MenuLicence: screens.LicenceLabel,
	layout.MenuBack: screens.BackLabel,
}

// navLabels name the controls along the foot.
var navLabels = []string{
	layout.NavHome: "Home", layout.NavRandom: "Random", layout.NavFind: application.FindTitle, layout.NavBookmarks: "Bookmarks", layout.NavRecent: "Recent",
}

// Emblems are the pictures either side of the front page's name, in shades of
// grey at the size they are drawn (FR-001).
type Emblems struct{ Left, Right image.Image }

// NewEmblems reads the emblems. One that cannot be read is left out, with the
// error.
func NewEmblems(left, right []byte) (Emblems, error) {
	l, err := emblem(left)
	if err != nil {
		return Emblems{}, fmt.Errorf("the left emblem: %w", err)
	}
	r, err := emblem(right)
	if err != nil {
		return Emblems{Left: l}, fmt.Errorf("the right emblem: %w", err)
	}
	return Emblems{Left: l, Right: r}, nil
}

func emblem(raw []byte) (image.Image, error) {
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	small := canvas.Fit(img, image.Pt(layout.EmblemSide, layout.EmblemSide))
	grey := image.NewGray(small.Bounds())
	draw.Draw(grey, grey.Bounds(), small, image.Point{}, draw.Src)
	return grey, nil
}

// Painter draws frames in one layout's geometry.
type Painter struct {
	g       layout.Geometry
	fonts   *canvas.Fonts
	screens *screens.Painter
	reader  *screens.Painter
	about   screens.About
	emblems Emblems
	// dated draws a line of time on a frame of this painter's.
	dated *atlas.Painter
}

// New is a painter drawing in g with fonts, for the app about describes.
func New(g layout.Geometry, fonts *canvas.Fonts, about screens.About, emblems Emblems) *Painter {
	return &Painter{
		g: g, fonts: fonts, about: about, emblems: emblems,
		screens: screens.NewPainter(g.Geometry, fonts), reader: screens.NewPainter(g.Reader, fonts),
		dated: atlas.New(atlas.For(g.Layout), fonts, about, atlas.Firsts{}),
	}
}

// Has reports whether every style words are drawn in has a letter for r
// (FR-027).
func Has(fonts *canvas.Fonts) func(rune) bool {
	return func(r rune) bool {
		return fonts.Has(r, canvas.Sans, canvas.SansBold, canvas.SerifBold, canvas.SerifItalic)
	}
}

// Geometry is the layout taps on this painter's frames are read against.
func (p *Painter) Geometry() layout.Geometry { return p.g }

// Shared is where the shared screens' parts sit.
func (p *Painter) Shared() screens.Geometry { return p.g.Geometry }

func (p *Painter) menuLabels() []string {
	return append(slices.Clone(menuButtons), screens.CloseLabel(p.about.Title))
}

// Menu draws the corner menu (FR-036).
func (p *Painter) Menu(under *image.RGBA) *image.RGBA { return p.screens.Menu(under, p.menuLabels()) }

// About draws the About screen.
func (p *Painter) About(a screens.About) *image.RGBA { return p.screens.About(a) }

// Choices draws a list of choices. The encyclopaedia shows none; the shared
// screens' drawer offers it all the same.
func (p *Painter) Choices(title string, labels []string, marked int) *image.RGBA {
	return p.screens.Choices(title, labels, marked)
}

// Toggles draws the choice of categories (FR-037).
func (p *Painter) Toggles(title string, labels []string, on []bool, note string) *image.RGBA {
	return p.screens.Toggles(title, labels, on, note)
}

// Story and Licence draw a page of the licence, whose Back goes back to the
// menu.
func (p *Painter) Story(v story.View, page int) *image.RGBA {
	return p.screens.Story(v, page, screens.BackLabel)
}

func (p *Painter) Licence(v story.View, page int) *image.RGBA { return p.Story(v, page) }

// StoryPages is how many pages the licence takes.
func (p *Painter) StoryPages(v story.View) int { return p.screens.StoryPages(v) }

// Message draws a screen that says something in words, with the menu's
// button: a failure, else what is being waited for (FR-018).
func (p *Painter) Message(title, detail string) *image.RGBA {
	return p.screens.Fault(title, detail, p.g.MenuControl)
}

func (p *Painter) newFrame() canvas.Canvas { return canvas.NewWhite(p.fonts, p.g.Width, p.g.Height) }

func rule(c canvas.Canvas, r layout.Rule) {
	half := r.Width / 2
	if r.From.Y == r.To.Y {
		c.Fill(image.Rect(r.From.X, r.From.Y-half, r.To.X, r.From.Y-half+r.Width), theme.Black)
		return
	}
	c.Fill(image.Rect(r.From.X-half, r.From.Y, r.From.X-half+r.Width, r.To.Y), theme.Black)
}

// controls are the controls along the foot of every screen (FR-008).
func (p *Painter) controls() screens.Foot {
	return screens.Foot{Labels: navLabels, Sign: navSign, Left: layout.Margin, Top: p.g.NavY, Menu: p.g.MenuControl}
}

// NavCells are where a tap on each control along the foot counts, with the
// one at marked in bold.
func (p *Painter) NavCells(marked int) []image.Rectangle {
	return p.screens.FootCells(p.controls(), marked)
}

// foot draws the controls along the foot and the menu's button.
func (p *Painter) foot(c canvas.Canvas, marked int) {
	rule(c, p.g.NavRule)
	p.screens.Foot(c, p.controls(), marked)
}
