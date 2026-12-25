package main

import (
	//"fmt"

	"math"
	"math/rand"

	_ "image/png"

	"github.com/aquilax/go-perlin"
	"github.com/gopxl/pixel/v2" // Back end
	"github.com/gopxl/pixel/v2/backends/opengl"
)

func InitRadius(radius float64, Game *Game, pic pixel.Picture, BgSprites []*pixel.Sprite) *opengl.Canvas {
	r := int(Game.player.Brightness * 0.5 * radius)

	canvas := opengl.NewCanvas(pixel.R(-radius, radius, -radius, radius))

	for x := -r; x <= r; x++ {
		for y := -r; y <= r; y++ {
			if pixel.V(float64(x), float64(y)).Len() <= float64(r) {
				mat := pixel.IM
				//mat = mat.Moved(pixel.V(float64(x), float64(y)).Add(Game.player.Pos))
				BgSprites[int(Game.player.Power*63)].Draw(canvas, mat)
			}
		}
	}

	return canvas
}

func DrawRadius(mat pixel.Matrix, radiusCanvas *opengl.Canvas, canvas *opengl.Canvas) {
	radiusCanvas.Draw(canvas, mat)
}

func bernoulliBrighten(in *int, prob float64) int {
	if rand.Float64() > prob {
		*in++
	}
	if *in >= 64 {
		*in = 0
	}
	return *in
}

func MapRanges(x float64, ub float64, lb float64) float64 {
	return (x-(-1))*(ub-0)/(1-(-1)) + lb
}

func Skew(x float64, sqfac float64) float64 {
	sign := math.Signbit(x)
	var mult float64

	if sign == true {
		mult = 1
	}
	if sign == false {
		mult = -1
	}

	x = mult * math.Pow(math.Abs(x), sqfac)

	return x
}

func darken(x float64, factor float64) float64 {
	if factor > 1 {
		return 0
	}
	return math.Pow(x, factor)
}

func generateTerrainTile(in *int, x int, y int, perlin *perlin.Perlin, pic pixel.Picture) int {
	p := perlin.Noise2D(float64(x)/100, float64(y)/100)

	p = Skew(p, 1)
	p = MapRanges(p, pic.Bounds().W(), 0)
	p = darken(p, 0.7)
	*in = int(p)
	return *in
}

func initializeBackground(BgSprites []*pixel.Sprite, canvas *pixel.Batch, Game *Game, pic pixel.Picture) {
	var mat pixel.Matrix
	var in int
	for j := range WINDOW_WIDTH {
		for k := range WINDOW_HEIGHT {
			in = generateTerrainTile(&in, j, k, Game.Terrain.perlin, pic)
			Game.BG[j][k] = in
			mat = pixel.IM.Moved(pixel.V(float64(j)+0.5, float64(k)+0.5))
			BgSprites[in].Draw(canvas, mat)
		}
	}
}

func GenerateBackground(canvas *pixel.Batch, pic pixel.Picture, Game *Game) {
	picData := pixel.PictureDataFromPicture(pic)
	for i := range int(pic.Bounds().W()) {
		Game.BgSprites = append(Game.BgSprites, pixel.NewSprite(pic, pixel.R(float64(i), 0, float64(i+1), 1)))
		Game.BgColors = append(Game.BgColors, picData.Color(pixel.V(float64(i), 0)))
	}
	initializeBackground(Game.BgSprites, canvas, Game, pic)
}
