package meter_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/meter"
)

func TestUsageMeterInvalidSegmentIdentities(t *testing.T) {
	for _, ids := range [][2]string{{"duplicate", "duplicate"}, {"", ""}, {"", "second"}} {
		for _, used := range []float64{6, 7} {
			o := meter.UsageMeterOptions{Used: used, Limit: 10, Segments: []meter.UsageSegment{
				{ID: ids[0], Label: "First", Value: 4},
				{ID: ids[1], Label: "Second", Value: 2},
			}}
			tt := ui.NewTester(func(c *ui.Context) { meter.UsageMeter(c, o) }, 350, 250)
			if !tt.HasText("First") || !tt.HasText("Second") || !tt.HasText("4.0") || !tt.HasText("2.0") {
				t.Fatal("invalid IDs hid supplied category readings")
			}
			if _, ok := tt.AccessByRole(ui.RoleToggleButton, "First, 4.0"); ok {
				t.Fatal("invalid segment IDs acquired category inspection")
			}
			if used == 6 && !tt.HasText("无法识别各分类") {
				t.Fatal("aligned readings with invalid IDs lost their fallback notice")
			}
			total, ok := tt.AccessByRole(ui.RoleMeter, "")
			if !ok || total.Now != used || total.Max != 10 {
				t.Fatal("invalid IDs changed the authoritative total")
			}
		}
	}
}

func TestUsageMeterCompactFocusSkipsZeroWidth(t *testing.T) {
	o := meter.UsageMeterOptions{Label: "Storage", Limit: 100, Used: 3, Compact: true,
		Segments: []meter.UsageSegment{
			{ID: "zero", Label: "Zero", Value: 0},
			{ID: "tiny", Label: "Tiny", Value: math.SmallestNonzeroFloat64},
			{ID: "measured", Label: "Measured", Value: 3},
		},
	}
	visible := true
	tt := ui.NewTester(func(c *ui.Context) {
		if visible {
			ui.Column(c).FillWidth().PaddingX(12).Children(func() {
				c.Key("storage")
				meter.UsageMeter(c, o)
			})
		}
		ui.Button(c, "Outside")
	}, 300, 250)
	if n, ok := tt.AccessByRole(ui.RoleToggleButton, "Tiny, 0.0"); ok {
		t.Errorf("zero-width span appeared in the native tree: %+v", n)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Measured, 3.0") {
		t.Error("invisible span intercepted the compact track's first Tab stop")
	}
	tt.SetSize(24, 250)
	tt.Advance(time.Second)
	if n, ok := tt.AccessByRole(ui.RoleToggleButton, "Measured, 3.0"); ok {
		t.Errorf("collapsed rail kept its invisible span: %+v", n)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Outside") {
		t.Error("collapsed rail retained an invisible Tab stop")
	}
	tt.SetSize(300, 250)
	tt.Advance(time.Second)
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("Measured, 3.0") && !tt.Focused("剩余额度, 97.0") {
		t.Error("positive-width focus did not return on resize")
	}
	visible = false
	tt.Frame()
	o.Used, o.Segments[2].Value = 1200, 1200
	o.Limit, o.Unit = 2000, "GB"
	visible = true
	tt.Frame()
	tt.Advance(time.Second)
	node, ok := tt.AccessByRole(ui.RoleToggleButton, "Measured, 1.2k GB")
	if !ok || !node.Focusable || node.Bounds.W <= 0 || tt.FramePending() {
		t.Fatalf("remounted track did not settle with the new reading: %+v", node)
	}
}

func TestUsageMeterKeyboardCanInspectTotalFallback(t *testing.T) {
	for _, segments := range [][]meter.UsageSegment{nil, {{ID: "mismatch", Label: "Mismatch", Value: 2}}} {
		o := meter.UsageMeterOptions{Label: "Storage", Limit: 10, Used: 6, Segments: segments}
		tt := ui.NewTester(func(c *ui.Context) { meter.UsageMeter(c, o) }, 350, 250)
		total, ok := tt.AccessByRole(ui.RoleMeter, "")
		if !ok {
			t.Fatal("missing total")
		}
		tt.Move(total.Bounds.X+total.Bounds.W*.8, total.Bounds.Y+total.Bounds.H/2)
		if !tt.HasText("剩余额度 · 占额度 40.0%") {
			t.Fatal("pointer did not inspect the available span")
		}
		tt.Move(349, 249)
		tt.Key(0, ui.KeyTab)
		node, ok := tt.AccessByRole(ui.RoleToggleButton, "已使用, 6.0")
		if !ok || !node.Focusable || !tt.Focused("已使用, 6.0") {
			t.Fatalf("pointer inspection has no equivalent keyboard action: %+v", node)
		}
	}
}
