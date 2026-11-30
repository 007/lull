// Package starfield flies through a field of stars.
package starfield

import (
	"math/rand/v2"
	"time"

	"lull/screen"
)

const (
	starCount = 200
	// speed is the depth travelled per second; depth runs from 1 to 0.
	speed = 0.4
	// nearZ is the depth at which a star has passed the viewer.
	nearZ = 0.02
	// streak is the depth span drawn behind each star.
	streak = 0.03
)

type star struct {
	x, y, z float64
}

// Starfield is the effect state.
type Starfield struct {
	rng   *rand.Rand
	stars [starCount]star
}

// New returns a Starfield effect.
func New() screen.Effect {
	return &Starfield{}
}

// Init scatters stars at random depths.
func (s *Starfield) Init(c *screen.Canvas, rng *rand.Rand) {
	s.rng = rng
	for i := range s.stars {
		s.spawn(&s.stars[i])
		s.stars[i].z = nearZ + rng.Float64()*(1-nearZ)
	}
	c.Clear()
}

func (s *Starfield) spawn(st *star) {
	st.x = s.rng.Float64()*2 - 1
	st.y = s.rng.Float64()*2 - 1
	st.z = 1
}

// Update moves stars toward the viewer and draws them as short streaks
// that brighten as they approach.
func (s *Starfield) Update(c *screen.Canvas, dt time.Duration) {
	c.Clear()
	cx := float64(c.W) / 2
	cy := float64(c.H) / 2
	for i := range s.stars {
		st := &s.stars[i]
		st.z -= speed * dt.Seconds()
		if st.z <= nearZ {
			s.spawn(st)
			continue
		}
		x1, y1 := project(st.x, st.y, st.z, cx, cy)
		if x1 < 0 || y1 < 0 || x1 >= c.W || y1 >= c.H {
			s.spawn(st)
			continue
		}
		x0, y0 := project(st.x, st.y, st.z+streak, cx, cy)
		level := uint8((1 - st.z) * 255)
		c.Line(x0, y0, x1, y1, screen.RGB{R: level, G: level, B: level})
	}
}

// project maps a star to pixel coordinates around the canvas center.
func project(x, y, z, cx, cy float64) (int, int) {
	return int(cx + x/z*cx), int(cy + y/z*cy)
}
