// Package layout is where everything sits on the encyclopaedia's screens, in
// pixels, in each layout: the front page of LAYOUT-MOCKUP.svg and
// PORTRAIT-MOCKUP.svg, the lists and the reader. It draws nothing.
package layout

import (
	"image"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/screens"

	"curiovault/internal/domain"
)

// The corner menu's buttons, top to bottom (FR-036).
const (
	MenuNewEdition = iota
	MenuCategories
	MenuAbout
	MenuLicence
	MenuClose
	MenuBack
	MenuButtons
)

// The controls along the foot, left to right (FR-008).
const (
	NavHome = iota
	NavRandom
	NavBookmarks
	NavHistory
	NavControls
)

// Rule widths.
const (
	Thin  = 2
	Thick = 3
)

// Margin is the empty edge at each side of every screen.
const Margin = 40

// The masthead, the same in both layouts but for its width.
const (
	EmblemTop  = 14
	EmblemSide = 190
	NameY      = 124
	SubtitleY  = 194
	mastRule   = 214
	DateY      = 266
	dateRule   = 286
	tilesTop   = 304
	tileHeight = 100
	tileGap    = 20
	leadTop    = 424
)

// Type sizes in pixels.
const (
	NamePx   = 130
	LeadPx   = 68
	TitlePx  = 56
	ReadPx   = 52
	CreditPx = 30
)

// Steps between two baselines.
const (
	LeadStep  = 62
	TitleStep = 64
	ShortStep = 60
)

// Rule is a line of a width, along or down the page.
type Rule struct {
	From, To image.Point
	Width    int
}

// Lead is the lead article's place: its picture, its sign, then its title,
// short description and opening on their baselines. Without a picture the
// text starts Bare higher.
type Lead struct {
	Box, Picture, Sign      image.Rectangle
	TitleX, TitleY          int
	ShortY, OpeningY, LastY int
	Bare                    int
}

// Card is a card's place: its picture and its text, whose title starts on the
// baseline Text.Y at Text.X, Width wide; no baseline lies below LastY. A card
// without a picture starts at Bare, BareWidth wide.
type Card struct {
	Box, Picture     image.Rectangle
	Text, Bare       image.Point
	Width, BareWidth int
	LastY            int
}

// Link is a link's place on one line: its sign, then its words from X on the
// baseline Y.
type Link struct {
	Box, Sign image.Rectangle
	X, Y      int
}

// Geometry is one layout. The embedded one is the shared screens': the menu,
// About, Licence and the choice of categories. Reader is the shared story
// page as the articles and the lists use it.
type Geometry struct {
	screens.Geometry
	Reader screens.Geometry
	// Right is the right-hand margin's edge.
	Right int

	Tiles int // the tiles' width together, from Margin
	Lead  Lead
	Cards []Card
	Links []Link
	// Rules are the front page's own; Masthead those under its name and its
	// date; NavRule the one above the controls at the foot of every screen.
	Masthead, Rules []Rule
	NavRule         Rule
	NavY            int
	CreditY         int
	MenuControl     image.Rectangle

	// The reader's sign for a bookmark, the baseline of the line under a
	// title and the rows of a list's page.
	Bookmark image.Rectangle
	UnderY   int
	Rows     []image.Rectangle
}

func rect(x, y, w, h int) image.Rectangle { return screens.Rect(x, y, w, h) }

func across(y, width, right int) Rule {
	return Rule{image.Pt(Margin, y), image.Pt(right, y), width}
}

// For is the geometry of layout l.
func For(l surface.Layout) Geometry {
	if l == surface.Portrait {
		return Portrait
	}
	return Landscape
}

// Tile is the place of tile i of n.
func (g Geometry) Tile(i, n int) image.Rectangle {
	w := (g.Tiles - tileGap*(n-1)) / n
	return rect(Margin+i*(w+tileGap), tilesTop, w, tileHeight)
}

// The controls at the foot: how tall their row is.
const (
	NavHeight = 76
	menuBars  = 64
)

// base fills in what both layouts share, from the shared geometry: the
// masthead, the foot and the reader. navY is the top of the controls,
// barTop that of the buttons that turn pages.
func base(l surface.Layout, navY, barTop int) Geometry {
	g := Geometry{Geometry: screens.For(l, MenuButtons)}
	g.Right = g.Width - Margin
	g.Tiles = g.Right - Margin
	g.Masthead = []Rule{across(mastRule, Thin, g.Right), across(dateRule, Thick, g.Right)}
	g.NavY = navY
	g.NavRule = across(navY-navRuleRise, Thin, g.Right)
	g.MenuControl = rect(g.Right-menuBars, navY, menuBars, NavHeight)
	g.reader(barTop)
	return g
}

const navRuleRise = 5

// The reader: its title's one line, the line under it, then the body down to
// the buttons that turn its pages.
const (
	underY      = 194
	bodyTop     = 226
	barHeight   = 110
	barGap      = 20
	backWidth   = 260
	turnWidth   = 350
	rowHeight   = 150
	readerTitle = 1 // lines of title
)

func (g *Geometry) reader(barTop int) {
	r := g.Geometry
	r.StoryTitleLines = readerTitle
	r.StoryBody = image.Rect(Margin, bodyTop, g.Right, barTop-barGap)
	r.StoryBack = rect(Margin, barTop, backWidth, barHeight)
	g.Bookmark = rect(r.StoryBack.Max.X+barGap, barTop, barHeight, barHeight)
	r.StoryNext = rect(g.Right-turnWidth, barTop, turnWidth, barHeight)
	r.StoryPrev = rect(r.StoryNext.Min.X-barGap-turnWidth, barTop, turnWidth, barHeight)
	r.StoryPageCount = image.Rect(g.Bookmark.Max.X, barTop, r.StoryPrev.Min.X, barTop+barHeight)
	g.Reader = r
	g.UnderY = underY
	for y := bodyTop; y+rowHeight <= r.StoryBody.Max.Y; y += rowHeight {
		g.Rows = append(g.Rows, rect(Margin, y, g.Right-Margin, rowHeight))
	}
}

// links are the links' places: step apart from the baseline y.
func (g *Geometry) links(y, step int) {
	const (
		rise   = 42 // from the baseline to the top of the sign
		side   = 50
		wordsX = Margin + 70
	)
	for i := range domain.Links {
		at := y + i*step
		g.Links = append(g.Links, Link{
			Box:  rect(Margin, at-rise, g.Right-Margin, step),
			Sign: rect(Margin, at-rise, side, side), X: wordsX, Y: at,
		})
	}
}

// lead places the lead: its picture w by h, then its text under it.
func (g *Geometry) lead(w, h, bottom int) {
	const (
		signDrop  = 20 // from the picture to the sign
		signSide  = 66
		titleDrop = 78 // from the picture to the title's baseline
		shortDrop = 66
		openDrop  = 66
		lines     = 3
		wordsX    = Margin + 86
	)
	foot := leadTop + h
	title := foot + titleDrop
	opening := title + shortDrop + openDrop
	g.Lead = Lead{
		Box: image.Rect(Margin, leadTop, Margin+w, bottom), Picture: rect(Margin, leadTop, w, h),
		Sign: rect(Margin, foot+signDrop, signSide, signSide), TitleX: wordsX, TitleY: title,
		ShortY: title + shortDrop, OpeningY: opening, LastY: opening + (lines-1)*LeadStep, Bare: h,
	}
}
