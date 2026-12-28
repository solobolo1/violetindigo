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

	Brightness int     // palette index for the player's color, set from Health
	Health     float64 // Remaining health, 0-1

	Aura     *Aura   // Pointer to Aura struct
	MaxLight float64 // How much total light the player can hold.
	Light    float64 // How much light the player currently has.

	Speed float64 // Base speed, in map cells per second
	Accel float64 // Speed multiplier, ~0.2 while charging, up to 3 after a dash

	DashMax    float64 // Maximum dash distance
	DashAccel  float64 // How fast DashCharge grows, increases while charging
	DashCharge float64 // Dash distance so far in map cells

	Charging bool // Whether space is held
}

const turnSpeed = 4.0
const rBase = 5
const drainRangeOffset = 10
const maxRadius = rBase + 50
const lightPerHP = 8000
const minHealth = 0.1

// radius returns the player's base radius in map cells from 5 to 55.
func (player *Player) radius() float64 {
	return math.Floor(player.power() * 55)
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
		Light:      2000,
		Facing:     pixel.V(1, 0),
		DashAccel:  1.0,
		Health:     1.0,
		Brightness: 63,
	}
	return Player
}

// lockInFrame returns vec clamped to the bounds of the map.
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
	player.Brightness = 35 + int(player.Health*21)
}

// drawDashHelper draws a faded player sprite where the dash would land.
func (player *Player) drawDashHelper(canvas *opengl.Canvas) {
	nm := lockInFrame(player.Pos.Add(player.Facing.Scaled(player.DashCharge)))
	mat := pixel.IM.Moved(nm)

	player.Sprite.DrawColorMask(canvas, mat, pixel.Alpha(0.4))
}

// drainLightFromBG takes up to 'want' amount of light from the cells within drainRange of pos and returns how much it got.
func (g *Game) drainLightFromBG(pos pixel.Vec, drainRange int, want float64) float64 {
	totalLight := 0.0
	var cells []*float64

	px, py := int(pos.X), int(pos.Y)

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

// aim turns the player towards the given direction dir.
func (player *Player) aim(dir pixel.Vec, dt float64) {
	diff := math.Remainder(dir.Angle()-player.Facing.Angle(), 2*math.Pi)
	step := turnSpeed * dt
	player.Facing = player.Facing.Rotated(max(-step, min(step, diff)))
}

// slowDown fades the player's movement to a stop and brings Accel back to atleast 1.
func (player *Player) slowDown(dt float64) {
	player.Dir = player.Dir.Scaled(math.Pow(0.7, dt*60))
	if player.Dir.Len() < 0.01 {
		player.Dir = pixel.ZV
	}
	player.Accel = max(1, player.Accel)
}

// charge charges the player's dash, slowing the player down and draining light.
func (player *Player) charge(dt float64, g *Game) {
	if !player.Charging {
		player.DashMax = player.radius() + 5
	}

	if player.Accel > 0.2 {
		player.Accel -= 0.6 * dt
	}

	if player.DashCharge < player.DashMax {
		want := player.DashAccel * 0.1 * dt * lightPerCell
		got := player.gatherLight(want, g)
		player.DashCharge += got / lightPerCell
		if got > 0 {
			player.DashAccel += 60 * dt
		}
	}
}

// gatherLight takes up to want light from the ground, then the aura, then the player's health and returns how much it got.
func (player *Player) gatherLight(want float64, g *Game) float64 {
	got := g.drainLightFromBG(player.Pos, int(player.radius())+drainRangeOffset, want)
	if got < want { // Not enough light in background, so take the rest from aura
		fromAura := min(want-got, player.Light)
		player.Light -= fromAura
		got += fromAura
		if got < want { // Not enough light in aura, so take from player
			available := max(0, player.Health-minHealth) * lightPerHP
			fromHealth := min(want-got, available)
			player.Health -= fromHealth / lightPerHP
			got += fromHealth

		}
	}

	return got
}

// releaseDash executes the player's dash, only called after charging.
func (player *Player) releaseDash() {
	player.Pos = player.Pos.Add(player.Facing.Scaled(player.DashCharge))
	player.Accel = max(1, min(3, player.DashCharge/4))
	s := max(player.Dir.Len(), min(1, player.DashCharge/4))
	player.Dir = player.Facing.Scaled(s)

	player.DashAccel = 1.0
	player.DashCharge = 0.0
}

// move moves the player in a given direction, locking them in the frame.
func (player *Player) move(dir pixel.Vec, dt float64) {
	if player.Accel <= 1.5 {
		player.Accel += 0.06 * dt
	}
	if player.Accel > 1.5 {
		player.Accel -= 0.3 * dt
	}
	if dir != pixel.ZV {
		player.Dir = player.Dir.Add(dir.Unit().Scaled(3 * dt))
	}
	if player.Dir.Len() > 1 {
		player.Dir = player.Dir.Unit()
	}

	player.Pos = player.Pos.Add(player.Dir.Scaled(player.Accel * player.Speed * dt))
	player.Pos = lockInFrame(player.Pos)
}

// Update advances the player by dt seconds, handling aiming, movement, dash charging and release.
func (player *Player) Update(in Input, dt float64, g *Game) {
	if in.Move != pixel.ZV {
		player.aim(in.Move, dt)
	} else {
		player.slowDown(dt)
	}

	if in.DashHeld {
		player.charge(dt, g)
	}
	if in.DashReleased {
		player.releaseDash()
	}
	player.Charging = in.DashHeld

	player.move(in.Move, dt)
	player.representHealth()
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
