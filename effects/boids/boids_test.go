package boids

import (
	"math"
	"math/rand/v2"
	"testing"
	"time"

	"lull/screen"
)

// polarization is the length of the mean unit heading: 0 for random
// headings, 1 when every boid flies the same way.
func polarization(b *Boids) float64 {
	var sx, sy float64
	for _, bd := range b.flock {
		s := math.Hypot(bd.vx, bd.vy)
		sx += bd.vx / s
		sy += bd.vy / s
	}
	return math.Hypot(sx, sy) / boidCount
}

// meanNearest is the mean distance from each boid to its closest
// neighbor, as a fraction of unit.
func meanNearest(b *Boids, w, h float64) float64 {
	total := 0.0
	for i, me := range b.flock {
		best := math.Inf(1)
		for j, o := range b.flock {
			if i == j {
				continue
			}
			best = math.Min(best, math.Hypot(wrapDelta(o.x-me.x, w), wrapDelta(o.y-me.y, h)))
		}
		total += best
	}
	return total / boidCount / math.Min(w, h)
}

// meanHeading is the direction of the mean unit heading, in radians.
func meanHeading(b *Boids) float64 {
	var sx, sy float64
	for _, bd := range b.flock {
		s := math.Hypot(bd.vx, bd.vy)
		sx += bd.vx / s
		sy += bd.vy / s
	}
	return math.Atan2(sy, sx)
}

// TestFlockFormsAndKeepsTurning checks that boids gather into flocks,
// stay spaced apart, and that leader changes keep turning the flock.
func TestFlockFormsAndKeepsTurning(t *testing.T) {
	const w, h = 240, 120
	c := screen.NewCanvas(w, h)
	b := New().(*Boids)
	b.Init(c, rand.New(rand.NewPCG(1, 2)))
	prev := meanHeading(b)
	turned := 0.0
	for frame := 1; frame <= 30*180; frame++ {
		b.Update(c, time.Second/30)
		if frame%(30*4) != 0 {
			continue
		}
		heading := meanHeading(b)
		turned += math.Abs(math.Remainder(heading-prev, 2*math.Pi))
		prev = heading
		if frame%(30*20) != 0 {
			continue
		}
		g := groups(b, w, h)
		mn := meanNearest(b, w, h)
		t.Logf("t=%3ds polarization=%.2f meanNearest=%.3f groups=%d turned=%.0f deg", frame/30, polarization(b), mn, g, turned*180/math.Pi)
		// Groups average at least 4 boids, so the flock has not
		// dissolved into stragglers.
		if g > boidCount/4 {
			t.Errorf("t=%ds: %d groups, want boids gathered into flocks", frame/30, g)
		}
		if mn < sepRadius/4 {
			t.Errorf("t=%ds: mean nearest neighbor %.3f, want spacing near sepRadius %.3f", frame/30, mn, sepRadius)
		}
	}
	// Three minutes is 9 to 18 leader terms, each starting with a turn of
	// up to 90 degrees.
	if turned < math.Pi*2 {
		t.Errorf("flock turned %.0f degrees in 180 s, want at least 360", turned*180/math.Pi)
	}
}

func TestLeaderRotates(t *testing.T) {
	c := screen.NewCanvas(240, 120)
	b := New().(*Boids)
	b.Init(c, rand.New(rand.NewPCG(1, 2)))
	leaders := map[int]bool{b.leader: true}
	for range 30 * 120 {
		b.Update(c, time.Second/30)
		leaders[b.leader] = true
	}
	// Two minutes at one change every 10-20 s gives at least 6 terms.
	if len(leaders) < 5 {
		t.Errorf("saw %d distinct leaders in 120 s, want at least 5", len(leaders))
	}
}

func TestWrapDelta(t *testing.T) {
	tests := []struct{ d, size, want float64 }{
		{3, 10, 3}, {8, 10, -2}, {-8, 10, 2}, {-3, 10, -3},
	}
	for _, tt := range tests {
		if got := wrapDelta(tt.d, tt.size); got != tt.want {
			t.Errorf("wrapDelta(%v, %v) = %v, want %v", tt.d, tt.size, got, tt.want)
		}
	}
}

// groups counts flocks: boids linked by chains of neighbors within
// viewRadius belong to the same group.
func groups(b *Boids, w, h float64) int {
	view := viewRadius * math.Min(w, h)
	seen := make([]bool, boidCount)
	count := 0
	for start := range b.flock {
		if seen[start] {
			continue
		}
		count++
		stack := []int{start}
		seen[start] = true
		for len(stack) > 0 {
			i := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			for j := range b.flock {
				if seen[j] {
					continue
				}
				d := math.Hypot(wrapDelta(b.flock[j].x-b.flock[i].x, w), wrapDelta(b.flock[j].y-b.flock[i].y, h))
				if d < view {
					seen[j] = true
					stack = append(stack, j)
				}
			}
		}
	}
	return count
}
