package main

import (
	//"fmt"

	_ "image/png"
	"math"

	"github.com/gopxl/pixel/v2"
	"github.com/gopxl/pixel/v2/backends/opengl"
)

type Player struct {
	Sprite *pixel.Sprite // Pointer to Sprite object

	Health     int     // Index to BgColors
	Brightness float64 // 0-1.0 Health value
	Power      float64 // power...

	Pos    pixel.Vec // Position vector
	Speed  float64   // Speed scalar
	Dir    pixel.Vec // Direction vector
	Accel  float64   // Acceleration scalar
	Facing pixel.Vec // Direction player is facing

	Charging   bool
	DashAccel  float64 // Dash Acceleration scalar
	DashCharge float64 // Dash charge distance
}

const turnSpeed = 4.0

func NewPlayer(pic pixel.Picture) *Player {
	Player := &Player{
		Sprite:     pixel.NewSprite(pic, pic.Bounds()),
		Pos:        pixel.V(windowWidth/2, windowHeight/2),
		Power:      0.01,
		Speed:      25,
		Accel:      1,
		Facing:     pixel.V(1, 0),
		DashAccel:  1.0,
		Health:     4,
		Brightness: 1.0,
	}
	return Player
}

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

func (player *Player) representHealth() {
	player.Health = int(player.Brightness * 63)
}

func (player *Player) drawDashHelper(canvas *opengl.Canvas) {
	nm := lockInFrame(player.Pos.Add(player.Facing.Scaled(player.DashCharge)))
	mat := pixel.IM.Moved(nm)

	player.Sprite.DrawColorMask(canvas, mat, pixel.Alpha(0.4))
}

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

func (player *Player) Update(in Input, dt float64) {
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

	if in.DashHeld {
		if player.Accel > 0.2 {
			player.Accel -= 0.6 * dt
		}

		if player.DashCharge < 30 {
			player.DashCharge += player.DashAccel * 0.1 * dt
			player.DashAccel += 60 * dt
			if player.Brightness > 0.1 {
				player.Brightness -= 0.1 * dt
			}
		}
	}

	if in.DashReleased {
		player.Pos = player.Pos.Add(player.Facing.Scaled(player.DashCharge))
		player.Accel = max(1, player.DashCharge/10)
		s := max(player.Dir.Len(), min(1, player.DashCharge/10))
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
	// if player.Dir.Len() > 0.01 {
	// 	player.Facing = player.Dir.Unit()
	// }

	player.Pos = player.Pos.Add(player.Dir.Scaled(player.Accel * player.Speed * dt))
	player.representHealth()
	player.Pos = lockInFrame(player.Pos)
}

func (player *Player) Draw(canvas *opengl.Canvas, colors []pixel.RGBA) {
	mat := pixel.IM
	mat = mat.Moved(player.Pos)
	if player.Charging {
		player.drawDashHelper(canvas)
	}
	player.Sprite.DrawColorMask(canvas, mat, colors[player.Health])
}
