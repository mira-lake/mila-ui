package working_test

import (
	"bytes"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/working"
)

func requireWorkingReadings(t testing.TB, tt *ui.Tester, want ...string) {
	t.Helper()
	var got []string
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleGroup && node.Name != "" {
			got = append(got, node.Name)
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("reading order = %q, want %q", got, want)
	}
}

func TestWorkingReadingFitAtExactWidths(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(dir.String(), func(t *testing.T) {
			const narrow, wide = 230, 800
			const status = "Waiting for observations"
			const first, second = "耗时 9 s", "总计 21"
			o := working.WorkingBarOptions{Visible: true, ReduceMotion: true, Status: status}
			o.Snapshot.Metrics = []working.Metric{
				{ID: "total", Label: "总计", Value: "21", Known: true},
				{ID: "elapsed", Label: "耗时", Value: "9", Unit: "s", Known: true},
			}
			clicks := 0
			o.Trailing = func(c *ui.Context) {
				ui.Button(c, "Pin").OnClick(func() { clicks++ })
			}
			width := float32(narrow)
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Width(width).Children(func() { working.WorkingBar(c, o) })
			}, wide, 280)
			tt.SetDirection(dir)
			tt.SetLocale("en")
			bounds := func(role ui.Role, name string) ui.Rect {
				t.Helper()
				node, ok := tt.AccessByRole(role, name)
				if !ok {
					t.Fatalf("missing %q at width %g", name, width)
				}
				return node.Bounds
			}
			requireWorkingReadings(t, tt)
			narrowStatus := bounds(ui.RoleStatus, status)
			narrowDetail := bounds(ui.RoleButton, "Details")
			if narrowDetail.W > 28 {
				t.Fatalf("narrow host did not compress Details to icon-only: %v", narrowDetail)
			}
			width = wide
			tt.Frame()
			requireWorkingReadings(t, tt, first, second)
			a, b := bounds(ui.RoleGroup, first), bounds(ui.RoleGroup, second)
			wideDetail := bounds(ui.RoleButton, "Details")
			if wideDetail.W < 51.5 {
				t.Fatalf("wide host did not restore full-text Details button: %v", wideDetail)
			}
			// At the narrow width the readings slot has collapsed (reclaiming its
			// 12-DIP gap), Details is compact icon-only, and the status has shrunk.
			// Restore full status, full Details, and readings gap to find the fixed
			// width needed alongside visible inline readings.
			fixed := narrow + (bounds(ui.RoleStatus, status).W - narrowStatus.W) + (wideDetail.W - narrowDetail.W) + 12
			one := fixed + a.W
			both := fixed + max(a.X+a.W, b.X+b.W) - min(a.X, b.X)
			for _, step := range []struct {
				width float32
				want  []string
			}{
				{both - 1, []string{first}}, {both, []string{first, second}},
				{one - 1, nil}, {one, []string{first}}, {wide, []string{first, second}}, {narrow, nil},
			} {
				width = step.width
				tt.Frame()
				requireWorkingReadings(t, tt, step.want...)
				if tt.FramePending() {
					t.Fatalf("resize to %g did not settle", width)
				}
			}
			tt.SetSize(narrow, 280)
			for _, label := range []string{"Details", "Pin"} {
				r := bounds(ui.RoleButton, label)
				if r.X < 0 || r.X+r.W > narrow {
					t.Fatalf("%q at %v falls outside the %d-DIP host", label, r, narrow)
				}
			}
			if err := tt.Click("Pin"); err != nil || clicks != 1 {
				t.Fatalf("trailing button at width %g: clicks=%d, err=%v", width, clicks, err)
			}
			if err := tt.Click("Details"); err != nil {
				t.Fatal(err)
			}
			if _, ok := tt.AccessByRole(ui.RoleListItem, "总计"); !ok {
				t.Fatal("Details omitted a hidden reading")
			}
		})
	}
}

func TestWorkingReadingsFollowSelectionAndRound(t *testing.T) {
	metrics := []working.Metric{
		{ID: "total", Label: "Total", Value: "21", Known: true},
		{ID: "elapsed", Label: "Elapsed", Value: "9.4", Compact: "9", Unit: "s", Known: true},
		{ID: "hit", Label: "Hit", Missing: "Pending"},
	}
	ref := working.MetricsRef{Round: "1"}
	var ids []string
	appearance := theme.Theme(false)
	window := func(name string) *ui.Tester {
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(appearance)
			slot := ref
			slot.Window = name
			working.WorkingBar(c, working.WorkingBarOptions{Visible: true, ReduceMotion: true, Status: "Ready",
				MetricsOptions: working.MetricsOptions{
					Slot: slot, Snapshot: working.MetricsSnapshot{Ref: slot, Metrics: metrics}, IDs: ids,
				}})
		}, 600, 320)
		tt.SetLocale("en")
		return tt
	}
	tt := window("main")
	requireWorkingReadings(t, tt, "Elapsed 9 s", "Total 21")
	ids = []string{}
	tt.Frame()
	requireWorkingReadings(t, tt)
	ids = []string{"absent"}
	tt.Frame()
	requireWorkingReadings(t, tt)
	ids = []string{"absent", "hit", "other", "elapsed"}
	tt.Frame()
	requireWorkingReadings(t, tt, "Hit Pending", "Elapsed 9 s")
	slices.Reverse(ids)
	metrics[1].Compact = strings.Repeat("9", 120)
	tt.Frame()
	requireWorkingReadings(t, tt)

	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	metrics[1].Value, metrics[1].Quality = "10.2", "Estimated"
	tt.Frame()
	if !tt.HasText("10.2 s") || !tt.HasText("Estimated") {
		t.Fatal("open Details did not update the hidden reading")
	}
	other := window("secondary")
	if other.HasText("10.2 s") {
		t.Fatal("Details opened in a second window")
	}
	ref.Round = "2"
	appearance = theme.Theme(true)
	appearance.Font = "monospace"
	metrics[1].Compact = "10"
	tt.Frame()
	requireWorkingReadings(t, tt, "Elapsed 10 s · Estimated", "Hit Pending")
	if tt.HasText("10.2 s") {
		t.Fatal("Details stayed open across rounds")
	}
	appearance = theme.Theme(false)
	appearance.Font = "serif"
	tt.Move(590, 310)
	tt.Frame()
	fresh := window("comparison")
	if !bytes.Equal(tt.Image().Pix, fresh.Image().Pix) {
		t.Fatal("readings after changing theme and font differ from a fresh window")
	}
	if err := tt.Click("Details"); err != nil || !tt.HasText("Round 2") {
		t.Fatalf("new round Details: %v", err)
	}
}

func TestWorkingReadingsWithLongSelection(t *testing.T) {
	var metrics []working.Metric
	var ids []string
	for i := range 128 {
		id := strconv.Itoa(i)
		metrics = append(metrics, working.Metric{ID: id, Label: "Reading " + id, Value: id, Known: true})
		ids = append(ids, id)
	}
	n := 3
	tt := ui.NewTester(func(c *ui.Context) {
		working.WorkingBar(c, working.WorkingBarOptions{Visible: true, ReduceMotion: true, Status: "Waiting for observations",
			MetricsOptions: working.MetricsOptions{Snapshot: working.MetricsSnapshot{Metrics: metrics[:n]}, IDs: ids[:n]}})
	}, 230, 60)
	requireWorkingReadings(t, tt)
	short := testing.AllocsPerRun(12, tt.Frame)
	n = len(ids)
	tt.Frame()
	requireWorkingReadings(t, tt)
	if long := testing.AllocsPerRun(12, tt.Frame); long > short+1 {
		t.Errorf("allocations per frame with %d readings: %.0f; with 3: %.0f", n, long, short)
	}
	for i := range ids {
		ids[i] = "removed-" + ids[i]
	}
	tt.SetSize(800, 60)
	requireWorkingReadings(t, tt)
	ids[n-2], ids[n-1] = "127", "0"
	tt.Frame()
	requireWorkingReadings(t, tt, "Reading 127 127", "Reading 0 0")
	metrics[n-1].ID = "replacement"
	tt.Frame()
	requireWorkingReadings(t, tt, "Reading 0 0")
}

func BenchmarkWorkingBarMissingReadings(b *testing.B) {
	metrics := make([]working.Metric, 512)
	missing := make([]string, len(metrics))
	for i := range metrics {
		metrics[i].ID = strconv.Itoa(i)
		missing[i] = "removed-" + metrics[i].ID
	}
	for _, n := range []int{3, len(missing)} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			o := working.WorkingBarOptions{Visible: true, ReduceMotion: true, Status: "Ready"}
			o.Snapshot.Metrics = metrics
			o.IDs = missing[:n]
			tt := ui.NewTester(func(c *ui.Context) { working.WorkingBar(c, o) }, 230, 60)
			tt.Frame()
			requireWorkingReadings(b, tt)
			b.ReportAllocs()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}

func TestWorkingBarNarrowCompressesDetailsBeforeTruncatingStatus(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(dir.String(), func(t *testing.T) {
			ref := working.MetricsRef{Round: "2", Window: "narrow-status-priority"}
			snap := working.MetricsSnapshot{
				Ref:      ref,
				Terminal: true,
				Outcome:  "Completed",
				Metrics: []working.Metric{
					{ID: "elapsed", Label: "Elapsed", Value: "1m 24s", Compact: "1m 24s", Known: true},
					{ID: "total", Label: "Total", Value: "24,800", Compact: "24.8k", Unit: "Token", Known: true},
				},
			}
			width := float32(336)
			builds := 0
			var measuredStatus, measuredDetail float32
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				c.SetTheme(theme.Theme(true))
				measuredStatus, _ = c.MeasureText(0, ui.Span{Text: "Completed", Size: theme.TokensOf(c).Typography.Body, Weight: 500})
				measuredDetail, _ = c.MeasureText(0, ui.Span{Text: "Details", Size: theme.TokensOf(c).Typography.Caption, Weight: 400})
				ui.Column(c).Width(width).Children(func() {
					working.WorkingBar(c, working.WorkingBarOptions{
						Visible:         true,
						Docked:          true,
						Execution:       working.ExecutionCompleted,
						AnimateActivity: false,
						ReduceMotion:    true,
						Trailing: func(c *ui.Context) {
							for _, item := range []struct {
								key string
								w   float32
							}{{"todos", 28}, {"goal", 58}, {"tasks", 48}} {
								c.Key(item.key)
								ui.ButtonBase(c).Size(item.w, 24).Label(item.key)
							}
						},
						MetricsOptions: working.MetricsOptions{
							Snapshot: snap,
							Slot:     ref,
							IDs:      []string{"elapsed", "total"},
						},
					})
				})
			}, 760, 260)
			tt.SetDirection(dir)
			tt.SetLocale("en")
			tt.Frame()

			if tt.FramePending() {
				t.Fatal("narrow WorkingBar did not settle")
			}
			status, ok := tt.AccessByRole(ui.RoleStatus, "Completed")
			if !ok {
				t.Fatal("missing Completed status")
			}
			detail, ok := tt.AccessByRole(ui.RoleButton, "Details")
			if !ok {
				t.Fatal("missing Details button")
			}
			if detail.Bounds.W < 23.5 || detail.Bounds.W > 28 {
				t.Fatalf("expected compact icon-only Details at 340 DIP with trailing icons, got %v", detail.Bounds)
			}
			if status.Bounds.W+0.5 < measuredStatus {
				t.Fatalf("Completed status clipped at narrow width: rendered %.1f < measured %.1f", status.Bounds.W, measuredStatus)
			}
			if status.Bounds.X < detail.Bounds.X+detail.Bounds.W && detail.Bounds.X < status.Bounds.X+status.Bounds.W {
				t.Fatalf("status %v overlapped compact Details %v", status.Bounds, detail.Bounds)
			}
			tt.ClickAt(detail.Bounds.X+detail.Bounds.W/2, detail.Bounds.Y+detail.Bounds.H/2)
			if !tt.HasText("24,800") {
				t.Fatal("compact Details button did not open metrics popover")
			}
			tt.Key(0, ui.KeyEscape)
			tt.Move(0, 0)
			tt.Frame()

			// Widening restores full-text Details sized without clipping "Details" and settles cleanly.
			builds = 0
			width = 720
			tt.Frame()
			if tt.FramePending() || builds > 2 {
				t.Fatalf("widening did not settle cleanly: pending=%v builds=%d", tt.FramePending(), builds)
			}
			wideDetail, ok := tt.AccessByRole(ui.RoleButton, "Details")
			if !ok {
				t.Fatal("missing wide Details button")
			}
			if wideDetail.Bounds.W < measuredDetail+12 {
				t.Fatalf("wide Details button too narrow for full label: got %.1f, measured label %.1f", wideDetail.Bounds.W, measuredDetail)
			}
		})
	}
}
