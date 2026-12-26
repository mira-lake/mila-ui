package meter_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMeterUsageEscapeBubblesToOuterExpandableCardBothLayouts(t *testing.T) {
	for _, customLayout := range []bool{false, true} {
		name := "default_layout"
		if customLayout {
			name = "custom_layout"
		}
		t.Run(name, func(t *testing.T) {
			cardOpen := ui.NewSignal(true)
			o := usageMotionOptions()
			if customLayout {
				o.Layout = func(overview, breakdown func()) {
					overview()
					breakdown()
				}
			}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(420), s.Padding(8)).Children(func() {
					card.ExpandableCard(cardOpen, card.ExpandableCardOptions{
						Title: prop.Str("OuterStorageCard"),
					}, func() {
						meter.UsageMeter(6.0, 10.0, o)
					})
				})
			}, testkit.WithSize(460, 420), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt := h.Tester

			// Pin Documents legend item.
			if err := tt.Click("Documents, 4.0 GB"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if doc, _ := tt.AccessByRole(ui.RoleToggleButton, "Documents, 4.0 GB"); !doc.Checked {
				t.Fatal("Documents did not pin on click")
			}

			// First Escape clears pinned inspection; outer card stays open.
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if doc, _ := tt.AccessByRole(ui.RoleToggleButton, "Documents, 4.0 GB"); doc.Checked {
				t.Fatal("first Escape did not clear pinned segment")
			}
			if !cardOpen.Peek() {
				t.Fatal("first Escape collapsed outer ExpandableCard before clearing pin")
			}

			// Second Escape bubbles cleanly to outer ExpandableCard, folding it and focusing its header.
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if cardOpen.Peek() {
				t.Fatal("second Escape did not bubble to collapse outer ExpandableCard")
			}
			if !tt.Focused("OuterStorageCard") {
				t.Fatal("second Escape did not restore focus to OuterStorageCard header")
			}
		})
	}
}

func TestMeterDynamicThemedAndSymbolicColors(t *testing.T) {
	symSegs := []meter.UsageSegment{{ID: "a", Label: "A", Value: 10, Color: s.Palette.Accent}}

	testkit.AssertMeterThemeSwitch(t, func() {
		meter.CapacityBar(100.0, 100.0, meter.CapacityBarOptions{
			Label: prop.Str("SymbolicBar"),
			Color: func() s.Color { return s.Palette.Accent },
		})
		meter.UsageMeter(10.0, 10.0, meter.UsageMeterOptions{
			Label:    prop.Str("SymbolicUsage"),
			Compact:  true,
			Segments: func() []meter.UsageSegment { return symSegs },
		})
	}, func(tt *ui.Tester, stage string, _ *ui.Theme, want s.Color) {
		bar, ok := tt.AccessByRole(ui.RoleMeter, "SymbolicBar · 100.0%")
		if !ok {
			t.Fatalf("%s: missing SymbolicBar", stage)
		}
		testkit.AssertMeterPixel(t, tt, stage, "CapacityBar", int(bar.Bounds.X+bar.Bounds.W/2), int(bar.Bounds.Y+bar.Bounds.H/2), want)

		usage, ok := tt.AccessByRole(ui.RoleMeter, "SymbolicUsage · 100.0% · Approaching the limit")
		if !ok {
			t.Fatalf("%s: missing SymbolicUsage", stage)
		}
		testkit.AssertMeterPixel(t, tt, stage, "UsageMeter", int(usage.Bounds.X+usage.Bounds.W/2), int(usage.Bounds.Y+usage.Bounds.H/2), want)
	})
}

func TestMeterExternalSliceCloningConstantFuncsAndRTL(t *testing.T) {
	segs := []meter.UsageSegment{{ID: "docs", Label: "Documents", Value: 6}}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(380), s.Gap(8)).Children(func() {
			meter.ReadingRow(func() float64 { return 60 }, func() float64 { return 100 }, meter.ReadingRowOptions{
				Label:     func() string { return "Quota" },
				ValueText: func() string { return "60%" },
			})
			meter.UsageMeter(func() float64 { return 6 }, func() float64 { return 10 }, meter.UsageMeterOptions{
				Label:    func() string { return "Storage" },
				Segments: func() []meter.UsageSegment { return segs },
			})
		})
	}, testkit.WithSize(420, 760), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt := h.Tester

	// Mutating caller slices after mount must not corrupt cloned snapshots.
	segs[0].Label = "MutatedSegment"
	tt.Frame()
	if tt.HasText("MutatedSegment") {
		t.Fatal("mutating caller-owned slices corrupted rendered meter state")
	}

	// RTL mirroring flips leading label and trailing value order.
	lblLTR, ok1 := tt.Find("Quota")
	valLTR, ok2 := tt.Find("60%")
	if !ok1 || !ok2 || lblLTR.X >= valLTR.X {
		t.Fatalf("LTR ReadingRow layout invalid: lbl=%+v val=%+v", lblLTR, valLTR)
	}
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	lblRTL, _ := tt.Find("Quota")
	valRTL, _ := tt.Find("60%")
	if lblRTL.X <= valRTL.X {
		t.Fatalf("RTL ReadingRow did not mirror leading/trailing order: lbl=%+v val=%+v", lblRTL, valRTL)
	}
}
