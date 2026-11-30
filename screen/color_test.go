package screen

import "testing"

func TestHSV(t *testing.T) {
	tests := []struct {
		h, s, v float64
		want    RGB
	}{
		{0, 1, 1, RGB{255, 0, 0}},
		{120, 1, 1, RGB{0, 255, 0}},
		{240, 1, 1, RGB{0, 0, 255}},
		{360, 1, 1, RGB{255, 0, 0}},
		{-120, 1, 1, RGB{0, 0, 255}},
		{90, 0, 1, RGB{255, 255, 255}},
		{90, 1, 0, RGB{0, 0, 0}},
	}
	for _, tt := range tests {
		if got := HSV(tt.h, tt.s, tt.v); got != tt.want {
			t.Errorf("HSV(%v, %v, %v) = %v, want %v", tt.h, tt.s, tt.v, got, tt.want)
		}
	}
}

func TestParseHex(t *testing.T) {
	tests := []struct {
		in   string
		want RGB
	}{
		{"fad", RGB{0xff, 0xaa, 0xdd}},
		{"#fad", RGB{0xff, 0xaa, 0xdd}},
		{"FfAaDd", RGB{0xff, 0xaa, 0xdd}},
		{"#102030", RGB{0x10, 0x20, 0x30}},
	}
	for _, tt := range tests {
		got, err := ParseHex(tt.in)
		if err != nil || got != tt.want {
			t.Errorf("ParseHex(%q) = %v, %v; want %v", tt.in, got, err, tt.want)
		}
	}
	for _, bad := range []string{"", "#", "fa", "ffaad", "ggg", "#ffaaddee", "+fad"} {
		if _, err := ParseHex(bad); err == nil {
			t.Errorf("ParseHex(%q) succeeded, want error", bad)
		}
	}
}

func TestRainbow(t *testing.T) {
	f := Rainbow()
	base := Cell{Col: 0, Row: 0, Cols: 80, Rows: 24, Brightness: 255}
	if got, want := f(base), (RGB{255, 0, 0}); got != want {
		t.Errorf("origin at t=0 = %v, want red %v", got, want)
	}

	across := base
	across.Col = 40
	if got, want := f(across), (RGB{0, 255, 255}); got != want {
		t.Errorf("half the width across = %v, want cyan %v", got, want)
	}

	down := base
	down.Row = 20
	if got, want := f(down), f(across); got != want {
		t.Errorf("20 rows down = %v, want the same band as 40 columns across %v", got, want)
	}

	later := base
	later.Time = 2
	if got, want := f(later), (RGB{0, 0, 255}); got != want {
		t.Errorf("origin at t=2 = %v, want blue %v after scrolling 120 degrees", got, want)
	}

	dim := base
	dim.Brightness = 0
	if got := f(dim); got != (RGB{}) {
		t.Errorf("zero brightness = %v, want black", got)
	}
}

func TestRamp(t *testing.T) {
	f := Ramp(RGB{0, 0, 0}, RGB{200, 100, 0}, RGB{255, 255, 255})
	tests := []struct {
		level int
		want  RGB
	}{
		{0, RGB{0, 0, 0}},
		{255, RGB{255, 255, 255}},
		{255 / 4, RGB{99, 49, 0}},
		{255 / 2, RGB{199, 100, 0}},
		{191, RGB{227, 177, 127}},
	}
	for _, tt := range tests {
		if got := f(Cell{Brightness: tt.level}); got != tt.want {
			t.Errorf("Ramp at %d = %v, want %v", tt.level, got, tt.want)
		}
	}
	single := Ramp(RGB{9, 8, 7})
	if got := single(Cell{Brightness: 100}); got != (RGB{9, 8, 7}) {
		t.Errorf("one-stop Ramp = %v, want the stop", got)
	}
}
