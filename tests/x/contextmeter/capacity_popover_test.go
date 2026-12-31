package contextmeter_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/pixelbutton"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/contextmeter"
)

func TestContextCapacityInspectionKeepsPopoverGeometry(t *testing.T) {
	for _, tc := range []struct {
		name, locale, trigger, label, track, caption, action string
		placement                                            surface.Placement
		width                                                int
	}{
		{"below", "zh-Hans", "上下文容量 46.4%", "上下文", "上下文 · 46.4% · 464 / 1000", "工具定义 · ≈100 · 10.0%", "压缩上下文", surface.PlacementBelowStart, 390},
		{"above", "en", "Context capacity 46.4%", "Context", "Context · 46.4% · 464 / 1000", "Tools · ≈100 · 10.0%", "Compact context", surface.PlacementAboveEnd, 270},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := contextTestSnapshot()
			v.Categories = append(v.Categories, contextmeter.ContextCategory{
				ID: "messages", Name: "Messages", Value: contextmeter.ContextAmount{Known: true, Amount: 364},
			})
			if tc.locale == "en" {
				v.Categories[0].Name = "Tools"
			}
			st := contextmeter.NewContextCapacityState(v)
			h := testkit.New(t, func() {
				attrs := []s.Attr{s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)}
				if tc.placement == surface.PlacementAboveEnd {
					attrs = append(attrs, s.Justify(s.End))
				}
				ui.Column().Style(attrs...).Children(func() {
					contextmeter.ContextCapacity(st, contextmeter.ContextCapacityOptions{
						Compact:   tc.placement == surface.PlacementAboveEnd,
						Placement: tc.placement,
						OnCompact: func() {},
					})
				})
			}, testkit.WithSize(float32(tc.width), 430), testkit.WithMode(theme.AppearanceLight))
			tt := h.Tester
			tt.SetLocale(tc.locale)
			tt.Frame()
			if err := tt.Click(tc.trigger); err != nil {
				t.Fatal(err)
			}
			tt.MoveTo(ui.Point{X: 1, Y: 1})
			tt.Advance(time.Second)
			bounds := func(role ui.AccessRole, name string) ui.Rect {
				t.Helper()
				info, ok := tt.AccessByRole(role, name)
				if !ok {
					t.Fatalf("missing %q: %v", name, tt.Texts())
				}
				return info.Bounds
			}
			popup := bounds(ui.RolePopup, "")
			track := bounds(ui.RoleMeter, tc.track)
			action := bounds(ui.RoleButton, tc.action)
			if slices.Contains(tt.Texts(), tc.label) || tt.HasText(tc.caption) {
				t.Fatalf("idle header contains a caption: %v", tt.Texts())
			}
			for _, x := range []float32{track.X + 3, 1, track.X + 3, 1} {
				tt.MoveTo(ui.Point{X: x, Y: track.Y + track.H/2})
				tt.Advance(time.Second)
				if tt.HasText(tc.caption) != (x != 1) {
					t.Fatalf("caption visibility for x=%g: %v", x, tt.Texts())
				}
				if bounds(ui.RolePopup, "") != popup || bounds(ui.RoleMeter, tc.track) != track || bounds(ui.RoleButton, tc.action) != action {
					t.Fatalf("inspection moved the popup, track or compact action at x=%g", x)
				}
			}
		})
	}
}

func TestContextCapacityTwoStageQuickCompactAutoCloseAndCompacting(t *testing.T) {
	buf := contextmeter.ContextAmount{Known: true, Amount: 16000, Text: "16k"}
	v := contextmeter.ContextSnapshot{
		Ref:                  contextmeter.ContextRef{Program: "p", Session: "s", Window: "w", Snapshot: "1", Source: "native"},
		Used:                 contextmeter.ContextAmount{Known: true, Amount: 134000, Text: "134k"},
		Window:               contextmeter.ContextAmount{Known: true, Amount: 200000, Text: "200k"},
		Remaining:            contextmeter.ContextAmount{Known: true, Amount: 50000, Text: "50k"},
		Buffer:               &buf,
		CategoriesComparable: true,
		Categories: []contextmeter.ContextCategory{
			{ID: "system", Name: "系统指令", Value: contextmeter.ContextAmount{Known: true, Amount: 20000, Text: "20k"}},
			{ID: "files", Name: "引用文件", Value: contextmeter.ContextAmount{Known: true, Amount: 48000, Text: "48k"}},
			{ID: "history", Name: "对话历史", Value: contextmeter.ContextAmount{Known: true, Amount: 42000, Text: "42k"}},
			{ID: "tools", Name: "工具输出", Value: contextmeter.ContextAmount{Known: true, Amount: 24000, Text: "24k"}},
		},
	}
	st := contextmeter.NewContextCapacityState(v)
	compacts := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			contextmeter.ContextCapacity(st, contextmeter.ContextCapacityOptions{
				OnCompact: func() { compacts++ },
			})
		})
	}, testkit.WithSize(420, 640), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester

	if err := tt.Click("上下文容量 67.0%"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)

	// Level 1: compact hero + ratio + segmented track + footer actions, no defensive prose or dead read button.
	texts := tt.Texts()
	if !tt.HasText("134k / 200k") || !tt.HasText("展开明细") || !tt.HasText("压缩上下文") {
		t.Fatalf("missing Level 1 chrome: %v", texts)
	}
	if tt.HasText("查看完整上下文") || slices.Contains(texts, "剩余可用") || slices.Contains(texts, "50k") || slices.Contains(texts, "系统指令") || tt.HasText("收起明细") || st.Expanded() {
		t.Fatalf("Level 1 leaked Level 2 or disabled read button: %v", texts)
	}

	// Level 2: expand breakdown + reserve buffer + remaining.
	if err := tt.Click("展开明细"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	texts = tt.Texts()
	for _, want := range []string{"收起明细", "系统指令", "引用文件", "对话历史", "工具输出", "预留缓冲", "16k", "剩余可用", "50k"} {
		if !slices.Contains(texts, want) {
			t.Fatalf("Level 2 missing %q in %v", want, texts)
		}
	}

	// Clicking 压缩上下文 invokes OnCompact and automatically closes the popover.
	if err := tt.Click("压缩上下文"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if compacts != 1 {
		t.Fatalf("compacts = %d, want 1", compacts)
	}
	if st.Open() {
		t.Fatal("clicking quick compact did not automatically close the popover")
	}

	// While Compaction is Running, reopening the popover shows compacting badge + PixelButton busy label and ignores clicks.
	next := st.Snapshot()
	next.Compaction = contextmeter.ContextCompaction{ID: "c1", Phase: contextmeter.ContextCompactionRunning}
	if !st.Update(next.Ref, next) {
		t.Fatal("running compaction update rejected")
	}
	if err := tt.Click("上下文容量 67.0%"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !tt.HasText("正在压缩") || !tt.HasText("正在生成摘要") {
		t.Fatalf("expected reopened compacting badge and PixelButton busy label, got %v", tt.Texts())
	}
	_ = tt.Click("正在生成摘要")
	if compacts != 1 || !st.Open() {
		t.Fatalf("compacting button should remain disabled: compacts=%d open=%v", compacts, st.Open())
	}
}

func TestContextCapacitySiblingInstancesDoNotCollide(t *testing.T) {
	s1 := contextmeter.NewContextCapacityState(contextmeter.ContextSnapshot{
		Ref:    contextmeter.ContextRef{Program: "p", Session: "s1", Window: "w1", Snapshot: "1"},
		Used:   contextmeter.ContextAmount{Known: true, Amount: 40, Text: "40k"},
		Window: contextmeter.ContextAmount{Known: true, Amount: 100, Text: "100k"},
	})
	s2 := contextmeter.NewContextCapacityState(contextmeter.ContextSnapshot{
		Ref:    contextmeter.ContextRef{Program: "p", Session: "s2", Window: "w2", Snapshot: "1"},
		Used:   contextmeter.ContextAmount{Known: true, Amount: 85, Text: "85k"},
		Window: contextmeter.ContextAmount{Known: true, Amount: 100, Text: "100k"},
	})

	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(16), s.Gap(12)).Children(func() {
			contextmeter.ContextCapacity(s1, contextmeter.ContextCapacityOptions{})
			contextmeter.ContextCapacity(s2, contextmeter.ContextCapacityOptions{})
		})
	}, testkit.WithSize(480, 400), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester

	if err := tt.Click("上下文容量 85.0%"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if s1.Open() || !s2.Open() || !tt.HasText("85k / 100k") {
		t.Fatalf("sibling capacity popovers collided: s1.open=%v s2.open=%v", s1.Open(), s2.Open())
	}
}

func TestContextCapacityLevel1ReadIconAndCompactingRingMotion(t *testing.T) {
	ref := contextmeter.ContextRef{Program: "p", Session: "s", Window: "w", Snapshot: "1"}
	high := contextmeter.ContextSnapshot{
		Readable: true,
		Ref:      ref,
		Used:     contextmeter.ContextAmount{Known: true, Amount: 164000, Text: "164k"},
		Window:   contextmeter.ContextAmount{Known: true, Amount: 200000, Text: "200k"},
	}
	st := contextmeter.NewContextCapacityState(high)
	var reads []contextmeter.ContextRead

	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(16)).Children(func() {
			contextmeter.ContextCapacity(st, contextmeter.ContextCapacityOptions{
				Compact: true,
				Read:    func(r contextmeter.ContextRead) { reads = append(reads, r) },
				OnCompact: func() {
					cur := st.Snapshot()
					cur.Compaction = contextmeter.ContextCompaction{ID: "c-1", Phase: contextmeter.ContextCompactionRunning}
					st.Update(cur.Ref, cur)
				},
			})
		})
	}, testkit.WithSize(420, 420), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester

	// Open popover and click View full context directly from Level 1 (without expanding details).
	if err := tt.Click("上下文容量 82.0%"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if st.Expanded() {
		t.Fatal("popover should start collapsed at Level 1")
	}
	if err := tt.Click("查看完整上下文"); err != nil {
		t.Fatalf("Level 1 missing direct View full context icon button: %v", err)
	}
	if len(reads) != 1 || reads[0].Category != "" || reads[0].Ref != ref {
		t.Fatalf("direct Level 1 read icon failed: %+v", reads)
	}

	// Trigger compact: closes popover and animates the compact ring continuously while Running.
	if err := tt.Click("压缩上下文"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if st.Open() || st.Snapshot().Compaction.Phase != contextmeter.ContextCompactionRunning || !testkit.HasPendingWork(tt) {
		t.Fatalf("compacting waiting animation did not activate: open=%v phase=%v pending=%v", st.Open(), st.Snapshot().Compaction.Phase, testkit.HasPendingWork(tt))
	}
	img1 := tt.Image()
	tt.Advance(240 * time.Millisecond)
	img2 := tt.Image()
	if bytesEqualImage(img1.Pix, img2.Pix) {
		t.Fatal("compacting ring did not animate across frames while waiting")
	}

	// Complete compaction: drop occupancy 82% -> 24%; ring smoothly retracts and settles cleanly.
	low := st.Snapshot()
	low.Used = contextmeter.ContextAmount{Known: true, Amount: 48000, Text: "48k"}
	low.Compaction.Phase = contextmeter.ContextCompactionDone
	low.Compaction.Released = contextmeter.ContextAmount{Known: true, Amount: 116000, Text: "116k"}
	if !st.Update(ref, low) {
		t.Fatal("failed to update snapshot after compaction")
	}
	tt.Frame()
	if !testkit.HasPendingWork(tt) {
		t.Fatal("ring did not schedule smooth retraction animation when usage dropped")
	}
	midImg := tt.Image()
	tt.Advance(1800 * time.Millisecond)
	endImg := tt.Image()
	if bytesEqualImage(midImg.Pix, endImg.Pix) {
		t.Fatal("ring did not visibly retract from high to low occupancy")
	}
	if testkit.HasPendingWork(tt) {
		t.Fatal("ring kept requesting frames after retraction and settle pulse completed")
	}
}

func bytesEqualImage(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestCapacityPopoverKeepsTrueOverageReading(t *testing.T) {
	v := contextmeter.ContextSnapshot{
		Used:   contextmeter.ContextAmount{Known: true, Amount: 125},
		Window: contextmeter.ContextAmount{Known: true, Amount: 100},
	}
	st := contextmeter.NewContextCapacityState(v)
	h := testkit.New(t, func() {
		contextmeter.ContextCapacity(st, contextmeter.ContextCapacityOptions{})
	}, testkit.WithSize(450, 400), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Context capacity 125.0%"); err != nil {
		t.Fatal(err)
	}
	name := "Context · 125.0% · 125 / 100"
	rail, ok := tt.AccessByRole(ui.RoleMeter, name)
	if !ok {
		t.Fatalf("missing capacity reading %q", name)
	}
	tt.MoveTo(ui.Point{X: rail.Bounds.X + 4, Y: rail.Bounds.Y + rail.Bounds.H/2})
	if got := tt.HasText("Used · 125 · 125.0%"); !got {
		t.Errorf("overage inspection lost the real amount or share: %v", tt.Texts())
	}
	if rail.Now != 125 || rail.Max != 125 {
		t.Errorf("overage accessibility range reported %.1f / %.1f, want 125 / 125", rail.Now, rail.Max)
	}
}

func TestCapacityPopoverInvalidReserveLeavesBudgetUnclassified(t *testing.T) {
	buffer := contextmeter.ContextAmount{Known: true, Amount: 120}
	v := contextmeter.ContextSnapshot{
		Used:      contextmeter.ContextAmount{Known: true, Amount: 70},
		Window:    contextmeter.ContextAmount{Known: true, Amount: 100},
		Remaining: contextmeter.ContextAmount{Known: true, Amount: 30},
		Buffer:    &buffer,
	}
	st := contextmeter.NewContextCapacityState(v)
	h := testkit.New(t, func() {
		contextmeter.ContextCapacity(st, contextmeter.ContextCapacityOptions{})
	}, testkit.WithSize(450, 400), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Context capacity 70.0%"); err != nil {
		t.Fatal(err)
	}
	rail, ok := tt.AccessByRole(ui.RoleMeter, "Context · 70.0% · 70 / 100")
	if !ok {
		t.Fatal("missing capacity rail")
	}
	tt.MoveTo(ui.Point{X: rail.Bounds.X + rail.Bounds.W*.85, Y: rail.Bounds.Y + rail.Bounds.H/2})
	if tt.HasText("Remaining · 30 · 30.0%") {
		t.Fatalf("contradictory budget exposed an interactive free segment: %v", tt.Texts())
	}
}

func TestCapacityPopoverDoesNotPlotReserveOverIndependentEstimate(t *testing.T) {
	buffer := contextmeter.ContextAmount{Known: true, Amount: 30}
	v := contextmeter.ContextSnapshot{
		Used:                 contextmeter.ContextAmount{Known: true, Amount: 20},
		Window:               contextmeter.ContextAmount{Known: true, Amount: 100},
		Buffer:               &buffer,
		CategoriesComparable: true,
		CategoriesEstimated:  true,
		Categories: []contextmeter.ContextCategory{{
			ID: "tools", Name: "Tools", Value: contextmeter.ContextAmount{Known: true, Amount: 90},
		}},
	}
	st := contextmeter.NewContextCapacityState(v)
	h := testkit.New(t, func() {
		contextmeter.ContextCapacity(st, contextmeter.ContextCapacityOptions{
			ReserveLabel: prop.Str("Output reserve"),
		})
	}, testkit.WithSize(450, 400), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Context capacity 20.0%"); err != nil {
		t.Fatal(err)
	}
	rail, ok := tt.AccessByRole(ui.RoleMeter, "Context · 20.0% · 20 / 100")
	if !ok {
		t.Fatal("missing capacity rail")
	}
	y := rail.Bounds.Y + rail.Bounds.H/2
	tt.MoveTo(ui.Point{X: rail.Bounds.X + rail.Bounds.W*.75, Y: y})
	if !tt.HasText("Tools · 90 · 90.0%") {
		t.Fatalf("independent estimate did not retain its width: %v", tt.Texts())
	}
	tt.MoveTo(ui.Point{X: rail.Bounds.X + rail.Bounds.W*.95, Y: y})
	if tt.HasText("Output reserve · 30 · 30.0%") {
		t.Fatalf("overflowing reserve was rendered alongside the estimate: %v", tt.Texts())
	}
}

func TestCapacityPopoverDoesNotChartNonzeroBreakdownAgainstKnownZero(t *testing.T) {
	v := contextmeter.ContextSnapshot{
		Used:                 contextmeter.ContextAmount{Known: true, Amount: 0},
		Window:               contextmeter.ContextAmount{Known: true, Amount: 1e-9, Text: "1 nano-unit"},
		CategoriesComparable: true,
		Categories: []contextmeter.ContextCategory{{
			ID: "tools", Name: "Tools", Value: contextmeter.ContextAmount{Known: true, Amount: 5e-10, Text: "0.5 nano-unit"},
		}},
	}
	st := contextmeter.NewContextCapacityState(v)
	h := testkit.New(t, func() {
		contextmeter.ContextCapacity(st, contextmeter.ContextCapacityOptions{})
	}, testkit.WithSize(450, 400), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Context capacity 0.0%"); err != nil {
		t.Fatal(err)
	}
	rail, ok := tt.AccessByRole(ui.RoleMeter, "Context · 0.0% · 0 / 1 nano-unit")
	if !ok {
		t.Fatal("missing known-zero rail")
	}
	tt.MoveTo(ui.Point{X: rail.Bounds.X + rail.Bounds.W*.25, Y: rail.Bounds.Y + rail.Bounds.H/2})
	if tt.HasText("Tools · 0.5 nano-unit · 50.0%") {
		t.Fatalf("positive category occupied a known-zero rail: %v", tt.Texts())
	}
}

func TestCapacityPopoverNarrowFooterKeepsWholeAction(t *testing.T) {
	v := contextTestSnapshot()
	st := contextmeter.NewContextCapacityState(v)
	calls := 0
	const width = 215
	h := testkit.New(t, func() {
		contextmeter.ContextCapacity(st, contextmeter.ContextCapacityOptions{
			Read: func(contextmeter.ContextRead) {}, OnCompact: func() { calls++ },
		})
	}, testkit.WithSize(width, 450), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Context capacity 46.4%"); err != nil {
		t.Fatal(err)
	}
	popup, popupOK := tt.AccessByRole(ui.RolePopup, "")
	compact, compactOK := tt.AccessByRole(ui.RoleButton, "Compact context")
	if !popupOK || !compactOK || compact.Bounds.W < 148 || compact.Bounds.X+compact.Bounds.W > popup.Bounds.X+popup.Bounds.W || compact.Bounds.X+compact.Bounds.W > width {
		t.Fatalf("compact action clipped at narrow width: popup=%+v action=%+v", popup.Bounds, compact.Bounds)
	}
	if err := tt.Click("Compact context"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || st.Open() {
		t.Fatalf("narrow compact action: calls=%d open=%v", calls, st.Open())
	}
}

func TestCapacityPopoverReceiptStaysWithOriginalState(t *testing.T) {
	v1 := contextmeter.ContextSnapshot{
		Used:       contextmeter.ContextAmount{Known: true, Amount: 40},
		Window:     contextmeter.ContextAmount{Known: true, Amount: 100},
		Remaining:  contextmeter.ContextAmount{Known: true, Amount: 60},
		Ref:        contextmeter.ContextRef{Session: "first"},
		Compaction: contextmeter.ContextCompaction{Phase: contextmeter.ContextCompactionFailed, Detail: "First session failed"},
	}
	first := contextmeter.NewContextCapacityState(v1)
	v2 := v1
	v2.Ref.Session = "second"
	v2.Compaction = contextmeter.ContextCompaction{}
	second := contextmeter.NewContextCapacityState(v2)
	state := ui.NewSignal(first)
	h := testkit.New(t, func() {
		ui.DynamicOn(state.Get, func(st *contextmeter.ContextCapacityState) {
			contextmeter.ContextCapacity(st, contextmeter.ContextCapacityOptions{})
		})
	}, testkit.WithSize(450, 400), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	tt.SetLocale("en")
	tt.Frame()
	openDetails := func() {
		t.Helper()
		for _, label := range []string{"Context capacity 40.0%", "Details"} {
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
		}
		remaining, ok := tt.Find("Remaining")
		if !ok {
			t.Fatal("remaining row is missing")
		}
		tt.MoveTo(ui.Point{X: remaining.X + remaining.W/2, Y: remaining.Y + remaining.H/2})
		tt.Advance(time.Second)
	}
	openDetails()
	if !tt.HasText("First session failed") {
		t.Fatal("first state's receipt is missing")
	}
	first.Dismiss()
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	state.Set(second)
	tt.Frame()
	openDetails()
	if tt.HasText("First session failed") {
		t.Fatal("replacement state showed the previous session's receipt")
	}
}

func TestCapacityPopoverCompactActionUsesAvailableSpaceWithoutBreakingNarrow(t *testing.T) {
	// Measure unconstrained pixel buttons at the actual font size, medium weight,
	// icon, padding, and border so the check verifies real label visibility.
	naturalWidths := func(t *testing.T, spacing float32, labels ...string) []float32 {
		t.Helper()
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(8), s.Gap(4), s.Align(s.Start), s.LetterSpacing(spacing)).Children(func() {
				for _, lbl := range labels {
					pixelbutton.Button(lbl, pixelbutton.Options{
						SummaryGlyph: true, Icon: icons.Minimize2,
						Style: button.Style{Variant: button.Neutral, Size: button.Small},
					})
				}
			})
		}, testkit.WithSize(400, 160), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()
		out := make([]float32, len(labels))
		for i, lbl := range labels {
			btn, ok := h.AccessByRole(ui.RoleButton, lbl)
			if !ok {
				t.Fatalf("missing reference button %q", lbl)
			}
			out[i] = btn.Bounds.W
		}
		return out
	}
	wantW := naturalWidths(t, 0, "Compact context", "Summarizing…", "压缩上下文")
	wantEnW, wantZhW := max(wantW[0], wantW[1]), wantW[2]

	for _, tc := range []struct {
		name          string
		compact, read bool
		placement     surface.Placement
		rtl           bool
	}{
		{"workbench-above-end", true, false, surface.PlacementAboveEnd, false},
		{"standalone-with-read", false, true, surface.PlacementBelowStart, false},
		{"rtl-with-read", false, true, surface.PlacementBelowStart, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := contextmeter.NewContextCapacityState(contextTestSnapshot())
			h := testkit.New(t, func() {
				attrs := []s.Attr{s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)}
				if tc.placement == surface.PlacementAboveEnd {
					attrs = append(attrs, s.Justify(s.End), s.Align(s.End))
				}
				opts := contextmeter.ContextCapacityOptions{Compact: tc.compact, Placement: tc.placement, OnCompact: func() {}}
				if tc.read {
					opts.Read = func(contextmeter.ContextRead) {}
				}
				ui.Column().Style(attrs...).Children(func() { contextmeter.ContextCapacity(st, opts) })
			}, testkit.WithSize(480, 420), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt := h.Tester
			tt.SetLocale("en")
			if tc.rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.Frame()
			if err := tt.Click("Context capacity 46.4%"); err != nil {
				t.Fatal(err)
			}
			popup, okP := tt.AccessByRole(ui.RolePopup, "")
			details, okD := tt.AccessByRole(ui.RoleButton, "Details")
			compactBtn, okC := tt.AccessByRole(ui.RoleButton, "Compact context")
			if !okP || !okD || !okC {
				t.Fatalf("missing footer controls: popup=%v details=%v compact=%v", okP, okD, okC)
			}
			if tc.read {
				if readBtn, ok := tt.AccessByRole(ui.RoleButton, "View full context"); !ok || readBtn.Bounds.Y != details.Bounds.Y {
					t.Fatalf("missing or misaligned Read icon button: ok=%v bounds=%+v", ok, readBtn.Bounds)
				}
			}
			if compactBtn.Bounds.W+0.5 < wantEnW {
				t.Fatalf("Compact context truncated: btnW=%.2f < naturalW=%.2f", compactBtn.Bounds.W, wantEnW)
			}
			if compactBtn.Bounds.Y != details.Bounds.Y || compactBtn.Bounds.X+compactBtn.Bounds.W > popup.Bounds.X+popup.Bounds.W {
				t.Fatalf("footer wrapped or escaped popup: details=%+v compact=%+v popup=%+v", details.Bounds, compactBtn.Bounds, popup.Bounds)
			}
			if tc.rtl {
				if compactBtn.Bounds.X+compactBtn.Bounds.W > details.Bounds.X {
					t.Fatalf("RTL footer did not mirror: details=%+v compact=%+v", details.Bounds, compactBtn.Bounds)
				}
				return
			}
			if compactBtn.Bounds.X < details.Bounds.X+details.Bounds.W+7.5 {
				t.Fatalf("compact button collided with left group: details=%+v compact=%+v", details.Bounds, compactBtn.Bounds)
			}
			if err := tt.Click("Details"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			detailsAfter, ok1 := tt.AccessByRole(ui.RoleButton, "Hide details")
			compactAfter, ok2 := tt.AccessByRole(ui.RoleButton, "Compact context")
			if !ok1 || !ok2 || detailsAfter.Bounds.X != details.Bounds.X || compactAfter.Bounds.W != compactBtn.Bounds.W ||
				(tc.placement == surface.PlacementAboveEnd && detailsAfter.Bounds.Y != details.Bounds.Y) {
				t.Fatalf("expanding details shifted footer: before=(%+v,%+v) after=(%+v,%+v)", details.Bounds, compactBtn.Bounds, detailsAfter.Bounds, compactAfter.Bounds)
			}
			next := st.Snapshot()
			next.Compaction = contextmeter.ContextCompaction{ID: "run-1", Phase: contextmeter.ContextCompactionRunning}
			if !st.Update(next.Ref, next) {
				t.Fatal("running update rejected")
			}
			tt.Frame()
			if busyBtn, ok := tt.AccessByRole(ui.RoleButton, "Summarizing…"); !ok || busyBtn.Bounds.W != compactBtn.Bounds.W {
				t.Fatalf("busy button width changed: ok=%v got=%+v wantW=%.2f", ok, busyBtn.Bounds, compactBtn.Bounds.W)
			}
			next.Compaction = contextmeter.ContextCompaction{}
			st.Update(next.Ref, next)
			tt.SetLocale("zh-Hans")
			tt.Frame()
			if zhBtn, ok := tt.AccessByRole(ui.RoleButton, "压缩上下文"); !ok || zhBtn.Bounds.W+0.5 < wantZhW {
				t.Fatalf("locale switch truncated compact button: ok=%v got=%+v wantW=%.2f", ok, zhBtn.Bounds, wantZhW)
			}
		})
	}

	t.Run("inherited-spacing", func(t *testing.T) {
		const spacing = 3
		st := contextmeter.NewContextCapacityState(windowSnapshot(false))
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(520), s.LetterSpacing(spacing)).Children(func() {
				contextmeter.ContextWindow(st, contextmeter.ContextWindowOptions{OnCompact: func() {}})
			})
		}, testkit.WithSize(550, 1000), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()
		width := h.MustAccessByRole(ui.RoleButton, "Compact context").Bounds.W
		if ref := naturalWidths(t, spacing, "Compact context")[0]; width+0.5 < ref {
			t.Fatalf("compact action lost inherited spacing: width=%.2f natural=%.2f", width, ref)
		}
	})

	t.Run("ultra-narrow-containers", func(t *testing.T) {
		const popW, cardW = 160, 150
		st := contextmeter.NewContextCapacityState(contextTestSnapshot())
		hPop := testkit.New(t, func() {
			contextmeter.ContextCapacity(st, contextmeter.ContextCapacityOptions{Read: func(contextmeter.ContextRead) {}, OnCompact: func() {}})
		}, testkit.WithSize(popW, 450), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		hPop.SetLocale("en")
		hPop.Frame()
		if err := hPop.Click("Context capacity 46.4%"); err != nil {
			t.Fatal(err)
		}
		popup, okP := hPop.AccessByRole(ui.RolePopup, "")
		btn, okB := hPop.AccessByRole(ui.RoleButton, "Compact context")
		if !okP || !okB || btn.Bounds.X < popup.Bounds.X || btn.Bounds.X+btn.Bounds.W > popup.Bounds.X+popup.Bounds.W || btn.Bounds.X+btn.Bounds.W > popW {
			t.Fatalf("narrow popover compact action overflowed: popup=%+v btn=%+v", popup.Bounds, btn.Bounds)
		}

		wst := contextmeter.NewContextCapacityState(windowSnapshot(false))
		hWin := testkit.New(t, func() {
			ui.Column().Style(s.Width(cardW)).Children(func() {
				contextmeter.ContextWindow(wst, contextmeter.ContextWindowOptions{OnCompact: func() {}})
			})
		}, testkit.WithSize(240, 900), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		hWin.SetLocale("en")
		hWin.Frame()
		if wBtn, okW := hWin.AccessByRole(ui.RoleButton, "Compact context"); !okW || wBtn.Bounds.X < 0 || wBtn.Bounds.X+wBtn.Bounds.W > cardW {
			t.Fatalf("narrow ContextWindow compact action overflowed %d DIP card: btn=%+v", cardW, wBtn.Bounds)
		}
		info := hWin.MustAccessByRole(ui.RoleDisclosure, "Context categories")
		before := testkit.CropRGBA(hWin.Image(), info.Bounds)
		updateState(t, wst, func(snap *contextmeter.ContextSnapshot) { snap.Threshold = .9 })
		hWin.Frame()
		after := testkit.CropRGBA(hWin.Image(), info.Bounds)
		changed := !testkit.ImagesEqual(before, after)
		current := hWin.MustAccessByRole(ui.RoleDisclosure, "Context categories")
		if !changed || !strings.Contains(info.Description, "80%") || !strings.Contains(current.Description, "90%") {
			t.Fatalf("threshold missing from narrow disclosure: %q, pixels changed=%v", info.Description, changed)
		}
	})
}

func TestCapacityDetailsKeepFooterVisible(t *testing.T) {
	v := contextTestSnapshot()
	for _, id := range []string{"a", "b", "c", "d", "e", "f", "g", "h"} {
		v.Categories = append(v.Categories, contextmeter.ContextCategory{ID: id, Name: id, Value: contextmeter.ContextAmount{Known: true, Amount: 20}})
	}
	st := contextmeter.NewContextCapacityState(v)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Justify(s.End)).Children(func() {
			contextmeter.ContextCapacity(st, contextmeter.ContextCapacityOptions{Compact: true, Placement: surface.PlacementAboveEnd, OnCompact: func() {}})
		})
	}, testkit.WithSize(420, 365), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustClick("Context capacity 46.4%")
	h.MustClick("Details")
	h.Advance(time.Second)
	popup := h.MustAccessByRole(ui.RolePopup, "").Bounds
	action := h.MustAccessByRole(ui.RoleButton, "Compact context")
	if action.Bounds.Empty() || action.Bounds != action.UnclippedBounds {
		t.Fatalf("clipped action %v vs %v", action.Bounds, action.UnclippedBounds)
	}
	before := h.MustFind("a")
	h.Scroll(popup.Center(), 0, 120)
	h.Advance(time.Second)
	after := h.MustFind("a")
	if after.Y >= before.Y || h.MustAccessByRole(ui.RoleButton, "Compact context").Bounds != action.Bounds {
		t.Fatalf("details %v -> %v, footer %v", before, after, action.Bounds)
	}
}

func TestShortCapacityScrollsToFooter(t *testing.T) {
	for _, expanded := range []bool{false, true} {
		st := contextmeter.NewContextCapacityState(contextTestSnapshot())
		st.SetExpanded(expanded)
		pressed := false
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Justify(s.End)).Children(func() {
				contextmeter.ContextCapacity(st, contextmeter.ContextCapacityOptions{Compact: true, Placement: surface.PlacementAboveEnd, OnCompact: func() { pressed = true }})
			})
		}, testkit.WithSize(420, 145), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.MustClick("Context capacity 46.4%")
		h.Advance(time.Second)
		popup := h.MustAccessByRole(ui.RolePopup, "").Bounds
		h.Scroll(popup.Center(), 0, 1000)
		h.Advance(time.Second)
		action := h.MustAccessByRole(ui.RoleButton, "Compact context")
		if action.Bounds.Empty() || action.Bounds != action.UnclippedBounds {
			t.Errorf("expanded=%v action %v clipped from %v in %v", expanded, action.Bounds, action.UnclippedBounds, popup)
			continue
		}
		h.ClickAt(action.Bounds.Center())
		if !pressed {
			t.Errorf("expanded=%v could not compact", expanded)
		}
	}
}

func TestCapacityCompactWithUnknownWindow(t *testing.T) {
	snap := contextPanelSnapshot()
	snap.Window = contextmeter.ContextAmount{}
	st := contextmeter.NewContextCapacityState(snap)
	disabled := ui.NewSignal(true)
	calls := 0
	h := testkit.New(t, func() {
		contextmeter.ContextCapacity(st, contextmeter.ContextCapacityOptions{CompactDisabled: disabled.Get, OnCompact: func() { calls++ }})
	}, testkit.WithSize(420, 640), testkit.WithReduceMotion(true))
	h.SetLocale("zh")
	st.SetOpen(true)
	h.Frame()
	if !h.MustAccessByRole(ui.RoleButton, "压缩上下文").Disabled {
		t.Fatal("host disabled compaction but button was enabled")
	}
	h.MustClick("压缩上下文")
	if calls != 0 || !st.Open() {
		t.Fatal("disabled action compacted or closed the popover")
	}
	disabled.Set(false)
	h.Frame()
	h.MustClick("压缩上下文")
	h.Frame()
	if calls != 1 || st.Open() {
		t.Fatalf("compact calls = %d, open = %v", calls, st.Open())
	}
}

func TestCapacityTabShowsReadableRow(t *testing.T) {
	for _, height := range []float32{245, 270} {
		t.Run(fmt.Sprint(height), func(t *testing.T) {
			tok := *theme.ResolveOptions(theme.AppearanceOptions{}, false)
			if height > 245 {
				tok.Typography.Caption = 24
			}
			amount := contextmeter.ContextAmount{Known: true, Amount: 15}
			st := contextmeter.NewContextCapacityState(contextmeter.ContextSnapshot{
				Ref:  contextmeter.ContextRef{Program: "p", Session: "s", Window: "w", Snapshot: "1", Source: "native"},
				Used: amount, Readable: true, CategoriesComparable: true,
				Categories: []contextmeter.ContextCategory{{ID: "tools", Name: "Tools", Readable: true, Value: amount}},
			})
			st.SetExpanded(true)
			var reads []string
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Justify(s.End)).Children(func() {
					theme.WithTokens(ui.NewSignal(&tok), func() {
						contextmeter.ContextCapacity(st, contextmeter.ContextCapacityOptions{
							Compact: true, Placement: surface.PlacementAboveEnd, OnCompact: func() {},
							Read: func(r contextmeter.ContextRead) { reads = append(reads, r.Category) },
						})
					})
				})
			}, testkit.WithSize(270, height), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyEnter)
			h.Advance(time.Second)
			h.Key(0, ui.KeyTab)
			h.Advance(time.Second)
			row := h.MustAccessByRole(ui.RoleButton, "Tools, 15")
			if !row.Focused {
				t.Fatal("Tab missed Tools")
			}
			h.Key(0, ui.KeyEnter)
			if !slices.Equal(reads, []string{"tools"}) {
				t.Fatalf("reads=%v", reads)
			}
			if row.Bounds.Empty() || row.Bounds.H < row.UnclippedBounds.H {
				t.Fatalf("window=%g focused Tools height=%g of %g", height, row.Bounds.H, row.UnclippedBounds.H)
			}
		})
	}
}

func TestCapacityFooterFromFirstFrame(t *testing.T) {
	v := contextTestSnapshot()
	for i := range 20 {
		id := string(rune('a' + i))
		v.Categories = append(v.Categories, contextmeter.ContextCategory{ID: id, Name: id, Value: contextmeter.ContextAmount{Known: true, Amount: 20}})
	}
	st := contextmeter.NewContextCapacityState(v)
	st.SetExpanded(true)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Justify(s.End)).Children(func() {
			contextmeter.ContextCapacity(st, contextmeter.ContextCapacityOptions{Compact: true, Placement: surface.PlacementAboveEnd, OnCompact: func() {}})
		})
	}, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(3)
	st.SetOpen(true)
	var firstY float32
	for i := range 4 {
		h.Frame()
		action := h.MustAccessByRole(ui.RoleButton, "Compact context")
		if i == 0 {
			firstY = action.Bounds.Y
		} else if action.Bounds.Y != firstY {
			t.Errorf("frame %d: footer moved from %g to %g", i, firstY, action.Bounds.Y)
		}
		if action.Bounds.Empty() || action.Bounds != action.UnclippedBounds {
			t.Errorf("frame %d: clipped footer %v of %v", i, action.Bounds, action.UnclippedBounds)
		}
	}
}

func TestFoldedCapacityInspectionLeavesRoomForValues(t *testing.T) {
	v := contextTestSnapshot()
	v.Categories[0].Name = "Conversation history"
	v.Categories = append(v.Categories, contextmeter.ContextCategory{
		ID: "messages", Name: "Messages", Value: contextmeter.ContextAmount{Known: true, Amount: 364},
	})
	st := contextmeter.NewContextCapacityState(v)
	var c *ui.Context
	h := testkit.New(t, func() {
		c = ui.Current()
		contextmeter.ContextCapacity(st, contextmeter.ContextCapacityOptions{})
	}, testkit.WithSize(512, 600), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustClick(readTrigger)
	track := h.MustAccessByRole(ui.RoleMeter, "").Bounds
	h.MoveTo(ui.Point{X: track.X + 3, Y: track.Center().Y})
	h.Advance(time.Second)
	const text = "· ≈100 · 10.0%"
	r, ok := h.Find(text)
	tok := theme.ResolveOptions(theme.AppearanceOptions{}, false)
	want := c.ShapeText(text, s.Of(s.FontSize(tok.Typography.Micro), s.FontFeatures("tnum")), 0).Width
	if !ok || r.W+1 < want || r.X+r.W > track.X+track.W+1 {
		t.Fatalf("inspection width %g, need %g for %q, texts=%v", r.W, want, text, h.Texts())
	}
}
