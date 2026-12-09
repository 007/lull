package main

import (
	"testing"

	"lull/screen"
)

func TestParseFilter(t *testing.T) {
	tests := []struct {
		in    string
		level int
		want  screen.RGB
	}{
		{"fad", 255, screen.RGB{R: 0xff, G: 0xaa, B: 0xdd}},
		{"#fad", 0, screen.RGB{}},
		{"fire", 255, screen.RGB{R: 255, G: 255, B: 255}},
		{"fire", 128, screen.RGB{R: 255, G: 129}},
		{"fire", 0, screen.RGB{}},
		{"sunset", 255, screen.RGB{R: 255, G: 230, B: 80}},
		{"sunset", 0, screen.RGB{}},
	}
	for _, tt := range tests {
		f, err := parseFilter(tt.in)
		if err != nil {
			t.Fatalf("parseFilter(%q): %v", tt.in, err)
		}
		if got := f(screen.Cell{Brightness: tt.level}); got != tt.want {
			t.Errorf("parseFilter(%q)(%d) = %v, want %v", tt.in, tt.level, got, tt.want)
		}
	}
	for _, name := range filterNames() {
		if _, err := parseFilter(name); err != nil {
			t.Errorf("parseFilter(%q): %v", name, err)
		}
	}
	for _, bad := range []string{"Fire", "flame", "Rainbow", "zz"} {
		if _, err := parseFilter(bad); err == nil {
			t.Errorf("parseFilter(%q) succeeded, want error", bad)
		}
	}
}

func TestParseArgs(t *testing.T) {
	defaults := options{fps: screen.MaxFPS}
	tests := []struct {
		args []string
		want options
	}{
		{nil, defaults},
		{[]string{"starfield"}, options{fps: screen.MaxFPS, effect: "starfield"}},
		{[]string{"--list"}, options{fps: screen.MaxFPS, list: true}},
		{[]string{"--break"}, options{fps: screen.MaxFPS, breakOnly: true}},
		{[]string{"--gfx"}, options{fps: screen.MaxFPS, gfx: true}},
		{[]string{"--fps", "12"}, options{fps: 12}},
		{[]string{"--fps=12"}, options{fps: 12}},
		{[]string{"--filter", "fad"}, options{fps: screen.MaxFPS, filter: "fad"}},
		{[]string{"--filter=#ffaadd"}, options{fps: screen.MaxFPS, filter: "#ffaadd"}},
		// Flags may come before or after the effect name.
		{[]string{"--break", "fire", "--fps", "15"}, options{fps: 15, effect: "fire", breakOnly: true}},
		// Range is checked by the caller, not the parser.
		{[]string{"--fps", "-5"}, options{fps: -5}},
	}
	for _, tt := range tests {
		got, err := parseArgs(tt.args)
		if err != nil {
			t.Errorf("parseArgs(%q): %v", tt.args, err)
			continue
		}
		if got != tt.want {
			t.Errorf("parseArgs(%q) = %+v, want %+v", tt.args, got, tt.want)
		}
	}

	for _, args := range [][]string{{"-h"}, {"--help"}, {"fire", "--help"}} {
		if _, err := parseArgs(args); err != errHelp {
			t.Errorf("parseArgs(%q) error = %v, want errHelp", args, err)
		}
	}

	bad := [][]string{
		{"-fps", "10"},
		{"-break"},
		{"-x"},
		{"--x"},
		{"--fps"},
		{"--filter"},
		{"--fps", "ten"},
		{"--fps="},
		{"--list=true"},
		{"--break=false"},
		{"--gfx=true"},
		{"fire", "plasma"},
	}
	for _, args := range bad {
		if _, err := parseArgs(args); err == nil || err == errHelp {
			t.Errorf("parseArgs(%q) error = %v, want a parse error", args, err)
		}
	}
}
