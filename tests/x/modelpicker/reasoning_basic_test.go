package modelpicker_test

import (
	"fmt"
	"image/color"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

func sampleBasicReasoningLevels() []modelpicker.Level {
	return []modelpicker.Level{
		{ID: "low", Label: "Low", ShortLabel: "low"},
		{ID: "medium", Label: "Medium", ShortLabel: "med"},
		{ID: "high", Label: "High", ShortLabel: "high"},
		{ID: "xhigh", Label: "Extra High", ShortLabel: "xhigh"},
	}
}

func TestBasicSliderClickLabelsAndKeyboardLTRAndRTL(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprintf("rtl=%v", rtl), func(t *testing.T) {
			levels := sampleBasicReasoningLevels()
			selected := ui.NewSignal("medium")
			var changed []string

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(288), s.Padding(16)).Children(func() {
					modelpicker.BasicSlider(selected, levels, modelpicker.BasicSliderOptions{
						Label: prop.Str("Reasoning effort"),
						OnChange: func(id string) {
							changed = append(changed, id)
						},
					})
				})
			}, testkit.WithSize(340, 140), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			if rtl {
				h.SetDirection(ui.RightToLeft)
			}
			h.Frame()

			a := h.MustAccessByRole(ui.RoleSlider, "Reasoning effort")
			if a.Min != 0 || a.Max != 3 || a.Now != 1 || a.Step != 1 {
				t.Fatalf("rtl=%v unexpected slider range: %+v", rtl, a)
			}

			// Click the "Extra High" stop label button directly.
			xhighBtn := h.MustAccessByRole(ui.RoleButton, "Extra High")
			h.ClickAt(ui.Point{X: xhighBtn.Bounds.X + xhighBtn.Bounds.W/2, Y: xhighBtn.Bounds.Y + xhighBtn.Bounds.H/2})
			h.Frame()
			if selected.Peek() != "xhigh" {
				t.Fatalf("rtl=%v clicking Extra High label: got %q want xhigh", rtl, selected.Peek())
			}

			// Focus slider track and step via keyboard.
			h.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
			h.Frame()
			h.Key(0, ui.KeyHome)
			h.Frame()
			if selected.Peek() != "low" {
				t.Fatalf("rtl=%v Home key: got %q want low", rtl, selected.Peek())
			}

			h.Key(0, ui.KeyRight)
			h.Frame()
			wantAfterRight := "medium"
			if rtl {
				wantAfterRight = "low"
			}
			if selected.Peek() != wantAfterRight {
				t.Fatalf("rtl=%v ArrowRight: got %q want %q", rtl, selected.Peek(), wantAfterRight)
			}

			h.Key(0, ui.KeyEnd)
			h.Frame()
			if selected.Peek() != "xhigh" {
				t.Fatalf("rtl=%v End key: got %q want xhigh", rtl, selected.Peek())
			}

			if !slices.Contains(changed, "xhigh") || !slices.Contains(changed, "low") {
				t.Fatalf("rtl=%v expected OnChange events, got %v", rtl, changed)
			}
		})
	}
}

func TestBasicSliderDragCaptureAndReduceMotion(t *testing.T) {
	for _, reduceMotion := range []bool{false, true} {
		t.Run(fmt.Sprintf("reduceMotion=%v", reduceMotion), func(t *testing.T) {
			levels := sampleBasicReasoningLevels()
			selected := ui.NewSignal("low")
			var changes []string

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(288), s.Padding(16)).Children(func() {
					modelpicker.BasicSlider(selected, levels, modelpicker.BasicSliderOptions{
						Label: prop.Str("Reasoning effort"),
						OnChange: func(id string) {
							changes = append(changes, id)
						},
					})
				})
			}, testkit.WithSize(340, 140), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(reduceMotion))
			h.Frame()

			track := h.MustAccessByRole(ui.RoleSlider, "Reasoning effort")
			r := track.Bounds
			stopX := func(i int) float32 {
				return r.X + 10 + (r.W-20)*float32(i)/float32(len(levels)-1)
			}
			midY := r.Y + r.H/2
			outsideY := r.Y - 12

			h.PressButton(ui.Point{X: stopX(0), Y: midY}, 0, 1)
			h.Frame()

			wantOrder := []string{"medium", "high", "xhigh"}
			for i, want := range wantOrder {
				h.MoveTo(ui.Point{X: stopX(i + 1), Y: outsideY})
				h.Frame()
				if selected.Peek() != want {
					t.Fatalf("drag outside track to stop %d: got %q want %q", i+1, selected.Peek(), want)
				}
			}

			// Drag midway between high and xhigh, then release to snap to nearest stop.
			h.MoveTo(ui.Point{X: (stopX(2)+stopX(3))*0.5 - 6, Y: outsideY})
			h.Frame()
			if selected.Peek() != "high" {
				t.Fatalf("mid-drag snap check: got %q want high", selected.Peek())
			}
			h.ReleaseButton(ui.Point{X: (stopX(2)+stopX(3))*0.5 - 6, Y: outsideY}, 0)
			h.Frame()

			// Moving pointer after release must not alter selection.
			h.MoveTo(ui.Point{X: stopX(0), Y: midY})
			h.Frame()
			if selected.Peek() != "high" {
				t.Fatalf("move after release mutated selection: got %q want high", selected.Peek())
			}

			if reduceMotion {
				h.Frame()
				if h.MotionPending() {
					t.Fatalf("expected zero pending animation frames under ReduceMotion=true")
				}
			} else {
				// Let release snap glide settle within 1 second.
				for i := 0; i < 60 && h.MotionPending(); i++ {
					h.Advance(20 * time.Millisecond)
					h.Frame()
				}
				if h.MotionPending() {
					t.Fatalf("expected release glide to settle cleanly")
				}
			}
		})
	}
}

func TestBasicSliderAdaptiveReadoutAndNarrowDensity(t *testing.T) {
	t.Run("standard_wide_shows_non_overlapping_labels", func(t *testing.T) {
		levels := sampleBasicReasoningLevels()
		selected := ui.NewSignal("high")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(300), s.Padding(8)).Children(func() {
				modelpicker.BasicSlider(selected, levels, modelpicker.BasicSliderOptions{
					Label: prop.Str("Reasoning effort"),
				})
			})
		}, testkit.WithSize(340, 120), testkit.WithMode(theme.AppearanceDark))
		h.Frame()

		var prevRight float32 = -1
		for _, lvl := range levels {
			btn := h.MustAccessByRole(ui.RoleButton, lvl.Label)
			if prevRight > 0 && btn.Bounds.X < prevRight-0.5 {
				t.Fatalf("stop %q overlaps previous stop: prevRight=%.1f curr=%+v", lvl.ID, prevRight, btn.Bounds)
			}
			prevRight = btn.Bounds.X + btn.Bounds.W
		}
	})

	t.Run("narrow_or_long_labels_switch_to_compact_readout", func(t *testing.T) {
		longLevels := []modelpicker.Level{
			{ID: "minimal", Label: "Minimal"},
			{ID: "balanced", Label: "Balanced"},
			{ID: "deep", Label: "Deep Thinking"},
			{ID: "extended", Label: "Extended Reasoning"},
			{ID: "max", Label: "Maximum Budget"},
		}
		selected := ui.NewSignal("extended")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(220), s.Padding(8)).Children(func() {
				modelpicker.BasicSlider(selected, longLevels, modelpicker.BasicSliderOptions{
					Label: prop.Str("Reasoning effort"),
				})
			})
		}, testkit.WithSize(260, 120), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		h.Frame()

		if !h.HasText("Extended Reasoning") {
			t.Fatalf("expected compact readout to show full active label Extended Reasoning")
		}
		if !h.HasText("4 / 5") {
			t.Fatalf("expected compact readout to show fraction 4 / 5")
		}
		if _, ok := h.AccessByRole(ui.RoleButton, "Deep Thinking"); ok {
			t.Fatalf("expected crowded long labels to collapse into compact readout")
		}

		// Keyboard still navigates every stop identically.
		track := h.MustAccessByRole(ui.RoleSlider, "Reasoning effort")
		h.ClickAt(ui.Point{X: track.Bounds.X + track.Bounds.W/2, Y: track.Bounds.Y + track.Bounds.H/2})
		h.Frame()
		h.Key(0, ui.KeyEnd)
		h.Frame()
		if selected.Peek() != "max" || !h.HasText("Maximum Budget") || !h.HasText("5 / 5") {
			t.Fatalf("keyboard End in compact readout mode failed: selected=%q", selected.Peek())
		}
	})

	t.Run("dense_7_stops_narrow_width", func(t *testing.T) {
		dense := []modelpicker.Level{
			{ID: "off", Label: "Off", ShortLabel: "off"},
			{ID: "minimal", Label: "Minimal", ShortLabel: "min"},
			{ID: "low", Label: "Low", ShortLabel: "low"},
			{ID: "medium", Label: "Medium", ShortLabel: "med"},
			{ID: "high", Label: "High", ShortLabel: "high"},
			{ID: "xhigh", Label: "Extra High", ShortLabel: "xhigh"},
			{ID: "max", Label: "Max", ShortLabel: "max"},
		}
		selected := ui.NewSignal("high")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(200), s.Padding(8)).Children(func() {
				modelpicker.BasicSlider(selected, dense, modelpicker.BasicSliderOptions{
					Label: prop.Str("Reasoning effort"),
				})
			})
		}, testkit.WithSize(240, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.Frame()

		if !h.HasText("High") || !h.HasText("5 / 7") {
			t.Fatalf("expected dense narrow slider readout High + 5 / 7")
		}
		track := h.MustAccessByRole(ui.RoleSlider, "Reasoning effort")
		if track.Max != 6 || track.Now != 4 {
			t.Fatalf("unexpected 7-stop slider metadata: %+v", track)
		}
	})
}

func TestBasicSliderEdgeCasesAndIsolation(t *testing.T) {
	// Empty levels slice returns zero ui.Element cleanly.
	emptySel := ui.NewSignal("low")
	emptyH := testkit.New(t, func() {
		el := modelpicker.BasicSlider(emptySel, []modelpicker.Level(nil), modelpicker.BasicSliderOptions{Label: prop.Str("Empty")})
		if el.Valid() {
			t.Fatalf("expected zero ui.Element for empty levels")
		}
	}, testkit.WithSize(240, 100), testkit.WithMode(theme.AppearanceLight))
	emptyH.Frame()

	// Single stop renders without panic, keeps valid selection, and does not
	// falsely trigger maxed-out pixel-field animation.
	singleLevels := []modelpicker.Level{{ID: "auto", Label: "Auto"}}
	singleSel := ui.NewSignal("auto")
	singleH := testkit.New(t, func() {
		ui.Column().Style(s.Width(240), s.Padding(8)).Children(func() {
			modelpicker.BasicSlider(singleSel, singleLevels, modelpicker.BasicSliderOptions{Label: prop.Str("Single")})
		})
	}, testkit.WithSize(280, 120), testkit.WithMode(theme.AppearanceDark))
	singleH.Frame()
	if singleSel.Peek() != "auto" {
		t.Fatalf("single stop mutated selection: %q", singleSel.Peek())
	}
	for i := 0; i < 30 && singleH.MotionPending(); i++ {
		singleH.Advance(20 * time.Millisecond)
		singleH.Frame()
	}
	if singleH.MotionPending() {
		t.Fatalf("single-stop BasicSlider must settle without continuous animation")
	}

	// Unknown/empty selection + disabled gating + sibling isolation.
	levels := sampleBasicReasoningLevels()
	selA := ui.NewSignal("")
	selB := ui.NewSignal("high")
	disabled := ui.NewSignal(true)
	changes := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Gap(12)).Children(func() {
			modelpicker.BasicSlider(selA, levels, modelpicker.BasicSliderOptions{
				Label:    prop.Str("Basic A"),
				OnChange: func(string) { changes++ },
			}).Disabled(disabled)
			modelpicker.BasicSlider(selB, levels, modelpicker.BasicSliderOptions{
				Label: prop.Str("Basic B"),
			})
		})
	}, testkit.WithSize(340, 220), testkit.WithMode(theme.AppearanceLight))
	h.Frame()

	if selA.Peek() != "" {
		t.Fatalf("expected empty initial selection to stay empty, got %q", selA.Peek())
	}
	highBtn := h.MustAccessByRole(ui.RoleButton, "High")
	h.ClickAt(ui.Point{X: highBtn.Bounds.X + highBtn.Bounds.W/2, Y: highBtn.Bounds.Y + highBtn.Bounds.H/2})
	h.Frame()
	if selA.Peek() != "" || changes != 0 {
		t.Fatalf("disabled BasicSlider mutated selection=%q changes=%d", selA.Peek(), changes)
	}

	disabled.Set(false)
	h.Frame()
	slA := h.MustAccessByRole(ui.RoleSlider, "Basic A")
	h.ClickAt(ui.Point{X: slA.Bounds.X + slA.Bounds.W - 10, Y: slA.Bounds.Y + slA.Bounds.H/2})
	h.Frame()
	if selA.Peek() != "xhigh" || changes != 1 {
		t.Fatalf("re-enabled Basic A click: got selA=%q changes=%d want xhigh/1", selA.Peek(), changes)
	}
	if selB.Peek() != "high" {
		t.Fatalf("Basic A mutated sibling Basic B: %q", selB.Peek())
	}
}

func TestBasicSliderNeutralPaletteAcrossAppearances(t *testing.T) {
	levels := sampleBasicReasoningLevels()
	appearances := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{name: "Light", mode: theme.AppearanceLight},
		{name: "Dark", mode: theme.AppearanceDark},
		{name: "Black", mode: theme.AppearanceBlack},
	}

	for _, tc := range appearances {
		for _, sel := range []string{"high", "xhigh"} {
			t.Run(tc.name+"_"+sel, func(t *testing.T) {
				selected := ui.NewSignal(sel)
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(288), s.Padding(16)).Children(func() {
						modelpicker.BasicSlider(selected, levels, modelpicker.BasicSliderOptions{
							Label: prop.Str("Reasoning effort"),
						})
					})
				}, testkit.WithSize(340, 120), testkit.WithMode(tc.mode))
				h.Frame()
				if sel == "xhigh" {
					for range 12 {
						h.Advance(35 * time.Millisecond)
						h.Frame()
					}
				}

				track := h.MustAccessByRole(ui.RoleSlider, "Reasoning effort")
				img := h.Image()
				if img == nil {
					t.Fatal("expected non-nil software screenshot")
				}

				// Verify pixels inside the painted track stay strictly neutral.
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
				if maxChroma > 36 {
					t.Fatalf("%s (%s): expected neutral track palette, observed chromatic channel spread %d", tc.name, sel, maxChroma)
				}
			})
		}
	}
}

func TestBasicSliderMaxedPixelFieldLifecycle(t *testing.T) {
	levels := sampleBasicReasoningLevels()

	t.Run("animates_at_max_and_sleeps_cleanly_below_max", func(t *testing.T) {
		selected := ui.NewSignal("high")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(300), s.Padding(16)).Children(func() {
				modelpicker.BasicSlider(selected, levels, modelpicker.BasicSliderOptions{
					Label: prop.Str("Reasoning effort"),
				})
			})
		}, testkit.WithSize(340, 120), testkit.WithMode(theme.AppearanceDark))
		h.Frame()
		for i := 0; i < 30 && h.MotionPending(); i++ {
			h.Advance(20 * time.Millisecond)
			h.Frame()
		}
		if h.MotionPending() {
			t.Fatalf("expected non-max BasicSlider to stay idle")
		}

		// Reach max -> entry surge + sustained accelerating stream must animate.
		selected.Set("xhigh")
		h.Frame()
		if !h.MotionPending() {
			t.Fatalf("expected maxed BasicSlider to schedule pixel-field frames")
		}

		track := h.MustAccessByRole(ui.RoleSlider, "Reasoning effort")
		for range 8 {
			h.Advance(40 * time.Millisecond)
			h.Frame()
		}
		snapA := captureTrackSample(h, track.Bounds)
		for range 12 {
			h.Advance(40 * time.Millisecond)
			h.Frame()
		}
		snapB := captureTrackSample(h, track.Bounds)
		if slices.Equal(snapA, snapB) {
			t.Fatalf("expected maxed pixel field to animate across timestamps")
		}
		if !h.MotionPending() {
			t.Fatalf("expected maxed pixel field to stay alive while parked at max")
		}

		// Drop back below max -> fade out cleanly and stop requesting frames.
		selected.Set("high")
		h.Frame()
		for i := 0; i < 40 && h.MotionPending(); i++ {
			h.Advance(25 * time.Millisecond)
			h.Frame()
		}
		if h.MotionPending() {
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
				selected := ui.NewSignal("xhigh")
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(300), s.Padding(16)).Children(func() {
						el := modelpicker.BasicSlider(selected, levels, modelpicker.BasicSliderOptions{
							Label: prop.Str("Reasoning effort"),
						})
						if tc.disabled {
							el.Disabled(true)
						}
					})
				}, testkit.WithSize(340, 120), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(tc.reduce))
				h.Frame()
				h.Frame()
				if h.MotionPending() {
					t.Fatalf("%s: expected zero pending frames when still at max", tc.name)
				}
			})
		}
	})

	t.Run("rtl_maxed_animates_cleanly", func(t *testing.T) {
		selected := ui.NewSignal("xhigh")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(300), s.Padding(16)).Children(func() {
				modelpicker.BasicSlider(selected, levels, modelpicker.BasicSliderOptions{
					Label: prop.Str("Reasoning effort"),
				})
			})
		}, testkit.WithSize(340, 120), testkit.WithMode(theme.AppearanceDark))
		h.SetDirection(ui.RightToLeft)
		h.Frame()
		if !h.MotionPending() {
			t.Fatalf("expected RTL maxed slider to animate pixel field")
		}
		for range 10 {
			h.Advance(35 * time.Millisecond)
			h.Frame()
		}
		if !h.MotionPending() {
			t.Fatalf("expected RTL maxed slider to keep animating while parked at max")
		}
	})
}

func captureTrackSample(h *testkit.Harness, bounds ui.Rect) []uint8 {
	img := h.Image()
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

func TestBasicAndCapsuleReasoningSlidersShareExactHeightContract(t *testing.T) {
	levels := sampleBasicReasoningLevels()
	selBasic := ui.NewSignal("high")
	selCapsule := ui.NewSignal("high")

	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(640), s.Padding(16), s.Gap(20)).Children(func() {
			ui.Column().Style(s.Width(280)).Children(func() {
				modelpicker.BasicSlider(selBasic, levels, modelpicker.BasicSliderOptions{
					Label: prop.Str("Basic Bar"),
				})
				ui.ButtonBase().Style(s.Width(100), s.Height(20)).Label("After Basic")
			})
			ui.Column().Style(s.Width(280)).Children(func() {
				modelpicker.ReasoningSlider(selCapsule, levels, modelpicker.ReasoningSliderOptions{
					Label: prop.Str("Capsule Bar"),
				})
				ui.ButtonBase().Style(s.Width(100), s.Height(20)).Label("After Capsule")
			})
		})
	}, testkit.WithSize(660, 140), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.Frame()

	basicSl := h.MustAccessByRole(ui.RoleSlider, "Basic Bar")
	capsuleSl := h.MustAccessByRole(ui.RoleSlider, "Capsule Bar")
	if basicSl.Bounds.H != modelpicker.BarControlHeight || capsuleSl.Bounds.H != modelpicker.BarControlHeight {
		t.Fatalf("control heights diverged from contract %.0f: basic=%.1f capsule=%.1f",
			modelpicker.BarControlHeight, basicSl.Bounds.H, capsuleSl.Bounds.H)
	}
	if basicSl.Bounds.Y != capsuleSl.Bounds.Y {
		t.Fatalf("slider top Y diverged: basic=%.1f capsule=%.1f", basicSl.Bounds.Y, capsuleSl.Bounds.Y)
	}

	afterBasic := h.MustAccessByRole(ui.RoleButton, "After Basic")
	afterCapsule := h.MustAccessByRole(ui.RoleButton, "After Capsule")
	if afterBasic.Bounds.Y != afterCapsule.Bounds.Y {
		t.Fatalf("total reasoning bar height diverged: afterBasic.Y=%.1f afterCapsule.Y=%.1f",
			afterBasic.Bounds.Y, afterCapsule.Bounds.Y)
	}
	wantBottom := basicSl.Bounds.Y + modelpicker.BarTotalHeight
	if afterBasic.Bounds.Y != wantBottom {
		t.Fatalf("total height = %.1f, want modelpicker.BarTotalHeight %.1f",
			afterBasic.Bounds.Y-basicSl.Bounds.Y, modelpicker.BarTotalHeight)
	}
}

func TestBasicSliderFullStopFillsFlushToTrackEdges(t *testing.T) {
	levels := sampleBasicReasoningLevels()
	selected := ui.NewSignal("xhigh")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Padding(16)).Children(func() {
			modelpicker.BasicSlider(selected, levels, modelpicker.BasicSliderOptions{
				Label: prop.Str("Flush Check"),
			})
		})
	}, testkit.WithSize(340, 120), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.Frame()

	track := h.MustAccessByRole(ui.RoleSlider, "Flush Check")
	img := h.Image()
	midY := int(track.Bounds.Y + track.Bounds.H/2)
	midPx := img.RGBAAt(int(track.Bounds.X+track.Bounds.W/2), midY)
	leftInner := img.RGBAAt(int(track.Bounds.X)+2, midY)
	rightInner := img.RGBAAt(int(track.Bounds.X+track.Bounds.W)-2, midY)
	if leftInner != midPx || rightInner != midPx {
		t.Fatalf("expected flush full fill with no edge moat: left=%v mid=%v right=%v", leftInner, midPx, rightInner)
	}
}

func TestBasicSliderFastFlickDoesNotOvershootTrack(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprintf("rtl=%v", rtl), func(t *testing.T) {
			levels := sampleBasicReasoningLevels()
			selected := ui.NewSignal("low")
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(360), s.Padding(40)).Children(func() {
					modelpicker.BasicSlider(selected, levels, modelpicker.BasicSliderOptions{
						Label: prop.Str("Flick Check"),
					})
				})
			}, testkit.WithSize(440, 140), testkit.WithMode(theme.AppearanceDark))
			if rtl {
				h.SetDirection(ui.RightToLeft)
			}
			h.Frame()

			track := h.MustAccessByRole(ui.RoleSlider, "Flick Check")
			r := track.Bounds
			midY := r.Y + r.H/2
			img0 := h.Image()
			bgLeft := img0.RGBAAt(int(r.X)-10, int(midY))
			bgRight := img0.RGBAAt(int(r.X+r.W)+10, int(midY))

			startX := r.X + 0.20*r.W
			endX := r.X + 0.96*r.W
			if rtl {
				startX = r.X + 0.80*r.W
				endX = r.X + 0.04*r.W
			}
			h.PressButton(ui.Point{X: startX, Y: midY}, 0, 1)
			h.Frame()
			h.Advance(16 * time.Millisecond)
			h.MoveTo(ui.Point{X: endX, Y: midY})
			h.Frame()
			h.ReleaseButton(ui.Point{X: endX, Y: midY}, 0)
			h.Frame()

			for step := range 24 {
				h.Advance(10 * time.Millisecond)
				h.Frame()
				img := h.Image()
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

func TestBasicSliderLevelSwapEndsStaleDragCapture(t *testing.T) {
	levels := ui.NewSignalFunc(sampleBasicReasoningLevels(), slices.Equal)
	selected := ui.NewSignal("low")
	var changes []string
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(288), s.Padding(16)).Children(func() {
			modelpicker.BasicSlider(selected, levels, modelpicker.BasicSliderOptions{
				Label: prop.Str("Reasoning effort"),
				OnChange: func(id string) {
					changes = append(changes, id)
				},
			})
		})
	}, testkit.WithSize(340, 140), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.Frame()

	track := h.MustAccessByRole(ui.RoleSlider, "Reasoning effort")
	r := track.Bounds
	midY := r.Y + r.H/2
	rightX := r.X + r.W - 10

	// Start dragging at the right end.
	h.PressButton(ui.Point{X: rightX, Y: midY}, 0, 1)
	h.Frame()
	if selected.Peek() != "xhigh" {
		t.Fatalf("press right end: got %q want xhigh", selected.Peek())
	}

	// Updating only labels keeps active capture alive.
	levels.Set([]modelpicker.Level{
		{ID: "low", Label: "Low Renamed", ShortLabel: "lo"},
		{ID: "medium", Label: "Medium Renamed", ShortLabel: "md"},
		{ID: "high", Label: "High Renamed", ShortLabel: "hi"},
		{ID: "xhigh", Label: "Extra High Renamed", ShortLabel: "xh"},
	})
	h.Frame()
	h.MoveTo(ui.Point{X: r.X + 10, Y: midY})
	h.Frame()
	if selected.Peek() != "low" {
		t.Fatalf("label-only update should preserve active drag capture: got %q want low", selected.Peek())
	}
	h.MoveTo(ui.Point{X: rightX, Y: midY})
	h.Frame()

	// Swapping the ordered stop IDs must retire the old capture so residual
	// pointer moves cannot overwrite the new model's initial stop.
	changes = nil
	levels.Set([]modelpicker.Level{
		{ID: "fast", Label: "Fast"},
		{ID: "balanced", Label: "Balanced"},
		{ID: "deep", Label: "Deep"},
	})
	selected.Set("fast")
	h.Frame()
	h.MoveTo(ui.Point{X: rightX - 2, Y: midY})
	h.Frame()
	h.ReleaseButton(ui.Point{X: rightX - 2, Y: midY}, 0)
	h.Frame()
	if selected.Peek() != "fast" || len(changes) != 0 {
		t.Fatalf("stale drag capture mutated swapped levels: selected=%q changes=%v", selected.Peek(), changes)
	}
}

func TestBasicSliderNarrowTwoStopCollapsesInsteadOfOverlappingClicks(t *testing.T) {
	twoStops := []modelpicker.Level{
		{ID: "a", Label: "Alpha", ShortLabel: "Al"},
		{ID: "b", Label: "Beta", ShortLabel: "B"},
	}
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprintf("rtl=%v", rtl), func(t *testing.T) {
			selected := ui.NewSignal("a")
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(44), s.Padding(0)).Children(func() {
					modelpicker.BasicSlider(selected, twoStops, modelpicker.BasicSliderOptions{
						Label: prop.Str("Tiny"),
					})
				})
			}, testkit.WithSize(120, 120), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
			if rtl {
				h.SetDirection(ui.RightToLeft)
			}
			h.Frame()
			if _, ok := h.AccessByRole(ui.RoleButton, "Alpha"); ok {
				t.Fatalf("rtl=%v expected overlapping 28-DIP stop buttons to collapse into compact readout", rtl)
			}
			if !h.HasText("1 / 2") {
				t.Fatalf("rtl=%v expected compact step readout 1 / 2", rtl)
			}
		})
	}
}

func TestBasicSliderClearSelectionAndWindowTransitions(t *testing.T) {
	levels := sampleBasicReasoningLevels()
	selected := ui.NewSignal("xhigh")
	reduce := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Padding(16)).Children(func() {
			theme.WithReducedMotion(reduce, func() {
				modelpicker.BasicSlider(selected, levels, modelpicker.BasicSliderOptions{
					Label: prop.Str("Reasoning effort"),
				})
			})
		})
	}, testkit.WithSize(340, 120), testkit.WithMode(theme.AppearanceDark))
	h.Frame()
	if !h.MotionPending() {
		t.Fatalf("expected active pixel stream on maxed slider")
	}

	// 1. Window inactive pauses frames; active resumes.
	h.SetWindowActive(false)
	h.Frame()
	if h.MotionPending() {
		t.Fatalf("expected zero pending frames when window is inactive")
	}
	h.SetWindowActive(true)
	h.Frame()
	if !h.MotionPending() {
		t.Fatalf("expected pixel stream to resume when window becomes active again")
	}

	// 2. Window hidden pauses frames; visible resumes.
	h.SetWindowHidden(true)
	h.Frame()
	if h.MotionPending() {
		t.Fatalf("expected zero pending frames when window is hidden")
	}
	h.SetWindowHidden(false)
	h.Frame()
	if !h.MotionPending() {
		t.Fatalf("expected pixel stream to resume when window becomes visible again")
	}

	// 3. Runtime ReduceMotion toggle stops and resumes cleanly.
	reduce.Set(true)
	h.Frame()
	if h.MotionPending() {
		t.Fatalf("expected zero pending frames after enabling ReduceMotion at runtime")
	}
	reduce.Set(false)
	h.Frame()
	if !h.MotionPending() {
		t.Fatalf("expected pixel stream to resume after disabling ReduceMotion at runtime")
	}

	// 4. Clearing selection to "" after being maxed drops residual pixel state
	//    immediately so selecting a non-max stop later never requests stale frames.
	for range 6 {
		h.Advance(35 * time.Millisecond)
		h.Frame()
	}
	selected.Set("")
	h.Frame()
	h.Advance(time.Second)
	h.Frame()
	if h.MotionPending() {
		t.Fatalf("expected cleared selection to stay completely idle")
	}
	selected.Set("high")
	h.Frame()
	for i := 0; i < 15 && h.MotionPending(); i++ {
		h.Advance(20 * time.Millisecond)
		h.Frame()
	}
	if h.MotionPending() {
		t.Fatalf("expected high selection after empty reset to settle without stale pixel frames")
	}
}

func TestBasicSliderHighContrastTickAndRimContrast(t *testing.T) {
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
			tok := theme.NewAppearance(theme.AppearanceOptions{
				Mode:         tc.mode,
				HighContrast: true,
			}).Tokens()
			trackBg := theme.Composite(tok.Surface.Inset, tok.Surface.Canvas)
			fillColor := tok.Status.Neutral.SurfacePressed
			tickFilledColor := tok.Text.Primary
			if tc.mode == theme.AppearanceLight {
				fillColor = tok.Border.Control
				tickFilledColor = tok.Surface.Overlay
			}
			fillBg := theme.Composite(fillColor, trackBg)
			rim := theme.Composite(tok.Border.Control, trackBg)
			tickUnfilled := theme.Composite(tok.Text.Secondary, trackBg)
			tickFilled := theme.Composite(tickFilledColor, fillBg)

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

func TestBasicSliderLightFillContrastMeetsNonTextFloor(t *testing.T) {
	levels := sampleBasicReasoningLevels()
	selected := ui.NewSignal("high")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(288), s.Padding(16)).Children(func() {
			modelpicker.BasicSlider(selected, levels, modelpicker.BasicSliderOptions{
				Label: prop.Str("Reasoning effort"),
			})
		})
	}, testkit.WithSize(340, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.Frame()

	track := h.MustAccessByRole(ui.RoleSlider, "Reasoning effort")
	img := h.Image()
	cy := int(track.Bounds.Y + track.Bounds.H/2)
	// Sample inside the filled segment (between stop 0 and stop 1) and inside
	// the unfilled segment (between stop 2 and stop 3), avoiding tick dots.
	filledPx := color.RGBAModel.Convert(img.At(int(track.Bounds.X+track.Bounds.W*0.22), cy)).(color.RGBA)
	unfilledPx := color.RGBAModel.Convert(img.At(int(track.Bounds.X+track.Bounds.W*0.84), cy)).(color.RGBA)
	filledCol := s.RGB(filledPx.R, filledPx.G, filledPx.B)
	unfilledCol := s.RGB(unfilledPx.R, unfilledPx.G, unfilledPx.B)
	if cr := theme.ContrastRatio(filledCol, unfilledCol); cr < 3.0 {
		t.Fatalf("light basic slider filled (%v) vs unfilled (%v) contrast %.2f < 3.0", filledPx, unfilledPx, cr)
	}
}
