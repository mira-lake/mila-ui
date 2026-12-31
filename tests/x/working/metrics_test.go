package working_test

import (
	"strings"
	"testing"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/speechbubble"
	"github.com/mira-lake/mila-ui/x/working"
)

func TestWorkingReadingAlignmentAndDetailGutter(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(dir.String(), func(t *testing.T) {
			ref := working.MetricsRef{Round: "4", Window: "readings"}
			snap := working.MetricsSnapshot{Ref: ref, Metrics: []working.Metric{
				{ID: "elapsed", Label: "Elapsed", Value: "3s", Known: true, Group: "Readings"},
				{ID: "speed", Label: "Speed", Value: "9", Unit: "Token/s", Known: true, Group: "Readings"},
			}}
			observe := func() working.BarData {
				return working.BarData{Visible: true, Status: "Ready", Snapshot: snap, Slot: ref}
			}
			data := ui.NewSignalFunc(observe(), nil)
			tt := newWindow(t, func() {
				th := theme.Theme(false)
				th.ScrollbarWidth = 14
				ui.Current().SetTheme(th)
				working.Bar(data.Get, working.BarOptions{})
			}, 640, 144, testkit.WithReduceMotion(true))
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
			data.Set(observe())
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
	detailMode := ui.NewSignal(0)
	detailChoices := [][]string{{"total", "speed", "unavailable"}, {}}
	tt := newWindow(t, func() {
		ui.DynamicOn(detailMode.Get, func(idx int) {
			working.Bar(barData(working.BarData{Visible: true, Status: "Ready", Snapshot: snapshot, Slot: ref}), working.BarOptions{
				MetricsOptions: working.MetricsOptions{IDs: []string{"elapsed"}, DetailIDs: detailChoices[idx]},
			})
		})
	}, 640, 320, testkit.WithReduceMotion(true))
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
	detailMode.Set(1)
	tt.Frame()
	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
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
	snapSig := ui.NewSignalFunc(s, nil)
	slotSig := ui.NewSignal(slot)
	view := func() {
		ui.Current().SetTheme(theme.Theme(true))
		ui.Column().Style(st.Size(st.Fill)).Children(func() {
			working.RoundMetrics(snapSig.Get, slotSig.Get, working.MetricsOptions{
				OnSettings: func(r working.MetricsRef, _ string) { called = r },
			})
		})
	}
	tt := newWindow(t, view, 390, 844)
	if _, ok := tt.Find("详情"); ok {
		t.Fatal("intermediate response settled")
	}
	s.Terminal = true
	snapSig.Set(s)
	tt.Frame()
	if err := tt.Click("详情"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find("0"); !ok {
		t.Fatal("true zero missing")
	}
	s.Metrics[0].Value = "1000"
	snapSig.Set(s)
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
	slotSig.Set(slot)
	tt.Frame()
	if _, ok := tt.Find("详情"); ok {
		t.Fatal("wrong window displayed")
	}
	slot = ref
	slotSig.Set(slot)
	s.Ref.Round = "5"
	snapSig.Set(s)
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
			var bar ui.Element
			observe := func() working.BarData {
				return working.BarData{Snapshot: s, Slot: ref, Visible: visible, Status: status}
			}
			data := ui.NewSignalFunc(observe(), nil)
			view := func() {
				ui.Current().SetTheme(theme.Theme(dark))
				ui.Column().Style(st.Size(st.Fill)).Children(func() {
					working.Bar(data.Get, working.BarOptions{MetricsOptions: working.MetricsOptions{IDs: ids}}).Ref(&bar)
					button.StyleButton(ui.Button("Host"), button.Style{})
				})
			}
			tt := newWindow(t, view, width, 844)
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
			tt.Scroll(ui.Point{X: 190, Y: 18}, 500, 0)
			tt.Frame()
			if _, hasScroll := tt.AccessByRole(ui.RoleScroll, ""); hasScroll {
				t.Fatal("WorkingBar unexpectedly mounted a horizontal scroll container")
			}
			status = "断线 · 末次"
			s.Metrics[1].Value = "1000"
			s.Metrics[1].Quality = "末次"
			data.Set(observe())
			tt.Frame()
			after, _ := tt.Find("详情")
			if before != after {
				t.Fatalf("detail moved: %v %v", before, after)
			}
			visible = false
			data.Set(observe())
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
		snapSig := ui.NewSignalFunc(snapshot, nil)
		view := func() {
			ui.Current().SetTheme(theme.Theme(true))
			ui.Column().Style(st.Size(st.Fill)).Children(func() {
				working.RoundMetrics(snapSig.Get, refOf(ref), working.MetricsOptions{
					Actions: func() { button.StyleButton(ui.Button("Copy"), button.Style{Size: button.Small}) },
				})
				ui.Text("After footer")
			})
		}
		tt := newWindow(t, view, width, 844)
		detail, _ := tt.Find("详情")
		copyRect, _ := tt.Find("Copy")
		after, _ := tt.Find("After footer")
		if detail.Y+detail.H/2 != copyRect.Y+copyRect.H/2 || after.Y != 36 {
			t.Fatalf("footer wrapped: detail %v copy %v after %v", detail, copyRect, after)
		}
		tt.Scroll(ui.Point{X: 180, Y: 18}, 900, 0)
		tt.Frame()
		next, _ := tt.Find("详情")
		if detail != next {
			t.Fatal("footer scroll moved detail")
		}
		snapshot.Metrics[0].Value = "Short"
		snapSig.Set(snapshot)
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
	scroll := ui.NewScrollState()
	tt := newWindow(t, func() {
		ui.Current().SetTheme(theme.Theme(true))
		ui.Row().Style(st.Width(st.Fill)).Children(func() {
			working.MetricStrip(metrics, working.MetricStripOptions{IDs: ids, Scroll: scroll})
		})
	}, 260, 60)
	if scroll.MaxX() <= 0 {
		t.Fatalf("standalone MetricStrip did not expose horizontal overflow: maxX=%v", scroll.MaxX())
	}
	tt.Scroll(ui.Point{X: 130, Y: 15}, 200, 0)
	tt.Frame()
	if scroll.X() <= 0 {
		t.Fatal("standalone MetricStrip did not scroll")
	}
}

func TestRoundMetricsToneHighlightAndPopoverDiagnostics(t *testing.T) {
	appearances := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"black", theme.AppearanceBlack},
	}
	for _, ap := range appearances {
		for _, tc := range []struct {
			name string
			tone working.MetricTone
			note string
		}{
			{"warning", working.MetricToneWarning, "Prev input 24.8k → cache read 4.5k · Clue: 42m idle gap"},
			{"danger", working.MetricToneDanger, "Prev input 24.8k → cache read 520 · Clue: model switched"},
		} {
			t.Run(ap.name+"/"+tc.name, func(t *testing.T) {
				ref := working.MetricsRef{Session: "s", Thread: "t", Round: "4", Window: "tone-" + ap.name + "-" + tc.name}
				snap := working.MetricsSnapshot{
					Ref:      ref,
					Terminal: true,
					Outcome:  "Completed",
					Metrics: []working.Metric{
						{ID: "model", Label: "Model", Value: "Pro", Known: true},
						{ID: "elapsed", Label: "Elapsed", Value: "1m 24s", Known: true},
						{ID: "hit", Label: "Cache hit", Value: "18.2", Unit: "%", Known: true, Tone: tc.tone, AlertNote: tc.note},
					},
				}
				copied := false
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: ap.mode})
				tt := newWindow(t, func() {
					ui.Current().SetTheme(app.Theme)
					ui.Column().Style(st.Size(st.Fill)).Children(func() {
						working.RoundMetrics(snapOf(snap), refOf(ref), working.MetricsOptions{
							Actions: func() {
								button.StyleButton(ui.Button("Copy"), button.Style{Size: button.Small, Variant: button.Quiet}).OnClick(func() { copied = true })
							},
						})
					})
				}, 780, 320)
				tt.SetLocale("en")
				tt.Frame()

				if err := tt.Click("Copy"); err != nil {
					t.Fatalf("left action click failed: %v", err)
				}
				if !copied {
					t.Fatal("left action callback did not fire")
				}
				hitGroup, ok := tt.AccessByRole(ui.RoleGroup, "Cache hit 18.2 %")
				if !ok || hitGroup.Bounds.W <= 0 {
					t.Fatalf("missing flagged hit reading: ok=%t bounds=%v", ok, hitGroup.Bounds)
				}
				detailBtn, ok := tt.AccessByRole(ui.RoleButton, "Details")
				if !ok || detailBtn.Bounds.W != 24 || detailBtn.Bounds.H != 24 {
					t.Fatalf("expected 24x24 icon Details button, got ok=%t bounds=%v", ok, detailBtn.Bounds)
				}
				tt.ClickAt(ui.Point{X: detailBtn.Bounds.X + detailBtn.Bounds.W/2, Y: detailBtn.Bounds.Y + detailBtn.Bounds.H/2})
				if !tt.HasText(tc.note) {
					t.Fatalf("details popover did not show diagnostic note %q", tc.note)
				}
				tt.Key(0, ui.KeyEscape)
				if tt.HasText(tc.note) {
					t.Fatal("Escape did not close details popover")
				}
			})
		}
	}
}

func TestRoundMetricsUnknownMetricNeverHighlights(t *testing.T) {
	ref := working.MetricsRef{Session: "s", Thread: "t", Round: "4", Window: "unknown-honest"}
	snap := working.MetricsSnapshot{
		Ref:      ref,
		Terminal: true,
		Outcome:  "Completed",
		Metrics: []working.Metric{
			{ID: "elapsed", Label: "Elapsed", Value: "1m 24s", Known: true},
			{
				ID: "hit", Label: "Cache hit", Known: false, Missing: "Unknown",
				Tone: working.MetricToneDanger, AlertNote: "Should not render for unknown",
			},
		},
	}
	tt := newWindow(t, func() {
		ui.Current().SetTheme(theme.Theme(true))
		ui.Column().Style(st.Size(st.Fill)).Children(func() {
			working.RoundMetrics(snapOf(snap), refOf(ref), working.MetricsOptions{})
		})
	}, 780, 320)
	tt.SetLocale("en")
	tt.Frame()

	hitGroup, ok := tt.AccessByRole(ui.RoleGroup, "Cache hit Unknown")
	if !ok {
		t.Fatal("unknown metric did not render its Missing placeholder")
	}
	// Unknown metrics render without the 22-DIP alert pill wrapper.
	if hitGroup.Bounds.H >= 22 {
		t.Fatalf("unknown metric unexpectedly rendered as alert pill: bounds=%v", hitGroup.Bounds)
	}
	detailBtn, ok := tt.AccessByRole(ui.RoleButton, "Details")
	if !ok {
		t.Fatal("missing Details icon button")
	}
	tt.ClickAt(ui.Point{X: detailBtn.Bounds.X + detailBtn.Bounds.W/2, Y: detailBtn.Bounds.Y + detailBtn.Bounds.H/2})
	if !tt.HasText("Unknown") {
		t.Fatal("details popover did not show Missing value")
	}
	if tt.HasText("Should not render for unknown") {
		t.Fatal("unknown metric rendered alert diagnostic note")
	}
}

func TestRoundMetricsNarrowPriorityKeepsAlertVisible(t *testing.T) {
	ref := working.MetricsRef{Session: "s", Thread: "t", Round: "4", Window: "narrow-390"}
	snap := working.MetricsSnapshot{
		Ref:      ref,
		Terminal: true,
		Outcome:  "Completed",
		Metrics: []working.Metric{
			{ID: "model", Label: "Model", Value: "Pro", Known: true},
			{ID: "thinking", Label: "Thinking", Value: "high", Known: true},
			{ID: "elapsed", Label: "Elapsed", Value: "1m 24s", Known: true},
			{ID: "total", Label: "Total", Value: "24.8k", Unit: "Token", Known: true},
			{ID: "speed", Label: "Speed", Value: "≈ 42", Unit: "Token/s", Known: true},
			{ID: "hit", Label: "Cache hit", Value: "18.2", Unit: "%", Known: true, Tone: working.MetricToneWarning, AlertNote: "Prev input 24.8k → cache read 4.5k"},
		},
	}
	builds := 0
	tt := newWindow(t, func() {
		builds++
		ui.Current().SetTheme(theme.Theme(true))
		ui.Column().Style(st.Size(st.Fill)).Children(func() {
			working.RoundMetrics(snapOf(snap), refOf(ref), working.MetricsOptions{
				Actions: func() {
					button.StyleButton(ui.Button("Copy"), button.Style{Size: button.Small, Variant: button.Quiet})
					button.StyleButton(ui.Button("Fork"), button.Style{Size: button.Small, Variant: button.Quiet})
				},
			})
			ui.Text("Below footer")
		})
	}, 390, 240)
	tt.SetLocale("en")
	tt.Frame()

	hitGroup, hasHit := tt.AccessByRole(ui.RoleGroup, "Cache hit 18.2 %")
	if !hasHit {
		t.Fatal("390px narrow footer dropped the flagged Warning cache hit reading")
	}
	copyRect, hasCopy := tt.Find("Copy")
	detailBtn, hasDetail := tt.AccessByRole(ui.RoleButton, "Details")
	belowRect, hasBelow := tt.Find("Below footer")
	if !hasCopy || !hasDetail || !hasBelow {
		t.Fatalf("missing footer landmarks: copy=%t detail=%t below=%t", hasCopy, hasDetail, hasBelow)
	}
	if belowRect.Y != 36 {
		t.Fatalf("narrow footer wrapped or changed height: below.Y=%v", belowRect.Y)
	}
	if hitGroup.Bounds.X < copyRect.X+copyRect.W || hitGroup.Bounds.X+hitGroup.Bounds.W > detailBtn.Bounds.X {
		t.Fatalf("flagged reading overlapped actions or details: copy=%v hit=%v detail=%v", copyRect, hitGroup.Bounds, detailBtn.Bounds)
	}
	settled := builds
	tt.Frame()
	if builds != settled || pending(tt) {
		t.Fatalf("settled narrow RoundMetrics kept scheduling frames: pending=%t", pending(tt))
	}
}

func TestRoundMetricsStructuredPopoverHierarchyAndClose(t *testing.T) {
	ref := working.MetricsRef{Session: "s", Thread: "t", Round: "4", Window: "structured"}
	snap := working.MetricsSnapshot{
		Ref:      ref,
		Terminal: true,
		Outcome:  "Completed",
		Source:   "sample_stream",
		Observed: "2026-11-12T19:00:00+08:00",
		Metrics: []working.Metric{
			{ID: "model", Label: "Model", Value: "Pro", Known: true},
			{ID: "thinking", Label: "Thinking", Value: "high", Known: true},
			{ID: "total", Label: "Total", Value: "24,800", Unit: "Token", Known: true},
			{ID: "elapsed", Label: "Elapsed", Value: "1m 24s", Known: true},
			{ID: "speed", Label: "Speed", Value: "≈ 42", Unit: "Token/s", Known: true},
			{ID: "input", Label: "Input", Value: "22,400", Unit: "Token", Known: true},
			{ID: "read", Label: "Cache read", Value: "4,510", Unit: "Token", Known: true},
			{ID: "output", Label: "Output", Value: "2,400", Unit: "Token", Known: true},
			{ID: "hit", Label: "Cache hit", Value: "18.2", Unit: "%", Known: true, Tone: working.MetricToneWarning, AlertNote: "Prev input 24.8k → cache read 4.5k"},
		},
	}
	tt := newWindow(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		ui.Column().Style(st.Size(st.Fill)).Children(func() {
			working.RoundMetrics(snapOf(snap), refOf(ref), working.MetricsOptions{})
		})
	}, 780, 520)
	tt.SetLocale("en")
	tt.Frame()

	detailBtn, ok := tt.AccessByRole(ui.RoleButton, "Details")
	if !ok {
		t.Fatal("missing Details button")
	}
	tt.ClickAt(ui.Point{X: detailBtn.Bounds.X + detailBtn.Bounds.W/2, Y: detailBtn.Bounds.Y + detailBtn.Bounds.H/2})
	for _, want := range []string{"Round 4", "Pro · high", "24,800", "1m 24s", "≈ 42", "Token breakdown", "Prev input 24.8k → cache read 4.5k"} {
		if !tt.HasText(want) {
			t.Fatalf("structured popover missing %q", want)
		}
	}
	if err := tt.Click("Close"); err != nil {
		t.Fatalf("popover close button failed: %v", err)
	}
	if tt.HasText("Token breakdown") {
		t.Fatal("popover remained open after clicking Close")
	}
}

func TestRoundMetricsSelectableActionPushesReadingsDownWithoutOverlap(t *testing.T) {
	ref := working.MetricsRef{Session: "s", Thread: "t", Round: "4", Window: "hover-push"}
	snap := working.MetricsSnapshot{
		Ref:      ref,
		Terminal: true,
		Outcome:  "Completed",
		Metrics: []working.Metric{
			{ID: "model", Label: "Model", Value: "Pro", Known: true},
			{ID: "elapsed", Label: "Elapsed", Value: "1m 24s", Known: true},
			{ID: "total", Label: "Total", Value: "24.8k", Unit: "Token", Known: true},
			{ID: "hit", Label: "Cache hit", Value: "18.2", Unit: "%", Known: true, Tone: working.MetricToneWarning},
		},
	}
	for _, reduced := range []bool{true, false} {
		name := "animated"
		if reduced {
			name = "reduced"
		}
		t.Run(name, func(t *testing.T) {
			tt := newWindow(t, func() {
				ui.Current().SetTheme(theme.Theme(false))
				ui.Column().Style(st.Size(st.Fill)).Children(func() {
					theme.WithReducedMotion(ui.NewSignal(reduced), func() {
						working.RoundMetrics(snapOf(snap), refOf(ref), working.MetricsOptions{
							Actions: func() {
								ui.Row().Style(st.Gap(4)).Children(func() {
									style := button.Style{Size: button.Small, Variant: button.Quiet, Selected: prop.False}
									button.ExpandingIconButton("Copy reply text", icons.Copy(), style)
									button.ExpandingIconButton("Fork from round", icons.GitFork(), style)
								})
							},
						})
					})
				})
			}, 420, 160)
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			hitBefore, ok := tt.AccessByRole(ui.RoleGroup, "Cache hit 18.2 %")
			if !ok {
				t.Fatal("missing hit reading before hover")
			}
			detailBefore, ok := tt.AccessByRole(ui.RoleButton, "Details")
			if !ok {
				t.Fatal("missing Details button before hover")
			}
			copyBtn, ok := tt.AccessByRole(ui.RoleButton, "Copy reply text")
			if !ok {
				t.Fatal("missing Copy expanding button")
			}
			copyCenter := copyBtn.Bounds.Y + copyBtn.Bounds.H/2
			detailCenter := detailBefore.Bounds.Y + detailBefore.Bounds.H/2
			if diff := copyCenter - detailCenter; diff < -0.5 || diff > 0.5 {
				t.Fatalf("expanding action not vertically centered with trailing detail: copy=%v detail=%v", copyBtn.Bounds, detailBefore.Bounds)
			}

			// Hover the expanding button so it widens; readings push downward without overlap.
			tt.MoveTo(ui.Point{X: copyBtn.Bounds.X + copyBtn.Bounds.W/2, Y: copyBtn.Bounds.Y + copyBtn.Bounds.H/2})
			if !reduced {
				tt.Advance(400 * time.Millisecond)
			}
			tt.Frame()

			copyExpanded, _ := tt.AccessByRole(ui.RoleButton, "Copy reply text")
			if copyExpanded.Bounds.W <= copyBtn.Bounds.W {
				t.Fatalf("expanding button did not widen on hover: before=%v after=%v", copyBtn.Bounds, copyExpanded.Bounds)
			}
			hitAfter, ok := tt.AccessByRole(ui.RoleGroup, "Cache hit 18.2 %")
			if !ok {
				t.Fatal("missing hit reading after hover push")
			}
			if hitAfter.Bounds.Y < copyExpanded.Bounds.Y+copyExpanded.Bounds.H {
				t.Fatalf("readings did not push below expanded action without overlap: copy=%v hit=%v (before=%v)", copyExpanded.Bounds, hitAfter.Bounds, hitBefore.Bounds)
			}
			detailAfter, ok := tt.AccessByRole(ui.RoleButton, "Details")
			if !ok || detailAfter.Bounds != detailBefore.Bounds {
				t.Fatalf("hovering left action shifted Details button: before=%v after=%v", detailBefore.Bounds, detailAfter.Bounds)
			}
			// Details button stays clickable even while a leading action is expanded.
			tt.ClickAt(ui.Point{X: detailAfter.Bounds.X + detailAfter.Bounds.W/2, Y: detailAfter.Bounds.Y + detailAfter.Bounds.H/2})
			if !tt.HasText("Round 4") {
				t.Fatal("Details button was blocked by expanded leading action")
			}
			tt.Key(0, ui.KeyEscape)
			tt.Frame()

			// Leaving hover collapses actions and returns readings to the single-line row.
			tt.MoveTo(ui.Point{X: 410, Y: 150})
			if !reduced {
				tt.Advance(600 * time.Millisecond)
			}
			tt.Frame()
			hitRestored, ok := tt.AccessByRole(ui.RoleGroup, "Cache hit 18.2 %")
			if !ok || hitRestored.Bounds.Y != hitBefore.Bounds.Y {
				t.Fatalf("readings did not return to resting row after hover exit: before=%v restored=%v", hitBefore.Bounds, hitRestored.Bounds)
			}
		})
	}
}

func TestRoundMetricsActionTransitions(t *testing.T) {
	ref := working.MetricsRef{Session: "s", Thread: "t", Round: "4", Window: "mid-frame"}
	snap := working.MetricsSnapshot{
		Ref:      ref,
		Terminal: true,
		Outcome:  "Completed",
		Metrics: []working.Metric{
			{ID: "model", Label: "Model", Value: "Pro", Known: true},
			{ID: "elapsed", Label: "Elapsed", Value: "1m 24s", Known: true},
			{ID: "hit", Label: "Cache hit", Value: "18.2", Unit: "%", Known: true, Tone: working.MetricToneWarning},
		},
	}

	t.Run("narrow intermediate frames never overlap actions", func(t *testing.T) {
		tt := newWindow(t, func() {
			ui.Current().SetTheme(theme.Theme(false))
			ui.Column().Style(st.Size(st.Fill)).Children(func() {
				working.RoundMetrics(snapOf(snap), refOf(ref), working.MetricsOptions{
					Actions: func() {
						ui.Row().Style(st.Gap(4)).Children(func() {
							style := button.Style{Size: button.Small, Variant: button.Quiet, Selected: prop.False}
							button.ExpandingIconButton("Copy reply text", icons.Copy(), style)
							button.ExpandingIconButton("Fork from round", icons.GitFork(), style)
						})
					},
				})
			})
		}, 290, 160)
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		copyBtn, ok := tt.AccessByRole(ui.RoleButton, "Copy reply text")
		if !ok {
			t.Fatal("missing Copy expanding button")
		}
		checkNoOverlap := func(stage string) {
			t.Helper()
			cNow, ok1 := tt.AccessByRole(ui.RoleButton, "Copy reply text")
			fNow, ok2 := tt.AccessByRole(ui.RoleButton, "Fork from round")
			hNow, ok3 := tt.AccessByRole(ui.RoleGroup, "Cache hit 18.2 %")
			if !ok1 || !ok2 || !ok3 {
				return
			}
			actionRight := max(cNow.Bounds.X+cNow.Bounds.W, fNow.Bounds.X+fNow.Bounds.W)
			actionBottom := max(cNow.Bounds.Y+cNow.Bounds.H, fNow.Bounds.Y+fNow.Bounds.H)
			if hNow.Bounds.Y < actionBottom-0.5 && hNow.Bounds.X < actionRight-0.5 {
				t.Fatalf("%s: reading overlapped expanded action: actionRight=%.1f actionBottom=%.1f reading=%v", stage, actionRight, actionBottom, hNow.Bounds)
			}
		}

		// Step across intermediate frames while expanding.
		tt.MoveTo(copyBtn.Bounds.Center())
		for i := range 15 {
			tt.Advance(20 * time.Millisecond)
			checkNoOverlap("expanding")
			_ = i
		}
		// Leave hover and re-enter mid-collapse to verify stale settle timer is cancelled, then step collapse.
		tt.MoveTo(ui.Point{X: 280, Y: 150})
		tt.Advance(40 * time.Millisecond)
		checkNoOverlap("leave-mid")
		tt.MoveTo(copyBtn.Bounds.Center())
		for range 12 {
			tt.Advance(20 * time.Millisecond)
			checkNoOverlap("reenter")
		}
		tt.MoveTo(ui.Point{X: 280, Y: 150})
		for range 30 {
			tt.Advance(20 * time.Millisecond)
			checkNoOverlap("collapsing")
		}
	})

	t.Run("translation label floats without moving readings", func(t *testing.T) {
		tt := newWindow(t, func() {
			ui.Current().SetTheme(theme.Theme(false))
			working.RoundMetrics(snapOf(snap), refOf(ref), working.MetricsOptions{
				Actions: func() {
					speechbubble.TranslationToggle(speechbubble.TranslationToggleOptions{
						ShowOriginalLabel: func() string { return "Read original" },
					})
				},
			})
		}, 340, 160)
		tt.Frame()
		toggle, ok := tt.AccessByRole(ui.RoleToggleButton, "Read original")
		if !ok {
			t.Fatal("missing translation toggle")
		}
		before, ok := tt.AccessByRole(ui.RoleGroup, "Cache hit 18.2 %")
		if !ok {
			t.Fatal("missing cache reading")
		}
		tt.MoveTo(toggle.Bounds.Center())
		tt.Advance(time.Second)
		labels := 0
		for _, text := range tt.Texts() {
			if text == "Read original" {
				labels++
			}
		}
		if _, tip := tt.AccessByRole(ui.RoleTooltip, "Read original"); tip || labels < 2 {
			t.Fatal("translation did not expand in place")
		}
		hit, ok := tt.AccessByRole(ui.RoleGroup, "Cache hit 18.2 %")
		if !ok || hit.Bounds != before.Bounds {
			t.Fatalf("translation label moved the reading: %v -> %v", before.Bounds, hit.Bounds)
		}
	})

	t.Run("CopyButton receipt floats after pointer exit", func(t *testing.T) {
		extra := ui.NewSignal(false)
		tt := newWindow(t, func() {
			ui.Current().SetTheme(theme.Theme(false))
			ui.Column().Style(st.Size(st.Fill)).Children(func() {
				working.RoundMetrics(snapOf(snap), refOf(ref), working.MetricsOptions{
					Actions: func() {
						ui.Row().Style(st.Gap(4)).Children(func() {
							style := button.Style{Size: button.Small, Variant: button.Quiet}
							button.CopyButton("Copy", func() string { return "reply text" }, button.CopyButtonOptions{
								Style:            style,
								FeedbackDuration: 1200 * time.Millisecond,
								ExpandLabel:      true,
							})
							button.ExpandingIconButton("Fork", icons.GitFork(), style)
							ui.Show(extra.Get, func() { button.IconButton("More", icons.Copy(), style) })
						})
					},
				})
			})
		}, 340, 160)
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		hitRest, ok := tt.AccessByRole(ui.RoleGroup, "Cache hit 18.2 %")
		if !ok {
			t.Fatal("missing hit reading at rest")
		}
		copyBtn, ok := tt.AccessByRole(ui.RoleButton, "Copy")
		if !ok {
			t.Fatal("missing CopyButton")
		}
		tt.MoveTo(copyBtn.Bounds.Center())
		tt.Advance(300 * time.Millisecond)
		tt.ClickAt(copyBtn.Bounds.Center())
		// Move pointer away and defocus while "Copied" receipt stays forced open.
		outside := ui.Point{X: hitRest.Bounds.X + hitRest.Bounds.W + 8, Y: hitRest.Bounds.Y + hitRest.Bounds.H + 40}
		tt.MoveTo(outside)
		tt.ClickAt(outside)
		tt.Advance(400 * time.Millisecond)
		tt.Frame()

		copyNow, ok := tt.AccessByRole(ui.RoleButton, "Copy")
		if !ok {
			t.Fatal("missing CopyButton during receipt")
		}
		hitDuringReceipt, ok := tt.AccessByRole(ui.RoleGroup, "Cache hit 18.2 %")
		if !ok {
			t.Fatal("missing hit reading during Copy receipt")
		}
		if copyNow.Bounds != copyBtn.Bounds || hitDuringReceipt.Bounds != hitRest.Bounds || !tt.HasExactText("Copied") {
			t.Fatalf("receipt after exit: copy %v -> %v, reading %v -> %v, text %v", copyBtn.Bounds, copyNow.Bounds, hitRest.Bounds, hitDuringReceipt.Bounds, tt.Texts())
		}

		// A new static action changes the resting width during the receipt.
		extra.Set(true)
		tt.Frame()
		tt.Advance(2500 * time.Millisecond)
		tt.Frame()
		hitAfter, ok := tt.AccessByRole(ui.RoleGroup, "Cache hit 18.2 %")
		if !ok || hitAfter.Bounds.Y != hitRest.Bounds.Y {
			t.Fatalf("readings did not return after CopyButton receipt ended: rest=%v after=%v", hitRest.Bounds, hitAfter.Bounds)
		}
	})
}

func TestRoundMetricsKeyCollisionAndOversizedAlertFallback(t *testing.T) {
	ref := working.MetricsRef{Session: "s", Thread: "t", Round: "4", Window: "edge"}
	snap := working.MetricsSnapshot{
		Ref:      ref,
		Terminal: true,
		Outcome:  "Completed",
		Metrics: []working.Metric{
			{ID: "round-outcome", Label: "Outcome", Value: "ok", Known: true},
			{ID: "danger", Label: "VeryLongAlertLabel", Value: strings.Repeat("9", 60), Known: true, Tone: working.MetricToneDanger},
			{ID: "hit", Label: "Hit", Value: "18%", Known: true, Tone: working.MetricToneWarning, AlertNote: "Cache drop"},
		},
	}
	tt := newWindow(t, func() {
		ui.Current().SetTheme(theme.Theme(true))
		ui.Column().Style(st.Size(st.Fill)).Children(func() {
			working.RoundMetrics(snapOf(snap), refOf(ref), working.MetricsOptions{
				IDs: []string{"round-outcome", "round-outcome", "danger", "hit"},
			})
		})
	}, 260, 120)
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Oversized danger pill should not starve a smaller fitting warning pill.
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Hit 18%"); !ok {
		t.Fatal("oversized danger pill starved fitting warning pill")
	}
}

func TestRoundMetricsReservesWiderRestingActions(t *testing.T) {
	width := float32(24)
	snap := working.MetricsSnapshot{Terminal: true, Outcome: "Completed"}
	widthValue := ui.NewSignal(width)
	tt := newWindow(t, func() {
		working.RoundMetrics(snapOf(snap), nil, working.MetricsOptions{Actions: func() { ui.Box().Style(st.Width(widthValue), st.Height(24)) }})
	}, 240, 80)
	tt.MoveTo(ui.Point{X: 230, Y: 70})
	for range 3 {
		tt.Frame()
	}
	if !tt.HasText("Completed") {
		t.Fatal("outcome missing before action width change")
	}
	width = 190
	widthValue.Set(width)
	for range 3 {
		tt.Frame()
	}
	if tt.HasText("Completed") {
		t.Fatal("outcome overlaps wider resting actions")
	}
}

func TestRoundMetricsActionWidthFallback(t *testing.T) {
	for _, tc := range []struct {
		name       string
		withButton bool
	}{
		{"unregistered", false},
		{"after-unmount", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			show := ui.NewSignal(tc.withButton)
			hover := ui.NewSignal(false)
			rest := ui.NewSignal(float32(28))
			wide := ui.NewSignal(float32(108))
			var custom ui.Element
			tt := newWindow(t, func() {
				working.RoundMetrics(snapOf(working.MetricsSnapshot{Terminal: true, Outcome: "Completed"}), nil, working.MetricsOptions{
					Actions: func() {
						custom = ui.ButtonBase().Label("Custom").OnHover(hover.Set).Style(st.Height(28), st.Width(func() float32 {
							if hover.Get() {
								return wide.Get()
							}
							return rest.Get()
						}))
						ui.Show(show, func() {
							button.ExpandingIconButton("Fork", icons.GitFork(), button.Style{Size: button.Small})
						})
					},
				})
			}, 420, 120)
			outside := ui.Point{X: 400, Y: 100}
			tt.MoveTo(outside)
			tt.Advance(theme.DurationNormal)
			reading := func() ui.Rect { return tt.MustFind("Completed") }
			base := reading()
			enter := func() {
				t.Helper()
				tt.MoveTo(custom.Bounds().Center())
				tt.Advance(2 * theme.DurationNormal)
				if custom.Bounds().W <= rest.Peek() {
					t.Fatal("custom action did not widen on hover")
				}
			}
			if tc.withButton {
				// While a reporting button is present, its state takes precedence.
				enter()
				if reading().Y != base.Y {
					t.Fatal("inferred expansion despite registered button")
				}
				tt.MoveTo(outside)
				show.Set(false)
				tt.Advance(2 * theme.DurationNormal)
			}

			enter()
			if got := reading(); got != base {
				t.Fatalf("reading moved despite spare room: %v -> %v", base, got)
			}
			tt.MoveTo(outside)
			tt.Advance(2 * theme.DurationNormal)
			// The same custom action now overlaps the resting reading.
			wide.Set(base.X + theme.SpaceInline)
			enter()
			if got := reading(); got.Y <= base.Y || got.Y < custom.Bounds().Y+custom.Bounds().H {
				t.Fatalf("wider action %v did not push reading %v below it: %v", custom.Bounds(), base, got)
			}
			tt.MoveTo(outside)
			tt.Advance(2 * theme.DurationNormal)
			if got := reading(); got != base {
				t.Fatalf("reading after hover = %v, want %v", got, base)
			}
			assertStopped(t, tt)

			// Static growth outside the settle window updates the baseline immediately.
			rest.Set(32)
			tt.Advance(2 * theme.DurationNormal)
			if got := reading(); got.Y != base.Y {
				t.Fatalf("static width growth pushed the reading: %v", got)
			}

			// A one-DIP change stays below the push threshold. Keep that
			// width on exit so the settle timer must adopt the new baseline.
			wide.Set(33)
			enter()
			rest.Set(33)
			tt.MoveTo(outside)
			if tt.Timers() == 0 {
				t.Fatal("missing settle timer after a small width change")
			}
			tt.Advance(2 * theme.DurationNormal)
			assertStopped(t, tt)
			wide.Set(34)
			enter()
			if got := reading(); got.Y != base.Y {
				t.Fatalf("one-DIP hover used the stale resting width: %v", got)
			}
			tt.MoveTo(outside)
			tt.Advance(2 * theme.DurationNormal)
			assertStopped(t, tt)
		})
	}
}

func TestRoundMetricsRefitsWhileSelectableActionHasFocus(t *testing.T) {
	snap := working.MetricsSnapshot{
		Terminal: true, Outcome: "Completed",
		Metrics: []working.Metric{
			{ID: "model", Label: "Model", Value: "Pro", Known: true},
			{ID: "elapsed", Label: "Elapsed", Value: "8s", Known: true},
		},
	}
	tt := newWindow(t, func() {
		working.RoundMetrics(snapOf(snap), nil, working.MetricsOptions{Actions: func() {
			button.ExpandingIconButton("Inspect response", icons.GitFork(), button.Style{Size: button.Small, Selected: prop.False})
		}})
	}, 720, 160)
	tt.SetLocale("en")
	tt.Frame()
	rest := tt.MustFind("Completed")
	if err := tt.Focus("Inspect response"); err != nil {
		t.Fatal(err)
	}
	for _, width := range []float32{720, 330, 720} {
		tt.Resize(width, 160)
		tt.Advance(time.Second)
		action, ok := tt.AccessByRole(ui.RoleButton, "Inspect response")
		if !ok || !tt.Focused("Inspect response") || action.Bounds.W <= action.Bounds.H {
			t.Fatalf("width %g lost expanded action: %+v", width, action)
		}
		got := tt.MustFind("Completed")
		if !action.Bounds.Intersect(got).Empty() || (width == 720 && got != rest) ||
			(width == 330 && got.Y < action.Bounds.Y+action.Bounds.H) {
			t.Fatalf("width %g: action %v, reading %v, resting %v", width, action.Bounds, got, rest)
		}
		assertStopped(t, tt)
	}
}

func TestRoundMetricsEmptyReadingsDoNotMove(t *testing.T) {
	hover := ui.NewSignal(false)
	var row, action ui.Element
	tt := newWindow(t, func() {
		ui.Column().Style(st.Size(st.Fill)).Children(func() {
			row = working.RoundMetrics(snapOf(working.MetricsSnapshot{Terminal: true}), nil, working.MetricsOptions{Actions: func() {
				action = ui.ButtonBase().Label("More").OnHover(hover.Set).Style(st.Height(28), st.Width(func() float32 {
					if hover.Get() {
						return 168
					}
					return 28
				}))
			}})
		})
	}, 200, 140)
	tt.MoveTo(ui.Point{X: 180, Y: 120})
	tt.Advance(time.Second)
	before := row.Bounds()
	tt.MoveTo(action.Bounds().Center())
	tt.Advance(time.Second)
	if action.Bounds().W <= 28 || row.Bounds().H != before.H {
		t.Fatalf("action %v, empty row changed from %v to %v", action.Bounds(), before, row.Bounds())
	}
}

func TestRoundMetricsSelectableActionReservesFixedNeighbors(t *testing.T) {
	var action, other ui.Element
	tt := newWindow(t, func() {
		working.RoundMetrics(snapOf(working.MetricsSnapshot{Terminal: true}), nil, working.MetricsOptions{Actions: func() {
			ui.Row().Style(st.Gap(12)).Children(func() {
				action = button.ExpandingIconButton("Inspect", icons.GitFork(), button.Style{Size: button.Small, Selected: prop.False})
				other = button.Button("More", button.Options{}).Style(st.Width(88), st.NoShrink(true))
			})
		}})
	}, 180, 160)
	tt.Advance(time.Second)
	base := action.Bounds()
	tt.MoveTo(base.Center())
	tt.Advance(time.Second)
	if action.Bounds() != base || other.Bounds().X+other.Bounds().W > 150 {
		t.Fatalf("fixed neighbor clipped: %v -> %v, neighbor %v", base, action.Bounds(), other.Bounds())
	}
	tt.Resize(400, 160)
	tt.Advance(time.Second)
	if action.Bounds().W <= base.W {
		t.Fatal("label did not recover when the row gained space")
	}
}

func TestRoundMetricsUnavailableHoverDoesNotLatch(t *testing.T) {
	var first, second ui.Element
	tt := newWindow(t, func() {
		working.RoundMetrics(snapOf(working.MetricsSnapshot{Terminal: true}), nil, working.MetricsOptions{Actions: func() {
			first = button.ExpandingIconButton("Inspect response", icons.Copy(), button.Style{Size: button.Small})
			second = button.ExpandingIconButton("Go", icons.GitFork(), button.Style{Size: button.Small})
		}})
	}, 132, 160)
	tt.Advance(time.Second)
	base := first.Bounds()
	tt.MoveTo(base.Center())
	tt.Advance(time.Second)
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, "Inspect response"); !ok || tip.Offscreen || first.Bounds() != base {
		t.Fatal("narrow row did not fall back to a tooltip")
	}
	next := second.Bounds()
	tt.MoveTo(next.Center())
	tt.Advance(time.Second)
	tt.Resize(500, 160)
	tt.Advance(time.Second)
	if first.Bounds() != base || second.Bounds() != next || tt.MustFind("Go").X < next.X+next.W || tt.MustFind("Inspect response") != base {
		t.Fatalf("unrevealed label stole the pointer after resize: first %v, second %v", first.Bounds(), second.Bounds())
	}
}

func TestRoundActionFocusRingClearsLeadingEdge(t *testing.T) {
	ref := working.MetricsRef{Round: "4", Window: "readings"}
	snap := working.MetricsSnapshot{Ref: ref, Terminal: true, Outcome: "Completed"}
	tt := newWindow(t, func() {
		ui.Column().Style(st.Size(st.Fill), st.Padding(20)).Children(func() {
			working.RoundMetrics(snapOf(snap), refOf(ref), working.MetricsOptions{Actions: func() {
				button.IconButton("Copy reply", icons.Copy(), button.Style{Size: button.Small, Variant: button.Quiet})
			}})
		})
	}, 360, 130)
	tt.Advance(time.Second)
	r, ok := tt.Find("Copy reply")
	if !ok {
		t.Fatal("missing copy action")
	}
	before := tt.Image()
	tt.Key(0, ui.KeyTab)
	tt.Advance(200 * time.Millisecond)
	if !tt.Focused("Copy reply") {
		t.Fatal("first action did not receive focus")
	}
	after := tt.Image()
	y := int(r.Center().Y)
	for x := int(r.X) - 6; x < int(r.X); x++ {
		if before.RGBAAt(x, y) != after.RGBAAt(x, y) {
			return
		}
	}
	t.Fatal("focus ring clipped at leading edge")
}
