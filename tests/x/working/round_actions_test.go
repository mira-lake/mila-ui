package working_test

import (
	"bytes"
	"maps"
	"sort"
	"testing"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/working"
)

type roundActionLabels struct {
	locale, copyLabel, forkLabel, copied, details, outcome string
	labels                                                 [6]string
}

func TestRoundMetricsFloatingActions(t *testing.T) {
	for _, tc := range []roundActionLabels{
		{"en", "Copy reply", "Fork from here", "Copied", "Details", "Completed",
			[6]string{"Model", "Reasoning effort", "Elapsed", "Total", "Output speed", "Cache hit rate"}},
		{"zh-Hans", "复制回复", "从本轮分支", "已复制", "详情", "已完成",
			[6]string{"模型", "思考", "耗时", "总计", "输出速度", "缓存命中"}},
	} {
		t.Run(tc.locale, func(t *testing.T) { testRoundActions(t, tc, false) })
		t.Run(tc.locale+"/reduced", func(t *testing.T) { testRoundActions(t, tc, true) })
	}
}

func testRoundActions(t *testing.T, tc roundActionLabels, reduced bool) {
	snap := working.MetricsSnapshot{Terminal: true, Outcome: tc.outcome, Metrics: []working.Metric{
		{ID: "model", Label: tc.labels[0], Value: "Sol", Known: true},
		{ID: "thinking", Label: tc.labels[1], Value: "high", Known: true},
		{ID: "elapsed", Label: tc.labels[2], Value: "1m 24s", Known: true},
		{ID: "total", Label: tc.labels[3], Value: "24.8k", Unit: "Token", Known: true},
		{ID: "speed", Label: tc.labels[4], Value: "42", Unit: "Token/s", Known: true},
		{ID: "hit", Label: tc.labels[5], Value: "85.7", Unit: "%", Known: true},
	}}
	var row, copyBtn, fork ui.Element
	tt := newWindow(t, func() {
		ui.Column().Style(st.Size(st.Fill)).Children(func() {
			row = working.RoundMetrics(snapOf(snap), nil, working.MetricsOptions{Actions: func() {
				look := button.Style{Size: button.Small, Variant: button.Quiet}
				copyBtn = button.CopyButton(tc.copyLabel, "Reply", button.CopyButtonOptions{Style: look, ExpandLabel: true})
				fork = button.ExpandingIconButton(tc.forkLabel, icons.GitFork(), look)
			}})
		})
	}, 1200, 160, testkit.WithReduceMotion(reduced))
	tt.SetLocale(tc.locale)
	outside := ui.Point{X: 20, Y: 120}
	tt.MoveTo(outside)
	readings := func() map[string]ui.Rect {
		rects := make(map[string]ui.Rect)
		if r, ok := tt.Find(tc.outcome); ok {
			rects[tc.outcome] = r
		}
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleGroup && !a.Offscreen && a.Name != "" {
				rects[a.Name] = a.Bounds
			}
		}
		return rects
	}
	resize := func(width int) {
		tt.Resize(float32(width), 160)
		tt.Frame()
	}
	// Locate the first complete line with the active font and locale.
	fit := sort.Search(1200, func(w int) bool {
		resize(w)
		return len(readings()) == 7
	})
	var overText []byte
	for _, width := range []int{fit, fit + 240, fit - 1} {
		resize(width)
		before := readings()
		want := 7
		if width < fit {
			want--
		}
		if len(before) != want {
			t.Fatalf("width %d: want %d readings, got %v", width, want, before)
		}
		base, first, second := row.Bounds(), copyBtn.Bounds(), fork.Bounds()
		outcome := before[tc.outcome]
		rest := encodeSubImage(t, tt.Image(), outcome)
		detail := tt.MustFind(tc.details)
		check := func(stage string) {
			t.Helper()
			if got := readings(); !maps.Equal(got, before) || row.Bounds() != base ||
				copyBtn.Bounds() != first || fork.Bounds() != second || tt.MustFind(tc.details) != detail {
				t.Fatalf("width %d %s: readings %v -> %v, row %v -> %v, actions %v %v -> %v %v",
					width, stage, before, got, base, row.Bounds(), first, second, copyBtn.Bounds(), fork.Bounds())
			}
		}
		checkRestored := func(stage string) {
			t.Helper()
			check(stage)
			if !bytes.Equal(rest, encodeSubImage(t, tt.Image(), outcome)) {
				t.Fatalf("outcome was not restored after %s", stage)
			}
		}
		caption := func(label string, icon ui.Rect) {
			t.Helper()
			check(label)
			tt.Advance(400 * time.Millisecond)
			check(label)
			r := tt.MustFind(label)
			if _, tip := tt.AccessByRole(ui.RoleTooltip, label); tip || r.X < icon.X+icon.W || r.Empty() {
				t.Fatalf("width %d: missing floating %q beside %v, got %v", width, label, icon, r)
			}
		}
		tt.MoveTo(first.Center())
		caption(tc.copyLabel, first)
		tt.MoveTo(second.Center())
		caption(tc.forkLabel, second)
		// The same caption should paint identically over empty space and text.
		label := tt.MustFind(tc.forkLabel)
		switch {
		case width == fit:
			if label.Intersect(outcome).Empty() {
				t.Fatalf("expected label %v to overlap outcome %v", label, outcome)
			}
			overText = encodeSubImage(t, tt.Image(), label)
		case width > fit:
			if !bytes.Equal(overText, encodeSubImage(t, tt.Image(), label)) {
				t.Fatal("underlying outcome showed through the fork label")
			}
		}
		tt.ClickAt(first.Center())
		caption(tc.copied, first)
		tt.Advance(3 * time.Second)
		caption(tc.copyLabel, first)
		if tt.HasText(tc.copied) {
			t.Fatal("stale receipt")
		}
		tt.MoveTo(outside)
		check("leave")
		tt.Advance(time.Second)
		checkRestored("pointer exit")
		tab := func(label string, icon ui.Rect) {
			t.Helper()
			tt.Key(0, ui.KeyTab)
			if !tt.Focused(label) {
				t.Fatalf("Tab did not focus %q", label)
			}
			caption(label, icon)
		}
		tab(tc.copyLabel, first)
		tab(tc.forkLabel, second)
		tt.ClickAt(outside)
		tt.Advance(time.Second)
		checkRestored("blur")
		assertStopped(t, tt)
	}
}

func TestRoundMetricsDangerLabelCoversReading(t *testing.T) {
	testkit.ForEachMode(t, func(t *testing.T, mode theme.AppearanceMode) {
		const label = "Delete reply"
		outcome := ui.NewSignal("Completed")
		tt := testkit.NewCanvas(t, func() {
			working.RoundMetrics(func() working.MetricsSnapshot {
				return working.MetricsSnapshot{Terminal: true, Outcome: outcome.Get()}
			}, nil, working.MetricsOptions{Actions: func() {
				button.ExpandingIconButton(label, icons.Trash(), button.Style{Size: button.Small, Variant: button.Danger})
			}})
		}, testkit.WithSize(160, 80), testkit.WithMode(mode), testkit.WithReduceMotion(true))
		tt.Frame()
		tt.MoveTo(tt.MustFind(label).Center())
		tt.Advance(time.Second)
		caption := tt.MustFind(label)
		if caption.Intersect(tt.MustFind("Completed")).Empty() {
			t.Fatal("expected the floating label to cover the outcome")
		}
		overText := encodeSubImage(t, tt.Image(), caption)
		outcome.Set("")
		tt.Frame()
		if !bytes.Equal(overText, encodeSubImage(t, tt.Image(), caption)) {
			t.Fatal("outcome showed through the danger label")
		}
	})
}
