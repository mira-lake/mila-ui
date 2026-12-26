package toggle_test

import (
	"bytes"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func TestSwitchAbortedDragStaysBlockedAcrossKeyEvents(t *testing.T) {
	t.Run("value-bounce-then-arrow-key", func(t *testing.T) {
		on := ui.NewSignal(false)
		changes := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				toggle.Switch(on, toggle.SwitchOptions{
					Label: prop.Str("BounceKey"),
				}).OnChange(func() { changes++ })
			})
		}, testkit.WithSize(160, 80))

		r := switchAccess(t, h, "BounceKey").Bounds
		restImg := captureSwitchRect(h, r)
		p0 := ui.Point{X: r.X + 8, Y: r.Y + r.H/2}
		p1 := ui.Point{X: r.X + r.W - 8, Y: r.Y + r.H/2}

		h.Press(p0, 0)
		h.MoveTo(p1)
		h.Advance(60 * time.Millisecond)

		on.Set(true)
		h.Frame()
		on.Set(false)
		h.Frame()

		// Press swell should already be cleared on abort before pointer release.
		h.Advance(600 * time.Millisecond)
		abortedImg := captureSwitchRect(h, r)
		if !bytes.Equal(restImg, abortedImg) {
			t.Fatal("aborted drag kept pressed appearance before pointer release")
		}

		// An unrelated key event while the aborted pointer is still held must not
		// clear the abort state and let release fall back to a click.
		h.Key(0, ui.KeyLeft)
		h.Release(p1)
		if on.Peek() || changes != 0 {
			t.Fatalf("unrelated key reactivated aborted drag: on=%v changes=%d", on.Peek(), changes)
		}

		// Subsequent normal click still works.
		h.ClickAt(p0)
		if !on.Peek() || changes != 1 {
			t.Fatalf("normal click after aborted drag failed: on=%v changes=%d", on.Peek(), changes)
		}
	})

	t.Run("busy-bounce-then-focus-and-arrow-key", func(t *testing.T) {
		on := ui.NewSignal(false)
		busy := ui.NewSignal(false)
		changes := 0
		var sw ui.Element
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				sw = toggle.Switch(on, toggle.SwitchOptions{
					Label: prop.Str("BusyKey"),
					Busy:  busy.Get,
				}).OnChange(func() { changes++ })
			})
		}, testkit.WithSize(160, 80), testkit.WithReduceMotion(true))

		r := switchAccess(t, h, "BusyKey").Bounds
		p0 := ui.Point{X: r.X + 8, Y: r.Y + r.H/2}
		p1 := ui.Point{X: r.X + r.W - 8, Y: r.Y + r.H/2}

		h.Press(p0, 0)
		h.MoveTo(p1)
		busy.Set(true)
		h.Frame()
		busy.Set(false)
		h.Frame()
		sw.Focus()
		h.Frame()
		h.Key(0, ui.KeyRight)
		h.Release(p1)
		if on.Peek() || changes != 0 {
			t.Fatalf("focus and arrow key reactivated busy-aborted drag: on=%v changes=%d", on.Peek(), changes)
		}

		// Keyboard Space activation still works cleanly on the next interaction.
		h.Key(0, ui.KeySpace)
		if !on.Peek() || changes != 1 {
			t.Fatalf("Space after busy-aborted drag failed: on=%v changes=%d", on.Peek(), changes)
		}
	})
}

func TestSwitchLayoutShiftWidthResizeAndDirectionAbortGesture(t *testing.T) {
	t.Run("horizontal-shift-then-small-move", func(t *testing.T) {
		for _, moveDX := range []float32{0, 1} {
			on := ui.NewSignal(false)
			left := ui.NewSignal[float32](55)
			changes := 0
			h := testkit.New(t, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					toggle.Switch(on, toggle.SwitchOptions{
						Label: prop.Str("Shifted"),
					}).Style(
						s.Position(s.Absolute),
						s.Top(20),
						s.Dynamic(func() s.Attr { return s.Left(left.Get()) }),
					).OnChange(func() { changes++ })
				})
			}, testkit.WithSize(200, 96), testkit.WithReduceMotion(true))

			r := switchAccess(t, h, "Shifted").Bounds
			p0 := ui.Point{X: r.X + 12, Y: r.Y + r.H/2}
			h.Press(p0, 0)
			left.Set(0)
			h.Frame()
			if moveDX != 0 {
				h.MoveTo(ui.Point{X: p0.X + moveDX, Y: p0.Y})
			}
			h.Release(ui.Point{X: p0.X + moveDX, Y: p0.Y})
			if on.Peek() || changes != 0 {
				t.Fatalf("moveDX=%g: layout shift caused unintended toggle: on=%v changes=%d", moveDX, on.Peek(), changes)
			}
		}
	})

	t.Run("partial-shift-keeping-pointer-inside", func(t *testing.T) {
		on := ui.NewSignal(false)
		left := ui.NewSignal[float32](55)
		changes := 0
		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				toggle.Switch(on, toggle.SwitchOptions{
					Label: prop.Str("PartialShift"),
				}).Style(
					s.Position(s.Absolute),
					s.Top(20),
					s.Dynamic(func() s.Attr { return s.Left(left.Get()) }),
				).OnChange(func() { changes++ })
			})
		}, testkit.WithSize(200, 96), testkit.WithReduceMotion(true))

		r := switchAccess(t, h, "PartialShift").Bounds
		p0 := ui.Point{X: r.X + 12, Y: r.Y + r.H/2}
		h.Press(p0, 0)
		left.Set(45)
		h.Frame()
		h.Release(p0)
		if on.Peek() || changes != 0 {
			t.Fatalf("partial layout shift toggled switch: on=%v changes=%d", on.Peek(), changes)
		}

		// Fresh click at the new location works normally.
		switchClick(t, h, "PartialShift")
		if !on.Peek() || changes != 1 {
			t.Fatalf("fresh click after layout shift failed: on=%v changes=%d", on.Peek(), changes)
		}
	})

	t.Run("dynamic-track-width-growth-mid-drag", func(t *testing.T) {
		for _, extraMove := range []bool{false, true} {
			on := ui.NewSignal(false)
			onText := ui.NewSignal("")
			changes := 0
			h := testkit.New(t, func() {
				ui.Column().Style(s.Padding(16)).Children(func() {
					toggle.Switch(on, toggle.SwitchOptions{
						Label:  prop.Str("Grow"),
						OnText: onText.Get,
					}).OnChange(func() { changes++ })
				})
			}, testkit.WithSize(320, 96), testkit.WithReduceMotion(true))

			r := switchAccess(t, h, "Grow").Bounds
			p0 := ui.Point{X: r.X + 8, Y: r.Y + r.H/2}
			p1 := ui.Point{X: p0.X + 20, Y: p0.Y}
			h.Press(p0, 0)
			h.MoveTo(p1)
			onText.Set("A very long status label inside track")
			h.Frame()
			endPt := p1
			if extraMove {
				endPt = ui.Point{X: p1.X + 1, Y: p1.Y}
				h.MoveTo(endPt)
			}
			h.Release(endPt)
			if on.Peek() || changes != 0 {
				t.Fatalf("extraMove=%t: track width growth mid-drag committed toggle: on=%v changes=%d", extraMove, on.Peek(), changes)
			}
		}
	})

	t.Run("direction-flip-mid-drag", func(t *testing.T) {
		on := ui.NewSignal(false)
		changes := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(24)).Children(func() {
				toggle.Switch(on, toggle.SwitchOptions{
					Label: prop.Str("FlipDir"),
				}).OnChange(func() { changes++ })
			})
		}, testkit.WithSize(200, 96), testkit.WithReduceMotion(true))

		r := switchAccess(t, h, "FlipDir").Bounds
		p0 := ui.Point{X: r.X + 8, Y: r.Y + r.H/2}
		p1 := ui.Point{X: p0.X + 20, Y: p0.Y}
		h.Press(p0, 0)
		h.MoveTo(p1)
		h.SetDirection(ui.RightToLeft)
		h.Frame()
		h.Release(p1)
		if on.Peek() || changes != 0 {
			t.Fatalf("RTL flip mid-drag committed toggle: on=%v changes=%d", on.Peek(), changes)
		}
	})

	t.Run("window-resize-shifts-row-track-mid-drag", func(t *testing.T) {
		on := ui.NewSignal(false)
		changes := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
				toggle.SwitchRow(on, toggle.SwitchRowOptions{
					Title: prop.Str("ResizeRow"),
				}).OnChange(func() { changes++ })
			})
		}, testkit.WithSize(320, 100), testkit.WithReduceMotion(true))

		row := switchAccess(t, h, "ResizeRow").Bounds
		p0 := ui.Point{X: row.X + row.W - 34, Y: row.Y + 18}
		h.Press(p0, 0)
		h.Resize(200, 100)
		h.Frame()
		h.MoveTo(ui.Point{X: p0.X + 1, Y: p0.Y})
		h.Release(ui.Point{X: p0.X + 1, Y: p0.Y})
		if on.Peek() || changes != 0 {
			t.Fatalf("window resize shifting SwitchRow track committed toggle: on=%v changes=%d", on.Peek(), changes)
		}
	})
}

func TestSwitchFirstFrameThemeAndDisabledPreserveDecorations(t *testing.T) {
	countNonMatching := func(h *testkit.Harness, rect ui.Rect, bg color.RGBA) int {
		img := h.Image()
		diff := 0
		for y := int(rect.Y); y < int(rect.Y+rect.H); y++ {
			for x := int(rect.X); x < int(rect.X+rect.W); x++ {
				if img.RGBAAt(x, y) != bg {
					diff++
				}
			}
		}
		return diff
	}

	t.Run("dynamic-theme-switch", func(t *testing.T) {
		customTheme := theme.Theme(true)
		customTheme.Accent = s.Hex("#E11D48")
		sub := ui.NewSignal(theme.Theme(false))
		on := ui.NewSignal(true)

		h := testkit.New(t, func() {
			ui.Themed(sub).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
					toggle.Switch(on, toggle.SwitchOptions{
						Label:   prop.Str("Decorated"),
						OnText:  prop.Str("On"),
						OnIcon:  icons.Check,
						OnColor: func() s.Color { return s.Palette.Accent },
					})
				})
			})
		}, testkit.WithSize(200, 80), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

		r := switchAccess(t, h, "Decorated").Bounds
		trackTop := r.Y + (r.H-24)/2
		textBox := ui.Rect{X: r.X + 6, Y: trackTop + 4, W: r.W - 30, H: 16}
		thumbBox := ui.Rect{X: r.X + r.W - 19, Y: trackTop + 5, W: 14, H: 14}

		sub.Set(customTheme)
		h.Frame()

		trackBg := h.Image().RGBAAt(int(r.X+4), int(trackTop+12))
		thumbBg := h.Image().RGBAAt(int(r.X+r.W-4), int(trackTop+12))
		if trackBg.R <= trackBg.B {
			t.Fatalf("first frame dynamic theme did not update track fill: %v", trackBg)
		}
		if got := countNonMatching(h, textBox, trackBg); got == 0 {
			t.Fatalf("first frame dynamic theme covered OnText (trackBg=%v)", trackBg)
		}
		if got := countNonMatching(h, thumbBox, thumbBg); got == 0 {
			t.Fatalf("first frame dynamic theme covered thumb icon (thumbBg=%v)", thumbBg)
		}
	})

	t.Run("disabled-and-reenable-first-frame", func(t *testing.T) {
		on := ui.NewSignal(true)
		dis := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				toggle.Switch(on, toggle.SwitchOptions{
					Label:  prop.Str("DisDecorated"),
					OnText: prop.Str("On"),
					OnIcon: icons.Check,
				}).Disabled(dis)
			})
		}, testkit.WithSize(200, 80), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

		tok := h.Tokens().Peek()
		r := switchAccess(t, h, "DisDecorated").Bounds
		trackTop := r.Y + (r.H-24)/2
		textBox := ui.Rect{X: r.X + 6, Y: trackTop + 4, W: r.W - 30, H: 16}
		thumbBox := ui.Rect{X: r.X + r.W - 19, Y: trackTop + 5, W: 14, H: 14}

		dis.Set(true)
		h.Frame()
		wantDisTrack := switchPixel(tok.Disabled.Surface)
		wantDisThumb := switchPixel(tok.Disabled.Icon)
		if got := h.Image().RGBAAt(int(r.X+4), int(trackTop+12)); got != wantDisTrack {
			t.Fatalf("first disabled frame track = %v, want %v", got, wantDisTrack)
		}
		if got := countNonMatching(h, textBox, wantDisTrack); got == 0 {
			t.Fatal("first disabled frame covered OnText")
		}
		if got := countNonMatching(h, thumbBox, wantDisThumb); got == 0 {
			t.Fatal("first disabled frame covered thumb icon")
		}

		// Settle disabled state, then re-enable and check Frame 1.
		h.Frame()
		dis.Set(false)
		h.Frame()
		wantOnTrack := switchPixel(tok.Action.Primary)
		wantOnThumb := switchPixel(tok.Action.OnPrimary)
		if got := h.Image().RGBAAt(int(r.X+4), int(trackTop+12)); got != wantOnTrack {
			t.Fatalf("first re-enabled frame track = %v, want %v", got, wantOnTrack)
		}
		if got := countNonMatching(h, textBox, wantOnTrack); got == 0 {
			t.Fatal("first re-enabled frame covered OnText")
		}
		if got := countNonMatching(h, thumbBox, wantOnThumb); got == 0 {
			t.Fatal("first re-enabled frame covered thumb icon")
		}
	})

	t.Run("busy-theme-switch-first-frame", func(t *testing.T) {
		customTheme := theme.Theme(true)
		customTheme.Accent = s.Hex("#E11D48")
		sub := ui.NewSignal(theme.Theme(false))
		on := ui.NewSignal(true)

		h := testkit.New(t, func() {
			ui.Themed(sub).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
					toggle.Switch(on, toggle.SwitchOptions{
						Label:   prop.Str("BusyDecorated"),
						Busy:    prop.True,
						OnColor: func() s.Color { return s.Palette.Accent },
					})
				})
			})
		}, testkit.WithSize(200, 80), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

		r := switchAccess(t, h, "BusyDecorated").Bounds
		trackTop := r.Y + (r.H-24)/2
		thumbBox := ui.Rect{X: r.X + r.W - 19, Y: trackTop + 5, W: 14, H: 14}

		sub.Set(customTheme)
		h.Frame()
		thumbBg := h.Image().RGBAAt(int(r.X+r.W-4), int(trackTop+12))
		if got := countNonMatching(h, thumbBox, thumbBg); got == 0 {
			t.Fatalf("first frame dynamic theme covered busy indicator (thumbBg=%v)", thumbBg)
		}
	})

	t.Run("animated-busy-arc-theme-switch-first-frame", func(t *testing.T) {
		customTheme := theme.Theme(true)
		customTheme.Accent = s.Hex("#E11D48")
		sub := ui.NewSignal(theme.Theme(false))
		on := ui.NewSignal(true)

		h := testkit.New(t, func() {
			ui.Themed(sub).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
					toggle.Switch(on, toggle.SwitchOptions{
						Label:   prop.Str("BusyArcDecorated"),
						Busy:    prop.True,
						OnColor: func() s.Color { return s.Palette.Accent },
					})
				})
			})
		}, testkit.WithSize(200, 80), testkit.WithMode(theme.AppearanceLight))

		r := switchAccess(t, h, "BusyArcDecorated").Bounds
		trackTop := r.Y + (r.H-24)/2
		thumbBox := ui.Rect{X: r.X + r.W - 19, Y: trackTop + 5, W: 14, H: 14}

		sub.Set(customTheme)
		h.Frame()
		thumbBg := h.Image().RGBAAt(int(r.X+r.W-4), int(trackTop+12))
		if got := countNonMatching(h, thumbBox, thumbBg); got == 0 {
			t.Fatalf("first frame dynamic theme covered animated busy arc (thumbBg=%v)", thumbBg)
		}
	})

	t.Run("track-icon-theme-switch-first-frame", func(t *testing.T) {
		customTheme := theme.Theme(true)
		customTheme.Accent = s.Hex("#E11D48")
		sub := ui.NewSignal(theme.Theme(false))
		on := ui.NewSignal(true)

		h := testkit.New(t, func() {
			ui.Themed(sub).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
					toggle.Switch(on, toggle.SwitchOptions{
						Label:     prop.Str("TrackIconDecorated"),
						OnIcon:    icons.Check,
						TrackIcon: true,
						OnColor:   func() s.Color { return s.Palette.Accent },
					})
				})
			})
		}, testkit.WithSize(200, 80), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

		r := switchAccess(t, h, "TrackIconDecorated").Bounds
		trackTop := r.Y + (r.H-24)/2
		iconBox := ui.Rect{X: r.X + 5, Y: trackTop + 4, W: 16, H: 16}

		sub.Set(customTheme)
		h.Frame()
		trackBg := h.Image().RGBAAt(int(r.X+4), int(trackTop+12))
		if got := countNonMatching(h, iconBox, trackBg); got == 0 {
			t.Fatalf("first frame dynamic theme covered TrackIcon (trackBg=%v)", trackBg)
		}
	})
}

func TestSwitchWidthSkipsThumbIconUpdatesWhenTrackIconDisabled(t *testing.T) {
	on := ui.NewSignal(true)
	useAltIcon := ui.NewSignal(false)
	onTextReads := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			toggle.Switch(on, toggle.SwitchOptions{
				Label: prop.Str("ThumbIconWidth"),
				OnText: func() string {
					onTextReads++
					return "Enabled"
				},
				OnIcon: func() *ui.SVG {
					if useAltIcon.Get() {
						return icons.Minus()
					}
					return icons.Check()
				},
			})
		})
	}, testkit.WithSize(200, 80), testkit.WithReduceMotion(true))

	h.Frame()
	before := onTextReads
	useAltIcon.Set(true)
	h.Frame()
	if onTextReads != before {
		t.Fatalf("changing thumb-only icon re-evaluated width text getter (%d -> %d)", before, onTextReads)
	}
}

func TestSwitchSpaceHoldHostMutationCancelsActivation(t *testing.T) {
	for _, kind := range []string{"Switch", "SwitchRow"} {
		for _, scenario := range []string{"frame-mutation", "zero-frame-mutation", "roundtrip-bounce"} {
			t.Run(kind+"/"+scenario, func(t *testing.T) {
				on := ui.NewSignal(false)
				changes := 0
				h := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16)).Children(func() {
						if kind == "Switch" {
							toggle.Switch(on, toggle.SwitchOptions{
								Label: prop.Str("SpaceHold"),
							}).OnChange(func() { changes++ })
						} else {
							toggle.SwitchRow(on, toggle.SwitchRowOptions{
								Title: prop.Str("SpaceHold"),
							}).OnChange(func() { changes++ })
						}
					})
				}, testkit.WithSize(260, 80), testkit.WithReduceMotion(true))

				h.Key(0, ui.KeyTab)
				if !h.Focused("SpaceHold") {
					t.Fatalf("%s did not take focus", kind)
				}
				h.KeyPress(0, ui.KeySpace)
				wantAfter := true
				switch scenario {
				case "frame-mutation":
					on.Set(true)
					h.Frame()
				case "zero-frame-mutation":
					on.Set(true)
				case "roundtrip-bounce":
					on.Set(true)
					h.Frame()
					on.Set(false)
					h.Frame()
					wantAfter = false
				}
				h.KeyRelease(0, ui.KeySpace)
				if on.Peek() != wantAfter || changes != 0 {
					t.Fatalf("%s/%s activated after host mutation: on=%v (want %v) changes=%d", kind, scenario, on.Peek(), wantAfter, changes)
				}

				// A fresh Space press after cancellation toggles normally once.
				h.Key(0, ui.KeySpace)
				if on.Peek() == wantAfter || changes != 1 {
					t.Fatalf("%s/%s fresh Space press failed: on=%v changes=%d", kind, scenario, on.Peek(), changes)
				}
			})
		}
	}
}
