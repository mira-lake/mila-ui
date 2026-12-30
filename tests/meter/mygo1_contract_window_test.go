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
			tt.KeyPress(0, ui.KeyEscape)
			tt.KeyRepeat(0, ui.KeyEscape)
			tt.KeyRelease(0, ui.KeyEscape)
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

func TestMeterFirstFrameScopedInk(t *testing.T) {
	red := s.RGB(225, 39, 43)
	for _, tc := range []struct {
		name string
		ink  s.Color
	}{
		{"pair", s.LightDark(s.Transparent, red)},
		{"palette", s.Palette.Danger},
	} {
		t.Run(tc.name, func(t *testing.T) {
			light := *theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Theme
			dark := *theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Theme
			light.Danger = red
			dark.Danger = s.RGBA(128, 44, 11, 0)
			scope := ui.NewSignal(&light)
			color := func() s.Color { return tc.ink }
			var legend, invalid ui.Element
			h := testkit.New(t, func() {
				ui.Themed(scope).Children(func() {
					ui.Column().Style(s.Width(450), s.Gap(12), s.Padding(8)).Children(func() {
						meter.UsageMeter(6.0, 10.0, meter.UsageMeterOptions{Label: prop.Str("Quota"), Segments: func() []meter.UsageSegment {
							return []meter.UsageSegment{{ID: "a", Label: "Alpha", Value: 6, Color: tc.ink}}
						}})
						meter.ReadingRow(88, 100, meter.ReadingRowOptions{Label: prop.Str("Inline"), ValueText: prop.Str("88 GB"), ValueColor: color})
						legend = meter.CapacityLegend(meter.CapacityLegendOptions{Fill: prop.Str("Used"), Color: color})
						meter.ReadingRow(99, 100, meter.ReadingRowOptions{Label: prop.Str("Labeled"), ValueLabel: prop.Str("Used"), ValueText: prop.Str("99 GB"), ValueColor: color})
						invalid = meter.UsageMeter(6.0, 10.0, meter.UsageMeterOptions{
							Layout: func(_, breakdown func()) { breakdown() },
							Segments: func() []meter.UsageSegment {
								return []meter.UsageSegment{{Label: "No ID", Value: 6, Color: tc.ink}}
							},
						})
					})
				})
			}, testkit.WithSize(480, 330), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			h.SettleFrames(2)
			for _, native := range []*ui.Theme{&dark, &light} {
				scope.Set(native)
				h.Frame()
				tok := theme.TokensPtrFor(native)
				custom := native.Resolve(tc.ink)
				usage, value, fill := custom, custom, custom
				if !custom.IsSet() || custom.A == 0 {
					usage = meter.UsageColor(tok, 0)
					value = tok.Text.Primary
					fill = tok.Accent.Blue.Mark
				}
				rail := h.MustAccessByRole(ui.RoleMeter, "").Bounds
				mark := h.MustAccessByRole(ui.RoleToggleButton, "Alpha, 6.0").Bounds
				mark.W = 20
				swatch := legend.Bounds()
				swatch.W = 12
				static := invalid.Bounds()
				static.W = 10
				for _, check := range []struct {
					name string
					area ui.Rect
					want s.Color
				}{
					{"track", rail, usage}, {"legend", mark, usage}, {"static legend", static, usage},
					{"value", h.MustFind("88 GB"), value}, {"labeled value", h.MustFind("99 GB"), value}, {"capacity", swatch, fill},
				} {
					if !h.AreaHasColor(check.area, check.want, 6) {
						t.Errorf("dark=%t first frame %s missing %v at %+v", native.Dark, check.name, check.want, check.area)
					}
				}
				h.SettleFrames(2)
			}
		})
	}
}

func TestUsageMeterIdleEscapeRepeats(t *testing.T) {
	for _, layout := range []string{"default", "compact", "custom"} {
		t.Run(layout, func(t *testing.T) {
			o := usageMotionOptions()
			o.Compact = layout == "compact"
			if layout == "custom" {
				o.Layout = func(overview, breakdown func()) { overview(); breakdown() }
			}
			presses, repeats := 0, 0
			h := testkit.New(t, func() {
				ui.Shortcut(0, ui.KeyEscape, func() {
					if ui.Current().ShortcutRepeated() {
						repeats++
					} else {
						presses++
					}
				})
				meter.UsageMeter(6.0, 10.0, o)
			}, testkit.WithSize(460, 420), testkit.WithReduceMotion(true))
			h.Key(0, ui.KeyTab)
			if !h.Focused("Documents, 4.0 GB") {
				t.Fatal("first segment not focused")
			}
			h.Key(0, ui.KeySpace)
			h.KeyPress(0, ui.KeyEscape)
			h.KeyRepeat(0, ui.KeyEscape)
			h.KeyRelease(0, ui.KeyEscape)
			if presses != 0 || repeats != 0 {
				t.Fatal("pinned Escape reached host")
			}
			h.KeyPress(0, ui.KeyEscape)
			for range 3 {
				h.KeyRepeat(0, ui.KeyEscape)
			}
			h.KeyRelease(0, ui.KeyEscape)
			if presses != 1 || repeats != 3 {
				t.Fatalf("idle Escape: %d presses, %d repeats", presses, repeats)
			}
		})
	}
}
