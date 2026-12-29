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

const viewWidth = 128 // Width of the visible area in cells
const viewHeight = 96 // Height of the visible area in cells

const worldWidth = 512  // Width of the whole map in cells
const worldHeight = 384 // Height of the whole map in cells

const windowScale = 8   // Window pixels per map cell
const sceneScale = 4    // Scene pixels per map cell
const spriteScale = 0.5 // Map cells per sprite pixel

var auraDim = pixel.RGB(0.42, 0.30, 0.85)
var auraBright = pixel.RGB(0.72, 0.58, 1.0)

// Game holds all essential gameplay data
type Game struct {
	BG        [worldWidth][worldHeight]float64 // Palette index of each map cell, 0-63.
	Terrain   Terrain                          // Terrain generation data
	BgColors  []pixel.RGBA                     // Array of colors in bgpallete.png
	pixels    []uint8                          // RGBA bytes for background
	player    *Player                          // Player struct
	enemies   []*Enemy                         // Array of enemies
	popups    []*Popup                         // Array of popups
	cam       *Camera                          // Pointer to Camera
	bgChanged bool                             // True if the background has been updated
	shots     []*Shot                          // Array of shots (projectiles)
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

// Camera is the point in the world that the view is centered on.
type Camera struct {
	Pos pixel.Vec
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
		pixels: make([]uint8, worldWidth*worldHeight*4),
		cam: &Camera{
			Pos: pixel.ZV,
		},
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

// follow advances the Camera towards target at followSpeed
func (c *Camera) follow(followSpeed float64, dt float64, target pixel.Vec) {
	t := 1 - math.Exp(-followSpeed*dt)
	c.Pos = c.Pos.Add(target.Sub(c.Pos).Scaled(t))

	c.Pos.X = max(viewWidth/2, min(worldWidth-viewWidth/2, c.Pos.X))
	c.Pos.Y = max(viewHeight/2, min(worldHeight-viewHeight/2, c.Pos.Y))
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
		Bounds: pixel.R(0, 0, viewWidth*windowScale, viewHeight*windowScale),
		VSync:  true,
	}

	win, err := opengl.NewWindow(cfg)
	if err != nil {
		panic(err)
	}

	// Initialize Canvas(es)
	canvas := opengl.NewCanvas(pixel.R(0, 0, worldWidth, worldHeight))
	scene := opengl.NewCanvas(pixel.R(0, 0, viewWidth*sceneScale, viewHeight*sceneScale))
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
	Game.cam.Pos = Game.player.Pos

	// Initialize player aura
	Game.player.Aura = NewAura(maxRadius, 100)

	// Initialize enemy
	pic, err = loadPicture("rsc/eye.png")
	if err != nil {
		panic(err)
	}
	testEnemy := NewEnemy(pic, pixel.V(50, 50), eye)
	Game.enemies = append(Game.enemies, testEnemy)

	// Game loop
	last := time.Now()
	for !win.Closed() {
		win.Clear(color.Black)

		dt := min(time.Since(last).Seconds(), 0.05)
		last = time.Now()

		in := readInput(win)
		Game.player.Update(in, dt, Game)
		Game.cam.follow(5, dt, Game.player.Pos)

		for _, e := range Game.enemies {
			e.Update(dt, Game)
		}

		for _, s := range Game.shots {
			s.Update(dt, Game)
		}
		Game.shots = slices.DeleteFunc(Game.shots, func(s *Shot) bool {
			return s.Time <= 0
		})

		for _, p := range Game.popups {
			p.Update(dt)
		}

		Game.popups = slices.DeleteFunc(Game.popups, func(p *Popup) bool { return p.Time <= 0 })

		t := math.Floor(Game.player.power()*63) / 63
		auraColor := auraDim.Scaled(1 - t).Add(auraBright.Scaled(t))
		Game.player.Aura.Redraw(Game.player.radius(), auraColor, Game.Terrain.perlin)

		if Game.bgChanged {
			Game.drawBackground(canvas)
			Game.bgChanged = false
		}

		// Point the scene at the camera
		center := pixel.V(viewWidth/2, viewHeight/2)
		scene.SetMatrix(pixel.IM.Moved(center.Sub(Game.cam.Pos)).Scaled(pixel.ZV, sceneScale))

		bgMat := pixel.IM.Moved(canvas.Bounds().Center())
		canvas.Draw(scene, bgMat)

		Game.player.Aura.Draw(scene, Game.player.Body.Pos)
		for _, e := range Game.enemies {
			e.Draw(scene)
		}

		for _, s := range Game.shots {
			s.Draw(scene)
		}

		Game.player.Draw(scene, Game.BgColors)

		for _, p := range Game.popups {
			p.Draw(scene, Game.cam.Pos)
		}

		sceneMat := pixel.IM.Scaled(pixel.ZV, windowScale/sceneScale).Moved(win.Bounds().Center())
		scene.Draw(win, sceneMat)

		win.Update()
	}
}
func main() {
	opengl.Run(run)
}
