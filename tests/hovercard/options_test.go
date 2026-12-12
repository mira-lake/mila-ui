package hovercard_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/hovercard"
)

func TestHoverCardInvalidAnchorSkipsOptions(t *testing.T) {
	ui.TakeTurn(t)
	panel := hovercard.HoverCard(ui.Element{}, func() hovercard.Options {
		t.Fatal("read options for an invalid anchor")
		return hovercard.Options{}
	}, func() { t.Fatal("mounted content for an invalid anchor") })
	if panel == nil || panel.Peek() != (ui.Element{}) {
		t.Fatal("invalid anchor must return a reader of the zero element")
	}
}

func TestHoverCardReactiveHandoffsSettle(t *testing.T) {
	var scope hovercard.Scope
	opts := ui.NewSignalFunc(hovercard.Options{ID: "first", Scope: &scope, Label: "Initial"}, nil)
	var first, second ui.Reader[ui.Element]
	builds, cleanups := 0, 0
	content := func() {
		builds++
		ui.OnCleanup(func() { cleanups++ })
		ui.Text("Preview")
	}
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(24), s.Gap(24)).Children(func() {
			first = hovercard.HoverCard(ui.Button("First"), opts, content)
			other := ui.NewMemoFunc(func() hovercard.Options {
				o := opts.Get()
				o.ID = "second"
				return o
			}, nil)
			second = hovercard.HoverCard(ui.Button("Second"), other, content)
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
	updateLabel := func(panel ui.Reader[ui.Element], label string) {
		t.Helper()
		before, made, cleaned := panel.Peek(), builds, cleanups
		opts.Update(func(o hovercard.Options) hovercard.Options {
			o.Label = label
			return o
		})
		h.Frame()
		h.MustAccessByRole(ui.RoleTooltip, label)
		if !before.Valid() || panel.Peek() != before || builds != made || cleanups != cleaned {
			t.Fatalf("updating %q replaced the panel or its content: builds %d -> %d, cleanups %d -> %d", label, made, builds, cleaned, cleanups)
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
