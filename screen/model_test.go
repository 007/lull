package screen

import (
	"math/rand/v2"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

// dotEffect lights the top-left pixel every frame and counts calls.
type dotEffect struct {
	inits, updates int
	lastDT         time.Duration
}

func (d *dotEffect) Init(c *Canvas, rng *rand.Rand) { d.inits++ }

func (d *dotEffect) Update(c *Canvas, dt time.Duration) {
	d.updates++
	d.lastDT = dt
	c.Set(0, 0, RGB{255, 255, 255})
}

func TestModelResizeThenTickDraws(t *testing.T) {
	eff := &dotEffect{}
	var m tea.Model = NewModel("dot", eff, rand.New(rand.NewPCG(1, 2)), nil, MaxFPS, false)

	m, _ = m.Update(tickMsg(time.Now()))
	if eff.updates != 0 {
		t.Fatalf("Update called before any canvas existed")
	}

	m, _ = m.Update(tea.WindowSizeMsg{Width: 3, Height: 2})
	if eff.inits != 1 {
		t.Fatalf("inits = %d, want 1", eff.inits)
	}
	m, cmd := m.Update(tickMsg(time.Now()))
	if cmd == nil {
		t.Fatalf("tick did not schedule the next tick")
	}
	if eff.updates != 1 {
		t.Fatalf("updates = %d, want 1", eff.updates)
	}

	v := m.View()
	if !v.AltScreen {
		t.Errorf("AltScreen not set")
	}
	if v.WindowTitle != "dot" {
		t.Errorf("WindowTitle = %q, want %q", v.WindowTitle, "dot")
	}
	mm := m.(Model)
	if mm.canvas.W != 6 || mm.canvas.H != 8 {
		t.Errorf("canvas = %dx%d, want 6x8", mm.canvas.W, mm.canvas.H)
	}
}

func TestModelKeyPressQuits(t *testing.T) {
	m := NewModel("dot", &dotEffect{}, rand.New(rand.NewPCG(1, 2)), nil, MaxFPS, false)
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
	if cmd == nil {
		t.Fatalf("no command returned for key press")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("key press did not return tea.Quit")
	}
}

// TestModelBreakIgnoresKeys checks that with breakOnly set, ordinary keys
// do not quit and only ctrl+c does.
func TestModelBreakIgnoresKeys(t *testing.T) {
	m := NewModel("dot", &dotEffect{}, rand.New(rand.NewPCG(1, 2)), nil, MaxFPS, true)
	for _, key := range []tea.KeyPressMsg{
		{Code: 'x', Text: "x"},
		{Code: 'q', Text: "q"},
		{Code: tea.KeyEscape},
		{Code: tea.KeyEnter},
		{Code: 'd', Mod: tea.ModCtrl},
	} {
		_, cmd := m.Update(key)
		if cmd != nil {
			t.Errorf("key %q returned a command, want none", key.String())
		}
	}

	_, cmd := m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if cmd == nil {
		t.Fatalf("no command returned for ctrl+c")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("ctrl+c did not return tea.Quit")
	}
}

// TestModelFrameStep checks the first frame's step matches the requested
// frame rate and that out-of-range rates are clamped.
func TestModelFrameStep(t *testing.T) {
	tests := []struct {
		fps  int
		want time.Duration
	}{
		{10, 100 * time.Millisecond},
		{20, 50 * time.Millisecond},
		{30, time.Second / 30},
		{1, 100 * time.Millisecond},
		{60, time.Second / 30},
	}
	for _, tt := range tests {
		eff := &dotEffect{}
		var m tea.Model = NewModel("dot", eff, rand.New(rand.NewPCG(1, 2)), nil, tt.fps, false)
		m, _ = m.Update(tea.WindowSizeMsg{Width: 1, Height: 1})
		m.Update(tickMsg(time.Now()))
		if eff.lastDT != tt.want {
			t.Errorf("fps %d: first step %v, want %v", tt.fps, eff.lastDT, tt.want)
		}
	}
}

// TestModelCapsLongStep checks a stall does not produce a step longer
// than maxFrameStep.
func TestModelCapsLongStep(t *testing.T) {
	eff := &dotEffect{}
	var m tea.Model = NewModel("dot", eff, rand.New(rand.NewPCG(1, 2)), nil, MinFPS, false)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 1, Height: 1})
	start := time.Now()
	m, _ = m.Update(tickMsg(start))
	m.Update(tickMsg(start.Add(5 * time.Second)))
	if eff.lastDT != maxFrameStep {
		t.Errorf("step after a 5 s stall = %v, want %v", eff.lastDT, maxFrameStep)
	}
}
