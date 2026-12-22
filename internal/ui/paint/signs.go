package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/canvas"

	"curiovault/internal/ui/layout"
	"curiovault/internal/ui/theme"
)

// Every sign is drawn about its centre in a square of signSpan units.
const (
	signSpan   = 100
	signStroke = 7
	signEdge   = 2
	navStroke  = 5
)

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
	return c.Within(float64(r.Dx())/span, r.Min.Add(image.Pt(r.Dx()/2, r.Dy()/2)))
}

// temple is archaeology's sign: a roof's two courses, three columns and two
// steps.
var temple = []line{
	{{-32, -30}, {32, -30}}, {{-26, -20}, {26, -20}},
	{{-16, -14}, {-16, 20}}, {{0, -14}, {0, 20}}, {{16, -14}, {16, 20}},
	{{-26, 26}, {26, 26}}, {{-34, 35}, {34, 35}},
}

// categorySign draws a category's sign on its colour, filling r (FR-003).
func categorySign(c canvas.Canvas, key string, r image.Rectangle) {
	ground, ink := theme.Category(key)
	c.Fill(r, ground)
	c.Panel(r, 0, signEdge, nil, theme.Black)
	g := at(c, r, signSpan)
	switch key {
	case "instruments": // a dial with its hand
		const (
			radius = 32
			hand   = 23
			level  = 4
			hub    = 9.5
		)
		ring(g, radius, signStroke, ink)
		strokes(g, ink, signStroke, line{{-hand, hand}, {hand, -hand}})
		strokes(g, ink, level, line{{-radius, 0}, {radius, 0}})
		g.Disc(0, 0, hub, ink)
	case "astronomy": // a planet in its ring
		const body, wide, high, tilt = 23.5, 40, 12, -22 * math.Pi / 180
		g.Disc(0, 0, body, ink)
		strokes(g, ink, signStroke, ellipse(wide, high, tilt))
	case "archaeology":
		strokes(g, ink, signStroke, temple...)
	}
}

// ellipse is a closed ellipse turned by tilt.
func ellipse(rx, ry, tilt float64) line {
	const steps = 60
	sin, cos := math.Sincos(tilt)
	out := make(line, steps+1)
	for i := range out {
		s, k := math.Sincos(2 * math.Pi * float64(i) / steps)
		x, y := rx*k, ry*s
		out[i] = [2]float64{x*cos - y*sin, x*sin + y*cos}
	}
	return out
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
