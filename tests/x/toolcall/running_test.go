package toolcall_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func TestRunningRowFrame(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, style := range []toolcall.Style{toolcall.Outlined, toolcall.Quiet, toolcall.Soft} {
			for _, reduced := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/style%d/reduced%t", mode, style, reduced), func(t *testing.T) {
					checkRunningRowFrame(t, mode, style, reduced)
				})
			}
		}
	}
}

func checkRunningRowFrame(t *testing.T, mode theme.AppearanceMode, style toolcall.Style, reduced bool) {
	tok := theme.Resolve(mode, false)
	busy, failed, waiting, done := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(8)).Children(func() {
			toolcall.ToolCall(nil, toolcall.Options{
				Name: prop.Str("Run"), Style: style, Busy: busy.Get, Failed: failed.Get, Attention: waiting.Get, Succeeded: done.Get,
				ActivityMarkerOnly: prop.True, StatusIcon: icons.CircleSlash,
			})
		})
	}, testkit.WithMode(mode), testkit.WithSize(420, 90), testkit.WithReduceMotion(reduced))
	sample := func(y int) s.Color {
		h.Frame()
		p := h.Image().RGBAAt(210, y)
		return s.RGB(p.R, p.G, p.B)
	}
	idle, edge := sample(20), sample(8)
	busy.Set(true)
	running, runningEdge := sample(20), sample(8)
	if mode == theme.AppearanceBlack {
		active := runningEdge
		if running != idle || active.R <= edge.R || active.R >= tok.Border.FrameFocus.R || active.R != active.G || active.G != active.B {
			t.Errorf("black row face %v -> %v, edge %v -> %v", idle, running, edge, active)
		}
	} else if running.B <= max(running.G, running.R) {
		t.Errorf("no accent shift from %v to %v", idle, running)
	}
	done.Set(true)
	busy.Set(false)
	if got := sample(20); got != idle {
		t.Errorf("completed face %v, want %v", got, idle)
	}
	done.Set(false)
	busy.Set(true)
	failed.Set(true)
	if face, border := sample(20), sample(8); face != running || border != runningEdge {
		t.Errorf("pending failure changed running face/edge to %v/%v, want %v/%v", face, border, running, runningEdge)
	}
	busy.Set(false)
	failure := sample(20)
	if sample(8) == runningEdge || failure != tok.RestingSurface(theme.Composite(tok.Status.Danger.Surface, tok.Surface.Canvas)) {
		t.Error("failure did not take over the frame after running stopped")
	}
	failed.Set(false)
	busy.Set(true)
	waiting.Set(true)
	overlap := sample(20)
	busy.Set(false)
	warning := sample(20)
	if overlap != warning {
		t.Errorf("busy warning %v, want %v", overlap, warning)
	}
	waiting.Set(false)
	busy.Set(true)
	if got := sample(20); got != running {
		t.Errorf("restarted face %v, want %v", got, running)
	}
	busy.Set(false)
	if got := sample(20); got != idle || sample(8) != edge {
		t.Errorf("canceled frame did not return to rest")
	}
	if mode == theme.AppearanceBlack {
		return
	}
	r, f, w := theme.ContrastRatio(running, idle), theme.ContrastRatio(failure, idle), theme.ContrastRatio(warning, idle)
	body, muted := theme.ContrastRatio(tok.Text.Primary, running), theme.ContrastRatio(tok.Text.Muted, running)
	t.Logf("idle %s running %s ratios running %.4f failure %.4f warning %.4f primary %.3f muted %.3f", theme.FormatHex(idle), theme.FormatHex(running), r, f, w, body, muted)
	if r <= 1 || r >= min(f, w) || min(body, muted) < theme.ContrastNormalText {
		t.Error("running contrast outside the row hierarchy")
	}
}

func TestRunningRowAccentAndPress(t *testing.T) {
	opts := theme.AppearanceOptions{Mode: theme.AppearanceDark}
	open := ui.NewSignal(false)
	h := testkit.NewCanvas(t, func() {
		toolcall.ToolCall(open, toolcall.Options{
			Name: prop.Str("Command"), Busy: prop.True, Detail: func() { ui.Text("Output") },
		})
	}, testkit.WithSize(420, 120), testkit.WithAppearanceOptions(opts), testkit.WithReduceMotion(true))
	hdr := h.MustAccessByRole(ui.RoleDisclosure, "").Bounds
	point := ui.Point{X: hdr.X + hdr.W/2, Y: hdr.Y + hdr.H/2}
	pixel := func() s.Color {
		h.Frame()
		p := h.Image().RGBAAt(int(point.X), int(point.Y))
		return s.RGB(p.R, p.G, p.B)
	}
	initial := pixel()
	opts.Accent = theme.Resolve(opts.Mode, false).Accent.Green.Mark
	h.SetAppearanceOptions(opts)
	if got := pixel(); got.G <= initial.G || got.B >= initial.B {
		t.Errorf("live accent did not turn the running face greener: %v -> %v", initial, got)
	}
	tok := h.Tokens().Peek()
	h.MoveTo(point)
	if got := pixel(); got != tok.Surface.Hover {
		t.Errorf("hover face %v, want %v", got, tok.Surface.Hover)
	}
	h.Press(point, 0)
	if got := pixel(); got != tok.Surface.Pressed {
		t.Errorf("pressed face %v, want %v", got, tok.Surface.Pressed)
	}
	h.Release(point)
	if !open.Peek() {
		t.Error("running row did not expand")
	}
}

type rowPaint struct{ face, edge s.Color }

func readRowPaint(h *testkit.Harness) rowPaint {
	h.Frame()
	im := h.Image()
	face, edge := im.RGBAAt(210, 20), im.RGBAAt(210, 8)
	return rowPaint{s.RGB(face.R, face.G, face.B), s.RGB(edge.R, edge.G, edge.B)}
}

func TestRunningSpecialFields(t *testing.T) {
	for name, o := range map[string]toolcall.Options{
		"retry":      {RetryField: prop.True},
		"compaction": {CompactionField: prop.True},
		"recap":      {RecapBeam: prop.True},
		"soft":       {SoftAttention: prop.True},
	} {
		t.Run(name, func(t *testing.T) {
			failed := ui.NewSignal(false)
			o.Name, o.Busy, o.Failed = prop.Str("Run"), prop.True, failed.Get
			h := testkit.NewCanvas(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Children(func() { toolcall.ToolCall(nil, o) })
			}, testkit.WithMode(theme.AppearanceDark), testkit.WithSize(420, 90), testkit.WithReduceMotion(true))
			before := readRowPaint(h)
			failed.Set(true)
			if got := readRowPaint(h); got != before {
				t.Errorf("pending failure changed field paint from %v to %v", before, got)
			}
		})
	}
}

func TestRunningNonDisclosurePress(t *testing.T) {
	h := testkit.NewCanvas(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Children(func() {
			toolcall.ToolCall(nil, toolcall.Options{Name: prop.Str("Run"), Busy: prop.True})
		})
	}, testkit.WithMode(theme.AppearanceDark), testkit.WithSize(420, 90), testkit.WithReduceMotion(true))
	rest := readRowPaint(h)
	p := ui.Point{X: 210, Y: 20}
	h.MoveTo(p)
	h.Press(p, 0)
	if got := readRowPaint(h); got != rest {
		t.Errorf("non-disclosure press changed paint from %v to %v", rest, got)
	}
	h.Release(p)
}

func TestRunningRowScopedFrame(t *testing.T) {
	for _, opts := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight}, {Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack}, {Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%s/hc%t", opts.Mode, opts.HighContrast), func(t *testing.T) {
			app := theme.NewAppearance(opts)
			tok := app.Tokens()
			open, busy, failed := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
			h := testkit.New(t, func() {
				theme.WithAppearance(app, func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(8), s.Background(tok.Surface.Canvas)).Children(func() {
						toolcall.ToolCall(open, toolcall.Options{
							Name: prop.Str("Run"), Style: toolcall.Outlined,
							Busy: busy.Get, Failed: failed.Get,
							Detail: func() { ui.Text("Output") },
						})
					})
				})
			}, testkit.WithMode(theme.AppearanceLight), testkit.WithSize(420, 120), testkit.WithReduceMotion(true))
			check := func(state string) {
				t.Helper()
				busy.Set(false)
				idle := readRowPaint(h)
				busy.Set(true)
				running := readRowPaint(h)
				failed.Set(true)
				if got := readRowPaint(h); got != running {
					t.Errorf("%s: failure changed running paint from %v to %v", state, running, got)
				}
				failed.Set(false)
				if opts.Mode == theme.AppearanceBlack {
					if running.face != idle.face || running.edge.R < idle.edge.R || running.edge.R != running.edge.G || running.edge.G != running.edge.B {
						t.Errorf("%s: black row lost elevation or changed fill: %v -> %v", state, idle, running)
					}
					if state == "rest" && (running.face != tok.Surface.Canvas || running.edge.R <= idle.edge.R || running.edge.R >= tok.Border.FrameFocus.R) {
						t.Errorf("running edge outside resting and focus tiers: %v -> %v", idle, running)
					}
				} else if state != "hover" {
					stroke := tok.Border.Subtle
					if open.Peek() {
						stroke = tok.Border.Base
					}
					want := theme.Composite(stroke, running.face)
					if running.face == idle.face || !testkit.RGBANear(testkit.ColorFromStyle(running.edge), testkit.ColorFromStyle(want), 1) {
						t.Errorf("%s: expected a running wash with edge %v, got %v -> %v", state, want, idle, running)
					}
				}
			}
			check("rest")
			h.MoveTo(ui.Point{X: 210, Y: 20})
			check("hover")
			h.MoveTo(ui.Point{X: 2, Y: 2})
			h.Key(0, ui.KeyTab)
			check("focus")
			hdr := h.MustAccessByRole(ui.RoleDisclosure, "").Bounds
			if !h.AreaHasColor(ui.Rect{X: 210, Y: hdr.Y, W: 4, H: 6}, tok.Focus.Ring, 2) {
				t.Error("running disclosure lost its local focus ring")
			}
			open.Set(true)
			check("expanded")
		})
	}
}
