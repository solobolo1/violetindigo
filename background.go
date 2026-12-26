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

// InitRadius initializes player's aura radius through computing the terrain's noise into a radius around the player.
func InitRadius(radius float64, Game *Game, BgSprites []*pixel.Sprite) *opengl.Canvas {
	r := int(Game.player.Brightness * radius)

	canvas := opengl.NewCanvas(pixel.R(-radius, -radius, radius, radius))

	limit := int(float64(r) * (1 + wobble))

	for x := -limit; x <= limit; x++ {
		for y := -limit; y <= limit; y++ {
			p := pixel.V(float64(x)+0.5, float64(y)+0.5)
			d := p.Unit()
			n := Game.Terrain.perlin.Noise2D(d.X*bumps+100, d.Y*bumps+100) // +100 : Offset into noise (arbitrary)
			edge := float64(r) * (1 + wobble*n)
			if p.Len() <= edge {
				mat := pixel.IM
				mat = mat.Moved(pixel.V(float64(x)+0.5, float64(y)+0.5))
				BgSprites[int(Game.player.Power*float64(len(BgSprites)-1))].Draw(canvas, mat)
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

// Skew skews a value.
func Skew(x float64, sqfac float64) float64 {

	x = math.Pow(math.Abs(x), sqfac)

	return x
}

// ShiftColor bends a pallate index (0-63) along a power curve.
// A factor > 1 darkens it, and < 1 lightens it.
func ShiftColor(x float64, factor float64) float64 {
	x = x / 63
	x = math.Pow(x, factor)
	return x * 63
}

// generateTerrainTile returns the pallate index (0-63) for the tile at (x, y).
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

// initializeBackground filles Game.BG with pallate indicies and draws each tile into the batch.
func initializeBackground(BgSprites []*pixel.Sprite, canvas *pixel.Batch, Game *Game, pic pixel.Picture) {
	var mat pixel.Matrix
	var in int
	for j := range windowWidth {
		for k := range windowHeight {
			in = generateTerrainTile(j, k, Game.Terrain.perlin, pic)
			Game.BG[j][k] = float64(in)
			mat = pixel.IM.Moved(pixel.V(float64(j)+0.5, float64(k)+0.5))
			BgSprites[in].Draw(canvas, mat)
		}
	}
}

// GenerateBackground loads the pallate into Game.BgSprites and Game.BgColors, then generates the terrain. Call it once before InitRadius.
func GenerateBackground(canvas *pixel.Batch, pic pixel.Picture, Game *Game) {
	picData := pixel.PictureDataFromPicture(pic)
	for i := range int(pic.Bounds().W()) {
		Game.BgSprites = append(Game.BgSprites, pixel.NewSprite(pic, pixel.R(float64(i), 0, float64(i+1), 1)))
		Game.BgColors = append(Game.BgColors, picData.Color(pixel.V(float64(i), 0)))
	}
	initializeBackground(Game.BgSprites, canvas, Game, pic)
}
