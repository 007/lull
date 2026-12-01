package plasma

import (
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"

	"lull/screen"
)

func litFraction(c *screen.Canvas) float64 {
	lit := 0
	for _, p := range c.Pix {
		if p != (screen.RGB{}) {
			lit++
		}
	}
	return float64(lit) / float64(len(c.Pix))
}

// TestStripesCoverAboutFill checks that the banding lights roughly the
// fill share of the canvas, so the stripes are neither empty nor solid.
func TestStripesCoverAboutFill(t *testing.T) {
	c := screen.NewCanvas(240, 120)
	p := New()
	p.Init(c, rand.New(rand.NewPCG(1, 2)))
	for frame := range 30 * 20 {
		p.Update(c, time.Second/30)
		if frame%30 != 0 {
			continue
		}
		if f := litFraction(c); math.Abs(f-fill) > 0.15 {
			t.Fatalf("frame %d: lit fraction %.2f, want near %.2f", frame, f, fill)
		}
	}
}

func TestPatternMoves(t *testing.T) {
	c := screen.NewCanvas(240, 120)
	p := New()
	p.Init(c, rand.New(rand.NewPCG(1, 2)))
	p.Update(c, time.Second/30)
	before := slices.Clone(c.Pix)
	p.Update(c, time.Second/30)
	changed := 0
	for i := range c.Pix {
		if c.Pix[i] != before[i] {
			changed++
		}
	}
	if changed == 0 {
		t.Fatal("canvas unchanged between frames")
	}
}

// TestSeparableDiagonalMatchesDirect guards the sin(a+b) split used to
// avoid a per-pixel sine for the diagonal wave.
func TestSeparableDiagonalMatchesDirect(t *testing.T) {
	c := screen.NewCanvas(50, 30)
	p := New().(*Plasma)
	p.Init(c, rand.New(rand.NewPCG(1, 2)))
	p.Update(c, time.Second/30)
	unit := float64(min(c.W, c.H))
	for _, pt := range [][2]int{{0, 0}, {13, 7}, {49, 29}} {
		x, y := pt[0], pt[1]
		u := float64(x) / unit
		v := float64(y) / unit
		want := math.Sin((u*freqDiagX + v*freqDiagY + p.t) / 2)
		got := p.colSin[x]*p.rowCos[y] + p.colCos[x]*p.rowSin[y]
		if math.Abs(got-want) > 1e-9 {
			t.Errorf("(%d,%d): separable %.12f, direct %.12f", x, y, got, want)
		}
	}
}

// TestGradientLightsEveryCellInGrey checks the gradient version draws a
// braille glyph in every cell and uses only grey pixels.
func TestGradientLightsEveryCellInGrey(t *testing.T) {
	c := screen.NewCanvas(240, 120)
	p := NewGradient()
	p.Init(c, rand.New(rand.NewPCG(1, 2)))
	for range 30 * 10 {
		p.Update(c, time.Second/30)
	}
	for i, px := range c.Pix {
		if px.R != px.G || px.G != px.B {
			t.Fatalf("pixel %d = %v, want grey", i, px)
		}
	}
	out := screen.Render(c, nil, 0)
	if strings.Contains(out, " ") {
		t.Fatal("rendered output has blank cells, want every cell lit")
	}
}
