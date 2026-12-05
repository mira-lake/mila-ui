package choiceface

import (
	"bytes"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCheckboxBoxPressSwellAndReleaseSettle(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tok := app.Tokens()
	state := ui.CheckOff
	pressed := false
	var lastSwell float32
	var moving bool

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Box(c).Fill().Background(tok.Surface.Canvas).Center().Children(func() {
			owner := ui.Row(c.Key("host")).Size(28, 36).Center()
			owner.Children(func() {
				CheckboxBox(c, owner, CheckboxBoxOptions{
					Size:               18,
					Radius:             tok.Radius.Small,
					State:              state,
					Pressed:            pressed,
					UncheckedFill:      tok.Surface.Inset,
					UncheckedBorder:    tok.Border.Control,
					HoverBorder:        tok.Border.Strong,
					CheckedFill:        tok.Action.Primary,
					MarkInk:            tok.Action.OnPrimary,
					PressGlow:          tok.Action.Primary,
					UncheckedPressGlow: tok.Border.Strong,
				})
				st := ui.Local(owner, pressSwellKey{}, func() pressSwellState { return pressSwellState{} })
				lastSwell = st.lastSwell
				moving = st.popRising || lastSwell != 0
			})
		})
	}, 80, 80)

	restImg := bytes.Clone(tt.Image().Pix)
	if lastSwell != 0 || moving {
		t.Fatalf("initial mount should rest cleanly: swell=%v moving=%v", lastSwell, moving)
	}

	// Press should swell outward visibly beyond rest.
	pressed = true
	tt.Frame()
	tt.Advance(90 * time.Millisecond)
	if lastSwell <= 0.6 {
		t.Fatalf("pressed swell at 90ms = %v, want > 0.6", lastSwell)
	}
	pressedImg := bytes.Clone(tt.Image().Pix)
	if bytes.Equal(restImg, pressedImg) {
		t.Fatal("pressed swell produced no visible pixel expansion")
	}

	// Release should return smoothly to rest.
	pressed = false
	tt.Frame()
	tt.Advance(600 * time.Millisecond)
	if lastSwell != 0 {
		t.Fatalf("swell after release settle = %v, want 0", lastSwell)
	}
	if !bytes.Equal(restImg, tt.Image().Pix) {
		t.Fatal("settled box pixels differ from initial rest state")
	}
}

func TestCheckboxBoxQuickStateChangeTriggersPopAndReversibleStroke(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tok := app.Tokens()
	state := ui.CheckOff
	var maxSwell float32
	var lastSwell float32

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Box(c).Fill().Background(tok.Surface.Canvas).Center().Children(func() {
			owner := ui.Row(c.Key("host")).Size(28, 36).Center()
			owner.Children(func() {
				CheckboxBox(c, owner, CheckboxBoxOptions{
					Size:            18,
					Radius:          tok.Radius.Small,
					State:           state,
					UncheckedFill:   tok.Surface.Inset,
					UncheckedBorder: tok.Border.Control,
					CheckedFill:     tok.Action.Primary,
					MarkInk:         tok.Action.OnPrimary,
				})
				st := ui.Local(owner, pressSwellKey{}, func() pressSwellState { return pressSwellState{} })
				lastSwell = st.lastSwell
				if lastSwell > maxSwell {
					maxSwell = lastSwell
				}
			})
		})
	}, 80, 80)

	offImg := bytes.Clone(tt.Image().Pix)

	// Toggle Off -> On without pointer hold (simulates keyboard Space / fast click).
	state = ui.CheckOn
	tt.Frame()
	tt.Advance(70 * time.Millisecond)
	midInImg := bytes.Clone(tt.Image().Pix)
	if maxSwell <= 0.45 {
		t.Fatalf("quick state change pop maxSwell = %v, want > 0.45", maxSwell)
	}
	tt.Advance(600 * time.Millisecond)
	onImg := bytes.Clone(tt.Image().Pix)
	if lastSwell != 0 {
		t.Fatalf("swell after pop settle = %v, want 0", lastSwell)
	}
	if bytes.Equal(midInImg, offImg) || bytes.Equal(midInImg, onImg) {
		t.Fatal("mid check-in frame should show intermediate stroke/fill motion")
	}

	// Toggle On -> Off should retract smoothly through an intermediate frame.
	state = ui.CheckOff
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	midOutImg := bytes.Clone(tt.Image().Pix)
	if bytes.Equal(midOutImg, onImg) || bytes.Equal(midOutImg, offImg) {
		t.Fatal("mid check-out frame should show retracting checkmark/fill motion")
	}
	tt.Advance(600 * time.Millisecond)
	if !bytes.Equal(tt.Image().Pix, offImg) {
		t.Fatal("settled unchecked pixels did not match initial off state")
	}
}

func TestCheckboxBoxReduceMotionAndOLEDSnap(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := app.Tokens()
	state := ui.CheckOff
	pressed := false

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		motion.Adopt(c, motion.Policy{ReduceMotion: true})
		ui.Box(c).Fill().Background(tok.Surface.Canvas).Center().Children(func() {
			owner := ui.Row(c.Key("host")).Size(28, 36).Center()
			owner.Children(func() {
				CheckboxBox(c, owner, CheckboxBoxOptions{
					Size:            18,
					Radius:          tok.Radius.Small,
					State:           state,
					Pressed:         pressed,
					UncheckedFill:   tok.Surface.Inset,
					UncheckedBorder: tok.Border.Control,
					CheckedFill:     tok.Text.Primary,
					MarkInk:         tok.Surface.Canvas,
				})
			})
		})
	}, 80, 80)

	pressed = true
	state = ui.CheckOn
	tt.Frame()

	// Under ReduceMotion, box snaps immediately to settled size and fill without expansion.
	img := tt.Image()
	wantWhite := color.RGBA{R: tok.Text.Primary.R, G: tok.Text.Primary.G, B: tok.Text.Primary.B, A: 255}
	wantBlack := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}
	// Box is centered at (40,40), spanning [31..49, 31..49].
	if got := img.RGBAAt(34, 34); got != wantWhite {
		t.Fatalf("reduced-motion checked fill pixel = %v, want %v", got, wantWhite)
	}
	// One DIP outside the resting 18x18 box must remain pure canvas black (no press swell / glow).
	if got := img.RGBAAt(29, 40); got != wantBlack {
		t.Fatalf("reduced-motion outside pixel = %v, want pure black %v", got, wantBlack)
	}
}
