package hovercard_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestHoverCardInvalidAnchorSkipsMount(t *testing.T) {
	ui.TakeTurn(t)
	panel := hovercard.HoverCard(ui.Element{}, hovercard.Options{}, func() {
		t.Fatal("mounted content for an invalid anchor")
	})
	if panel == nil || panel.Peek() != (ui.Element{}) {
		t.Fatal("invalid anchor must return a reader of the zero element")
	}
}

func TestHoverCardReactiveHandoffsSettle(t *testing.T) {
	var scope hovercard.Scope
	label := ui.NewSignal("Initial")
	var first, second ui.Reader[ui.Element]
	builds, cleanups := 0, 0
	content := func() {
		builds++
		ui.OnCleanup(func() { cleanups++ })
		ui.Text("Preview")
	}
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(24), s.Gap(24)).Children(func() {
			first = hovercard.HoverCard(ui.Button("First"), hovercard.Options{
				ID: "first", Scope: &scope, Label: label.Get,
			}, content)
			second = hovercard.HoverCard(ui.Button("Second"), hovercard.Options{
				ID: "second", Scope: &scope, Label: label.Get,
			}, content)
		})
	}, testkit.WithSize(640, 320))

	idleTimers := h.Timers()
	moveToHoverTrigger(t, h, "First")
	h.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
	for i := range 16 {
		moveToHoverTrigger(t, h, "Second")
		if scope.ActiveID() != "second" || first.Peek() != (ui.Element{}) || !second.Peek().Valid() {
			t.Fatalf("handoff %d to second: active=%q first=%v second=%v", i, scope.ActiveID(), first.Peek(), second.Peek())
		}
		moveToHoverTrigger(t, h, "First")
		if scope.ActiveID() != "first" || !first.Peek().Valid() || second.Peek() != (ui.Element{}) {
			t.Fatalf("handoff %d to first: active=%q first=%v second=%v", i, scope.ActiveID(), first.Peek(), second.Peek())
		}
	}

	h.Advance(time.Second)
	h.MustAccessByRole(ui.RoleTooltip, "Initial")
	if h.Animating() || h.FrameRequested() || h.Timers() != idleTimers {
		t.Fatal("settled preview kept repainting after repeated handoffs")
	}
	updateLabel := func(panel ui.Reader[ui.Element], next string) {
		t.Helper()
		before, made, cleaned := panel.Peek(), builds, cleanups
		label.Set(next)
		h.Frame()
		h.MustAccessByRole(ui.RoleTooltip, next)
		if !before.Valid() || panel.Peek() != before || builds != made || cleanups != cleaned {
			t.Fatalf("updating %q replaced the panel or its content: builds %d -> %d, cleanups %d -> %d", next, made, builds, cleaned, cleanups)
		}
	}
	updateLabel(first, "Updated")
	moveToHoverTrigger(t, h, "Second")
	updateLabel(second, "Updated again")

	h.MoveTo(ui.Point{X: 620, Y: 300})
	h.Advance(time.Second)
	if scope.IsOpen() || first.Peek() != (ui.Element{}) || second.Peek() != (ui.Element{}) || h.Animating() || h.FrameRequested() || h.Timers() != idleTimers || builds != cleanups {
		t.Fatalf("unsettled previews: active=%q builds=%d cleanups=%d timers=%d", scope.ActiveID(), builds, cleanups, h.Timers())
	}
}

func TestHoverCardDisabledContract(t *testing.T) {
	t.Run("Summary", func(t *testing.T) {
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return hovercard.Summary(hovercard.SummaryOptions{
					Title:    prop.Str("Router"),
					Subtitle: prop.Str("internal/router.go"),
					Body:     prop.Str("Read-only preview summary."),
					Footer:   prop.Str("Updated just now"),
				})
			},
		})
	})

	t.Run("AttachedTrigger", func(t *testing.T) {
		opens := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				var scope hovercard.Scope
				btn := ui.Button("Inspect")
				hovercard.HoverCard(btn, hovercard.Options{
					ID:         "contract",
					Scope:      &scope,
					OpenDelay:  -1,
					CloseDelay: -1,
					Label:      prop.Str("Inspect preview"),
					OnOpenChange: func(open bool) {
						if open {
							opens++
						}
					},
				}, func() {
					hovercard.Summary(hovercard.SummaryOptions{
						Title: prop.Str("Details"),
					})
				})
				return btn
			},
			Trigger: func(h *testkit.Harness) {
				b := h.MustAccessByRole(ui.RoleButton, "Inspect").Bounds
				h.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
				h.Frame()
				h.MoveTo(ui.Point{X: 1, Y: 1})
				h.Frame()
			},
			Fires: func() int { return opens },
		})
	})
}
