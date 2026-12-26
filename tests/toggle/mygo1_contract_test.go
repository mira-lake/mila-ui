package toggle_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func TestSwitchNilBindingsStaySafe(t *testing.T) {
	var typedNil *ui.Signal[bool]
	changes := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
			toggle.Switch(nil, toggle.SwitchOptions{Label: prop.Str("NilSwitch")}).OnChange(func() { changes++ })
			toggle.Switch(typedNil, toggle.SwitchOptions{Label: prop.Str("TypedNilSwitch")}).OnChange(func() { changes++ })
			toggle.SwitchRow(nil, toggle.SwitchRowOptions{Title: prop.Str("NilRow")}).OnChange(func() { changes++ })
		})
	}, testkit.WithSize(240, 180))

	for _, name := range []string{"NilSwitch", "TypedNilSwitch", "NilRow"} {
		if a := switchAccess(t, h, name); !a.Disabled || a.Checked {
			t.Fatalf("%s: %+v", name, a)
		}
		switchClick(t, h, name)
	}
	if changes != 0 {
		t.Fatalf("nil switches fired OnChange: changes=%d", changes)
	}
}

func TestToggleDisabledContract(t *testing.T) {
	t.Run("Switch", func(t *testing.T) {
		on := ui.NewSignal(false)
		busy := ui.NewSignal(false)
		changes := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return toggle.Switch(on, toggle.SwitchOptions{
					Label: prop.Str("SwitchContract"),
					Busy:  busy.Get,
				}).OnChange(func() { changes++ })
			},
			ChurnInternal: func(h *testkit.Harness) {
				busy.Set(true)
				h.Frame()
				busy.Set(false)
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				info := h.MustAccessByRole(ui.RoleSwitch, "SwitchContract")
				h.ClickAt(testkit.AccessCenter(info))
			},
			Fires: func() int { return changes },
		})
	})

	t.Run("SwitchRow", func(t *testing.T) {
		on := ui.NewSignal(false)
		busy := ui.NewSignal(false)
		changes := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return toggle.SwitchRow(on, toggle.SwitchRowOptions{
					Title:       prop.Str("RowContract"),
					Description: prop.Str("Contract description"),
					Card:        true,
					Switch:      toggle.SwitchOptions{Busy: busy.Get},
				}).OnChange(func() { changes++ })
			},
			ChurnInternal: func(h *testkit.Harness) {
				busy.Set(true)
				h.Frame()
				busy.Set(false)
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				info := h.MustAccessByRole(ui.RoleSwitch, "RowContract")
				h.ClickAt(testkit.AccessCenter(info))
			},
			Fires: func() int { return changes },
		})
	})

	t.Run("SwitchLocked", func(t *testing.T) {
		on := ui.NewSignal(false)
		locked := ui.NewSignal(false)
		changes := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return toggle.SwitchRow(on, toggle.SwitchRowOptions{
					Title:   prop.Str("LockedContract"),
					Warning: locked.Get,
					Card:    true,
					Switch:  toggle.SwitchOptions{Locked: locked.Get},
				}).OnChange(func() { changes++ })
			},
			ChurnInternal: func(h *testkit.Harness) {
				locked.Set(true)
				h.Frame()
				locked.Set(false)
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				info := h.MustAccessByRole(ui.RoleSwitch, "LockedContract")
				h.ClickAt(testkit.AccessCenter(info))
			},
			Fires: func() int { return changes },
		})
	})
}

func TestSwitchAbortedDragReleaseDoesNotFallbackToClick(t *testing.T) {
	t.Run("busy true then false mid-drag", func(t *testing.T) {
		on := ui.NewSignal(false)
		busy := ui.NewSignal(false)
		changes := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				toggle.Switch(on, toggle.SwitchOptions{
					Label: prop.Str("AbortBusy"),
					Busy:  busy.Get,
				}).OnChange(func() { changes++ })
			})
		}, testkit.WithSize(160, 80), testkit.WithReduceMotion(true))

		r := switchAccess(t, h, "AbortBusy").Bounds
		p0 := ui.Point{X: r.X + 8, Y: r.Y + r.H/2}
		p1 := ui.Point{X: r.X + r.W - 8, Y: r.Y + r.H/2}
		h.Press(p0, 0)
		h.MoveTo(p1)
		busy.Set(true)
		h.Frame()
		busy.Set(false)
		h.Frame()
		h.Release(p1)
		if on.Peek() || changes != 0 {
			t.Fatalf("release after mid-drag Busy abort fell back to click: on=%v changes=%d", on.Peek(), changes)
		}

		// Subsequent normal click still works.
		h.ClickAt(p0)
		if !on.Peek() || changes != 1 {
			t.Fatalf("normal click after aborted drag failed: on=%v changes=%d", on.Peek(), changes)
		}
	})

	t.Run("host value bounce false-true-false mid-drag", func(t *testing.T) {
		on := ui.NewSignal(false)
		changes := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				toggle.Switch(on, toggle.SwitchOptions{
					Label: prop.Str("AbortBounce"),
				}).OnChange(func() { changes++ })
			})
		}, testkit.WithSize(160, 80), testkit.WithReduceMotion(true))

		r := switchAccess(t, h, "AbortBounce").Bounds
		p0 := ui.Point{X: r.X + 8, Y: r.Y + r.H/2}
		p1 := ui.Point{X: r.X + r.W - 8, Y: r.Y + r.H/2}
		h.Press(p0, 0)
		h.MoveTo(p1)
		on.Set(true)
		h.Frame()
		on.Set(false)
		h.Frame()
		h.Release(p1)
		if on.Peek() || changes != 0 {
			t.Fatalf("release after mid-drag value bounce fell back to click: on=%v changes=%d", on.Peek(), changes)
		}

		// Subsequent normal click still works.
		h.ClickAt(p0)
		if !on.Peek() || changes != 1 {
			t.Fatalf("normal click after bounced drag failed: on=%v changes=%d", on.Peek(), changes)
		}
	})
}

func TestSwitchDynamicRemountAndConstantClosuresZeroStaticEffects(t *testing.T) {
	sigA := ui.NewSignal(false)
	active := ui.NewSignal(sigA)
	changes := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			ui.DynamicOn(active.Get, func(sig *ui.Signal[bool]) {
				toggle.Switch(sig, toggle.SwitchOptions{
					Label: prop.Str("Swappable"),
					Busy:  prop.False,
				}).OnChange(func() { changes++ })
			})
		})
	}, testkit.WithSize(220, 120))

	r := switchAccess(t, h, "Swappable").Bounds
	pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}

	// Press on A, remount through nil -> A, then release: stale gesture must retire.
	h.Press(pt, 0)
	active.Set(nil)
	h.Frame()
	active.Set(sigA)
	h.Frame()
	h.Release(pt)
	if sigA.Peek() || changes != 0 {
		t.Fatalf("A->nil->A mid-press toggled stale gesture: a=%v changes=%d", sigA.Peek(), changes)
	}

	// Fresh click on A works normally.
	h.ClickAt(pt)
	if !sigA.Peek() || changes != 1 {
		t.Fatalf("fresh click after A->nil->A failed: a=%v changes=%d", sigA.Peek(), changes)
	}
}

func TestSwitchZeroFrameAncestorDisableUnderKeepFocus(t *testing.T) {
	on := ui.NewSignal(false)
	ancDis := ui.NewSignal(false)
	changes := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			ui.Button("FocusHost")
			ui.Column().KeepFocus().Disabled(ancDis).Children(func() {
				toggle.Switch(on, toggle.SwitchOptions{Label: prop.Str("Kept")}).OnChange(func() { changes++ })
			})
		})
	}, testkit.WithSize(220, 140))

	h.Key(0, ui.KeyTab)
	if !h.Focused("FocusHost") {
		t.Fatal("FocusHost did not take focus")
	}
	r := switchAccess(t, h, "Kept").Bounds
	pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	h.Press(pt, 0)
	ancDis.Set(true) // Zero frames before release under KeepFocus.
	h.Release(pt)
	if on.Peek() || changes != 0 {
		t.Fatalf("zero-frame KeepFocus ancestor disable toggled switch: on=%v changes=%d", on.Peek(), changes)
	}
	if !h.Focused("FocusHost") {
		t.Fatal("KeepFocus switch stole focus from FocusHost")
	}
}

func TestSwitchSecondaryButtonCaptureDoesNotActivateSibling(t *testing.T) {
	for _, btn := range []int{1, 2} {
		t.Run(fmt.Sprintf("button=%d", btn), func(t *testing.T) {
			a := ui.NewSignal(false)
			b := ui.NewSignal(false)
			changesA, changesB := 0, 0

			h := testkit.New(t, func() {
				ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
					toggle.Switch(a, toggle.SwitchOptions{Label: prop.Str("Alpha")}).OnChange(func() { changesA++ })
					toggle.Switch(b, toggle.SwitchOptions{Label: prop.Str("Beta")}).OnChange(func() { changesB++ })
				})
			}, testkit.WithSize(200, 140), testkit.WithReduceMotion(true))

			ra := switchAccess(t, h, "Alpha").Bounds
			rb := switchAccess(t, h, "Beta").Bounds
			pa := ui.Point{X: ra.X + ra.W/2, Y: ra.Y + ra.H/2}
			pb := ui.Point{X: rb.X + rb.W/2, Y: rb.Y + rb.H/2}
			restAlpha := captureSwitchRect(h, ra)

			// Primary press on Alpha, secondary/middle press on Beta while primary
			// stays held, then release primary over Beta while secondary is held.
			h.Press(pa, 0)
			h.PressButton(pb, btn, 0)
			h.Release(pb)
			h.ReleaseButton(pb, btn)
			h.Frame()

			if a.Peek() || b.Peek() || changesA != 0 || changesB != 0 {
				t.Fatalf("button=%d capture activated sibling: a=%v b=%v changesA=%d changesB=%d", btn, a.Peek(), b.Peek(), changesA, changesB)
			}
			// Alpha's visual pressed appearance rolls back cleanly after pointer leaves to Beta.
			afterAlpha := captureSwitchRect(h, ra)
			if !bytes.Equal(restAlpha, afterAlpha) {
				t.Fatalf("button=%d capture left Alpha stuck in pressed appearance", btn)
			}

			// Subsequent normal click on Beta still activates cleanly.
			h.ClickAt(pb)
			if !b.Peek() || changesB != 1 {
				t.Fatalf("normal click on Beta after button=%d press failed: b=%v changesB=%d", btn, b.Peek(), changesB)
			}
		})

		t.Run(fmt.Sprintf("mid-drag-button=%d", btn), func(t *testing.T) {
			a := ui.NewSignal(false)
			b := ui.NewSignal(false)
			changesA, changesB := 0, 0

			h := testkit.New(t, func() {
				ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
					toggle.Switch(a, toggle.SwitchOptions{Label: prop.Str("Alpha")}).OnChange(func() { changesA++ })
					toggle.Switch(b, toggle.SwitchOptions{Label: prop.Str("Beta")}).OnChange(func() { changesB++ })
				})
			}, testkit.WithSize(200, 140), testkit.WithReduceMotion(true))

			ra := switchAccess(t, h, "Alpha").Bounds
			rb := switchAccess(t, h, "Beta").Bounds
			paStart := ui.Point{X: ra.X + 8, Y: ra.Y + ra.H/2}
			paDragged := ui.Point{X: ra.X + ra.W - 4, Y: ra.Y + ra.H/2}
			pb := ui.Point{X: rb.X + rb.W/2, Y: rb.Y + rb.H/2}
			restAlpha := captureSwitchRect(h, ra)

			// Press Alpha, drag past drag threshold so preview moves toward On, then
			// press secondary/middle button on Beta and release primary over Beta.
			h.Press(paStart, 0)
			h.MoveTo(paDragged)
			h.Frame()
			draggedAlpha := captureSwitchRect(h, ra)
			if bytes.Equal(restAlpha, draggedAlpha) {
				t.Fatalf("expected Alpha drag preview to differ from resting appearance before hijack")
			}

			h.PressButton(pb, btn, 0)
			h.Release(pb)
			h.ReleaseButton(pb, btn)
			h.Frame()

			if a.Peek() || b.Peek() || changesA != 0 || changesB != 0 {
				t.Fatalf("mid-drag button=%d capture activated switch: a=%v b=%v changesA=%d changesB=%d", btn, a.Peek(), b.Peek(), changesA, changesB)
			}
			afterAlpha := captureSwitchRect(h, ra)
			if !bytes.Equal(restAlpha, afterAlpha) {
				t.Fatalf("mid-drag button=%d capture left Alpha stuck in dragged preview", btn)
			}

			// Normal click on Alpha still works cleanly after reverted drag hijack.
			h.ClickAt(paStart)
			if !a.Peek() || changesA != 1 {
				t.Fatalf("normal click on Alpha after mid-drag hijack failed: a=%v changesA=%d", a.Peek(), changesA)
			}
		})
	}
}

func TestSwitchDynamicThemedSubtreeFirstFrameSymbolicAccentMatchesReference(t *testing.T) {
	customAccent := s.Hex("#E11D48")
	customTheme := theme.Theme(true)
	customTheme.Accent = customAccent

	sub := ui.NewSignal(theme.Theme(false))
	on := ui.NewSignal(true)

	h := testkit.New(t, func() {
		ui.Themed(sub).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				toggle.Switch(on, toggle.SwitchOptions{
					Label:   prop.Str("Symbolic"),
					OnColor: func() s.Color { return s.Palette.Accent },
				})
			})
		})
	}, testkit.WithSize(160, 80), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	// Reference switch rendered directly under customTheme from frame 1.
	refOn := ui.NewSignal(true)
	ref := testkit.New(t, func() {
		ui.Themed(customTheme).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				toggle.Switch(refOn, toggle.SwitchOptions{
					Label:   prop.Str("Symbolic"),
					OnColor: func() s.Color { return s.Palette.Accent },
				})
			})
		})
	}, testkit.WithSize(160, 80), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	r := switchAccess(t, h, "Symbolic").Bounds
	refR := switchAccess(t, ref, "Symbolic").Bounds
	refPx := ref.Image().RGBAAt(int(refR.X+10), int(refR.Y+refR.H/2))
	lightPx := h.Image().RGBAAt(int(r.X+10), int(r.Y+r.H/2))

	// Switch theme dynamically and verify the VERY FIRST Frame() matches refPx!
	sub.Set(customTheme)
	h.Frame()
	firstFramePx := h.Image().RGBAAt(int(r.X+10), int(r.Y+r.H/2))
	if firstFramePx == lightPx {
		t.Fatalf("first frame after dynamic ui.Themed switch kept stale light color: %v", firstFramePx)
	}
	if firstFramePx != refPx {
		t.Fatalf("first frame symbolic Accent track pixel %v != reference %v", firstFramePx, refPx)
	}
}

func TestSwitchMidAnimationThemeAndDisabledCorrectionsKeepTravelPosition(t *testing.T) {
	scanSpan := func(img *image.RGBA, r ui.Rect, match func(color.RGBA) bool) (minX, maxX int, ok bool) {
		y := int(r.Y + r.H/2)
		minX, maxX = img.Bounds().Max.X, img.Bounds().Min.X
		for x := int(r.X) - 4; x <= int(r.X+r.W)+4; x++ {
			if match(img.RGBAAt(x, y)) {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
				ok = true
			}
		}
		return minX, maxX, ok
	}
	isWhiteThumb := func(c color.RGBA) bool { return c.R >= 252 && c.G >= 252 && c.B >= 252 }

	t.Run("DynamicTheme", func(t *testing.T) {
		lightNative := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Tokens().Native
		customTheme := theme.Theme(true)
		customTheme.Accent = s.Hex("#E11D48")

		sub := ui.NewSignal(lightNative)
		on := ui.NewSignal(false)
		refOn := ui.NewSignal(false)

		h := testkit.New(t, func() {
			ui.Themed(sub).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
					toggle.Switch(on, toggle.SwitchOptions{
						Label:    prop.Str("MidTheme"),
						OffColor: func() s.Color { return s.RGB(30, 30, 30) },
						OnColor:  func() s.Color { return s.Palette.Accent },
					})
				})
			})
		}, testkit.WithSize(160, 80), testkit.WithMode(theme.AppearanceLight))

		// Lockstep reference without theme mismatch: paints directly via SwitchTrack
		// using posAnim for geometry and colorAnim for track blend.
		ref := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				toggle.Switch(refOn, toggle.SwitchOptions{
					Label:    prop.Str("MidThemeRef"),
					OffColor: func() s.Color { return s.RGB(30, 30, 30) },
					OnColor:  func() s.Color { return s.Palette.Accent },
				})
			})
		}, testkit.WithSize(160, 80), testkit.WithMode(theme.AppearanceLight))

		r := switchAccess(t, h, "MidTheme").Bounds
		refR := switchAccess(t, ref, "MidThemeRef").Bounds
		y := int(r.Y + r.H/2)

		on.Set(true)
		refOn.Set(true)
		h.Frame()
		ref.Frame()

		// Advance both in lockstep until the elastic travel spring has carried the
		// thumb well past center while the slower color spring is still mid-blend.
		var beforeTrack color.RGBA
		found := false
		for range 12 {
			h.Advance(15 * time.Millisecond)
			ref.Advance(15 * time.Millisecond)
			img := h.Image()
			minX, maxX, ok := scanSpan(img, r, isWhiteThumb)
			if !ok {
				continue
			}
			centerX := float64(minX+maxX) / 2
			trackPx := img.RGBAAt(int(r.X+4), y)
			// Exposed left track is visibly blending toward blue (B > 60) yet not settled (< 180).
			if centerX >= float64(r.X)+28 && trackPx.B > 60 && trackPx.B < 180 {
				beforeTrack = trackPx
				found = true
				break
			}
		}
		if !found {
			t.Fatal("did not observe a mid-animation frame where thumb travel leads track color blend")
		}

		// Flip ui.Themed mid-animation; step both harnesses by the exact same Frame()
		// tick (16ms) so DrawOver runs on h while SwitchTrack runs directly on ref.
		sub.Set(customTheme)
		h.Frame()
		ref.Frame()

		afterImg := h.Image()
		afterTrack := afterImg.RGBAAt(int(r.X+4), y)
		if afterTrack == beforeTrack {
			t.Fatalf("DrawOver did not update track color on mid-animation theme switch: %v", afterTrack)
		}
		// Live rose accent (#E11D48) must dominate red over blue, yet stay mid-blend (< 205)
		// because DrawOver resolves colors from ColorPos rather than jumping to settled ON.
		if afterTrack.R <= afterTrack.B || afterTrack.R >= 205 {
			t.Fatalf("mid-animation theme-corrected track = %v, want intermediate rose blend (R > B and R < 205)", afterTrack)
		}

		afterMinX, afterMaxX, ok := scanSpan(afterImg, r, isWhiteThumb)
		if !ok {
			t.Fatal("thumb not found after mid-animation dynamic theme correction")
		}
		refMinX, refMaxX, refOK := scanSpan(ref.Image(), refR, isWhiteThumb)
		if !refOK {
			t.Fatal("reference thumb not found on mid-animation frame")
		}
		afterRelMin, afterRelMax := afterMinX-int(r.X), afterMaxX-int(r.X)
		refRelMin, refRelMax := refMinX-int(refR.X), refMaxX-int(refR.X)
		if afterRelMin != refRelMin || afterRelMax != refRelMax {
			t.Fatalf("mid-animation theme DrawOver thumb span [%d,%d] != lockstep SwitchTrack reference [%d,%d]",
				afterRelMin, afterRelMax, refRelMin, refRelMax)
		}
	})

	t.Run("AncestorDisabled", func(t *testing.T) {
		on := ui.NewSignal(false)
		ancDis := ui.NewSignal(false)

		h := testkit.New(t, func() {
			tokens := theme.TokensOf()
			ui.Column().Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.Padding(16),
				s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
			).Disabled(ancDis).Children(func() {
				toggle.Switch(on, toggle.SwitchOptions{
					Label:    prop.Str("MidDis"),
					OffColor: func() s.Color { return s.RGB(30, 30, 30) },
					OnColor:  func() s.Color { return s.RGB(30, 96, 204) },
				})
			})
		}, testkit.WithSize(160, 80), testkit.WithMode(theme.AppearanceBlack))

		tok := h.Tokens().Peek()
		r := switchAccess(t, h, "MidDis").Bounds
		y := int(r.Y + r.H/2)

		on.Set(true)
		h.Frame()

		var beforeMaxX int
		found := false
		for range 12 {
			h.Advance(15 * time.Millisecond)
			img := h.Image()
			minX, maxX, ok := scanSpan(img, r, isWhiteThumb)
			if !ok {
				continue
			}
			centerX := float64(minX+maxX) / 2
			trackPx := img.RGBAAt(int(r.X+4), y)
			if centerX >= float64(r.X)+28 && trackPx.B > 60 && trackPx.B < 180 {
				beforeMaxX = maxX
				found = true
				break
			}
		}
		if !found {
			t.Fatal("did not observe a mid-animation frame where thumb travel leads track color blend")
		}

		// Disable ancestor mid-animation without advancing time; first frame runs DrawOver
		// before SwitchTrack's posted paintDisabled update commits.
		ancDis.Set(true)
		h.Frame()

		afterImg := h.Image()
		wantDisTrack := switchPixel(tok.Disabled.Surface)
		wantDisThumb := switchPixel(tok.Disabled.Icon)
		if got := afterImg.RGBAAt(int(r.X+4), y); got != wantDisTrack {
			t.Fatalf("first mid-animation disabled track pixel = %v, want %v", got, wantDisTrack)
		}
		disMinX, disMaxX, ok := scanSpan(afterImg, r, func(c color.RGBA) bool { return c == wantDisThumb })
		if !ok {
			t.Fatalf("disabled thumb (%v) not found on first mid-animation disabled frame", wantDisThumb)
		}
		disCenter := float64(disMinX+disMaxX) / 2
		// If DrawOver had mistakenly positioned the thumb with ColorPos instead of
		// TravelPos, disCenter would jump backward by ~6-9px toward the track midpoint.
		if disCenter < float64(r.X)+29 {
			t.Fatalf("mid-animation disabled DrawOver snapped thumb back to center=%.1f (span=[%d,%d], beforeMaxX=%d, r.X=%.0f)",
				disCenter, disMinX, disMaxX, beforeMaxX, r.X)
		}
		if math.Abs(float64(disMaxX-beforeMaxX)) > 2.0 {
			t.Fatalf("mid-animation disabled DrawOver right edge = %d, want within 2px of beforeMaxX=%d", disMaxX, beforeMaxX)
		}
		// First disabled frame must not leave swollen thumb residue above or below the track.
		wantCanvas := switchPixel(tok.Surface.Canvas)
		for _, probeY := range []int{int(r.Y) - 1, int(r.Y + r.H)} {
			if got := afterImg.RGBAAt(int(disCenter), probeY); got != wantCanvas {
				t.Fatalf("mid-animation disabled frame leaked swollen pixel at (%d,%d) = %v, want canvas %v",
					int(disCenter), probeY, got, wantCanvas)
			}
		}
	})
}

func captureSwitchRect(h *testkit.Harness, r ui.Rect) []byte {
	img := h.Image()
	var out []byte
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			c := img.RGBAAt(x, y)
			out = append(out, c.R, c.G, c.B, c.A)
		}
	}
	return out
}
