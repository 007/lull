package screen

import "testing"

func TestSetOutOfBoundsIgnored(t *testing.T) {
	c := NewCanvas(2, 2)
	white := RGB{255, 255, 255}
	for _, p := range [][2]int{{-1, 0}, {0, -1}, {2, 0}, {0, 2}} {
		c.Set(p[0], p[1], white)
	}
	for i, p := range c.Pix {
		if p != (RGB{}) {
			t.Fatalf("pixel %d changed: %v", i, p)
		}
	}
	if got := c.At(5, 5); got != (RGB{}) {
		t.Fatalf("At out of bounds = %v, want black", got)
	}
}

func TestFade(t *testing.T) {
	c := NewCanvas(1, 1)
	c.Set(0, 0, RGB{200, 100, 3})
	c.Fade(0.5)
	if got, want := c.At(0, 0), (RGB{100, 50, 1}); got != want {
		t.Fatalf("Fade(0.5) = %v, want %v", got, want)
	}
}

func TestClear(t *testing.T) {
	c := NewCanvas(2, 1)
	c.Set(1, 0, RGB{1, 2, 3})
	c.Clear()
	if got := c.At(1, 0); got != (RGB{}) {
		t.Fatalf("after Clear = %v, want black", got)
	}
}

func TestLine(t *testing.T) {
	tests := []struct {
		name           string
		x0, y0, x1, y1 int
		want           [][2]int
	}{
		{"horizontal", 0, 1, 3, 1, [][2]int{{0, 1}, {1, 1}, {2, 1}, {3, 1}}},
		{"diagonal reversed", 3, 3, 0, 0, [][2]int{{0, 0}, {1, 1}, {2, 2}, {3, 3}}},
		{"single point", 2, 2, 2, 2, [][2]int{{2, 2}}},
	}
	col := RGB{9, 9, 9}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewCanvas(4, 4)
			c.Line(tt.x0, tt.y0, tt.x1, tt.y1, col)
			want := map[[2]int]bool{}
			for _, p := range tt.want {
				want[p] = true
			}
			for y := range c.H {
				for x := range c.W {
					lit := c.At(x, y) == col
					if lit != want[[2]int{x, y}] {
						t.Errorf("pixel (%d,%d) lit=%v, want %v", x, y, lit, !lit)
					}
				}
			}
		})
	}
}

func TestLineClipsOffCanvas(t *testing.T) {
	c := NewCanvas(4, 4)
	c.Line(-10, 1, 10, 1, RGB{1, 1, 1})
	for x := range 4 {
		if c.At(x, 1) != (RGB{1, 1, 1}) {
			t.Errorf("pixel (%d,1) not drawn", x)
		}
	}
}
