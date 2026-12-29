package main

import (
	"github.com/gopxl/pixel/v2"
	"github.com/gopxl/pixel/v2/backends/opengl"
	"github.com/gopxl/pixel/v2/ext/imdraw"
)

// Shot is a projectile that is fired in a given direction, doing damage on contact with a Body.
type Shot struct {
	Pos    pixel.Vec
	Vel    pixel.Vec
	Damage float64
	Time   float64
	Color  pixel.RGBA
}

const shotHitRange = 3

// NewShot returns a pointer to a new Shot given its inputs.
func NewShot(pos pixel.Vec, vel pixel.Vec, dmg float64, t float64, c pixel.RGBA) *Shot {
	shot := Shot{
		Pos:    pos,
		Vel:    vel,
		Damage: dmg,
		Time:   t,
		Color:  c,
	}
	return &shot
}

// Update moves the shot and hurts the player if it reaches them.
func (s *Shot) Update(dt float64, g *Game) {
	s.Pos = s.Pos.Add(s.Vel.Scaled(dt))
	s.Time -= dt
	if s.Pos.Sub(g.player.Pos).Len() < shotHitRange && g.hurtPlayer(s.Damage) {
		s.Time = 0
	}
}

// Draw draws the shot as a small circle.
func (s *Shot) Draw(canvas *opengl.Canvas) {
	imd := imdraw.New(nil)
	imd.Color = s.Color
	imd.Push(s.Pos)
	imd.Circle(1, 0)
	imd.Draw(canvas)
}
