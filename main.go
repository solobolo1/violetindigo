package main

import (
	"image"
	"math/rand/v2"
	"os"
	"time"

	"image/color"
	_ "image/png"

	"github.com/aquilax/go-perlin"
	"github.com/gopxl/pixel/v2"                 // Back end
	"github.com/gopxl/pixel/v2/backends/opengl" // Real window
)

const WINDOW_WIDTH = 128
const WINDOW_HEIGHT = 96
const PLAYER_PRIO = 5

type Game struct {
	BG        [WINDOW_WIDTH][WINDOW_HEIGHT]int
	KeyLock   *uint8
	Terrain   Terrain
	BgColors  []pixel.RGBA
	BgSprites []*pixel.Sprite
	player    *Player
}

type Terrain struct {
	seed   int64
	alpha  float64
	beta   float64
	n      int32
	perlin *perlin.Perlin
}

type Entity interface {
	Move(canvas *opengl.Canvas)
	representHealth()
}

func initializeGame() *Game {
	Game := Game{
		KeyLock: new(uint8),
		Terrain: Terrain{
			seed:  rand.Int64(),
			alpha: 2,
			beta:  2,
			n:     3,
		},
	}

	Game.Terrain.perlin = perlin.NewPerlin(Game.Terrain.alpha, Game.Terrain.beta, Game.Terrain.n, Game.Terrain.seed)
	return &Game
}

func loadPicture(path string) (pixel.Picture, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	img, _, err := image.Decode(file)
	if err != nil {
		return nil, err
	}
	return pixel.PictureDataFromImage(img), nil
}

func run() {
	/*
		Initialize window
	*/

	cfg := opengl.WindowConfig{
		Title:  "Violetindigo",
		Bounds: pixel.R(0, 0, WINDOW_WIDTH*8, WINDOW_HEIGHT*8),
		VSync:  true,
	}

	win, err := opengl.NewWindow(cfg)
	if err != nil {
		panic(err)
	}

	/*
		Initialize Canvas(es) and KeyLock
	*/

	canvas := opengl.NewCanvas(pixel.R(0, 0, WINDOW_WIDTH, WINDOW_HEIGHT))
	scene := opengl.NewCanvas(pixel.R(0, 0, WINDOW_WIDTH, WINDOW_HEIGHT))
	bgpic, err := loadPicture("rsc/bgpallate.png")
	if err != nil {
		panic(err)
	}

	canvas.SetSmooth(false)
	scene.SetSmooth(false)

	/*
		Initialize Game
	*/

	Game := initializeGame()

	/*
		Generate Background
	*/

	BGBatch := pixel.NewBatch(&pixel.TrianglesData{}, bgpic)

	GenerateBackground(BGBatch, bgpic, Game)
	BGBatch.Draw(canvas)

	/*
		Initialize Player
	*/

	pic, err := loadPicture("rsc/player.png")
	if err != nil {
		panic(err)
	}

	Game.player = NewPlayer(pic)

	playerRadius := InitRadius(30, Game, bgpic, Game.BgSprites)

	last := time.Now()
	for !win.Closed() {
		win.Clear(color.Black)

		dt := time.Since(last).Seconds()
		last = time.Now()

		mat := pixel.IM.Moved(canvas.Bounds().Center())
		BGBatch.Draw(canvas)
		DrawRadius(pixel.IM.Moved(Game.player.Pos), playerRadius, canvas)
		canvas.Draw(scene, mat)
		Game.player.LogicalMove(win, dt, scene, Game)
		Game.player.Move(scene, Game)
		mat = mat.Scaled(pixel.ZV, 8)
		scene.Draw(win, mat)
		win.Update()
	}
}
func main() {
	opengl.Run(run)
}
