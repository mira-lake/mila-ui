package toolcall_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func TestGroupHonorsScopedReduceMotion(t *testing.T) {
	state := toolcall.NewGroupState()
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			theme.WithReducedMotion(ui.NewSignal(true), func() {
				toolcall.Group(state, toolcall.GroupOptions{
					Header: toolcall.Options{
						Name:    prop.Str("Explore"),
						Summary: prop.Str("2 calls"),
						Status:  prop.Str("Done"),
					},
					Rows: func() {
						ui.Text("Child row 1")
						ui.Text("Child row 2")
					},
				})
			})
		})
	}, testkit.WithSize(420, 240))
	tt := h.Tester
	tt.Frame()
	if !tt.HasText("Child row 1") {
		t.Fatal("group did not start expanded")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if tt.FrameRequested() || tt.Timers() != 0 || tt.HasText("Child row 1") {
		t.Fatalf("Header.ReduceMotion collapse did not snap immediately: req=%v timers=%d visible=%v", tt.FrameRequested(), tt.Timers(), tt.HasText("Child row 1"))
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if tt.FrameRequested() || tt.Timers() != 0 || !tt.HasText("Child row 1") {
		t.Fatalf("Header.ReduceMotion expand did not snap immediately: req=%v timers=%d visible=%v", tt.FrameRequested(), tt.Timers(), tt.HasText("Child row 1"))
	}
}

func TestToolCallNonFiniteNameWidthAndIconTint(t *testing.T) {
	badVals := []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)), 0, -16}
	for _, bad := range badVals {
		var callEl, groupEl ui.Element
		groupState := toolcall.NewGroupState()
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				callEl = toolcall.ToolCall(nil, toolcall.Options{
					Name:      prop.Str("Read"),
					NameWidth: bad,
					Summary:   prop.Str("main.go"),
					Status:    prop.Str("Done"),
				})
				groupEl = toolcall.Group(groupState, toolcall.GroupOptions{
					Header: toolcall.Options{
						Name:      prop.Str("Explore"),
						NameWidth: bad,
						Summary:   prop.Str("3 calls"),
						Status:    prop.Str("Done"),
					},
					Rows: func() { ui.Text("Row") },
				})
			})
		}, testkit.WithSize(460, 260), testkit.WithReduceMotion(true))
		h.Frame()
		_ = h.Image()
		for name, r := range map[string]ui.Rect{"call": callEl.Bounds(), "group": groupEl.Bounds()} {
			if math.IsNaN(float64(r.W)) || math.IsInf(float64(r.W), 0) || r.W <= 0 ||
				math.IsNaN(float64(r.H)) || math.IsInf(float64(r.H), 0) || r.H <= 0 {
				t.Fatalf("%s NameWidth=%v produced invalid bounds %+v", name, bad, r)
			}
		}
		for _, text := range []string{"Read", "Explore"} {
			r, ok := h.Find(text)
			if !ok || math.IsNaN(float64(r.W)) || math.IsInf(float64(r.W), 0) || r.W <= 0 {
				t.Fatalf("NameWidth=%v lost label %q: ok=%v rect=%+v", bad, text, ok, r)
			}
		}
	}

	tok := theme.TokensPtrFor(theme.Theme(false))
	if got := toolcall.IconTint(tok, toolcall.IconThink, theme.TintAmount(float32(math.NaN()))); got != tok.Text.Tertiary {
		t.Fatalf("IconTint(NaN) = %v, want tertiary ink %v", got, tok.Text.Tertiary)
	}
	if got := toolcall.IconTint(tok, toolcall.IconThink, theme.TintAmount(float32(math.Inf(-1)))); got != tok.Text.Tertiary {
		t.Fatalf("IconTint(-Inf) = %v, want tertiary ink %v", got, tok.Text.Tertiary)
	}
	if got, want := toolcall.IconTint(tok, toolcall.IconThink, theme.TintAmount(float32(math.Inf(1)))), toolcall.IconTint(tok, toolcall.IconThink, theme.TintAmount(1)); got != want {
		t.Fatalf("IconTint(+Inf) = %v, want %v", got, want)
	}
	if got, want := toolcall.IconTint(nil, toolcall.IconThink, theme.TintAmount(1)), toolcall.IconTint(theme.TokensPtrFor(nil), toolcall.IconThink, theme.TintAmount(1)); got != want {
		t.Fatalf("IconTint(nil) = %v, want %v", got, want)
	}
}
