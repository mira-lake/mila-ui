package meter_test

import (
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestUsageMeterInvalidSegmentIdentities(t *testing.T) {
	for _, ids := range [][2]string{{"duplicate", "duplicate"}, {"", ""}, {"", "second"}} {
		for _, used := range []float64{6, 7} {
			segs := []meter.UsageSegment{
				{ID: ids[0], Label: "First", Value: 4},
				{ID: ids[1], Label: "Second", Value: 2},
			}
			o := meter.UsageMeterOptions{
				Segments: func() []meter.UsageSegment { return segs },
			}
			h := testkit.New(t, func() { meter.UsageMeter(used, 10.0, o) }, testkit.WithSize(350, 250), testkit.WithMode(theme.AppearanceLight))
			tt := h.Tester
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
	limit := ui.NewSignal(100.0)
	used := ui.NewSignal(3.0)
	unit := ui.NewSignal("")
	segs := ui.NewSignalFunc([]meter.UsageSegment{
		{ID: "zero", Label: "Zero", Value: 0},
		{ID: "tiny", Label: "Tiny", Value: math.SmallestNonzeroFloat64},
		{ID: "measured", Label: "Measured", Value: 3},
	}, nil)
	visible := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Show(visible.Get, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(0, 12)).Children(func() {
				meter.UsageMeter(used, limit, meter.UsageMeterOptions{
					Label:    prop.Str("Storage"),
					Unit:     unit.Get,
					Compact:  true,
					Segments: segs.Get,
				})
			})
		})
		ui.Button("Outside")
	}, testkit.WithSize(300, 250), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	tt.Frame()
	if n, ok := tt.AccessByRole(ui.RoleToggleButton, "Tiny, 0.0"); ok {
		t.Errorf("zero-width span appeared in the native tree: %+v", n)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Measured, 3.0") {
		t.Error("invisible span intercepted the compact track's first Tab stop")
	}
	tt.Resize(24, 250)
	tt.Advance(time.Second)
	if n, ok := tt.AccessByRole(ui.RoleToggleButton, "Measured, 3.0"); ok {
		t.Errorf("collapsed rail kept its invisible span: %+v", n)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Outside") {
		t.Error("collapsed rail retained an invisible Tab stop")
	}
	tt.Resize(300, 250)
	tt.Advance(time.Second)
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("Measured, 3.0") && !tt.Focused("剩余额度, 97.0") {
		t.Error("positive-width focus did not return on resize")
	}
	visible.Set(false)
	tt.Frame()
	nextSegs := slices.Clone(segs.Peek())
	nextSegs[2].Value = 1200
	segs.Set(nextSegs)
	used.Set(1200)
	limit.Set(2000)
	unit.Set("GB")
	visible.Set(true)
	tt.Frame()
	tt.Advance(time.Second)
	node, ok := tt.AccessByRole(ui.RoleToggleButton, "Measured, 1.2k GB")
	if !ok || !node.Focusable || node.Bounds.W <= 0 || testkit.HasPendingWork(tt) {
		t.Fatalf("remounted track did not settle with the new reading: %+v pending=%v", node, testkit.HasPendingWork(tt))
	}
}

func TestUsageMeterKeyboardCanInspectTotalFallback(t *testing.T) {
	for _, segments := range [][]meter.UsageSegment{nil, {{ID: "mismatch", Label: "Mismatch", Value: 2}}} {
		segs := segments
		var segsFn func() []meter.UsageSegment
		if segs != nil {
			segsFn = func() []meter.UsageSegment { return segs }
		}
		o := meter.UsageMeterOptions{Label: prop.Str("Storage"), Segments: segsFn}
		h := testkit.New(t, func() { meter.UsageMeter(6.0, 10.0, o) }, testkit.WithSize(350, 250), testkit.WithMode(theme.AppearanceLight))
		tt := h.Tester
		total, ok := tt.AccessByRole(ui.RoleMeter, "")
		if !ok {
			t.Fatal("missing total")
		}
		tt.MoveTo(ui.Point{X: total.Bounds.X + total.Bounds.W*.8, Y: total.Bounds.Y + total.Bounds.H/2})
		if !tt.HasText("剩余额度 · 占额度 40.0%") {
			t.Fatal("pointer did not inspect the available span")
		}
		tt.MoveTo(ui.Point{X: 349, Y: 249})
		tt.Key(0, ui.KeyTab)
		node, ok := tt.AccessByRole(ui.RoleToggleButton, "已使用, 6.0")
		if !ok || !node.Focusable || !tt.Focused("已使用, 6.0") {
			t.Fatalf("pointer inspection has no equivalent keyboard action: %+v", node)
		}
	}
}

func TestUsageMeterCompactPinnedZeroClearsSelection(t *testing.T) {
	segs := ui.NewSignalFunc([]meter.UsageSegment{
		{ID: "alpha", Label: "Alpha", Value: 4},
		{ID: "beta", Label: "Beta", Value: 2},
	}, nil)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(0, 12)).Children(func() {
			meter.UsageMeter(6.0, 10.0, meter.UsageMeterOptions{
				Label:    prop.Str("Storage"),
				Compact:  true,
				Segments: segs.Get,
			})
			ui.Button("Outside")
		})
	}, testkit.WithSize(320, 220), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.Frame()

	// Pin Alpha via keyboard in compact mode, then move focus outside.
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Alpha, 4.0") {
		t.Fatalf("expected Alpha focused first, texts=%v", tt.Texts())
	}
	tt.Key(0, ui.KeySpace)
	if err := tt.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	tt.MoveTo(ui.Point{X: 315, Y: 215})
	tt.Frame()
	if !tt.HasText("Alpha · 占额度 40.0%") {
		t.Fatalf("Alpha pin did not stick: %v", tt.Texts())
	}

	// Temporarily shrinking the viewport to collapse the rail must preserve the pin.
	tt.Resize(24, 220)
	tt.Frame()
	tt.Resize(320, 220)
	tt.Frame()
	if !tt.HasText("Alpha · 占额度 40.0%") {
		t.Fatalf("temporary viewport collapse dropped compact pin: %v", tt.Texts())
	}

	// Zeroing Alpha's data permanently removes its track geometry in compact mode -> pin must clear.
	segs.Set([]meter.UsageSegment{
		{ID: "alpha", Label: "Alpha", Value: 0},
		{ID: "beta", Label: "Beta", Value: 6},
	})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleToggleButton, "Alpha, 0.0"); ok {
		t.Fatal("zeroed compact segment remained actionable in accessibility tree")
	}
	if tt.HasText("Alpha · 占额度 0.0%") || !tt.HasText("60.0% 已使用") {
		t.Fatalf("compact mode retained invisible pinned zero category: %v", tt.Texts())
	}
}
