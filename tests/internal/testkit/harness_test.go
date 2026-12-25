package testkit_test

import (
	"runtime"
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

func TestHarnessAssertCleanCatchesDisposedMemos(t *testing.T) {
	show := ui.NewSignal(true)
	src := ui.NewSignal(1)
	var leaked *ui.Memo[int]

	capTB := &captureTB{TB: t}
	h := testkit.New(capTB, func() {
		ui.Show(show, func() {
			leaked = ui.NewMemo(func() int { return src.Get() * 2 })
			ui.Text(func() string { return "shown" })
		})
	}, testkit.AllowIssues())

	if leaked == nil || leaked.Peek() != 2 {
		t.Fatalf("initial memo = %v", leaked)
	}
	show.Set(false)
	h.Frame()

	// Reading the disposed memo after its owner unmounted must be recorded.
	_ = leaked.Peek()
	if got := h.DisposedMemos(); len(got) == 0 {
		t.Fatal("expected DisposedMemos() > 0 after reading disposed memo")
	}

	h.AssertClean()
	found := false
	for _, msg := range capTB.errors {
		if len(msg) > 0 {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("AssertClean did not report disposed memo issue")
	}
}

func TestHarnessAssertBudgetRemakes(t *testing.T) {
	label := ui.NewSignal("one")
	key := ui.NewSignal(1)
	capTB := &captureTB{TB: t}
	h := testkit.New(capTB, func() {
		ui.Column().Children(func() {
			ui.Text(label)
			ui.DynamicOn(key.Get, func(k int) {
				ui.Text("panel")
			})
		})
	}, testkit.WithSize(160, 80))

	// Text signal update without changing the DynamicOn key incurs 0 remakes.
	h.AssertBudget("steady text update", testkit.Budget{
		Remakes: testkit.Zero,
	}, func() {
		label.Set("two")
		h.Frame()
	})
	if len(capTB.errors) != 0 {
		t.Fatalf("unexpected errors on zero-remake update: %v", capTB.errors)
	}

	// Changing the DynamicOn key triggers 1 remake: AtMost(1) passes, Zero fails.
	h.AssertBudget("single key change allowed", testkit.Budget{
		Remakes: testkit.AtMost(1),
	}, func() {
		key.Set(2)
		h.Frame()
	})
	if len(capTB.errors) != 0 {
		t.Fatalf("unexpected errors with AtMost(1): %v", capTB.errors)
	}

	h.AssertBudget("single key change over zero budget", testkit.Budget{
		Remakes: testkit.Zero,
	}, func() {
		key.Set(3)
		h.Frame()
	})
	if len(capTB.errors) == 0 {
		t.Fatal("expected Budget{Remakes: Zero} to fail when DynamicOn remade")
	}

	// Initial mount of a newly shown DynamicOn is NOT counted as a remake.
	capTB.errors = nil
	showExtra := ui.NewSignal(false)
	extraKey := ui.NewSignal(1)
	h2 := testkit.New(capTB, func() {
		ui.Show(showExtra, func() {
			ui.DynamicOn(extraKey.Get, func(int) { ui.Text("extra") })
		})
	}, testkit.WithSize(160, 80))
	h2.AssertBudget("initial mount excluded from remakes", testkit.Budget{
		Remakes: testkit.Zero,
	}, func() {
		showExtra.Set(true)
		h2.Frame()
	})
	if len(capTB.errors) != 0 {
		t.Fatalf("initial DynamicOn mount counted against Remakes budget: %v", capTB.errors)
	}

	// Same-frame double key change counts Runs == 2: AtMost(1) fails, AtMost(2) passes.
	h2.AssertBudget("double flush in one frame exceeds AtMost(1)", testkit.Budget{
		Remakes: testkit.AtMost(1),
	}, func() {
		extraKey.Set(2)
		ui.Flush()
		extraKey.Set(3)
		h2.Frame()
	})
	if len(capTB.errors) == 0 {
		t.Fatal("expected same-frame double key change (Runs=2) to exceed AtMost(1)")
	}
	capTB.errors = nil
	h2.AssertBudget("double flush in one frame fits AtMost(2)", testkit.Budget{
		Remakes: testkit.AtMost(2),
	}, func() {
		extraKey.Set(4)
		ui.Flush()
		extraKey.Set(5)
		h2.Frame()
	})
	if len(capTB.errors) != 0 {
		t.Fatalf("same-frame double key change failed AtMost(2): %v", capTB.errors)
	}
}

func TestHarnessFinishCatchesDisposedMemoDuringClose(t *testing.T) {
	capTB := &captureTB{TB: t}
	src := ui.NewSignal(1)
	var sharedMemo *ui.Memo[int]
	var cleanups []func()
	closeTB := &cleanupCaptureTB{captureTB: capTB, onCleanup: func(fn func()) { cleanups = append(cleanups, fn) }}

	_ = testkit.New(closeTB, func() {
		sharedMemo = ui.NewMemo(func() int { return src.Get() + 1 })
		ui.Text("owner")
	}, testkit.WithSize(120, 60))

	// A second live tester still depends on sharedMemo when the first tester closes.
	live := ui.NewTester(func() {
		ui.Text(func() string {
			if sharedMemo.Get() > 0 {
				return "live"
			}
			return ""
		})
	}, 120, 60)
	defer live.Close()

	// Run registered cleanups in reverse order (matching testing.T.Cleanup) to trigger Close() + AssertClean().
	for i := len(cleanups) - 1; i >= 0; i-- {
		cleanups[i]()
	}
	if len(capTB.errors) == 0 {
		t.Fatal("expected finish() after Close() to catch disposed memo dependency reported during Close")
	}
}

func TestHarnessFinishResetsTextSystemUIFamily(t *testing.T) {
	capTB := &captureTB{TB: t}
	var cleanups []func()
	closeTB := &cleanupCaptureTB{
		captureTB: capTB,
		onCleanup: func(fn func()) { cleanups = append(cleanups, fn) },
	}
	runCleanups := func() {
		for i := len(cleanups) - 1; i >= 0; i-- {
			cleanups[i]()
		}
		cleanups = nil
	}
	defer runCleanups()

	var ctx *ui.Context
	h := testkit.New(closeTB, func() {
		ctx = ui.Current()
		ui.Text("Beta")
	}, testkit.WithSize(160, 60))
	sys := ctx.TextSystem()
	if sys == nil {
		t.Skip("missing TextSystem")
	}
	before := sys.Generation()
	sys.SetUIFamily("monospace")
	if sys.Generation() == before {
		t.Skip("text backend ignores SetUIFamily")
	}
	h.Frame()

	runCleanups()
	if len(capTB.errors) != 0 {
		t.Fatalf("unexpected harness cleanup errors: %v", capTB.errors)
	}
	afterFinish := sys.Generation()
	sys.SetUIFamily("")
	if sys.Generation() != afterFinish {
		t.Fatalf("finish() did not reset TextSystem UI family before pooling (gen %d -> %d)", afterFinish, sys.Generation())
	}
	runtime.KeepAlive(h)
}

type cleanupCaptureTB struct {
	*captureTB
	onCleanup func(func())
}

func (c *cleanupCaptureTB) Cleanup(fn func()) {
	c.onCleanup(fn)
}
