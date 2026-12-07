package scrollprogress_test

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/scrollprogress"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBarZeroAndNonScrollableSilentInvisible(t *testing.T) {
	// Baseline empty canvas with no Bar.
	baseline := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Box(c).Fill().Background(theme.TokensFor(c.Theme()).Surface.Canvas)
	}, 200, 80)
	emptyPix := bytes.Clone(baseline.Image().Pix)

	cases := []struct {
		name string
		opts scrollprogress.BarOptions
	}{
		{name: "zero-value", opts: scrollprogress.BarOptions{}},
		{name: "explicit-zero", opts: scrollprogress.BarOptions{Progress: 0}},
		{name: "explicit-negative", opts: scrollprogress.BarOptions{Progress: -0.5}},
		{name: "explicit-nan", opts: scrollprogress.BarOptions{Progress: float32(math.NaN())}},
		{name: "explicit-inf", opts: scrollprogress.BarOptions{Progress: float32(math.Inf(1))}},
		{name: "scroll-maxy-zero", opts: scrollprogress.BarOptions{Scroll: &ui.ScrollState{Y: 40, MaxY: 0}}},
		{name: "scroll-maxy-neg", opts: scrollprogress.BarOptions{Scroll: &ui.ScrollState{Y: 40, MaxY: -10}}},
		{name: "scroll-y-zero", opts: scrollprogress.BarOptions{Scroll: &ui.ScrollState{Y: 0, MaxY: 400}}},
		{name: "scroll-y-nan", opts: scrollprogress.BarOptions{Scroll: &ui.ScrollState{Y: float32(math.NaN()), MaxY: 400}}},
		{name: "scroll-maxy-inf", opts: scrollprogress.BarOptions{Scroll: &ui.ScrollState{Y: 40, MaxY: float32(math.Inf(1))}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Box(c).Fill().Background(theme.TokensFor(c.Theme()).Surface.Canvas).Children(func() {
					scrollprogress.Bar(c, tc.opts)
				})
			}, 200, 80)
			if !bytes.Equal(emptyPix, tt.Image().Pix) {
				t.Fatalf("%s: Bar painted visible pixels at 0%% / non-scrollable", tc.name)
			}
			if tt.FramePending() {
				t.Fatalf("%s: Bar scheduled idle frame at 0%% / non-scrollable", tc.name)
			}
		})
	}
}

func TestBarPositionsThicknessClampingAndRTL(t *testing.T) {
	// Top vs Bottom attachment and thickness clamping.
	for _, tc := range []struct {
		name      string
		pos       scrollprogress.Position
		thickness float32
		wantH     float32
		wantY     float32
	}{
		{"top-default", scrollprogress.Top, 0, scrollprogress.DefaultBarThickness, 0},
		{"top-nan", scrollprogress.Top, float32(math.NaN()), scrollprogress.DefaultBarThickness, 0},
		{"top-inf", scrollprogress.Top, float32(math.Inf(1)), scrollprogress.DefaultBarThickness, 0},
		{"top-min-clamp", scrollprogress.Top, 0.2, 1, 0},
		{"top-max-clamp", scrollprogress.Top, 20, 8, 0},
		{"bottom-default", scrollprogress.Bottom, 0, scrollprogress.DefaultBarThickness, 80 - scrollprogress.DefaultBarThickness},
		{"bottom-custom", scrollprogress.Bottom, 4, 4, 76},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Box(c).Fill().Background(theme.TokensFor(c.Theme()).Surface.Canvas).Children(func() {
					scrollprogress.Bar(c, scrollprogress.BarOptions{
						Progress:  0.5,
						Position:  tc.pos,
						Thickness: tc.thickness,
						Label:     "Reading bar",
						NoSpring:  true,
					})
				})
			}, 200, 80)
			node, ok := tt.AccessByRole(ui.RoleProgress, "Reading bar")
			if !ok {
				t.Fatal("missing RoleProgress node for Bar")
			}
			if node.Bounds.H != tc.wantH || node.Bounds.Y != tc.wantY || node.Bounds.W != 200 {
				t.Fatalf("bounds=%+v want Y=%v W=200 H=%v", node.Bounds, tc.wantY, tc.wantH)
			}
			if node.Min != 0 || node.Max != 1 || math.Abs(node.Now-0.5) > 0.01 || node.Value != "50%" {
				t.Fatalf("unexpected progress access: min=%v max=%v now=%v value=%q", node.Min, node.Max, node.Now, node.Value)
			}

			// Verify pixels are painted on the left half at wantY and unpainted on the right half.
			tok := theme.TokensFor(theme.Theme(true))
			wantInk := color.RGBA{R: tok.Text.Primary.R, G: tok.Text.Primary.G, B: tok.Text.Primary.B, A: 255}
			wantBg := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}
			py := int(tc.wantY)
			if got := tt.Image().RGBAAt(40, py); got != wantInk {
				t.Errorf("left half pixel at (40,%d) = %v, want %v", py, got, wantInk)
			}
			if got := tt.Image().RGBAAt(160, py); got != wantBg {
				t.Errorf("right half pixel at (160,%d) = %v, want bg %v", py, got, wantBg)
			}
		})
	}

	// RTL fills from the right edge leftward.
	ttRTL := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Box(c).Fill().Background(theme.TokensFor(c.Theme()).Surface.Canvas).Children(func() {
			scrollprogress.Bar(c, scrollprogress.BarOptions{
				Progress: 0.5,
				NoSpring: true,
			})
		})
	}, 200, 80)
	ttRTL.SetDirection(ui.RightToLeft)
	tok := theme.TokensFor(theme.Theme(true))
	wantInk := color.RGBA{R: tok.Text.Primary.R, G: tok.Text.Primary.G, B: tok.Text.Primary.B, A: 255}
	wantBg := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}
	if got := ttRTL.Image().RGBAAt(160, 0); got != wantInk {
		t.Errorf("RTL right half pixel = %v, want ink %v", got, wantInk)
	}
	if got := ttRTL.Image().RGBAAt(40, 0); got != wantBg {
		t.Errorf("RTL left half pixel = %v, want bg %v", got, wantBg)
	}
}

func TestBarAndRingBoundToLiveScrollContainer(t *testing.T) {
	for _, placement := range []string{"after-scroll", "before-scroll", "inside-scroll"} {
		t.Run(placement, func(t *testing.T) {
			var scroll ui.ScrollState
			contentHeight := float32(600)
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				tok := theme.TokensFor(c.Theme())
				ui.Box(c).Size(240, 200).Clip().Background(tok.Surface.Canvas).Children(func() {
					if placement == "before-scroll" {
						scrollprogress.Bar(c, scrollprogress.BarOptions{Scroll: &scroll, Label: "Doc bar", NoSpring: true})
					}
					ui.Scroll(c).Fill().TrackScroll(&scroll).Children(func() {
						ui.Box(c).FillWidth().Height(contentHeight).Shrink(0)
						if placement == "inside-scroll" {
							scrollprogress.Bar(c, scrollprogress.BarOptions{Scroll: &scroll, Label: "Doc bar", NoSpring: true})
						}
					})
					if placement == "after-scroll" {
						scrollprogress.Bar(c, scrollprogress.BarOptions{Scroll: &scroll, Label: "Doc bar", NoSpring: true})
					}
					scrollprogress.Ring(c, scrollprogress.RingOptions{
						Scroll:   &scroll,
						Label:    "Doc ring",
						NoSpring: true,
					}).Absolute().Top(12).Right(12)
				})
			}, 240, 200)

			if scroll.MaxY != 400 {
				t.Fatalf("expected scroll.MaxY=400, got %v", scroll.MaxY)
			}
			tok := theme.TokensFor(theme.Theme(true))
			ink := color.RGBA{R: tok.Text.Primary.R, G: tok.Text.Primary.G, B: tok.Text.Primary.B, A: 255}
			bg := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}

			// At Y=0, Bar is completely invisible.
			if got := tt.Image().RGBAAt(20, 0); got != bg {
				t.Fatalf("Bar visible at Y=0: pixel=%v want bg=%v", got, bg)
			}

			// Scroll to 50% (Y = 200 / 400).
			scroll.Y = 200
			tt.Frame()
			if got := tt.Image().RGBAAt(60, 0); got != ink {
				t.Fatalf("Bar left half unpainted at 50%%: pixel=%v want ink=%v", got, ink)
			}
			if got := tt.Image().RGBAAt(180, 0); got != bg {
				t.Fatalf("Bar right half painted at 50%%: pixel=%v want bg=%v", got, bg)
			}
			if barNode, ok := tt.AccessByRole(ui.RoleProgress, "Doc bar"); !ok || barNode.Value != "50%" {
				t.Fatalf("Doc bar access mismatch at 50%%: ok=%v node=%+v", ok, barNode)
			}
			if ringNode, ok := tt.AccessByRole(ui.RoleProgress, "Doc ring"); !ok || ringNode.Value != "50%" {
				t.Fatalf("Doc ring access mismatch at 50%%: ok=%v node=%+v", ok, ringNode)
			}

			// Scroll to 100% (Y = 400 / 400).
			scroll.Y = 400
			tt.Frame()
			if got := tt.Image().RGBAAt(220, 0); got != ink {
				t.Fatalf("Bar right end unpainted at 100%%: pixel=%v want ink=%v", got, ink)
			}

			// Content shrinks below viewport (MaxY == 0): Bar disappears immediately with zero frames.
			contentHeight = 120
			tt.Frame()
			if scroll.MaxY != 0 {
				t.Fatalf("expected non-scrollable MaxY=0, got %v", scroll.MaxY)
			}
			if got := tt.Image().RGBAAt(20, 0); got != bg {
				t.Fatalf("Bar remained visible after becoming non-scrollable: pixel=%v want bg=%v", got, bg)
			}
			if tt.FramePending() {
				t.Fatal("non-scrollable transition left pending animation frame")
			}
		})
	}
}

func TestHasProgressOverridesNonNilScroll(t *testing.T) {
	scroll := ui.ScrollState{Y: 300, MaxY: 400} // 75%
	override := float32(0)
	hasProgress := true

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Box(c).Fill().Background(theme.TokensFor(c.Theme()).Surface.Canvas).Children(func() {
			scrollprogress.Bar(c, scrollprogress.BarOptions{
				Scroll:      &scroll,
				Progress:    override,
				HasProgress: hasProgress,
				Label:       "Virtual bar",
				NoSpring:    true,
			})
		})
	}, 200, 60)

	// HasProgress: true with Progress: 0 overrides 75% scroll to exact 0%.
	n, ok := tt.AccessByRole(ui.RoleProgress, "Virtual bar")
	if !ok || n.Now != 0 || n.Value != "0%" {
		t.Fatalf("HasProgress=true Progress=0 did not override scroll: node=%+v", n)
	}
	bg := theme.TokensFor(theme.Theme(true)).Surface.Canvas
	wantBg := color.RGBA{R: bg.R, G: bg.G, B: bg.B, A: 255}
	if got := tt.Image().RGBAAt(10, 0); got != wantBg {
		t.Fatalf("Bar painted despite HasProgress=true Progress=0: got=%v want=%v", got, wantBg)
	}

	// Updating Progress to 0.4 renders 40%.
	override = 0.4
	tt.Frame()
	if n, ok := tt.AccessByRole(ui.RoleProgress, "Virtual bar"); !ok || n.Value != "40%" {
		t.Fatalf("HasProgress=true Progress=0.4 mismatch: node=%+v", n)
	}

	// Clearing HasProgress reverts to reading Scroll (75%).
	hasProgress = false
	tt.Frame()
	if n, ok := tt.AccessByRole(ui.RoleProgress, "Virtual bar"); !ok || n.Value != "75%" {
		t.Fatalf("HasProgress=false did not revert to Scroll: node=%+v", n)
	}
}

func TestRingPassivePassThroughAndInteractiveButton(t *testing.T) {
	// 1. Passive Ring (OnClick == nil): non-focusable, passes clicks through to button underneath.
	underClicks := 0
	ttPassive := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Box(c).Size(80, 80).Children(func() {
			ui.Button(c, "Underneath").Fill().OnClick(func() { underClicks++ })
			scrollprogress.Ring(c, scrollprogress.RingOptions{
				Progress: 0.65,
				Label:    "Passive ring",
				NoSpring: true,
			}).Absolute().Top(25).Left(25)
		})
	}, 80, 80)

	node, ok := ttPassive.AccessByRole(ui.RoleProgress, "Passive ring")
	if !ok || node.Bounds.W != scrollprogress.DefaultRingSize || node.Bounds.H != scrollprogress.DefaultRingSize {
		t.Fatalf("passive ring bounds/role mismatch: ok=%v node=%+v", ok, node)
	}
	if node.Value != "65%" {
		t.Fatalf("passive ring value = %q, want 65%%", node.Value)
	}
	// Clicking dead center of the passive ring hits the button underneath.
	cx, cy := node.Bounds.X+node.Bounds.W/2, node.Bounds.Y+node.Bounds.H/2
	ttPassive.ClickAt(cx, cy)
	if underClicks != 1 {
		t.Fatalf("passive ring intercepted pointer click: underClicks=%d, want 1", underClicks)
	}
	// Tab stops on Underneath, never on Passive ring.
	ttPassive.Key(0, ui.KeyTab)
	if ttPassive.Focused("Passive ring") {
		t.Fatal("passive ring took keyboard focus")
	}

	// 2. Interactive Ring (OnClick != nil): native button, focusable, click & keyboard Enter/Space,
	//    disabled blocks clicks, and switching OnClick back to nil drops button role/focus.
	clicks := 0
	disabled := false
	interactive := true
	ttBtn := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		var onClick func()
		if interactive {
			onClick = func() { clicks++ }
		}
		ui.Box(c).Size(100, 100).Center().Children(func() {
			scrollprogress.Ring(c, scrollprogress.RingOptions{
				Progress: 0.72,
				Label:    "Back to top",
				Tooltip:  "Scroll back to top",
				OnClick:  onClick,
				Disabled: disabled,
				NoSpring: true,
			})
		})
	}, 100, 100)

	btnNode, ok := ttBtn.AccessByRole(ui.RoleButton, "Back to top")
	if !ok || btnNode.Value != "72%" {
		t.Fatalf("interactive ring role/value mismatch: ok=%v node=%+v", ok, btnNode)
	}
	// Pointer click activates OnClick.
	if err := ttBtn.Click("Back to top"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Fatalf("pointer click did not fire OnClick: clicks=%d", clicks)
	}
	// Keyboard Tab focuses and Enter / Space activate OnClick.
	ttBtn.Key(0, ui.KeyTab)
	if !ttBtn.Focused("Back to top") {
		t.Fatal("interactive ring did not receive Tab focus")
	}
	ttBtn.Key(0, ui.KeyEnter)
	ttBtn.Key(0, ui.KeySpace)
	if clicks != 3 {
		t.Fatalf("keyboard activation did not fire OnClick: clicks=%d, want 3", clicks)
	}

	// Disabled interactive ring ignores clicks.
	disabled = true
	ttBtn.Frame()
	bx, by := btnNode.Bounds.X+btnNode.Bounds.W/2, btnNode.Bounds.Y+btnNode.Bounds.H/2
	ttBtn.ClickAt(bx, by)
	if clicks != 3 {
		t.Fatalf("disabled interactive ring fired OnClick: clicks=%d", clicks)
	}

	// Switching OnClick back to nil returns to passive RoleProgress without focus.
	disabled = false
	interactive = false
	ttBtn.Frame()
	if _, ok := ttBtn.AccessByRole(ui.RoleButton, "Back to top"); ok {
		t.Fatal("ring kept RoleButton after OnClick became nil")
	}
	if _, ok := ttBtn.AccessByRole(ui.RoleProgress, "Back to top"); !ok {
		t.Fatal("ring did not revert to RoleProgress after OnClick became nil")
	}
	if ttBtn.Focused("Back to top") {
		t.Fatal("ring kept focus after OnClick became nil")
	}
}

func TestRingSizeClampingAndClockwiseGeometry(t *testing.T) {
	if scrollprogress.DefaultRingSize != 22 || scrollprogress.DefaultRingStroke != 1.75 {
		t.Fatalf("unexpected ring defaults: size=%v stroke=%v", scrollprogress.DefaultRingSize, scrollprogress.DefaultRingStroke)
	}
	// Size & StrokeWidth sanitization.
	for _, tc := range []struct {
		size   float32
		stroke float32
		want   float32
	}{
		{0, 0, scrollprogress.DefaultRingSize},
		{-5, -1, scrollprogress.DefaultRingSize},
		{float32(math.NaN()), float32(math.Inf(1)), scrollprogress.DefaultRingSize},
		{10, 0, 14},
		{18, 1.5, 18},
		{22, 1.75, 22},
		{28, 2, 28},
		{96, 30, 64},
	} {
		tt := ui.NewTester(func(c *ui.Context) {
			scrollprogress.Ring(c, scrollprogress.RingOptions{
				Progress:    0.5,
				Size:        tc.size,
				StrokeWidth: tc.stroke,
				Label:       "Ring",
				NoSpring:    true,
			})
		}, 100, 100)
		n, ok := tt.AccessByRole(ui.RoleProgress, "Ring")
		if !ok || n.Bounds.W != tc.want || n.Bounds.H != tc.want {
			t.Fatalf("size=%v stroke=%v: bounds=%+v want %v", tc.size, tc.stroke, n.Bounds, tc.want)
		}
	}

	// Clockwise arc sweep from 12 o'clock: at 25% only the upper-right quadrant
	// has primary ink (3 o'clock lit, 9 o'clock still track); at 75% both 3 and 6
	// o'clock are lit; at 100% full ring including 9 o'clock is lit.
	progress := float32(0)
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		tok := theme.TokensFor(c.Theme())
		ui.Box(c).Fill().Center().Background(tok.Surface.Canvas).Children(func() {
			scrollprogress.Ring(c, scrollprogress.RingOptions{
				Progress:    progress,
				Size:        40,
				StrokeWidth: 4,
				Label:       "Sweep",
				NoSpring:    true,
			})
		})
	}, 80, 80)

	n, _ := tt.AccessByRole(ui.RoleProgress, "Sweep")
	cx, cy := n.Bounds.X+n.Bounds.W/2, n.Bounds.Y+n.Bounds.H/2
	r := n.Bounds.W/2 - 2
	px3 := [2]int{int(math.Round(float64(cx + r))), int(math.Round(float64(cy)))}
	px6 := [2]int{int(math.Round(float64(cx))), int(math.Round(float64(cy + r)))}
	px9 := [2]int{int(math.Round(float64(cx - r))), int(math.Round(float64(cy)))}

	tok := theme.TokensFor(theme.Theme(true))
	wantInk := color.RGBA{R: tok.Text.Primary.R, G: tok.Text.Primary.G, B: tok.Text.Primary.B, A: 255}
	emptyTrackPix := bytes.Clone(tt.Image().Pix)
	if tt.Image().RGBAAt(px3[0], px3[1]) == wantInk {
		t.Fatal("0% ring lit primary ink at 3 o'clock")
	}

	progress = 0.30
	tt.Frame()
	if got := tt.Image().RGBAAt(px3[0], px3[1]); got != wantInk {
		t.Errorf("30%% ring missing arc at 3 o'clock: got %v want %v", got, wantInk)
	}
	if got := tt.Image().RGBAAt(px9[0], px9[1]); got == wantInk {
		t.Errorf("30%% ring unexpectedly lit 9 o'clock (counter-clockwise?): got %v", got)
	}

	progress = 0.60
	tt.Frame()
	if got := tt.Image().RGBAAt(px6[0], px6[1]); got != wantInk {
		t.Errorf("60%% ring missing arc at 6 o'clock: got %v want %v", got, wantInk)
	}
	if got := tt.Image().RGBAAt(px9[0], px9[1]); got == wantInk {
		t.Errorf("60%% ring unexpectedly lit 9 o'clock: got %v", got)
	}

	progress = 1.0
	tt.Frame()
	if got := tt.Image().RGBAAt(px9[0], px9[1]); got != wantInk {
		t.Errorf("100%% ring missing full stroke at 9 o'clock: got %v want %v", got, wantInk)
	}

	progress = 0
	tt.Frame()
	if !bytes.Equal(emptyTrackPix, tt.Image().Pix) {
		t.Fatal("returning to 0% left stray arc pixels on Ring")
	}
}

func TestSpringSmoothingPaintOnlyAndZeroIdleFrames(t *testing.T) {
	progress := float32(0)
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(true))
		tok := theme.TokensFor(c.Theme())
		ui.Box(c).Fill().Background(tok.Surface.Canvas).Children(func() {
			scrollprogress.Bar(c, scrollprogress.BarOptions{Progress: progress})
			scrollprogress.Ring(c, scrollprogress.RingOptions{Progress: progress}).Absolute().Top(16).Right(16)
		})
	}, 240, 120)

	if tt.FramePending() {
		t.Fatal("initial mount scheduled unnecessary animation frames")
	}

	// Jump target to 0.8: spring starts gliding without rebuilding the view.
	progress = 0.8
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("spring smoothing did not schedule animation frames on scroll change")
	}
	buildsAfterChange := builds
	startPix := bytes.Clone(tt.Image().Pix)

	tt.Advance(70 * time.Millisecond)
	midPix := bytes.Clone(tt.Image().Pix)
	if builds != buildsAfterChange {
		t.Fatalf("spring glide rebuilt view during paint-only animation: builds %d -> %d", buildsAfterChange, builds)
	}
	if bytes.Equal(startPix, midPix) {
		t.Fatal("spring did not advance pixels during glide")
	}
	if !tt.FramePending() {
		t.Fatal("spring stopped prematurely at 70ms")
	}

	// Settle completely within ~600ms and verify 0 idle frames afterwards.
	tt.Advance(600 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("spring did not settle to zero pending frames")
	}
	settledPix := bytes.Clone(tt.Image().Pix)
	settledBuilds := builds

	// Compare with instant settled reference.
	ref := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		tok := theme.TokensFor(c.Theme())
		ui.Box(c).Fill().Background(tok.Surface.Canvas).Children(func() {
			scrollprogress.Bar(c, scrollprogress.BarOptions{Progress: 0.8, NoSpring: true})
			scrollprogress.Ring(c, scrollprogress.RingOptions{Progress: 0.8, NoSpring: true}).Absolute().Top(16).Right(16)
		})
	}, 240, 120)
	if !bytes.Equal(settledPix, ref.Image().Pix) {
		t.Fatal("settled spring pixels differ from exact target pixels")
	}

	tt.Advance(2 * time.Second)
	if tt.FramePending() || builds != settledBuilds || !bytes.Equal(settledPix, tt.Image().Pix) {
		t.Fatalf("settled indicator stayed active while idle: pending=%v builds=%d->%d", tt.FramePending(), settledBuilds, builds)
	}
}

func TestMotionSuppressionConditions(t *testing.T) {
	// 1. NoSpring, ReduceMotion option, system ReduceMotion, and c.Instant() snap immediately.
	for _, mode := range []string{"no-spring", "option-reduce", "system-reduce", "instant-frame"} {
		t.Run(mode, func(t *testing.T) {
			progress := float32(0.1)
			instant := false
			tt := ui.NewTesterWith(func(c *ui.Context) {
				if instant {
					c.DisableAnimations()
				}
				scrollprogress.Bar(c, scrollprogress.BarOptions{
					Progress:     progress,
					NoSpring:     mode == "no-spring",
					ReduceMotion: mode == "option-reduce",
				})
				scrollprogress.Ring(c, scrollprogress.RingOptions{
					Progress:     progress,
					NoSpring:     mode == "no-spring",
					ReduceMotion: mode == "option-reduce",
				}).Absolute().Top(16).Right(16)
			}, 200, 100, ui.TesterOptions{
				Preferences: ui.Preferences{ReduceMotion: mode == "system-reduce"},
			})
			progress = 0.9
			instant = mode == "instant-frame"
			tt.Frame()
			if tt.FramePending() {
				t.Fatalf("%s scheduled frames instead of snapping immediately", mode)
			}
		})
	}

	// 2. Window inactive snaps in-flight spring to target with zero frames.
	t.Run("window-inactive", func(t *testing.T) {
		progress := float32(0.1)
		tt := ui.NewTester(func(c *ui.Context) {
			scrollprogress.Bar(c, scrollprogress.BarOptions{Progress: progress})
			scrollprogress.Ring(c, scrollprogress.RingOptions{Progress: progress}).Absolute().Top(16).Right(16)
		}, 200, 100)
		progress = 0.9
		tt.Frame()
		tt.Advance(40 * time.Millisecond)
		if !tt.FramePending() {
			t.Fatal("expected active spring mid-flight")
		}
		tt.SetWindowActive(false)
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("inactive window kept scheduling spring frames")
		}
		snap := bytes.Clone(tt.Image().Pix)
		tt.Advance(time.Second)
		if tt.FramePending() || !bytes.Equal(snap, tt.Image().Pix) {
			t.Fatal("inactive window mutated pixels or scheduled frames")
		}
		tt.SetWindowActive(true)
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("restoring active window replayed already-snapped spring")
		}
	})

	// 3. Disabled ancestor (early and late) snaps immediately with zero frames.
	for _, late := range []bool{false, true} {
		t.Run(fmt.Sprintf("disabled-ancestor-late=%t", late), func(t *testing.T) {
			progress := float32(0.2)
			disabled := false
			tt := ui.NewTester(func(c *ui.Context) {
				col := ui.Box(c).Fill()
				if !late {
					col.Disabled(disabled)
				}
				col.Children(func() {
					scrollprogress.Bar(c, scrollprogress.BarOptions{Progress: progress})
					scrollprogress.Ring(c, scrollprogress.RingOptions{Progress: progress}).Absolute().Top(16).Right(16)
				})
				if late {
					col.Disabled(disabled)
				}
			}, 200, 100)
			progress = 0.85
			tt.Frame()
			tt.Advance(35 * time.Millisecond)
			if !tt.FramePending() {
				t.Fatal("expected active spring before disabling")
			}
			disabled = true
			tt.Frame()
			if tt.FramePending() {
				t.Fatalf("late=%t: disabled ancestor kept scheduling frames", late)
			}
			progress = 0.4
			tt.Frame()
			if tt.FramePending() {
				t.Fatalf("late=%t: progress update while disabled scheduled frames", late)
			}
		})
	}

	// 4. Hidden route (Hidden(true) ancestor) schedules zero frames and snaps on reveal.
	t.Run("hidden-route", func(t *testing.T) {
		hidden := false
		progress := float32(0.1)
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Fill().Hidden(hidden).Children(func() {
				scrollprogress.Bar(c, scrollprogress.BarOptions{Progress: progress})
				scrollprogress.Ring(c, scrollprogress.RingOptions{Progress: progress}).Absolute().Top(16).Right(16)
			})
		}, 200, 100)

		hidden = true
		progress = 0.8
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("hidden route scheduled spring frames")
		}
		tt.Advance(200 * time.Millisecond)
		hidden = false
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("revealing route replayed stale motion from hidden state")
		}
	})

	// 5. Offscreen indicator inside scrolled container schedules zero frames.
	t.Run("offscreen", func(t *testing.T) {
		progress := float32(0.1)
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Scroll(c).Size(120, 60).Children(func() {
				ui.Box(c).Height(300).Shrink(0)
				scrollprogress.Ring(c, scrollprogress.RingOptions{Progress: progress})
			})
		}, 120, 60)
		progress = 0.9
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("offscreen Ring scheduled animation frames")
		}
	})

	// 6. Swapping *ui.ScrollState snaps cleanly instead of springing across documents.
	t.Run("scroll-source-swap", func(t *testing.T) {
		docA := ui.ScrollState{Y: 360, MaxY: 400} // 90%
		docB := ui.ScrollState{Y: 40, MaxY: 400}  // 10%
		active := &docA
		tt := ui.NewTester(func(c *ui.Context) {
			scrollprogress.Bar(c, scrollprogress.BarOptions{Scroll: active})
			scrollprogress.Ring(c, scrollprogress.RingOptions{Scroll: active}).Absolute().Top(16).Right(16)
		}, 200, 100)
		active = &docB
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("swapping ScrollState source animated across unrelated documents")
		}
	})

	// 7. Unmounting mid-flight stops frame scheduling immediately.
	t.Run("unmount-stops-frames", func(t *testing.T) {
		show := true
		progress := float32(0.1)
		tt := ui.NewTester(func(c *ui.Context) {
			if show {
				scrollprogress.Bar(c, scrollprogress.BarOptions{Progress: progress})
				scrollprogress.Ring(c, scrollprogress.RingOptions{Progress: progress}).Absolute().Top(16).Right(16)
			}
		}, 200, 100)
		progress = 0.9
		tt.Frame()
		tt.Advance(30 * time.Millisecond)
		if !tt.FramePending() {
			t.Fatal("expected in-flight spring before unmount")
		}
		show = false
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("unmounted indicators kept requesting frames")
		}
	})
}

func TestMonochromeContrastAcrossAppearances(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/hc=%t", mode, hc), func(t *testing.T) {
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: hc})
				tok := app.Tokens()
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(app.Theme)
					ui.Box(c).Fill().Background(tok.Surface.Canvas).Children(func() {
						scrollprogress.Bar(c, scrollprogress.BarOptions{
							Progress:  1,
							Thickness: 3,
							NoSpring:  true,
						})
						scrollprogress.Ring(c, scrollprogress.RingOptions{
							Progress:    0.5,
							Size:        40,
							StrokeWidth: 4,
							Label:       "Contrast ring",
							NoSpring:    true,
						}).Absolute().Top(20).Left(20)
					})
				}, 120, 80)

				wantInk := color.RGBA{R: tok.Text.Primary.R, G: tok.Text.Primary.G, B: tok.Text.Primary.B, A: 255}
				barPx := tt.Image().RGBAAt(60, 1)
				if barPx != wantInk {
					t.Errorf("Bar ink = %v, want tok.Text.Primary %v", barPx, wantInk)
				}
				if cr := theme.ContrastRatio(ui.RGB(barPx.R, barPx.G, barPx.B), tok.Surface.Canvas); cr < theme.ContrastNormalText {
					t.Errorf("Bar contrast on Canvas = %.2f:1, want >= %.1f:1", cr, theme.ContrastNormalText)
				}

				n, ok := tt.AccessByRole(ui.RoleProgress, "Contrast ring")
				if !ok {
					t.Fatal("missing Contrast ring")
				}
				cx, cy := n.Bounds.X+n.Bounds.W/2, n.Bounds.Y+n.Bounds.H/2
				r := n.Bounds.W/2 - 2
				arcPx := tt.Image().RGBAAt(int(math.Round(float64(cx+r))), int(math.Round(float64(cy))))
				if arcPx != wantInk {
					t.Errorf("Ring arc ink = %v, want tok.Text.Primary %v", arcPx, wantInk)
				}
				trackPx := tt.Image().RGBAAt(int(math.Round(float64(cx-r))), int(math.Round(float64(cy))))
				bgPx := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}
				if trackPx == bgPx || trackPx == wantInk {
					t.Errorf("Ring track pixel %v blended into bg %v or ink %v", trackPx, bgPx, wantInk)
				}
			})
		}
	}
}

func TestCustomColorOverrides(t *testing.T) {
	customInk := ui.RGB(210, 84, 52)
	customTrack := ui.RGB(64, 72, 96)
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Box(c).Fill().Background(theme.TokensFor(c.Theme()).Surface.Canvas).Children(func() {
			scrollprogress.Bar(c, scrollprogress.BarOptions{
				Progress:  1,
				Thickness: 4,
				Color:     customInk,
				NoSpring:  true,
			})
			scrollprogress.Ring(c, scrollprogress.RingOptions{
				Progress:    0.5,
				Size:        40,
				StrokeWidth: 4,
				Color:       customInk,
				TrackColor:  customTrack,
				Label:       "Custom",
				NoSpring:    true,
			}).Absolute().Top(20).Left(20)
		})
	}, 120, 80)

	wantInk := color.RGBA{R: customInk.R, G: customInk.G, B: customInk.B, A: 255}
	wantTrack := color.RGBA{R: customTrack.R, G: customTrack.G, B: customTrack.B, A: 255}
	if got := tt.Image().RGBAAt(60, 2); got != wantInk {
		t.Errorf("Bar custom color = %v, want %v", got, wantInk)
	}
	n, _ := tt.AccessByRole(ui.RoleProgress, "Custom")
	cx, cy := n.Bounds.X+n.Bounds.W/2, n.Bounds.Y+n.Bounds.H/2
	r := n.Bounds.W/2 - 2
	if got := tt.Image().RGBAAt(int(math.Round(float64(cx+r))), int(math.Round(float64(cy)))); got != wantInk {
		t.Errorf("Ring custom arc color = %v, want %v", got, wantInk)
	}
	if got := tt.Image().RGBAAt(int(math.Round(float64(cx-r))), int(math.Round(float64(cy)))); got != wantTrack {
		t.Errorf("Ring custom track color = %v, want %v", got, wantTrack)
	}
}

func TestWheelScrollAndInteractiveBackToTop(t *testing.T) {
	var scroll ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		tok := theme.TokensFor(c.Theme())
		ui.Box(c).Size(280, 220).Clip().Radius(theme.TokensFor(nil).Radius.Card).Background(tok.Surface.Canvas).Children(func() {
			ui.Scroll(c.Key("article")).Fill().TrackScroll(&scroll).Children(func() {
				ui.Box(c).FillWidth().Height(820).Shrink(0)
			})
			scrollprogress.Bar(c.Key("bar"), scrollprogress.BarOptions{
				Scroll: &scroll,
				Label:  "Article bar",
			})
			scrollprogress.Ring(c.Key("ring"), scrollprogress.RingOptions{
				Scroll:  &scroll,
				Label:   "Back to top",
				OnClick: func() { scroll.ScrollTo(0, 0, ui.Smooth) },
			}).Absolute().Top(12).Right(12)
		})
	}, 280, 220)

	// Scroll down via real pointer wheel over the reading viewport.
	tt.Scroll(120, 110, 0, 240)
	tt.Advance(600 * time.Millisecond)
	if scroll.Y <= 0 {
		t.Fatalf("wheel scroll did not move ScrollState: Y=%v MaxY=%v", scroll.Y, scroll.MaxY)
	}
	if tt.FramePending() {
		t.Fatal("wheel scroll did not settle to zero pending frames")
	}
	barNode, ok := tt.AccessByRole(ui.RoleProgress, "Article bar")
	if !ok || barNode.Now <= 0 {
		t.Fatalf("Article bar did not track wheel scroll: ok=%v node=%+v", ok, barNode)
	}

	// Click the interactive Ring to smoothly scroll back to top.
	if err := tt.Click("Back to top"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(2000 * time.Millisecond)
	if scroll.Y != 0 {
		t.Fatalf("clicking Ring did not scroll back to top: Y=%v", scroll.Y)
	}
	if tt.FramePending() {
		t.Fatal("back-to-top glide did not settle to zero pending frames")
	}
	tok := theme.TokensFor(theme.Theme(true))
	wantBg := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}
	if got := tt.Image().RGBAAt(40, 0); got != wantBg {
		t.Fatalf("Bar remained visible after returning to top: got=%v want bg=%v", got, wantBg)
	}
}

func TestBarVerticalEdgesRightAndLeft(t *testing.T) {
	for _, tc := range []struct {
		name      string
		pos       scrollprogress.Position
		thickness float32
		wantX     float32
		wantW     float32
		sampleX   int
	}{
		{"right-default", scrollprogress.Right, 0, 200 - scrollprogress.DefaultBarThickness, scrollprogress.DefaultBarThickness, 199},
		{"right-custom", scrollprogress.Right, 4, 196, 4, 197},
		{"left-default", scrollprogress.Left, 0, 0, scrollprogress.DefaultBarThickness, 0},
		{"left-custom", scrollprogress.Left, 4, 0, 4, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			progress := float32(0)
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Box(c).Fill().Background(theme.TokensFor(c.Theme()).Surface.Canvas).Children(func() {
					scrollprogress.Bar(c, scrollprogress.BarOptions{
						Progress:  progress,
						Position:  tc.pos,
						Thickness: tc.thickness,
						Label:     "Vertical bar",
						NoSpring:  true,
					})
				})
			}, 200, 120)

			tok := theme.TokensFor(theme.Theme(true))
			wantInk := color.RGBA{R: tok.Text.Primary.R, G: tok.Text.Primary.G, B: tok.Text.Primary.B, A: 255}
			wantBg := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}

			node, ok := tt.AccessByRole(ui.RoleProgress, "Vertical bar")
			if !ok {
				t.Fatal("missing RoleProgress node for vertical Bar")
			}
			if node.Bounds.X != tc.wantX || node.Bounds.Y != 0 || node.Bounds.W != tc.wantW || node.Bounds.H != 120 {
				t.Fatalf("bounds=%+v want X=%v Y=0 W=%v H=120", node.Bounds, tc.wantX, tc.wantW)
			}
			// 0% stays silent and invisible.
			if got := tt.Image().RGBAAt(tc.sampleX, 10); got != wantBg {
				t.Fatalf("vertical Bar visible at 0%%: got=%v want bg=%v", got, wantBg)
			}

			// 50% fills top half only.
			progress = 0.5
			tt.Frame()
			if got := tt.Image().RGBAAt(tc.sampleX, 30); got != wantInk {
				t.Errorf("vertical Bar top half at (%d,30) = %v, want ink %v", tc.sampleX, got, wantInk)
			}
			if got := tt.Image().RGBAAt(tc.sampleX, 90); got != wantBg {
				t.Errorf("vertical Bar bottom half at (%d,90) = %v, want bg %v", tc.sampleX, got, wantBg)
			}

			// 100% fills flush to bottom edge.
			progress = 1
			tt.Frame()
			if got := tt.Image().RGBAAt(tc.sampleX, 118); got != wantInk {
				t.Errorf("vertical Bar bottom end at (%d,118) = %v, want ink %v", tc.sampleX, got, wantInk)
			}
		})
	}
}

func TestBarScrubClickDragHoverAndCancellation(t *testing.T) {
	t.Run("vertical-right-click-drag-hover-and-focus", func(t *testing.T) {
		var scroll ui.ScrollState
		builds := 0
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			c.SetTheme(theme.Theme(true))
			tok := theme.TokensFor(c.Theme())
			ui.Column(c).Fill().Children(func() {
				ui.Button(c, "Keep focus").Height(28)
				ui.Box(c).FillWidth().Height(200).Clip().Background(tok.Surface.Canvas).Children(func() {
					ui.Scroll(c.Key("doc")).Fill().TrackScroll(&scroll).ScrollbarAxes(true, false).Children(func() {
						ui.Box(c).FillWidth().Height(600).Shrink(0)
					})
					scrollprogress.Bar(c.Key("scrub-bar"), scrollprogress.BarOptions{
						Scroll:   &scroll,
						Position: scrollprogress.Right,
						Scrub:    true,
						Label:    "Edge scrub",
					})
				})
			})
		}, 240, 240)

		// Frame 1 layout populates MaxY=400; Frame 2 activates the 10 DIP scrub hit strip.
		tt.Frame()
		if scroll.MaxY != 400 {
			t.Fatalf("expected MaxY=400, got %v", scroll.MaxY)
		}
		node, ok := tt.AccessByRole(ui.RoleProgress, "Edge scrub")
		if !ok || node.Bounds.W != 10 || node.Bounds.X != 230 || node.Bounds.Y != 28 || node.Bounds.H != 200 {
			t.Fatalf("unexpected scrub hit bounds: ok=%v bounds=%+v", ok, node.Bounds)
		}

		// Focus the button above and settle its focus transition before measuring hover rebuilds.
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("Keep focus") {
			t.Fatal("failed to focus Keep focus button")
		}
		tt.Advance(400 * time.Millisecond)

		// Hover over the right scrub strip: expands smoothly via paint-only frames without rebuilding the view.
		tok := theme.TokensFor(theme.Theme(true))
		bg := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}
		ink := color.RGBA{R: tok.Text.Primary.R, G: tok.Text.Primary.G, B: tok.Text.Primary.B, A: 255}
		tt.Move(235, 128)
		buildsAfterMove := builds
		tt.Advance(300 * time.Millisecond)
		if builds != buildsAfterMove {
			t.Fatalf("hover animation rebuilt view during paint-only advance: %d -> %d", buildsAfterMove, builds)
		}
		if tt.FramePending() {
			t.Fatal("hover expansion did not settle to zero pending frames")
		}
		// Subtle hover track should be visible inside the 4 DIP expanded edge (x=237).
		if got := tt.Image().RGBAAt(237, 128); got == bg {
			t.Fatalf("hovered scrub track missing at expanded edge (237,128): got bg %v", got)
		}

		// Primary press at midpoint (y = 28 + 100 = 128) jumps straight to ~50% (Y = 200).
		tt.Press(235, 128)
		tt.Frame()
		if math.Abs(float64(scroll.Y-200)) > 2 {
			t.Fatalf("click at 50%% gave scroll.Y=%v, want ~200", scroll.Y)
		}
		if !tt.Focused("Keep focus") {
			t.Fatal("scrub press stole keyboard focus")
		}
		// Active expanded ink reaches x=236..239 in the upper half.
		if got := tt.Image().RGBAAt(237, 60); got != ink {
			t.Errorf("expanded scrub ink missing at (237,60): got=%v want ink=%v", got, ink)
		}

		// Drag sideways outside the 10 DIP strip down to 75% (y = 28 + 150 = 178).
		tt.Move(150, 178)
		tt.Frame()
		if math.Abs(float64(scroll.Y-300)) > 2 {
			t.Fatalf("drag outside strip to 75%% gave scroll.Y=%v, want ~300", scroll.Y)
		}
		// Drag above top clamps to 0, drag below bottom clamps to MaxY (400).
		tt.Move(150, 0)
		tt.Frame()
		if scroll.Y != 0 {
			t.Fatalf("drag above top gave scroll.Y=%v, want 0", scroll.Y)
		}
		tt.Move(150, 260)
		tt.Frame()
		if scroll.Y != 400 {
			t.Fatalf("drag below bottom gave scroll.Y=%v, want 400", scroll.Y)
		}
		tt.Release(150, 260)
		tt.Advance(350 * time.Millisecond)
		if tt.FramePending() {
			t.Fatal("hover collapse after drag release left pending frames")
		}
		// Resting hairline is back to 2 DIP (x=238..239), so x=236 returns to background.
		if got := tt.Image().RGBAAt(236, 128); got != bg {
			t.Errorf("resting hairline remained thickened at x=236: got=%v want bg=%v", got, bg)
		}

		// Grabbing scrub cancels an in-flight smooth ScrollTo glide.
		scroll.ScrollTo(0, 0, ui.Smooth)
		tt.Frame()
		tt.Advance(40 * time.Millisecond)
		tt.Press(235, 128) // 50%
		tt.Frame()
		tt.Release(235, 128)
		tt.Advance(400 * time.Millisecond)
		if math.Abs(float64(scroll.Y-200)) > 4 {
			t.Fatalf("scrub did not override in-flight ScrollTo glide: scroll.Y=%v, want ~200", scroll.Y)
		}
	})

	t.Run("horizontal-ltr-rtl-onseek-and-non-primary-buttons", func(t *testing.T) {
		var sought []float32
		progress := float32(0.2)
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Box(c).Fill().Children(func() {
				scrollprogress.Bar(c, scrollprogress.BarOptions{
					Progress:    progress,
					HasProgress: true,
					Position:    scrollprogress.Top,
					Scrub:       true,
					OnSeek: func(f float32) {
						sought = append(sought, f)
						progress = f
					},
					Label: "Virtual scrub",
				})
			})
		}, 200, 80)

		// Secondary (right) and middle mouse buttons must NOT trigger OnSeek.
		tt.PressButton(1, 50, 4)
		tt.ReleaseButton(1, 50, 4)
		tt.PressButton(2, 100, 4)
		tt.ReleaseButton(2, 100, 4)
		if len(sought) != 0 {
			t.Fatalf("non-primary mouse buttons fired OnSeek: %v", sought)
		}

		// Primary click at x=50/200 => 0.25 in LTR.
		tt.Press(50, 4)
		tt.Release(50, 4)
		if len(sought) != 1 || math.Abs(float64(sought[0]-0.25)) > 0.02 {
			t.Fatalf("LTR OnSeek = %v, want ~0.25", sought)
		}

		// RTL click at x=50/200 => 0.75.
		tt.SetDirection(ui.RightToLeft)
		tt.Press(50, 4)
		tt.Release(50, 4)
		if len(sought) != 2 || math.Abs(float64(sought[1]-0.75)) > 0.02 {
			t.Fatalf("RTL OnSeek = %v, want ~0.75", sought)
		}
	})

	t.Run("passive-non-scrollable-and-cancel-conditions", func(t *testing.T) {
		// Passive bar (Scrub: false) and non-scrollable Scrub bar both pass clicks through.
		for _, scrub := range []bool{false, true} {
			clicks := 0
			scroll := ui.ScrollState{MaxY: 0}
			if !scrub {
				scroll.MaxY = 400
				scroll.Y = 200
			}
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Box(c).Size(120, 80).Children(func() {
					ui.Button(c, "Under edge").Fill().OnClick(func() { clicks++ })
					scrollprogress.Bar(c, scrollprogress.BarOptions{
						Scroll:   &scroll,
						Position: scrollprogress.Right,
						Scrub:    scrub,
					})
				})
			}, 120, 80)
			tt.ClickAt(118, 40)
			if clicks != 1 {
				t.Fatalf("scrub=%t (non-scrollable=%t) intercepted click: clicks=%d", scrub, scroll.MaxY == 0, clicks)
			}
		}

		// Mid-drag disable, inactive window, and ScrollState swap all cancel scrub cleanly.
		docA := ui.ScrollState{Y: 0, MaxY: 400}
		docB := ui.ScrollState{Y: 100, MaxY: 400}
		active := &docA
		disabled := false
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Size(120, 200).Children(func() {
				scrollprogress.Bar(c, scrollprogress.BarOptions{
					Scroll:   active,
					Position: scrollprogress.Right,
					Scrub:    true,
					Disabled: disabled,
				})
			})
		}, 120, 200)

		// Start drag at 50% on docA.
		tt.Press(116, 100)
		tt.Frame()
		if math.Abs(float64(docA.Y-200)) > 2 {
			t.Fatalf("initial drag on docA gave Y=%v, want ~200", docA.Y)
		}
		// Swap to docB while mouse button is still held: must NOT overwrite docB!
		active = &docB
		tt.Move(116, 160)
		tt.Frame()
		if docB.Y != 100 {
			t.Fatalf("source swap mid-drag mutated docB.Y to %v, want 100", docB.Y)
		}
		tt.Release(116, 160)

		// Start fresh drag on docB, then disable mid-drag: record baseline BEFORE disabling,
		// verify disabled move does not mutate Y, and verify re-enabling does not resurrect before release.
		tt.Press(116, 100)
		tt.Frame()
		frozenY := docB.Y
		if math.Abs(float64(frozenY-200)) > 2 {
			t.Fatalf("fresh drag on docB gave Y=%v, want ~200", frozenY)
		}
		disabled = true
		tt.Move(116, 180)
		tt.Frame()
		if docB.Y != frozenY {
			t.Fatalf("disabled mid-drag mutated docB.Y: got=%v want %v", docB.Y, frozenY)
		}
		disabled = false
		tt.Move(116, 20)
		tt.Frame()
		if docB.Y != frozenY {
			t.Fatalf("cut drag resurrected before pointer release: Y=%v want %v", docB.Y, frozenY)
		}
		tt.Release(116, 20)
	})

	t.Run("late-ancestor-disabled-and-hidden-cut-drag", func(t *testing.T) {
		for _, mode := range []string{"late-disabled", "late-hidden"} {
			t.Run(mode, func(t *testing.T) {
				scroll := ui.ScrollState{Y: 0, MaxY: 400}
				lateDisabled := false
				lateHidden := false
				seeks := 0
				tt := ui.NewTester(func(c *ui.Context) {
					parent := ui.Box(c).Size(120, 200)
					parent.Children(func() {
						scrollprogress.Bar(c.Key("bar"), scrollprogress.BarOptions{
							Scroll:   &scroll,
							Position: scrollprogress.Right,
							Scrub:    true,
							OnSeek:   func(float32) { seeks++ },
						})
					})
					// Applied AFTER Children so Bar cannot observe these during build.
					parent.Disabled(lateDisabled).Hidden(lateHidden)
				}, 120, 200)

				// Start drag at 25% (y=50 -> Y=100).
				tt.Press(116, 50)
				tt.Frame()
				if math.Abs(float64(scroll.Y-100)) > 2 || seeks != 1 {
					t.Fatalf("initial press gave Y=%v seeks=%d, want ~100 and 1", scroll.Y, seeks)
				}
				baselineY := scroll.Y
				baselineSeeks := seeks

				// Apply late ancestor disable/hide while dragging to 75% (y=150 -> would be Y=300).
				if mode == "late-disabled" {
					lateDisabled = true
				} else {
					lateHidden = true
				}
				tt.Move(116, 150)
				tt.Frame()
				if scroll.Y != baselineY || seeks != baselineSeeks {
					t.Fatalf("%s mutated state while dragging: Y=%v (want %v) seeks=%d (want %d)",
						mode, scroll.Y, baselineY, seeks, baselineSeeks)
				}

				// Restore while the same press is still held and move to 15% (y=30 -> would be Y=60).
				lateDisabled = false
				lateHidden = false
				tt.Move(116, 30)
				tt.Frame()
				if scroll.Y != baselineY || seeks != baselineSeeks {
					t.Fatalf("%s resurrected stale press after restore: Y=%v (want %v) seeks=%d (want %d)",
						mode, scroll.Y, baselineY, seeks, baselineSeeks)
				}

				// Release and confirm a fresh press works normally.
				tt.Release(116, 30)
				tt.Press(116, 150)
				tt.Frame()
				tt.Release(116, 150)
				if math.Abs(float64(scroll.Y-300)) > 2 {
					t.Fatalf("%s broke fresh press after release: Y=%v want ~300", mode, scroll.Y)
				}
			})
		}
	})

	t.Run("rejected-virtual-onseek-keeps-access-synced-with-progress", func(t *testing.T) {
		var requested []float32
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Box(c).Fill().Children(func() {
				scrollprogress.Bar(c, scrollprogress.BarOptions{
					Progress:    0.2,
					HasProgress: true,
					Position:    scrollprogress.Top,
					Scrub:       true,
					OnSeek: func(f float32) {
						// Host intentionally ignores the seek request.
						requested = append(requested, f)
					},
					Label: "Locked virtual bar",
				})
			})
		}, 200, 80)

		tt.Press(150, 4) // 75%
		tt.Frame()
		if len(requested) != 1 || math.Abs(float64(requested[0]-0.75)) > 0.02 {
			t.Fatalf("OnSeek requests = %v, want single ~0.75", requested)
		}
		n, ok := tt.AccessByRole(ui.RoleProgress, "Locked virtual bar")
		if !ok || math.Abs(n.Now-0.2) > 0.01 || n.Value != "20%" {
			t.Fatalf("access value drifted from accepted Progress=0.2: ok=%v node=%+v", ok, n)
		}
		tt.Release(150, 4)
		tt.Advance(400 * time.Millisecond)
		if tt.FramePending() {
			t.Fatal("rejected virtual seek left pending frames")
		}
	})

	t.Run("standalone-bar-pending-scrollto-does-not-loop-rebuilds", func(t *testing.T) {
		scroll := ui.ScrollState{Y: 0, MaxY: 400}
		// Pending ScrollTo with no mounted ui.Scroll viewport leaves scroll.Scrolling() == true.
		scroll.ScrollTo(0, 320, ui.Smooth)
		builds := 0
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			ui.Box(c).Size(120, 200).Children(func() {
				scrollprogress.Bar(c, scrollprogress.BarOptions{
					Scroll:   &scroll,
					Position: scrollprogress.Right,
					Scrub:    true,
				})
			})
		}, 120, 200)

		// Press at 50% (Y=200) and hold pointer still across 100 frame ticks.
		tt.Press(116, 100)
		tt.Frame()
		tt.Advance(350 * time.Millisecond) // let hover thickness spring settle
		if math.Abs(float64(scroll.Y-200)) > 2 {
			t.Fatalf("standalone press gave Y=%v, want ~200", scroll.Y)
		}
		settledBuilds := builds
		for range 100 {
			tt.Advance(16 * time.Millisecond)
		}
		if builds != settledBuilds || tt.FramePending() {
			t.Fatalf("stationary hold over pending ScrollTo looped rebuilds: builds %d -> %d pending=%t",
				settledBuilds, builds, tt.FramePending())
		}

		// Moving pointer to 75% (Y=300) still updates target cleanly.
		tt.Move(116, 150)
		tt.Frame()
		if math.Abs(float64(scroll.Y-300)) > 2 {
			t.Fatalf("moving standalone scrub after hold gave Y=%v, want ~300", scroll.Y)
		}
		tt.Release(116, 150)
	})

	t.Run("late-ancestor-disabled-shrinks-hit-strip-and-recovers", func(t *testing.T) {
		scroll := ui.ScrollState{Y: 0, MaxY: 400}
		lateDisabled := false
		seeks := 0
		underClicks := 0
		builds := 0

		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			root := ui.Box(c).Size(200, 100)
			root.Children(func() {
				// Clickable button positioned strictly inside y=[3..10] outside the
				// resting 2 DIP bar but inside the 10 DIP scrub hit strip.
				ui.ButtonBase(c.Key("under")).Absolute().Left(0).Top(3).Size(200, 12).
					Label("Underneath").OnClick(func() { underClicks++ })

				wrap := ui.Box(c.Key("wrap")).Absolute().Fill().PassThrough()
				wrap.Children(func() {
					scrollprogress.Bar(c.Key("bar"), scrollprogress.BarOptions{
						Scroll:   &scroll,
						Position: scrollprogress.Top,
						Scrub:    true,
						OnSeek:   func(float32) { seeks++ },
						Label:    "Late disabled scrub bar",
					})
				})
				// Applied AFTER Children so Bar observes it only via DisabledWatch.
				wrap.Disabled(lateDisabled)
			})
		}, 200, 100)

		accessBar := func(t *testing.T) ui.AccessInfo {
			t.Helper()
			node, ok := tt.AccessByRole(ui.RoleProgress, "Late disabled scrub bar")
			if !ok {
				t.Fatal("missing progress bar in accessibility tree")
			}
			return node
		}

		if got := accessBar(t).Bounds.H; math.Abs(float64(got-10)) > 0.5 {
			t.Fatalf("enabled scrub bar height=%v, want 10", got)
		}

		// Transition to late-disabled while clicking inside the 10 DIP strip:
		// must NOT seek on the late-disabled frame, and must shrink back to
		// DefaultBarThickness (2 DIP) with pointer pass-through.
		lateDisabled = true
		tt.Press(100, 6)
		tt.Frame()
		tt.Release(100, 6)
		if scroll.Y != 0 || seeks != 0 {
			t.Fatalf("late-disabled frame sought: Y=%v seeks=%d, want 0/0", scroll.Y, seeks)
		}

		if tt.FramePending() {
			tt.Frame()
		}
		if got := accessBar(t).Bounds.H; math.Abs(float64(got-float32(scrollprogress.DefaultBarThickness))) > 0.5 {
			t.Fatalf("late-disabled bar kept expanded height=%v, want %v", got, scrollprogress.DefaultBarThickness)
		}
		beforeUnder := underClicks
		tt.ClickAt(100, 6)
		if underClicks != beforeUnder+1 {
			t.Fatalf("late-disabled bar blocked pointer pass-through at y=6: underClicks=%d, want %d", underClicks, beforeUnder+1)
		}
		// Move pointer away from the edge strip so restoring scrubability does
		// not immediately start a hover-thickness animation.
		tt.Move(100, 50)

		// Clearing late-disabled must automatically invalidate and restore the
		// 10 DIP hit strip without requiring an unrelated second manual frame.
		lateDisabled = false
		beforeRecoverBuilds := builds
		tt.Frame()
		scheduled := tt.FramePending()
		if scheduled {
			tt.Frame()
		}
		if !scheduled && builds-beforeRecoverBuilds < 2 {
			t.Fatalf("clearing late-disabled did not trigger an automatic rebuild: scheduled=%v builds=%d", scheduled, builds-beforeRecoverBuilds)
		}
		if tt.FramePending() {
			t.Fatal("re-enabled bar left FramePending true")
		}
		if got := accessBar(t).Bounds.H; math.Abs(float64(got-10)) > 0.5 {
			t.Fatalf("re-enabled bar did not restore 10 DIP hit strip: height=%v", got)
		}
		tt.Press(100, 6)
		tt.Frame()
		tt.Release(100, 6)
		if math.Abs(float64(scroll.Y-200)) > 2 || seeks == 0 {
			t.Fatalf("re-enabled bar failed to scrub: Y=%v seeks=%d", scroll.Y, seeks)
		}
	})

	t.Run("early-disabled-then-late-reenabled-parent-stays-idle", func(t *testing.T) {
		scroll := ui.ScrollState{Y: 120, MaxY: 400}
		builds := 0
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			parent := ui.Box(c).Size(200, 100).Disabled(true)
			parent.Children(func() {
				scrollprogress.Bar(c.Key("bar"), scrollprogress.BarOptions{
					Scroll:   &scroll,
					Position: scrollprogress.Top,
					Scrub:    true,
					NoSpring: true,
					Label:    "Toggle disabled bar",
				})
			})
			parent.Disabled(false)
		}, 200, 100)

		tt.Frame()
		if tt.FramePending() {
			t.Fatal("early-disabled then late-reenabled parent left FramePending true")
		}
		settledBuilds := builds
		tt.Advance(200 * time.Millisecond)
		if builds != settledBuilds || tt.FramePending() {
			t.Fatalf("bar kept rebuilding at rest: builds %d -> %d pending=%v", settledBuilds, builds, tt.FramePending())
		}
	})
}

func TestExtremeFiniteScrollRatioClampsToOne(t *testing.T) {
	scroll := ui.ScrollState{Y: math.MaxFloat32, MaxY: math.SmallestNonzeroFloat32}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Box(c).Fill().Children(func() {
			scrollprogress.Bar(c, scrollprogress.BarOptions{
				Scroll:   &scroll,
				Label:    "Extreme bar",
				NoSpring: true,
			})
		})
	}, 200, 60)

	n, ok := tt.AccessByRole(ui.RoleProgress, "Extreme bar")
	if !ok || n.Now != 1 || n.Value != "100%" {
		t.Fatalf("extreme finite Y/MaxY did not clamp to 100%%: ok=%v node=%+v", ok, n)
	}
}

func TestScrollContainerWrapperAndHideScrollbar(t *testing.T) {
	render := func(hideScrollbar bool, showRing bool, noBar bool) (*ui.Tester, *ui.ScrollState, *int) {
		var scroll ui.ScrollState
		clicks := 0
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			tok := theme.TokensFor(c.Theme())
			scrollprogress.Scroll(c, &scroll, scrollprogress.ScrollOptions{
				HideScrollbar: hideScrollbar,
				NoBar:         noBar,
				Bar: scrollprogress.BarOptions{
					Position: scrollprogress.Right,
					Scrub:    true,
					Label:    "Wrapped bar",
				},
				ShowRing: showRing,
				Ring: scrollprogress.RingOptions{
					Label:   "Wrapped ring",
					OnClick: func() { clicks++ },
				},
				NoSpring: true,
			}, func() {
				ui.Box(c).FillWidth().Height(800).Shrink(0)
			}).Size(260, 200).Background(tok.Surface.Canvas)
		}, 260, 200)
		tt.Frame()
		return tt, &scroll, &clicks
	}

	// 1. HideScrollbar: true keeps wheel scrolling, Bar scrub, and corner Ring active while omitting native scrollbar visuals.
	ttHidden, scrollHidden, clicks := render(true, true, false)
	ttShown, scrollShown, _ := render(false, true, false)

	// Scroll both containers to 50% and hover center so MyGo would show native scrollbar when enabled.
	ttHidden.Move(130, 100)
	ttHidden.Scroll(130, 100, 0, 200)
	ttHidden.Advance(400 * time.Millisecond)

	ttShown.Move(130, 100)
	ttShown.Scroll(130, 100, 0, 200)
	ttShown.Advance(400 * time.Millisecond)

	if scrollHidden.Y <= 0 || scrollShown.Y <= 0 {
		t.Fatalf("wheel scroll failed: hidden.Y=%v shown.Y=%v", scrollHidden.Y, scrollShown.Y)
	}
	if bytes.Equal(ttHidden.Image().Pix, ttShown.Image().Pix) {
		t.Fatal("HideScrollbar=true produced identical pixels to HideScrollbar=false while hovered and scrolled")
	}

	// Scrubbing the wrapped right Bar seeks the wrapped scroll viewport.
	ttHidden.Press(256, 150) // 75% of 200
	ttHidden.Frame()
	ttHidden.Release(256, 150)
	if math.Abs(float64(scrollHidden.Y-scrollHidden.MaxY*0.75)) > 4 {
		t.Fatalf("wrapped right scrub gave Y=%v, want ~%v", scrollHidden.Y, scrollHidden.MaxY*0.75)
	}

	// Corner Ring stays clickable and clear of the 10 DIP right scrub strip.
	ringNode, ok := ttHidden.AccessByRole(ui.RoleButton, "Wrapped ring")
	if !ok {
		t.Fatal("missing wrapped Ring button")
	}
	if ringNode.Bounds.X+ringNode.Bounds.W > 250 {
		t.Fatalf("corner Ring overlapped 10 DIP right scrub strip: bounds=%+v", ringNode.Bounds)
	}
	if err := ttHidden.Click("Wrapped ring"); err != nil {
		t.Fatal(err)
	}
	if *clicks != 1 {
		t.Fatalf("clicking wrapped Ring did not invoke OnClick: clicks=%d", *clicks)
	}

	// 2. NoBar=true and ShowRing=false omit both indicators cleanly.
	ttBare, _, _ := render(true, false, true)
	if _, ok := ttBare.AccessByRole(ui.RoleProgress, "Wrapped bar"); ok {
		t.Fatal("NoBar=true still rendered Bar")
	}
	if _, ok := ttBare.AccessByRole(ui.RoleButton, "Wrapped ring"); ok {
		t.Fatal("ShowRing=false still rendered Ring")
	}
}

func BenchmarkScrollProgressRebuild(b *testing.B) {
	scroll := ui.ScrollState{Y: 250, MaxY: 1000}
	tt := ui.NewTester(func(c *ui.Context) {
		scrollprogress.Bar(c, scrollprogress.BarOptions{Scroll: &scroll})
		scrollprogress.Ring(c, scrollprogress.RingOptions{Scroll: &scroll}).Absolute().Top(12).Right(12)
	}, 240, 120)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		tt.Frame()
	}
}

func TestBarSeeksToCapturedRelease(t *testing.T) {
	for _, source := range []string{"explicit", "bound"} {
		for _, tc := range []struct {
			name                  string
			x, y, fraction        float32
			moveAfter, moveBefore bool
		}{
			{"inside", 180, 4, .9, false, false},
			{"later hover in same frame", 180, 4, .9, true, false},
			{"outside", 240, 40, 1, false, false},
			{"same outside coordinate", 240, 40, 1, false, true},
			{"unchanged", 80, 4, .4, false, false},
		} {
			t.Run(source+"/"+tc.name, func(t *testing.T) {
				scroll := ui.ScrollState{MaxY: 1000}
				var sought []float32
				var events []func()
				tt := ui.NewTester(func(c *ui.Context) {
					ui.Box(c).Width(200).Height(72).Children(func() {
						scrollprogress.Bar(c, scrollprogress.BarOptions{
							Scroll: &scroll, HasProgress: source == "explicit", Progress: .25,
							Scrub: true, ReduceMotion: true, OnSeek: func(v float32) { sought = append(sought, v) },
						})
					})
					for _, event := range events {
						c.WriteClipboardThen("", func(error) { event() })
					}
					events = nil
				}, 320, 120)
				rest := tt.Image().RGBAAt(5, 3)
				tt.Press(20, 4)
				tt.Move(80, 4)
				if source == "bound" && tc.name == "unchanged" {
					scroll.Y = 650
				}
				if tc.moveBefore {
					tt.Move(tc.x, tc.y)
				}
				if tc.moveAfter {
					events = []func(){func() { tt.Release(tc.x, tc.y) }, func() { tt.Move(30, 40) }}
					tt.Frame()
				} else {
					tt.Release(tc.x, tc.y)
				}
				tt.Advance(350 * time.Millisecond)
				want := []float32{.1, .4}
				if tc.fraction != .4 {
					want = append(want, tc.fraction)
				}
				wantY := float32(0)
				if source == "bound" {
					wantY = tc.fraction * scroll.MaxY
				}
				if !slices.Equal(sought, want) || scroll.Y != wantY {
					t.Fatalf("seeks=%v Y=%g, want %v Y=%g", sought, scroll.Y, want, wantY)
				}
				if tc.y > 10 && tt.Image().RGBAAt(5, 3) != rest {
					t.Fatal("bar remained expanded after release outside the hit strip")
				}
			})
		}
	}
}

func TestBarDiscardsInterruptedRelease(t *testing.T) {
	for _, mode := range []string{"late hidden", "late disabled", "rebind", "cancel", "new press"} {
		t.Run(mode, func(t *testing.T) {
			original, replacement := ui.ScrollState{MaxY: 1000}, ui.ScrollState{MaxY: 200}
			source := &original
			interrupt := false
			var events []func()
			var sought []float32
			tt := ui.NewTester(func(c *ui.Context) {
				root := ui.Box(c).Width(200).Height(72)
				root.Children(func() {
					scrollprogress.Bar(c, scrollprogress.BarOptions{
						Scroll: source, Scrub: true, ReduceMotion: true, OnSeek: func(v float32) { sought = append(sought, v) },
					})
				})
				if interrupt {
					switch mode {
					case "late hidden":
						root.Hidden(true)
					case "late disabled":
						root.Disabled(true)
					case "rebind":
						source = &replacement
					}
				}
				for _, event := range events {
					c.WriteClipboardThen("", func(error) { event() })
				}
				events = nil
			}, 320, 120)
			tt.Press(20, 4)
			tt.Move(80, 4)
			interrupt = true
			switch mode {
			case "cancel":
				events = []func(){func() { tt.Move(180, 4) }, tt.CancelPress}
				tt.Frame()
			case "new press":
				// The new capture seeks even at the old drag's last delivered value.
				events = []func(){func() { tt.Release(180, 4) }, func() { tt.Press(80, 4) }}
				tt.Frame()
				tt.Release(80, 4)
			default:
				tt.Release(180, 4)
			}
			interrupt = false
			tt.Frame()
			tt.Advance(time.Second)
			want, wantY := []float32{.1, .4}, float32(400)
			if mode == "new press" {
				want = append(want, .4)
			}
			if !slices.Equal(sought, want) || original.Y != wantY || replacement.Y != 0 {
				t.Fatalf("seeks=%v original=%g replacement=%g, want %v original=%g", sought, original.Y, replacement.Y, want, wantY)
			}
		})
	}
}

func TestProgressSyncsVisibleBoundPercent(t *testing.T) {
	for _, widget := range []string{"bar", "ring", "button"} {
		for _, tc := range []struct {
			name          string
			initial, next float32
			want          string
			extraBuilds   int
			explicit      bool
		}{
			{"increase", 504, 506, "51%", 1, false},
			{"decrease", 506, 504, "50%", 1, false},
			{"same percent", 501, 504, "50%", 0, false},
			{"explicit", 504, 506, "25%", 0, true},
		} {
			t.Run(widget+"/"+tc.name, func(t *testing.T) {
				scroll := ui.ScrollState{Y: tc.initial, MaxY: 1000}
				arm, builds := false, 0
				role := ui.RoleProgress
				tt := ui.NewTester(func(c *ui.Context) {
					builds++
					ui.Box(c).Fill().Children(func() {
						if widget == "bar" {
							scrollprogress.Bar(c, scrollprogress.BarOptions{
								Label: "Reading", Scroll: &scroll, Progress: .25, HasProgress: tc.explicit, NoSpring: true,
							})
						} else {
							o := scrollprogress.RingOptions{Label: "Reading", Scroll: &scroll, Progress: .25, HasProgress: tc.explicit, NoSpring: true}
							if widget == "button" {
								o.OnClick = func() {}
								role = ui.RoleButton
							}
							scrollprogress.Ring(c, o)
						}
					})
					if arm {
						arm = false
						scroll.Y = tc.next
					}
				}, 200, 80)
				tt.Advance(time.Second)
				before := builds
				arm = true
				tt.Frame()
				tt.Advance(time.Second)
				info, ok := tt.AccessByRole(role, "Reading")
				if !ok || info.Value != tc.want || builds-before != 1+tc.extraBuilds {
					t.Fatalf("value=%q builds=%d, want %q and %d builds", info.Value, builds-before, tc.want, 1+tc.extraBuilds)
				}
				idle := builds
				tt.Advance(time.Second)
				if builds != idle || tt.FramePending() {
					t.Fatal("settled progress kept requesting frames")
				}
			})
		}
	}
}

func TestRingHoverArrowAppearsOnlyWhenClickableAndHovered(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tok := app.Tokens()
	canvas := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}

	for _, interactive := range []bool{false, true} {
		name := "passive"
		if interactive {
			name = "interactive"
		}
		t.Run(name, func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				o := scrollprogress.RingOptions{
					Progress:     0.6,
					HasProgress:  true,
					Size:         28,
					Label:        "Ring",
					NoSpring:     true,
					ReduceMotion: true,
				}
				if interactive {
					o.OnClick = func() {}
				}
				ui.Box(c).Fill().Center().Background(tok.Surface.Canvas).Children(func() {
					scrollprogress.Ring(c, o)
				})
			}, 100, 100)

			role := ui.RoleProgress
			if interactive {
				role = ui.RoleButton
			}
			node, ok := tt.AccessByRole(role, "Ring")
			if !ok {
				t.Fatal("missing ring")
			}
			cx, cy := int(node.Bounds.X+node.Bounds.W/2), int(node.Bounds.Y+node.Bounds.H/2)
			centerLit := func() bool {
				img := tt.Image()
				for dy := -3; dy <= 3; dy++ {
					for dx := -3; dx <= 3; dx++ {
						px := img.RGBAAt(cx+dx, cy+dy)
						diff := int(max(px.R, canvas.R)-min(px.R, canvas.R)) +
							int(max(px.G, canvas.G)-min(px.G, canvas.G)) +
							int(max(px.B, canvas.B)-min(px.B, canvas.B))
						if diff > 40 {
							return true
						}
					}
				}
				return false
			}
			if centerLit() {
				t.Fatal("resting ring must stay a clean empty ring with zero center icon clutter")
			}
			tt.Move(node.Bounds.X+node.Bounds.W/2, node.Bounds.Y+node.Bounds.H/2)
			tt.Frame()
			if centerLit() != interactive {
				t.Fatalf("hovered ring center arrow lit=%v, want %v", centerLit(), interactive)
			}
		})
	}
}
