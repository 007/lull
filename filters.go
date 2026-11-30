package main

import (
	"math/rand/v2"
	"slices"

	"lull/effects/fire"
	"lull/screen"
)

// filters lists every named --filter value. Add a new filter by adding a
// line here; any other --filter value is read as a hex color to tint
// with.
var filters = map[string]func() screen.Filter{
	"fire": func() screen.Filter {
		return func(c screen.Cell) screen.RGB {
			return fire.Palette(float64(c.Brightness) / 255)
		}
	},
	// Rainbow blobs from Perlin noise, a new pattern each run.
	"noise": func() screen.Filter {
		return screen.NoiseRainbow(rand.Uint64())
	},
	"rainbow": screen.Rainbow,
	// Black through deep purple, magenta, and orange to yellow.
	"sunset": func() screen.Filter {
		return screen.Ramp(
			screen.RGB{},
			screen.RGB{R: 60, G: 10, B: 100},
			screen.RGB{R: 200, G: 30, B: 150},
			screen.RGB{R: 255, G: 130, B: 30},
			screen.RGB{R: 255, G: 230, B: 80},
		)
	},
}

// parseFilter turns a --filter value into a Filter: a name from filters,
// or else a hex color to tint with.
func parseFilter(s string) (screen.Filter, error) {
	if newFilter, ok := filters[s]; ok {
		return newFilter(), nil
	}
	col, err := screen.ParseHex(s)
	if err != nil {
		return nil, err
	}
	return screen.Tint(col), nil
}

// filterNames returns the named filters in sorted order.
func filterNames() []string {
	names := make([]string, 0, len(filters))
	for name := range filters {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}
