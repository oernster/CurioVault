package paint

import (
	"image/color"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"curiovault/internal/ui/layout"
	"curiovault/internal/ui/theme"
)

const navStroke = 5

type line = [][2]float64

// ring draws a circle's line of a width along radius r.
func ring(c canvas.Canvas, r, width float64, col color.Color) {
	c.Ring(0, 0, r+width/2, width, col)
}

// The outlines of the controls' signs.
var (
	crossing = []line{
		{{-28, -14}, {-10, -14}, {10, 14}, {28, 14}}, {{-28, 14}, {-10, 14}, {10, -14}, {28, -14}},
		{{20, -22}, {28, -14}, {20, -6}}, {{20, 6}, {28, 14}, {20, 22}},
	}
	ribbon = line{{-16, -26}, {16, -26}, {16, 26}, {0, 12}, {-16, 26}, {-16, -26}}
	hands  = line{{0, -14}, {0, 0}, {10, 8}}
)

// navSign draws a control's sign in g, whose origin is the sign's centre: the
// house filled when its page is the one showing.
func navSign(g canvas.Canvas, control int, filled bool) {
	switch control {
	case layout.NavHome:
		screens.HouseSign(g, navStroke, filled)
	case layout.NavRandom:
		screens.Strokes(g, theme.Black, navStroke, crossing...)
	case layout.NavFind:
		lens(g, navStroke, filled)
	case layout.NavBookmarks:
		bookmark(g, filled)
	case layout.NavRecent:
		const face = 25
		ring(g, face, navStroke, theme.Black)
		screens.Strokes(g, theme.Black, navStroke, hands)
	}
}

// lens draws a glass with its handle, the sign of finding.
func lens(g canvas.Canvas, stroke float64, filled bool) {
	const at, round, from, to, thicker = -6, 19, 8, 26, 2
	if filled {
		g.Disc(at, at, round, theme.Black)
	}
	g.Ring(at, at, round+stroke/2, stroke, theme.Black)
	screens.Strokes(g, theme.Black, stroke+thicker, line{{from, from}, {to, to}})
}

// bookmark draws a bookmark's ribbon, filled for an article marked.
func bookmark(g canvas.Canvas, filled bool) {
	if filled {
		g.Polygon(ribbon, theme.Black)
	}
	screens.Strokes(g, theme.Black, navStroke, ribbon)
}
