package screen

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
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
	var m tea.Model = NewModel("dot", eff, rand.New(rand.NewPCG(1, 2)), nil, MaxFPS, false, false)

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
	m := NewModel("dot", &dotEffect{}, rand.New(rand.NewPCG(1, 2)), nil, MaxFPS, false, false)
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
	m := NewModel("dot", &dotEffect{}, rand.New(rand.NewPCG(1, 2)), nil, MaxFPS, true, false)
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
		var m tea.Model = NewModel("dot", eff, rand.New(rand.NewPCG(1, 2)), nil, tt.fps, false, false)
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
	var m tea.Model = NewModel("dot", eff, rand.New(rand.NewPCG(1, 2)), nil, MinFPS, false, false)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 1, Height: 1})
	start := time.Now()
	m, _ = m.Update(tickMsg(start))
	m.Update(tickMsg(start.Add(5 * time.Second)))
	if eff.lastDT != maxFrameStep {
		t.Errorf("step after a 5 s stall = %v, want %v", eff.lastDT, maxFrameStep)
	}
}

// TestModelGfxSendsKittyFrames checks that gfx mode leaves the text view
// empty and sends each frame as a kitty image, alternating image ids and
// deleting the previous one.
func TestModelGfxSendsKittyFrames(t *testing.T) {
	var m tea.Model = NewModel("dot", &dotEffect{}, rand.New(rand.NewPCG(1, 2)), nil, MaxFPS, false, true)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 3, Height: 2})
	m, _ = m.Update(kittyReply(kittyQueryID, "OK"))

	for _, ids := range [][2]uint32{{2, 1}, {1, 2}} {
		placed, deleted := ids[0], ids[1]
		var cmd tea.Cmd
		m, cmd = m.Update(tickMsg(time.Now()))
		raw := findRaw(t, cmd)
		if !strings.Contains(raw, fmt.Sprintf("a=T,f=24,o=z,s=6,v=8,i=%d,c=3,r=2,", placed)) {
			t.Errorf("frame does not place image %d: %q", placed, raw)
		}
		if !strings.HasSuffix(raw, DeleteKitty(deleted)) {
			t.Errorf("frame does not delete image %d: %q", deleted, raw)
		}
	}
	if v := m.View(); v.Content != "" {
		t.Errorf("gfx view content = %q, want empty", v.Content)
	}
}

// findRaw runs a batch command and returns the payload of its tea.Raw
// command.
func findRaw(t *testing.T, cmd tea.Cmd) string {
	t.Helper()
	batch, ok := cmd().(tea.BatchMsg)
	if !ok {
		t.Fatalf("tick returned %T, want tea.BatchMsg", cmd())
	}
	for _, c := range batch {
		if c == nil {
			continue
		}
		if raw, ok := c().(tea.RawMsg); ok {
			return raw.Msg.(string)
		}
	}
	t.Fatalf("no tea.Raw command in batch")
	return ""
}

// kittyReply builds the event the terminal sends in answer to a kitty
// graphics command.
func kittyReply(id int, payload string) uv.KittyGraphicsEvent {
	var e uv.KittyGraphicsEvent
	e.Options.ID = id
	e.Payload = []byte(payload)
	return e
}

// TestModelGfxProbe checks that gfx mode sends the support query on the
// first frame only and draws braille until the terminal answers OK to it.
func TestModelGfxProbe(t *testing.T) {
	tests := []struct {
		name    string
		replies []uv.KittyGraphicsEvent
		want    bool
	}{
		{"no reply", nil, false},
		{"ok", []uv.KittyGraphicsEvent{kittyReply(kittyQueryID, "OK")}, true},
		{"error", []uv.KittyGraphicsEvent{kittyReply(kittyQueryID, "EINVAL:bad")}, false},
		{"other id", []uv.KittyGraphicsEvent{kittyReply(7, "OK")}, false},
		// Only the first answer to the query counts.
		{"error then ok", []uv.KittyGraphicsEvent{
			kittyReply(kittyQueryID, "EINVAL:bad"), kittyReply(kittyQueryID, "OK"),
		}, false},
	}
	for _, tt := range tests {
		var m tea.Model = NewModel("dot", &dotEffect{}, rand.New(rand.NewPCG(1, 2)), nil, MaxFPS, false, true)
		if sentQuery(m.Init()) {
			t.Errorf("%s: Init sent the kitty query; it must wait for the first frame", tt.name)
		}
		m, _ = m.Update(tea.WindowSizeMsg{Width: 3, Height: 2})
		m, cmd := m.Update(tickMsg(time.Now()))
		if !sentQuery(cmd) {
			t.Errorf("%s: first frame did not send the kitty query", tt.name)
		}
		for _, r := range tt.replies {
			m, _ = m.Update(r)
		}
		m, cmd = m.Update(tickMsg(time.Now()))
		if sentQuery(cmd) {
			t.Errorf("%s: second frame sent the kitty query again", tt.name)
		}
		got := m.View().Content == ""
		if got != tt.want {
			t.Errorf("%s: drawing with gfx = %v, want %v", tt.name, got, tt.want)
		}
	}

	var m tea.Model = NewModel("dot", &dotEffect{}, rand.New(rand.NewPCG(1, 2)), nil, MaxFPS, false, false)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 3, Height: 2})
	if _, cmd := m.Update(tickMsg(time.Now())); sentQuery(cmd) {
		t.Errorf("frame sent the kitty query without gfx")
	}
}

// sentQuery reports whether cmd sends the kitty query followed by a
// screen clear.
func sentQuery(cmd tea.Cmd) bool {
	msgs := runCmd(cmd)
	for i, msg := range msgs {
		if raw, ok := msg.(tea.RawMsg); ok && raw.Msg == kittyQuery {
			return i+1 < len(msgs) && msgs[i+1] == tea.ClearScreen()
		}
	}
	return false
}

// runCmd runs cmd and returns the messages it produces, in order,
// running the members of batches and sequences. Sequence messages have
// an unexported type, so they are found as any slice of commands. Tick
// commands wait one frame interval.
func runCmd(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	msg := cmd()
	v := reflect.ValueOf(msg)
	if v.Kind() != reflect.Slice || v.Type().Elem() != reflect.TypeFor[tea.Cmd]() {
		return []tea.Msg{msg}
	}
	var msgs []tea.Msg
	for i := range v.Len() {
		c, _ := v.Index(i).Interface().(tea.Cmd)
		msgs = append(msgs, runCmd(c)...)
	}
	return msgs
}

// TestModelGfxReportsConfirmedSupport checks that Gfx is true only after
// the terminal answers OK, so main sends exit cleanup codes only to
// terminals that understand them.
func TestModelGfxReportsConfirmedSupport(t *testing.T) {
	m := NewModel("dot", &dotEffect{}, rand.New(rand.NewPCG(1, 2)), nil, MaxFPS, false, true)
	if m.Gfx() {
		t.Fatalf("Gfx true before any reply")
	}
	got, _ := m.Update(kittyReply(kittyQueryID, "OK"))
	if !got.(Model).Gfx() {
		t.Errorf("Gfx false after an OK reply")
	}
}
