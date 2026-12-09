package motion_test

import (
	"math"
	"testing"
	"unsafe"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
)

func TestContextFrameRequests(t *testing.T) {
	motion.RequestContextFrame(nil)
	motion.RequestLayoutFrame(nil)
	ui.NewTester(func(c *ui.Context) {
		motion.RequestContextFrame(c)
		motion.RequestLayoutFrame(c)
	}, 40, 40)
}

func TestWindowPolicyLifetime(t *testing.T) {
	policy := motion.Policy{MaxFPS: motion.FPS120, ReduceMotion: true}
	adopt := true

	tt := ui.NewTester(func(c *ui.Context) {
		if adopt {
			motion.Adopt(c, policy)
		}
		want := motion.Policy{}
		if adopt {
			want = policy
		}
		if got := motion.PolicyOf(c); got != want {
			t.Fatalf("policy = %v, want %v", got, want)
		}
		if adopt {
			ui.NewTester(func(other *ui.Context) {
				if got := motion.PolicyOf(other); got != (motion.Policy{}) {
					t.Fatalf("other window policy = %v", got)
				}
				motion.Adopt(other, motion.Policy{MaxFPS: motion.FPS30})
			}, 40, 40)
			if motion.PolicyOf(c) != policy {
				t.Fatal("second window replaced policy")
			}
		}
	}, 40, 40)
	adopt = false
	tt.Frame()
}

func TestFramePace(t *testing.T) {
	if unsafe.Sizeof(motion.FramePace{}) != 8 {
		t.Fatal("frame pace must fit two rates")
	}
	for _, tc := range []struct {
		maxFPS, normalized, interactive, ambient float32
	}{
		{0, 0, 60, 30}, {-1, 0, 60, 30}, {float32(math.NaN()), 0, 60, 30},
		{float32(math.Inf(1)), 0, 60, 30}, {float32(math.Inf(-1)), 0, 60, 30},
		{12, 12, 12, 12}, {30, 30, 30, 30}, {60, 60, 60, 60}, {120, 120, 120, 120},
	} {
		for _, unthrottled := range []bool{false, true} {
			active := true
			builds := 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				motion.Adopt(c, motion.Policy{MaxFPS: tc.maxFPS, NoBackgroundThrottle: unthrottled})
				if motion.PolicyOf(c).MaxFPS != tc.normalized {
					t.Fatal("invalid normalized rate", tc.maxFPS)
				}
				check := func(cad motion.Cadence, software float32) {
					hardware := tc.normalized
					if !active && !unthrottled {
						if hardware == 0 {
							hardware = 30
						}
						hardware = min(hardware, 30)
						software = min(software, 30)
					}
					pace := motion.PaceOf(c, cad)
					if pace.EffectiveFPS(true) != hardware || pace.EffectiveFPS(false) != software {
						t.Fatalf("pace %v, want %v/%v", pace, hardware, software)
					}
				}
				check(motion.CadenceInteractive, tc.interactive)
				check(motion.CadenceAmbient, tc.ambient)
			}, 40, 40)
			before := builds
			active = false
			tt.SetWindowActive(false)
			if builds == before {
				if !unthrottled {
					t.Fatal("focus loss did not rebuild a throttled view")
				}
				tt.Frame() // Exercise both renderer budgets while inactive.
			}
		}
	}
}

func TestContentFrameCap(t *testing.T) {
	pace := motion.PaceOf(nil, motion.CadenceAmbient)
	for _, rate := range []float32{20, 24, 90} {
		got := pace.Cap(rate)
		if got.EffectiveFPS(true) != rate || got.EffectiveFPS(false) != min(rate, motion.FPS30) {
			t.Fatalf("cap %v on %v = %v", rate, pace, got)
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

func TestMotionPolicyOfZeroAlloc(t *testing.T) {
	var system bool
	tt := ui.NewTester(func(c *ui.Context) {
		for _, window := range []bool{false, true} {
			motion.Adopt(c, motion.Policy{ReduceMotion: window})
			for _, local := range []bool{false, true} {
				if motion.Reduced(c, local) != (window || local || system) {
					t.Fatal("incorrect reduced motion", window, local, system)
				}
			}
		}
		if n := testing.AllocsPerRun(100, func() {
			motion.Adopt(c, motion.Policy{})
			motion.PolicyOf(c)
			motion.Reduced(c, false)
			motion.PaceOf(c, motion.CadenceInteractive)
		}); n != 0 {
			t.Fatalf("window policy allocated %v times", n)
		}
	}, 40, 40)
	system = true
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
}

func TestFramePaceLiterals(t *testing.T) {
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
			t.Errorf("%+v capped at %v: got %v/%v, want %v/%v", tc.pace, tc.cap, got.EffectiveFPS(true), got.EffectiveFPS(false), tc.gpu, tc.software)
		}
		if tc.pace.SoftwareFPS == 0 && got.SoftwareFPS != 0 {
			t.Errorf("cap changed inherited software rate to %v", got.SoftwareFPS)
		}
	}
}

func TestFramePaceInvalidLiteralRates(t *testing.T) {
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
