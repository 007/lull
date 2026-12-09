// Command lull is a terminal screensaver. Press any key to exit, or with
// --break, only ctrl+c.
package main

import (
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	"lull/screen"
)

func main() {
	opts, err := parseArgs(os.Args[1:])
	if err == errHelp {
		printUsage(os.Stdout)
		return
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "lull: %v\n\n", err)
		printUsage(os.Stderr)
		os.Exit(2)
	}

	if opts.fps < screen.MinFPS || opts.fps > screen.MaxFPS {
		fmt.Fprintf(os.Stderr, "lull: --fps: %d is outside %d to %d\n", opts.fps, screen.MinFPS, screen.MaxFPS)
		os.Exit(2)
	}

	var filter screen.Filter
	if opts.filter != "" {
		f, err := parseFilter(opts.filter)
		if err != nil {
			fmt.Fprintf(os.Stderr, "lull: --filter: %v\n", err)
			os.Exit(2)
		}
		filter = f
	}

	if opts.list {
		for _, name := range effectNames() {
			fmt.Println(name)
		}
		return
	}

	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	name := opts.effect
	if name == "" {
		names := effectNames()
		name = names[rng.IntN(len(names))]
	}
	newEffect, ok := effects[name]
	if !ok {
		fmt.Fprintf(os.Stderr, "lull: unknown effect %q; available: %s\n", name, strings.Join(effectNames(), ", "))
		os.Exit(2)
	}
	if filter == nil {
		if defaultName, ok := defaultFilters[name]; ok {
			filter = filters[defaultName]()
		}
	}

	p := tea.NewProgram(screen.NewModel(name, newEffect(), rng, filter, opts.fps, opts.breakOnly, opts.gfx))
	final, err := p.Run()
	if m, ok := final.(screen.Model); ok && m.Gfx() {
		fmt.Fprint(os.Stdout, screen.ClearKitty())
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "lull: %v\n", err)
		os.Exit(1)
	}
}

// options holds the parsed command line.
type options struct {
	breakOnly bool
	effect    string
	filter    string
	fps       int
	gfx       bool
	list      bool
}

// errHelp is returned by parseArgs when -h or --help is given.
var errHelp = errors.New("help requested")

// parseArgs parses the command-line arguments, without the program name.
// Flags take two dashes and may come before or after the effect name.
// A flag value is either the next argument or follows "=", as in
// "--fps 20" or "--fps=20".
func parseArgs(args []string) (options, error) {
	opts := options{fps: screen.MaxFPS}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "-h" || arg == "--help" {
			return opts, errHelp
		}
		if !strings.HasPrefix(arg, "-") {
			if opts.effect != "" {
				return opts, fmt.Errorf("unexpected argument %q", arg)
			}
			opts.effect = arg
			continue
		}
		if !strings.HasPrefix(arg, "--") {
			return opts, fmt.Errorf("unknown flag %s; flags take two dashes", arg)
		}

		name, value, hasValue := strings.Cut(arg[2:], "=")
		switch name {
		case "break", "gfx", "list":
			if hasValue {
				return opts, fmt.Errorf("flag --%s takes no value", name)
			}
			switch name {
			case "break":
				opts.breakOnly = true
			case "gfx":
				opts.gfx = true
			default:
				opts.list = true
			}
		case "filter", "fps":
			if !hasValue {
				if i+1 == len(args) {
					return opts, fmt.Errorf("flag --%s needs a value", name)
				}
				i++
				value = args[i]
			}
			if name == "filter" {
				opts.filter = value
				continue
			}
			n, err := strconv.Atoi(value)
			if err != nil {
				return opts, fmt.Errorf("flag --fps: %q is not a whole number", value)
			}
			opts.fps = n
		default:
			return opts, fmt.Errorf("unknown flag %s", arg)
		}
	}
	return opts, nil
}

// printUsage writes the help text to w.
func printUsage(w io.Writer) {
	fmt.Fprintf(w, `usage: lull [--list] [--fps n] [--filter color] [--break] [--gfx] [effect]

effects: %s
  --break
    	ignore key presses; exit only on ctrl+c or SIGINT/SIGTERM
  --filter color
    	recolor output: a hex color such as fad or #ffaadd, or one of: %s
  --fps n
    	frames per second, n from %d to %d (default %d)
  --gfx
    	draw with the kitty graphics protocol (kitty, ghostty, iterm2) when
    	supported, falling back to braille
  --list
    	print available effects and exit
`, strings.Join(effectNames(), ", "), strings.Join(filterNames(), ", "), screen.MinFPS, screen.MaxFPS, screen.MaxFPS)
}

// effectNames returns the registered effect names in sorted order.
func effectNames() []string {
	names := make([]string, 0, len(effects))
	for name := range effects {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}
