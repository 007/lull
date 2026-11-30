package main

import (
	"math/rand/v2"
	"testing"
	"time"

	"lull/screen"
)

// TestEffectsSurviveCanvasSizes runs every registered effect on small,
// degenerate, and normal canvases to catch out-of-range math.
func TestEffectsSurviveCanvasSizes(t *testing.T) {
	sizes := []struct{ w, h int }{{0, 0}, {1, 1}, {2, 4}, {160, 96}}
	for _, name := range effectNames() {
		for _, size := range sizes {
			effect := effects[name]()
			c := screen.NewCanvas(size.w, size.h)
			effect.Init(c, rand.New(rand.NewPCG(1, 2)))
			for range 100 {
				effect.Update(c, time.Second/30)
			}
			_ = screen.Render(c, nil, 0)
		}
	}
}

func TestEffectsDrawSomething(t *testing.T) {
	for _, name := range effectNames() {
		effect := effects[name]()
		c := screen.NewCanvas(160, 96)
		effect.Init(c, rand.New(rand.NewPCG(1, 2)))
		for range 30 {
			effect.Update(c, time.Second/30)
		}
		lit := false
		for _, p := range c.Pix {
			if p != (screen.RGB{}) {
				lit = true
				break
			}
		}
		if !lit {
			t.Errorf("%s: canvas is blank after 30 frames", name)
		}
	}
}
