package main

import (
	"image"
	"math/rand/v2"
	"os"
	"time"

	"image/color"
	_ "image/png"

	"github.com/aquilax/go-perlin"
	"github.com/gopxl/pixel/v2"
	"github.com/gopxl/pixel/v2/backends/opengl"
)

const windowWidth = 128
const windowHeight = 96
const windowScale = 8

// Game holds all essential gameplay data
type Game struct {
	BG        [windowWidth][windowHeight]float64 // Palette index of each map cell, 0-63.
	Terrain   Terrain                            // Terrain generation data
	BgColors  []pixel.RGBA                       // Array of colors in bgpallete.png
	BgSprites []*pixel.Sprite                    // Array of Sprites from bgpallate.png
	pixels    []uint8                            // RGBA bytes for background
	player    *Player                            // Player struct
}

// Terrain holds all essential terrain data
type Terrain struct {
	perlin *perlin.Perlin
	seed   int64 // Random seed
	alpha  float64
	beta   float64
	n      int32
}

// Input holds data describing the player's active move state
type Input struct {
	Move         pixel.Vec
	DashHeld     bool
	DashReleased bool
}

// Initializes Game and Terrain structs
func initializeGame() *Game {
	Game := Game{
		Terrain: Terrain{
			seed:  rand.Int64(),
			alpha: 2, // How quickly finer noise layers fade
			beta:  2, // How much finer each layer gets
			n:     3, // Number of layers
		},
		pixels: make([]uint8, windowWidth*windowHeight*4),
	}
	Game.Terrain.perlin = perlin.NewPerlin(Game.Terrain.alpha, Game.Terrain.beta, Game.Terrain.n, Game.Terrain.seed)
	return &Game
}

// Loads an image as a pixel.Picture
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
	//	Initialize window
	cfg := opengl.WindowConfig{
		Title:  "Violetindigo",
		Bounds: pixel.R(0, 0, windowWidth*windowScale, windowHeight*windowScale),
		VSync:  true,
	}

	win, err := opengl.NewWindow(cfg)
	if err != nil {
		panic(err)
	}

	// Initialize Canvas(es)
	canvas := opengl.NewCanvas(pixel.R(0, 0, windowWidth, windowHeight))
	scene := opengl.NewCanvas(pixel.R(0, 0, windowWidth, windowHeight))

	bgpic, err := loadPicture("rsc/bgpallete.png")
	if err != nil {
		panic(err)
	}

	canvas.SetSmooth(false)
	scene.SetSmooth(false)

	Game := initializeGame()

	// Generate background

	Game.GenerateBackground(canvas, bgpic)

	// Initialize player
	pic, err := loadPicture("rsc/player.png")
	if err != nil {
		panic(err)
	}

	Game.player = NewPlayer(pic)

	// Initialize player aura
	Game.player.Aura = NewAura(maxRadius, 100)

	// Game loop
	last := time.Now()
	for !win.Closed() {
		win.Clear(color.Black)

		dt := min(time.Since(last).Seconds(), 0.05)
		last = time.Now()
		in := readInput(win)
		Game.player.Update(in, dt, Game)
		auraColor := Game.BgColors[int(Game.player.power()*63)]
		Game.player.Aura.Redraw(Game.player.radius(), auraColor, Game.Terrain.perlin)

		if in.DashHeld {
			Game.drawBackground(canvas)
		}
		mat := pixel.IM.Moved(canvas.Bounds().Center())
		canvas.Draw(scene, mat)
		Game.player.Aura.Draw(scene, Game.player.Pos)
		Game.player.Draw(scene, Game.BgColors)
		mat = mat.Scaled(pixel.ZV, windowScale)
		scene.Draw(win, mat)
		win.Update()
	}
}
func main() {
	opengl.Run(run)
}
