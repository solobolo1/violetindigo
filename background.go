package main

import (
	//"fmt"

	"math"

	_ "image/png"

	"github.com/aquilax/go-perlin"
	"github.com/gopxl/pixel/v2" // Back end
	"github.com/gopxl/pixel/v2/backends/opengl"
)

func InitRadius(radius float64, Game *Game, BgSprites []*pixel.Sprite) *opengl.Canvas {
	r := int(Game.player.Brightness * 0.5 * radius)

	canvas := opengl.NewCanvas(pixel.R(-radius, -radius, radius, radius))

	limit := int(float64(r) * (1 + 0.4))

	for x := -limit; x <= limit; x++ {
		for y := -limit; y <= limit; y++ {
			p := pixel.V(float64(x)+0.5, float64(y)+0.5)
			d := p.Unit()
			n := Game.Terrain.perlin.Noise2D(d.X*1.5+100, d.Y*1.5+100)
			edge := float64(r) * (1 + 0.4*n)
			if p.Len() <= edge {
				mat := pixel.IM
				mat = mat.Moved(pixel.V(float64(x)+0.5, float64(y)+0.5))
				BgSprites[int(Game.player.Power*float64(len(BgSprites)-1))].Draw(canvas, mat)
			}
		}
	}

	return canvas
}

func DrawRadius(mat pixel.Matrix, radiusCanvas *opengl.Canvas, canvas *opengl.Canvas) {
	radiusCanvas.Draw(canvas, mat)
}

func MapRanges(x float64, ub float64, lb float64) float64 {
	return (x-(-1))*(ub-lb)/(1-(-1)) + lb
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

func ShiftColor(x float64, factor float64) float64 {
	x = x / 63
	x = math.Pow(x, factor)
	return x * 63
}

func generateTerrainTile(x int, y int, perlin *perlin.Perlin, pic pixel.Picture) int {
	p := perlin.Noise2D(float64(x)/100, float64(y)/100)

	p = Skew(p, 1)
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

func initializeBackground(BgSprites []*pixel.Sprite, canvas *pixel.Batch, Game *Game, pic pixel.Picture) {
	var mat pixel.Matrix
	var in int
	for j := range windowWidth {
		for k := range windowHeight {
			in = generateTerrainTile(j, k, Game.Terrain.perlin, pic)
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
