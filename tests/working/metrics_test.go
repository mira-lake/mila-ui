package working_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/working"
	"strings"
	"testing"
)

func TestWorkingReadingAlignmentAndDetailGutter(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(dir.String(), func(t *testing.T) {
			ref := working.MetricsRef{Round: "4", Window: "readings"}
			snap := working.MetricsSnapshot{Ref: ref, Metrics: []working.Metric{
				{ID: "elapsed", Label: "Elapsed", Value: "3s", Known: true, Group: "Readings"},
				{ID: "speed", Label: "Speed", Value: "9", Unit: "Token/s", Known: true, Group: "Readings"},
			}}
			tt := ui.NewTester(func(c *ui.Context) {
				th := theme.Theme(false)
				th.ScrollbarWidth = 14
				c.SetTheme(th)
				working.WorkingBar(c, working.WorkingBarOptions{Visible: true, ReduceMotion: true, Status: "Ready",
					MetricsOptions: working.MetricsOptions{Snapshot: snap, Slot: ref}})
			}, 640, 144)
			tt.SetLocale("en")
			tt.SetDirection(dir)
			rect := func(label string) ui.Rect {
				t.Helper()
				r, ok := tt.Find(label)
				if !ok {
					t.Fatalf("missing %q", label)
				}
				return r
			}
			short, label := rect("9"), rect("Speed")
			snap.Metrics[1].Value = "100"
			tt.Frame()
			long, unit := rect("100"), rect("Token/s")
			start, previousStart := long.X, short.X
			labelGap, unitGap := long.X-label.X-label.W, unit.X-long.X-long.W
			if dir == ui.RightToLeft {
				start, previousStart = long.X+long.W, short.X+short.W
				labelGap, unitGap = label.X-start, long.X-unit.X-unit.W
			}
			if rect("Speed") != label || start != previousStart || long.W <= short.W ||
				labelGap != theme.SpaceMicro || unitGap != theme.SpaceMicro {
				t.Fatalf("reading anchors or spacing changed: label %v, short %v, long %v, unit %v", label, short, long, unit)
			}
			if err := tt.Click("Details"); err != nil {
				t.Fatal(err)
			}
			scroll, okScroll := tt.AccessByRole(ui.RoleScroll, "")
			list, okList := tt.AccessByRole(ui.RoleList, "Readings")
			if !okScroll || !okList || !tt.HasText("Round 4") {
				t.Fatal("missing English round details")
			}
			gap := scroll.Bounds.X + scroll.Bounds.W - list.Bounds.X - list.Bounds.W
			if dir == ui.RightToLeft {
				gap = list.Bounds.X - scroll.Bounds.X
			}
			if gap < 17 {
				t.Fatalf("list ends inside the 14-DIP scrollbar and its inset: gap %v", gap)
			}
		})
	}
}

func TestWorkingDetailsSelectionKeepsInlineReadings(t *testing.T) {
	ref := working.MetricsRef{Round: "4", Window: "readings"}
	snapshot := working.MetricsSnapshot{Ref: ref, Metrics: []working.Metric{
		{ID: "elapsed", Label: "Elapsed", Value: "3s", Known: true, Group: "Timing"},
		{ID: "total", Label: "Total", Value: "19", Known: true, Group: "Tokens"},
		{ID: "speed", Label: "Speed", Value: "9", Known: true, Group: "Timing"},
	}}
	detailIDs := []string{"total", "speed", "unavailable"}
	tt := ui.NewTester(func(c *ui.Context) {
		working.WorkingBar(c, working.WorkingBarOptions{Visible: true, ReduceMotion: true, Status: "Ready",
			MetricsOptions: working.MetricsOptions{Snapshot: snapshot, Slot: ref, IDs: []string{"elapsed"}, DetailIDs: detailIDs}})
	}, 640, 320)
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	tokens, hasTokens := tt.AccessByRole(ui.RoleList, "Tokens")
	timing, hasTiming := tt.AccessByRole(ui.RoleList, "Timing")
	_, hasElapsedDetail := tt.AccessByRole(ui.RoleListItem, "Elapsed")
	if !hasTokens || !hasTiming || tokens.Bounds.Y >= timing.Bounds.Y || hasElapsedDetail {
		t.Fatal("Details did not filter and order the snapshot groups")
	}
	detailIDs = []string{}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleList, "Tokens"); ok || !tt.HasText("Round 4") {
		t.Fatal("empty Details selection did not preserve only the round information")
	}
	tt.Key(0, ui.KeyEscape)
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Elapsed 3s"); !ok {
		t.Fatal("Details selection changed the inline readings")
	}
}

func TestMetricsEndSlotAndOriginalIdentity(t *testing.T) {
	ref := working.MetricsRef{Session: "s", Thread: "t", Round: "4", Window: "w"}
	s := working.MetricsSnapshot{Ref: ref, Metrics: []working.Metric{{ID: "total", Label: "Total", Known: true, Value: "0"}}}
	slot := ref
	called := working.MetricsRef{}
	view := func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Children(func() {
			working.RoundMetrics(c, working.MetricsOptions{Snapshot: s, Slot: slot, Settings: func(r working.MetricsRef, _ string) { called = r }})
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
			ref := working.MetricsRef{Round: "4", Window: "w"}
			s := working.MetricsSnapshot{Ref: ref}
			for _, id := range []string{"elapsed", "total", "speed", "input", "read", "write", "output", "reasoning"} {
				s.Metrics = append(s.Metrics, working.Metric{ID: id, Label: id, Known: true, Value: "999"})
			}
			ids := []string{"elapsed", "total", "speed", "input", "read", "write", "output", "reasoning"}
			visible := true
			status := "Working"
			var scroll ui.ScrollState
			var bar ui.Handle
			view := func(c *ui.Context) {
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).Fill().Children(func() {
					working.WorkingBar(c, working.WorkingBarOptions{MetricsOptions: working.MetricsOptions{Snapshot: s, Slot: ref, IDs: ids, Scroll: &scroll}, Visible: visible, Status: status}).Bind(&bar)
					button.StyleButton(c, ui.Button(c, "Host"), button.ButtonStyle{})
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
			} else {
				// Narrow WorkingBar hides overflowing groups whole rather than scrolling horizontally.
				if _, ok := tt.AccessByRole(ui.RoleGroup, "reasoning 999"); ok {
					t.Fatal("narrow WorkingBar did not hide overflowing tail group")
				}
				if _, ok := tt.AccessByRole(ui.RoleGroup, "elapsed 999"); !ok {
					t.Fatal("narrow WorkingBar dropped the first fitting group")
				}
			}
			host, _ := tt.Find("Host")
			tt.Scroll(190, 18, 500, 0)
			tt.Frame()
			if scroll.X != 0 {
				t.Fatalf("WorkingBar unexpectedly scrolled metrics horizontally: %v", scroll.X)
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
		ref := working.MetricsRef{Session: "s", Thread: "t", Round: "4", Window: "w"}
		snapshot := working.MetricsSnapshot{Ref: ref, Terminal: true, Metrics: []working.Metric{{ID: "model", Label: "Model", Known: true, Value: strings.Repeat("Long model ", 50)}, {ID: "speed", Label: "Speed", Known: true, Value: "≈ 42.2 Token/s"}}}
		view := func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Fill().Children(func() {
				working.RoundMetrics(c, working.MetricsOptions{Snapshot: snapshot, Slot: ref, Actions: func() { button.StyleButton(c, ui.Button(c, "Copy"), button.ButtonStyle{Size: button.Small}) }})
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

func TestStandaloneMetricStripRemainsScrollable(t *testing.T) {
	var metrics []working.Metric
	ids := []string{"elapsed", "total", "speed", "input", "read", "write", "output", "reasoning"}
	for _, id := range ids {
		metrics = append(metrics, working.Metric{ID: id, Label: id, Known: true, Value: "999"})
	}
	var scroll ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Row(c).FillWidth().Children(func() {
			working.MetricStrip(c, working.MetricStripOptions{Metrics: metrics, IDs: ids, Scroll: &scroll})
		})
	}, 260, 60)
	if scroll.MaxX <= 0 {
		t.Fatalf("standalone MetricStrip did not expose horizontal overflow: maxX=%v", scroll.MaxX)
	}
	tt.Scroll(130, 15, 200, 0)
	tt.Frame()
	if scroll.X <= 0 {
		t.Fatal("standalone MetricStrip did not scroll")
	}
}
