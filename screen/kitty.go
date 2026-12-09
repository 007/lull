package screen

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"fmt"
	"strings"
)

// kittyChunk is the largest base64 payload the kitty graphics protocol
// allows in one escape code. It is a multiple of 4, as every chunk but
// the last must be.
const kittyChunk = 4096

// RenderKitty encodes the canvas as a kitty graphics protocol image with
// the given image id, scaled to fill cols by rows terminal cells from the
// top-left corner. Each pixel keeps its own color; pixels dimmer than
// litThreshold are black, as in Render. When filter is not nil it
// recolors each lit pixel, given the Col and Row of the pixel's cell.
//
// The returned string saves the cursor, moves it home, transmits and
// places the image without moving the cursor, then restores the cursor.
// Responses from the terminal are suppressed so they never reach the
// input reader. Retransmitting an id replaces that image and its
// placement.
func RenderKitty(c *Canvas, filter Filter, elapsed float64, id uint32, cols, rows int) string {
	pix := make([]byte, 0, len(c.Pix)*3)
	for y := range c.H {
		for x := range c.W {
			p := c.Pix[y*c.W+x]
			level := brightness(p)
			if level < litThreshold {
				pix = append(pix, 0, 0, 0)
				continue
			}
			if filter != nil {
				p = filter(Cell{
					Col: x / 2, Row: y / 4, Cols: cols, Rows: rows,
					Time:       elapsed,
					Brightness: level,
				})
			}
			pix = append(pix, p.R, p.G, p.B)
		}
	}

	var z bytes.Buffer
	zw, err := zlib.NewWriterLevel(&z, zlib.BestSpeed)
	if err != nil {
		// BestSpeed is a valid level, so this cannot happen.
		panic(err)
	}
	zw.Write(pix)
	zw.Close()
	payload := base64.StdEncoding.EncodeToString(z.Bytes())

	var b strings.Builder
	b.WriteString("\x1b7\x1b[H")
	first := true
	for {
		n := min(len(payload), kittyChunk)
		chunk := payload[:n]
		payload = payload[n:]
		more := 0
		if len(payload) > 0 {
			more = 1
		}
		if first {
			fmt.Fprintf(&b, "\x1b_Ga=T,f=24,o=z,s=%d,v=%d,i=%d,c=%d,r=%d,C=1,q=2,m=%d;%s\x1b\\",
				c.W, c.H, id, cols, rows, more, chunk)
			first = false
		} else {
			fmt.Fprintf(&b, "\x1b_Gm=%d,q=2;%s\x1b\\", more, chunk)
		}
		if more == 0 {
			break
		}
	}
	b.WriteString("\x1b8")
	return b.String()
}

// kittyQueryID is the image id of the support query. It differs from
// the ids frames use, and a query never stores an image.
const kittyQueryID = 31

// kittyQuery asks the terminal whether it supports the kitty graphics
// protocol by sending a one-pixel image with a=q. A terminal with support
// replies with an APC "G" response carrying kittyQueryID and "OK"; one
// without support ignores it.
const kittyQuery = "\x1b_Gi=31,s=1,v=1,a=q,t=d,f=24;AAAA\x1b\\"

// DeleteKitty returns the escape code that deletes the kitty image with
// the given id, its placements, and its stored data.
func DeleteKitty(id uint32) string {
	return fmt.Sprintf("\x1b_Ga=d,d=I,i=%d,q=2\x1b\\", id)
}
