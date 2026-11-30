// Package boids simulates a flock using Reynolds' separation, alignment,
// and cohesion rules, plus leader following from his 1999 steering
// behaviors paper. One boid at a time is the leader: it wanders instead
// of flocking, nearby boids steer toward a point just behind it, and a
// new leader is picked every few seconds so the flock keeps changing
// course. Each boid is colored by its heading, so birds flying together
// share a color.
package boids

import (
	"math"
	"math/rand/v2"
	"time"

	"lull/screen"
)

const (
	boidCount = 80
	// Distances and speeds are fractions of the canvas's shorter side,
	// so the flock looks the same at any terminal size.
	viewRadius = 0.10
	sepRadius  = 0.035
	minSpeed   = 0.15 // per second
	maxSpeed   = 0.35 // per second
	// Steering strengths. Alignment and cohesion are in 1/s; separation
	// and wander scale a push measured in canvas units.
	alignWeight    = 2.0
	cohereWeight   = 1.0
	separateWeight = 6.0
	// wanderWeight is random steering that keeps flocks from settling
	// into one perfectly aligned mass.
	wanderWeight = 0.7
	// The leader cruises at leaderSpeed toward a heading that drifts
	// randomly by up to leaderTurn radians per second. It flies at full
	// speed so it does not fall behind the flock it is leading.
	leaderSpeed = maxSpeed
	leaderSteer = 2.0 // steering toward the wander heading, 1/s
	leaderTurn  = 2.0
	// A new leader is picked every leaderMinSecs to leaderMaxSecs and
	// starts by turning up to leaderNewTurn radians from its heading.
	leaderMinSecs = 10.0
	leaderMaxSecs = 20.0
	leaderNewTurn = math.Pi / 2
	// showLeader draws the leader with a longer tail in a color picked at
	// random each time the leader changes, to make leader changes visible.
	showLeader = false
	// Boids within followRadius of the leader steer toward a point
	// followBehind behind it with strength followWeight and match its
	// velocity with strength leadAlignWeight (both 1/s). Matching the
	// leader is what turns the flock; one boid's pull alone is outweighed
	// by alignment with the rest of the flock.
	followRadius    = 0.15
	followBehind    = 0.06
	followWeight    = 1.5
	leadAlignWeight = 3.0
	// trailFade is the brightness kept per 1/30 s of elapsed time.
	trailFade = 0.75
	// tailSeconds is the heading line length expressed as travel time.
	tailSeconds = 0.08
)

type boid struct {
	x, y   float64
	vx, vy float64
}

// Boids is the effect state.
type Boids struct {
	rng   *rand.Rand
	flock [boidCount]boid
	next  [boidCount]boid
	// leader is the index of the current leader in flock.
	leader int
	// leaderLeft is the time in seconds until a new leader is picked.
	leaderLeft float64
	// leaderAngle is the heading in radians the leader steers toward.
	leaderAngle float64
	// leaderColor is the leader's debug color, picked per leader term.
	leaderColor screen.RGB
}

// New returns a Boids effect.
func New() screen.Effect {
	return &Boids{}
}

// Init scatters boids with random headings.
func (b *Boids) Init(c *screen.Canvas, rng *rand.Rand) {
	b.rng = rng
	unit := float64(min(c.W, c.H))
	for i := range b.flock {
		angle := rng.Float64() * 2 * math.Pi
		speed := (minSpeed + rng.Float64()*(maxSpeed-minSpeed)) * unit
		b.flock[i] = boid{
			x:  rng.Float64() * float64(c.W),
			y:  rng.Float64() * float64(c.H),
			vx: math.Cos(angle) * speed,
			vy: math.Sin(angle) * speed,
		}
	}
	b.pickLeader()
	c.Clear()
}

// Update steers and moves every boid, then draws each one as a short
// line along its heading over fading trails.
func (b *Boids) Update(c *screen.Canvas, dt time.Duration) {
	if c.W == 0 || c.H == 0 {
		return
	}
	secs := dt.Seconds()
	w := float64(c.W)
	h := float64(c.H)
	b.step(w, h, secs)

	c.Fade(math.Pow(trailFade, secs*30))
	for i, bd := range b.flock {
		if showLeader && i == b.leader {
			continue
		}
		heading := math.Atan2(bd.vy, bd.vx) * 180 / math.Pi
		col := screen.HSV(heading, 0.7, 1)
		x0 := int(bd.x - bd.vx*tailSeconds)
		y0 := int(bd.y - bd.vy*tailSeconds)
		c.Line(x0, y0, int(bd.x), int(bd.y), col)
	}
	if showLeader {
		// Drawn last so it stays on top of nearby followers.
		lead := b.flock[b.leader]
		x0 := int(lead.x - lead.vx*tailSeconds*3)
		y0 := int(lead.y - lead.vy*tailSeconds*3)
		c.Line(x0, y0, int(lead.x), int(lead.y), b.leaderColor)
	}
}

// step advances the simulation by secs on a w by h torus.
func (b *Boids) step(w, h, secs float64) {
	unit := math.Min(w, h)
	view := viewRadius * unit
	sep := sepRadius * unit
	follow := followRadius * unit
	b.leaderLeft -= secs
	if b.leaderLeft <= 0 {
		b.pickLeader()
	}
	b.leaderAngle += (b.rng.Float64()*2 - 1) * leaderTurn * secs
	lead := b.flock[b.leader]
	leadSpeed := math.Hypot(lead.vx, lead.vy)
	targetX := lead.x - lead.vx/leadSpeed*followBehind*unit
	targetY := lead.y - lead.vy/leadSpeed*followBehind*unit
	for i, me := range b.flock {
		if i == b.leader {
			b.next[i] = b.moveLeader(me, unit, w, h, secs)
			continue
		}
		var avgVX, avgVY, offX, offY, pushX, pushY float64
		n := 0
		for j, other := range b.flock {
			if i == j {
				continue
			}
			dx := wrapDelta(other.x-me.x, w)
			dy := wrapDelta(other.y-me.y, h)
			dist := math.Hypot(dx, dy)
			if dist >= view || dist == 0 {
				continue
			}
			n++
			avgVX += other.vx
			avgVY += other.vy
			offX += dx
			offY += dy
			if dist < sep {
				// Push away harder the closer the neighbor is.
				strength := (sep - dist) / sep
				pushX -= dx / dist * strength * unit
				pushY -= dy / dist * strength * unit
			}
		}
		ax := (b.rng.Float64()*2 - 1) * wanderWeight * unit
		ay := (b.rng.Float64()*2 - 1) * wanderWeight * unit
		if n > 0 {
			fn := float64(n)
			ax += (avgVX/fn - me.vx) * alignWeight
			ay += (avgVY/fn - me.vy) * alignWeight
			ax += offX / fn * cohereWeight
			ay += offY / fn * cohereWeight
			ax += pushX * separateWeight
			ay += pushY * separateWeight
		}
		ldx := wrapDelta(lead.x-me.x, w)
		ldy := wrapDelta(lead.y-me.y, h)
		if math.Hypot(ldx, ldy) < follow {
			ax += wrapDelta(targetX-me.x, w) * followWeight
			ay += wrapDelta(targetY-me.y, h) * followWeight
			ax += (lead.vx - me.vx) * leadAlignWeight
			ay += (lead.vy - me.vy) * leadAlignWeight
		}
		vx, vy := clampSpeed(me.vx+ax*secs, me.vy+ay*secs, minSpeed*unit, maxSpeed*unit)
		b.next[i] = boid{
			x:  wrap(me.x+vx*secs, w),
			y:  wrap(me.y+vy*secs, h),
			vx: vx,
			vy: vy,
		}
	}
	b.flock = b.next
}

// pickLeader makes a random boid the leader, points it up to
// leaderNewTurn away from its current heading, and starts its term.
func (b *Boids) pickLeader() {
	b.leader = b.rng.IntN(boidCount)
	lead := b.flock[b.leader]
	turn := (b.rng.Float64()*2 - 1) * leaderNewTurn
	b.leaderAngle = math.Atan2(lead.vy, lead.vx) + turn
	b.leaderLeft = leaderMinSecs + b.rng.Float64()*(leaderMaxSecs-leaderMinSecs)
	b.leaderColor = screen.HSV(b.rng.Float64()*360, 1, 1)
}

// moveLeader steers the leader toward its wander heading at leaderSpeed.
func (b *Boids) moveLeader(me boid, unit, w, h, secs float64) boid {
	speed := leaderSpeed * unit
	wantX := math.Cos(b.leaderAngle) * speed
	wantY := math.Sin(b.leaderAngle) * speed
	vx := me.vx + (wantX-me.vx)*leaderSteer*secs
	vy := me.vy + (wantY-me.vy)*leaderSteer*secs
	vx, vy = clampSpeed(vx, vy, minSpeed*unit, maxSpeed*unit)
	return boid{
		x:  wrap(me.x+vx*secs, w),
		y:  wrap(me.y+vy*secs, h),
		vx: vx,
		vy: vy,
	}
}

// clampSpeed scales a velocity so its magnitude is within [lo, hi].
func clampSpeed(vx, vy, lo, hi float64) (float64, float64) {
	speed := math.Hypot(vx, vy)
	if speed == 0 {
		return lo, 0
	}
	target := math.Max(lo, math.Min(hi, speed))
	return vx / speed * target, vy / speed * target
}

// wrap maps v into [0, size).
func wrap(v, size float64) float64 {
	v = math.Mod(v, size)
	if v < 0 {
		v += size
	}
	return v
}

// wrapDelta returns the shortest signed distance for d on a ring of the
// given size.
func wrapDelta(d, size float64) float64 {
	if d > size/2 {
		return d - size
	}
	if d < -size/2 {
		return d + size
	}
	return d
}
