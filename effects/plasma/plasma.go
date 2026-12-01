// Package plasma draws the classic demoscene plasma: a sum of moving sine
// waves mapped to color. Braille dots are on or off, so the color version
// cuts the field into alternating bands, giving moving contour stripes at
// full dot resolution. The gradient version lights every dot and shows
// the field as a grey brightness gradient at cell resolution, for a
// filter to recolor.
package plasma

import (
	"math"
	"math/rand/v2"
	"time"

	"lull/screen"
)

const (
	// bands is the number of lit stripes per unit of field value. The
	// field spans [-4, 4], so the screen shows up to 8*bands stripes.
	bands = 1.5
	// fill is the lit share of each stripe in the color version. 1 would
	// light every dot (a solid fill at cell resolution); 0.5 gives even
	// stripes.
	fill = 0.5
	// gradientCycles is how many dark-to-light cycles the gradient
	// version fits across the field's full span.
	gradientCycles = 1.5
	// minGradient keeps the darkest shade above the braille lit threshold so
	// every cell is drawn.
	minGradient = 0.12
	// hueSpeed is the palette rotation in degrees per second.
	hueSpeed = 25.0
	// hueSpread is the hue range across the field's full span.
	hueSpread = 240.0
	// Spatial frequencies, in radians per unit of the canvas's shorter
	// side, so the pattern looks the same at any terminal size.
	freqX      = 6.0
	freqY      = 5.0
	freqDiagX  = 4.0
	freqDiagY  = 7.0
	freqRadial = 9.0
)

// Plasma is the effect state.
type Plasma struct {
	// gradient selects the every-dot-lit brightness gradient rendering.
	gradient bool
	t        float64
	hue      float64
	// speed scales time so each run moves at a slightly different pace.
	speed float64
	// Per-column and per-row terms, rebuilt each frame. The horizontal,
	// vertical, and diagonal waves are separable, so only the radial
	// wave needs a sine per pixel.
	colWave, colSin, colCos []float64
	rowWave, rowSin, rowCos []float64
}

// New returns the color, striped Plasma effect.
func New() screen.Effect {
	return &Plasma{}
}

// NewGradient returns a Plasma that lights every cell with a grey
// brightness gradient.
func NewGradient() screen.Effect {
	return &Plasma{gradient: true}
}

// Init sizes the lookup tables and randomizes the start.
func (p *Plasma) Init(c *screen.Canvas, rng *rand.Rand) {
	p.t = rng.Float64() * 100
	p.hue = rng.Float64() * 360
	p.speed = 0.8 + rng.Float64()*0.4
	p.colWave = make([]float64, c.W)
	p.colSin = make([]float64, c.W)
	p.colCos = make([]float64, c.W)
	p.rowWave = make([]float64, c.H)
	p.rowSin = make([]float64, c.H)
	p.rowCos = make([]float64, c.H)
	c.Clear()
}

// Update advances time and redraws the whole field.
func (p *Plasma) Update(c *screen.Canvas, dt time.Duration) {
	if c.W == 0 || c.H == 0 {
		return
	}
	secs := dt.Seconds()
	p.t += secs * p.speed
	p.hue = math.Mod(p.hue+hueSpeed*secs, 360)
	t := p.t

	unit := float64(min(c.W, c.H))
	for x := range c.W {
		u := float64(x) / unit
		p.colWave[x] = math.Sin(u*freqX + t)
		// Half of the diagonal wave's angle, split for sin(a+b).
		a := (u*freqDiagX + t) / 2
		p.colSin[x], p.colCos[x] = math.Sincos(a)
	}
	for y := range c.H {
		v := float64(y) / unit
		p.rowWave[y] = math.Sin((v*freqY + t) / 2)
		b := v * freqDiagY / 2
		p.rowSin[y], p.rowCos[y] = math.Sincos(b)
	}

	// The radial wave's center wanders around the canvas middle.
	cx := float64(c.W)/2/unit + 0.5*math.Sin(t/5)
	cy := float64(c.H)/2/unit + 0.5*math.Cos(t/3)
	for y := range c.H {
		v := float64(y) / unit
		dy := v - cy
		row := y * c.W
		for x := range c.W {
			u := float64(x) / unit
			dx := u - cx
			// sin(a+b) = sin(a)cos(b) + cos(a)sin(b)
			diag := p.colSin[x]*p.rowCos[y] + p.colCos[x]*p.rowSin[y]
			radial := math.Sin(math.Sqrt(dx*dx+dy*dy)*freqRadial + t)
			field := p.colWave[x] + p.rowWave[y] + diag + radial
			c.Pix[row+x] = p.color(field)
		}
	}
}

// color maps a field value in [-4, 4] to a pixel. In the gradient
// version it is a grey shade that cycles with the field and the palette
// phase. In color it is black between stripes, otherwise a hue taken
// from the field and the rotating palette.
func (p *Plasma) color(field float64) screen.RGB {
	if p.gradient {
		phase := p.hue * math.Pi / 180
		level := 0.5 + 0.5*math.Sin(field/8*gradientCycles*2*math.Pi+phase)
		v := uint8((minGradient + (1-minGradient)*level) * 255)
		return screen.RGB{R: v, G: v, B: v}
	}
	stripe := field * bands
	if stripe-math.Floor(stripe) >= fill {
		return screen.RGB{}
	}
	hue := p.hue + (field+4)/8*hueSpread
	return screen.HSV(hue, 0.85, 1)
}
