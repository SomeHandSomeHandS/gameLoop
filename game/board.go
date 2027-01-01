package game

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

// Board holds the tiles of one map.
type Board struct {
	// size is how many tiles wide and high the map is.
	size image.Point
	// tiles has room for the largest map. Those outside of this one are not part of any path.
	tiles [tilesPerLayer]Tile
}

// NewBoard combines the layers of a map of this size into tiles and looks up their properties.
func NewBoard(layers [][]int, size image.Point, set TileSet) (*Board, error) {
	if size.X < 1 || size.Y < 1 || size.X > mapWidth || size.Y > mapHeight {
		return nil, fmt.Errorf("map is %d by %d tiles, want at least 1 by 1 and at most %d by %d", size.X, size.Y, mapWidth, mapHeight)
	}
	b := &Board{size: size}
	for i := range b.tiles {
		b.tiles[i].Capacity = defaultCapacity
	}
	for i, layer := range layers {
		if want := size.X * size.Y; len(layer) != want {
			return nil, fmt.Errorf("layer %d has %d tiles, want %d", i, len(layer), want)
		}
		for j, n := range layer {
			if n == noTile {
				continue
			}
			p := image.Pt(j%size.X, j/size.X)
			properties, ok := set[n]
			if !ok {
				return nil, fmt.Errorf("layer %d has tile number %d at %v, which has no properties", i, n, p)
			}
			tile := &b.tiles[tileIndex(p)]
			tile.TileProperties = properties
			tile.Sprites = append(tile.Sprites, n)
		}
	}
	return b, nil
}

// contains reports whether p is on this map.
func (b *Board) contains(p image.Point) bool {
	return p.In(image.Rectangle{Max: b.size})
}

// pixels returns how wide and high the map is on the screen.
func (b *Board) pixels() image.Point {
	return b.size.Mul(tileSize)
}

// Tile returns the tile at p. It returns false if p is off the map.
func (b *Board) Tile(p image.Point) (Tile, bool) {
	if !b.contains(p) {
		return Tile{}, false
	}
	return b.tiles[tileIndex(p)], true
}

// SpritePath reports whether p is on a sprite path. There is no path off the map.
func (b *Board) SpritePath(p image.Point) bool {
	tile, ok := b.Tile(p)
	return ok && tile.SpritePath
}

// Traversable reports whether p can be crossed. Nothing off the map can.
func (b *Board) Traversable(p image.Point) bool {
	tile, ok := b.Tile(p)
	return ok && tile.Traversable
}

// Draw draws every tile to the screen.
func (b *Board) Draw(screen *ebiten.Image) {
	tileXCount := tilesImage.Bounds().Dx() / tileSize

	// As the source images of all DrawImage calls are always same,
	// this rendering is done very efficiently.
	// For more detail, see https://pkg.go.dev/github.com/hajimehoshi/ebiten/v2#Image.DrawImage
	for i, tile := range b.tiles {
		p := tileAt(i)
		for _, n := range tile.Sprites {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(float64(p.X*tileSize), float64(p.Y*tileSize))

			sx := (n % tileXCount) * tileSize
			sy := (n / tileXCount) * tileSize
			screen.DrawImage(tilesImage.SubImage(image.Rect(sx, sy, sx+tileSize, sy+tileSize)).(*ebiten.Image), op)
		}
	}
}
