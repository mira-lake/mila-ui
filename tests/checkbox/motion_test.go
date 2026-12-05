package checkbox_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCheckboxPressSwellPreservesLayoutAndSettles(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			checked := false
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Padding(20).Background(tok.Surface.Canvas).Children(func() {
					checkbox.Checkbox(c.Key("cb"), &checked, checkbox.Options{Label: "Tactile"})
				})
			}, 220, 96)

			restAccess := checkboxAccess(t, tt, "Tactile")
			restImg := bytes.Clone(tt.Image().Pix)

			// Press and hold: visual box expands outward while layout bounds stay identical.
			x, y := restAccess.Bounds.X+9, restAccess.Bounds.Y+18
			tt.Press(x, y)
			tt.Advance(90 * time.Millisecond)

			pressedAccess := checkboxAccess(t, tt, "Tactile")
			if pressedAccess.Bounds != restAccess.Bounds {
				t.Fatalf("press changed layout bounds: %+v -> %+v", restAccess.Bounds, pressedAccess.Bounds)
			}
			// Sample 1 DIP above the resting 18x18 square (which starts at Y+9): expanded edge paints here.
			bg := tt.Image().RGBAAt(int(restAccess.Bounds.X+9), int(restAccess.Bounds.Y+8))
			canvas := tok.Surface.Canvas
			if bg.R == canvas.R && bg.G == canvas.G && bg.B == canvas.B {
				t.Fatalf("mode %s expected outward press expansion above rest box at (%d,%d), still canvas %v",
					mode, int(restAccess.Bounds.X+9), int(restAccess.Bounds.Y+8), bg)
			}

			// Drag away before releasing to cancel toggle: box returns cleanly to rest.
			tt.Move(restAccess.Bounds.X+180, restAccess.Bounds.Y+60)
			tt.Release(restAccess.Bounds.X+180, restAccess.Bounds.Y+60)
			tt.Advance(time.Second)
			if checked {
				t.Fatal("cancelled drag toggled checkbox")
			}
			if !bytes.Equal(restImg, tt.Image().Pix) {
				t.Fatalf("mode %s cancelled press did not settle cleanly back to rest", mode)
			}
		})
	}
}

func TestCheckboxStrokeDrawsInRetractsAndHandlesRapidClicks(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tok := app.Tokens()
	state := ui.CheckOff
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Column(c).Fill().Padding(20).Background(tok.Surface.Canvas).Children(func() {
			checkbox.CheckboxState(c.Key("tri"), &state, checkbox.Options{Label: "Select all", HideLabel: true})
		})
	}, 100, 100)

	// Focus first so offImg includes the steady keyboard focus ring.
	tt.Key(0, ui.KeyTab)
	offImg := bytes.Clone(tt.Image().Pix)

	// Toggle Off -> On via Space: capture mid-stroke frame and settled checked frame.
	tt.Key(0, ui.KeySpace)
	tt.Advance(65 * time.Millisecond)
	midIn := bytes.Clone(tt.Image().Pix)
	tt.Advance(time.Second)
	onImg := bytes.Clone(tt.Image().Pix)
	if state != ui.CheckOn || bytes.Equal(midIn, offImg) || bytes.Equal(midIn, onImg) {
		t.Fatal("check-in did not animate through an intermediate frame before settling")
	}

	// Toggle On -> Off: capture mid-retract frame and verify full return.
	tt.Key(0, ui.KeySpace)
	tt.Advance(60 * time.Millisecond)
	midOut := bytes.Clone(tt.Image().Pix)
	tt.Advance(time.Second)
	if state != ui.CheckOff || bytes.Equal(midOut, onImg) || bytes.Equal(midOut, offImg) {
		t.Fatal("check-out did not retract smoothly through an intermediate frame")
	}
	if !bytes.Equal(tt.Image().Pix, offImg) {
		t.Fatal("settled unchecked state differs from initial off image")
	}

	// Mixed -> On keeps filled appearance and transitions minus bar to checkmark.
	state = ui.CheckMixed
	tt.Frame()
	tt.Advance(time.Second)
	mixedImg := bytes.Clone(tt.Image().Pix)
	if bytes.Equal(mixedImg, offImg) || bytes.Equal(mixedImg, onImg) {
		t.Fatal("mixed state did not render a distinct bar glyph")
	}

	// Rapid repeated toggles must stay bounded and converge cleanly to rest.
	for range 5 {
		tt.Key(0, ui.KeySpace)
		tt.Advance(35 * time.Millisecond)
	}
	tt.Advance(time.Second)
	wantFinal := onImg
	if state == ui.CheckOff {
		wantFinal = offImg
	}
	if !bytes.Equal(tt.Image().Pix, wantFinal) {
		t.Fatalf("rapid clicks did not converge cleanly to settled %v appearance", state)
	}
}

func TestCheckboxReduceMotionAndDisabledSnapImmediately(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tok := app.Tokens()
	checked, disabled, reduced := false, false, true

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		motion.Adopt(c, motion.Policy{ReduceMotion: reduced})
		ui.Column(c).Fill().Padding(20).Background(tok.Surface.Canvas).Children(func() {
			checkbox.Checkbox(c.Key("cb"), &checked, checkbox.Options{Label: "Instant", HideLabel: true, Disabled: disabled})
		})
	}, 100, 100)

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	// Under ReduceMotion, settled fill appears on the toggle frame with zero advance needed.
	r := checkboxAccess(t, tt, "Instant").Bounds
	p := tt.Image().RGBAAt(int(r.X+9), int(r.Y+13))
	want := tok.Action.Primary
	if p.R != want.R || p.G != want.G || p.B != want.B {
		t.Fatalf("reduced motion did not snap immediately: got %v want %v", p, want)
	}

	// Re-enable motion, start animating, then disable mid-flight: must snap immediately.
	reduced = false
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	tt.Advance(40 * time.Millisecond)
	disabled = true
	tt.Frame()
	disabledNow := bytes.Clone(tt.Image().Pix)
	tt.Advance(500 * time.Millisecond)
	if !bytes.Equal(disabledNow, tt.Image().Pix) {
		t.Fatal("disabled checkbox kept animating instead of snapping to rest")
	}
}

func TestCheckboxLateDisabledStopsAllChannels(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tok := app.Tokens()
	checked, late := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Column(c).Fill().Padding(20).Background(tok.Surface.Canvas).Children(func() {
			checkbox.Checkbox(c.Key("cb"), &checked, checkbox.Options{Label: "Late", HideLabel: true}).Disabled(late)
		})
	}, 100, 100)

	// Simultaneously chain-disable and toggle from rest: one corrective frame snaps all channels.
	late, checked = true, true
	tt.Frame()
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("late-disabled checkbox kept requesting frames across channels")
	}
	snapped := bytes.Clone(tt.Image().Pix)
	tt.Advance(150 * time.Millisecond)
	if !bytes.Equal(snapped, tt.Image().Pix) || tt.FramePending() {
		t.Fatal("late-disabled checkbox kept animating after snap")
	}

	// Subsequent host state change while still late-disabled snaps immediately on the same frame.
	checked = false
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("repeated state change while late-disabled scheduled animation frames")
	}

	// Re-enabling restores spring transitions cleanly.
	late = false
	tt.Frame()
	tt.Frame()
	checked = true
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("re-enabled checkbox did not resume spring animation")
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("re-enabled checkbox did not settle cleanly")
	}
}

func TestIconCheckboxPressSwellPreservesTargetBounds(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tok := app.Tokens()
	checked := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Box(c).Fill().Background(tok.Surface.Canvas).Center().Children(func() {
			checkbox.IconCheckbox(c.Key("fav"), &checked, checkbox.IconCheckboxOptions{
				Label: "Favorite", Icon: icons.Heart(), CheckedIcon: icons.HeartFilled(),
			})
		})
	}, 120, 120)

	rest := checkboxAccess(t, tt, "Favorite")
	x, y := rest.Bounds.X+rest.Bounds.W/2, rest.Bounds.Y+rest.Bounds.H/2
	// Hover first so the ghost hover background is already steady before measuring icon scale.
	tt.Move(x, y)
	tt.Frame()

	iconSpan := func() (w, h int) {
		img := tt.Image()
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
	tt.Press(x, y)
	tt.Advance(90 * time.Millisecond)
	pressed := checkboxAccess(t, tt, "Favorite")
	if pressed.Bounds != rest.Bounds || pressed.Bounds.W != 36 || pressed.Bounds.H != 36 {
		t.Fatalf("icon press altered bounds: %+v -> %+v", rest.Bounds, pressed.Bounds)
	}
	pressW, pressH := iconSpan()
	if pressW <= restW || pressH <= restH {
		t.Fatalf("icon press did not enlarge glyph span: rest %dx%d -> pressed %dx%d", restW, restH, pressW, pressH)
	}
	tt.Release(x, y)
	tt.Advance(time.Second)
	if !checked {
		t.Fatal("icon checkbox release did not toggle")
	}
}
