package taskcard_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/taskcard"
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
