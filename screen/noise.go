package screen

import (
	"math"
	"math/rand/v2"
)

// Noise is 3D gradient noise, after Ken Perlin's "improved noise" (2002).
// It is smooth and continuous, zero at integer lattice points, and stays
// within about [-1, 1].
type Noise struct {
	// perm is a shuffled 0..255 repeated twice, so lookups of up to two
	// added indexes never need wrapping.
	perm [512]int
}

// NewNoise returns noise whose pattern is chosen by rng.
func NewNoise(rng *rand.Rand) *Noise {
	n := &Noise{}
	p := rng.Perm(256)
	for i, v := range p {
		n.perm[i] = v
		n.perm[i+256] = v
	}
	return n
}

// At returns the noise value at x, y, z.
func (n *Noise) At(x, y, z float64) float64 {
	fx, fy, fz := math.Floor(x), math.Floor(y), math.Floor(z)
	// Lattice cell, wrapped to the 256-wide permutation table.
	X := int(fx) & 255
	Y := int(fy) & 255
	Z := int(fz) & 255
	// Position within the cell.
	x -= fx
	y -= fy
	z -= fz
	u, v, w := fade(x), fade(y), fade(z)

	p := &n.perm
	a := p[X] + Y
	aa := p[a] + Z
	ab := p[a+1] + Z
	b := p[X+1] + Y
	ba := p[b] + Z
	bb := p[b+1] + Z

	// Blend the gradient contributions of the cell's eight corners.
	return mix(w,
		mix(v,
			mix(u, grad(p[aa], x, y, z), grad(p[ba], x-1, y, z)),
			mix(u, grad(p[ab], x, y-1, z), grad(p[bb], x-1, y-1, z))),
		mix(v,
			mix(u, grad(p[aa+1], x, y, z-1), grad(p[ba+1], x-1, y, z-1)),
			mix(u, grad(p[ab+1], x, y-1, z-1), grad(p[bb+1], x-1, y-1, z-1))))
}

// fade is Perlin's quintic easing curve, 6t^5 - 15t^4 + 10t^3. Its first
// and second derivatives are zero at 0 and 1, so cells join smoothly.
func fade(t float64) float64 {
	return t * t * t * (t*(t*6-15) + 10)
}

func mix(t, a, b float64) float64 {
	return a + t*(b-a)
}

// grad returns the dot product of x, y, z with one of 12 edge-midpoint
// gradient directions picked by the low 4 bits of hash.
func grad(hash int, x, y, z float64) float64 {
	h := hash & 15
	u := x
	if h >= 8 {
		u = y
	}
	var v float64
	switch {
	case h < 4:
		v = y
	case h == 12 || h == 14:
		v = x
	default:
		v = z
	}
	if h&1 != 0 {
		u = -u
	}
	if h&2 != 0 {
		v = -v
	}
	return u + v
}

const (
	// noiseScale is the number of noise cells across the screen width;
	// larger values give smaller blobs.
	noiseScale = 3.0
	// noiseSpeed is how fast the blobs change, in noise cells per second
	// along the time axis.
	noiseSpeed = 0.15
	// noiseHuePerUnit is degrees of hue per unit of noise. Noise values
	// cluster near zero, so this is set wide enough that one screen shows
	// most of the spectrum; hue wraps around, so large values are fine.
	noiseHuePerUnit = 240.0
	// noiseHueDrift rotates every hue slowly so all colors come around.
	noiseHueDrift = 15.0
)

// NoiseRainbow returns a Filter that colors cells by slowly changing
// rainbow blobs from 3D noise over screen position and time, shaded by
// brightness. Two octaves of noise are summed so large blobs carry some
// smaller detail. seed picks the pattern.
func NoiseRainbow(seed uint64) Filter {
	n := NewNoise(rand.New(rand.NewPCG(seed, seed)))
	return func(c Cell) RGB {
		cell := noiseScale / float64(max(c.Cols, 1))
		// Terminal cells are about twice as tall as wide.
		x := float64(c.Col) * cell
		y := float64(c.Row) * 2 * cell
		z := c.Time * noiseSpeed
		v := n.At(x, y, z) + 0.5*n.At(2*x, 2*y, 2*z)
		hue := v*noiseHuePerUnit + c.Time*noiseHueDrift
		return HSV(hue, 1, float64(c.Brightness)/255)
	}
}
