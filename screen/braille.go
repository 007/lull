package screen

import (
	"fmt"
	"strings"
)

// litThreshold is the minimum channel value for a pixel to light its
// braille dot. It stops faded trails from leaving dim specks forever.
const litThreshold = 24

// dotBits maps a pixel offset within a 2x4 cell, indexed [y][x], to its
// bit in the Unicode braille block (U+2800).
var dotBits = [4][2]rune{
	{0x01, 0x08},
	{0x02, 0x10},
	{0x04, 0x20},
	{0x40, 0x80},
}

// Cell describes one lit terminal cell for a Filter.
type Cell struct {
	// Col and Row locate the cell on a Cols by Rows screen.
	Col, Row, Cols, Rows int
	// Time is the seconds the effect has been running.
	Time float64
	// Brightness is the largest channel of the cell's brightest lit
	// pixel, in [0, 255].
	Brightness int
}

// Filter recolors a lit cell.
type Filter func(Cell) RGB

// Tint returns a Filter that draws everything in shades of col, scaled
// by brightness.
func Tint(col RGB) Filter {
	return func(c Cell) RGB {
		return RGB{
			R: uint8(int(col.R) * c.Brightness / 255),
			G: uint8(int(col.G) * c.Brightness / 255),
			B: uint8(int(col.B) * c.Brightness / 255),
		}
	}
}

// Render converts the canvas to rows of colored braille characters.
// Each cell takes the color of its brightest lit pixel. When filter is
// not nil, each lit cell instead takes the filter's color; elapsed is
// passed to the filter as Cell.Time. Which dots are lit does not depend
// on the filter.
func Render(c *Canvas, filter Filter, elapsed float64) string {
	cols := c.W / 2
	rows := c.H / 4
	var b strings.Builder
	for row := range rows {
		if row > 0 {
			b.WriteByte('\n')
		}
		var cur RGB
		colored := false
		for col := range cols {
			glyph, color := cell(c, col*2, row*4)
			if glyph == 0 {
				b.WriteByte(' ')
				continue
			}
			if filter != nil {
				color = filter(Cell{
					Col: col, Row: row, Cols: cols, Rows: rows,
					Time:       elapsed,
					Brightness: brightness(color),
				})
			}
			if !colored || color != cur {
				fmt.Fprintf(&b, "\x1b[38;2;%d;%d;%dm", color.R, color.G, color.B)
				cur = color
				colored = true
			}
			b.WriteRune(0x2800 | glyph)
		}
		if colored {
			b.WriteString("\x1b[0m")
		}
	}
	return b.String()
}

// cell returns the braille dot bits and color for the 2x4 block whose
// top-left pixel is x0, y0. Bits are zero when no pixel is lit.
func cell(c *Canvas, x0, y0 int) (rune, RGB) {
	var bits rune
	var best RGB
	bestLevel := -1
	for dy := range 4 {
		for dx := range 2 {
			p := c.At(x0+dx, y0+dy)
			level := brightness(p)
			if level < litThreshold {
				continue
			}
			bits |= dotBits[dy][dx]
			if level > bestLevel {
				bestLevel = level
				best = p
			}
		}
	}
	return bits, best
}

func brightness(p RGB) int {
	return int(max(p.R, p.G, p.B))
}
