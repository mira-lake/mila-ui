package composer_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestQueueSummaryNarrowControls(t *testing.T) {
	for _, tc := range []struct {
		name         string
		width        float32
		inside, tray bool
		font         string
	}{
		{"outside", 390, false, true, ""},
		{"outside-mono", 390, false, true, "monospace"},
		{"no-tray", 360, false, false, "monospace"},
		{"inside", 360, true, false, ""},
		{"inside-mono", 360, true, false, "monospace"},
		{"small", 220, false, true, "monospace"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := composer.NewState()
			t.Cleanup(state.Close)
			paused := ui.NewSignal(true)
			o := composer.Options{
				Status:        statusVal(composer.StatusStreaming),
				Orchestration: composer.OrchestrationOptions{Enabled: true, Paused: paused.Get, OnPausedChange: paused.Set},
			}
			if tc.inside {
				o.Orchestration.Placement = composer.OrchestrationInsideCardTop
			}
			if tc.tray {
				o.TopTray = func() { ui.Text("Working") }
			}
			var ctx *ui.Context
			tt := testkit.New(t, func() {
				ctx = ui.Current()
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() { composer.Composer(state, o) })
			}, testkit.WithSize(tc.width, 480), testkit.WithAppearanceOptions(theme.AppearanceOptions{
				Mode: theme.AppearanceDark, Typography: theme.TypographyOptions{BaseSize: theme.BaseSizeMax, UIFont: tc.font},
			}), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			resume := func() ui.Rect { return tt.MustAccessByRole(ui.RoleButton, "Resume queue dispatch").Bounds }
			empty := resume()
			state.EnqueueBlock("first", nil, nil)
			state.EnqueueBlock("second", nil, nil)
			tt.SettleFrames(2)
			card := tt.MustAccessByRole(ui.RoleGroup, "#1 first")
			first := card.Bounds
			button := tt.MustAccessByRole(ui.RoleButton, "Manage queue and batch merge")
			more := button.Bounds
			if resume() != empty {
				t.Errorf("queueing moved Resume from %v to %v", empty, resume())
			}
			if button.Offscreen || more != button.UnclippedBounds || more.X+more.W > tc.width-16 {
				t.Errorf("overview button outside composer: %v", more)
			}
			if tc.width > 220 {
				checkQueueReadout(t, tt, ctx, 1, "2T·2 msgs")
				if card.Offscreen || first != card.UnclippedBounds || first.X+first.W > more.X {
					t.Errorf("first card reaches into overview button: %v vs %v", first, more)
				}
				tt.MustFocus("#1 first")
				tt.MoveTo(first.Center())
				tt.Advance(200 * time.Millisecond)
				remove := tt.MustAccessByRole(ui.RoleButton, "Remove block")
				if remove.Offscreen || remove.Bounds != remove.UnclippedBounds || remove.Bounds.X+remove.Bounds.W > more.X {
					t.Errorf("clipped remove %v", remove)
				}
				tt.ClickAt(ui.Point{X: remove.Bounds.X + remove.Bounds.W - 1, Y: remove.Bounds.Center().Y})
				if state.OrchestrationTurnCount() != 1 {
					t.Error("right edge did not remove first card")
				}
			} else {
				toggle := tt.MustAccessByRole(ui.RoleButton, "Resume queue dispatch")
				if !strings.Contains(toggle.Description, "2 queued turns · 2 messages") {
					t.Fatalf("missing count on Resume: %q", toggle.Description)
				}
				tt.MoveTo(toggle.Bounds.Center())
				tt.Advance(700 * time.Millisecond)
				tt.MustAccessByRole(ui.RoleTooltip, toggle.Description)
			}
			tt.ClickAt(more.Center())
			tt.Frame()
			if !tt.HasText("Clear all") {
				t.Error("overview button did not open")
			}
			tt.Key(0, ui.KeyEscape)
			state.ClearOrchestration()
			tt.SettleFrames(2)
			if got := resume(); got != empty {
				t.Fatalf("clearing queue moved Resume from %v to %v", empty, got)
			}
		})
	}
}

func TestQueueSummaryWithoutPauseControl(t *testing.T) {
	state := composer.NewState()
	t.Cleanup(state.Close)
	state.EnqueueBlock("first", nil, nil)
	state.EnqueueBlock("second", nil, nil)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
			composer.Composer(state, composer.Options{
				Orchestration: composer.OrchestrationOptions{Enabled: true},
				TopTray:       func() { ui.Text("Working") },
			})
		})
	}, testkit.WithSize(300, 480), testkit.WithAppearanceOptions(theme.AppearanceOptions{
		Typography: theme.TypographyOptions{BaseSize: theme.BaseSizeMax, UIFont: "monospace"},
	}), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.SettleFrames(2)
	first := tt.MustAccessByRole(ui.RoleGroup, "#1 first")
	more := tt.MustAccessByRole(ui.RoleButton, "Manage queue and batch merge")
	if first.Offscreen || first.Bounds != first.UnclippedBounds || more.Offscreen || more.Bounds != more.UnclippedBounds {
		t.Errorf("queue card %v (full %v), overview %v", first.Bounds, first.UnclippedBounds, more.Bounds)
	}
	if !strings.Contains(more.Description, "2 queued turns · 2 messages") {
		t.Fatalf("missing count on overview: %q", more.Description)
	}
	tt.MoveTo(more.Bounds.Center())
	tt.Advance(700 * time.Millisecond)
	tt.MustAccessByRole(ui.RoleTooltip, more.Description)
	tt.ClickAt(more.Bounds.Center())
	tt.Frame()
	if !tt.HasText("Clear all") {
		t.Error("overview button did not open")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Resize(380, 480)
	tt.SettleFrames(2)
	more = tt.MustAccessByRole(ui.RoleButton, "Manage queue and batch merge")
	if !tt.HasText("2T·2 msgs") || strings.Contains(more.Description, "2 queued turns") {
		t.Fatalf("wider rail did not restore the visible count: %q, %q", tt.Texts(), more.Description)
	}
}

// Compare the visible text node with an unconstrained line in this window.
// The check does not depend on the rail's samples, padding or fit threshold.
func checkQueueReadout(t *testing.T, tt *testkit.Harness, ctx *ui.Context, zoom float32, labels ...string) {
	t.Helper()
	typ := tt.Tokens().Peek().Typography
	for _, label := range labels {
		node, ok := tt.AccessByRole(ui.RoleText, label)
		if !ok {
			continue
		}
		line := ctx.ShapeText(label, s.Of(s.Font(typ.UIFont), s.FontSize(typ.Micro), s.FontWeight(s.Regular), s.FontFeatures("tnum")), 0)
		if node.Offscreen || node.Bounds.W != node.UnclippedBounds.W || node.Bounds.W+.5 < line.Width*zoom {
			t.Fatalf("%q visible %v, unclipped %v, natural width %g at zoom %g", label, node.Bounds, node.UnclippedBounds, line.Width, zoom)
		}
		return
	}
	t.Fatalf("missing queue readout %q in %q", labels, tt.Texts())
}

func TestQueueSummaryLiveMetrics(t *testing.T) {
	for _, width := range []float32{380, 760} {
		t.Run(fmt.Sprintf("%.0f", width), func(t *testing.T) {
			state := composer.NewState()
			t.Cleanup(state.Close)
			first := state.EnqueueBlock("first", nil, nil)
			var ctx *ui.Context
			disabled := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				ctx = ui.Current()
				ui.Column().Style(s.Width(s.Fill)).Disabled(disabled.Get).Children(func() {
					composer.Composer(state, composer.Options{Orchestration: composer.OrchestrationOptions{Enabled: true}})
				})
			}, testkit.WithSize(width, 480), testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceLight}), testkit.WithReduceMotion(true))
			for _, zoom := range []float32{1, 1.25, 1.5, 1} {
				tt.Resize(width*zoom, 480*zoom)
				tt.SetZoom(zoom)
				tt.SetAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceDark, Typography: theme.TypographyOptions{BaseSize: theme.BaseSizeMax, UIFont: "monospace"}})
				tt.SetLocale("en")
				tt.SettleFrames(2)
				checkQueueReadout(t, tt, ctx, zoom, "1 turn · 1 msg", "1T·1 msg")
				x := tt.MustAccessByRole(ui.RoleGroup, "#1 first").Bounds.X
				checkAnchor := func() {
					t.Helper()
					tt.Frame()
					if got := tt.MustAccessByRole(ui.RoleGroup, "#1 first").Bounds.X; got != x {
						t.Fatalf("first card moved from %g to %g at zoom %g", x, got, zoom)
					}
				}
				extra := state.EnqueueBlock("extra", nil, nil)
				checkAnchor()
				if !state.MergeBlocks(extra.ID, first.ID) {
					t.Fatal("merge failed")
				}
				checkAnchor()
				checkQueueReadout(t, tt, ctx, zoom, "1 turn · 2 msgs", "1T·2 msgs")
				if !state.SplitBlock(first.ID) {
					t.Fatal("split failed")
				}
				checkAnchor()
				batch := state.EnqueueBatch("Audit", composer.BatchProgress{Total: 10})
				checkAnchor()
				for i := 1; i <= 3; i++ {
					if _, ok := state.UpdateBatch(batch.ID, composer.BatchProgress{Completed: i, Total: 10}); !ok {
						t.Fatal("batch update failed")
					}
					checkAnchor()
					checkQueueReadout(t, tt, ctx, zoom, "2 turns · 1 batch", "2T·1B")
				}
				disabled.Set(true)
				tt.SetLocale("zh-Hans")
				tt.SetAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceLight})
				tt.SettleFrames(2)
				checkQueueReadout(t, tt, ctx, zoom, "2 次 · 1 批")
				disabled.Set(false)
				state.ClearOrchestration()
				first = state.EnqueueBlock("first", nil, nil)
			}
		})
	}
}
