package screen

import (
	"math/rand/v2"
	"time"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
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
	// probeGfx is set while waiting for the terminal to answer the
	// kitty graphics support query.
	probeGfx bool
	// gfxQueried is set once the support query has been sent.
	gfxQueried bool
	// gfx draws with the kitty graphics protocol instead of braille. It
	// is set once the terminal confirms support.
	gfx bool
	// frame counts drawn frames, to alternate kitty image ids.
	frame  uint32
	canvas *Canvas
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
// With gfx set, the model asks the terminal on its first frame whether it
// supports the kitty graphics protocol and draws braille until it answers
// yes. From then on
// frames are kitty images (see RenderKitty) and the text view stays
// empty. A terminal that never answers keeps braille.
func NewModel(title string, effect Effect, rng *rand.Rand, filter Filter, fps int, breakOnly, gfx bool) Model {
	fps = max(MinFPS, min(MaxFPS, fps))
	return Model{
		title:     title,
		effect:    effect,
		rng:       rng,
		filter:    filter,
		breakOnly: breakOnly,
		probeGfx:  gfx,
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

// Update handles resize, frame ticks, the kitty support reply, and key
// presses.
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
		cmd := tick(m.interval)
		if m.probeGfx && !m.gfxQueried {
			m.gfxQueried = true
			cmd = tea.Batch(cmd, queryKitty())
		}
		if m.canvas == nil {
			return m, cmd
		}
		m.effect.Update(m.canvas, dt)
		if !m.gfx {
			return m, cmd
		}
		return m, tea.Batch(cmd, tea.Raw(m.drawKitty()))
	case uv.KittyGraphicsEvent:
		if m.probeGfx && msg.Options.ID == kittyQueryID {
			m.probeGfx = false
			m.gfx = string(msg.Payload) == "OK"
		}
		return m, nil
	case tea.KeyPressMsg:
		if m.breakOnly && msg.String() != "ctrl+c" {
			return m, nil
		}
		return m, tea.Quit
	}
	return m, nil
}

// queryKitty sends the kitty graphics support query, then clears and
// redraws the screen. Terminals without the protocol print the query as
// text, and the clear erases it. The model sends the query on its first
// frame rather than from Init because Bubble Tea writes output queued at
// startup before it switches to the alternate screen, which would leave
// the text on the main screen.
func queryKitty() tea.Cmd {
	return tea.Sequence(tea.Raw(kittyQuery), tea.ClearScreen)
}

// drawKitty returns the escape codes for the next kitty frame. Frames
// alternate between image ids 1 and 2: the new image is placed before
// the previous one is deleted, so the screen never shows a gap.
func (m *Model) drawKitty() string {
	m.frame++
	id := m.frame%2 + 1
	prev := 3 - id
	cols, rows := m.canvas.W/2, m.canvas.H/4
	return RenderKitty(m.canvas, m.filter, m.elapsed, id, cols, rows) + DeleteKitty(prev)
}

// Gfx reports whether the terminal confirmed kitty graphics support and
// the model switched to drawing kitty images.
func (m Model) Gfx() bool {
	return m.gfx
}

// ClearKitty returns the escape codes that delete every image gfx mode
// draws. Write it after the program exits, and only when Gfx reports
// true: Bubble Tea flushes queued output after leaving the alternate
// screen, so the last frame can land on the main screen, while a
// terminal without the protocol would print the codes as text.
func ClearKitty() string {
	return DeleteKitty(1) + DeleteKitty(2)
}

// View renders the canvas full screen in the alternate screen buffer
// and sets the window title.
func (m Model) View() tea.View {
	content := ""
	if m.canvas != nil && !m.gfx {
		content = Render(m.canvas, m.filter, m.elapsed)
	}
	v := tea.NewView(content)
	v.AltScreen = true
	v.WindowTitle = m.title
	return v
}
