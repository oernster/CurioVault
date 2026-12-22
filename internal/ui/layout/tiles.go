package layout

import "image"

// The category tiles' place under the masthead.
const (
	tilesTop = 304
	tileGap  = 12
	tileRows = 2
)

// Tiles are the category tiles' place: a block of two rows, each filling the
// width. NameUnder has a tile's sign over its name, on a band of its colour;
// else the sign stands at the name's left.
type Tiles struct {
	Block     image.Rectangle
	NameUnder bool
}

// tiles places the tiles in rows of a height.
func (g *Geometry) tiles(rowHeight int, nameUnder bool) {
	height := tileRows*rowHeight + (tileRows-1)*tileGap
	g.Tiles = Tiles{Block: image.Rect(Margin, tilesTop, g.Right, tilesTop+height), NameUnder: nameUnder}
}

// Tile is the place of tile i of n: the first row takes the odd one; a tile
// alone takes the whole block (FR-002).
func (g Geometry) Tile(i, n int) image.Rectangle {
	rows := min(n, tileRows)
	first := (n + rows - 1) / rows
	row, col, across := 0, i, first
	if i >= first {
		row, col, across = 1, i-first, n-first
	}
	b := g.Tiles.Block
	w := (b.Dx() - (across-1)*tileGap) / across
	h := (b.Dy() - (rows-1)*tileGap) / rows
	return rect(b.Min.X+col*(w+tileGap), b.Min.Y+row*(h+tileGap), w, h)
}
