package screen

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"io"
	"math/rand/v2"
	"regexp"
	"strings"
	"testing"
)

var kittyCode = regexp.MustCompile(`\x1b_G([^;]*);([^\x1b]*)\x1b\\`)

// decodeKitty splits RenderKitty output into the control data of each
// escape code and the decoded pixel bytes.
func decodeKitty(t *testing.T, out string) ([]string, []byte) {
	t.Helper()
	if !strings.HasPrefix(out, "\x1b7\x1b[H") || !strings.HasSuffix(out, "\x1b8") {
		t.Fatalf("output does not save, home, and restore the cursor: %q", out)
	}
	var controls []string
	var payload strings.Builder
	matches := kittyCode.FindAllStringSubmatch(out, -1)
	for i, m := range matches {
		controls = append(controls, m[1])
		if len(m[2]) > kittyChunk {
			t.Errorf("chunk %d is %d bytes, over %d", i, len(m[2]), kittyChunk)
		}
		if i < len(matches)-1 && len(m[2])%4 != 0 {
			t.Errorf("chunk %d is %d bytes, not a multiple of 4", i, len(m[2]))
		}
		payload.WriteString(m[2])
	}
	z, err := base64.StdEncoding.DecodeString(payload.String())
	if err != nil {
		t.Fatalf("payload is not base64: %v", err)
	}
	zr, err := zlib.NewReader(bytes.NewReader(z))
	if err != nil {
		t.Fatalf("payload is not zlib: %v", err)
	}
	pix, err := io.ReadAll(zr)
	if err != nil {
		t.Fatalf("reading zlib payload: %v", err)
	}
	return controls, pix
}

func TestRenderKittyPixels(t *testing.T) {
	c := NewCanvas(2, 4)
	c.Set(0, 0, RGB{10, 200, 30})
	c.Set(1, 0, RGB{20, 20, 20}) // below litThreshold
	c.Set(1, 3, RGB{255, 0, 255})

	controls, pix := decodeKitty(t, RenderKitty(c, nil, 0, 7, 1, 1))
	if len(controls) != 1 {
		t.Fatalf("got %d escape codes, want 1", len(controls))
	}
	want := "a=T,f=24,o=z,s=2,v=4,i=7,c=1,r=1,C=1,q=2,m=0"
	if controls[0] != want {
		t.Errorf("control data = %q, want %q", controls[0], want)
	}
	expected := make([]byte, 2*4*3)
	copy(expected[0:], []byte{10, 200, 30})
	copy(expected[(3*2+1)*3:], []byte{255, 0, 255})
	if !bytes.Equal(pix, expected) {
		t.Errorf("pixels = %v, want %v", pix, expected)
	}
}

func TestRenderKittyFilter(t *testing.T) {
	c := NewCanvas(4, 4)
	c.Set(3, 2, RGB{0, 128, 0})
	var got Cell
	filter := func(cell Cell) RGB {
		got = cell
		return RGB{1, 2, 3}
	}

	_, pix := decodeKitty(t, RenderKitty(c, filter, 1.5, 1, 2, 1))
	want := Cell{Col: 1, Row: 0, Cols: 2, Rows: 1, Time: 1.5, Brightness: 128}
	if got != want {
		t.Errorf("filter got %+v, want %+v", got, want)
	}
	i := (2*4 + 3) * 3
	if !bytes.Equal(pix[i:i+3], []byte{1, 2, 3}) {
		t.Errorf("filtered pixel = %v, want [1 2 3]", pix[i:i+3])
	}
}

// TestRenderKittyChunks checks that a frame too large for one escape code
// is split with m=1 on every chunk but the last, and that later chunks
// carry only the m and q keys.
func TestRenderKittyChunks(t *testing.T) {
	c := NewCanvas(200, 200)
	// Random pixels, so zlib cannot shrink the frame to one chunk.
	rng := rand.New(rand.NewPCG(1, 2))
	for i := range c.Pix {
		c.Pix[i] = RGB{uint8(rng.Uint32()), uint8(rng.Uint32()), 255}
	}
	controls, pix := decodeKitty(t, RenderKitty(c, nil, 0, 1, 100, 50))
	if len(controls) < 2 {
		t.Fatalf("got %d escape codes, want several", len(controls))
	}
	if !strings.HasSuffix(controls[0], ",m=1") {
		t.Errorf("first chunk control = %q, want m=1", controls[0])
	}
	for i, ctl := range controls[1:] {
		want := "m=1,q=2"
		if i == len(controls)-2 {
			want = "m=0,q=2"
		}
		if ctl != want {
			t.Errorf("chunk %d control = %q, want %q", i+1, ctl, want)
		}
	}
	if len(pix) != 200*200*3 {
		t.Errorf("decoded %d bytes, want %d", len(pix), 200*200*3)
	}
}

// TestClearKittyDeletesBothImages checks that ClearKitty removes both ids
// the model alternates between.
func TestClearKittyDeletesBothImages(t *testing.T) {
	got := ClearKitty()
	for _, want := range []string{"a=d,d=I,i=1,q=2", "a=d,d=I,i=2,q=2"} {
		if !strings.Contains(got, want) {
			t.Errorf("ClearKitty() = %q, missing %q", got, want)
		}
	}
}
