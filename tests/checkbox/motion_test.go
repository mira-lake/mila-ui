package checkbox_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCheckboxPressSwellPreservesLayoutAndSettles(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			checked := ui.NewSignal(false)
			h := testkit.New(t, func() {
				tokens := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill), s.Padding(20),
					s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
				).Children(func() {
					checkbox.Checkbox(checked, checkbox.Options{Label: prop.Str("Tactile")})
				})
			}, testkit.WithSize(220, 96), testkit.WithMode(mode))

			tok := h.Tokens().Peek()
			restAccess := checkboxAccess(t, h, "Tactile")
			restImg := bytes.Clone(h.Image().Pix)

			// Press and hold: visual box expands outward while layout bounds stay identical.
			pt := ui.Point{X: restAccess.Bounds.X + 9, Y: restAccess.Bounds.Y + 18}
			h.Press(pt, 0)
			h.AssertBudget("press-swell-pure-paint", testkit.Budget{
				Made:     testkit.Zero,
				Measured: testkit.Zero,
			}, func() {
				h.Advance(90 * time.Millisecond)
			})

			pressedAccess := checkboxAccess(t, h, "Tactile")
			if pressedAccess.Bounds != restAccess.Bounds {
				t.Fatalf("press changed layout bounds: %+v -> %+v", restAccess.Bounds, pressedAccess.Bounds)
			}
			// Sample 1-2 DIP above the resting 18x18 square (which starts at Y+9):
			// the underdamped press swell expands outward into this band.
			canvas := tok.Surface.Canvas
			expanded := false
			for _, dy := range []int{7, 8} {
				p := h.Image().RGBAAt(int(restAccess.Bounds.X+9), int(restAccess.Bounds.Y)+dy)
				if p.R != canvas.R || p.G != canvas.G || p.B != canvas.B {
					expanded = true
					break
				}
			}
			if !expanded {
				t.Fatalf("mode %s expected outward press expansion above rest box at (%d,%d..%d), still canvas %v",
					mode, int(restAccess.Bounds.X+9), int(restAccess.Bounds.Y+7), int(restAccess.Bounds.Y+8), canvas)
			}

			// Drag away before releasing to cancel toggle: box returns cleanly to rest.
			away := ui.Point{X: restAccess.Bounds.X + 180, Y: restAccess.Bounds.Y + 60}
			h.MoveTo(away)
			h.Release(away)
			h.Advance(time.Second)
			if checked.Peek() {
				t.Fatal("cancelled drag toggled checkbox")
			}
			if !bytes.Equal(restImg, h.Image().Pix) {
				t.Fatalf("mode %s cancelled press did not settle cleanly back to rest", mode)
			}
		})
	}
}

func TestCheckboxStrokeDrawsInRetractsAndHandlesRapidClicks(t *testing.T) {
	state := ui.NewSignal(ui.CheckOff)
	h := testkit.New(t, func() {
		tokens := theme.TokensOf()
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Padding(20),
			s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
		).Children(func() {
			checkbox.CheckboxState(state, checkbox.Options{Label: prop.Str("Select all"), HideLabel: true})
		})
	}, testkit.WithSize(100, 100), testkit.WithMode(theme.AppearanceLight))

	// Focus first so offImg includes the steady keyboard focus ring.
	h.Key(0, ui.KeyTab)
	offImg := bytes.Clone(h.Image().Pix)

	// Toggle Off -> On via Space: capture mid-stroke frame and settled checked frame.
	h.Key(0, ui.KeySpace)
	h.AssertBudget("stroke-pure-paint", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		h.Advance(65 * time.Millisecond)
	})
	midIn := bytes.Clone(h.Image().Pix)
	h.Advance(time.Second)
	onImg := bytes.Clone(h.Image().Pix)
	if state.Peek() != ui.CheckOn || bytes.Equal(midIn, offImg) || bytes.Equal(midIn, onImg) {
		t.Fatal("check-in did not animate through an intermediate frame before settling")
	}

	// Toggle On -> Off: capture mid-retract frame and verify full return.
	h.Key(0, ui.KeySpace)
	h.Advance(60 * time.Millisecond)
	midOut := bytes.Clone(h.Image().Pix)
	h.Advance(time.Second)
	if state.Peek() != ui.CheckOff || bytes.Equal(midOut, onImg) || bytes.Equal(midOut, offImg) {
		t.Fatal("check-out did not retract smoothly through an intermediate frame")
	}
	if !bytes.Equal(h.Image().Pix, offImg) {
		t.Fatal("settled unchecked state differs from initial off image")
	}

	// Mixed -> On keeps filled appearance and transitions minus bar to checkmark.
	state.Set(ui.CheckMixed)
	h.Frame()
	h.Advance(time.Second)
	mixedImg := bytes.Clone(h.Image().Pix)
	if bytes.Equal(mixedImg, offImg) || bytes.Equal(mixedImg, onImg) {
		t.Fatal("mixed state did not render a distinct bar glyph")
	}

	// Rapid repeated toggles must stay bounded and converge cleanly to rest.
	for range 5 {
		h.Key(0, ui.KeySpace)
		h.Advance(35 * time.Millisecond)
	}
	h.Advance(time.Second)
	wantFinal := onImg
	if state.Peek() == ui.CheckOff {
		wantFinal = offImg
	}
	if !bytes.Equal(h.Image().Pix, wantFinal) {
		t.Fatalf("rapid clicks did not converge cleanly to settled %v appearance", state.Peek())
	}
}

func TestCheckboxReduceMotionAndDisabledSnapImmediately(t *testing.T) {
	checked := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	reduced := ui.NewSignal(true)

	h := testkit.New(t, func() {
		motion.Adopt(func() motion.Policy { return motion.Policy{ReduceMotion: reduced.Get()} })
		tokens := theme.TokensOf()
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Padding(20),
			s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
		).Children(func() {
			checkbox.Checkbox(checked, checkbox.Options{Label: prop.Str("Instant"), HideLabel: true}).Disabled(disabled)
		})
	}, testkit.WithSize(100, 100), testkit.WithMode(theme.AppearanceDark))

	tok := h.Tokens().Peek()
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeySpace)
	// Under ReduceMotion, settled fill appears on the toggle frame with zero advance needed.
	r := checkboxAccess(t, h, "Instant").Bounds
	p := h.Image().RGBAAt(int(r.X+9), int(r.Y+13))
	want := tok.Action.Primary
	if p.R != want.R || p.G != want.G || p.B != want.B {
		t.Fatalf("reduced motion did not snap immediately: got %v want %v", p, want)
	}

	// Re-enable motion, start animating, then disable mid-flight: must snap immediately.
	reduced.Set(false)
	h.Frame()
	h.Key(0, ui.KeySpace)
	h.Advance(40 * time.Millisecond)
	disabled.Set(true)
	h.SettleFrames(2)
	disabledNow := bytes.Clone(h.Image().Pix)
	h.Advance(500 * time.Millisecond)
	if !bytes.Equal(disabledNow, h.Image().Pix) {
		t.Fatal("disabled checkbox kept animating instead of snapping to rest")
	}
}

func TestCheckboxLateDisabledStopsAllChannels(t *testing.T) {
	checked := ui.NewSignal(false)
	late := ui.NewSignal(false)
	h := testkit.New(t, func() {
		tokens := theme.TokensOf()
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Padding(20),
			s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
		).Children(func() {
			checkbox.Checkbox(checked, checkbox.Options{Label: prop.Str("Late"), HideLabel: true}).Disabled(late.Get)
		})
	}, testkit.WithSize(100, 100), testkit.WithMode(theme.AppearanceLight))

	// Simultaneously chain-disable and toggle from rest: one corrective frame snaps all channels.
	late.Set(true)
	checked.Set(true)
	h.Frame()
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("late-disabled checkbox kept requesting frames across channels")
	}
	snapped := bytes.Clone(h.Image().Pix)
	h.Advance(150 * time.Millisecond)
	if !bytes.Equal(snapped, h.Image().Pix) || h.FrameRequested() {
		t.Fatal("late-disabled checkbox kept animating after snap")
	}

	// Subsequent host state change while still late-disabled snaps immediately on the same frame.
	checked.Set(false)
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("repeated state change while late-disabled scheduled animation frames")
	}

	// Re-enabling restores spring transitions cleanly.
	late.Set(false)
	h.Frame()
	h.Frame()
	checked.Set(true)
	h.Frame()
	if !h.FrameRequested() {
		t.Fatal("re-enabled checkbox did not resume spring animation")
	}
	h.Advance(time.Second)
	if h.FrameRequested() {
		t.Fatal("re-enabled checkbox did not settle cleanly")
	}
}

func TestIconCheckboxPressSwellPreservesTargetBounds(t *testing.T) {
	checked := ui.NewSignal(false)
	h := testkit.New(t, func() {
		tokens := theme.TokensOf()
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
			s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
		).Children(func() {
			checkbox.IconCheckbox(checked, checkbox.IconCheckboxOptions{
				Label: prop.Str("Favorite"), Icon: icons.Heart, CheckedIcon: icons.HeartFilled,
			})
		})
	}, testkit.WithSize(120, 120), testkit.WithMode(theme.AppearanceLight))

	rest := checkboxAccess(t, h, "Favorite")
	pt := ui.Point{X: rest.Bounds.X + rest.Bounds.W/2, Y: rest.Bounds.Y + rest.Bounds.H/2}
	// Hover first so the ghost hover background is already steady before measuring icon scale.
	h.MoveTo(pt)
	h.Frame()

	iconSpan := func() (w, hPx int) {
		img := h.Image()
		// Corner inside the 36x36 button carries the steady button background, free of icon ink.
		bg := img.RGBAAt(int(rest.Bounds.X+3), int(rest.Bounds.Y+3))
		minX, maxX := int(rest.Bounds.X+rest.Bounds.W), int(rest.Bounds.X)
		minY, maxY := int(rest.Bounds.Y+rest.Bounds.H), int(rest.Bounds.Y)
		for py := int(rest.Bounds.Y + 4); py < int(rest.Bounds.Y+rest.Bounds.H-4); py++ {
			for px := int(rest.Bounds.X + 4); px < int(rest.Bounds.X+rest.Bounds.W-4); px++ {
				p := img.RGBAAt(px, py)
				diff := max(int(p.R)-int(bg.R), int(bg.R)-int(p.R)) +
					max(int(p.G)-int(bg.G), int(bg.G)-int(p.G)) +
					max(int(p.B)-int(bg.B), int(bg.B)-int(p.B))
				if diff > 35 {
					minX, maxX = min(minX, px), max(maxX, px)
					minY, maxY = min(minY, py), max(maxY, py)
				}
			}
		}
		if maxX < minX || maxY < minY {
			return 0, 0
		}
		return maxX - minX + 1, maxY - minY + 1
	}

	restW, restH := iconSpan()
	h.Press(pt, 0)
	h.AssertBudget("icon-press-swell-pure-paint", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		h.Advance(90 * time.Millisecond)
	})
	pressed := checkboxAccess(t, h, "Favorite")
	if pressed.Bounds != rest.Bounds || pressed.Bounds.W != 36 || pressed.Bounds.H != 36 {
		t.Fatalf("icon press altered bounds: %+v -> %+v", rest.Bounds, pressed.Bounds)
	}
	pressW, pressH := iconSpan()
	if pressW <= restW || pressH <= restH {
		t.Fatalf("icon press did not enlarge glyph span: rest %dx%d -> pressed %dx%d", restW, restH, pressW, pressH)
	}
	h.Release(pt)
	h.Advance(time.Second)
	if !checked.Peek() {
		t.Fatal("icon checkbox release did not toggle")
	}
}
