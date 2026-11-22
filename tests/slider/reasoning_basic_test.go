package slider_test

import (
	"fmt"
	"image/color"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func sampleBasicReasoningLevels() []slider.ReasoningLevel {
	return []slider.ReasoningLevel{
		{ID: "low", Label: "Low", ShortLabel: "low"},
		{ID: "medium", Label: "Medium", ShortLabel: "med"},
		{ID: "high", Label: "High", ShortLabel: "high"},
		{ID: "xhigh", Label: "Extra High", ShortLabel: "xhigh"},
	}
}

func TestBasicReasoningSliderClickLabelsAndKeyboardLTRAndRTL(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprintf("rtl=%v", rtl), func(t *testing.T) {
			levels := sampleBasicReasoningLevels()
			selected := "medium"
			var changed []string

			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Width(288).Padding(16).Children(func() {
					c.Key("basic-reasoning")
					slider.BasicReasoningSlider(c, &selected, levels, slider.BasicReasoningSliderOptions{
						Label:        "Reasoning effort",
						ReduceMotion: true,
						OnChange: func(id string) {
							changed = append(changed, id)
						},
					})
				})
			}, 340, 140)
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.Frame()

			a := sliderAccess(t, tt, ui.RoleSlider, "Reasoning effort")
			if a.Min != 0 || a.Max != 3 || a.Now != 1 || a.Step != 1 {
				t.Fatalf("rtl=%v unexpected slider range: %+v", rtl, a)
			}

			// Click the "Extra High" stop label button directly.
			xhighBtn := sliderAccess(t, tt, ui.RoleButton, "Extra High")
			tt.ClickAt(xhighBtn.Bounds.X+xhighBtn.Bounds.W/2, xhighBtn.Bounds.Y+xhighBtn.Bounds.H/2)
			tt.Frame()
			if selected != "xhigh" {
				t.Fatalf("rtl=%v clicking Extra High label: got %q want xhigh", rtl, selected)
			}

			// Focus slider track and step via keyboard.
			tt.ClickAt(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
			tt.Frame()
			tt.Key(0, ui.KeyHome)
			tt.Frame()
			if selected != "low" {
				t.Fatalf("rtl=%v Home key: got %q want low", rtl, selected)
			}

			tt.Key(0, ui.KeyRight)
			tt.Frame()
			wantAfterRight := "medium"
			if rtl {
				wantAfterRight = "low"
			}
			if selected != wantAfterRight {
				t.Fatalf("rtl=%v ArrowRight: got %q want %q", rtl, selected, wantAfterRight)
			}

			tt.Key(0, ui.KeyEnd)
			tt.Frame()
			if selected != "xhigh" {
				t.Fatalf("rtl=%v End key: got %q want xhigh", rtl, selected)
			}

			if !slices.Contains(changed, "xhigh") || !slices.Contains(changed, "low") {
				t.Fatalf("rtl=%v expected OnChange events, got %v", rtl, changed)
			}
		})
	}
}

func TestBasicReasoningSliderDragCaptureAndReduceMotion(t *testing.T) {
	for _, reduceMotion := range []bool{false, true} {
		t.Run(fmt.Sprintf("reduceMotion=%v", reduceMotion), func(t *testing.T) {
			levels := sampleBasicReasoningLevels()
			selected := "low"
			var changes []string

			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Column(c).Width(288).Padding(16).Children(func() {
					c.Key("basic-drag")
					slider.BasicReasoningSlider(c, &selected, levels, slider.BasicReasoningSliderOptions{
						Label:        "Reasoning effort",
						ReduceMotion: reduceMotion,
						OnChange: func(id string) {
							changes = append(changes, id)
						},
					})
				})
			}, 340, 140)
			tt.Frame()

			track := sliderAccess(t, tt, ui.RoleSlider, "Reasoning effort")
			r := track.Bounds
			stopX := func(i int) float32 {
				return r.X + 10 + (r.W-20)*float32(i)/float32(len(levels)-1)
			}
			midY := r.Y + r.H/2
			outsideY := r.Y - 12

			tt.Press(stopX(0), midY)
			tt.Frame()

			wantOrder := []string{"medium", "high", "xhigh"}
			for i, want := range wantOrder {
				tt.Move(stopX(i+1), outsideY)
				tt.Frame()
				if selected != want {
					t.Fatalf("drag outside track to stop %d: got %q want %q", i+1, selected, want)
				}
			}

			// Drag midway between high and xhigh, then release to snap to nearest stop.
			tt.Move((stopX(2)+stopX(3))*0.5-6, outsideY)
			tt.Frame()
			if selected != "high" {
				t.Fatalf("mid-drag snap check: got %q want high", selected)
			}
			tt.Release((stopX(2)+stopX(3))*0.5-6, outsideY)
			tt.Frame()

			// Moving pointer after release must not alter selection.
			tt.Move(stopX(0), midY)
			tt.Frame()
			if selected != "high" {
				t.Fatalf("move after release mutated selection: got %q want high", selected)
			}

			if reduceMotion {
				tt.Frame()
				if tt.FramePending() {
					t.Fatalf("expected zero pending animation frames under ReduceMotion=true")
				}
			} else {
				// Let release snap spring settle within 1 second.
				for i := 0; i < 60 && tt.FramePending(); i++ {
					tt.Advance(20 * time.Millisecond)
					tt.Frame()
				}
				if tt.FramePending() {
					t.Fatalf("expected release spring to settle cleanly")
				}
			}
		})
	}
}

func TestBasicReasoningSliderAdaptiveReadoutAndNarrowDensity(t *testing.T) {
	t.Run("standard_wide_shows_non_overlapping_labels", func(t *testing.T) {
		levels := sampleBasicReasoningLevels()
		selected := "high"
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Width(300).Padding(8).Children(func() {
				c.Key("basic-wide")
				slider.BasicReasoningSlider(c, &selected, levels, slider.BasicReasoningSliderOptions{
					Label: "Reasoning effort",
				})
			})
		}, 340, 120)
		tt.Frame()

		var prevRight float32 = -1
		for _, lvl := range levels {
			btn := sliderAccess(t, tt, ui.RoleButton, lvl.Label)
			if prevRight > 0 && btn.Bounds.X < prevRight-0.5 {
				t.Fatalf("stop %q overlaps previous stop: prevRight=%.1f curr=%+v", lvl.ID, prevRight, btn.Bounds)
			}
			prevRight = btn.Bounds.X + btn.Bounds.W
		}
	})

	t.Run("narrow_or_long_labels_switch_to_compact_readout", func(t *testing.T) {
		longLevels := []slider.ReasoningLevel{
			{ID: "minimal", Label: "Minimal"},
			{ID: "balanced", Label: "Balanced"},
			{ID: "deep", Label: "Deep Thinking"},
			{ID: "extended", Label: "Extended Reasoning"},
			{ID: "max", Label: "Maximum Budget"},
		}
		selected := "extended"
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Width(220).Padding(8).Children(func() {
				c.Key("basic-long")
				slider.BasicReasoningSlider(c, &selected, longLevels, slider.BasicReasoningSliderOptions{
					Label:        "Reasoning effort",
					ReduceMotion: true,
				})
			})
		}, 260, 120)
		tt.Frame()

		// Compact readout shows the full active label and stop fraction instead of crowded buttons.
		if !tt.HasText("Extended Reasoning") {
			t.Fatalf("expected compact readout to show full active label Extended Reasoning")
		}
		if !tt.HasText("4 / 5") {
			t.Fatalf("expected compact readout to show fraction 4 / 5")
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Deep Thinking"); ok {
			t.Fatalf("expected crowded long labels to collapse into compact readout")
		}

		// Keyboard still navigates every stop identically.
		track := sliderAccess(t, tt, ui.RoleSlider, "Reasoning effort")
		tt.ClickAt(track.Bounds.X+track.Bounds.W/2, track.Bounds.Y+track.Bounds.H/2)
		tt.Frame()
		tt.Key(0, ui.KeyEnd)
		tt.Frame()
		if selected != "max" || !tt.HasText("Maximum Budget") || !tt.HasText("5 / 5") {
			t.Fatalf("keyboard End in compact readout mode failed: selected=%q", selected)
		}
	})

	t.Run("dense_7_stops_narrow_width", func(t *testing.T) {
		dense := []slider.ReasoningLevel{
			{ID: "off", Label: "Off", ShortLabel: "off"},
			{ID: "minimal", Label: "Minimal", ShortLabel: "min"},
			{ID: "low", Label: "Low", ShortLabel: "low"},
			{ID: "medium", Label: "Medium", ShortLabel: "med"},
			{ID: "high", Label: "High", ShortLabel: "high"},
			{ID: "xhigh", Label: "Extra High", ShortLabel: "xhigh"},
			{ID: "max", Label: "Max", ShortLabel: "max"},
		}
		selected := "high"
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Width(200).Padding(8).Children(func() {
				c.Key("basic-dense")
				slider.BasicReasoningSlider(c, &selected, dense, slider.BasicReasoningSliderOptions{
					Label:        "Reasoning effort",
					ReduceMotion: true,
				})
			})
		}, 240, 120)
		tt.Frame()

		if !tt.HasText("High") || !tt.HasText("5 / 7") {
			t.Fatalf("expected dense narrow slider readout High + 5 / 7")
		}
		track := sliderAccess(t, tt, ui.RoleSlider, "Reasoning effort")
		if track.Max != 6 || track.Now != 4 {
			t.Fatalf("unexpected 7-stop slider metadata: %+v", track)
		}
	})
}

func TestBasicReasoningSliderEdgeCasesAndIsolation(t *testing.T) {
	// Empty levels slice returns zero ui.Element cleanly.
	emptySel := "low"
	emptyTT := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		c.Key("empty-basic")
		el := slider.BasicReasoningSlider(c, &emptySel, nil, slider.BasicReasoningSliderOptions{Label: "Empty"})
		if el.ID() != 0 {
			t.Fatalf("expected zero ui.Element for empty levels")
		}
	}, 240, 100)
	emptyTT.Frame()

	// Single stop renders without panic, keeps valid selection, and does not
	// falsely trigger maxed-out pixel-field animation.
	singleLevels := []slider.ReasoningLevel{{ID: "auto", Label: "Auto"}}
	singleSel := "auto"
	singleTT := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Width(240).Padding(8).Children(func() {
			c.Key("single-basic")
			slider.BasicReasoningSlider(c, &singleSel, singleLevels, slider.BasicReasoningSliderOptions{Label: "Single"})
		})
	}, 280, 120)
	singleTT.Frame()
	if singleSel != "auto" {
		t.Fatalf("single stop mutated selection: %q", singleSel)
	}
	for i := 0; i < 30 && singleTT.FramePending(); i++ {
		singleTT.Advance(20 * time.Millisecond)
		singleTT.Frame()
	}
	if singleTT.FramePending() {
		t.Fatalf("single-stop BasicReasoningSlider must settle without continuous animation")
	}

	// Unknown/empty selection + disabled gating + sibling isolation.
	levels := sampleBasicReasoningLevels()
	selA := ""
	selB := "high"
	disabled := true
	changes := 0

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Width(300).Gap(12).Children(func() {
			c.Key("basic-a")
			slider.BasicReasoningSlider(c, &selA, levels, slider.BasicReasoningSliderOptions{
				Label:    "Basic A",
				Disabled: disabled,
				OnChange: func(string) { changes++ },
			})
			c.Key("basic-b")
			slider.BasicReasoningSlider(c, &selB, levels, slider.BasicReasoningSliderOptions{
				Label: "Basic B",
			})
		})
	}, 340, 220)
	tt.Frame()

	if selA != "" {
		t.Fatalf("expected empty initial selection to stay empty, got %q", selA)
	}
	highBtn := sliderAccess(t, tt, ui.RoleButton, "High")
	tt.ClickAt(highBtn.Bounds.X+highBtn.Bounds.W/2, highBtn.Bounds.Y+highBtn.Bounds.H/2)
	tt.Frame()
	if selA != "" || changes != 0 {
		t.Fatalf("disabled BasicReasoningSlider mutated selection=%q changes=%d", selA, changes)
	}

	disabled = false
	tt.Frame()
	slA := sliderAccess(t, tt, ui.RoleSlider, "Basic A")
	tt.ClickAt(slA.Bounds.X+slA.Bounds.W-10, slA.Bounds.Y+slA.Bounds.H/2)
	tt.Frame()
	if selA != "xhigh" || changes != 1 {
		t.Fatalf("re-enabled Basic A click: got selA=%q changes=%d want xhigh/1", selA, changes)
	}
	if selB != "high" {
		t.Fatalf("Basic A mutated sibling Basic B: %q", selB)
	}
}

func TestBasicReasoningSliderNeutralPaletteAcrossAppearances(t *testing.T) {
	levels := sampleBasicReasoningLevels()
	appearances := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{name: "MoonLight", mode: theme.AppearanceLight},
		{name: "MoonDark", mode: theme.AppearanceDark},
		{name: "OLEDBlack", mode: theme.AppearanceBlack},
	}

	for _, tc := range appearances {
		for _, sel := range []string{"high", "xhigh"} {
			t.Run(tc.name+"_"+sel, func(t *testing.T) {
				selected := sel
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode}).Theme)
					ui.Column(c).Width(288).Padding(16).Children(func() {
						c.Key("basic-neutral")
						slider.BasicReasoningSlider(c, &selected, levels, slider.BasicReasoningSliderOptions{
							Label: "Reasoning effort",
						})
					})
				}, 340, 120)
				tt.Frame()
				if sel == "xhigh" {
					// Advance into the active accelerating pixel wave to inspect lit cells too.
					for range 12 {
						tt.Advance(35 * time.Millisecond)
						tt.Frame()
					}
				}

				track := sliderAccess(t, tt, ui.RoleSlider, "Reasoning effort")
				img := tt.Image()
				if img == nil {
					t.Fatal("expected non-nil software screenshot")
				}

				// Verify pixels inside the painted track stay strictly neutral (no Codex blue/violet tint).
				var maxChroma int
				x0 := int(track.Bounds.X) + 4
				x1 := int(track.Bounds.X+track.Bounds.W) - 4
				y0 := int(track.Bounds.Y) + 4
				y1 := int(track.Bounds.Y+track.Bounds.H) - 4
				for y := y0; y < y1; y++ {
					for x := x0; x < x1; x++ {
						rgba := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
						hi := max(int(rgba.R), max(int(rgba.G), int(rgba.B)))
						lo := min(int(rgba.R), min(int(rgba.G), int(rgba.B)))
						if hi-lo > maxChroma {
							maxChroma = hi - lo
						}
					}
				}
				// Theme neutral grays have slight cool/warm undertone (<= 24 channel spread),
				// whereas Codex blue (#0285ff) has > 240 spread.
				if maxChroma > 36 {
					t.Fatalf("%s (%s): expected neutral track palette, observed chromatic channel spread %d", tc.name, sel, maxChroma)
				}
			})
		}
	}
}

func TestBasicReasoningSliderMaxedPixelFieldLifecycle(t *testing.T) {
	levels := sampleBasicReasoningLevels()

	t.Run("animates_at_max_and_sleeps_cleanly_below_max", func(t *testing.T) {
		selected := "high"
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Width(300).Padding(16).Children(func() {
				c.Key("basic-pixel-life")
				slider.BasicReasoningSlider(c, &selected, levels, slider.BasicReasoningSliderOptions{
					Label: "Reasoning effort",
				})
			})
		}, 340, 120)
		tt.Frame()
		for i := 0; i < 30 && tt.FramePending(); i++ {
			tt.Advance(20 * time.Millisecond)
			tt.Frame()
		}
		if tt.FramePending() {
			t.Fatalf("expected non-max BasicReasoningSlider to stay idle")
		}

		// Reach max -> entry surge + sustained accelerating stream must animate.
		selected = "xhigh"
		tt.Frame()
		if !tt.FramePending() {
			t.Fatalf("expected maxed BasicReasoningSlider to schedule pixel-field frames")
		}

		// Let entry surge pass and verify pixels visibly evolve across frames.
		track := sliderAccess(t, tt, ui.RoleSlider, "Reasoning effort")
		for range 8 {
			tt.Advance(40 * time.Millisecond)
			tt.Frame()
		}
		snapA := captureTrackSample(tt, track.Bounds)
		for range 12 {
			tt.Advance(40 * time.Millisecond)
			tt.Frame()
		}
		snapB := captureTrackSample(tt, track.Bounds)
		if slices.Equal(snapA, snapB) {
			t.Fatalf("expected maxed pixel field to animate across timestamps")
		}
		if !tt.FramePending() {
			t.Fatalf("expected maxed pixel field to stay alive while parked at max")
		}

		// Drop back below max -> fade out cleanly and stop requesting frames.
		selected = "high"
		tt.Frame()
		for i := 0; i < 40 && tt.FramePending(); i++ {
			tt.Advance(25 * time.Millisecond)
			tt.Frame()
		}
		if tt.FramePending() {
			t.Fatalf("expected pixel field to fade out and go idle after leaving max")
		}
	})

	t.Run("reduce_motion_and_disabled_hold_still_at_max", func(t *testing.T) {
		for _, tc := range []struct {
			name     string
			reduce   bool
			disabled bool
		}{
			{name: "reduce_motion", reduce: true},
			{name: "disabled", disabled: true},
		} {
			t.Run(tc.name, func(t *testing.T) {
				selected := "xhigh"
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(true))
					ui.Column(c).Width(300).Padding(16).Children(func() {
						c.Key("basic-pixel-still")
						slider.BasicReasoningSlider(c, &selected, levels, slider.BasicReasoningSliderOptions{
							Label:        "Reasoning effort",
							ReduceMotion: tc.reduce,
							Disabled:     tc.disabled,
						})
					})
				}, 340, 120)
				tt.Frame()
				tt.Frame()
				if tt.FramePending() {
					t.Fatalf("%s: expected zero pending frames when still at max", tc.name)
				}
			})
		}
	})

	t.Run("rtl_maxed_animates_cleanly", func(t *testing.T) {
		selected := "xhigh"
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Width(300).Padding(16).Children(func() {
				c.Key("basic-pixel-rtl")
				slider.BasicReasoningSlider(c, &selected, levels, slider.BasicReasoningSliderOptions{
					Label: "Reasoning effort",
				})
			})
		}, 340, 120)
		tt.SetDirection(ui.RightToLeft)
		tt.Frame()
		if !tt.FramePending() {
			t.Fatalf("expected RTL maxed slider to animate pixel field")
		}
		for range 10 {
			tt.Advance(35 * time.Millisecond)
			tt.Frame()
		}
		if !tt.FramePending() {
			t.Fatalf("expected RTL maxed slider to keep animating while parked at max")
		}
	})
}

func captureTrackSample(tt *ui.Tester, bounds ui.Rect) []uint8 {
	img := tt.Image()
	if img == nil {
		return nil
	}
	var out []uint8
	x0 := int(bounds.X) + 6
	x1 := int(bounds.X+bounds.W) - 18
	y0 := int(bounds.Y) + 8
	y1 := int(bounds.Y+bounds.H) - 8
	for y := y0; y < y1; y += 2 {
		for x := x0; x < x1; x += 4 {
			p := img.RGBAAt(x, y)
			out = append(out, p.R, p.G, p.B)
		}
	}
	return out
}

func TestBasicAndCodexReasoningSlidersShareExactHeightContract(t *testing.T) {
	levels := sampleBasicReasoningLevels()
	selBasic := "high"
	selCodex := "high"

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Row(c).Width(640).Padding(16).Gap(20).Children(func() {
			ui.Column(c).Width(280).Children(func() {
				c.Key("basic-height-check")
				slider.BasicReasoningSlider(c, &selBasic, levels, slider.BasicReasoningSliderOptions{
					Label:        "Basic Bar",
					ReduceMotion: true,
				})
				ui.ButtonBase(c).Size(100, 20).Label("After Basic")
			})
			ui.Column(c).Width(280).Children(func() {
				c.Key("codex-height-check")
				slider.ReasoningSlider(c, &selCodex, levels, slider.ReasoningSliderOptions{
					Label:        "Codex Bar",
					ReduceMotion: true,
				})
				ui.ButtonBase(c).Size(100, 20).Label("After Codex")
			})
		})
	}, 660, 140)
	tt.Frame()

	basicSl := sliderAccess(t, tt, ui.RoleSlider, "Basic Bar")
	codexSl := sliderAccess(t, tt, ui.RoleSlider, "Codex Bar")
	if basicSl.Bounds.H != slider.ReasoningBarControlHeight || codexSl.Bounds.H != slider.ReasoningBarControlHeight {
		t.Fatalf("control heights diverged from contract %.0f: basic=%.1f codex=%.1f",
			slider.ReasoningBarControlHeight, basicSl.Bounds.H, codexSl.Bounds.H)
	}
	if basicSl.Bounds.Y != codexSl.Bounds.Y {
		t.Fatalf("slider top Y diverged: basic=%.1f codex=%.1f", basicSl.Bounds.Y, codexSl.Bounds.Y)
	}

	afterBasic := sliderAccess(t, tt, ui.RoleButton, "After Basic")
	afterCodex := sliderAccess(t, tt, ui.RoleButton, "After Codex")
	if afterBasic.Bounds.Y != afterCodex.Bounds.Y {
		t.Fatalf("total reasoning bar height diverged: afterBasic.Y=%.1f afterCodex.Y=%.1f",
			afterBasic.Bounds.Y, afterCodex.Bounds.Y)
	}
	wantBottom := basicSl.Bounds.Y + slider.ReasoningBarTotalHeight
	if afterBasic.Bounds.Y != wantBottom {
		t.Fatalf("total height = %.1f, want ReasoningBarTotalHeight %.1f",
			afterBasic.Bounds.Y-basicSl.Bounds.Y, slider.ReasoningBarTotalHeight)
	}
}

func TestBasicReasoningSliderFullStopFillsFlushToTrackEdges(t *testing.T) {
	levels := sampleBasicReasoningLevels()
	selected := "xhigh"
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Width(300).Padding(16).Children(func() {
			c.Key("basic-flush")
			slider.BasicReasoningSlider(c, &selected, levels, slider.BasicReasoningSliderOptions{
				Label:        "Flush Check",
				ReduceMotion: true,
			})
		})
	}, 340, 120)
	tt.Frame()

	track := sliderAccess(t, tt, ui.RoleSlider, "Flush Check")
	img := tt.Image()
	midY := int(track.Bounds.Y + track.Bounds.H/2)
	midPx := img.RGBAAt(int(track.Bounds.X+track.Bounds.W/2), midY)
	leftInner := img.RGBAAt(int(track.Bounds.X)+2, midY)
	rightInner := img.RGBAAt(int(track.Bounds.X+track.Bounds.W)-2, midY)
	if leftInner != midPx || rightInner != midPx {
		t.Fatalf("expected flush full fill with no edge moat: left=%v mid=%v right=%v", leftInner, midPx, rightInner)
	}
}

func TestBasicReasoningSliderFastFlickDoesNotOvershootTrack(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprintf("rtl=%v", rtl), func(t *testing.T) {
			levels := sampleBasicReasoningLevels()
			selected := "low"
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Column(c).Width(360).Padding(40).Children(func() {
					c.Key("basic-flick")
					slider.BasicReasoningSlider(c, &selected, levels, slider.BasicReasoningSliderOptions{
						Label: "Flick Check",
					})
				})
			}, 440, 140)
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.Frame()

			track := sliderAccess(t, tt, ui.RoleSlider, "Flick Check")
			r := track.Bounds
			midY := r.Y + r.H/2
			img0 := tt.Image()
			bgLeft := img0.RGBAAt(int(r.X)-10, int(midY))
			bgRight := img0.RGBAAt(int(r.X+r.W)+10, int(midY))

			startX := r.X + 0.20*r.W
			endX := r.X + 0.96*r.W
			if rtl {
				startX = r.X + 0.80*r.W
				endX = r.X + 0.04*r.W
			}
			tt.Press(startX, midY)
			tt.Frame()
			tt.Advance(16 * time.Millisecond)
			tt.Move(endX, midY)
			tt.Frame()
			tt.Release(endX, midY)
			tt.Frame()

			// Step frame-by-frame across the snap animation; handle must never
			// paint outside the track bounds on either side.
			for step := range 24 {
				tt.Advance(10 * time.Millisecond)
				tt.Frame()
				img := tt.Image()
				for dx := 2; dx <= 28; dx += 2 {
					if px := img.RGBAAt(int(r.X)-dx, int(midY)); px != bgLeft {
						t.Fatalf("rtl=%v step=%d: handle overshot left of track by %dpx: got %v want %v", rtl, step, dx, px, bgLeft)
					}
					if px := img.RGBAAt(int(r.X+r.W)+dx, int(midY)); px != bgRight {
						t.Fatalf("rtl=%v step=%d: handle overshot right of track by %dpx: got %v want %v", rtl, step, dx, px, bgRight)
					}
				}
			}
		})
	}
}

func TestBasicReasoningSliderLevelSwapEndsStaleDragCapture(t *testing.T) {
	levels := sampleBasicReasoningLevels()
	selected := "low"
	var changes []string
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Width(288).Padding(16).Children(func() {
			c.Key("basic-level-swap")
			slider.BasicReasoningSlider(c, &selected, levels, slider.BasicReasoningSliderOptions{
				Label:        "Reasoning effort",
				ReduceMotion: true,
				OnChange: func(id string) {
					changes = append(changes, id)
				},
			})
		})
	}, 340, 140)
	tt.Frame()

	track := sliderAccess(t, tt, ui.RoleSlider, "Reasoning effort")
	r := track.Bounds
	midY := r.Y + r.H/2
	rightX := r.X + r.W - 10

	// Start dragging at the right end.
	tt.Press(rightX, midY)
	tt.Frame()
	if selected != "xhigh" {
		t.Fatalf("press right end: got %q want xhigh", selected)
	}

	// Updating only labels keeps active capture alive.
	levels = []slider.ReasoningLevel{
		{ID: "low", Label: "Low Renamed", ShortLabel: "lo"},
		{ID: "medium", Label: "Medium Renamed", ShortLabel: "md"},
		{ID: "high", Label: "High Renamed", ShortLabel: "hi"},
		{ID: "xhigh", Label: "Extra High Renamed", ShortLabel: "xh"},
	}
	tt.Frame()
	tt.Move(r.X+10, midY)
	tt.Frame()
	if selected != "low" {
		t.Fatalf("label-only update should preserve active drag capture: got %q want low", selected)
	}
	tt.Move(rightX, midY)
	tt.Frame()

	// Swapping the ordered stop IDs must retire the old capture so residual
	// pointer moves cannot overwrite the new model's initial stop.
	changes = nil
	levels = []slider.ReasoningLevel{
		{ID: "fast", Label: "Fast"},
		{ID: "balanced", Label: "Balanced"},
		{ID: "deep", Label: "Deep"},
	}
	selected = "fast"
	tt.Frame()
	tt.Move(rightX-2, midY)
	tt.Frame()
	tt.Release(rightX-2, midY)
	tt.Frame()
	if selected != "fast" || len(changes) != 0 {
		t.Fatalf("stale drag capture mutated swapped levels: selected=%q changes=%v", selected, changes)
	}
}

func TestBasicReasoningSliderNarrowTwoStopCollapsesInsteadOfOverlappingClicks(t *testing.T) {
	twoStops := []slider.ReasoningLevel{
		{ID: "a", Label: "Alpha", ShortLabel: "Al"},
		{ID: "b", Label: "Beta", ShortLabel: "B"},
	}
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprintf("rtl=%v", rtl), func(t *testing.T) {
			selected := "a"
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Column(c).Width(44).Padding(0).Children(func() {
					c.Key("basic-tiny-2stop")
					slider.BasicReasoningSlider(c, &selected, twoStops, slider.BasicReasoningSliderOptions{
						Label:        "Tiny",
						ReduceMotion: true,
					})
				})
			}, 120, 120)
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.Frame()
			// Because two 28-DIP button slots cannot fit side-by-side inside a
			// 44-DIP track without overlapping, it must collapse to compact readout.
			if _, ok := tt.AccessByRole(ui.RoleButton, "Alpha"); ok {
				t.Fatalf("rtl=%v expected overlapping 28-DIP stop buttons to collapse into compact readout", rtl)
			}
			if !tt.HasText("1 / 2") {
				t.Fatalf("rtl=%v expected compact step readout 1 / 2", rtl)
			}
		})
	}
}

func TestBasicReasoningSliderClearSelectionAndWindowTransitions(t *testing.T) {
	levels := sampleBasicReasoningLevels()
	selected := "xhigh"
	reduce := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Width(300).Padding(16).Children(func() {
			c.Key("basic-pixel-transitions")
			slider.BasicReasoningSlider(c, &selected, levels, slider.BasicReasoningSliderOptions{
				Label:        "Reasoning effort",
				ReduceMotion: reduce,
			})
		})
	}, 340, 120)
	tt.Frame()
	if !tt.FramePending() {
		t.Fatalf("expected active pixel stream on maxed slider")
	}

	// 1. Window inactive pauses frames; active resumes.
	tt.SetWindowActive(false)
	tt.Frame()
	if tt.FramePending() {
		t.Fatalf("expected zero pending frames when window is inactive")
	}
	tt.SetWindowActive(true)
	tt.Frame()
	if !tt.FramePending() {
		t.Fatalf("expected pixel stream to resume when window becomes active again")
	}

	// 2. Window hidden pauses frames; visible resumes.
	tt.SetWindowHidden(true)
	tt.Frame()
	if tt.FramePending() {
		t.Fatalf("expected zero pending frames when window is hidden")
	}
	tt.SetWindowHidden(false)
	tt.Frame()
	if !tt.FramePending() {
		t.Fatalf("expected pixel stream to resume when window becomes visible again")
	}

	// 3. Runtime ReduceMotion toggle stops and resumes cleanly.
	reduce = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatalf("expected zero pending frames after enabling ReduceMotion at runtime")
	}
	reduce = false
	tt.Frame()
	if !tt.FramePending() {
		t.Fatalf("expected pixel stream to resume after disabling ReduceMotion at runtime")
	}

	// 4. Clearing selection to "" after being maxed must drop residual pixel
	//    state immediately so selecting a non-max stop later never flashes or
	//    requests stale frames.
	for range 6 {
		tt.Advance(35 * time.Millisecond)
		tt.Frame()
	}
	selected = ""
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if tt.FramePending() {
		t.Fatalf("expected cleared selection to stay completely idle")
	}
	selected = "high"
	tt.Frame()
	// Allow only the glide animation (180ms) to settle, never residual pixel frames.
	for i := 0; i < 15 && tt.FramePending(); i++ {
		tt.Advance(20 * time.Millisecond)
		tt.Frame()
	}
	if tt.FramePending() {
		t.Fatalf("expected high selection after empty reset to settle without stale pixel frames")
	}
}

func TestBasicReasoningSliderHighContrastTickAndRimContrast(t *testing.T) {
	modes := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{name: "LightHC", mode: theme.AppearanceLight},
		{name: "DarkHC", mode: theme.AppearanceDark},
		{name: "BlackHC", mode: theme.AppearanceBlack},
	}
	for _, tc := range modes {
		t.Run(tc.name, func(t *testing.T) {
			tok := theme.TokensForAppearance(theme.NewAppearance(theme.AppearanceOptions{
				Mode:         tc.mode,
				HighContrast: true,
			}))
			trackBg := theme.Composite(tok.Surface.Inset, tok.Surface.Canvas)
			fillBg := theme.Composite(tok.Status.Neutral.SurfacePressed, trackBg)
			rim := theme.Composite(tok.Border.Control, trackBg)
			tickUnfilled := theme.Composite(tok.Text.Secondary, trackBg)
			tickFilled := theme.Composite(tok.Text.Primary, fillBg)

			if cr := theme.ContrastRatio(rim, trackBg); cr < 3.0 {
				t.Errorf("%s: track rim contrast %.2f < 3.0", tc.name, cr)
			}
			if cr := theme.ContrastRatio(tickUnfilled, trackBg); cr < 3.0 {
				t.Errorf("%s: unfilled tick contrast %.2f < 3.0", tc.name, cr)
			}
			if cr := theme.ContrastRatio(tickFilled, fillBg); cr < 3.0 {
				t.Errorf("%s: filled tick contrast %.2f < 3.0", tc.name, cr)
			}
		})
	}
}
