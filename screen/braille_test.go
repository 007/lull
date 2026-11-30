package screen

import (
	"strings"
	"testing"
)

const reset = "\x1b[0m"

func TestRenderSingleDots(t *testing.T) {
	white := RGB{255, 255, 255}
	want := map[[2]int]rune{
		{0, 0}: 0x2801, {0, 1}: 0x2802, {0, 2}: 0x2804, {1, 0}: 0x2808,
		{1, 1}: 0x2810, {1, 2}: 0x2820, {0, 3}: 0x2840, {1, 3}: 0x2880,
	}
	for pos, glyph := range want {
		c := NewCanvas(2, 4)
		c.Set(pos[0], pos[1], white)
		got := Render(c, nil, 0)
		expected := "\x1b[38;2;255;255;255m" + string(glyph) + reset
		if got != expected {
			t.Errorf("dot %v: got %q, want %q", pos, got, expected)
		}
	}
}

func TestRenderFullAndEmptyCells(t *testing.T) {
	c := NewCanvas(4, 4)
	for y := range 4 {
		for x := range 2 {
			c.Set(x, y, RGB{10, 200, 30})
		}
	}
	got := Render(c, nil, 0)
	want := "\x1b[38;2;10;200;30m⣿ " + reset
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestRenderEmptyRowHasNoEscapes(t *testing.T) {
	c := NewCanvas(4, 8)
	got := Render(c, nil, 0)
	if got != "  \n  " {
		t.Fatalf("got %q, want two blank rows", got)
	}
}

func TestRenderUsesBrightestPixelColor(t *testing.T) {
	c := NewCanvas(2, 4)
	c.Set(0, 0, RGB{50, 0, 0})
	c.Set(1, 3, RGB{0, 0, 220})
	got := Render(c, nil, 0)
	if !strings.HasPrefix(got, "\x1b[38;2;0;0;220m") {
		t.Fatalf("got %q, want blue cell color", got)
	}
}

func TestRenderDimPixelsUnlit(t *testing.T) {
	c := NewCanvas(2, 4)
	c.Set(0, 0, RGB{litThreshold - 1, 0, 0})
	if got := Render(c, nil, 0); got != " " {
		t.Fatalf("got %q, want blank", got)
	}
}

func TestRenderSkipsRepeatedColor(t *testing.T) {
	c := NewCanvas(4, 4)
	c.Set(0, 0, RGB{255, 0, 0})
	c.Set(2, 0, RGB{255, 0, 0})
	got := Render(c, nil, 0)
	if n := strings.Count(got, "\x1b[38;2;"); n != 1 {
		t.Fatalf("got %d color escapes in %q, want 1", n, got)
	}
}

func TestRenderTintUsesBrightness(t *testing.T) {
	tint := RGB{255, 170, 221}
	tests := []struct {
		name  string
		pixel RGB
		want  string
	}{
		{"white gives the tint", RGB{255, 255, 255}, "\x1b[38;2;255;170;221m"},
		{"mid grey gives half", RGB{128, 128, 128}, "\x1b[38;2;128;85;110m"},
		{"color uses its brightest channel", RGB{0, 255, 40}, "\x1b[38;2;255;170;221m"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewCanvas(2, 4)
			c.Set(0, 0, tt.pixel)
			got := Render(c, Tint(tint), 0)
			if !strings.HasPrefix(got, tt.want) {
				t.Fatalf("got %q, want prefix %q", got, tt.want)
			}
		})
	}
}

func TestRenderTintDoesNotChangeLitDots(t *testing.T) {
	black := RGB{}
	c := NewCanvas(2, 4)
	c.Set(0, 0, RGB{litThreshold - 1, 0, 0})
	c.Set(1, 0, RGB{200, 200, 200})
	got := Render(c, Tint(black), 0)
	want := "\x1b[38;2;0;0;0m\u2808" + reset
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestRenderPassesCellToFilter(t *testing.T) {
	c := NewCanvas(6, 8)
	c.Set(2, 4, RGB{0, 90, 0})
	var seen []Cell
	record := func(cell Cell) RGB {
		seen = append(seen, cell)
		return RGB{1, 2, 3}
	}
	got := Render(c, record, 2.5)
	want := Cell{Col: 1, Row: 1, Cols: 3, Rows: 2, Time: 2.5, Brightness: 90}
	if len(seen) != 1 || seen[0] != want {
		t.Fatalf("filter saw %+v, want one call with %+v", seen, want)
	}
	if !strings.Contains(got, "\x1b[38;2;1;2;3m") {
		t.Fatalf("got %q, want the filter's color", got)
	}
}
