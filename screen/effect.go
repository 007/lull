// Package screen provides the canvas, braille renderer, and Bubble Tea
// model that drive screensaver effects.
package screen

import (
	"math/rand/v2"
	"time"
)

// Effect is a screensaver animation that draws into a Canvas.
type Effect interface {
	// Init sets up effect state for the canvas size. It is called at
	// start and again after every terminal resize with a fresh canvas.
	Init(c *Canvas, rng *rand.Rand)
	// Update advances the animation by dt and draws the next frame.
	// The canvas keeps its contents between calls.
	Update(c *Canvas, dt time.Duration)
}
