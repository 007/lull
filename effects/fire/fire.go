// Package fire draws the classic demoscene fire: heat is fed in below
// the bottom edge, and each step every pixel takes the average of the
// pixels beneath it minus some cooling, so heat rises, spreads, and dies
// out into flickering flames.
//
// Two sources of structure turn the rising heat into separate tongues:
// the fed-in heat comes from a few hot spots that drift over time, and
// the cooling comes from a smoothed noise map that scrolls upward with
// the flames, tearing them unevenly.
//
// The effect draws heat as grey brightness. Palette is the fire coloring,
// applied as a filter.
package fire

import (
	"math"
	"math/rand/v2"
	"time"

	"lull/screen"
)

const (
	// riseSpeed is how fast heat climbs, in canvas heights per second.
	// Each propagation step moves heat up one pixel row.
	riseSpeed = 0.6
	// flameHeight is roughly how far up the canvas the hottest heat
	// lasts before cooling to zero, as a fraction of its height. It sets
	// the mean cooling per row. Visible tips stop lower, where the heat
	// falls below the braille lit threshold.
	flameHeight = 0.89
	// sourceRows are hidden rows below the canvas that hold fresh heat.
	sourceRows = 2
	// spotWidth is the hot spot spacing as a fraction of the canvas
	// width; each spot feeds roughly one tongue of flame.
	spotWidth = 0.06
	// spotDrift is how much a hot spot's heat changes per step, at most.
	spotDrift = 0.08
	// coolSmooth is the number of blur passes over the cooling noise.
	// More passes give larger, softer tears in the flames.
	coolSmooth = 4
)

// Fire is the effect state.
type Fire struct {
	rng *rand.Rand
	// heat holds values in [0, 1] for the canvas plus sourceRows hidden
	// rows at the bottom, row-major with the canvas's width.
	heat []float64
	w, h int
	// spots is the heat of each hot spot along the bottom edge.
	spots []float64
	// coolMap is cooling noise with mean 1, the size of heat. Row y of
	// the fire uses row (y + scroll) of the map.
	coolMap []float64
	scroll  int
	// steps carries fractional propagation steps between frames.
	steps float64
}

// New returns a Fire effect.
func New() screen.Effect {
	return &Fire{}
}

// Init sizes the buffers, builds the cooling map, and starts cold.
func (f *Fire) Init(c *screen.Canvas, rng *rand.Rand) {
	f.rng = rng
	f.w = c.W
	f.h = c.H + sourceRows
	f.heat = make([]float64, f.w*f.h)
	spotCount := max(int(math.Round(1/spotWidth)), 1)
	f.spots = make([]float64, spotCount+1)
	for i := range f.spots {
		f.spots[i] = rng.Float64()
	}
	f.coolMap = coolingNoise(f.w, f.h, rng)
	f.scroll = 0
	f.steps = 0
	c.Clear()
}

// Update runs the propagation steps due for dt and draws the heat as
// grey brightness.
func (f *Fire) Update(c *screen.Canvas, dt time.Duration) {
	if c.W == 0 || c.H == 0 {
		return
	}
	f.steps += riseSpeed * float64(c.H) * dt.Seconds()
	for f.steps >= 1 {
		f.step(c.H)
		f.steps--
	}
	for i := range c.Pix {
		v := uint8(math.Min(f.heat[i], 1) * 255)
		c.Pix[i] = screen.RGB{R: v, G: v, B: v}
	}
}

// step drifts the hot spots, refreshes the source rows, and moves heat
// up one row.
func (f *Fire) step(canvasH int) {
	for i := range f.spots {
		v := f.spots[i] + (f.rng.Float64()*2-1)*spotDrift
		f.spots[i] = math.Max(0, math.Min(1, v))
	}
	for x := range f.w {
		// Interpolate between neighboring spots so heat varies smoothly
		// along the bottom edge, then add per-pixel sparkle.
		pos := float64(x) / float64(f.w) * float64(len(f.spots)-1)
		i := int(pos)
		frac := pos - float64(i)
		base := f.spots[i]
		if i+1 < len(f.spots) {
			base = base*(1-frac) + f.spots[i+1]*frac
		}
		for y := f.h - sourceRows; y < f.h; y++ {
			f.heat[y*f.w+x] = base * (0.75 + f.rng.Float64()*0.25)
		}
	}

	// The hottest fed-in heat is 1, so this mean cooling fades the
	// tallest flames out near flameHeight; average spots stop lower.
	cool := 1 / (flameHeight * float64(canvasH))
	f.scroll = (f.scroll + 1) % f.h
	for y := 0; y < f.h-sourceRows; y++ {
		below := (y + 1) * f.w
		below2 := min(y+2, f.h-1) * f.w
		coolRow := ((y + f.scroll) % f.h) * f.w
		for x := range f.w {
			left := (x - 1 + f.w) % f.w
			right := (x + 1) % f.w
			sum := f.heat[below+left] + f.heat[below+x] + f.heat[below+right] + f.heat[below2+x]
			f.heat[y*f.w+x] = max(sum/4-cool*f.coolMap[coolRow+x], 0)
		}
	}
}

// coolingNoise returns a w by h map of smoothed random values with mean
// 1, ranging from about 0 to 2.
func coolingNoise(w, h int, rng *rand.Rand) []float64 {
	m := make([]float64, w*h)
	for i := range m {
		m[i] = rng.Float64()
	}
	tmp := make([]float64, w*h)
	for range coolSmooth {
		for y := range h {
			up := (y - 1 + h) % h
			down := (y + 1) % h
			for x := range w {
				left := (x - 1 + w) % w
				right := (x + 1) % w
				tmp[y*w+x] = (m[y*w+x] + m[y*w+left] + m[y*w+right] + m[up*w+x] + m[down*w+x]) / 5
			}
		}
		m, tmp = tmp, m
	}
	// Blurring pulls values toward 0.5; stretch them back out to [0, 2].
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, v := range m {
		lo = math.Min(lo, v)
		hi = math.Max(hi, v)
	}
	for i, v := range m {
		if hi > lo {
			m[i] = (v - lo) / (hi - lo) * 2
		} else {
			m[i] = 1
		}
	}
	return m
}

// Palette maps heat in [0, 1] from black through red and yellow to white.
func Palette(h float64) screen.RGB {
	switch {
	case h <= 0:
		return screen.RGB{}
	case h < 1.0/3:
		return screen.RGB{R: uint8(h * 3 * 255)}
	case h < 2.0/3:
		return screen.RGB{R: 255, G: uint8((h - 1.0/3) * 3 * 255)}
	case h < 1:
		return screen.RGB{R: 255, G: 255, B: uint8((h - 2.0/3) * 3 * 255)}
	default:
		return screen.RGB{R: 255, G: 255, B: 255}
	}
}
