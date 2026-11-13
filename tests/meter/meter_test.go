package meter_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
	"math"
	"testing"
	"time"
)

func TestUsageMeterKnownUnknownAndOverage(t *testing.T) {
	for _, tc := range []struct {
		name        string
		used, limit float64
		unknown     bool
		want        string
	}{
		{"zero", 0, 20, false, "0.0%"}, {"ordinary", 12.4, 20, false, "62.0%"}, {"near", 18.6, 20, false, "接近额度上限"}, {"over", 24, 20, false, "120.0%"}, {"unknown", 0, 20, true, "用量未知"}, {"bad-limit", 10, 0, false, "用量未知"}, {"negative", -1, 20, false, "用量未知"}, {"nan", math.NaN(), 20, false, "用量未知"}, {"infinite", 10, math.Inf(1), false, "用量未知"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				meter.UsageMeter(c, meter.UsageMeterOptions{Label: "Storage", Unit: "GB", Used: tc.used, Limit: tc.limit, Unknown: tc.unknown})
			}, 320, 250)
			if !tt.HasText(tc.want) {
				t.Fatalf("missing %q", tc.want)
			}
			if tc.name == "over" && !tt.HasText("超出额度 4.0 GB") {
				t.Fatal("overage was hidden")
			}
		})
	}
}

func TestUsageMeterBreakdownMismatchFallback(t *testing.T) {
	parts := []meter.UsageSegment{{ID: "docs", Label: "Documents", Value: 4}, {ID: "cache", Label: "Cache", Value: 2}}
	o := meter.UsageMeterOptions{Label: "Storage", Unit: "GB", Used: 6, Limit: 10, Segments: parts}
	tt := ui.NewTester(func(c *ui.Context) { meter.UsageMeter(c, o) }, 320, 350)
	if tt.HasText("分类合计与总用量不一致") || !tt.HasText("Documents") {
		t.Fatal("valid breakdown rejected")
	}
	parts[1].Value = 3
	tt.Frame()
	if !tt.HasText("分类合计与总用量不一致") || !tt.HasText("60.0%") || !tt.HasText("3.0 GB") {
		t.Fatal("mismatch hid actual amounts or fabricated a new total")
	}
	parts[1].Value = math.NaN()
	tt.Frame()
	if !tt.HasText("用量未知") || !tt.HasText("60.0%") {
		t.Fatal("invalid part corrupted total")
	}
	o.Compact = true
	tt.Frame()
	if tt.HasText("Documents") {
		t.Fatal("compact meter retained legends")
	}
}

func TestContextUsageIndependentEstimatesDisclosureAndUpdates(t *testing.T) {
	v := meter.ContextSnapshot{Used: meter.ContextAmount{Known: true, Amount: 67, Text: "67"}, Window: meter.ContextAmount{Known: true, Amount: 100, Text: "100"}, CategoriesComparable: true, Categories: []meter.ContextCategory{{ID: "tools", Name: "Tools", Value: meter.ContextAmount{Known: true, Amount: 15, Text: "15", Quality: "≈"}}, {ID: "messages", Name: "Messages", Value: meter.ContextAmount{Known: true, Amount: 40, Text: "40", Quality: "≈"}}}}
	expanded := true
	tt := ui.NewTester(func(c *ui.Context) { meter.ContextUsage(c, v, &expanded) }, 340, 650)
	if !tt.HasText("67.0%") || !tt.HasText("≈ 15") || !tt.HasText("分类与总量未对齐") {
		t.Fatal("missing separate observed and estimated scopes")
	}
	if err := tt.Click("上下文"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if expanded {
		t.Fatal("native disclosure did not close")
	}
	v.Used.Amount = 20
	v.Used.Text = "20"
	tt.Frame()
	if expanded || !tt.HasText("20.0%") {
		t.Fatal("numeric update replaced presentation state")
	}
	if err := tt.Click("上下文"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !expanded || !tt.HasText("≈ 40") {
		t.Fatal("category values changed with observed usage")
	}
	v.CategoriesComparable = false
	tt.Frame()
	if !tt.HasText("分类与总量未对齐") || !tt.HasText("≈ 40") {
		t.Fatal("incomparable estimates hidden or charted")
	}
	v.Used.Known = false
	tt.Frame()
	if !tt.HasText("总量未知") || !tt.HasText("≈ 40") {
		t.Fatal("unknown total removed independent categories")
	}
}

func TestUsageMeterTrackGeometryAndNativeRange(t *testing.T) {
	for _, width := range []int{210, 390} {
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Width(float32(width)).Padding(12).Children(func() {
				meter.UsageMeter(c, meter.UsageMeterOptions{Label: "Storage", Unit: "GB", Used: 6, Limit: 10, Segments: []meter.UsageSegment{{ID: "a", Label: "Long category label with wrapping", Value: 4, Color: meter.UsageColor(0)}, {ID: "b", Label: "Other", Value: 2, Color: meter.UsageColor(1)}}})
			})
		}, 700, 500)
		node, ok := tt.AccessByRole(ui.RoleMeter, "Storage · 60.0% · 剩余 4.0 GB")
		if !ok {
			t.Fatal("missing native meter metadata")
		}
		b := node.Bounds
		if b.X < 12 || b.X+b.W > float32(width)-11 || b.W <= 0 {
			t.Fatalf("meter escapes actual parent: %+v", b)
		}
		img := tt.Image()
		for _, sample := range []struct {
			x     float32
			color ui.Color
		}{{.2, meter.UsageColor(0)}, {.5, meter.UsageColor(1)}, {.8, theme.Theme(false).Border}} {
			r, g, bl, _ := img.At(int(b.X+b.W*sample.x), int(b.Y+b.H/2)).RGBA()
			if uint8(r>>8) != sample.color.R || uint8(g>>8) != sample.color.G || uint8(bl>>8) != sample.color.B {
				t.Fatalf("capacity fraction rendered incorrectly at %.1f: %x %x %x", sample.x, r, g, bl)
			}
		}
	}
}

func TestUsageMeterFloatingPointBreakdownAtLimit(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		meter.UsageMeter(c, meter.UsageMeterOptions{Used: .3, Limit: .3, Segments: []meter.UsageSegment{{ID: "a", Value: .1}, {ID: "b", Value: .2}}})
	}, 320, 300)
	if tt.HasText("用量未知") || tt.HasText("分类合计与总用量不一致") || !tt.HasText("100.0%") {
		t.Fatal("floating point sum hid a known at-limit track")
	}
}

func TestUsageMeterZeroDoesNotAcceptTinyNonzeroComposition(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		meter.UsageMeter(c, meter.UsageMeterOptions{Used: 0, Limit: 1e-12, Segments: []meter.UsageSegment{{ID: "a", Value: 1e-10}}})
	}, 320, 300)
	if !tt.HasText("分类合计与总用量不一致") || !tt.HasText("0.0%") {
		t.Fatal("tiny nonzero composition fabricated a full bar for zero usage")
	}
}
