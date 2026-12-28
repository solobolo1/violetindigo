package main

import (
	"github.com/gopxl/pixel/v2"
	"github.com/gopxl/pixel/v2/backends/opengl"
)

var enemyColor = pixel.RGB(1, 0.42, 0.20)

// Enemy is something the player can damage by dashing through it.
type Enemy struct {
	Body                 // Movement and position
	Sprite *pixel.Sprite // Pointer to Sprite struct.
	Health float64       // Remaining health in map cells.
	Light  float64       // How much light the enemy gives the player on death.
}

// NewEnemy initializes a new Enemy struct.
func NewEnemy(pic pixel.Picture, pos pixel.Vec, l float64) *Enemy {
	enemy := Enemy{
		Body: Body{
			Pos:    pos,
			Speed:  25,
			Accel:  1,
			Facing: pixel.V(1, 0),
		},
		Sprite: pixel.NewSprite(pic, pic.Bounds()),
		Health: 10,
		Light:  l,
	}
	return &enemy
}

func (e *Enemy) damage(dmg float64) {
	e.Health -= dmg
}

// isDead reports whether the enemy has no health left.
func (e *Enemy) isDead() bool {
	return e.Health <= 0
}

// Draw draws the enemy at its position on canvas.
func (e *Enemy) Draw(canvas *opengl.Canvas) {
	mat := pixel.IM
	mat = mat.Moved(e.Body.Pos)

	e.Sprite.DrawColorMask(canvas, mat, enemyColor)
}
