// Package mystify draws bouncing polygons with fading color trails.
package mystify

import (
	"math"
	"math/rand/v2"
	"time"

	"lull/screen"
)

const (
	polygonCount = 2
	vertexCount  = 4
	// trailFade is the brightness kept per 1/30 s of elapsed time.
	trailFade = 0.85
	// hueSpeed is the hue rotation in degrees per second.
	hueSpeed = 20.0
)

type vertex struct {
	x, y   float64
	vx, vy float64
}

type polygon struct {
	verts [vertexCount]vertex
	hue   float64
}

// Mystify is the effect state.
type Mystify struct {
	polys [polygonCount]polygon
}

// New returns a Mystify effect.
func New() screen.Effect {
	return &Mystify{}
}

// Init places vertices randomly with velocities scaled to the canvas.
func (m *Mystify) Init(c *screen.Canvas, rng *rand.Rand) {
	w := float64(c.W)
	h := float64(c.H)
	for i := range m.polys {
		p := &m.polys[i]
		p.hue = float64(i) * 360 / polygonCount
		for j := range p.verts {
			p.verts[j] = vertex{
				x:  rng.Float64() * w,
				y:  rng.Float64() * h,
				vx: randomVelocity(rng, w),
				vy: randomVelocity(rng, h),
			}
		}
	}
	c.Clear()
}

// randomVelocity returns a speed between 15% and 40% of size per second
// in a random direction.
func randomVelocity(rng *rand.Rand, size float64) float64 {
	v := (0.15 + rng.Float64()*0.25) * size
	if rng.IntN(2) == 0 {
		return -v
	}
	return v
}

// Update moves the vertices, fades old frames, and draws the outlines.
func (m *Mystify) Update(c *screen.Canvas, dt time.Duration) {
	secs := dt.Seconds()
	c.Fade(math.Pow(trailFade, secs*30))
	maxX := float64(c.W - 1)
	maxY := float64(c.H - 1)
	for i := range m.polys {
		p := &m.polys[i]
		p.hue = math.Mod(p.hue+hueSpeed*secs, 360)
		col := screen.HSV(p.hue, 1, 1)
		for j := range p.verts {
			v := &p.verts[j]
			v.x, v.vx = bounce(v.x+v.vx*secs, v.vx, maxX)
			v.y, v.vy = bounce(v.y+v.vy*secs, v.vy, maxY)
		}
		for j := range p.verts {
			a := p.verts[j]
			b := p.verts[(j+1)%vertexCount]
			c.Line(int(a.x), int(a.y), int(b.x), int(b.y), col)
		}
	}
}

// bounce reflects pos back into [0, limit] and flips the velocity when
// it crosses an edge.
func bounce(pos, vel, limit float64) (float64, float64) {
	if limit <= 0 {
		return 0, vel
	}
	if pos < 0 {
		return math.Min(-pos, limit), math.Abs(vel)
	}
	if pos > limit {
		return math.Max(2*limit-pos, 0), -math.Abs(vel)
	}
	return pos, vel
}
