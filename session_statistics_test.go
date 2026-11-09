package mila

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestSessionStatisticsIsolationAndSettings(t *testing.T) {
	a := SessionStatisticsRef{Session: "a", Window: "w", Scope: "main", Source: "source"}
	b := a
	b.Session = "b"
	states := map[SessionStatisticsRef]*SessionStatisticsState{a: NewSessionStatisticsState(a), b: NewSessionStatisticsState(b)}
	slot := a
	snapshot := SessionStatisticsSnapshot{Ref: a, Coverage: "main only", Quality: "partial · last", Metrics: []Metric{{ID: "round", Known: true, Value: "0"}, {ID: "total", Known: true, Value: "9876543210"}, {ID: "cost", Known: false, Missing: "not supplied"}}}
	var ids []string
	var called SessionStatisticsRef
	location := ""
	capable := true
	view := func(c *ui.Context) {
		c.SetTheme(Theme(true))
		ui.Column(c).Fill().Children(func() {
			var settings func(SessionStatisticsRef, string)
			if capable {
				settings = func(ref SessionStatisticsRef, l string) { called = ref; location = l }
			}
			SessionStatistics(c, SessionStatisticsOptions{Slot: slot, State: states[slot], Snapshot: snapshot, IDs: ids, Settings: settings})
		})
	}
	tt := ui.NewTester(view, 390, 844)
	if _, ok := tt.Find("0"); !ok {
		t.Fatal("lost explicit zero")
	}
	if _, ok := tt.Find("9876543210"); !ok {
		t.Fatal("lost exact string")
	}
	if _, ok := tt.Find("缓存读取"); ok {
		t.Fatal("default includes extra metric")
	}
	must := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	must("会话统计")
	if states[a].Expanded {
		t.Fatal("disclosure failed")
	}
	snapshot.Metrics[1].Value = "10000000000"
	tt.Frame()
	if states[a].Expanded {
		t.Fatal("update reset reading state")
	}
	if _, ok := tt.Find("累计Token 10000000000"); !ok {
		t.Fatal("collapsed total missing")
	}
	slot = b
	tt.Frame()
	if !states[b].Expanded {
		t.Fatal("new session did not default open")
	}
	if _, ok := tt.Find("10000000000"); ok {
		t.Fatal("other session data leaked")
	}
	if _, ok := tt.Find("未知"); !ok {
		t.Fatal("mismatched snapshot not unknown")
	}
	must("显示项目")
	if called != b || location != "session" {
		t.Fatal("settings lost original scope")
	}
	slot = a
	tt.Frame()
	if states[a].Expanded {
		t.Fatal("return lost collapsed state")
	}
	ids = []string{}
	tt.Frame()
	must("显示项目")
	if _, ok := tt.Find("累计Token 10000000000"); ok {
		t.Fatal("all off retained total")
	}
	capable = false
	tt.Frame()
	if _, ok := tt.Find("显示项目"); ok {
		t.Fatal("nil capability has fake action")
	}
}

func TestSessionStatisticsAllFieldsAndReadingPosition(t *testing.T) {
	for _, width := range []int{390, 1280} {
		for _, dark := range []bool{false, true} {
			ref := SessionStatisticsRef{Session: "a", Window: "w", Scope: "child", Source: "s"}
			st := NewSessionStatisticsState(ref)
			snapshot := SessionStatisticsSnapshot{Ref: ref, Coverage: "child only", Quality: "partial · last"}
			ids := []string{}
			for _, f := range sessionStatisticFields {
				ids = append(ids, f.id)
				snapshot.Metrics = append(snapshot.Metrics, Metric{ID: f.id, Label: f.label, Known: true, Value: "0", Source: "provided", Quality: "estimated"})
			}
			view := func(c *ui.Context) {
				c.SetTheme(Theme(dark))
				ui.Column(c).Fill().Children(func() {
					SessionStatistics(c, SessionStatisticsOptions{Slot: ref, Snapshot: snapshot, State: st, IDs: ids})
				})
			}
			tt := ui.NewTester(view, width, 844)
			for _, f := range sessionStatisticFields {
				if _, ok := tt.Find(f.label); !ok {
					t.Fatalf("missing field %s", f.id)
				}
			}
			tt.Scroll(100, 180, 0, 180)
			tt.Frame()
			if st.Scroll.Y <= 0 {
				t.Fatal("card body did not scroll")
			}
			y := st.Scroll.Y
			snapshot.Metrics[0].Value = "1"
			tt.Frame()
			if st.Scroll.Y != y {
				t.Fatal("update reset scroll")
			}
			st.Expanded = false
			tt.Frame()
			st.Expanded = true
			tt.Frame()
			if st.Scroll.Y != y {
				t.Fatal("fold reset scroll")
			}
		}
	}
}

func TestSessionStatisticsSelectionOrderAndEmptySnapshot(t *testing.T) {
	ref := SessionStatisticsRef{Session: "s", Window: "w", Scope: "auxiliary", Source: "provided"}
	st := NewSessionStatisticsState(ref)
	ids := []string{"output", "round", "total"}
	snapshot := SessionStatisticsSnapshot{Ref: ref, Metrics: []Metric{{ID: "output", Known: true, Value: "3"}, {ID: "round", Known: true, Value: "2"}, {ID: "total", Known: true, Value: "7"}}}
	view := func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			SessionStatistics(c, SessionStatisticsOptions{Slot: ref, Snapshot: snapshot, State: st, IDs: ids})
		})
	}
	tt := ui.NewTester(view, 390, 844)
	output, _ := tt.Find("总输出")
	round, _ := tt.Find("累计轮次")
	total, _ := tt.Find("累计Token")
	if !(output.Y < round.Y && round.Y < total.Y) {
		t.Fatal("caller order ignored")
	}
	st.Expanded = false
	ids = []string{"output", "total"}
	tt.Frame()
	if _, ok := tt.Find("累计轮次 2"); ok {
		t.Fatal("disabled round reappeared in collapse")
	}
	if _, ok := tt.Find("总输出 3"); ok {
		t.Fatal("non-summary metric appeared in collapse")
	}
	if _, ok := tt.Find("累计Token 7"); !ok {
		t.Fatal("enabled total missing")
	}
	snapshot = SessionStatisticsSnapshot{}
	tt.Frame()
	if _, ok := tt.Find("累计Token 7"); ok {
		t.Fatal("empty snapshot retained prior value")
	}
	if _, ok := tt.Find("累计Token 未知"); !ok {
		t.Fatal("empty snapshot missing unknown")
	}
}
