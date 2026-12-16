package meter_test

import (
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	meterui "github.com/mira-lake/mila-ui/x/meter"
)

func TestContextUsageReservationRoundingAtWindow(t *testing.T) {
	for _, advanced := range []bool{false, true} {
		name := "panel"
		if advanced {
			name = "shared-window-budget"
		}
		t.Run(name, func(t *testing.T) {
			initBuf := meterui.ContextAmount{Known: true, Amount: .2, Text: "0.2"}
			v := meterui.ContextSnapshot{
				Used:      meterui.ContextAmount{Known: true, Amount: .1, Text: "0.1"},
				Window:    meterui.ContextAmount{Known: true, Amount: .3, Text: "0.3"},
				Remaining: meterui.ContextAmount{Known: true},
				Buffer:    &initBuf,
			}
			buf := ui.NewSignal(initBuf)
			st := meterui.NewContextCapacityState(v)
			readSnap := func() meterui.ContextSnapshot {
				snap := v
				b := buf.Get()
				snap.Buffer = &b
				return snap
			}
			h := testkit.New(t, func() {
				if advanced {
					meterui.ContextWindow(st, meterui.ContextWindowOptions{})
				} else {
					meterui.ContextUsage(readSnap, nil)
				}
			}, testkit.WithSize(360, 600), testkit.WithMode(theme.AppearanceLight))
			tt := h.Tester
			if tt.HasText("留白不代表实际余量") {
				t.Fatal("rounding in a complete used/reserved partition made its budget unknown")
			}
			if _, ok := tt.AccessByRole(ui.RoleToggleButton, "预留缓冲, 0.2, 66.7%"); !ok && !advanced {
				t.Fatal("known reservation was omitted from native inspection")
			}
			nextBuf := meterui.ContextAmount{Known: true, Amount: .21, Text: "0.21"}
			if advanced {
				updateState(t, st, func(s *meterui.ContextSnapshot) { s.Buffer = &nextBuf })
			} else {
				buf.Set(nextBuf)
			}
			tt.Frame()
			if !tt.HasText("留白不代表实际余量") {
				t.Fatal("a genuinely overcommitted reservation was accepted")
			}
		})
	}
}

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

func TestContextUsageIndependentInvalidAmounts(t *testing.T) {
	for _, amount := range []float64{-1, math.NaN(), math.Inf(1)} {
		v := contextPanelSnapshot()
		v.Categories[0].Value.Amount = amount
		v.Categories[0].Value.Text = "stale category"
		v.Remaining.Amount = amount
		v.Remaining.Text = "stale remainder"
		buffer := meterui.ContextAmount{Known: true, Amount: amount, Text: "stale reservation"}
		v.Buffer = &buffer
		h := testkit.New(t, func() {
			meterui.ContextUsage(snapConst(v), nil)
		}, testkit.WithSize(360, 600), testkit.WithMode(theme.AppearanceLight))
		tt := h.Tester
		if !tt.HasText("分类与总量未对齐") || !tt.HasText("留白不代表实际余量") || !tt.HasText("60 / 100") || !tt.HasText("20") {
			t.Fatal("invalid estimates corrupted the independent total or known category")
		}
		for _, stale := range []string{"stale category", "stale remainder", "stale reservation"} {
			if tt.HasText(stale) {
				t.Fatalf("invalid amount retained its apparently known formatting: %q", stale)
			}
		}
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

func TestContextUsagePreservesIndependentFormattingAndZero(t *testing.T) {
	initSnap := contextPanelSnapshot()
	initSnap.Used.Quality, initSnap.Window.Quality = "≈", "≤"
	initSnap.Categories[0].Value.Text, initSnap.Categories[0].Value.Quality = "forty", "≈"
	initSnap.Categories[0].Percent = "40%"
	v := ui.NewSignalFunc(initSnap, nil)
	buf := ui.NewSignal(meterui.ContextAmount{Known: true, Amount: 10, Text: "ten", Quality: "≤"})
	readSnap := func() meterui.ContextSnapshot {
		snap := v.Get()
		b := buf.Get()
		snap.Buffer = &b
		return snap
	}
	h := testkit.New(t, func() {
		meterui.ContextUsage(readSnap, nil)
	}, testkit.WithSize(360, 600), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	for _, text := range []string{"≈ 60 / ≤ 100", "≈ forty", "40%", "≤ ten"} {
		if !tt.HasText(text) {
			t.Fatalf("lost caller formatting or precision: %q", text)
		}
	}
	next := v.Peek()
	next.CategoriesComparable = false
	v.Set(next)
	tt.Frame()
	if !tt.HasText("分类与总量未对齐") || tt.HasText("40%") || !tt.HasText("≈ forty") {
		t.Fatal("independently scoped estimates acquired a common-window share")
	}
	v.Set(meterui.ContextSnapshot{
		Used: meterui.ContextAmount{Known: true}, Window: meterui.ContextAmount{Known: true, Amount: 100},
		Remaining: meterui.ContextAmount{Known: true, Amount: 100}, CategoriesComparable: true,
		Categories: []meterui.ContextCategory{{ID: "zero", Name: "Zero category", Value: meterui.ContextAmount{Known: true}}},
	})
	buf.Set(meterui.ContextAmount{Known: true})
	tt.Frame()
	if !tt.HasText("0 / 100") {
		t.Fatal("explicit zero total became unknown")
	}
	if _, ok := tt.AccessByRole(ui.RoleToggleButton, "Zero category, 0, 0.0%"); !ok {
		t.Fatal("explicit zero category became unknown")
	}
	nextZero := v.Peek()
	nextZero.Categories = slices.Clone(nextZero.Categories)
	nextZero.Categories[0].Value.Known = false
	nextZero.Categories[0].Value.Text = "stale"
	v.Set(nextZero)
	tt.Frame()
	if !tt.HasText("分类与总量未对齐") || !tt.HasText("0 / 100") || tt.HasText("stale") {
		t.Fatal("unavailable category became zero or erased known total")
	}
}

func BenchmarkContextUsagePresentation(b *testing.B) {
	for _, expanded := range []bool{true, false} {
		name := "open"
		if !expanded {
			name = "folded"
		}
		b.Run(name, func(b *testing.B) {
			v := contextPanelSnapshot()
			buffer := meterui.ContextAmount{Known: true, Amount: 10}
			v.Buffer = &buffer
			expSig := ui.NewSignal(expanded)
			tt := ui.NewTester(func() {
				theme.Adopt(ui.NewSignal(theme.AppearanceLight))
				ui.Column().Style(s.Width(360)).Children(func() { meterui.ContextUsage(snapConst(v), expSig) })
			}, 500, 600)
			tt.Advance(time.Second)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Frame()
			}
		})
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
