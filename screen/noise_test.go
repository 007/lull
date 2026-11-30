package screen

import (
	"math"
	"math/rand/v2"
	"testing"
)

func newTestNoise(seed uint64) *Noise {
	return NewNoise(rand.New(rand.NewPCG(seed, seed)))
}

func TestNoiseZeroAtLatticePoints(t *testing.T) {
	n := newTestNoise(1)
	for _, p := range [][3]float64{{0, 0, 0}, {3, -7, 12}, {255, 256, 1000}} {
		if v := n.At(p[0], p[1], p[2]); v != 0 {
			t.Errorf("At%v = %v, want 0 at a lattice point", p, v)
		}
	}
}

func TestNoiseRangeAndVariety(t *testing.T) {
	n := newTestNoise(1)
	rng := rand.New(rand.NewPCG(3, 4))
	lo, hi := math.Inf(1), math.Inf(-1)
	for range 200000 {
		v := n.At(rng.Float64()*50-25, rng.Float64()*50-25, rng.Float64()*50-25)
		lo = math.Min(lo, v)
		hi = math.Max(hi, v)
	}
	t.Logf("sampled range [%.3f, %.3f]", lo, hi)
	if lo < -1.05 || hi > 1.05 {
		t.Errorf("range [%.3f, %.3f], want within about [-1, 1]", lo, hi)
	}
	if lo > -0.5 || hi < 0.5 {
		t.Errorf("range [%.3f, %.3f], want values spread across it", lo, hi)
	}
}

// TestNoiseIsContinuous checks small moves give small changes, including
// across lattice cell boundaries.
func TestNoiseIsContinuous(t *testing.T) {
	n := newTestNoise(1)
	const step = 1e-4
	for _, p := range [][3]float64{{0.3, 0.7, 0.1}, {1 - step/2, 2.5, 3.5}, {-0.5, -step / 2, 7.2}} {
		a := n.At(p[0], p[1], p[2])
		for _, d := range [][3]float64{{step, 0, 0}, {0, step, 0}, {0, 0, step}} {
			b := n.At(p[0]+d[0], p[1]+d[1], p[2]+d[2])
			if math.Abs(a-b) > 10*step {
				t.Errorf("At%v = %v but a %v step away = %v, want a small change", p, a, d, b)
			}
		}
	}
}

func TestNoiseSeeds(t *testing.T) {
	a, b, c := newTestNoise(1), newTestNoise(1), newTestNoise(2)
	same, diff := 0, 0
	for i := range 100 {
		x, y, z := float64(i)*0.37, float64(i)*0.53, float64(i)*0.11
		if a.At(x, y, z) == b.At(x, y, z) {
			same++
		}
		if a.At(x, y, z) != c.At(x, y, z) {
			diff++
		}
	}
	if same != 100 {
		t.Errorf("same seed matched at %d of 100 points, want all", same)
	}
	if diff < 90 {
		t.Errorf("different seeds differed at %d of 100 points, want nearly all", diff)
	}
}

func hueOf(c RGB) float64 {
	r, g, b := float64(c.R), float64(c.G), float64(c.B)
	hi := math.Max(r, math.Max(g, b))
	lo := math.Min(r, math.Min(g, b))
	if hi == lo {
		return 0
	}
	var h float64
	switch hi {
	case r:
		h = math.Mod((g-b)/(hi-lo), 6)
	case g:
		h = (b-r)/(hi-lo) + 2
	default:
		h = (r-g)/(hi-lo) + 4
	}
	h *= 60
	if h < 0 {
		h += 360
	}
	return h
}

func hueDistance(a, b float64) float64 {
	d := math.Abs(a - b)
	return math.Min(d, 360-d)
}

// TestNoiseRainbow checks the filter's colors vary across the screen and
// over time, change smoothly between neighboring cells, and follow
// brightness.
func TestNoiseRainbow(t *testing.T) {
	f := NoiseRainbow(1)
	const cols, rows = 80, 24
	cell := func(col, row int, time float64) Cell {
		return Cell{Col: col, Row: row, Cols: cols, Rows: rows, Time: time, Brightness: 255}
	}

	buckets := map[int]bool{}
	maxStep := 0.0
	for row := range rows {
		for col := range cols {
			h := hueOf(f(cell(col, row, 0)))
			buckets[int(h/30)] = true
			if col > 0 {
				maxStep = math.Max(maxStep, hueDistance(h, hueOf(f(cell(col-1, row, 0)))))
			}
		}
	}
	t.Logf("hue twelfths used: %d, largest neighbor hue step: %.1f deg", len(buckets), maxStep)
	if len(buckets) < 9 {
		t.Errorf("only %d of 12 hue ranges used on one screen, want most of the rainbow", len(buckets))
	}
	// Measured at up to 28 degrees at 80 columns across seeds 1-5; wider
	// screens give smaller steps.
	if maxStep > 35 {
		t.Errorf("neighboring cells differ by up to %.1f deg of hue, want smooth blobs", maxStep)
	}

	moved := 0
	for col := range cols {
		if hueDistance(hueOf(f(cell(col, 5, 0))), hueOf(f(cell(col, 5, 4)))) > 10 {
			moved++
		}
	}
	if moved < cols/2 {
		t.Errorf("only %d of %d cells changed hue over 4 s, want the blobs to move", moved, cols)
	}

	dark := cell(10, 10, 0)
	dark.Brightness = 0
	if got := f(dark); got != (RGB{}) {
		t.Errorf("zero brightness = %v, want black", got)
	}
}

func BenchmarkNoiseRainbow300x80(b *testing.B) {
	f := NoiseRainbow(1)
	for b.Loop() {
		for row := range 80 {
			for col := range 300 {
				f(Cell{Col: col, Row: row, Cols: 300, Rows: 80, Time: 1.5, Brightness: 200})
			}
		}
	}
}
