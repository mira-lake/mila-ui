package taskcard_test

import (
	"fmt"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/taskcard"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func TestReceivedStatusFitsHeader(t *testing.T) {
	for _, width := range []float32{240, 460} {
		waiting := ui.NewSignal("")
		state := taskcard.NewState()
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
				taskcard.Card(state, taskcard.Options{
					Side:        taskcard.Received,
					Attempt:     taskcard.Attempt{Title: "Task"},
					Observation: fixedObs(taskcard.Observation{Phase: taskcard.Failed, Attention: true, Unread: true}),
					Labels:      taskcard.Labels{Waiting: waiting.Get},
				})
			})
		}, testkit.WithSize(width, 200), testkit.WithReduceMotion(true))
		long := strings.Repeat("Long ", 15) + "wait"
		for _, tc := range []struct{ locale, attention, unread string }{
			{"en", "Needs attention", "Unread update"},
			{"zh-Hans", "等待处理", "未读更新"},
			{"en", long, "Unread update"},
		} {
			if tc.attention == long {
				waiting.Set(long)
			}
			h.SetLocale(tc.locale)
			h.Frame()
			header := h.MustAccessByRole(ui.RoleButton, "Task").Bounds
			unread := h.MustFind(tc.unread)
			attention := h.MustFind(tc.attention)
			// Keep the trailing gap and chevron inside the button.
			if attention.W < 34 || attention.X+attention.W > unread.X || unread.X+unread.W+9+12 > header.X+header.W {
				t.Errorf("width=%g locale=%s header=%+v attention=%+v unread=%+v", width, tc.locale, header, attention, unread)
			}
		}
	}
}

func TestEscapeCancelsHeaderPress(t *testing.T) {
	state := taskcard.NewState()
	h := testkit.New(t, func() {
		taskcard.Card(state, taskcard.Options{Attempt: taskcard.Attempt{Title: "Task", Instruction: "Body"}})
	}, testkit.WithSize(440, 200), testkit.WithReduceMotion(true))
	r := h.MustAccessByRole(ui.RoleButton, "Task").Bounds
	pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	for _, expanded := range []bool{true, false} {
		state.SetExpanded(expanded)
		h.Frame()
		h.Press(pt, 0)
		h.Key(0, ui.KeyEscape)
		h.Frame()
		if state.IsExpanded() || !h.Focused("Task") {
			t.Fatal("Escape should collapse and focus the header")
		}
		h.Release(pt)
		h.Frame()
		if state.IsExpanded() {
			t.Fatal("release after Escape reopened the card")
		}
	}
	h.ClickAt(pt)
	if !state.IsExpanded() {
		t.Fatal("next click did not reopen the card")
	}
	h.Key(0, ui.KeySpace)
	if state.IsExpanded() {
		t.Fatal("Space did not collapse the card")
	}
}

func BenchmarkSentMountWithoutTrace(b *testing.B) {
	for _, tc := range []struct {
		name  string
		state *taskcard.State
		obs   func() taskcard.Observation
	}{
		{"noState", nil, fixedObs(taskcard.Observation{Phase: taskcard.Dispatched})},
		{"noObservation", taskcard.NewState(), nil},
	} {
		b.Run(tc.name, func(b *testing.B) {
			mounted := ui.NewSignal(false)
			h := testkit.New(b, func() {
				ui.Show(mounted, func() { taskcard.Card(tc.state, taskcard.Options{ToolName: prop.Str("Dispatch"), Observation: tc.obs}) })
			}, testkit.WithSize(440, 200))
			b.ReportAllocs()
			for b.Loop() {
				mounted.Set(true)
				h.Frame()
				mounted.Set(false)
				h.Frame()
			}
		})
	}
}

func TestReceivedHeaderHoverPressAndFocusStates(t *testing.T) {
	for _, opts := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%s/hc=%t", opts.Mode, opts.HighContrast), func(t *testing.T) {
			app := theme.NewAppearance(opts)
			tok := app.Tokens()
			state := taskcard.NewState()
			disabled := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Background(tok.Surface.Canvas),
					s.Padding(20),
				).Children(func() {
					taskcard.Card(state, taskcard.Options{
						Side: taskcard.Received,
						Attempt: taskcard.Attempt{
							TaskID:      "task-1",
							ID:          "att-1",
							Title:       "Short",
							Source:      "Planner",
							Instruction: "Details",
						},
						Observation: fixedObs(taskcard.Observation{Phase: taskcard.Running}),
					}).Disabled(disabled)
				})
			}, testkit.WithSize(480, 180), testkit.WithAppearanceOptions(opts), testkit.WithReduceMotion(true))
			h.Frame()

			hdr := h.MustAccessByRole(ui.RoleButton, "Short").Bounds
			// Sample clear header fill away from the leading dot, title text, and trailing chevron.
			probe := ui.Point{X: hdr.X + hdr.W - 36, Y: hdr.Y + hdr.H/2}
			outside := ui.Point{X: hdr.X - 12, Y: hdr.Y - 12}

			wantRest := testkit.ColorFromStyle(tok.Surface.Base)
			if opts.Mode == theme.AppearanceBlack {
				wantRest = testkit.ColorFromStyle(tok.Surface.Canvas)
			}
			if got := h.Image().RGBAAt(int(probe.X), int(probe.Y)); got != wantRest {
				t.Fatalf("rest header fill = %v, want %v", got, wantRest)
			}

			// Hover fills the interactive header with Surface.Hover.
			h.MoveTo(probe)
			h.Frame()
			wantHover := testkit.ColorFromStyle(tok.Surface.Hover)
			if got := h.Image().RGBAAt(int(probe.X), int(probe.Y)); got != wantHover {
				t.Fatalf("hovered header fill = %v, want Surface.Hover %v", got, wantHover)
			}
			if wantHover == wantRest {
				t.Fatalf("Surface.Hover %v collided with rest fill %v", wantHover, wantRest)
			}

			// Press steps to Surface.Pressed.
			h.Press(probe, 0)
			h.Frame()
			wantPress := testkit.ColorFromStyle(tok.Surface.Pressed)
			if got := h.Image().RGBAAt(int(probe.X), int(probe.Y)); got != wantPress {
				t.Fatalf("pressed header fill = %v, want Surface.Pressed %v", got, wantPress)
			}
			h.MoveTo(outside)
			h.Release(outside)
			h.ClickAt(outside)
			h.Frame()

			// Keyboard focus keeps resting interior and paints a full 4-side outer focus ring.
			h.Key(0, ui.KeyTab)
			if !h.Focused("Short") {
				t.Fatal("Tab did not focus received task header")
			}
			h.Frame()
			if got := h.Image().RGBAAt(int(probe.X), int(probe.Y)); got != wantRest {
				t.Fatalf("focused header fill = %v, want rest fill %v", got, wantRest)
			}
			ringReach := tok.Focus.Offset + tok.Focus.Width + 2
			sides := map[string]ui.Rect{
				"top":    {X: hdr.X + hdr.W/2 - 4, Y: hdr.Y - ringReach, W: 8, H: ringReach},
				"bottom": {X: hdr.X + hdr.W/2 - 4, Y: hdr.Y + hdr.H, W: 8, H: ringReach},
				"left":   {X: hdr.X - ringReach, Y: hdr.Y + hdr.H/2 - 4, W: ringReach, H: 8},
				"right":  {X: hdr.X + hdr.W, Y: hdr.Y + hdr.H/2 - 4, W: ringReach, H: 8},
			}
			for side, area := range sides {
				if !h.AreaHasColor(area, tok.Focus.Ring, 2) {
					t.Errorf("keyboard focus missing Focus.Ring %v on %s edge %v", tok.Focus.Ring, side, area)
				}
			}

			// Disabled card suppresses hover fill.
			disabled.Set(true)
			h.Frame()
			h.MoveTo(probe)
			h.Frame()
			if got := h.Image().RGBAAt(int(probe.X), int(probe.Y)); got != wantRest {
				t.Fatalf("disabled hovered header fill = %v, want rest fill %v", got, wantRest)
			}
		})
	}

	// Non-interactive (nil state) cards keep their resting header face on hover.
	t.Run("non_interactive_oled", func(t *testing.T) {
		opts := theme.AppearanceOptions{Mode: theme.AppearanceBlack}
		tok := theme.NewAppearance(opts).Tokens()
		var cardEl ui.Element
		h := testkit.New(t, func() {
			ui.Column().Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.Background(tok.Surface.Canvas),
				s.Padding(20),
			).Children(func() {
				cardEl = taskcard.Card(nil, taskcard.Options{
					Side: taskcard.Received,
					Attempt: taskcard.Attempt{
						Title:       "Fixed",
						Source:      "Planner",
						Instruction: "Always open",
					},
				})
			})
		}, testkit.WithSize(480, 180), testkit.WithAppearanceOptions(opts), testkit.WithReduceMotion(true))
		h.Frame()
		b := cardEl.Bounds()
		probe := ui.Point{X: b.X + b.W - 36, Y: b.Y + 20}
		h.MoveTo(probe)
		h.Frame()
		wantRest := testkit.ColorFromStyle(tok.Surface.Canvas)
		if got := h.Image().RGBAAt(int(probe.X), int(probe.Y)); got != wantRest {
			t.Fatalf("non-interactive header hover fill = %v, want rest %v", got, wantRest)
		}
	})
}

func TestSentToolRowHeaderHoverAndFocusOLED(t *testing.T) {
	for _, hc := range []bool{false, true} {
		t.Run(fmt.Sprintf("hc=%t", hc), func(t *testing.T) {
			opts := theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: hc}
			tok := theme.NewAppearance(opts).Tokens()
			state := taskcard.NewState()
			h := testkit.New(t, func() {
				ui.Column().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Background(tok.Surface.Canvas),
					s.Padding(16),
				).Children(func() {
					taskcard.Card(state, taskcard.Options{
						ToolName: prop.Str("Dispatch"),
						Style:    toolcall.Outlined,
						Attempt: taskcard.Attempt{
							TaskID:      "task-1",
							ID:          "att-1",
							TargetID:    "target-1",
							Title:       "Short",
							Target:      "Worker",
							Instruction: "Details",
						},
						Observation: fixedObs(taskcard.Observation{Phase: taskcard.Returned}),
					})
				})
			}, testkit.WithSize(460, 120), testkit.WithAppearanceOptions(opts), testkit.WithReduceMotion(true))
			h.Frame()

			hdr := h.MustAccessByRole(ui.RoleDisclosure, "").Bounds
			probe := ui.Point{X: hdr.X + hdr.W - 56, Y: hdr.Y + hdr.H/2}
			outside := ui.Point{X: hdr.X - 8, Y: hdr.Y - 8}

			wantRest := testkit.ColorFromStyle(tok.Surface.Canvas)
			if got := h.Image().RGBAAt(int(probe.X), int(probe.Y)); got != wantRest {
				t.Fatalf("rest sent header fill = %v, want %v", got, wantRest)
			}

			h.MoveTo(probe)
			h.Frame()
			wantHover := testkit.ColorFromStyle(tok.Surface.Hover)
			if got := h.Image().RGBAAt(int(probe.X), int(probe.Y)); got != wantHover {
				t.Fatalf("hovered sent header fill = %v, want Surface.Hover %v", got, wantHover)
			}

			h.MoveTo(outside)
			h.Key(0, ui.KeyTab)
			h.Frame()
			if got := h.Image().RGBAAt(int(probe.X), int(probe.Y)); got != wantRest {
				t.Fatalf("focused sent header fill = %v, want rest %v", got, wantRest)
			}
			h.AssertInsetFocusRing(hdr)
		})
	}
}

func TestPlainSentHeaderHoverPressAndDisabled(t *testing.T) {
	cases := []struct {
		name     string
		mode     theme.AppearanceMode
		toolName prop.Text
	}{
		{"light/nil_tool", theme.AppearanceLight, nil},
		{"dark/nil_tool", theme.AppearanceDark, nil},
		{"black/nil_tool", theme.AppearanceBlack, nil},
		{"black/empty_tool", theme.AppearanceBlack, prop.Str("")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			opts := theme.AppearanceOptions{Mode: tc.mode}
			tok := theme.NewAppearance(opts).Tokens()
			state := taskcard.NewState()
			disabled := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Background(tok.Surface.Canvas),
					s.Padding(20),
				).Children(func() {
					taskcard.Card(state, taskcard.Options{
						ToolName: tc.toolName,
						Attempt: taskcard.Attempt{
							TaskID:      "task-1",
							ID:          "att-1",
							Title:       "Dispatch",
							Target:      "Worker",
							Instruction: "Details",
						},
						Observation: fixedObs(taskcard.Observation{Phase: taskcard.Running}),
					}).Disabled(disabled)
				})
			}, testkit.WithSize(480, 180), testkit.WithAppearanceOptions(opts), testkit.WithReduceMotion(true))
			h.Frame()

			hdr := h.MustAccessByRole(ui.RoleButton, "Dispatch").Bounds
			probe := ui.Point{X: hdr.X + hdr.W - 36, Y: hdr.Y + hdr.H/2}
			outside := ui.Point{X: hdr.X - 12, Y: hdr.Y - 12}

			wantRest := testkit.ColorFromStyle(tok.Surface.Base)
			if tc.mode == theme.AppearanceBlack {
				wantRest = testkit.ColorFromStyle(tok.Surface.Canvas)
			}
			if got := h.Image().RGBAAt(int(probe.X), int(probe.Y)); got != wantRest {
				t.Fatalf("rest plain sent header fill = %v, want %v", got, wantRest)
			}

			h.MoveTo(probe)
			h.Frame()
			wantHover := testkit.ColorFromStyle(tok.Surface.Hover)
			if got := h.Image().RGBAAt(int(probe.X), int(probe.Y)); got != wantHover {
				t.Fatalf("hovered plain sent header fill = %v, want Surface.Hover %v", got, wantHover)
			}

			h.Press(probe, 0)
			h.Frame()
			wantPress := testkit.ColorFromStyle(tok.Surface.Pressed)
			if got := h.Image().RGBAAt(int(probe.X), int(probe.Y)); got != wantPress {
				t.Fatalf("pressed plain sent header fill = %v, want Surface.Pressed %v", got, wantPress)
			}
			h.MoveTo(outside)
			h.Release(outside)

			disabled.Set(true)
			h.Frame()
			h.MoveTo(probe)
			h.Frame()
			if got := h.Image().RGBAAt(int(probe.X), int(probe.Y)); got != wantRest {
				t.Fatalf("disabled hovered plain sent header fill = %v, want rest %v", got, wantRest)
			}
		})
	}
}
