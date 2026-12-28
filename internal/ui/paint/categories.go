package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"curiovault/internal/ui/theme"
)

// Every category's sign is drawn about its centre in a square of signSpan
// units.
const (
	signSpan   = 100
	signStroke = 7
	signEdge   = 2
)

// temple is archaeology's sign: a roof's two courses, three columns and two
// steps.
var temple = []line{
	{{-32, -30}, {32, -30}}, {{-26, -20}, {26, -20}},
	{{-16, -14}, {-16, 20}}, {{0, -14}, {0, 20}}, {{16, -14}, {16, 20}},
	{{-26, 26}, {26, 26}}, {{-34, 35}, {34, 35}},
}

// The lines of the other signs.
var (
	peaks = line{{-38, 28}, {-10, -26}, {6, 4}, {14, -8}, {38, 28}, {-38, 28}}
	snow  = line{{-20, -8}, {-10, -2}, {-1, -8}}
	// The hourglass: its two caps, then each side drawn in to the neck.
	glass = []line{
		{{-26, -34}, {26, -34}}, {{-26, 34}, {26, 34}},
		{{-19, -32}, {-17, -18}, {-4, 0}, {-17, 18}, {-19, 32}},
		{{19, -32}, {17, -18}, {4, 0}, {17, 18}, {19, 32}},
	}
	sand      = line{{-13, 31}, {0, 13}, {13, 31}}
	lightning = line{{8, -38}, {-20, 6}, {-2, 6}, {-8, 38}, {20, -8}, {2, -8}}
)

// categorySign draws a category's sign on its colour, filling r (FR-003).
func categorySign(c canvas.Canvas, key string, r image.Rectangle) {
	ground, ink := theme.Category(key)
	c.Fill(r, ground)
	c.Panel(r, 0, signEdge, nil, theme.Black)
	g := c.Centred(r, signSpan)
	switch key {
	case "instruments": // a dial with its hand
		const (
			radius = 32
			hand   = 23
			level  = 4
			hub    = 9.5
		)
		ring(g, radius, signStroke, ink)
		screens.Strokes(g, ink, signStroke, line{{-hand, hand}, {hand, -hand}})
		screens.Strokes(g, ink, level, line{{-radius, 0}, {radius, 0}})
		g.Disc(0, 0, hub, ink)
	case "astronomy": // a planet in its ring
		const body, wide, high, tilt = 23.5, 40, 12, -22 * math.Pi / 180
		g.Disc(0, 0, body, ink)
		screens.Strokes(g, ink, signStroke, ellipse(wide, high, tilt))
	case "archaeology":
		screens.Strokes(g, ink, signStroke, temple...)
	case "geography": // two peaks, the higher one capped with snow
		screens.Strokes(g, ink, signStroke, peaks, snow)
	case "microscopy":
		microscope(g, ink)
	case "inventions": // a cogwheel
		const radius, hub, teeth, root, tip, tooth = 17.5, 5, 8, 24, 37, 11
		ring(g, radius, signStroke, ink)
		g.Disc(0, 0, hub, ink)
		for i := range teeth {
			sin, cos := math.Sincos(2 * math.Pi * float64(i) / teeth)
			g.Polygon(bar(root*cos, root*sin, tip*cos, tip*sin, tooth), ink)
		}
	case "history": // an hourglass, its sand run down
		screens.Strokes(g, ink, signStroke, glass...)
		g.Polygon(sand, ink)
	case "extremes":
		g.Polygon(lightning, ink)
	case "": // an article found through Wikipedia is in no category
		lens(g, signStroke, false)
	}
}

// microscope is microscopy's sign: a tube leaning over its stage, the arm
// that holds it and its foot.
func microscope(g canvas.Canvas, ink color.Color) {
	const (
		tube           = 15
		wide, high     = 24, 26     // the arm's half widths
		armX, armY     = 2, 4       // its centre
		from, to, step = -80, 85, 5 // along it, in degrees
	)
	g.Polygon(bar(-12, -34, 6, 0, tube), ink)
	var arm line
	for deg := from; deg <= to; deg += step {
		sin, cos := math.Sincos(float64(deg) * math.Pi / 180)
		arm = append(arm, [2]float64{armX + wide*cos, armY + high*sin})
	}
	screens.Strokes(g, ink, signStroke, arm, line{{-28, 34}, {28, 34}}, line{{-22, 12}, {8, 12}})
}

// bar is the outline of a straight bar of a width with square ends.
func bar(x1, y1, x2, y2, width float64) line {
	long := math.Hypot(x2-x1, y2-y1)
	dx, dy := (y2-y1)/long*width/2, (x1-x2)/long*width/2
	return line{{x1 + dx, y1 + dy}, {x2 + dx, y2 + dy}, {x2 - dx, y2 - dy}, {x1 - dx, y1 - dy}}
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
