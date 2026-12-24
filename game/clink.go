package game

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

// clinkDuration is how many ticks the clink shows for.
const clinkDuration = 30

// clinkArt says "*clink*", one character for each pixel.
var clinkArt = [...]string{
	"#.#..##.#...#.#..#.#.#..#.#",
	".#..#...#.....##.#.#.#...#.",
	"#.#.#...#...#.#.##.##...#.#",
	"....#...#...#.#..#.#.#.....",
	".....##.###.#.#..#.#.#.....",
}

var clinkImage = newClinkImage()

// newClinkImage draws clinkArt with a dark outline, to stand out from any background.
func newClinkImage() *ebiten.Image {
	img := image.NewRGBA(image.Rect(0, 0, len(clinkArt[0])+2, len(clinkArt)+2))
	draw := func(c color.Color, spread int) {
		for y, row := range clinkArt {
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
	draw(color.RGBA{R: 255, G: 240, B: 140, A: 255}, 0)
	return ebiten.NewImageFromImage(img)
}

// clinkSpots returns where to draw the clinks, above the health bars of those whose armor
// just stopped a hit. Where some would overlap, the later ones go higher.
func clinkSpots(members []occupant) []image.Rectangle {
	size := clinkImage.Bounds().Size()
	var spots []image.Rectangle
	for _, m := range members {
		e := m.entity()
		if e.scene.clinkTicks == 0 {
			continue
		}
		x, _ := e.drawnFeet()
		corner := image.Pt(int(x)-size.X/2, int(e.healthBarTop())-size.Y-1)
		// The clinks at the edges stay on the screen.
		corner.X = min(max(corner.X, 0), screenWidth-size.X)
		spot := image.Rectangle{Min: corner, Max: corner.Add(size)}
		for i := 0; i < len(spots); i++ {
			if spots[i].Overlaps(spot) {
				spot = spot.Sub(image.Pt(0, spot.Max.Y-spots[i].Min.Y))
				i = -1
			}
		}
		spots = append(spots, spot)
	}
	return spots
}

// drawClinks shows a clink above everyone whose armor just stopped a hit.
func drawClinks(screen *ebiten.Image, members []occupant) {
	for _, spot := range clinkSpots(members) {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(spot.Min.X), float64(spot.Min.Y))
		screen.DrawImage(clinkImage, op)
	}
}
