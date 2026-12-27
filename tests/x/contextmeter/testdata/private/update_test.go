package contextmeter

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestEqualPublication(t *testing.T) {
	v := ContextSnapshot{Categories: make([]ContextCategory, 100), Buffer: &ContextAmount{}, Compaction: ContextCompaction{Targets: []ContextCompactionTarget{{CategoryID: "a", Amount: math.NaN()}}}}
	st := NewContextCapacityState(v)
	first := st.pub
	st.Update(v.Ref, v)
	if st.pub != first {
		t.Error("repeated NaN target republished")
	}
	v.Compaction.Targets[0].Amount = 1
	st.Update(v.Ref, v)
	if st.pub.snap.Compaction.Targets[0].Amount != 1 {
		t.Fatal("valid target ignored")
	}
	if n := testing.AllocsPerRun(20, func() { st.Update(v.Ref, v) }); n != 0 {
		t.Errorf("equal update allocated %g times", n)
	}
}

func TestDoneTimerSurvivesMetadata(t *testing.T) {
	v := ContextSnapshot{Compaction: ContextCompaction{ID: "done", Phase: ContextCompactionDone}}
	st := NewContextCapacityState(v)
	var cc *compactionController
	tt := ui.NewTester(func() { cc = newCompactionController(ui.Current(), st, ui.NewSignal(false), ui.NewSignal(true)) }, 100, 100)
	defer tt.Close()
	tt.Frame()
	cancels := 0
	for i := range 10 {
		cancel := cc.cancelDone
		if cancel == nil {
			t.Fatal("no active timer")
		}
		cc.cancelDone = func() { cancels++; cancel() }
		v.Model = string(rune('A' + i))
		st.Update(v.Ref, v)
		tt.Frame()
	}
	if cancels != 0 {
		t.Errorf("unrelated updates canceled timer %d times", cancels)
	}
}

func BenchmarkEqualPublication(b *testing.B) {
	v := ContextSnapshot{Categories: make([]ContextCategory, 1000), Buffer: &ContextAmount{}, Compaction: ContextCompaction{Targets: make([]ContextCompactionTarget, 1000)}}
	st := NewContextCapacityState(v)
	for b.Loop() {
		st.Update(v.Ref, v)
	}
}

func BenchmarkDivider(b *testing.B) {
	for b.Loop() {
		clippedThresholdDashes(metercore.WindowThresholdMarker{Right: 480}, ui.Rect{W: 480, H: 1}, func(ui.Rect) {})
	}
}

func BenchmarkColors(b *testing.B) {
	var tok theme.Tokens
	items := make([]metercore.TrackItem, 100)
	rows := make([]metercore.ContextUsageRow, 100)
	for b.Loop() {
		resolveContextItemColors(tok, nil, items, tok.Text.Primary, false)
		resolveContextRowColors(tok, nil, rows)
	}
}

func BenchmarkSummaryFrame(b *testing.B) {
	v := ContextSnapshot{Categories: make([]ContextCategory, 1000), Compaction: ContextCompaction{Targets: make([]ContextCompactionTarget, 1000)}}
	sig := ui.NewSignal(&displayWindowMetrics{})
	tt := ui.NewTester(func() {
		root := ui.Column()
		tokens := paintutil.ObserveTheme(root)
		root.Children(func() {
			mountContextWindowSummary(ui.Current(), func() *ContextSnapshot { return &v }, sig, ui.NewSignal(true), tokens)
		})
	}, 400, 100)
	defer tt.Close()
	tt.Frame()
	p := float32(0)
	for b.Loop() {
		p = 1 - p
		sig.Set(&displayWindowMetrics{p: p})
		tt.Frame()
	}
}

func TestThresholdDashes(t *testing.T) {
	for _, width := range []float32{334, 480, 1600} {
		var first, last ui.Rect
		n := testing.AllocsPerRun(10, func() {
			count := 0
			clippedThresholdDashes(metercore.WindowThresholdMarker{Right: width}, ui.Rect{W: width, H: 1}, func(r ui.Rect) {
				if count == 0 {
					first = r
				}
				count++
				last = r
			})
		})
		if n != 0 || first.X != 0 || last.X != width-4 || last.W != 4 {
			t.Errorf("width %g allocations %g, first %v last %v", width, n, first, last)
		}
	}
}
