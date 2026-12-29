package main

import (
	//"fmt"

	"math"

	_ "image/png"

	"github.com/aquilax/go-perlin"
	"github.com/gopxl/pixel/v2"
	"github.com/gopxl/pixel/v2/backends/opengl"
)

const lightPerCell = 200
const burstPeak = 30.0 // Brightness added at the center of a burst

// MapRanges maps x from [-1, 1] to [lb, ub]
func MapRanges(x float64, ub float64, lb float64) float64 {
	return (x-(-1))*(ub-lb)/(1-(-1)) + lb
}

// ShiftColor bends a pallete index (0-63) along a power curve.
// A factor > 1 darkens it, and < 1 lightens it.
func ShiftColor(x float64, factor float64) float64 {
	x = x / 63
	x = math.Pow(x, factor)
	return x * 63
}

// drainLightFromBG takes up to 'want' amount of light from the cells within drainRange of pos and returns how much it got.
func (g *Game) drainLightFromBG(pos pixel.Vec, drainRange int, want float64) float64 {
	totalLight := 0.0
	var cells []*float64

	px, py := int(pos.X), int(pos.Y)

	for x := max(0, px-drainRange); x <= min(worldWidth-1, px+drainRange); x++ {
		for y := max(0, py-drainRange); y <= min(worldHeight-1, py+drainRange); y++ {
			dx, dy := x-px, y-py
			if dx*dx+dy*dy > drainRange*drainRange {
				continue
			}
			cell := &g.BG[x][y]
			cells = append(cells, cell)
			totalLight += *cell
		}
	}

	if totalLight == 0.0 {
		return 0
	}

	taken := min(want, totalLight)
	keep := 1 - taken/totalLight
	for _, cell := range cells {
		*cell *= keep
	}

	g.bgChanged = true
	return taken
}

// addLightToBG adds a round burst of ~amount light to the ground at pos, fading towards its edge.
func (g *Game) addLightToBG(pos pixel.Vec, amount float64) {
	rad := math.Sqrt(3 * amount / (math.Pi * burstPeak)) // Volume of a cone
	reach := int(math.Ceil(rad))
	px, py := int(pos.X), int(pos.Y)

	for x := max(0, px-reach); x <= min(worldWidth-1, px+reach); x++ {
		for y := max(0, py-reach); y <= min(worldHeight-1, py+reach); y++ {
			d := math.Hypot(float64(x-px), float64(y-py))
			if d >= rad {
				continue
			}
			g.BG[x][y] = min(63, g.BG[x][y]+burstPeak*(1-d/rad))
		}
	}
	g.bgChanged = true
}

// generateTerrainTile returns the pallete index (0-63) for the tile at (x, y).
func generateTerrainTile(x int, y int, perlin *perlin.Perlin, pic pixel.Picture) int {
	p := perlin.Noise2D(float64(x)/100, float64(y)/100)

	p = MapRanges(p, pic.Bounds().W(), 0)
	p = ShiftColor(p, 3)
	if p < 0 {
		return 0
	}
	if p > 63 {
		return 63
	}
	return int(p)
}

// initializeBackground fills Game.BG with pallete indicies.
func (g *Game) initializeBackground(pic pixel.Picture) {
	var in int
	for j := range worldWidth {
		for k := range worldHeight {
			in = generateTerrainTile(j, k, g.Terrain.perlin, pic)
			g.BG[j][k] = float64(in)
		}
	}
}

// drawBackground draws the background from the pallete index at BG[j][k] on the canvas.
func (g *Game) drawBackground(canvas *opengl.Canvas) {

	for x := range worldWidth {
		for y := range worldHeight {
			c := g.BgColors[int(g.BG[x][y])]
			i := (y*worldWidth + x) * 4

			g.pixels[i], g.pixels[i+1], g.pixels[i+2], g.pixels[i+3] = uint8(c.R*255), uint8(c.G*255), uint8(c.B*255), 255
		}
	}

	canvas.SetPixels(g.pixels)
}

// GenerateBackground loads the pallate into Game.BgColors, then generates the terrain.
func (g *Game) GenerateBackground(canvas *opengl.Canvas, pic pixel.Picture) {
	picData := pixel.PictureDataFromPicture(pic)
	for i := range int(pic.Bounds().W()) {
		g.BgColors = append(g.BgColors, picData.Color(pixel.V(float64(i), 0)))
	}
	g.initializeBackground(pic)
	g.drawBackground(canvas)
}
