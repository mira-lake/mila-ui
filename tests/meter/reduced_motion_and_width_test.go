package meter_test

import (
	"bytes"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestReadingRowNonFiniteWidthsFallback(t *testing.T) {
	badWidths := []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)), 0, -20}
	for _, size := range []meter.CapacityBarSize{meter.CapacityBarRegular, meter.CapacityBarCompact} {
		for _, bad := range badWidths {
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Width(420).Children(func() {
					meter.ReadingRow(c, meter.ReadingRowOptions{
						Label:      "Tokens",
						ValueText:  "42 / 100",
						LabelWidth: bad,
						ValueWidth: bad,
						Bar:        meter.CapacityBarOptions{Value: 42, Capacity: 100, Size: size, ReduceMotion: true},
					})
				})
			}, 460, 120)
			_ = tt.Image()
			lbl, okL := tt.Find("Tokens")
			val, okV := tt.Find("42 / 100")
			if !okL || !okV {
				t.Fatalf("size=%v width=%v missing texts: %v", size, bad, tt.Texts())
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
		v := meter.ContextSnapshot{
			Used:   meter.ContextAmount{Known: true, Amount: 30},
			Window: meter.ContextAmount{Known: true, Amount: 100},
		}
		tt := ui.NewTesterWith(func(c *ui.Context) {
			meter.ContextPercent(c, v)
		}, 200, 80, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		v.Used.Amount = 88
		tt.Frame()
		if tt.FramePending() || !tt.HasText("88.0%") {
			t.Fatalf("ContextPercent did not honor system ReduceMotion: pending=%v texts=%v", tt.FramePending(), tt.Texts())
		}
	})

	t.Run("UsageMeter hover and headline", func(t *testing.T) {
		o := usageMotionOptions()
		tt := ui.NewTesterWith(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Width(420).Padding(12).Children(func() {
				meter.UsageMeter(c, o)
			})
		}, 480, 260, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		legend, ok := tt.Find("Documents, 4.0 GB")
		if !ok {
			t.Fatal("missing legend item")
		}
		tt.Move(legend.X+legend.W/2, legend.Y+legend.H/2)
		if tt.FramePending() {
			t.Fatal("UsageMeter scheduled highlight/headline animation frames under system ReduceMotion")
		}
		if !tt.HasText("Documents · 占额度 40.0%") {
			t.Fatalf("hover headline did not update immediately: %v", tt.Texts())
		}
	})

	t.Run("ContextUsagePanel hover", func(t *testing.T) {
		v := contextTestSnapshot()
		open := true
		tt := ui.NewTesterWith(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Width(420).Padding(12).Children(func() {
				meter.ContextUsagePanel(c, v, meter.ContextUsageOptions{Expanded: &open})
			})
		}, 480, 320, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		row, ok := tt.Find("工具定义")
		if !ok {
			t.Fatal("missing category row")
		}
		tt.Move(row.X+row.W/2, row.Y+row.H/2)
		if tt.FramePending() {
			t.Fatal("ContextUsagePanel scheduled fade animation frames under system ReduceMotion")
		}
	})

	t.Run("ContextWindow legend hover and toggle", func(t *testing.T) {
		v := contextTestSnapshot()
		open := true
		catsOpen := true
		tt := ui.NewTesterWith(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Width(420).Padding(12).Children(func() {
				meter.ContextWindow(c, v, meter.ContextWindowOptions{
					Usage:              meter.ContextUsageOptions{Expanded: &open},
					CategoriesExpanded: &catsOpen,
				})
			})
		}, 480, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		row, ok := tt.Find("工具定义")
		if !ok {
			t.Fatal("missing window legend row")
		}
		tt.Move(row.X+row.W/2, row.Y+row.H/2)
		if tt.FramePending() {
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
			s := meter.NewContextCapacityState(v)
			phase := meter.ContextCompactionIdle
			tt := ui.NewTesterWith(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Row(c).Padding(12).Children(func() {
					meter.ContextCapacityWith(c, s, meter.ContextCapacityOptions{
						Compact:      true,
						ReduceMotion: mode.optionReduce,
						Compaction:   meter.ContextCompaction{ID: "c1", Phase: phase},
					})
				})
			}, 120, 80, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: mode.systemReduce}})
			tt.Frame()
			idlePix := bytes.Clone(tt.Image().Pix)

			phase = meter.ContextCompactionRunning
			tt.Frame()
			if tt.FramePending() {
				t.Fatal("reduced-motion compacting ring scheduled a pending frame")
			}
			running1 := bytes.Clone(tt.Image().Pix)
			if bytes.Equal(idlePix, running1) {
				t.Fatal("reduced-motion compacting ring was visually indistinguishable from idle")
			}
			for _, step := range []time.Duration{120 * time.Millisecond, 240 * time.Millisecond, 600 * time.Millisecond} {
				tt.Advance(step)
				if tt.FramePending() {
					t.Fatalf("reduced-motion compacting ring rescheduled frames after %v", step)
				}
				if !bytes.Equal(running1, tt.Image().Pix) {
					t.Fatalf("reduced-motion compacting ring changed pixels over %v", step)
				}
			}
		})
	}
}
