package mila

import (
	"github.com/egoist/mygo/ui"
	"strings"
	"testing"
)

func TestMetricsEndSlotAndOriginalIdentity(t *testing.T) {
	ref := MetricsRef{Session: "s", Thread: "t", Round: "4", Window: "w"}
	s := MetricsSnapshot{Ref: ref, Metrics: []Metric{{ID: "total", Label: "Total", Known: true, Value: "0"}}}
	slot := ref
	called := MetricsRef{}
	view := func(c *ui.Context) {
		c.SetTheme(Theme(true))
		ui.Column(c).Fill().Children(func() {
			RoundMetrics(c, MetricsOptions{Snapshot: s, Slot: slot, Settings: func(r MetricsRef, _ string) { called = r }})
		})
	}
	tt := ui.NewTester(view, 390, 844)
	if _, ok := tt.Find("详情"); ok {
		t.Fatal("intermediate response settled")
	}
	s.Terminal = true
	tt.Frame()
	if err := tt.Click("详情"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find("0"); !ok {
		t.Fatal("true zero missing")
	}
	s.Metrics[0].Value = "1000"
	tt.Frame()
	if _, ok := tt.Find("1000"); !ok {
		t.Fatal("update closed details")
	}
	if err := tt.Click("显示项目"); err != nil {
		t.Fatal(err)
	}
	if called != ref {
		t.Fatal("lost original identity")
	}
	slot.Window = "other"
	tt.Frame()
	if _, ok := tt.Find("详情"); ok {
		t.Fatal("wrong window displayed")
	}
	slot = ref
	s.Ref.Round = "5"
	tt.Frame()
	if _, ok := tt.Find("详情"); ok {
		t.Fatal("wrong round displayed")
	}
}

func TestWorkingGeometryAndHorizontalScroll(t *testing.T) {
	for _, width := range []int{390, 1280} {
		for _, dark := range []bool{true, false} {
			ref := MetricsRef{Round: "4", Window: "w"}
			s := MetricsSnapshot{Ref: ref}
			for _, id := range []string{"elapsed", "total", "speed", "input", "read", "write", "output", "reasoning"} {
				s.Metrics = append(s.Metrics, Metric{ID: id, Label: id, Known: true, Value: "999"})
			}
			ids := []string{"elapsed", "total", "speed", "input", "read", "write", "output", "reasoning"}
			visible := true
			status := "Working"
			var scroll ui.ScrollState
			var bar ui.Handle
			view := func(c *ui.Context) {
				c.SetTheme(Theme(dark))
				ui.Column(c).Fill().Children(func() {
					WorkingBar(c, WorkingBarOptions{MetricsOptions: MetricsOptions{Snapshot: s, Slot: ref, IDs: ids, Scroll: &scroll}, Visible: visible, Status: status}).Bind(&bar)
					StyleButton(c, ui.Button(c, "Host"), ButtonStyle{})
				})
			}
			tt := ui.NewTester(view, width, 844)
			before, _ := tt.Find("详情")
			if width == 1280 {
				tailGroup, ok := tt.AccessByRole(ui.RoleGroup, "reasoning 999")
				tail := tailGroup.Bounds
				detail, hasDetail := tt.AccessByRole(ui.RoleButton, "详情")
				if !ok || !hasDetail || detail.Bounds.X-(tail.X+tail.W) < 11 || detail.Bounds.X-(tail.X+tail.W) > 13 {
					t.Fatalf("readings did not align beside detail: tail=%v detail=%v", tail, detail.Bounds)
				}
			}
			host, _ := tt.Find("Host")
			tt.Scroll(190, 18, 500, 0)
			tt.Frame()
			if width == 390 && scroll.X <= 0 {
				t.Fatal("metric row did not scroll")
			}
			status = "断线 · 末次"
			s.Metrics[1].Value = "1000"
			s.Metrics[1].Quality = "末次"
			tt.Frame()
			after, _ := tt.Find("详情")
			if before != after {
				t.Fatalf("detail moved: %v %v", before, after)
			}
			visible = false
			tt.Frame()
			next, _ := tt.Find("Host")
			if host != next {
				t.Fatal("stop moved host action")
			}
			if _, ok := tt.Find("详情"); ok {
				t.Fatal("stopped working retains focus target")
			}
		}
	}
}

func TestRoundFooterNeverScrollsOrWraps(t *testing.T) {
	for _, width := range []int{390, 1280} {
		ref := MetricsRef{Session: "s", Thread: "t", Round: "4", Window: "w"}
		snapshot := MetricsSnapshot{Ref: ref, Terminal: true, Metrics: []Metric{{ID: "model", Label: "Model", Known: true, Value: strings.Repeat("Long model ", 50)}, {ID: "speed", Label: "Speed", Known: true, Value: "≈ 42.2 Token/s"}}}
		view := func(c *ui.Context) {
			c.SetTheme(Theme(true))
			ui.Column(c).Fill().Children(func() {
				RoundMetrics(c, MetricsOptions{Snapshot: snapshot, Slot: ref, Actions: func() { StyleButton(c, ui.Button(c, "Copy"), ButtonStyle{Size: Small}) }})
				ui.Text(c, "After footer")
			})
		}
		tt := ui.NewTester(view, width, 844)
		detail, _ := tt.Find("详情")
		copyRect, _ := tt.Find("Copy")
		after, _ := tt.Find("After footer")
		if detail.Y+detail.H/2 != copyRect.Y+copyRect.H/2 || after.Y != 36 {
			t.Fatalf("footer wrapped: detail %v copy %v after %v", detail, copyRect, after)
		}
		tt.Scroll(180, 18, 900, 0)
		tt.Frame()
		next, _ := tt.Find("详情")
		if detail != next {
			t.Fatal("footer scroll moved detail")
		}
		snapshot.Metrics[0].Value = "Short"
		tt.Frame()
		next, _ = tt.Find("详情")
		if detail != next {
			t.Fatal("summary update moved detail")
		}
	}
}
