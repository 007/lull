package screen

// RGB is a 24-bit color.
type RGB struct{ R, G, B uint8 }

// Canvas is a pixel buffer. Each terminal cell covers 2x4 pixels.
type Canvas struct {
	W, H int
	Pix  []RGB
}

// NewCanvas returns a black canvas of w by h pixels.
func NewCanvas(w, h int) *Canvas {
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	return &Canvas{W: w, H: h, Pix: make([]RGB, w*h)}
}

// Set colors the pixel at x, y. Out-of-bounds writes are ignored.
func (c *Canvas) Set(x, y int, col RGB) {
	if x < 0 || y < 0 || x >= c.W || y >= c.H {
		return
	}
	c.Pix[y*c.W+x] = col
}

// At returns the pixel at x, y, or black when out of bounds.
func (c *Canvas) At(x, y int) RGB {
	if x < 0 || y < 0 || x >= c.W || y >= c.H {
		return RGB{}
	}
	return c.Pix[y*c.W+x]
}

// Clear sets every pixel to black.
func (c *Canvas) Clear() {
	clear(c.Pix)
}

// Fade multiplies every channel by f, which should be in [0, 1].
func (c *Canvas) Fade(f float64) {
	for i, p := range c.Pix {
		c.Pix[i] = RGB{
			R: uint8(float64(p.R) * f),
			G: uint8(float64(p.G) * f),
			B: uint8(float64(p.B) * f),
		}
	}
}

// Line draws a line from x0, y0 to x1, y1 inclusive using Bresenham's
// algorithm. Pixels outside the canvas are skipped.
func (c *Canvas) Line(x0, y0, x1, y1 int, col RGB) {
	dx := abs(x1 - x0)
	dy := -abs(y1 - y0)
	sx := 1
	if x0 > x1 {
		sx = -1
	}
	sy := 1
	if y0 > y1 {
		sy = -1
	}
	e := dx + dy
	for {
		c.Set(x0, y0, col)
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * e
		if e2 >= dy {
			e += dy
			x0 += sx
		}
		if e2 <= dx {
			e += dx
			y0 += sy
		}
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
