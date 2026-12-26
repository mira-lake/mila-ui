package motion_test

import (
	"math"
	"runtime"
	"testing"
	"time"
	"unsafe"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestWindowPolicyLifetimeAndCleanup(t *testing.T) {
	if got := motion.ActiveScopeCount(); got != 0 {
		t.Fatalf("expected 0 active scopes before test, got %d", got)
	}

	policySig := ui.NewSignal(motion.Policy{MaxFPS: motion.FPS120, ReduceMotion: true})
	var gotPolicy ui.Reader[motion.Policy]

	h := testkit.New(t, func() {
		motion.Adopt(policySig)
		gotPolicy = motion.PolicyOf()
		ui.Text(func() string {
			if gotPolicy.Get().ReduceMotion {
				return "reduced"
			}
			return "full"
		})
	}, testkit.WithSize(80, 40), testkit.WithoutTheme())

	if got := motion.ActiveScopeCount(); got != 1 {
		t.Fatalf("ActiveScopeCount() = %d, want 1", got)
	}
	if got := gotPolicy.Peek(); got != policySig.Peek() {
		t.Fatalf("PolicyOf = %+v, want %+v", got, policySig.Peek())
	}

	// Second independent window stays isolated and cleans up on Close.
	other := testkit.New(t, func() {
		if got := motion.PolicyOf().Peek(); got != (motion.Policy{}) {
			t.Fatalf("unadopted window policy = %+v, want zero", got)
		}
		motion.Adopt(motion.Policy{MaxFPS: motion.FPS30})
		if got := motion.PolicyOf().Peek(); got.MaxFPS != motion.FPS30 {
			t.Fatalf("other window policy = %+v, want FPS30", got)
		}
	}, testkit.WithSize(40, 40), testkit.WithoutTheme())
	if got := motion.ActiveScopeCount(); got != 2 {
		t.Fatalf("ActiveScopeCount() with 2 windows = %d, want 2", got)
	}
	if got := gotPolicy.Peek(); got.MaxFPS != motion.FPS120 {
		t.Fatalf("second window replaced first window policy: %+v", got)
	}
	other.Close()
	if got := motion.ActiveScopeCount(); got != 1 {
		t.Fatalf("ActiveScopeCount() after closing second window = %d, want 1", got)
	}

	// Reactive policy signal updates PolicyOf without remounting.
	policySig.Set(motion.Policy{MaxFPS: motion.FPS60, ReduceMotion: false})
	h.Frame()
	if got := gotPolicy.Peek(); got != (motion.Policy{MaxFPS: motion.FPS60, ReduceMotion: false}) {
		t.Fatalf("updated PolicyOf = %+v, want FPS60/false", got)
	}
	if !h.HasText("full") {
		t.Fatal("reactive PolicyOf binding did not update text")
	}

	h.Close()
	if got := motion.ActiveScopeCount(); got != 0 {
		t.Fatalf("ActiveScopeCount() after closing all windows = %d, want 0", got)
	}
}

func TestFramePaceAndBackgroundThrottle(t *testing.T) {
	if unsafe.Sizeof(motion.FramePace{}) != 8 {
		t.Fatal("frame pace must fit two float32 rates")
	}
	for _, tc := range []struct {
		maxFPS, normalized, interactive, ambient float32
	}{
		{0, 0, 60, 30}, {-1, 0, 60, 30}, {float32(math.NaN()), 0, 60, 30},
		{float32(math.Inf(1)), 0, 60, 30}, {float32(math.Inf(-1)), 0, 60, 30},
		{12, 12, 12, 12}, {30, 30, 30, 30}, {60, 60, 60, 60}, {120, 120, 120, 120},
	} {
		for _, unthrottled := range []bool{false, true} {
			var (
				polReader ui.Reader[motion.Policy]
				intPace   ui.Reader[motion.FramePace]
				ambPace   ui.Reader[motion.FramePace]
			)
			h := testkit.New(t, func() {
				motion.Adopt(motion.Policy{MaxFPS: tc.maxFPS, NoBackgroundThrottle: unthrottled})
				polReader = motion.PolicyOf()
				intPace = motion.PaceOf(motion.CadenceInteractive)
				ambPace = motion.PaceOf(motion.CadenceAmbient)
			}, testkit.WithSize(40, 40), testkit.WithoutTheme())

			if got := polReader.Peek().MaxFPS; got != tc.normalized {
				t.Fatalf("normalized MaxFPS(%v) = %v, want %v", tc.maxFPS, got, tc.normalized)
			}

			check := func(active bool) {
				t.Helper()
				for _, pair := range []struct {
					reader ui.Reader[motion.FramePace]
					sw     float32
				}{
					{intPace, tc.interactive},
					{ambPace, tc.ambient},
				} {
					hw, sw := tc.normalized, pair.sw
					if !active && !unthrottled {
						if hw == 0 {
							hw = 30
						}
						hw = min(hw, 30)
						sw = min(sw, 30)
					}
					got := pair.reader.Peek()
					if got.EffectiveFPS(true) != hw || got.EffectiveFPS(false) != sw {
						t.Fatalf("active=%v unthrottled=%v maxFPS=%v: pace %+v, want %v/%v",
							active, unthrottled, tc.maxFPS, got, hw, sw)
					}
				}
			}

			check(true)
			h.SetWindowActive(false)
			h.Frame()
			check(false)
			h.SetWindowActive(true)
			h.Frame()
			check(true)
			h.Close()
		}
	}
}

func TestContentFrameCap(t *testing.T) {
	pace := motion.PaceFor(motion.Policy{}, motion.CadenceAmbient, true)
	for _, rate := range []float32{20, 24, 90} {
		got := pace.Cap(rate)
		if got.EffectiveFPS(true) != rate || got.EffectiveFPS(false) != min(rate, motion.FPS30) {
			t.Fatalf("cap %v on %+v = %+v", rate, pace, got)
		}
		if got.Cap(120) != got {
			t.Fatal("higher cap raised an existing rate")
		}
	}
	for _, invalid := range []float32{0, -1, float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		if pace.Cap(invalid) != pace {
			t.Fatal("invalid cap changed pace")
		}
	}
}

func TestMotionReducedConvergenceAndZeroAlloc(t *testing.T) {
	polSig := ui.NewSignal(motion.Policy{})
	scopedSig := ui.NewSignal(false)
	var redReader ui.Reader[bool]

	h := testkit.New(t, func() {
		motion.Adopt(polSig)
		theme.WithReducedMotion(scopedSig, func() {
			redReader = motion.Reduced()
		})
	}, testkit.WithSize(40, 40))

	for _, sys := range []bool{false, true} {
		h.SetReduceMotion(sys)
		h.Frame()
		for _, win := range []bool{false, true} {
			polSig.Set(motion.Policy{ReduceMotion: win})
			for _, scoped := range []bool{false, true} {
				scopedSig.Set(scoped)
				h.Frame()
				want := sys || win || scoped
				if got := redReader.Peek(); got != want {
					t.Fatalf("Reduced(sys=%v win=%v scoped=%v) = %v, want %v", sys, win, scoped, got, want)
				}
			}
		}
	}

	h.Close()

	// Warm PolicyOf / Reduced / PaceOf on an adopted window allocate zero times.
	allocH := testkit.New(t, func() {
		motion.Adopt(motion.Policy{})
		if n := testing.AllocsPerRun(100, func() {
			_ = motion.PolicyOf()
			_ = motion.Reduced()
			_ = motion.PaceOf(motion.CadenceInteractive)
		}); n != 0 {
			t.Fatalf("adopted PolicyOf/Reduced/PaceOf allocated %v times", n)
		}
	}, testkit.WithSize(40, 40), testkit.WithoutTheme())
	allocH.Close()
}

func TestMotionCurvesAndTransitionPresets(t *testing.T) {
	// ColorTransition and PoseTransition stay separate so color fades never
	// inherit spring pose physics under ReduceMotion.
	ct := motion.ColorTransition(0)
	if !ct.Colors || ct.Pose || ct.Animation.Duration <= 0 {
		t.Fatalf("unexpected ColorTransition preset: %+v", ct)
	}
	pt := motion.PoseTransition(motion.SpringRow)
	if !pt.Pose || pt.Colors || pt.Animation.Duration != 0 {
		t.Fatalf("unexpected PoseTransition preset: %+v", pt)
	}
	if motion.EaseOutExpo(0) != 0 || motion.EaseOutExpo(1) != 1 || motion.EaseOutExpo(0.5) <= 0.5 {
		t.Fatalf("EaseOutExpo curve out of range: 0=%v 0.5=%v 1=%v",
			motion.EaseOutExpo(0), motion.EaseOutExpo(0.5), motion.EaseOutExpo(1))
	}
	if got := motion.Animate(nil, false); got != (s.Attr{}) {
		t.Fatal("Animate(nil) returned non-empty attr")
	}

	reduce := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(20), s.Height(20), motion.Animate(ct, reduce))
	}, testkit.WithSize(40, 40), testkit.WithoutTheme())
	reduce.Set(true)
	h.Frame()
}

func TestFramePaceLiteralsAndInvalidRates(t *testing.T) {
	for _, tc := range []struct {
		pace               motion.FramePace
		cap, gpu, software float32
	}{
		{motion.FramePace{FPS: 60}, 0, 60, 60},
		{motion.FramePace{FPS: 60}, 90, 60, 60},
		{motion.FramePace{FPS: 120, SoftwareFPS: 30}, 0, 120, 30},
		{motion.FramePace{SoftwareFPS: 30}, 60, 60, 30},
		{motion.FramePace{}, 20, 20, 20},
		{motion.FramePace{FPS: 30, SoftwareFPS: 60}, 0, 30, 30},
	} {
		got := tc.pace.Cap(tc.cap)
		if got.EffectiveFPS(true) != tc.gpu || got.EffectiveFPS(false) != tc.software {
			t.Errorf("%+v capped at %v: got %v/%v, want %v/%v",
				tc.pace, tc.cap, got.EffectiveFPS(true), got.EffectiveFPS(false), tc.gpu, tc.software)
		}
		if tc.pace.SoftwareFPS == 0 && got.SoftwareFPS != 0 {
			t.Errorf("cap changed inherited software rate to %v", got.SoftwareFPS)
		}
	}

	for _, invalid := range []float32{-1, float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		for _, tc := range []struct {
			pace                motion.FramePace
			gpu, software       float32
			cappedGPU, cappedSW float32
		}{
			{motion.FramePace{FPS: invalid}, 0, 0, 20, 20},
			{motion.FramePace{FPS: invalid, SoftwareFPS: 12}, 0, 12, 20, 12},
			{motion.FramePace{FPS: 12, SoftwareFPS: invalid}, 12, 12, 12, 12},
			{motion.FramePace{FPS: 60, SoftwareFPS: invalid}, 60, 60, 20, 20},
			{motion.FramePace{FPS: invalid, SoftwareFPS: invalid}, 0, 0, 20, 20},
		} {
			if gpu, sw := tc.pace.EffectiveFPS(true), tc.pace.EffectiveFPS(false); gpu != tc.gpu || sw != tc.software {
				t.Errorf("%+v resolves to %v/%v, want %v/%v", tc.pace, gpu, sw, tc.gpu, tc.software)
			}
			p := tc.pace.Cap(20)
			if gpu, sw := p.EffectiveFPS(true), p.EffectiveFPS(false); gpu != tc.cappedGPU || sw != tc.cappedSW {
				t.Errorf("%+v capped to %v/%v, want %v/%v", tc.pace, gpu, sw, tc.cappedGPU, tc.cappedSW)
			}
		}
	}

	pace := motion.FramePace{FPS: float32(math.Inf(1)), SoftwareFPS: -1}
	if n := testing.AllocsPerRun(100, func() {
		if pace.Cap(20).EffectiveFPS(false) != 20 {
			t.Fatal("invalid rate bypassed the cap")
		}
	}); n != 0 {
		t.Fatalf("normalizing literal rates allocated %v times", n)
	}
}

func TestWindowPolicyLateAdoptAndProviderRemount(t *testing.T) {
	if got := motion.ActiveScopeCount(); got != 0 {
		t.Fatalf("expected 0 active scopes before test, got %d", got)
	}

	showProvider := ui.NewSignal(false)
	polSig := ui.NewSignal(motion.Policy{MaxFPS: motion.FPS30, ReduceMotion: true})
	var (
		polReader  ui.Reader[motion.Policy]
		redReader  ui.Reader[bool]
		paceReader ui.Reader[motion.FramePace]
	)

	h := testkit.New(t, func() {
		// Readers and animated widgets mount before any Adopt provider exists.
		polReader = motion.PolicyOf()
		redReader = motion.Reduced()
		paceReader = motion.PaceOf(motion.CadenceInteractive)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(0, 0, 0)), s.Padding(12)).Children(func() {
			ui.Text(func() string {
				if redReader.Get() {
					return "policy-reduced"
				}
				return "policy-full"
			})
			motion.TextShimmer("Live status", motion.TextShimmerOptions{
				Active:         prop.True,
				BaseColor:      func() s.Color { return s.RGB(90, 90, 90) },
				HighlightColor: func() s.Color { return s.RGB(255, 255, 255) },
				FontSize:       16,
			})
			ui.Show(showProvider.Get, func() {
				motion.Adopt(polSig)
			})
		})
	}, testkit.WithSize(260, 80), testkit.WithoutTheme())

	if polReader.Peek() != (motion.Policy{}) || redReader.Peek() || !h.HasText("policy-full") {
		t.Fatalf("pre-Adopt state wrong: policy=%+v reduced=%v", polReader.Peek(), redReader.Peek())
	}
	if !shimmerScheduled(h) {
		t.Fatal("pre-Adopt active TextShimmer should schedule frames")
	}

	// Late Adopt connects immediately to all pre-existing readers and widgets.
	showProvider.Set(true)
	h.Frame()
	if polReader.Peek() != polSig.Peek() || !redReader.Peek() || !h.HasText("policy-reduced") {
		t.Fatalf("late Adopt did not reach pre-existing readers: policy=%+v reduced=%v",
			polReader.Peek(), redReader.Peek())
	}
	if got := paceReader.Peek().EffectiveFPS(true); got != motion.FPS30 {
		t.Fatalf("late Adopt PaceOf EffectiveFPS(true) = %v, want 30", got)
	}
	if shimmerScheduled(h) {
		t.Fatal("late Adopt ReduceMotion did not pause pre-existing TextShimmer")
	}

	// Unmounting only the provider restores zero policy without disconnecting readers.
	showProvider.Set(false)
	h.Frame()
	if polReader.Peek() != (motion.Policy{}) || redReader.Peek() || !h.HasText("policy-full") {
		t.Fatalf("provider unmount did not restore zero policy: policy=%+v reduced=%v",
			polReader.Peek(), redReader.Peek())
	}
	if !shimmerScheduled(h) {
		t.Fatal("provider unmount did not resume pre-existing TextShimmer")
	}

	// Remounting the provider reconnects to the exact same stable window signal.
	polSig.Set(motion.Policy{MaxFPS: motion.FPS60, ReduceMotion: true})
	showProvider.Set(true)
	h.Frame()
	if polReader.Peek() != polSig.Peek() || !redReader.Peek() || !h.HasText("policy-reduced") {
		t.Fatalf("provider remount did not reconnect existing readers: policy=%+v reduced=%v",
			polReader.Peek(), redReader.Peek())
	}
	if got := paceReader.Peek().EffectiveFPS(true); got != motion.FPS60 {
		t.Fatalf("remounted Adopt PaceOf EffectiveFPS(true) = %v, want 60", got)
	}
	if shimmerScheduled(h) {
		t.Fatal("remounted Adopt ReduceMotion did not pause pre-existing TextShimmer")
	}

	// Unmounting provider while readers stay mounted, then closing window frees scope cleanly.
	showProvider.Set(false)
	h.Frame()
	h.Advance(20 * time.Millisecond)
	h.Close()
	if got := motion.ActiveScopeCount(); got != 0 {
		t.Fatalf("ActiveScopeCount() after close = %d, want 0", got)
	}
}

func TestSupersededPolicySourceReleased(t *testing.T) {
	var old weak.Pointer[ui.Signal[motion.Policy]]
	h := testkit.New(t, func() {
		p := ui.NewSignal(motion.Policy{MaxFPS: 30})
		old = weak.Make(p)
		motion.Adopt(p)
		motion.Adopt(motion.Policy{MaxFPS: 60})
		ui.Text("policy")
	})
	h.Frame()
	runtime.GC()
	if old.Value() != nil {
		t.Error("superseded policy source still retained")
	}
}
