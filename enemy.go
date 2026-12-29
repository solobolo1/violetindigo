package main

import (
	"math"

	"github.com/gopxl/pixel/v2"
	"github.com/gopxl/pixel/v2/backends/opengl"
)

var enemyColor = pixel.RGB(1, 0.42, 0.20)

const minDist = 4 // How close an enemy must be to hurt the player

const (
	chaseStop  = iota // Stops when it reaches the player
	chaseSwoop        // Swoops back and forth past the player
)

// Enemy is something the player can damage by dashing through it.
type Enemy struct {
	Body                    // Movement and position
	Life                    // Health and flash
	Sprite    *pixel.Sprite // Pointer to Sprite struct
	Light     float64       // How much light the enemy gives the player on death
	chaseKind int           // How the enemy chases the player
	Damage    float64       // How much damage the enemy does to the player
}

// NewEnemy initializes a new Enemy struct.
func NewEnemy(pic pixel.Picture, pos pixel.Vec, l float64, chaseKind int) *Enemy {
	enemy := Enemy{
		Body: Body{
			Pos:    pos,
			Speed:  22,
			Accel:  1,
			Facing: pixel.V(1, 0),
		},
		Sprite:    pixel.NewSprite(pic, pic.Bounds()),
		Health:    100,
		Light:     l,
		chaseKind: chaseKind,
		Damage:    0.1,
	}
	return &enemy
}

// chase decides the kind of movement pattern, by kind, for the enemy to chase the player.
func (e *Enemy) chase(dt float64, dir pixel.Vec, kind int) pixel.Vec {
	switch kind {
	case chaseStop:
		if dir.Len() < minDist {
			e.slowDown(dt)
			dir = pixel.ZV
		} else {
			e.aim(dir, dt)
		}
	case chaseSwoop:
		e.aim(dir, dt)
	}
	return dir
}

// Update advances the enemy by dt seconds.
func (e *Enemy) Update(dt float64, g *Game) {
	e.fadeFlash(dt)
	dir := g.player.Pos.Sub(e.Pos)

	dir = e.chase(dt, dir, e.chaseKind)
	e.move(dir, dt)

	if e.Pos.Sub(g.player.Pos).Len() < minDist && g.player.hurt(e.Damage) {
		g.popups = append(g.popups, NewPopup(g.player.Pos.Add(pixel.V(0, 4)), wholeNumber(e.Damage*100), playerHitPopup))
	}
}

// Draw draws the enemy at its position on canvas.
func (e *Enemy) Draw(canvas *opengl.Canvas) {
	mat := pixel.IM
	mat = mat.Scaled(pixel.ZV, spriteScale).Rotated(pixel.ZV, e.Facing.Angle()+math.Pi/4).Moved(e.Body.Pos)

	tint := enemyColor
	if e.Flash > 0 {
		tint = pixel.RGB(1, 1, 1)
	}

	e.Sprite.DrawColorMask(canvas, mat, tint)
}
