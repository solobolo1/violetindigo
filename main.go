package main

import (
	"fmt"
	"image"
	"math"
	"math/rand/v2"
	"os"
	"slices"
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
const sceneScale = 4
const spriteScale = 0.5

var auraDim = pixel.RGB(0.42, 0.30, 0.85)
var auraBright = pixel.RGB(0.72, 0.58, 1.0)

// Game holds all essential gameplay data
type Game struct {
	BG       [windowWidth][windowHeight]float64 // Palette index of each map cell, 0-63.
	Terrain  Terrain                            // Terrain generation data
	BgColors []pixel.RGBA                       // Array of colors in bgpallete.png
	pixels   []uint8                            // RGBA bytes for background
	player   *Player                            // Player struct
	enemies  []*Enemy                           // Array of enemies
	popups   []*Popup                           // Array of popups
}

// Terrain holds all essential terrain data
type Terrain struct {
	perlin *perlin.Perlin
	seed   int64   // Random seed
	alpha  float64 // How quickly finer noise layers fade
	beta   float64 // How much finer each layer gets
	n      int32   // Number of layers
}

// Input holds what the user is asking for at this frame.
type Input struct {
	Move         pixel.Vec
	DashHeld     bool
	DashReleased bool
}

// NewGame returns a new Game with randomly seeded terrain.
func NewGame() *Game {
	game := Game{
		Terrain: Terrain{
			seed:  rand.Int64(),
			alpha: 2,
			beta:  2,
			n:     3,
		},
		pixels: make([]uint8, windowWidth*windowHeight*4),
	}
	game.Terrain.perlin = perlin.NewPerlin(game.Terrain.alpha, game.Terrain.beta, game.Terrain.n, game.Terrain.seed)
	return &game
}

// loadPicture loads the image at path.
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

// distToSegment returns the distance from p to the line from a to b.
func distToSegment(p, a, b pixel.Vec) float64 {
	ab := b.Sub(a)
	lenSq := ab.Dot(ab)
	if lenSq == 0 {
		return p.Sub(a).Len()
	}
	t := max(0, min(1, p.Sub(a).Dot(ab)/lenSq))
	return p.Sub(a.Add(ab.Scaled(t))).Len()
}

// wholeNumber returns float64 x as a whole number string.
func wholeNumber(x float64) string {
	return fmt.Sprintf("%.0f", x)
}

// run opens the window, sets up the game and runs the main loop.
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
	scene := opengl.NewCanvas(pixel.R(0, 0, windowWidth*sceneScale, windowHeight*sceneScale))
	scene.SetMatrix(pixel.IM.Scaled(pixel.ZV, sceneScale))

	bgpic, err := loadPicture("rsc/bgpallete.png")
	if err != nil {
		panic(err)
	}

	canvas.SetSmooth(false)
	scene.SetSmooth(false)

	Game := NewGame()

	// Generate background

	Game.GenerateBackground(canvas, bgpic)

	// Initialize player
	pic, err := loadPicture("rsc/player2xmouth.png")
	if err != nil {
		panic(err)
	}

	Game.player = NewPlayer(pic)

	// Initialize player aura
	Game.player.Aura = NewAura(maxRadius, 100)

	// Initialize enemy
	pic, err = loadPicture("rsc/moth.png")
	if err != nil {
		panic(err)
	}
	testEnemy := NewEnemy(pic, pixel.V(50, 50), 1000, chaseSwoop)
	Game.enemies = append(Game.enemies, testEnemy)

	// Game loop
	last := time.Now()
	for !win.Closed() {
		win.Clear(color.Black)

		dt := min(time.Since(last).Seconds(), 0.05)
		last = time.Now()

		in := readInput(win)
		Game.player.Update(in, dt, Game)

		for _, e := range Game.enemies {
			e.Update(dt, Game)
		}

		for _, p := range Game.popups {
			p.Update(dt)
		}
		Game.popups = slices.DeleteFunc(Game.popups, func(p *Popup) bool { return p.Time <= 0 })

		t := math.Floor(Game.player.power()*63) / 63
		auraColor := auraDim.Scaled(1 - t).Add(auraBright.Scaled(t))
		Game.player.Aura.Redraw(Game.player.radius(), auraColor, Game.Terrain.perlin)

		if in.DashHeld {
			Game.drawBackground(canvas)
		}

		bgMat := pixel.IM.Moved(canvas.Bounds().Center())
		canvas.Draw(scene, bgMat)

		Game.player.Aura.Draw(scene, Game.player.Body.Pos)
		for _, e := range Game.enemies {
			e.Draw(scene)
		}
		Game.player.Draw(scene, Game.BgColors)

		for _, p := range Game.popups {
			p.Draw(scene)
		}

		sceneMat := pixel.IM.Scaled(pixel.ZV, windowScale/sceneScale).Moved(win.Bounds().Center())
		scene.Draw(win, sceneMat)

		win.Update()
	}
}
func main() {
	opengl.Run(run)
}
