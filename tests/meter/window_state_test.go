package meter_test

import (
	"image/color"
	"math"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	meterui "github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func windowCellSamples(tt *ui.Tester, first, second ui.Rect) (out [200]color.RGBA) {
	img := tt.Image()
	step := second.X - first.X
	for i := range out {
		x := int(first.X + float32(i%20)*step + first.W/2)
		y := int(first.Y + float32(i/20)*step + first.H/2)
		out[i] = img.RGBAAt(x, y)
	}
	return out
}

func TestContextWindowInterruptedMapKeepsPaintedColors(t *testing.T) {
	v := windowSnapshot(false)
	o := windowOptions(nil)
	tt := windowTester(&v, &o)
	m, ok := tt.AccessByRole(ui.RoleMeter, "")
	if !ok {
		t.Fatal("missing occupancy map")
	}
	row := windowGridRow(t, tt, m.Bounds, 1)
	v = windowSnapshot(true)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	before := windowCellSamples(tt, row[0], row[1])
	// A second balanced update takes over at the same instant, without changing
	// most target cells. Its first frame must start at what was actually painted.
	v.Used.Amount += 1000
	v.Remaining.Amount -= 1000
	v.Categories[5].Value.Amount += 1000
	tt.Frame()
	after := windowCellSamples(tt, row[0], row[1])
	for i := range before {
		if after[i] != before[i] {
			t.Errorf("cell %d jumped on interruption: %v -> %v", i, before[i], after[i])
			break
		}
	}
	tt.Advance(time.Second)
	if !tt.HasText("123.0k") || !tt.HasText("324.0k 可用") || tt.FramePending() {
		t.Fatal("interrupted update did not settle at the new balanced snapshot")
	}
}

func TestContextWindowCompactionTargetsOnlyKnownPrefixes(t *testing.T) {
	v := windowSnapshot(false)
	o := windowOptions(nil)
	tt := windowTester(&v, &o)
	m, ok := tt.AccessByRole(ui.RoleMeter, "")
	if !ok {
		t.Fatal("missing occupancy map")
	}
	row := windowGridRow(t, tt, m.Bounds, 1)
	before := windowCellSamples(tt, row[0], row[1])
	o.Compaction = meterui.ContextCompaction{
		ID: "prefix-request", Phase: meterui.ContextCompactionRunning,
		Targets: []meterui.ContextCompactionTarget{
			{CategoryID: "messages", Amount: 20000},
			{CategoryID: "files", Amount: 21201},
			{CategoryID: "system", Amount: -1},
			{CategoryID: "tools", Amount: math.NaN()},
			{CategoryID: "skills", Amount: math.Inf(1)},
			{CategoryID: "summary", Amount: 1},
			{CategoryID: "absent", Amount: 20000},
		},
	}
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	after := windowCellSamples(tt, row[0], row[1])
	for i := range before {
		// Messages starts at 61,400. Cells sample the middle of each
		// 2,375-unit interval; only its first 20,000 units may shimmer.
		at := (float64(i) + .5) * 2375
		wantChanged := at >= 61400 && at < 81400
		if changed := after[i] != before[i]; changed != wantChanged {
			t.Errorf("cell %d at %.0f changed=%t, want %t", i, at, changed, wantChanged)
		}
	}
	// Independent observations remain host-controlled during a running request.
	v = windowSnapshot(true)
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText("122.0k") || !tt.HasText("325.0k 可用") || o.Compaction.Phase != meterui.ContextCompactionRunning {
		t.Fatal("running compaction blocked an independent snapshot or advanced itself")
	}
	o.ReduceMotion = true
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("instance reduced motion retained the running paint loop")
	}
}

func TestContextWindowCurrentCallbackAndExplicitRelease(t *testing.T) {
	v := windowSnapshot(false)
	o := windowOptions(nil)
	oldCalls, calls := 0, 0
	o.OnCompact = func() { oldCalls++ }
	tt := windowTester(&v, &o)
	o.OnCompact = func() {
		calls++
		o.Compaction = meterui.ContextCompaction{ID: "current", Phase: meterui.ContextCompactionRunning}
	}
	tt.Frame()
	if err := tt.Click("压缩上下文"); err != nil {
		t.Fatal(err)
	}
	busy, ok := tt.AccessByRole(ui.RoleButton, "正在生成摘要")
	if !ok || !busy.Disabled {
		t.Fatal("expected a disabled running action")
	}
	for range 3 {
		tt.ClickAt(busy.Bounds.X+busy.Bounds.W/2, busy.Bounds.Y+busy.Bounds.H/2)
		tt.Key(0, ui.KeySpace)
	}
	if oldCalls != 0 || calls != 1 {
		t.Fatalf("stale or repeated action: old=%d current=%d", oldCalls, calls)
	}
	v = windowSnapshot(true)
	o.Compaction.Phase = meterui.ContextCompactionDone
	for _, release := range []meterui.ContextAmount{
		{}, {Known: true, Amount: -1}, {Known: true, Amount: math.NaN()}, {Known: true, Amount: math.Inf(1)},
	} {
		o.Compaction.Released = release
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleStatus, "上下文已整理"); !ok {
			t.Fatalf("invalid/unknown release inferred savings: %+v", release)
		}
	}
	o.Compaction.Released = meterui.ContextAmount{Known: true, Text: "none", Quality: "="}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleStatus, "已释放 = none"); !ok {
		t.Fatal("explicit zero release lost host formatting or quality")
	}
}

func TestContextWindowCategoryAndFileIdentityAcrossReplacement(t *testing.T) {
	v := windowSnapshot(false)
	original := slices.Clone(v.Categories)
	open := true
	o := windowOptions(&open)
	tt := windowTester(&v, &o)
	if err := tt.Click("Files, 21.2k, 4.5%"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if err := tt.Click("Messages, 257.0k, 54.1%"); err != nil {
		t.Fatal(err)
	}
	tt.Move(480, 880)
	if !reflect.DeepEqual(v.Categories, original) {
		t.Fatal("inspection mutated caller-owned categories")
	}
	slices.Reverse(v.Categories)
	v.Categories[0].Name = "Recent messages"
	v.Categories[0].Value.Amount += 1000
	v.Used.Amount += 1000
	v.Remaining.Amount -= 1000
	tt.Frame()
	if !tt.Focused("Recent messages, 258.0k, 54.3%") || !tt.HasText("Recent messages · 258.0k") {
		t.Fatal("replacement/reorder lost original category focus or inspected stale values")
	}
	// Removing a pinned category must not pin its successor.
	v.Categories = []meterui.ContextCategory{{ID: "replacement", Name: "Replacement", Value: v.Used}}
	tt.Frame()
	tt.Advance(time.Second)
	replacement, ok := tt.Access("Replacement, 319.4k, 67.2%")
	if !ok || replacement.Checked || tt.HasText("Recent messages · 258.0k") {
		t.Fatal("removed IDs leaked inspection")
	}
	open = false
	tt.Frame()
	tt.Advance(time.Second)
	open = true
	v = windowSnapshot(false)
	tt.Frame()
	tt.Advance(time.Second)
	if row, ok := tt.AccessByRole(ui.RoleToggleButton, "Files, 21.2k, 4.5%"); !ok || row.Checked {
		t.Fatal("reopening restored stale category inspection")
	}
}

func sameCellColor(got color.RGBA, want ui.Color, composited bool) bool {
	tolerance := 0
	if composited {
		tolerance = 1
	}
	r, g, b := int(got.R)-int(want.R), int(got.G)-int(want.G), int(got.B)-int(want.B)
	return got.A == want.A && min(r, g, b) >= -tolerance && max(r, g, b) <= tolerance
}

func TestContextWindowCellPartitionAndBelowResolutionCategory(t *testing.T) {
	v := meterui.ContextSnapshot{
		Used:                 meterui.ContextAmount{Known: true, Amount: 100.5},
		Window:               meterui.ContextAmount{Known: true, Amount: 200},
		Remaining:            meterui.ContextAmount{Known: true, Amount: 80},
		CategoriesComparable: true,
		Categories: []meterui.ContextCategory{
			{ID: "tiny", Name: "Tiny", Value: meterui.ContextAmount{Known: true, Amount: .2, Text: "0.2"}, Color: meterui.UsageColor(0)},
			{ID: "zero", Name: "Zero", Value: meterui.ContextAmount{Known: true}, Color: meterui.UsageColor(3)},
			{ID: "files", Name: "Files", Value: meterui.ContextAmount{Known: true, Amount: 20.3, Text: "20.3"}, Color: meterui.UsageColor(1)},
			{ID: "messages", Name: "Messages", Value: meterui.ContextAmount{Known: true, Amount: 80}, Color: meterui.UsageColor(2)},
		},
	}
	reserve := meterui.ContextAmount{Known: true, Amount: 19.5, Text: "19.5"}
	o := meterui.ContextWindowOptions{Usage: meterui.ContextUsageOptions{Buffer: &reserve}, ReduceMotion: true}
	tt := windowTester(&v, &o)
	m, ok := tt.AccessByRole(ui.RoleMeter, "")
	if !ok || m.Now != 100.5 || m.Max != 200 {
		t.Fatalf("map replaced exact observations: %+v", m)
	}
	row := windowGridRow(t, tt, m.Bounds, 1)
	paint := windowCellSamples(tt, row[0], row[1])
	tok := theme.TokensFor(theme.Theme(false))
	free := theme.Composite(tok.Border.Subtle, tok.Surface.Canvas)
	for i := 0; i < 180; i++ {
		want := v.Categories[2].Color
		if i >= 20 {
			want = v.Categories[3].Color
		}
		// The projected center for cell 100 rounds just below 100.5.
		if i >= 101 {
			want = free
		}
		if got := paint[i]; !sameCellColor(got, want, i >= 101) {
			t.Fatalf("cell %d painted %v, want %v", i, got, want)
		}
	}
	step := row[1].X - row[0].X
	for _, probe := range []struct {
		cell int
		want string
	}{
		{0, "Files · 20.3"}, {19, "Files · 20.3"}, {20, "Messages · 80"}, {100, "Messages · 80"},
		{101, "剩余额度 · 80"}, {179, "剩余额度 · 80"}, {180, "预留缓冲 · 19.5"}, {199, "预留缓冲 · 19.5"},
	} {
		tt.Move(row[0].X+float32(probe.cell%20)*step+row[0].W/2, row[0].Y+float32(probe.cell/20)*step+row[0].H/2)
		if !tt.HasText(probe.want) {
			t.Errorf("cell %d did not inspect %q", probe.cell, probe.want)
		}
	}
	tt.Move(480, 880)
	if err := tt.Click("Tiny, 0.2, 0.1%"); err != nil {
		t.Fatal(err)
	}
	tt.Move(480, 880)
	if !tt.HasText("Tiny · 0.2") || !tt.HasText("20.3") {
		t.Fatal("a below-resolution category or independent exact amount became unavailable")
	}
	v.Categories[0].Value.Text = "0.20 units"
	v.Categories[0].Value.Quality = "≈"
	tt.Frame()
	if !tt.HasText("Tiny · ≈ 0.20 units") {
		t.Fatal("inspection discarded updated host precision or quality")
	}
	tt.Key(0, ui.KeyEscape)
	v.Remaining.Known = false
	tt.Frame()
	tt.Move(row[0].X+row[0].W/2, row[0].Y+5*step+row[0].H/2)
	if tt.HasText("剩余额度 · 80") || !tt.HasText("— 可用") {
		t.Fatal("an incomplete budget invented available cells")
	}
	tt.Move(480, 880)
	v.Used.Amount = 220
	tt.Frame()
	m, ok = tt.AccessByRole(ui.RoleMeter, "")
	if !ok || m.Now != 220 || m.Max != 220 || !tt.HasText("110.0%") {
		t.Fatalf("overage was clipped to map capacity: %+v", m)
	}
}

func TestContextWindowMapDoesNotCreateCellTabStops(t *testing.T) {
	v := windowSnapshot(false)
	o := windowOptions(nil)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(360).Children(func() {
			ui.Button(c, "Before")
			meterui.ContextWindow(c, v, o)
			ui.Button(c, "After")
		})
	}, 500, 900)
	if err := tt.Click("Before"); err != nil {
		t.Fatal(err)
	}
	for range 8 {
		tt.Key(0, ui.KeyTab)
		if tt.Focused("After") {
			return
		}
	}
	t.Fatal("map trapped Tab traversal instead of using category-level inspection")
}

func TestContextWindowRecallReceipt(t *testing.T) {
	v := windowSnapshot(true)
	o := windowOptions(nil)
	o.Compaction = meterui.ContextCompaction{ID: "finished", Phase: meterui.ContextCompactionDone, Released: meterui.ContextAmount{Known: true, Amount: 196400}}
	tt := windowTester(&v, &o)
	o.Compaction = meterui.ContextCompaction{}
	tt.Frame()
	const tip = "上次压缩：已释放 196.4k"
	for range 24 {
		tt.Key(0, ui.KeyTab)
		if tt.HasText(tip) {
			break
		}
	}
	if !tt.HasText(tip) {
		t.Fatal("last receipt was not visible on keyboard focus")
	}
	tt.Key(0, ui.KeyTab)
	o.Compaction = meterui.ContextCompaction{ID: "retry", Phase: meterui.ContextCompactionFailed, Detail: "Request timed out"}
	tt.Frame()
	r, ok := tt.Find("325.0k 可用")
	if !ok {
		t.Fatal("missing available reading")
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Advance(time.Second)
	if !tt.HasText("上次压缩：压缩未完成 · Request timed out") {
		t.Fatalf("missing failure tooltip: %v", tt.Texts())
	}
}

func TestContextWindowFoldedTargetMotion(t *testing.T) {
	v := windowSnapshot(false)
	open := false
	o := windowOptions(&open)
	o.Compaction = meterui.ContextCompaction{Phase: meterui.ContextCompactionRunning, Targets: []meterui.ContextCompactionTarget{{CategoryID: "messages", Amount: 215000}}}
	tt := windowTester(&v, &o)
	before := slices.Clone(tt.Image().Pix)
	tt.Advance(300 * time.Millisecond)
	if slices.Equal(before, tt.Image().Pix) {
		t.Fatal("folded target did not pulse")
	}
	o.ReduceMotion = true
	tt.Frame()
	tt.Advance(time.Second)
	before = slices.Clone(tt.Image().Pix)
	tt.Advance(time.Second)
	if tt.FramePending() || !slices.Equal(before, tt.Image().Pix) {
		t.Fatal("folded reduced-motion target did not settle")
	}
}

func TestContextWindowStaticTargetOutline(t *testing.T) {
	v := windowSnapshot(false)
	o := windowOptions(nil)
	o.ReduceMotion = true
	tt := windowTester(&v, &o)
	m, _ := tt.AccessByRole(ui.RoleMeter, "")
	row := windowGridRow(t, tt, m.Bounds, 1)
	// Sample the top edge, where the outline sits, rather than the cell fill.
	row[0].Y -= (row[0].H - 1) / 2
	before := windowCellSamples(tt, row[0], row[1])
	o.Compaction = meterui.ContextCompaction{Phase: meterui.ContextCompactionRunning, Targets: []meterui.ContextCompactionTarget{{CategoryID: "messages", Amount: 20000}}}
	tt.Frame()
	after := windowCellSamples(tt, row[0], row[1])
	for i := range before {
		at := (float64(i) + .5) * 2375
		want := at >= 61400 && at < 81400
		if (before[i] != after[i]) != want {
			t.Fatalf("cell %d outline differs from target range", i)
		}
	}
}

func TestContextWindowCompactionPausesWhenInactive(t *testing.T) {
	for _, expanded := range []bool{false, true} {
		name := "folded"
		if expanded {
			name = "expanded"
		}
		t.Run(name, func(t *testing.T) {
			v := windowSnapshot(false)
			o := windowOptions(&expanded)
			o.OnCompact = nil
			o.Compaction = meterui.ContextCompaction{
				Phase:   meterui.ContextCompactionRunning,
				Targets: []meterui.ContextCompactionTarget{{CategoryID: "messages", Amount: 215000}},
			}
			tt := windowTester(&v, &o)
			tt.SetWindowActive(false)
			tt.Advance(time.Second)
			before := slices.Clone(tt.Image().Pix)
			tt.Advance(300 * time.Millisecond)
			if tt.FramePending() || !slices.Equal(before, tt.Image().Pix) {
				t.Fatal("inactive window kept painting the compaction pulse")
			}
			tt.SetWindowActive(true)
			if !tt.FramePending() {
				t.Fatal("reactivating window did not resume the compaction pulse")
			}
		})
	}
}
