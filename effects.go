package main

import (
	"lull/effects/boids"
	"lull/effects/fire"
	"lull/effects/mystify"
	"lull/effects/plasma"
	"lull/effects/starfield"
	"lull/screen"
)

// effects lists every runnable effect by command-line name. Add a new
// effect by importing its package and adding a line here.
var effects = map[string]func() screen.Effect{
	"boids":     boids.New,
	"bwplasma":  plasma.New,
	"fire":      fire.New,
	"mystify":   mystify.New,
	"plasma":    plasma.NewGradient,
	"starfield": starfield.New,
}

// defaultFilters names the filter an effect uses when --filter is not
// given. Effects not listed here draw in their own colors.
var defaultFilters = map[string]string{
	"fire":   "fire",
	"plasma": "sunset",
}
