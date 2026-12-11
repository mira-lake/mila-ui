package meter_test

import (
	"bytes"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestReadingRowNonFiniteWidthsFallback(t *testing.T) {
	badWidths := []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)), 0, -20}
	for _, size := range []meter.CapacityBarSize{meter.CapacityBarRegular, meter.CapacityBarCompact} {
		for _, bad := range badWidths {
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(420)).Children(func() {
					meter.ReadingRow(meter.ReadingRowOptions{
						Label:      "Tokens",
						ValueText:  "42 / 100",
						LabelWidth: bad,
						ValueWidth: bad,
						Bar:        meter.CapacityBarOptions{Value: 42, Capacity: 100, Size: size, ReduceMotion: true},
					})
				})
			}, testkit.WithSize(460, 120), testkit.WithMode(theme.AppearanceLight))
			_ = h.Image()
			lbl, okL := h.Find("Tokens")
			val, okV := h.Find("42 / 100")
			if !okL || !okV {
				t.Fatalf("size=%v width=%v missing texts: %v", size, bad, h.Texts())
			}
			if math.IsNaN(float64(lbl.W)) || math.IsInf(float64(lbl.W), 0) || lbl.W <= 0 ||
				math.IsNaN(float64(val.W)) || math.IsInf(float64(val.W), 0) || val.W <= 0 ||
				val.X+val.W > 421 {
				t.Fatalf("size=%v width=%v corrupted ReadingRow layout: lbl=%+v val=%+v", size, bad, lbl, val)
			}
		}
	}
}

func TestMeterSystemReduceMotionAcrossConsumers(t *testing.T) {
	t.Run("ContextPercent", func(t *testing.T) {
		v := ui.NewSignalFunc(meter.ContextSnapshot{
			Used:   meter.ContextAmount{Known: true, Amount: 30},
			Window: meter.ContextAmount{Known: true, Amount: 100},
		}, nil)
		h := testkit.New(t, func() {
			meter.ContextPercent(v)
		}, testkit.WithSize(200, 80), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.Frame()
		next := v.Peek()
		next.Used.Amount = 88
		v.Set(next)
		h.Frame()
		if hasPendingWork(h.Tester) || !h.HasText("88.0%") {
			t.Fatalf("ContextPercent did not honor system ReduceMotion: pending=%v texts=%v", hasPendingWork(h.Tester), h.Texts())
		}
	})

	t.Run("UsageMeter hover and headline", func(t *testing.T) {
		o := usageMotionOptions()
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Padding(12)).Children(func() {
				meter.UsageMeter(o)
			})
		}, testkit.WithSize(480, 260), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.Frame()
		legend, ok := h.Find("Documents, 4.0 GB")
		if !ok {
			t.Fatal("missing legend item")
		}
		h.MoveTo(ui.Point{X: legend.X + legend.W/2, Y: legend.Y + legend.H/2})
		if hasPendingWork(h.Tester) {
			t.Fatal("UsageMeter scheduled highlight/headline animation frames under system ReduceMotion")
		}
		if !h.HasText("Documents · 占额度 40.0%") {
			t.Fatalf("hover headline did not update immediately: %v", h.Texts())
		}
	})

	t.Run("ContextUsagePanel hover", func(t *testing.T) {
		v := contextTestSnapshot()
		open := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Padding(12)).Children(func() {
				meter.ContextUsagePanel(v, meter.ContextUsageOptions{Expanded: open})
			})
		}, testkit.WithSize(480, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.Frame()
		row, ok := h.Find("工具定义")
		if !ok {
			t.Fatal("missing category row")
		}
		h.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
		if hasPendingWork(h.Tester) {
			t.Fatal("ContextUsagePanel scheduled fade animation frames under system ReduceMotion")
		}
	})

	t.Run("ContextWindow legend hover and toggle", func(t *testing.T) {
		v := contextTestSnapshot()
		open := ui.NewSignal(true)
		catsOpen := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Padding(12)).Children(func() {
				meter.ContextWindow(v, meter.ContextWindowOptions{
					Usage:              meter.ContextUsageOptions{Expanded: open},
					CategoriesExpanded: catsOpen,
				})
			})
		}, testkit.WithSize(480, 520), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.Frame()
		row, ok := h.Find("工具定义")
		if !ok {
			t.Fatal("missing window legend row")
		}
		h.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
		if hasPendingWork(h.Tester) {
			t.Fatal("ContextWindow legend scheduled hover frames under system ReduceMotion")
		}
	})
}

func TestContextCapacityCompactingRingReducedMotionIsStatic(t *testing.T) {
	for _, mode := range []struct {
		name         string
		optionReduce bool
		systemReduce bool
		known        bool
	}{
		{"option/known", true, false, true},
		{"system/known", false, true, true},
		{"system/unknown", false, true, false},
	} {
		t.Run(mode.name, func(t *testing.T) {
			v := meter.ContextSnapshot{
				Used:   meter.ContextAmount{Known: mode.known, Amount: 64},
				Window: meter.ContextAmount{Known: true, Amount: 100},
			}
			st := meter.NewContextCapacityState(v)
			phase := ui.NewSignal(meter.ContextCompactionIdle)
			h := testkit.New(t, func() {
				ui.Row().Style(s.Padding(12)).Children(func() {
					meter.ContextCapacityWith(st, meter.ContextCapacityOptions{
						Compact:      true,
						ReduceMotion: mode.optionReduce,
						CompactionFunc: func() meter.ContextCompaction {
							return meter.ContextCompaction{ID: "c1", Phase: phase.Get()}
						},
					})
				})
			}, testkit.WithSize(120, 80), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(mode.systemReduce))
			tt := h.Tester
			tt.Frame()
			idlePix := bytes.Clone(tt.Image().Pix)

			phase.Set(meter.ContextCompactionRunning)
			tt.Frame()
			if hasPendingWork(tt) {
				t.Fatal("reduced-motion compacting ring scheduled a pending frame")
			}
			running1 := bytes.Clone(tt.Image().Pix)
			if bytes.Equal(idlePix, running1) {
				t.Fatal("reduced-motion compacting ring was visually indistinguishable from idle")
			}
			for _, step := range []time.Duration{120 * time.Millisecond, 240 * time.Millisecond, 600 * time.Millisecond} {
				tt.Advance(step)
				if hasPendingWork(tt) {
					t.Fatalf("reduced-motion compacting ring rescheduled frames after %v", step)
				}
				if !bytes.Equal(running1, tt.Image().Pix) {
					t.Fatalf("reduced-motion compacting ring changed pixels over %v", step)
				}
			}
		})
	}
}
