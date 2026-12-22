package paint

import (
	"image"
	"image/color"

	"remarkablepro-common/ui/canvas"

	"curiovault/internal/ui/layout"
	"curiovault/internal/ui/theme"
)

const navStroke = 5

type line [][2]float64

// strokes draws lines of one width in one colour.
func strokes(c canvas.Canvas, col color.Color, width float64, lines ...line) {
	for _, l := range lines {
		c.Polyline(l, width, func(int) color.Color { return col })
	}
}

// ring draws a circle's line of a width along radius r.
func ring(c canvas.Canvas, r, width float64, col color.Color) {
	c.Ring(0, 0, r+width/2, width, col)
}

// at is c drawing about the centre of r, a square of side span fitting it.
func at(c canvas.Canvas, r image.Rectangle, span float64) canvas.Canvas {
	return c.Within(float64(min(r.Dx(), r.Dy()))/span, r.Min.Add(image.Pt(r.Dx()/2, r.Dy()/2)))
}

// The outlines of the controls' signs.
var (
	house    = line{{-26, 2}, {0, -24}, {26, 2}, {26, 28}, {8, 28}, {8, 8}, {-8, 8}, {-8, 28}, {-26, 28}, {-26, 2}}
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
		if filled {
			g.Polygon(house, theme.Black)
		}
		strokes(g, theme.Black, navStroke, house)
	case layout.NavRandom:
		strokes(g, theme.Black, navStroke, crossing...)
	case layout.NavBookmarks:
		bookmark(g, filled)
	case layout.NavHistory:
		const face = 25
		ring(g, face, navStroke, theme.Black)
		strokes(g, theme.Black, navStroke, hands)
	}
}

// bookmark draws a bookmark's ribbon, filled for an article marked.
func bookmark(g canvas.Canvas, filled bool) {
	if filled {
		g.Polygon(ribbon, theme.Black)
	}
	strokes(g, theme.Black, navStroke, ribbon)
}
