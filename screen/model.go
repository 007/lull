package screen

import (
	"math/rand/v2"
	"time"

	tea "charm.land/bubbletea/v2"
)

// MinFPS and MaxFPS bound the frame rate. At MinFPS a frame lasts
// exactly maxFrameStep, so the cap never slows effects down, and effects
// never take steps large enough to jump or overshoot.
const (
	MinFPS = 10
	MaxFPS = 30
)

// maxFrameStep caps dt so a stalled process (e.g. laptop sleep) does not
// make effects jump far ahead on the next frame.
const maxFrameStep = time.Second / MinFPS

type tickMsg time.Time

// Model runs an Effect inside a Bubble Tea program. Any key press quits,
// unless breakOnly is set, in which case only ctrl+c quits.
type Model struct {
	title     string
	filter    Filter
	effect    Effect
	rng       *rand.Rand
	breakOnly bool
	canvas    *Canvas
	// interval is the target time between frames.
	interval time.Duration
	last     time.Time
	// elapsed is the effect's running time in seconds, for filters.
	elapsed float64
}

// NewModel returns a Model that runs effect at fps frames per second,
// seeded from rng, and sets the terminal window title to title. fps is
// clamped to [MinFPS, MaxFPS]. A non-nil filter recolors every cell (see
// Render). With breakOnly set, ordinary key presses are ignored and only
// ctrl+c (or SIGINT/SIGTERM, which Bubble Tea handles) ends the program.
func NewModel(title string, effect Effect, rng *rand.Rand, filter Filter, fps int, breakOnly bool) Model {
	fps = max(MinFPS, min(MaxFPS, fps))
	return Model{
		title:     title,
		effect:    effect,
		rng:       rng,
		filter:    filter,
		breakOnly: breakOnly,
		interval:  time.Second / time.Duration(fps),
	}
}

func tick(interval time.Duration) tea.Cmd {
	return tea.Tick(interval, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// Init starts the frame timer.
func (m Model) Init() tea.Cmd {
	return tick(m.interval)
}

// Update handles resize, frame ticks, and key presses.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.canvas = NewCanvas(msg.Width*2, msg.Height*4)
		m.effect.Init(m.canvas, m.rng)
		return m, nil
	case tickMsg:
		now := time.Time(msg)
		dt := m.interval
		if !m.last.IsZero() {
			dt = min(now.Sub(m.last), maxFrameStep)
		}
		m.last = now
		m.elapsed += dt.Seconds()
		if m.canvas != nil {
			m.effect.Update(m.canvas, dt)
		}
		return m, tick(m.interval)
	case tea.KeyPressMsg:
		if m.breakOnly && msg.String() != "ctrl+c" {
			return m, nil
		}
		return m, tea.Quit
	}
	return m, nil
}

// View renders the canvas full screen in the alternate screen buffer
// and sets the window title.
func (m Model) View() tea.View {
	content := ""
	if m.canvas != nil {
		content = Render(m.canvas, m.filter, m.elapsed)
	}
	v := tea.NewView(content)
	v.AltScreen = true
	v.WindowTitle = m.title
	return v
}
