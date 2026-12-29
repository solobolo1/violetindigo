package main

import (
	"math"

	"github.com/aquilax/go-perlin"
	"github.com/gopxl/pixel/v2"
	"github.com/gopxl/pixel/v2/backends/opengl"
)

const wobble = 0.4 // How far the aura's edge strays from its radius
const bumps = 1.2  // How many bumps the aura's edge has

// Aura is a noisy-edged circle that can sorround any entity.
type Aura struct {
	pixels []uint8        // RGBA bytes for canvas
	canvas *opengl.Canvas // The aura image centered at 0,0
	half   int            // Half the canvas width in map cells
	offset float64        // Where to sample noise (for distinct aura shapes)
	radius float64        // Radius of last redraw
	color  pixel.RGBA     // Color of last redraw
}

// NewAura returns an aura that can grow up to maxRadius. Call it only after window has been initialized.
func NewAura(maxRadius, offset float64) *Aura {
	a := Aura{offset: offset}
	a.half = int(math.Ceil(maxRadius * (1 + wobble)))

	h := float64(a.half)
	w := 2 * a.half

	a.canvas = opengl.NewCanvas(pixel.R(-h, -h, h, h))
	a.pixels = make([]uint8, w*w*4)
	return &a
}

// Redraw repaints the aura around the given radius and color if it has changed.
func (a *Aura) Redraw(radius float64, color pixel.RGBA, noise *perlin.Perlin) {
	if radius == a.radius && color == a.color {
		return
	}
	a.radius, a.color = radius, color

	w := 2 * a.half

	for x := -a.half; x < a.half; x++ {
		for y := -a.half; y < a.half; y++ {

			i := ((y+a.half)*w + (x + a.half)) * 4

			p := pixel.V(float64(x)+0.5, float64(y)+0.5)
			d := p.Unit()
			n := noise.Noise2D(d.X*bumps+100, d.Y*bumps+a.offset)

			edge := radius * (1 + wobble*n)
			if l := p.Len(); l <= edge {
				alpha := 0.6 * (1 - 0.75*l/edge)
				if l > edge-1.2 {
					alpha = 0.8
				}
				c := color.Scaled(alpha)
				a.pixels[i], a.pixels[i+1], a.pixels[i+2], a.pixels[i+3] = uint8(c.R*255), uint8(c.G*255), uint8(c.B*255), uint8(c.A*255)
			} else {
				a.pixels[i], a.pixels[i+1], a.pixels[i+2], a.pixels[i+3] = 0, 0, 0, 0
			}
		}
	}
	a.canvas.SetPixels(a.pixels)
}

// Draw draws the aura canvas onto target, centered on pos.
func (a *Aura) Draw(target *opengl.Canvas, pos pixel.Vec) {
	mat := pixel.IM.Moved(pos)
	a.canvas.Draw(target, mat)
}
