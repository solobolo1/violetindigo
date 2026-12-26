package main

import (
	//"fmt"

	"math"

	_ "image/png"

	"github.com/aquilax/go-perlin"
	"github.com/gopxl/pixel/v2" // Back end
	"github.com/gopxl/pixel/v2/backends/opengl"
)

const wobble = 0.4
const bumps = 1.5
const lightPerCell = 200

// InitRadius initializes player's aura radius through computing the terrain's noise into a radius around the player.
func InitRadius(radius float64, g *Game, BgSprites []*pixel.Sprite) *opengl.Canvas {
	r := int(g.player.Brightness * radius)

	canvas := opengl.NewCanvas(pixel.R(-radius, -radius, radius, radius))

	limit := int(float64(r) * (1 + wobble))

	for x := -limit; x <= limit; x++ {
		for y := -limit; y <= limit; y++ {
			p := pixel.V(float64(x)+0.5, float64(y)+0.5)
			d := p.Unit()
			n := g.Terrain.perlin.Noise2D(d.X*bumps+100, d.Y*bumps+100) // +100 : Offset into noise (arbitrary)
			edge := float64(r) * (1 + wobble*n)
			if p.Len() <= edge {
				mat := pixel.IM
				mat = mat.Moved(pixel.V(float64(x)+0.5, float64(y)+0.5))
				BgSprites[int(g.player.Power*float64(len(BgSprites)-1))].Draw(canvas, mat)
			}
		}
	}

	return canvas
}

// DrawRadius draws the aura radius around the player.
func DrawRadius(mat pixel.Matrix, radiusCanvas *opengl.Canvas, canvas *opengl.Canvas) {
	radiusCanvas.Draw(canvas, mat)
}

// MapRanges maps a value in a given range to another range.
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
	for j := range windowWidth {
		for k := range windowHeight {
			in = generateTerrainTile(j, k, g.Terrain.perlin, pic)
			g.BG[j][k] = float64(in)
		}
	}
}

// drawBackground draws the background from the pallete index at BG[j][k] on the batch.
func (g *Game) drawBackground(canvas *opengl.Canvas) {

	for x := range windowWidth {
		for y := range windowHeight {
			c := g.BgColors[int(g.BG[x][y])]
			i := (y*windowWidth + x) * 4

			g.pixels[i], g.pixels[i+1], g.pixels[i+2], g.pixels[i+3] = uint8(c.R*255), uint8(c.G*255), uint8(c.B*255), 255
		}
	}

	canvas.SetPixels(g.pixels)
}

// GenerateBackground loads the pallate into Game.BgSprites and Game.BgColors, then generates the terrain. Call it once before InitRadius.5
func (g *Game) GenerateBackground(canvas *opengl.Canvas, pic pixel.Picture) {
	picData := pixel.PictureDataFromPicture(pic)
	for i := range int(pic.Bounds().W()) {
		g.BgSprites = append(g.BgSprites, pixel.NewSprite(pic, pixel.R(float64(i), 0, float64(i+1), 1)))
		g.BgColors = append(g.BgColors, picData.Color(pixel.V(float64(i), 0)))
	}
	g.initializeBackground(pic)
	g.drawBackground(canvas)
}
