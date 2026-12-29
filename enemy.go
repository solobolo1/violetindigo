package main

import (
	"math"

	"github.com/gopxl/pixel/v2"
	"github.com/gopxl/pixel/v2/backends/opengl"
)

var enemyColor = pixel.RGB(1, 0.42, 0.20)

const minDist = 4 // How close an enemy must be to hurt the player
const rangeSlack = 5

const (
	chaseStop     = iota // Stops when it reaches the player
	chaseSwoop           // Swoops back and forth past the player
	chaseDistance        // Maintains a distance from the player
)

// Enemy is something the player can damage by dashing through it.
type Enemy struct {
	Body                 // Movement and position
	Life                 // Health and flash
	Sprite *pixel.Sprite // Pointer to Sprite struct
	Light  float64       // How much light the enemy gives the player on death
	Kind   EnemyKind     // Stats and behaviour for this type
	Reload float64
}

// EnemyKind is the stats and behaviour shared by every enemy of one type.
type EnemyKind struct {
	Health    float64
	Speed     float64
	Damage    float64
	Light     float64 // Light dropped on death
	Color     pixel.RGBA
	Chase     int // Movement pattern
	Range     float64
	ShotDelay float64
	ShotSpeed float64
}

var (
	moth = EnemyKind{
		Health:    10,
		Speed:     22,
		Damage:    0.05,
		Light:     100,
		Color:     enemyColor,
		Chase:     chaseSwoop,
		Range:     48,
		ShotDelay: 0,
		ShotSpeed: 0,
	}
	eye = EnemyKind{
		Health:    30,
		Speed:     20,
		Damage:    0.03,
		Light:     300,
		Color:     enemyColor,
		Chase:     chaseDistance,
		Range:     35,
		ShotDelay: 1.5,
		ShotSpeed: 45,
	}
)

// NewEnemy initializes a new Enemy struct.
func NewEnemy(pic pixel.Picture, pos pixel.Vec, kind EnemyKind) *Enemy {
	enemy := Enemy{
		Body: Body{
			Pos:    pos,
			Speed:  kind.Speed,
			Accel:  1,
			Facing: pixel.V(1, 0),
		},
		Kind:   kind,
		Sprite: pixel.NewSprite(pic, pic.Bounds()),
		Health: kind.Health,
		Light:  kind.Light,
	}
	return &enemy
}

// steer turns the enemy according to its kind and returns the direction to move in
func (e *Enemy) steer(dt float64, dir pixel.Vec) pixel.Vec {
	e.aim(dir, dt)

	switch e.Kind.Chase {
	case chaseStop:
		if dir.Len() < minDist {
			e.slowDown(dt)
			return pixel.ZV
		}
	case chaseDistance:
		gap := dir.Len() - e.Kind.Range
		if gap < -rangeSlack {
			return dir.Scaled(-1)
		}
		if gap < rangeSlack {
			e.slowDown(dt)
			return pixel.ZV
		}
	}
	return dir
}

func (e *Enemy) shoot(dt float64, toPlayer pixel.Vec, g *Game) {
	if e.Kind.ShotDelay == 0 {
		return
	}
	e.Reload = max(0, e.Reload-dt)
	if e.Reload > 0 || toPlayer.Len() > e.Kind.Range+2*rangeSlack {
		return
	}
	e.Reload = e.Kind.ShotDelay
	vel := toPlayer.Unit().Scaled(e.Kind.ShotSpeed)
	g.shots = append(g.shots, NewShot(e.Pos, vel, e.Kind.Damage, 2, e.Kind.Color))
}

func (g *Game) hurtPlayer(dmg float64) bool {
	if !g.player.hurt(dmg) {
		return false
	}
	g.popups = append(g.popups, NewPopup(g.player.Pos.Add(pixel.V(0, 4)), wholeNumber(dmg*100), playerHitPopup))
	return true
}

// Update advances the enemy by dt seconds.
func (e *Enemy) Update(dt float64, g *Game) {
	e.fadeFlash(dt)

	dir := g.player.Pos.Sub(e.Pos)
	e.move(e.steer(dt, dir), dt)
	e.shoot(dt, dir, g)

	if e.Pos.Sub(g.player.Pos).Len() < minDist {
		g.hurtPlayer(e.Kind.Damage)
	}
}

// Draw draws the enemy at its position on canvas.
func (e *Enemy) Draw(canvas *opengl.Canvas) {
	mat := pixel.IM
	mat = mat.Scaled(pixel.ZV, spriteScale).Rotated(pixel.ZV, e.Facing.Angle()+math.Pi/4).Moved(e.Body.Pos)

	tint := e.Kind.Color
	if e.Flash > 0 {
		tint = pixel.RGB(1, 1, 1)
	}

	e.Sprite.DrawColorMask(canvas, mat, tint)
}
