package screen

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// HSV converts hue in degrees and saturation, value in [0, 1] to RGB.
// Hue outside [0, 360) wraps around.
func HSV(h, s, v float64) RGB {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	c := v * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := v - c
	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return RGB{
		R: uint8((r + m) * 255),
		G: uint8((g + m) * 255),
		B: uint8((b + m) * 255),
	}
}

// rainbowSpeed is how fast the rainbow bands scroll, in degrees of hue
// per second.
const rainbowSpeed = 60.0

// Rainbow returns a Filter that colors cells by diagonal rainbow bands
// scrolling over time, shaded by brightness. One full spectrum spans the
// screen width. Terminal cells are about twice as tall as wide, so rows
// count double to keep the bands near 45 degrees.
func Rainbow() Filter {
	return func(c Cell) RGB {
		span := float64(max(c.Cols, 1))
		hue := float64(c.Col+2*c.Row)/span*360 - c.Time*rainbowSpeed
		return HSV(hue, 1, float64(c.Brightness)/255)
	}
}

// Ramp returns a Filter that maps brightness onto a gradient through
// stops, spaced evenly from brightness 0 (the first stop) to 255 (the
// last). It needs at least one stop.
func Ramp(stops ...RGB) Filter {
	return func(c Cell) RGB {
		if len(stops) == 1 {
			return stops[0]
		}
		pos := float64(c.Brightness) / 255 * float64(len(stops)-1)
		i := min(int(pos), len(stops)-2)
		frac := pos - float64(i)
		a, b := stops[i], stops[i+1]
		return RGB{
			R: lerp(a.R, b.R, frac),
			G: lerp(a.G, b.G, frac),
			B: lerp(a.B, b.B, frac),
		}
	}
}

func lerp(a, b uint8, frac float64) uint8 {
	return uint8(math.Round(float64(a) + (float64(b)-float64(a))*frac))
}

// ParseHex parses a CSS-style hex color: "fad", "#fad", "ffaadd", or
// "#ffaadd". In the short form each digit is doubled, so "fad" is
// #ffaadd.
func ParseHex(s string) (RGB, error) {
	hex := strings.TrimPrefix(s, "#")
	if len(hex) == 3 {
		hex = string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]})
	}
	if len(hex) != 6 {
		return RGB{}, fmt.Errorf("color %q: want 3 or 6 hex digits", s)
	}
	v, err := strconv.ParseUint(hex, 16, 32)
	if err != nil {
		return RGB{}, fmt.Errorf("color %q: not hex", s)
	}
	return RGB{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v)}, nil
}
