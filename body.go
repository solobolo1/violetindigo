package main

import (
	"math"

	"github.com/gopxl/pixel/v2"
)

// Body is anything that moves in the game.
type Body struct {
	Pos, Dir, Facing pixel.Vec
	Speed, Accel     float64
}

// aim turns the body towards the given direction dir.
func (b *Body) aim(dir pixel.Vec, dt float64) {
	diff := math.Remainder(dir.Angle()-b.Facing.Angle(), 2*math.Pi)
	step := turnSpeed * dt
	b.Facing = b.Facing.Rotated(max(-step, min(step, diff)))
}

// slowDown fades the body's movement to a stop and brings Accel back to atleast 1.
func (b *Body) slowDown(dt float64) {
	b.Dir = b.Dir.Scaled(math.Pow(0.7, dt*60))
	if b.Dir.Len() < 0.01 {
		b.Dir = pixel.ZV
	}
	b.Accel = max(1, b.Accel)
}

// move moves the body in a given direction, locking them in the frame.
func (b *Body) move(dir pixel.Vec, dt float64) {
	if b.Accel <= 1.5 {
		b.Accel += 0.06 * dt
	}
	if b.Accel > 1.5 {
		b.Accel -= 0.3 * dt
	}
	if dir != pixel.ZV {
		b.Dir = b.Dir.Add(dir.Unit().Scaled(3 * dt))
	}
	if b.Dir.Len() > 1 {
		b.Dir = b.Dir.Unit()
	}

	b.Pos = b.Pos.Add(b.Dir.Scaled(b.Accel * b.Speed * dt))
	b.Pos = lockInFrame(b.Pos)
}
