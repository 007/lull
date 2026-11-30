package fire

import (
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"lull/screen"
)

// litShare is the share of pixels bright enough to light a braille dot
// in rows [y0, y1).
func litShare(c *screen.Canvas, y0, y1 int) float64 {
	lit := 0
	for y := y0; y < y1; y++ {
		for x := range c.W {
			p := c.At(x, y)
			if max(p.R, p.G, p.B) >= 24 {
				lit++
			}
		}
	}
	return float64(lit) / float64((y1-y0)*c.W)
}

// TestFlamesRiseFromTheBottom checks the fire is dense at the bottom and
// dies out before the top, at a small and a large terminal size.
func TestFlamesRiseFromTheBottom(t *testing.T) {
	for _, size := range [][2]int{{160, 96}, {600, 320}} {
		c := screen.NewCanvas(size[0], size[1])
		f := New()
		f.Init(c, rand.New(rand.NewPCG(1, 2)))
		for range 30 * 5 {
			f.Update(c, time.Second/30)
		}
		tenth := c.H / 10
		bottom := litShare(c, c.H-tenth, c.H)
		top := litShare(c, 0, tenth)
		if bottom < 0.7 {
			t.Errorf("%v: bottom tenth %.2f lit, want flames at the base", size, bottom)
		}
		if top > 0.02 {
			t.Errorf("%v: top tenth %.2f lit, want flames to die out before the top", size, top)
		}
	}
}

func TestFlamesMove(t *testing.T) {
	c := screen.NewCanvas(160, 96)
	f := New()
	f.Init(c, rand.New(rand.NewPCG(1, 2)))
	for range 30 {
		f.Update(c, time.Second/30)
	}
	before := slices.Clone(c.Pix)
	f.Update(c, time.Second/30)
	if slices.Equal(before, c.Pix) {
		t.Fatal("canvas unchanged between frames")
	}
}

func TestPalette(t *testing.T) {
	tests := []struct {
		heat float64
		want screen.RGB
	}{
		{0, screen.RGB{}},
		{-1, screen.RGB{}},
		{1.0 / 6, screen.RGB{R: 127}},
		{0.5, screen.RGB{R: 255, G: 127}},
		{1, screen.RGB{R: 255, G: 255, B: 255}},
		{2, screen.RGB{R: 255, G: 255, B: 255}},
	}
	for _, tt := range tests {
		if got := Palette(tt.heat); got != tt.want {
			t.Errorf("Palette(%v) = %v, want %v", tt.heat, got, tt.want)
		}
	}
}
