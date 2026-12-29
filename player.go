package main

import (
	//"fmt"

	_ "image/png"
	"math"
	"slices"

	"github.com/gopxl/pixel/v2"
	"github.com/gopxl/pixel/v2/backends/opengl"
)

const turnSpeed = 4.0       // Radians/s
const rBase = 5             // Dash range with no light in cells
const drainRangeOffset = 10 // How far past the aura light is drained, in map cells
const maxRadius = rBase + 50
const lightPerHP = 8000 // Light gained by burning a full health bar
const minHealth = 0.1   // Charging can't take health below this
const hitRange = 4      // How close a dash must pass to hit, in map cells

const dashBoost = 4 // Cells of dash per 1x of speed (higher is weaker)

var hurtColor = pixel.RGB(1, 0.25, 0.25)

// Player is the character the user controls. Light sets the size and color of their aura and how far they can dash.
type Player struct {
	Body // Position and movement
	Life // Health and flash

	Sprite *pixel.Sprite // Pointer to Sprite object

	Brightness  int     // palette index for the player's color, set from Health
	Aura        *Aura   // Pointer to Aura struct
	MaxLight    float64 // How much total light the player can hold.
	Light       float64 // How much light the player currently has.
	absorbShare float64 // How much light the player absorbs from killing an enemy.

	DashMax    float64 // Maximum dash distance
	DashAccel  float64 // How fast DashCharge grows, increases while charging
	DashCharge float64 // Dash distance so far in map cells
	Immune     float64 // Seconds left during which the player can't be hurt

	DashVel    pixel.Vec // Direction and speed of current dash
	DashTime   float64   // Seconds left in the dash
	DashDamage float64   // Damage the current dash deals
	dashHit    []*Enemy  // Enemies already hit by this dash

	Charging bool // Whether space is held
}

// NewPlayer initializes a Player struct.
func NewPlayer(pic pixel.Picture) *Player {
	player := Player{
		Sprite: pixel.NewSprite(pic, pic.Bounds()),
		Body: Body{
			Pos:    pixel.V(worldWidth/2, worldHeight/2),
			Speed:  25,
			Accel:  1,
			Facing: pixel.V(1, 0),
		},
		MaxLight:    20000,
		Light:       2000,
		DashAccel:   1.0,
		Health:      1.0,
		Brightness:  63,
		absorbShare: 0.05,
	}
	return &player
}

// radius returns the player's base radius in map cells from 0 to 55.
func (p *Player) radius() float64 {
	return math.Floor(p.power() * 55)
}

// power returns how full the player's light is from 0 to 1.
func (p *Player) power() float64 {
	return min(1, p.Light/p.MaxLight)
}

// lockInFrame returns vec clamped to the bounds of the map.
func lockInFrame(vec pixel.Vec) pixel.Vec {
	if vec.X > worldWidth {
		vec.X = worldWidth
	}
	if vec.X <= 0 {
		vec.X = 0
	}
	if vec.Y >= worldHeight {
		vec.Y = worldHeight
	}
	if vec.Y <= 0 {
		vec.Y = 0
	}
	return vec
}

// representHealth sets Brightness to the palette index matching Health.
func (p *Player) representHealth() {
	p.Brightness = 35 + int(p.Health*21)
}

// drawDashHelper draws a faded player sprite where the dash would land.
func (p *Player) drawDashHelper(canvas *opengl.Canvas) {
	nm := lockInFrame(p.Pos.Add(p.Facing.Scaled(p.DashCharge)))
	mat := pixel.IM.Scaled(pixel.ZV, spriteScale).Rotated(pixel.ZV, p.Facing.Angle()).Moved(nm)

	p.Sprite.DrawColorMask(canvas, mat, pixel.Alpha(0.4))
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

// charge charges the player's dash, slowing the player down and draining light.
func (p *Player) charge(dt float64, g *Game) {
	if !p.Charging {
		p.DashMax = p.radius() + 5
	}

	if p.Accel > 0.2 {
		p.Accel -= 0.6 * dt
	}

	if p.DashCharge < p.DashMax {
		want := p.DashAccel * 0.1 * dt * lightPerCell
		got := p.gatherLight(want, g)
		p.DashCharge += got / lightPerCell
		if got > 0 {
			p.DashAccel += 60 * dt
		}
	}
}

// gatherLight takes up to want light from the ground, then the aura, then the player's health and returns how much it got.
func (p *Player) gatherLight(want float64, g *Game) float64 {
	got := g.drainLightFromBG(p.Pos, int(p.radius())+drainRangeOffset, want)
	if got < want { // Not enough light in background, so take the rest from aura
		available := max(0, p.Health-minHealth) * lightPerHP
		fromHealth := min(want-got, available)
		p.Health -= fromHealth / lightPerHP
		got += fromHealth
	}
	return got
}

// loseLight takes up to want light from the player's aura and returns how much it took.
func (p *Player) loseLight(want float64) float64 {
	taken := min(want, p.Light)
	p.Light -= taken
	return taken
}

// hitEnemies damages every enemy near the line from start to end, then removes defeated ones, adding their light to the player.
func (g *Game) hitEnemies(start, end pixel.Vec, dmg float64) {
	gained := 0.0
	for _, e := range g.enemies {
		if slices.Contains(g.player.dashHit, e) {
			continue // Already hit by this dash
		}
		if distToSegment(e.Pos, start, end) > hitRange {
			continue
		}
		g.player.dashHit = append(g.player.dashHit, e)
		if dmg > 0.5 {
			g.popups = append(g.popups, NewPopup(e.Pos.Add(pixel.V(0, 4)), wholeNumber(dmg), enemyHitPopup))
		}
		e.damage(dmg)
		if e.isDead() {
			absorbed := e.Light * g.player.absorbShare
			gained += absorbed
			g.addLightToBG(e.Pos, e.Light-absorbed)
			g.popups = append(g.popups, NewPopup(e.Pos.Add(pixel.V(0, 8)), wholeNumber(absorbed), rewardPopup))
		}
	}
	g.enemies = slices.DeleteFunc(g.enemies, func(e *Enemy) bool { return e.isDead() })
	g.player.Light = min(g.player.MaxLight, g.player.Light+gained)
}

// hurt damages the player while maintaining a 0.8s window of immunity and reports whether the hit landed.
func (p *Player) hurt(dmg float64) bool {
	if p.Immune > 0 {
		return false
	}
	p.damage(dmg)
	p.Immune = 0.8
	return true
}

// dash moves the player along the current dash, hitting enemies in path.
func (p *Player) dash(dt float64, g *Game) {
	step := min(dt, p.DashTime)
	start := p.Pos
	p.Pos = lockInFrame(p.Pos.Add(p.DashVel.Scaled(step)))
	g.hitEnemies(start, p.Pos, p.DashDamage)
	p.DashTime -= step

	if p.DashTime <= 0 {
		p.Accel = max(1, min(3, p.DashDamage/dashBoost))
		s := max(p.Dir.Len(), min(1, p.DashDamage/4))
		p.Dir = p.Facing.Scaled(s)
	}
}

// startDash starts a dash using the current charge.
func (p *Player) startDash() {
	if p.DashCharge <= 0 {
		return
	}

	speed := max(100, p.DashCharge/0.15)
	p.DashVel = p.Facing.Scaled(speed)
	p.DashTime = p.DashCharge / speed
	p.DashDamage = p.DashCharge
	p.dashHit = nil

	p.Immune = max(p.Immune, p.DashTime+min(0.5, p.DashCharge*0.05))
	p.DashAccel = 1.0
	p.DashCharge = 0.0
}

// Update advances the player by dt seconds, handling aiming, movement, dash charging and release.
func (p *Player) Update(in Input, dt float64, g *Game) {
	p.fadeFlash(dt)
	p.Immune = max(0, p.Immune-dt)
	if p.DashTime > 0 {
		p.dash(dt, g)
		return
	}
	if in.Move != pixel.ZV {
		p.aim(in.Move, dt)
	} else {
		p.slowDown(dt)
	}

	if in.DashHeld {
		p.charge(dt, g)
	}
	if in.DashReleased {
		p.startDash()
	}
	p.Charging = in.DashHeld

	p.move(in.Move, dt)
	p.representHealth()
}

// Draw draws the player, calling drawDashhelper() while charging.
func (p *Player) Draw(canvas *opengl.Canvas, colors []pixel.RGBA) {
	mat := pixel.IM.Scaled(pixel.ZV, spriteScale).Rotated(pixel.ZV, p.Facing.Angle()).Moved(p.Pos)

	tint := colors[p.Brightness]
	if p.Flash > 0 {
		tint = hurtColor
	}

	if p.Charging {
		p.drawDashHelper(canvas)
	}

	p.Sprite.DrawColorMask(canvas, mat, tint)
}
