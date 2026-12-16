package perimeterbar

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestClassifyThresholdsAndClamping(t *testing.T) {
	cases := []struct {
		name             string
		percent          float64
		unknown          bool
		warnAt, dangerAt float64
		wantFrac         float32
		wantTier         Tier
	}{
		{"UnknownFlag", 80, true, 0, 0, 0, TierUnknown},
		{"NaN", math.NaN(), false, 0, 0, 0, TierUnknown},
		{"PosInf", math.Inf(1), false, 0, 0, 0, TierUnknown},
		{"NegInf", math.Inf(-1), false, 0, 0, 0, TierUnknown},
		{"ClampHigh", 140, false, 0, 0, 1, TierNormal},
		{"ClampLow", -15, false, 0, 0, 0, TierDanger},
		{"DefaultNormal", 26, false, 0, 0, 0.26, TierNormal},
		{"DefaultWarnEdge", 25, false, 0, 0, 0.25, TierWarn},
		{"DefaultDangerEdge", 10, false, 0, 0, 0.10, TierDanger},
		{"CustomThresholds", 45, false, 60, 30, 0.45, TierWarn},
		{"DangerClampedToWarn", 18, false, 20, 50, 0.18, TierDanger},
		{"InvalidThresholdsFallback", 15, false, -5, 200, 0.15, TierWarn},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			frac, tier := Classify(tc.percent, tc.unknown, tc.warnAt, tc.dangerAt)
			if tier != tc.wantTier || math.Abs(float64(frac-tc.wantFrac)) > 1e-6 {
				t.Fatalf("Classify(%v, %v, %v, %v) = (%v, %v), want (%v, %v)",
					tc.percent, tc.unknown, tc.warnAt, tc.dangerAt, frac, tier, tc.wantFrac, tc.wantTier)
			}
		})
	}
}

func TestBuildPerimeterPathGuardsAndGeometry(t *testing.T) {
	var path ui.Path
	rect := ui.Rect{X: 10, Y: 10, W: 120, H: 60}
	if buildPerimeterPath(nil, rect, 8, 1, 0.5) {
		t.Fatal("nil path should return false")
	}
	if buildPerimeterPath(&path, rect, 8, 0, 0.5) || buildPerimeterPath(&path, rect, 8, 1, 0) {
		t.Fatal("zero width or fraction should return false")
	}
	if buildPerimeterPath(&path, ui.Rect{X: 0, Y: 0, W: 1, H: 1}, 4, 2, 1) {
		t.Fatal("degenerate rect should return false")
	}
	if !buildPerimeterPath(&path, rect, 0, 1, 0.75) {
		t.Fatal("sharp trimmed perimeter failed")
	}
	if !buildPerimeterPath(&path, rect, 12, 1.5, 1) {
		t.Fatal("rounded full perimeter failed")
	}
}

func TestWatchProgressAndPaintSettleCleanly(t *testing.T) {
	ui.TakeTurn(t)
	percent := ui.NewSignal(80.0)
	unknown := ui.NewSignal(false)
	var prog *Progress
	var path ui.Path

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := app.Tokens()

	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		prog = WatchProgress(func() Sample {
			frac, tier := Classify(percent.Get(), unknown.Get(), 0, 0)
			return Sample{Fraction: frac, Tier: tier, Enabled: true}
		})
		box := ui.Box().Style(s.Width(200), s.Height(80))
		ui.Effect(func() {
			_ = percent.Get()
			_ = unknown.Get()
			_ = prog.Get()
			box.Repaint()
		})
		box.DrawOver(func(p *ui.Painter, r ui.Rect) {
			_, tier := Classify(percent.Peek(), unknown.Peek(), 0, 0)
			v := prog.Peek()
			known := tier != TierUnknown
			spec := Spec{
				TrackColor:  tok.Border.Hairline,
				TrackWidth:  theme.BorderWidthBase,
				ActiveColor: tok.Text.Primary,
				ActiveWidth: theme.BorderWidthBase,
			}
			if !known {
				spec.ActiveColor = s.Color{}
			}
			Paint(p, &path, r, tok.Radius.Panel, spec, known, v)
		})
	}, 240, 120)
	t.Cleanup(func() {
		if u := tt.Untracked(); len(u) != 0 {
			t.Errorf("untracked reads: %v", u)
		}
		if ow := tt.OwnedWrites(); len(ow) != 0 {
			t.Errorf("owned writes: %v", ow)
		}
		if se := tt.StaticEffects(); len(se) != 0 {
			t.Errorf("static effects: %v", se)
		}
		tt.Close()
	})

	tt.Frame()
	tt.Frame()
	if tt.Animating() || math.Abs(float64(prog.Peek()-0.8)) > 1e-4 {
		t.Fatalf("initial mount should jump to 0.8 without animating: animating=%v peek=%v", tt.Animating(), prog.Peek())
	}

	// Updating known percent animates smoothly and settles.
	percent.Set(25)
	tt.Frame()
	if !(tt.Animating() || tt.FrameRequested()) {
		t.Fatal("percent change did not trigger smooth animation")
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("animation did not settle cleanly")
	}
	if math.Abs(float64(prog.Peek()-0.25)) > 1e-3 {
		t.Fatalf("settled fraction = %v, want 0.25", prog.Peek())
	}

	// Transitioning to unknown jumps immediately without animation.
	unknown.Set(true)
	tt.Frame()
	if tt.Animating() || prog.Peek() != 0 {
		t.Fatalf("unknown transition should jump to 0: animating=%v peek=%v", tt.Animating(), prog.Peek())
	}
}
