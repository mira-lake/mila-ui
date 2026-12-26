package contextmeter_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/contextmeter"
)

func TestMeterSystemReduceMotionAcrossConsumers(t *testing.T) {
	t.Run("ContextPercent", func(t *testing.T) {
		v := ui.NewSignalFunc(contextmeter.ContextSnapshot{
			Used:   contextmeter.ContextAmount{Known: true, Amount: 30},
			Window: contextmeter.ContextAmount{Known: true, Amount: 100},
		}, nil)
		h := testkit.New(t, func() {
			contextmeter.ContextPercent(v.Get)
		}, testkit.WithSize(200, 80), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.Frame()
		next := v.Peek()
		next.Used.Amount = 88
		v.Set(next)
		h.Frame()
		if testkit.HasPendingWork(h.Tester) || !h.HasText("88.0%") {
			t.Fatalf("ContextPercent did not honor system ReduceMotion: pending=%v texts=%v", testkit.HasPendingWork(h.Tester), h.Texts())
		}
	})

	t.Run("ContextUsage hover", func(t *testing.T) {
		v := contextTestSnapshot()
		open := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Padding(12)).Children(func() {
				contextmeter.ContextUsage(snapConst(v), open)
			})
		}, testkit.WithSize(480, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.Frame()
		row, ok := h.Find("工具定义")
		if !ok {
			t.Fatal("missing category row")
		}
		h.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
		if testkit.HasPendingWork(h.Tester) {
			t.Fatal("ContextUsage scheduled fade animation frames under system ReduceMotion")
		}
	})

	t.Run("ContextWindow legend hover and toggle", func(t *testing.T) {
		st := contextmeter.NewContextCapacityState(contextTestSnapshot())
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Padding(12)).Children(func() {
				contextmeter.ContextWindow(st, contextmeter.ContextWindowOptions{})
			})
		}, testkit.WithSize(480, 520), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.Frame()
		row, ok := h.Find("工具定义")
		if !ok {
			t.Fatal("missing window legend row")
		}
		h.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
		if testkit.HasPendingWork(h.Tester) {
			t.Fatal("ContextWindow legend scheduled hover frames under system ReduceMotion")
		}
	})
}

func TestContextCapacityCompactingRingReducedMotionIsStatic(t *testing.T) {
	for _, mode := range []struct {
		name         string
		scopedReduce bool
		systemReduce bool
		known        bool
	}{
		{"scoped/known", true, false, true},
		{"system/known", false, true, true},
		{"system/unknown", false, true, false},
	} {
		t.Run(mode.name, func(t *testing.T) {
			v := contextmeter.ContextSnapshot{
				Used:   contextmeter.ContextAmount{Known: mode.known, Amount: 64},
				Window: contextmeter.ContextAmount{Known: true, Amount: 100},
			}
			st := contextmeter.NewContextCapacityState(v)
			localReduce := ui.NewSignal(mode.scopedReduce)
			h := testkit.New(t, func() {
				ui.Row().Style(s.Padding(12)).Children(func() {
					theme.WithReducedMotion(localReduce, func() {
						contextmeter.ContextCapacity(st, contextmeter.ContextCapacityOptions{
							Compact: true,
						})
					})
				})
			}, testkit.WithSize(120, 80), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(mode.systemReduce))
			tt := h.Tester
			tt.Frame()
			idlePix := bytes.Clone(tt.Image().Pix)

			updateState(t, st, func(s *contextmeter.ContextSnapshot) {
				s.Compaction = contextmeter.ContextCompaction{ID: "c1", Phase: contextmeter.ContextCompactionRunning}
			})
			tt.Frame()
			if testkit.HasPendingWork(tt) {
				t.Fatal("reduced-motion compacting ring scheduled a pending frame")
			}
			running1 := bytes.Clone(tt.Image().Pix)
			if bytes.Equal(idlePix, running1) {
				t.Fatal("reduced-motion compacting ring was visually indistinguishable from idle")
			}
			for _, step := range []time.Duration{120 * time.Millisecond, 240 * time.Millisecond, 600 * time.Millisecond} {
				tt.Advance(step)
				if testkit.HasPendingWork(tt) {
					t.Fatalf("reduced-motion compacting ring rescheduled frames after %v", step)
				}
				if !bytes.Equal(running1, tt.Image().Pix) {
					t.Fatalf("reduced-motion compacting ring changed pixels over %v", step)
				}
			}
		})
	}
}
