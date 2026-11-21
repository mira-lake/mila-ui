package meter_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/meter"
	themeui "github.com/mira-lake/mila-ui/ui/theme"
)

func TestContextWindowPercentBackgroundSharesOccupancyTone(t *testing.T) {
	for _, opts := range []themeui.AppearanceOptions{
		{Mode: themeui.AppearanceLight}, {Mode: themeui.AppearanceDark}, {Mode: themeui.AppearanceBlack},
		{Mode: themeui.AppearanceLight, HighContrast: true}, {Mode: themeui.AppearanceBlack, HighContrast: true},
	} {
		a := themeui.NewAppearance(opts)
		tok := themeui.TokensForAppearance(a)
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
			v := meter.ContextSnapshot{Used: meter.ContextAmount{Known: tc.known, Amount: tc.used}, Window: meter.ContextAmount{Known: true, Amount: 100}}
			// Folding places the unknown percent before the compound amount label,
			// keeping the dash lookup independent of other unknown readouts.
			open := tc.known
			want := themeui.Composite(tc.tone.Surface, tok.Surface.Base)
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(a.Theme)
				ui.Column(c).Width(360).Children(func() {
					meter.ContextWindow(c, v, meter.ContextWindowOptions{Usage: meter.ContextUsageOptions{Expanded: &open}})
				})
			}, 400, 900)
			bounds, ok := tt.Find(tc.text)
			if !ok {
				t.Fatalf("missing percent %s", tc.text)
			}
			got := tt.Image().RGBAAt(int(bounds.X)+2, int(bounds.Y+bounds.H/2))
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
		theme := themeui.Theme(dark)
		status := themeui.TokensFor(theme).Status
		for _, tc := range []struct {
			used, window float64
			known        bool
			format, text string
			color        ui.Color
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
			v := meter.ContextSnapshot{Used: meter.ContextAmount{Known: tc.known, Amount: tc.used}, Window: meter.ContextAmount{Known: true, Amount: tc.window}, Percent: tc.format}
			var color ui.Color
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme)
				color = meter.ContextPercentColor(c, v)
				meter.ContextPercent(c, v)
			}, 300, 100)
			if color != tc.color || !tt.HasText(tc.text) {
				t.Fatalf("wrong reading for %v/%v known%v: color=%v, text=%v", tc.used, tc.window, tc.known, color, tt.Texts())
			}
		}
	}
}

func TestContextPercentInkAcrossConsumers(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, used := range []float64{67, 82, 95} {
			v := meter.ContextSnapshot{Used: meter.ContextAmount{Known: true, Amount: used}, Window: meter.ContextAmount{Known: true, Amount: 100}, Remaining: meter.ContextAmount{Known: true, Amount: 100 - used}}
			for _, form := range []string{"number", "basic", "advanced", "circle"} {
				state := meter.NewContextCapacityState(v)
				var ink ui.Color
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(themeui.Theme(dark))
					ink = meter.ContextPercentColor(c, v)
					ui.Column(c).Width(360).Padding(12).Children(func() {
						switch form {
						case "number":
							meter.ContextPercent(c, v)
						case "basic":
							meter.ContextUsage(c, v, nil)
						case "advanced":
							meter.ContextWindow(c, v, meter.ContextWindowOptions{})
						case "circle":
							meter.ContextCapacity(c, state, nil)
						}
					})
				}, 400, 900)
				text := map[float64]string{67: "67.0%", 82: "82.0%", 95: "95.0%"}[used]
				b, ok := tt.Find(text)
				if !ok {
					t.Fatalf("missing shared reading in %s", form)
				}
				img, found := tt.Image(), false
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
	v := windowSnapshot(false)
	open := true
	o := windowOptions(&open)
	tt := windowTester(&v, &o)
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
	if tt.FramePending() {
		t.Fatal("settled shared reading kept requesting frames")
	}
}
