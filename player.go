package main

import (
	//"fmt"
	_ "image/png"

	"github.com/gopxl/pixel/v2"
	"github.com/gopxl/pixel/v2/backends/opengl"
)

type Player struct {
	Sprite *pixel.Sprite // Pointer to Sprite object
	Mask   int           // Index into PLAYER_SHADER_MASKS

	Health     int     // Index to PLAYER_SPRITE_IMG
	Brightness float64 // 0-1.0 Health value
	Power      float64

	Pos   pixel.Vec // Position vector
	Speed float64   // Speed scalar
	Dir   pixel.Vec // Direction vector
	Accel float64   // Acceleration scalar

	DashAccel  float64 // Dash Acceleration scalar
	DashCharge float64 // Dash charge distance
}

func NewPlayer(pic pixel.Picture) *Player {
	Player := &Player{
		Sprite:     pixel.NewSprite(pic, pic.Bounds()),
		Pos:        pixel.V(WINDOW_WIDTH/2, WINDOW_HEIGHT/2),
		Power:      0.5,
		Speed:      25,
		Accel:      1,
		Mask:       0,
		DashAccel:  1.0,
		Health:     4,
		Brightness: 1.0,
	}
	return Player
}

func handleKeyboardMoveAction(win *opengl.Window, lock *uint8) {
	if win.JustPressed(pixel.KeyA) {
		*lock = *lock | 0b00000001
	}
	if win.JustPressed(pixel.KeyD) {
		*lock = *lock | 0b00000010
	}
	if win.JustPressed(pixel.KeyW) {
		*lock = *lock | 0b00000100
	}
	if win.JustPressed(pixel.KeyS) {
		*lock = *lock | 0b00001000
	}
	if win.JustReleased(pixel.KeyA) {
		*lock = *lock &^ 0b00000001
	}
	if win.JustReleased(pixel.KeyD) {
		*lock = *lock &^ 0b00000010
	}
	if win.JustReleased(pixel.KeyW) {
		*lock = *lock &^ 0b00000100
	}
	if win.JustReleased(pixel.KeyS) {
		*lock = *lock &^ 0b00001000
	}

	if win.Pressed(pixel.KeySpace) {
		*lock = *lock &^ 0b00100000
		*lock = *lock | 0b00010000
	}
	if win.JustReleased(pixel.KeySpace) {
		*lock = *lock &^ 0b00010000
		*lock = *lock | 0b00100000
	}

}

func lockInFrame(vec pixel.Vec) pixel.Vec {
	if vec.X > WINDOW_WIDTH {
		vec.X = WINDOW_WIDTH
	}
	if vec.X <= 0 {
		vec.X = 0
	}
	if vec.Y >= WINDOW_HEIGHT {
		vec.Y = WINDOW_HEIGHT
	}
	if vec.Y <= 0 {
		vec.Y = 0
	}
	return vec
}

func (player *Player) handleDash(dt float64, canvas *opengl.Canvas, Game *Game) {
	if *Game.KeyLock&0b00010000 != 0 { // Space is held
		if player.Accel > 0.2 {
			player.Accel -= 0.01
		}
		if player.Brightness > 0.1 {
			player.Brightness -= 0.1 * dt
		}

		player.DashCharge += player.DashAccel * 0.1 * dt

		player.Dir = player.Dir.Unit()

		player.drawDashHelper(canvas)
		player.DashAccel += 1
	}
	if *Game.KeyLock&0b00100000 != 0 { // Space is released
		player.Pos = player.Pos.Add(player.Dir.Scaled(player.DashCharge))

		player.Accel = player.DashCharge / 10

		player.DashAccel = 1.0
		player.DashCharge = 0.0

		*Game.KeyLock = *Game.KeyLock &^ 0b00100000
	}
}

func (player *Player) representHealth() {
	player.Health = int(player.Brightness * 63)
}

func (player *Player) drawDashHelper(canvas *opengl.Canvas) {
	nm := lockInFrame(player.Pos.Add(player.Dir.Scaled(player.DashCharge)))
	mat := pixel.IM.Moved(nm)

	player.Sprite.DrawColorMask(canvas, mat, pixel.Alpha(0.4))
}

func (player *Player) LogicalMove(win *opengl.Window, dt float64, canvas *opengl.Canvas, Game *Game) {
	if win.Pressed(pixel.KeyA) {
		if player.Dir.X > -1 {
			player.Dir.X -= 0.05
		}
	}
	if win.Pressed(pixel.KeyD) {
		if player.Dir.X < 1 {
			player.Dir.X += 0.05
		}
	}
	if win.Pressed(pixel.KeyW) {
		if player.Dir.Y < 1 {
			player.Dir.Y += 0.05
		}
	}
	if win.Pressed(pixel.KeyS) {
		if player.Dir.Y > -1 {
			player.Dir.Y -= 0.05
		}
	}
	handleKeyboardMoveAction(win, Game.KeyLock)
	if *Game.KeyLock&0b1111 == 0 { //Bottom 4 Bitflags (A, D, W, S, are released)
		player.Dir = player.Dir.Scaled(0.7)
		if player.Dir.Len() < 0.01 {
			player.Dir = pixel.ZV
		}
		player.Accel = 1
	}
	player.handleDash(dt, canvas, Game)
	if player.Accel <= 1.5 {
		player.Accel += 0.001
	}
	if player.Accel > 1.5 {
		player.Accel -= 0.005
	}
	player.Pos = player.Pos.Add(player.Dir.Scaled(player.Accel * player.Speed * dt))
	player.Pos = lockInFrame(player.Pos)
}

func (player *Player) Move(canvas *opengl.Canvas, Game *Game) {
	/*
		player.Mask++
		if player.Mask > 3 {
			player.Mask = 0
		}
	*/
	mat := pixel.IM
	mat = mat.Moved(player.Pos)
	player.representHealth()
	//player.Sprite.Draw(canvas, mat)

	player.Sprite.DrawColorMask(canvas, mat, Game.BgColors[player.Health])
}
