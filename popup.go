package main

import (
	"math"

	"github.com/gopxl/pixel/v2"
	"github.com/gopxl/pixel/v2/backends/opengl"
	"github.com/gopxl/pixel/v2/ext/text"
)

// Popup is a short bit of text that fades from the screen.
type Popup struct {
	Pos   pixel.Vec  // Position on screen in map cells
	Time  float64    // Seconds left on screen
	txt   *text.Text // Pointer ot Text object
	style PopupStyle
}

// PopupStyle is how a of popup looks and moves.
type PopupStyle struct {
	Time   float64
	Speed  float64 // Map cells per second
	Color  pixel.RGBA
	Prefix string // Written before text
}

// NewPopup creates the text, writes the content and sets Time.
func NewPopup(pos pixel.Vec, str string, style PopupStyle) *Popup {
	popup := Popup{
		Pos:   pos,
		Time:  style.Time,
		style: style,
		txt:   text.New(pixel.ZV, text.Atlas7x13),
	}

	popup.txt.WriteString(popup.style.Prefix + str)

	return &popup
}

var (
	enemyHitPopup = PopupStyle{
		Time:   0.6,
		Speed:  12,
		Color:  pixel.RGB(1, 1, 1),
		Prefix: "-",
	}
	playerHitPopup = PopupStyle{
		Time:   0.8,
		Speed:  8,
		Color:  hurtColor,
		Prefix: "-",
	}
	rewardPopup = PopupStyle{
		Time:   1.2,
		Speed:  12,
		Color:  auraBright,
		Prefix: "+",
	}
)

// Update moves the popup upwards and counts down its time.
func (p *Popup) Update(dt float64) {
	p.Pos.Y += p.style.Speed * dt
	p.Time -= dt
}

// Draw draws the popup centered on its position, fading as time runs out.
func (p *Popup) Draw(canvas *opengl.Canvas, cam pixel.Vec) {
	pos := p.Pos.Sub(p.txt.Bounds().Center().Scaled(1.0 / sceneScale)).Sub(cam)

	pos.X = math.Round(pos.X*sceneScale) / sceneScale
	pos.Y = math.Round(pos.Y*sceneScale) / sceneScale

	mat := pixel.IM.Scaled(pixel.ZV, 1.0/sceneScale).Moved(pos.Add(cam))
	p.txt.DrawColorMask(canvas, mat, p.style.Color.Scaled(p.Time/p.style.Time))
}
