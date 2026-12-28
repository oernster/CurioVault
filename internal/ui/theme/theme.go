// Package theme is where the encyclopaedia's colours live: the shared
// module's, with each category's colour (REQUIREMENTS.md FR-003). Only pure
// hues are used, since a muted shade reads as grey on the panel.
package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"
)

// The page's ground, its ink and its notes; a thin line between things and the
// dot that marks a moment on a line of time.
var (
	White = shared.White
	Black = shared.Black
	Note  = shared.Red
	Line  = shared.Line
	Dot   = shared.Yellow
)

var categories = map[string]color.RGBA{
	"instruments": shared.Orange,
	"astronomy":   shared.Blue,
	"archaeology": shared.Yellow,
	"geography":   shared.Green,
	"microscopy":  shared.Purple,
	"inventions":  shared.Cyan,
	"history":     shared.Black,
	"extremes":    shared.Red,
}

// Category is the colour of the category whose key is key and the colour a
// sign is drawn in upon it; white with black for a category not known.
func Category(key string) (ground, ink color.RGBA) {
	ground, ok := categories[key]
	if !ok {
		ground = White
	}
	return ground, shared.On(ground)
}
