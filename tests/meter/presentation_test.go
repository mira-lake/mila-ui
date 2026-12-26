package meter_test

import (
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	meterui "github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestUsageMeterNativeFocusFollowsCurrentCategory(t *testing.T) {
	type usageState struct {
		used float64
		segs []meterui.UsageSegment
	}
	base := usageMotionOptions()
	st := ui.NewSignalFunc(usageState{used: 6.0, segs: usageMotionSegments()}, nil)
	base.Segments = func() []meterui.UsageSegment { return st.Get().segs }
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(400)).Children(func() {
			meterui.UsageMeter(func() float64 { return st.Get().used }, 10.0, base)
			ui.Button("Outside")
		})
	}, testkit.WithSize(500, 500), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	nextSegs := slices.Clone(st.Peek().segs)
	nextSegs[0], nextSegs[1] = nextSegs[1], nextSegs[0]
	nextSegs[0].Label = "Current cache"
	nextSegs[0].Value = 3
	st.Set(usageState{used: 7, segs: nextSegs})
	tt.Frame()
	if !tt.Focused("Current cache, 3.0 GB") || !tt.HasText("Current cache · 占额度 30.0%") {
		t.Fatalf("reordered native focus did not retain the category ID and current facts: focused=%t hasText=%t texts=%v",
			tt.Focused("Current cache, 3.0 GB"), tt.HasText("Current cache · 占额度 30.0%"), tt.Texts())
	}
	tt.Key(0, ui.KeySpace)
	if err := tt.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	tt.MoveTo(ui.Point{X: 499, Y: 499})
	if !tt.HasText("Current cache · 占额度 30.0%") {
		t.Fatal("native activation used a stale category callback")
	}
	st.Set(usageState{used: 4, segs: slices.Clone(st.Peek().segs[1:])})
	tt.Frame()
	if !tt.HasText("40.0% 已使用") || tt.HasText("Current cache · 占额度 30.0%") {
		t.Fatal("removed category retained its pin despite a valid replacement decomposition")
	}
}

func TestUsageMeterCompactOverageAndOverflowingSegments(t *testing.T) {
	base := usageMotionOptions()
	base.Compact = true
	initSegs := usageMotionSegments()
	initSegs[0].Value, initSegs[1].Value = 8, 4
	segs := ui.NewSignalFunc(initSegs, nil)
	base.Segments = segs.Get
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(400)).Children(func() { meterui.UsageMeter(12.0, 10.0, base) })
	}, testkit.WithSize(500, 400), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	node, ok := tt.AccessByRole(ui.RoleMeter, "Storage · 120.0% · 超出额度 2.0 GB · 竖线为额度上限")
	if !ok || node.Min != 0 || node.Max != 12 || node.Now != 12 {
		t.Fatalf("overage lost its real value or produced an invalid native range: %+v", node)
	}
	for _, label := range []string{"Documents", "Cache"} {
		if _, ok := tt.Find(label); ok {
			t.Fatal("compact presentation built visible legends")
		}
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Documents, 8.0 GB") {
		t.Fatal("compact track did not retain its native keyboard group")
	}
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Cache, 4.0 GB") || !tt.HasText("Cache · 占额度 40.0%") {
		t.Fatal("compact native inspection lost actual category quantities")
	}
	tt.Key(0, ui.KeyEscape)
	overflow := slices.Clone(segs.Peek())
	overflow[0].Value, overflow[1].Value = math.MaxFloat64, math.MaxFloat64
	segs.Set(overflow)
	tt.Frame()
	if !tt.HasText("分类合计与总用量不一致") || !tt.HasText("120.0% 已使用") {
		t.Fatal("an overflowing finite segment sum corrupted the real total")
	}
	node, ok = tt.AccessByRole(ui.RoleMeter, "Storage · 120.0% · 超出额度 2.0 GB · 竖线为额度上限")
	if !ok || node.Now != 12 || node.Max != 12 {
		t.Fatal("invalid categories escaped the actual-total fallback")
	}
}

// BenchmarkUsageMeterCompactWarmFrame measures steady-state warm frames for the
// compact UsageMeter presentation.
func BenchmarkUsageMeterCompactWarmFrame(b *testing.B) {
	o := usageMotionOptions()
	o.Compact = true
	h := testkit.New(b, func() {
		ui.Column().Style(s.Width(400)).Children(func() { meterui.UsageMeter(6.0, 10.0, o) })
	}, testkit.WithSize(500, 400), testkit.WithMode(theme.AppearanceLight))
	h.Advance(time.Second)
	h.Frame()
	b.ReportAllocs()
	for b.Loop() {
		h.Frame()
	}
}
