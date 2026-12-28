package main

import (
	//"fmt"

	_ "image/png"
	"math"

	"github.com/gopxl/pixel/v2"
	"github.com/gopxl/pixel/v2/backends/opengl"
)

type Player struct {
	Facing pixel.Vec // Aim direction, always magnitude = 1
	Dir    pixel.Vec // Current movement, 0 (still), 1 (fastest)
	Pos    pixel.Vec // Position vector

	Sprite *pixel.Sprite // Pointer to Sprite object

	Brightness int     // Pallette index for the player's color, set from Health
	Health     float64 // Remaining health, 0-1

	Aura     *Aura   // Pointer to Aura struct
	MaxLight float64 // How much total light the player can hold.
	Light    float64 // How much light the player currently has.

	Speed float64 // Base speed, in map cells per second
	Accel float64 // Speed multiplier, between 1-1.5, also chagned by Dash length.

	DashMax    float64 // Maximum dash distance
	DashAccel  float64 // How fast DashCharge grows, increases while charging
	DashCharge float64 // Dash distance so far in map cells

	Charging bool // Whether space is held
}

const turnSpeed = 4.0
const rBase = 5
const drainRangeOffset = 10
const maxRadius = rBase + 50

// radius returns the player's base radius in map cells from 5 to 55.
func (player *Player) radius() float64 {
	return math.Floor(rBase + player.power()*50)
}

// power returns how full the player's light is from 0 to 1.
func (player *Player) power() float64 {
	return min(1, player.Light/player.MaxLight)
}

// NewPlayer initializes a Player struct.
func NewPlayer(pic pixel.Picture) *Player {
	Player := &Player{
		Sprite:     pixel.NewSprite(pic, pic.Bounds()),
		Pos:        pixel.V(windowWidth/2, windowHeight/2),
		Speed:      25,
		Accel:      1,
		MaxLight:   20000,
		Light:      200,
		Facing:     pixel.V(1, 0),
		DashAccel:  1.0,
		Brightness: 0,
		Health:     1.0,
	}
	return Player
}

// lockInFrame locks the player within the window frame.
func lockInFrame(vec pixel.Vec) pixel.Vec {
	if vec.X > windowWidth {
		vec.X = windowWidth
	}
	if vec.X <= 0 {
		vec.X = 0
	}
	if vec.Y >= windowHeight {
		vec.Y = windowHeight
	}
	if vec.Y <= 0 {
		vec.Y = 0
	}
	return vec
}

// representHealth sets Brightness to the palette index matching Health.
func (player *Player) representHealth() {
	player.Brightness = int(player.Health * 63)
}

// drawDashHelper draws an opaque player sprite where the dash would land.
func (player *Player) drawDashHelper(canvas *opengl.Canvas) {
	nm := lockInFrame(player.Pos.Add(player.Facing.Scaled(player.DashCharge)))
	mat := pixel.IM.Moved(nm)

	player.Sprite.DrawColorMask(canvas, mat, pixel.Alpha(0.4))
}

// drainLightFromBG drains 'want' amount of light from the background of a given range around the player and returns how much it got.
func (g *Game) drainLightFromBG(want float64) float64 {
	drainRange := int(g.player.radius()) + drainRangeOffset

	totalLight := 0.0
	var cells []*float64

	px, py := int(g.player.Pos.X), int(g.player.Pos.Y)

	for x := max(0, px-drainRange); x <= min(windowWidth-1, px+drainRange); x++ {
		for y := max(0, py-drainRange); y <= min(windowHeight-1, py+drainRange); y++ {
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

	return taken
}

// readInput returns the movement and dash keys for this frame.
func readInput(win *opengl.Window) Input {
	i := Input{
		Move:         pixel.ZV,
		DashHeld:     false,
		DashReleased: false,
	}
	if win.Pressed(pixel.KeyA) {
		i.Move.X = -1
	}
	if win.Pressed(pixel.KeyD) {
		i.Move.X = 1
	}
	if win.Pressed(pixel.KeyW) {
		i.Move.Y = +1
	}
	if win.Pressed(pixel.KeyS) {
		i.Move.Y = -1
	}

	if win.Pressed(pixel.KeySpace) {
		i.DashReleased = false
		i.DashHeld = true
	}
	if win.JustReleased(pixel.KeySpace) {
		i.DashHeld = false
		i.DashReleased = true
	}
	return i
}

// Update advances the player by dt seconds, handling aiming, movement, dash charging and release, calling lockInFrame().
func (player *Player) Update(in Input, dt float64, g *Game) {
	if in.Move != pixel.ZV {
		diff := math.Remainder(in.Move.Angle()-player.Facing.Angle(), 2*math.Pi)
		step := turnSpeed * dt
		player.Facing = player.Facing.Rotated(max(-step, min(step, diff)))
	}

	if in.Move == pixel.ZV {
		player.Dir = player.Dir.Scaled(math.Pow(0.7, dt*60))
		if player.Dir.Len() < 0.01 {
			player.Dir = pixel.ZV
		}
		player.Accel = max(1, player.Accel)
	}

	if in.DashHeld && !player.Charging {
		player.DashMax = player.radius() + 5
	}

	if in.DashHeld {
		if player.Accel > 0.2 {
			player.Accel -= 0.6 * dt
		}

		if player.DashCharge < player.DashMax {
			want := player.DashAccel * 0.1 * dt * lightPerCell
			got := g.drainLightFromBG(want)
			if got < want { // Not enough light in background, so take the rest from aura
				fromAura := min(want-got, player.Light)
				player.Light -= fromAura
				got += fromAura

			}
			player.DashCharge += got / lightPerCell
			if got > 0 {
				player.DashAccel += 60 * dt
			}
		}
	}

	if in.DashReleased {
		player.Pos = player.Pos.Add(player.Facing.Scaled(player.DashCharge))
		player.Accel = max(1, min(3, player.DashCharge/4))
		s := max(player.Dir.Len(), min(1, player.DashCharge/4))
		player.Dir = player.Facing.Scaled(s)

		player.DashAccel = 1.0
		player.DashCharge = 0.0
	}

	player.Charging = in.DashHeld

	if player.Accel <= 1.5 {
		player.Accel += 0.06 * dt
	}
	if player.Accel > 1.5 {
		player.Accel -= 0.3 * dt
	}
	if in.Move != pixel.ZV {
		player.Dir = player.Dir.Add(in.Move.Unit().Scaled(3 * dt))
	}
	if player.Dir.Len() > 1 {
		player.Dir = player.Dir.Unit()
	}

	player.Pos = player.Pos.Add(player.Dir.Scaled(player.Accel * player.Speed * dt))
	player.representHealth()
	player.Pos = lockInFrame(player.Pos)
}

// Draw draws the player, calling drawDashhelper() while charging.
func (player *Player) Draw(canvas *opengl.Canvas, colors []pixel.RGBA) {
	mat := pixel.IM
	mat = mat.Moved(player.Pos)
	if player.Charging {
		player.drawDashHelper(canvas)
	}
	player.Sprite.DrawColorMask(canvas, mat, colors[player.Brightness])
}
