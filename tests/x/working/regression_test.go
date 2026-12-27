package working_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/working"
)

func TestStatusDeadline(t *testing.T) {
	opts := working.BarOptions{Minimal: true, HideActivity: true}
	d := working.BarData{Visible: true, Execution: working.ExecutionReady, Status: "Thinking", AnimateActivity: true}
	fresh := newWindow(t, func() { working.Bar(barData(d), opts) }, 300, 48)
	for _, fps := range []float32{1e-12, .1, 2} {
		old := d
		old.Status = "Working"
		data := ui.NewSignalFunc(old, nil)
		tt := newWindow(t, func() { motion.Adopt(motion.Policy{MaxFPS: fps}); working.Bar(data.Get, opts) }, 300, 48)
		data.Set(d)
		tt.Frame()
		tt.Advance(600 * time.Millisecond)
		if pending(tt) || !bytes.Equal(tt.Image().Pix, fresh.Image().Pix) {
			t.Errorf("%g fps did not settle on the new word", fps)
		}
	}
}

func TestStatusPaletteHandoff(t *testing.T) {
	opts := working.BarOptions{Minimal: true, HideActivity: true}
	d := working.BarData{Visible: true, Execution: working.ExecutionReady, Status: "Working", AnimateActivity: true}
	palette := ui.NewSignal(*theme.Theme(false))
	data := ui.NewSignalFunc(d, nil)
	tt := newWindow(t, func() {
		ctx := ui.Current()
		ctx.SetTheme(theme.Theme(false))
		ui.Watch(palette.Get, func(t, _ ui.Theme) { ctx.SetTheme(&t) })
		working.Bar(data.Get, opts)
	}, 300, 48)
	d.Status = "Thinking"
	data.Set(d)
	tt.Frame()
	palette.Set(*theme.Theme(true))
	tt.Frame()
	fresh := newWindow(t, func() { ui.Current().SetTheme(theme.Theme(true)); working.Bar(barData(d), opts) }, 300, 48)
	if !bytes.Equal(tt.Image().Pix, fresh.Image().Pix) {
		t.Fatal("old word survived palette reversal")
	}
}

func TestSlowBarMotion(t *testing.T) {
	tt := newWindow(t, func() {
		motion.Adopt(motion.Policy{MaxFPS: 2})
		working.Bar(barData(working.BarData{Visible: true, Execution: working.ExecutionWorking, AnimateActivity: true, Status: "Working"}), working.BarOptions{Minimal: true})
	}, 300, 48)
	before := bytes.Clone(tt.Image().Pix)
	for range 3 {
		tt.Advance(550 * time.Millisecond)
		if !bytes.Equal(tt.Image().Pix, before) {
			return
		}
	}
	t.Fatal("visible bar stayed frozen")
}

func TestDetailsFocusLoss(t *testing.T) {
	calls := 0
	tt := newWindow(t, func() {
		working.Bar(barData(working.BarData{Visible: true, Status: "Ready", Snapshot: working.MetricsSnapshot{Metrics: []working.Metric{{ID: "total", Known: true, Value: "1", Label: "Total"}}}}), working.BarOptions{MetricsOptions: working.MetricsOptions{OnSettings: func(working.MetricsRef, string) { calls++ }}})
		button.Button("Outside", button.Options{})
	}, 660, 420, testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	for _, label := range []string{"Details", "Displayed metrics"} {
		for _, restore := range []bool{false, true} {
			p := tt.MustFind(label).Center()
			tt.Press(p, 0)
			tt.Key(0, ui.KeyTab)
			if tt.Focused(label) {
				tt.MustFocus("Details")
				if tt.Focused(label) {
					tt.MustFocus("Outside")
				}
			}
			if restore {
				tt.MustFocus(label)
			}
			tt.Release(p)
			if calls != 0 || tt.HasText("Displayed metrics") != (label != "Details") {
				t.Fatalf("release after blur activated %s", label)
			}
		}
		tt.MustClick(label)
	}
	if calls != 1 {
		t.Fatalf("valid settings click delivered %d", calls)
	}
}

func TestMixedQualityAndAlertTooltip(t *testing.T) {
	for _, strip := range []bool{false, true} {
		metrics := []working.Metric{{ID: "elapsed", Known: true, Label: "Elapsed", Value: "3s"}, {ID: "total", Label: "Total", Known: true, Value: "123", Quality: "Estimated", Tone: working.MetricToneDanger, AlertNote: "Cache dropped", Detail: "More"}}
		tt := newWindow(t, func() {
			if strip {
				working.MetricStrip(metrics, working.MetricStripOptions{IDs: []string{"elapsed", "total"}})
				return
			}
			working.Bar(barData(working.BarData{Visible: true, Disconnected: true, Snapshot: working.MetricsSnapshot{Metrics: metrics}}), working.BarOptions{})
		}, 800, 240, testkit.WithReduceMotion(true))
		if tt.MustFind("· Estimated").X < tt.MustFind("123").X {
			t.Error("one estimate qualified the whole strip")
		}
		got := tt.MustAccessByRole(ui.RoleGroup, "Total 123 · Estimated").Description
		if !strings.Contains(got, "Cache dropped") || strings.Contains(got, "More") {
			t.Errorf("alert tooltip %q", got)
		}
	}
}

func TestDetailsMetadataAndDiagnostics(t *testing.T) {
	for _, ids := range [][]string{nil, {}, {"model"}} {
		snap := working.MetricsSnapshot{Terminal: true, Source: "source_x", Observed: "time_x", Coverage: "range_x", Metrics: []working.Metric{
			{ID: "model", Label: "Model", Known: true, Value: "Fast"},
			{ID: "hit", Label: "Hit", Value: "80%", Known: true, Quality: "stale", Source: "hit_x"},
			{ID: "total", Label: "Total", Known: true, Value: "40", AlertNote: "total_x"},
		}}
		data := ui.NewSignalFunc(snap, nil)
		tt := newWindow(t, func() { working.RoundMetrics(data.Get, nil, working.MetricsOptions{IDs: []string{}, DetailIDs: ids}) }, 680, 600, testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.MustClick("Details")
		tt.Frame()
		check := func(want ...string) {
			t.Helper()
			all := strings.Join(tt.Texts(), "|")
			for _, s := range want {
				if !strings.Contains(all, s) {
					t.Errorf("missing %s in %s", s, all)
				}
			}
		}
		check("source_x", "time_x", "range_x")
		if ids == nil {
			snap.Metrics = append([]working.Metric(nil), snap.Metrics...)
			snap.Metrics[0].Tone = working.MetricToneDanger
			snap.Metrics[0].AlertNote = "model_x"
			data.Set(snap)
			tt.Frame()
			check("model_x", "stale · hit_x", "total_x")
			snap.Metrics = snap.Metrics[1:]
			data.Set(snap)
			tt.Frame()
			if tt.HasText("model_x") {
				t.Fatal("stale diagnostic")
			}
		}
	}
}

func TestLongRoundOutcome(t *testing.T) {
	snap := working.MetricsSnapshot{Terminal: true, Outcome: strings.Repeat("Completed ", 25)}
	tt := newWindow(t, func() { working.RoundMetrics(snapOf(snap), nil, working.MetricsOptions{}) }, 640, 420, testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.MustClick("Details")
	tt.Frame()
	b := tt.MustAccessByRole(ui.RoleButton, "Close").Bounds
	if b.Empty() || b.X < 0 || b.X+b.W > 640 {
		t.Fatalf("close bounds %v", b)
	}
	tt.ClickAt(b.Center())
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Close"); ok {
		t.Fatal("did not close")
	}
}

func BenchmarkStatusNarrow(b *testing.B) {
	tt := newWindow(b, func() {
		working.Bar(barData(working.BarData{Visible: true, Execution: working.ExecutionWorking, AnimateActivity: true, Status: strings.Repeat("A", 100000)}), working.BarOptions{Minimal: true})
	}, 150, 48)
	for b.Loop() {
		tt.Advance(55 * time.Millisecond)
	}
}

func BenchmarkRoundWidth(b *testing.B) {
	width := ui.NewSignal(float32(30))
	snap := working.MetricsSnapshot{Terminal: true}
	var ids []string
	for i := range 100 {
		id := fmt.Sprint(i)
		ids = append(ids, id)
		snap.Metrics = append(snap.Metrics, working.Metric{ID: id, Label: id, Value: "45", Unit: "ms", Quality: "partial", Known: true})
	}
	tt := newWindow(b, func() {
		working.RoundMetrics(snapOf(snap), nil, working.MetricsOptions{IDs: ids, Actions: func() { button.Button("A", button.Options{}).Style(st.Width(width)) }})
	}, 600, 180, testkit.WithReduceMotion(true))
	for b.Loop() {
		width.Set(130 - width.Peek())
		tt.Frame()
		tt.Frame()
	}
}

func BenchmarkStatusWithOpenDetails(b *testing.B) {
	d := working.BarData{Visible: true, Status: "A"}
	for i := range 1000 {
		id := fmt.Sprint(i)
		d.Snapshot.Metrics = append(d.Snapshot.Metrics, working.Metric{ID: id, Label: id, Known: true, Value: "45"})
	}
	data := ui.NewSignalFunc(d, nil)
	tt := newWindow(b, func() { working.Bar(data.Get, working.BarOptions{}) }, 600, 420, testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.MustClick("Details")
	tt.Frame()
	for b.Loop() {
		if d.Status == "A" {
			d.Status = "B"
		} else {
			d.Status = "A"
		}
		data.Set(d)
		tt.Frame()
	}
}

func TestBarSnapshotCoverageWithoutRequestCount(t *testing.T) {
	d := working.BarData{Visible: true, Status: "Working", Snapshot: working.MetricsSnapshot{
		Source: "source_x", Observed: "time_x", Coverage: "range_x",
		Metrics: []working.Metric{{ID: "total", Known: true, Value: "4", Label: "Total"}},
	}}
	tt := newWindow(t, func() {
		working.Bar(barData(d), working.BarOptions{MetricsOptions: working.MetricsOptions{DetailIDs: []string{}}})
	}, 620, 480, testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.MustClick("Details")
	tt.Frame()
	for _, want := range []string{"source_x", "time_x", "range_x"} {
		if !tt.HasText(want) {
			t.Errorf("missing %s in %v", want, tt.Texts())
		}
	}
}

func TestStatusResizeDuringHandoff(t *testing.T) {
	width := ui.NewSignal(float32(116))
	d := working.BarData{Visible: true, Status: strings.Repeat("אב ffi á 👩‍💻 ", 8), AnimateActivity: true, Execution: working.ExecutionReady}
	data := ui.NewSignalFunc(d, nil)
	tt := newWindow(t, func() {
		ui.Column().Style(st.Width(width)).Children(func() { working.Bar(data.Get, working.BarOptions{Minimal: true, HideActivity: true}) })
	}, 560, 60)
	d.Status = "Done"
	data.Set(d)
	tt.Frame()
	width.Set(480)
	tt.Frame()
	width.Set(96)
	tt.Frame()
	tt.Advance(time.Second)
	if pending(tt) || !tt.HasText("Done") {
		t.Fatal("resize interrupted handoff")
	}
}

func TestMetricTooltipFallback(t *testing.T) {
	m := working.Metric{ID: "cost", Label: "Cost", Known: true, Value: "3", Compact: "~3", Unit: "ms", Tone: working.MetricToneDanger, Detail: "fallback", Missing: "unknown"}
	data := ui.NewSignal(m)
	tt := newWindow(t, func() {
		working.MetricStrip(func() []working.Metric { return []working.Metric{data.Get()} }, working.MetricStripOptions{IDs: []string{"cost"}})
	}, 600, 120)
	check := func(label, want string) {
		t.Helper()
		node := tt.MustAccessByRole(ui.RoleGroup, label)
		description := want
		if label == want {
			description = ""
		}
		if node.Description != description {
			t.Errorf("description %q, want %q", node.Description, description)
		}
		tt.MoveTo(node.Bounds.Center())
		tt.Advance(time.Second)
		if tip, ok := tt.AccessByRole(ui.RoleTooltip, want); !ok || tip.Offscreen {
			t.Errorf("missing metric tooltip %q", want)
		}
	}
	check("Cost ~3 ms", "Cost ~3 ms\nfallback")
	m.AlertNote = "reason"
	data.Set(m)
	tt.Frame()
	check("Cost ~3 ms", "Cost ~3 ms\nreason")
	m.Known = false
	data.Set(m)
	tt.Frame()
	check("Cost unknown", "Cost unknown")
}

func TestHitDisplayAndFill(t *testing.T) {
	render := func(value, compact, unit string, ids []string) *testkit.Harness {
		t.Helper()
		snap := working.MetricsSnapshot{Terminal: true, Metrics: []working.Metric{{
			ID: working.MetricIDHit, Label: "Hit", Known: true, Value: value, Compact: compact, Unit: unit,
		}}}
		tt := newWindow(t, func() {
			working.RoundMetrics(snapOf(snap), nil, working.MetricsOptions{IDs: []string{}, DetailIDs: ids})
		}, 640, 420, testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.MustClick("Details")
		tt.Frame()
		return tt
	}
	for _, ids := range [][]string{nil, {working.MetricIDHit}} {
		tt := render("0.85", "85%", "", ids)
		if !tt.HasText("85%") || tt.HasText("0.85") {
			t.Errorf("details %v show %v", ids, tt.Texts())
		}
	}
	// Same label and progress for a ratio and an explicitly formatted percentage.
	full := render("85%", "85%", "", nil).Image()
	ratio := render("0.85", "85%", "%", nil).Image()
	if !bytes.Equal(full.Pix, ratio.Pix) {
		t.Error("ratio and percentage rendered differently")
	}
	// The label is independent of the fill, even when the caller rounds it.
	other := render("0.1", "85%", "", nil)
	if !other.HasText("85%") || bytes.Equal(full.Pix, other.Image().Pix) {
		t.Error("progress must follow Value and text must follow Compact")
	}
	missing := render("", "85%", "", nil)
	if !missing.HasText("85%") || bytes.Equal(full.Pix, missing.Image().Pix) {
		t.Error("display text supplied a numeric progress value")
	}
}

func TestDetailGroupsFollowSelectionOrder(t *testing.T) {
	snap := working.MetricsSnapshot{Terminal: true, Metrics: []working.Metric{
		{ID: "b1", Group: "B", Label: "Second"},
		{ID: "a2", Group: "A", Label: "Third"},
		{ID: "a1", Group: "A", Label: "First"},
	}}
	tt := newWindow(t, func() {
		working.RoundMetrics(snapOf(snap), nil, working.MetricsOptions{DetailIDs: []string{"a1", "b1", "a2"}})
	}, 640, 500, testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.MustClick("Details")
	tt.Frame()
	var groups []string
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleList {
			groups = append(groups, node.Name)
		}
	}
	if strings.Join(groups, ",") != "A,B" || tt.MustFind("First").Y >= tt.MustFind("Third").Y || tt.MustFind("Third").Y >= tt.MustFind("Second").Y {
		t.Errorf("groups %v, rows %v", groups, tt.Texts())
	}
}
