package contextmeter_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	themeui "github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/contextmeter"
)

func snapConst(v contextmeter.ContextSnapshot) func() contextmeter.ContextSnapshot {
	return func() contextmeter.ContextSnapshot { return v }
}

func TestContextWindowPercentBackgroundSharesOccupancyTone(t *testing.T) {
	for _, opts := range []themeui.AppearanceOptions{
		{Mode: themeui.AppearanceLight}, {Mode: themeui.AppearanceDark}, {Mode: themeui.AppearanceBlack},
		{Mode: themeui.AppearanceLight, HighContrast: true}, {Mode: themeui.AppearanceBlack, HighContrast: true},
	} {
		a := themeui.NewAppearance(opts)
		tok := a.Tokens()
		for _, tc := range []struct {
			used  float64
			known bool
			text  string
			tone  themeui.Tone
		}{
			{69.999, true, "70.0%", tok.Status.Success}, {70, true, "70.0%", tok.Status.Warning},
			{89.999, true, "90.0%", tok.Status.Warning}, {90, true, "90.0%", tok.Status.Danger},
			{110, true, "110.0%", tok.Status.Danger}, {0, true, "0.0%", tok.Status.Success}, {0, false, "—", tok.Status.Neutral},
		} {
			v := contextmeter.ContextSnapshot{Used: contextmeter.ContextAmount{Known: tc.known, Amount: tc.used}, Window: contextmeter.ContextAmount{Known: true, Amount: 100}}
			// Folding places the unknown percent before the compound amount label,
			// keeping the dash lookup independent of other unknown readouts.
			st := contextmeter.NewContextCapacityState(v)
			st.SetWindowExpanded(tc.known)
			want := themeui.Composite(tc.tone.Surface, tok.Surface.Base)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(360)).Children(func() {
					contextmeter.ContextWindow(st, contextmeter.ContextWindowOptions{})
				})
			}, testkit.WithSize(400, 900), testkit.WithAppearanceOptions(opts), testkit.WithHighContrast(opts.HighContrast))
			bounds, ok := h.Find(tc.text)
			if !ok {
				t.Fatalf("missing percent %s", tc.text)
			}
			got := h.Image().RGBAAt(int(bounds.X)+2, int(bounds.Y+bounds.H/2))
			for i, pair := range [][2]uint8{{got.R, want.R}, {got.G, want.G}, {got.B, want.B}} {
				if math.Abs(float64(pair[0])-float64(pair[1])) > 1 {
					t.Fatalf("appearance=%+v used=%v known=%v channel=%d: background=%v want=%v", opts, tc.used, tc.known, i, got, want)
				}
			}
		}
	}
}

func TestContextPercentBandsAndUnknown(t *testing.T) {
	for _, dark := range []bool{false, true} {
		mode := themeui.AppearanceLight
		if dark {
			mode = themeui.AppearanceDark
		}
		th := themeui.Theme(dark)
		status := themeui.TokensFor(th).Status
		for _, tc := range []struct {
			used, window float64
			known        bool
			format, text string
			color        s.Color
		}{
			{0, 100, true, "", "0.0%", status.Success.Text},
			{69.9, 100, true, "", "69.9%", status.Success.Text},
			{70, 100, true, "", "70.0%", status.Warning.Text},
			{89.9, 100, true, "", "89.9%", status.Warning.Text},
			{90, 100, true, "", "90.0%", status.Danger.Text},
			{110, 100, true, "", "110.0%", status.Danger.Text},
			{82, 100, true, "≈ 82%", "≈ 82%", status.Warning.Text},
			{82, 100, false, "82%", "—", status.Neutral.Text},
			{-1, 100, true, "", "—", status.Neutral.Text},
			{82, 0, true, "", "—", status.Neutral.Text},
			{math.NaN(), 100, true, "", "—", status.Neutral.Text},
			{math.MaxFloat64, .001, true, "", "—", status.Neutral.Text},
		} {
			v := contextmeter.ContextSnapshot{Used: contextmeter.ContextAmount{Known: tc.known, Amount: tc.used}, Window: contextmeter.ContextAmount{Known: true, Amount: tc.window}, Percent: tc.format}
			var col s.Color
			h := testkit.New(t, func() {
				col = ui.Untrack(func() s.Color { return contextmeter.ContextPercentColor(nil, v) })
				contextmeter.ContextPercent(snapConst(v))
			}, testkit.WithSize(300, 100), testkit.WithMode(mode))
			if col != tc.color || !h.HasText(tc.text) {
				t.Fatalf("wrong reading for %v/%v known%v: color=%v, text=%v", tc.used, tc.window, tc.known, col, h.Texts())
			}
		}
	}
}

func TestContextPercentInkAcrossConsumers(t *testing.T) {
	for _, dark := range []bool{false, true} {
		mode := themeui.AppearanceLight
		if dark {
			mode = themeui.AppearanceDark
		}
		for _, used := range []float64{67, 82, 95} {
			v := contextmeter.ContextSnapshot{Used: contextmeter.ContextAmount{Known: true, Amount: used}, Window: contextmeter.ContextAmount{Known: true, Amount: 100}, Remaining: contextmeter.ContextAmount{Known: true, Amount: 100 - used}}
			for _, form := range []string{"number", "basic", "advanced", "circle"} {
				state := contextmeter.NewContextCapacityState(v)
				var ink s.Color
				h := testkit.New(t, func() {
					ink = ui.Untrack(func() s.Color { return contextmeter.ContextPercentColor(nil, v) })
					ui.Column().Style(s.Width(360), s.Padding(12)).Children(func() {
						switch form {
						case "number":
							contextmeter.ContextPercent(snapConst(v))
						case "basic":
							contextmeter.ContextUsage(snapConst(v), nil)
						case "advanced":
							contextmeter.ContextWindow(state, contextmeter.ContextWindowOptions{})
						case "circle":
							contextmeter.ContextCapacity(state, contextmeter.ContextCapacityOptions{})
						}
					})
				}, testkit.WithSize(400, 900), testkit.WithMode(mode))
				text := map[float64]string{67: "67.0%", 82: "82.0%", 95: "95.0%"}[used]
				b, ok := h.Find(text)
				if !ok {
					t.Fatalf("missing shared reading in %s", form)
				}
				img, found := h.Image(), false
				for y := int(b.Y); y < int(b.Y+b.H); y++ {
					for x := int(b.X); x < int(b.X+b.W); x++ {
						r, g, bl, _ := img.At(x, y).RGBA()
						found = found || uint8(r>>8) == ink.R && uint8(g>>8) == ink.G && uint8(bl>>8) == ink.B
					}
				}
				if !found {
					t.Fatalf("shared occupancy tone was missing from %s at %g%%", form, used)
				}
			}
		}
	}
}

func TestContextPercentHierarchyAndSettling(t *testing.T) {
	st := newWindowState(false, true)
	h := windowTester(t, st, contextmeter.ContextWindowOptions{})
	tt := h.Tester
	before, ok := tt.Find("67.0%")
	if !ok {
		t.Fatal("missing expanded reading")
	}
	if err := tt.Click("上下文"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	after, ok := tt.Find("67.0%")
	if !ok || after.H <= before.H || !tt.HasText("318.4k / 475k") {
		t.Fatal("folding did not promote percentage while preserving exact amounts")
	}
	if testkit.HasPendingWork(tt) {
		t.Fatal("settled shared reading kept requesting frames")
	}
}
