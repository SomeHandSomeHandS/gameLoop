package game

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

// clinkDuration and critDuration are how many ticks the clink and the crit show for.
const (
	clinkDuration = 30
	critDuration  = 30
)

// clinkArt says "*clink*", one character for each pixel.
var clinkArt = [...]string{
	"#.#..##.#...#.#..#.#.#..#.#",
	".#..#...#.....##.#.#.#...#.",
	"#.#.#...#...#.#.##.##...#.#",
	"....#...#...#.#..#.#.#.....",
	".....##.###.#.#..#.#.#.....",
}

// critArt says "*crit*", in taller letters than the clink.
var critArt = [...]string{
	".....###.###..###.###....",
	"#.#.#....#..#..#...#..#.#",
	".#..#....#..#..#...#...#.",
	"#.#.#....###...#...#..#.#",
	"....#....#.#...#...#.....",
	"....#....#..#..#...#.....",
	".....###.#..#.###..#.....",
}

var (
	clinkImage = newWordImage(clinkArt[:], color.RGBA{R: 255, G: 240, B: 140, A: 255})
	critImage  = newWordImage(critArt[:], color.RGBA{R: 255, G: 130, B: 40, A: 255})
)

// newWordImage draws art with a dark outline, to stand out from any background.
func newWordImage(art []string, fill color.Color) *ebiten.Image {
	img := image.NewRGBA(image.Rect(0, 0, len(art[0])+2, len(art)+2))
	draw := func(c color.Color, spread int) {
		for y, row := range art {
			for x, pixel := range row {
				if pixel != '#' {
					continue
				}
				for dy := -spread; dy <= spread; dy++ {
					for dx := -spread; dx <= spread; dx++ {
						img.Set(x+1+dx, y+1+dy, c)
					}
				}
			}
		}
	}
	draw(color.RGBA{R: 30, G: 30, B: 50, A: 255}, 1)
	draw(fill, 0)
	return ebiten.NewImageFromImage(img)
}

// hitWord is a clink or a crit, and where to draw it.
type hitWord struct {
	image *ebiten.Image
	spot  image.Rectangle
}

// hitWords returns the clinks and crits to draw, above the health bars of those who were just
// hit. mapPixels is how wide the map is on the
// screen. Where some would overlap, the later ones go higher, such as a crit that the armor stopped.
func hitWords(members []occupant, mapPixels int) []hitWord {
	var words []hitWord
	add := func(e *Entity, img *ebiten.Image) {
		size := img.Bounds().Size()
		x, _ := e.drawnFeet()
		corner := image.Pt(int(x)-size.X/2, int(e.healthBarTop())-size.Y-1)
		// The words at the edges stay on the screen.
		corner.X = min(max(corner.X, 0), mapPixels-size.X)
		spot := image.Rectangle{Min: corner, Max: corner.Add(size)}
		for i := 0; i < len(words); i++ {
			if words[i].spot.Overlaps(spot) {
				spot = spot.Sub(image.Pt(0, spot.Max.Y-words[i].spot.Min.Y))
				i = -1
			}
		}
		words = append(words, hitWord{img, spot})
	}
	for _, m := range members {
		e := m.entity()
		if e.scene.clinkTicks > 0 {
			add(e, clinkImage)
		}
		if e.scene.critTicks > 0 {
			add(e, critImage)
		}
	}
	return words
}

// drawHitWords shows a clink above everyone whose armor just stopped a hit, and a crit above
// everyone who was just hit with the highest strength roll or above.
func drawHitWords(screen *ebiten.Image, members []occupant, mapPixels int) {
	for _, w := range hitWords(members, mapPixels) {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(w.spot.Min.X), float64(w.spot.Min.Y))
		screen.DrawImage(w.image, op)
	}
}
