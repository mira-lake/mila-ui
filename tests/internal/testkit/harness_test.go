package testkit_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHarnessParallelSafeAndZeroFlickerTheme(t *testing.T) {
	modes := []theme.AppearanceMode{
		theme.AppearanceLight,
		theme.AppearanceDark,
		theme.AppearanceBlack,
	}
	for _, mode := range modes {
		t.Run(string(mode), func(t *testing.T) {
			t.Parallel()
			wantBg := theme.Resolve(mode, false).Surface.Canvas
			h := testkit.New(t, func() {
				ui.Box().Style(
					s.Size(s.Fill),
					s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Canvas })),
				)
			}, testkit.WithSize(64, 64), testkit.WithMode(mode))

			// Frame 1 must already reflect the adopted appearance with zero flash.
			px := h.Image().RGBAAt(32, 32)
			if px.R != wantBg.R || px.G != wantBg.G || px.B != wantBg.B {
				t.Fatalf("Frame 1 pixel = (%d,%d,%d), want (%d,%d,%d)",
					px.R, px.G, px.B, wantBg.R, wantBg.G, wantBg.B)
			}
		})
	}
}

func TestHarnessSetModeAndDeterministicClock(t *testing.T) {
	pinned := time.Date(2026, 5, 1, 12, 30, 0, 0, time.UTC)
	var mountNow time.Time
	h := testkit.New(t, func() {
		mountNow = ui.Current().Now()
		ui.Box().Style(
			s.Size(s.Fill),
			s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Canvas })),
		)
	}, testkit.WithSize(48, 48), testkit.WithMode(theme.AppearanceLight), testkit.WithNow(pinned))

	if !mountNow.Equal(pinned) {
		t.Fatalf("mount Now = %v, want %v", mountNow, pinned)
	}

	h.SetMode(theme.AppearanceBlack)
	px := h.Image().RGBAAt(24, 24)
	if px.R != 0 || px.G != 0 || px.B != 0 {
		t.Fatalf("OLED pixel after SetMode = (%d,%d,%d), want (0,0,0)", px.R, px.G, px.B)
	}
}

func TestHarnessInteractionAccessAndZeroBindingBudget(t *testing.T) {
	clicks := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
			ui.Button("Save").
				Style(theme.Style(func(tok *theme.Tokens) s.Attr { return tok.Recipes.ButtonPrimary })).
				OnClick(func() { clicks++ })
		})
	}, testkit.WithSize(240, 120))

	h.SettleFrames(1)

	btn := h.MustAccessByRole(ui.RoleButton, "Save")
	if btn.Name != "Save" {
		t.Fatalf("button access name = %q, want Save", btn.Name)
	}
	if named := h.MustAccessNamed("Save"); named.Role != ui.RoleButton {
		t.Fatalf("named access role = %v, want RoleButton", named.Role)
	}
	if r := h.MustFind("Save"); r.W <= 0 || r.H <= 0 {
		t.Fatalf("Save bounds = %+v, want positive area", r)
	}

	// Hovering a recipe-styled button must run 0 reactive bindings and create 0 nodes.
	h.AssertBudget("recipe hover", testkit.Budget{
		Bindings: testkit.Zero,
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		h.MustHover("Save")
	})

	h.MustFocus("Save")
	if !h.Focused("Save") {
		t.Fatal("Save was not focused after MustFocus")
	}

	h.MustClick("Save")
	if clicks != 1 {
		t.Fatalf("clicks = %d, want 1", clicks)
	}
}

func TestHarnessSettleMotion(t *testing.T) {
	active := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Box().Style(
			s.Size(40),
			s.Background(s.Hex("#336699")),
			s.Opacity(func() float32 {
				if active.Get() {
					return 1
				}
				return 0.25
			}),
			ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 160 * time.Millisecond}, Opacity: true}),
		)
	}, testkit.WithSize(80, 80))

	active.Set(true)
	h.Frame()
	elapsed := h.SettleMotion(time.Second)
	if elapsed <= 0 {
		t.Fatalf("SettleMotion elapsed = %v, want > 0", elapsed)
	}
	if h.Animating() || h.FrameRequested() {
		t.Fatalf("tester still active after SettleMotion: animating=%t frameRequested=%t",
			h.Animating(), h.FrameRequested())
	}
}

func TestHarnessAllowIssuesCatchesUntrackedAndStaticEffects(t *testing.T) {
	sig := ui.NewSignal("hello")
	h := testkit.New(t, func() {
		// Deliberate untracked read in component body.
		_ = sig.Get()
		// Deliberate static effect reading no reactive sources.
		ui.Effect(func() {})
		ui.Text("static")
	}, testkit.AllowIssues())

	if len(h.Untracked()) == 0 {
		t.Fatal("expected Untracked() > 0 for deliberate untracked read in body")
	}
	if len(h.StaticEffects()) == 0 {
		t.Fatal("expected StaticEffects() > 0 for deliberate static effect")
	}
}

type fatalCaptureTB struct {
	testing.TB
	msg string
}

type fatalAbort struct{}

func (f *fatalCaptureTB) Fatalf(format string, args ...any) {
	f.msg = format
	panic(fatalAbort{})
}

func (f *fatalCaptureTB) Fatal(args ...any) {
	f.msg = "fatal"
	panic(fatalAbort{})
}

func TestHarnessSettleMotionClockAndDeadlineBoundary(t *testing.T) {
	const animDuration = 160 * time.Millisecond

	// 1. Real clock measurement: elapsed must match h.Now().Sub(start) and equal 160ms.
	active := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Box().Style(
			s.Size(40),
			s.Background(s.Hex("#336699")),
			s.Opacity(func() float32 {
				if active.Get() {
					return 1
				}
				return 0.25
			}),
			ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: animDuration}, Opacity: true}),
		)
	}, testkit.WithSize(80, 80))

	active.Set(true)
	// First h.Frame() advances the clock by 16ms and starts the 160ms transition,
	// leaving 144ms (9 frames) remaining to settle.
	h.Frame()
	const remaining = animDuration - 16*time.Millisecond
	start := h.Now()
	elapsed := h.SettleMotion(remaining)
	actual := h.Now().Sub(start)
	if elapsed != actual {
		t.Fatalf("SettleMotion returned elapsed=%v, actual clock delta=%v", elapsed, actual)
	}
	if elapsed != remaining {
		t.Fatalf("SettleMotion elapsed = %v, want exact %v", elapsed, remaining)
	}

	// 2. Boundary: an animation finishing 1 frame (16ms) past maxDuration MUST fail.
	for _, limit := range []time.Duration{
		remaining - 16*time.Millisecond, // exact 1 frame short (128ms)
		remaining - 10*time.Millisecond, // sub-frame short (134ms)
	} {
		t.Run(limit.String(), func(t *testing.T) {
			capTB := &fatalCaptureTB{TB: t}
			sig := ui.NewSignal(false)
			bh := testkit.New(capTB, func() {
				ui.Box().Style(
					s.Size(40),
					s.Background(s.Hex("#336699")),
					s.Opacity(func() float32 {
						if sig.Get() {
							return 1
						}
						return 0.25
					}),
					ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: animDuration}, Opacity: true}),
				)
			}, testkit.WithSize(80, 80))

			sig.Set(true)
			bh.Frame()

			failed := false
			func() {
				defer func() {
					if r := recover(); r != nil {
						if _, ok := r.(fatalAbort); ok {
							failed = true
							return
						}
						panic(r)
					}
				}()
				bh.SettleMotion(limit)
			}()
			if !failed {
				t.Fatalf("SettleMotion(%v) unexpectedly passed for a %v animation", limit, animDuration)
			}
		})
	}
}

func TestHarnessAppearanceOptionsAndPlatformHighContrastIndependent(t *testing.T) {
	var ctx *ui.Context
	h := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Box().Style(s.Size(20), s.Background(theme.Color(func(tok *theme.Tokens) s.Color {
			return tok.Surface.Canvas
		})))
	}, testkit.WithSize(64, 64), testkit.WithAppearanceOptions(theme.AppearanceOptions{
		Mode:         theme.AppearanceLight,
		HighContrast: true,
	}))

	// AppearanceOptions.HighContrast must NOT force platform Preferences.HighContrast.
	if ui.Untrack(ctx.Preferences).HighContrast {
		t.Fatal("WithAppearanceOptions(HighContrast: true) coupled into platform Preferences.HighContrast")
	}
	if !h.Tokens().Peek().HighContrast {
		t.Fatal("expected Tokens.HighContrast=true from AppearanceOptions")
	}

	// Clearing AppearanceOptions.HighContrast must return tokens to standard contrast.
	h.SetAppearanceOptions(theme.AppearanceOptions{
		Mode:         theme.AppearanceLight,
		HighContrast: false,
	})
	if h.Tokens().Peek().HighContrast {
		t.Fatal("Tokens.HighContrast remained true after clearing AppearanceOptions.HighContrast")
	}

	// Platform HighContrast can still be toggled independently via SetPreferences.
	h.SetPreferences(ui.Preferences{HighContrast: true})
	h.Frame()
	if !h.Tokens().Peek().HighContrast {
		t.Fatal("platform Preferences.HighContrast=true did not upgrade tokens")
	}
	h.SetPreferences(ui.Preferences{HighContrast: false})
	h.Frame()
	if h.Tokens().Peek().HighContrast {
		t.Fatal("clearing platform Preferences.HighContrast did not restore standard contrast")
	}
}
