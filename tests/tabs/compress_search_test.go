package tabs_test

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/tabs"
)

func rectContains(outer, inner ui.Rect, tol float32) bool {
	return inner.X >= outer.X-tol &&
		inner.Y >= outer.Y-tol &&
		inner.X+inner.W <= outer.X+outer.W+tol &&
		inner.Y+inner.H <= outer.Y+outer.H+tol
}

func accessInRect(tt *ui.Tester, container ui.Rect, role ui.Role, name string) (ui.AccessInfo, bool) {
	for _, a := range tt.AccessAll() {
		if a.Role == role && a.Name == name && a.Bounds.W > 0 && a.Bounds.H > 0 && rectContains(container, a.Bounds, 1) {
			return a, true
		}
	}
	return ui.AccessInfo{}, false
}

func clickAccess(tt *ui.Tester, a ui.AccessInfo) {
	tt.ClickAt(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
}

func assertNoScrollArrows(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Scroll to earlier tabs"); ok {
		t.Fatal("unexpected backward scroll arrow in TabOverflowCompress mode")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Scroll to later tabs"); ok {
		t.Fatal("unexpected forward scroll arrow in TabOverflowCompress mode")
	}
}

func assertNoIdleFrames(t *testing.T, tt *ui.Tester, builds *int) {
	t.Helper()
	tt.Advance(200 * time.Millisecond)
	before := *builds
	tt.Advance(500 * time.Millisecond)
	if *builds != before || tt.FramePending() {
		t.Fatalf("expected zero idle rebuilds, got %d rebuilds (pending=%t)", *builds-before, tt.FramePending())
	}
}

func TestTabOverflowCompressTwoTabsAddButtonHugsLastTab(t *testing.T) {
	for _, variant := range []tabs.Variant{tabs.TabsLine, tabs.TabsDeck} {
		for _, compact := range []bool{false, true} {
			for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
				name := fmt.Sprintf("variant=%d/compact=%t/dir=%v", variant, compact, dir)
				t.Run(name, func(t *testing.T) {
					selected := "a"
					withSubtitle := false
					builds := 0
					tt := ui.NewTester(func(c *ui.Context) {
						builds++
						items := []tabs.TabItem{
							{ID: "a", Label: "Alpha", Closable: true},
							{ID: "b", Label: "Beta", Closable: true},
						}
						if withSubtitle {
							items[0].Subtitle = "packages/core/very-long-secondary-metadata-path"
							items[1].Subtitle = "packages/runtime/another-long-subtitle-entry"
						}
						tabs.Tabs(c, &selected, items, tabs.Options{
							Variant:      variant,
							Overflow:     tabs.TabOverflowCompress,
							Compact:      compact,
							ReduceMotion: true,
							OnAdd:        func() {},
							OnClose:      func(string) {},
							Trailing: func(c *ui.Context) {
								button.IconButton(c.Key("settings"), "Strip action", icons.Settings(), button.Style{
									Variant:      button.Quiet,
									Size:         button.Compact,
									ReduceMotion: true,
								})
							},
						})
					}, 1000, 200)
					tt.SetLocale("en")
					tt.SetDirection(dir)
					tt.Advance(200 * time.Millisecond)

					assertNoScrollArrows(t, tt)
					assertNoIdleFrames(t, tt, &builds)

					tabA, okA := tt.AccessByRole(ui.RoleTab, "Alpha")
					tabB, okB := tt.AccessByRole(ui.RoleTab, "Beta")
					addBtn, okAdd := tt.AccessByRole(ui.RoleButton, "Add tab")
					trailBtn, okTrail := tt.AccessByRole(ui.RoleButton, "Strip action")
					if !okA || !okB || !okAdd || !okTrail {
						t.Fatalf("missing strip controls: a=%t b=%t add=%t trail=%t", okA, okB, okAdd, okTrail)
					}

					// Uniform default max width: 200 when compact, 220 otherwise.
					wantW := float32(220)
					if compact {
						wantW = 200
					}
					if math.Abs(float64(tabA.Bounds.W-wantW)) > 1 || math.Abs(float64(tabB.Bounds.W-wantW)) > 1 {
						t.Fatalf("tab widths = (%.1f, %.1f), want %.1f", tabA.Bounds.W, tabB.Bounds.W, wantW)
					}

					if dir == ui.LeftToRight {
						gapToAdd := addBtn.Bounds.X - (tabB.Bounds.X + tabB.Bounds.W)
						if gapToAdd < 0 || gapToAdd > 20 {
							t.Fatalf("add button does not hug tab 2: tabB=%+v add=%+v (gap=%.1f)", tabB.Bounds, addBtn.Bounds, gapToAdd)
						}
						if trailBtn.Bounds.X < 940 {
							t.Fatalf("trailing button did not dock at far right: %+v", trailBtn.Bounds)
						}
						if trailBtn.Bounds.X-(addBtn.Bounds.X+addBtn.Bounds.W) < 400 {
							t.Fatalf("expected spacer between add and trailing: add=%+v trail=%+v", addBtn.Bounds, trailBtn.Bounds)
						}
					} else {
						gapToAdd := tabB.Bounds.X - (addBtn.Bounds.X + addBtn.Bounds.W)
						if gapToAdd < 0 || gapToAdd > 20 {
							t.Fatalf("RTL add button does not hug tab 2: tabB=%+v add=%+v (gap=%.1f)", tabB.Bounds, addBtn.Bounds, gapToAdd)
						}
						if trailBtn.Bounds.X > 60 {
							t.Fatalf("RTL trailing button did not dock at far left: %+v", trailBtn.Bounds)
						}
					}

					// Adding Subtitle must not change strip tab width.
					withSubtitle = true
					tt.Frame()
					tt.Advance(200 * time.Millisecond)
					tabAAfter, _ := tt.AccessByRole(ui.RoleTab, "Alpha")
					if tabAAfter.Bounds.W != tabA.Bounds.W {
						t.Fatalf("Subtitle changed strip width: %.1f -> %.1f", tabA.Bounds.W, tabAAfter.Bounds.W)
					}
				})
			}
		}
	}
}

func TestTabOverflowCompressProgressiveSheddingAndExtremeOverflow(t *testing.T) {
	const hostW = 1000
	count := 2
	selected := "0"
	var closed []string
	builds := 0

	makeItems := func(n int) []tabs.TabItem {
		items := make([]tabs.TabItem, n)
		for i := range items {
			item := tabs.TabItem{
				ID:       fmt.Sprint(i),
				Label:    fmt.Sprintf("Document %d", i),
				Closable: true,
			}
			switch i {
			case 0:
				item.Label = "Alpha File"
				item.Icon = icons.FileText()
			case 1:
				item.Label = "  项目计划" // text-only with leading spaces and multi-byte rune
			case 2:
				item.Label = "Beta Notes" // text-only ASCII
			}
			items[i] = item
		}
		return items
	}

	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		tabs.Tabs(c, &selected, makeItems(count), tabs.Options{
			Variant:      tabs.TabsDeck,
			Overflow:     tabs.TabOverflowCompress,
			Compact:      true,
			ReduceMotion: true,
			OnAdd:        func() {},
			OnClose:      func(id string) { closed = append(closed, id) },
			Search:       &tabs.TabSearchOptions{Label: "Search tabs"},
		})
	}, hostW, 240)
	tt.SetLocale("en")

	setCount := func(n int) {
		count = n
		tt.Frame()
		tt.Advance(200 * time.Millisecond)
		assertNoScrollArrows(t, tt)
		assertNoIdleFrames(t, tt, &builds)
	}

	// 2 tabs: relaxed (>= 110 DIP), all closable tabs show close buttons.
	setCount(2)
	if _, ok := tt.Find("Close Alpha File"); !ok {
		t.Fatal("active close button missing at 2 tabs")
	}
	if _, ok := tt.Find("Close   项目计划"); !ok {
		t.Fatal("inactive close button missing at relaxed width (2 tabs)")
	}

	// 8 tabs: around 112 DIP (>= 110 DIP), still relaxed — icon + label + close on all closable tabs.
	setCount(8)
	t0, _ := tt.AccessByRole(ui.RoleTab, "Alpha File")
	if t0.Bounds.W < 110 {
		t.Fatalf("expected 8 tabs to be relaxed >= 110 DIP, got %.1f", t0.Bounds.W)
	}
	if _, ok := tt.Find("Close Alpha File"); !ok {
		t.Fatal("active close button missing at 8 tabs")
	}
	if _, ok := tt.Find("Close Beta Notes"); !ok {
		t.Fatal("inactive close button missing at 8 tabs (relaxed)")
	}

	// 12 tabs: compact band (56..110 DIP) — inactive close hidden, active close visible.
	setCount(12)
	t0, _ = tt.AccessByRole(ui.RoleTab, "Alpha File")
	if t0.Bounds.W < 56 || t0.Bounds.W >= 110 {
		t.Fatalf("expected 12 tabs in [56, 110), got %.1f", t0.Bounds.W)
	}
	if _, ok := tt.Find("Close Alpha File"); !ok {
		t.Fatal("active close button missing in compact band (56..110 DIP)")
	}
	if _, ok := tt.Find("Close Beta Notes"); ok {
		t.Fatal("inactive close button must be hidden in compact band (56..110 DIP)")
	}
	// Switching active tab transfers close button.
	selected = "2"
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if _, ok := tt.Find("Close Beta Notes"); !ok {
		t.Fatal("newly active tab missing close button in compact band")
	}
	if _, ok := tt.Find("Close Alpha File"); ok {
		t.Fatal("previously active tab retained close button in compact band")
	}
	// Truncated visible label in compact band retains full Tooltip on keyboard focus.
	clickAccess(t0Tab(t, tt, "Alpha File"))
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "Beta Notes"); !ok {
		t.Fatal("truncated label tooltip missing in compact band (56..110 DIP)")
	}

	// 17 tabs: 48..55 DIP band — label hidden, active keeps close without clipping, text-only falls back to first rune.
	selected = "0"
	setCount(17)
	t0, _ = tt.AccessByRole(ui.RoleTab, "Alpha File")
	if t0.Bounds.W < 48 || t0.Bounds.W >= 56 {
		t.Fatalf("expected 17 tabs in [48, 56), got %.1f", t0.Bounds.W)
	}
	activeClose, ok := tt.Find("Close Alpha File")
	if !ok {
		t.Fatal("active close button must remain visible at 48..55 DIP")
	}
	if !rectContains(t0.Bounds, activeClose, 0.5) {
		t.Fatalf("active close button clipped outside tab at %.1f DIP: tab=%+v close=%+v", t0.Bounds.W, t0.Bounds, activeClose)
	}
	if _, ok := tt.Find("Close Beta Notes"); ok {
		t.Fatal("inactive close button must be hidden at 48..55 DIP")
	}
	// Text-only tabs render their first visible rune (never empty).
	texts := tt.Texts()
	if !slices.Contains(texts, "项") {
		t.Fatalf("multi-byte text-only tab did not fall back to first visible rune '项': %v", texts)
	}
	if !slices.Contains(texts, "B") {
		t.Fatalf("ASCII text-only tab did not fall back to first rune 'B': %v", texts)
	}
	// Full accessible Label and Tooltip are preserved when label is hidden.
	if _, ok := tt.AccessByRole(ui.RoleTab, "Beta Notes"); !ok {
		t.Fatal("full accessible tab label missing when compressed")
	}
	clickAccess(t0Tab(t, tt, "  项目计划"))
	tt.Key(0, ui.KeyRight)
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "Beta Notes"); !ok {
		t.Fatal("full tooltip missing on focused compressed tab")
	}
	// Text-only active tab close button also stays inside tab bounds at 48..55 DIP.
	t2, _ := tt.AccessByRole(ui.RoleTab, "Beta Notes")
	betaClose, ok := tt.Find("Close Beta Notes")
	if !ok || !rectContains(t2.Bounds, betaClose, 0.5) {
		t.Fatalf("text-only active close button missing or clipped: ok=%t tab=%+v close=%+v", ok, t2.Bounds, betaClose)
	}

	// 20 tabs: 32..47 DIP band — both active and inactive close buttons hidden, Delete still works.
	selected = "0"
	setCount(20)
	t0, _ = tt.AccessByRole(ui.RoleTab, "Alpha File")
	if t0.Bounds.W < 32 || t0.Bounds.W >= 48 {
		t.Fatalf("expected 20 tabs in [32, 48), got %.1f", t0.Bounds.W)
	}
	if _, ok := tt.Find("Close Alpha File"); ok {
		t.Fatal("active close button must be hidden below 48 DIP")
	}
	clickAccess(t0Tab(t, tt, "Alpha File"))
	tt.Frame()
	tt.Key(0, ui.KeyDelete)
	if len(closed) != 1 || closed[0] != "0" {
		t.Fatalf("Delete on focused narrow tab did not request close: %v", closed)
	}

	// 40 tabs: extreme overflow clamped to 32 DIP floor, zero scrollbars/arrows, active tab revealed & keyboard navigable.
	selected = "39"
	setCount(40)
	t39, ok := tt.AccessByRole(ui.RoleTab, "Document 39")
	if !ok {
		t.Fatal("missing Document 39")
	}
	if math.Abs(float64(t39.Bounds.W-32)) > 0.5 {
		t.Fatalf("extreme overflow tab width = %.1f, want 32", t39.Bounds.W)
	}
	addBtn, _ := tt.AccessByRole(ui.RoleButton, "Add tab")
	if t39.Bounds.X < 0 || t39.Bounds.X+t39.Bounds.W > addBtn.Bounds.X+1 {
		t.Fatalf("active tab 39 not revealed inside compressed viewport: tab=%+v add=%+v", t39.Bounds, addBtn.Bounds)
	}
	// Keyboard navigation returns to tab 0 and reveals it cleanly.
	clickAccess(tt, t39)
	tt.Key(0, ui.KeyHome)
	tt.Advance(200 * time.Millisecond)
	if selected != "0" {
		t.Fatalf("KeyHome selected = %q, want 0", selected)
	}
	t0, _ = tt.AccessByRole(ui.RoleTab, "Alpha File")
	trigger, _ := tt.AccessByRole(ui.RoleButton, "Search tabs")
	if t0.Bounds.X < trigger.Bounds.X+trigger.Bounds.W-1 || t0.Bounds.X+t0.Bounds.W > addBtn.Bounds.X+1 {
		t.Fatalf("tab 0 not revealed after KeyHome: tab=%+v trigger=%+v add=%+v", t0.Bounds, trigger.Bounds, addBtn.Bounds)
	}
	tt.Key(0, ui.KeyRight)
	tt.Advance(200 * time.Millisecond)
	if selected != "1" {
		t.Fatalf("KeyRight selected = %q, want 1", selected)
	}
	// Hovering over the overflowing TabsDeck strip must not expose a horizontal
	// scrollbar at the bottom edge of the viewport; clicking near the bottom of
	// tab 2 still selects tab 2 instead of dragging a scrollbar thumb.
	t2, _ = tt.AccessByRole(ui.RoleTab, "Beta Notes")
	tt.Move(t2.Bounds.X+t2.Bounds.W/2, t2.Bounds.Y+t2.Bounds.H-1)
	tt.Advance(50 * time.Millisecond)
	tt.ClickAt(t2.Bounds.X+t2.Bounds.W/2, t2.Bounds.Y+t2.Bounds.H-1)
	tt.Advance(200 * time.Millisecond)
	if selected != "2" {
		t.Fatalf("bottom-edge click on overflowing deck tab did not select tab 2 (got %q); horizontal scrollbar may be intercepting input", selected)
	}
	assertNoScrollArrows(t, tt)
	assertNoIdleFrames(t, tt, &builds)
}

func t0Tab(t *testing.T, tt *ui.Tester, label string) (*ui.Tester, ui.AccessInfo) {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleTab, label)
	if !ok {
		t.Fatalf("missing tab %q", label)
	}
	return tt, a
}

func TestTabOverflowCompressDynamicTrailingAndEmptyItemsSettle(t *testing.T) {
	selected := ""
	trailingW := float32(48)
	showTrailing := true
	var items []tabs.TabItem
	restored := ""
	builds := 0

	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		var trailing func(*ui.Context)
		if showTrailing {
			w := trailingW
			trailing = func(c *ui.Context) {
				ui.Box(c.Key("trail-box")).Width(w).Height(24).Role(ui.RoleGroup).Label("Trailing Slot")
			}
		}
		tabs.Tabs(c, &selected, items, tabs.Options{
			Variant:      tabs.TabsLine,
			Overflow:     tabs.TabOverflowCompress,
			Compact:      true,
			ReduceMotion: true,
			OnAdd:        func() {},
			Trailing:     trailing,
			Search: &tabs.TabSearchOptions{
				Label: "Search tabs",
				RecentlyClosed: []tabs.TabSearchEntry{
					{ID: "closed-1", Label: "Archived Doc", Subtitle: "docs/archive.md"},
				},
				OnRestoreClosed: func(id string) { restored = id },
			},
		})
	}, 720, 240)
	tt.SetLocale("en")
	tt.Advance(200 * time.Millisecond)

	// N = 0 renders trigger, +, spacer, trailing cleanly with zero rebuild loops.
	assertNoScrollArrows(t, tt)
	assertNoIdleFrames(t, tt, &builds)
	trigger, okTrig := tt.AccessByRole(ui.RoleButton, "Search tabs")
	addBtn, okAdd := tt.AccessByRole(ui.RoleButton, "Add tab")
	trail, okTrail := tt.AccessByRole(ui.RoleGroup, "Trailing Slot")
	if !okTrig || !okAdd || !okTrail {
		t.Fatalf("N=0 missing controls: trig=%t add=%t trail=%t", okTrig, okAdd, okTrail)
	}
	if addBtn.Bounds.X-(trigger.Bounds.X+trigger.Bounds.W) > 16 {
		t.Fatalf("N=0 add button did not hug trigger: trig=%+v add=%+v", trigger.Bounds, addBtn.Bounds)
	}
	if trail.Bounds.X < 650 {
		t.Fatalf("N=0 trailing slot did not dock right: %+v", trail.Bounds)
	}

	// Search popover still restores recently closed entries when N = 0.
	clickAccess(tt, trigger)
	tt.Frame()
	if err := tt.Click("Archived Doc"); err != nil {
		t.Fatalf("click Archived Doc when N=0: %v", err)
	}
	if restored != "closed-1" {
		t.Fatalf("restored = %q, want closed-1", restored)
	}
	assertNoIdleFrames(t, tt, &builds)

	// Grow to 6 tabs and resize Trailing dynamically — widths adjust cleanly without oscillation.
	items = make([]tabs.TabItem, 6)
	for i := range items {
		items[i] = tabs.TabItem{ID: fmt.Sprint(i), Label: fmt.Sprintf("Tab %d", i)}
	}
	selected = "0"
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	assertNoIdleFrames(t, tt, &builds)
	wSmall, _ := tt.AccessByRole(ui.RoleTab, "Tab 0")

	trailingW = 240
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	assertNoIdleFrames(t, tt, &builds)
	wWide, _ := tt.AccessByRole(ui.RoleTab, "Tab 0")
	if wWide.Bounds.W >= wSmall.Bounds.W-20 {
		t.Fatalf("expected tabs to shrink when trailing grew: before=%.1f after=%.1f", wSmall.Bounds.W, wWide.Bounds.W)
	}

	showTrailing = false
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	assertNoIdleFrames(t, tt, &builds)
	wNone, _ := tt.AccessByRole(ui.RoleTab, "Tab 0")
	if wNone.Bounds.W <= wSmall.Bounds.W {
		t.Fatalf("expected tabs to expand when trailing removed: small=%.1f none=%.1f", wSmall.Bounds.W, wNone.Bounds.W)
	}

	// Return back to N = 0 cleanly.
	items = nil
	showTrailing = true
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if selected != "" {
		t.Fatalf("expected empty selected ID when N=0, got %q", selected)
	}
	assertNoIdleFrames(t, tt, &builds)
}

func TestTabSearchPopoverFilterSelectCloseDisabledAndRecent(t *testing.T) {
	selected := "alpha"
	items := []tabs.TabItem{
		{ID: "alpha", Label: "Overview", Subtitle: "workspace/home", Icon: icons.FileText(), Closable: true},
		{ID: "beta", Label: "API Spec", Subtitle: "docs/openapi.yaml", Closable: true},
		{ID: "locked", Label: "System Log", Subtitle: "readonly/audit", Disabled: true, Closable: true},
		{ID: "gamma", Label: "Release Notes", Subtitle: "changelog/v2", Closable: true},
	}
	recent := []tabs.TabSearchEntry{
		{ID: "old-1", Label: "Draft Plan", Subtitle: "notes/q4", Icon: icons.FileText()},
		{ID: "old-2", Label: "Metrics Snapshot", Subtitle: "reports/openapi"},
	}
	allowClose := true
	var closedIDs []string
	var restoredID string
	builds := 0

	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		tabs.Tabs(c, &selected, items, tabs.Options{
			Overflow:     tabs.TabOverflowCompress,
			Compact:      true,
			ReduceMotion: true,
			OnClose: func(id string) {
				closedIDs = append(closedIDs, id)
				if !allowClose {
					return
				}
				for i := range items {
					if items[i].ID == id {
						items = append(items[:i], items[i+1:]...)
						break
					}
				}
			},
			Search: &tabs.TabSearchOptions{
				Label:           "Search tabs",
				Placeholder:     "Filter open tabs…",
				ShortcutHint:    "Ctrl+Shift+A",
				EnableShortcut:  true,
				RecentlyClosed:  recent,
				OnRestoreClosed: func(id string) { restoredID = id },
			},
		})
	}, 900, 560)
	tt.SetLocale("en")
	tt.Advance(200 * time.Millisecond)

	// Open popover by clicking trigger.
	trigger, ok := tt.AccessByRole(ui.RoleButton, "Search tabs")
	if !ok || trigger.Expanded || trigger.HasPopup != ui.PopupDialog {
		t.Fatalf("unexpected search trigger access info: ok=%t info=%+v", ok, trigger)
	}
	clickAccess(tt, trigger)
	tt.Frame()

	dlg, ok := tt.AccessByRole(ui.RoleDialog, "Search tabs")
	if !ok {
		t.Fatal("tab search popover did not open")
	}
	if math.Abs(float64(dlg.Bounds.W-320)) > 1 || dlg.Bounds.H > 440.5 {
		t.Fatalf("popover bounds out of spec: %+v", dlg.Bounds)
	}
	if !tt.HasText("Ctrl+Shift+A") {
		t.Fatal("shortcut hint badge not rendered")
	}
	// Search input must be autofocused.
	searchBox, ok := accessInRect(tt, dlg.Bounds, ui.RoleTextField, "Search tabs")
	if !ok || !searchBox.Focused {
		t.Fatalf("search input not autofocused: ok=%t info=%+v", ok, searchBox)
	}

	// Active tab displays selected state in popover (RoleButton maps Selected to Checked).
	overviewRow, ok := accessInRect(tt, dlg.Bounds, ui.RoleButton, "Overview")
	if !ok || (!overviewRow.Selected && !overviewRow.Checked) {
		t.Fatalf("active tab missing selected indicator in popover: ok=%t info=%+v", ok, overviewRow)
	}
	betaRow, ok := accessInRect(tt, dlg.Bounds, ui.RoleButton, "API Spec")
	if !ok || betaRow.Selected || betaRow.Checked {
		t.Fatalf("inactive tab unexpectedly marked selected in popover: ok=%t info=%+v", ok, betaRow)
	}

	// Disabled tab cannot be activated or closed via search.
	lockedRow, ok := accessInRect(tt, dlg.Bounds, ui.RoleButton, "System Log")
	if !ok || !lockedRow.Disabled {
		t.Fatalf("disabled tab must stay disabled in popover: ok=%t info=%+v", ok, lockedRow)
	}
	lockedClose, ok := accessInRect(tt, dlg.Bounds, ui.RoleButton, "Close System Log")
	if !ok || !lockedClose.Disabled {
		t.Fatalf("disabled tab close button must stay disabled: ok=%t info=%+v", ok, lockedClose)
	}
	clickAccess(tt, lockedRow)
	clickAccess(tt, lockedClose)
	if selected != "alpha" || len(closedIDs) != 0 {
		t.Fatalf("disabled tab reacted in popover: selected=%q closed=%v", selected, closedIDs)
	}

	// Filter case-insensitively by Subtitle across both open and recently closed.
	clickAccess(tt, searchBox)
	tt.Type("OPENAPI")
	tt.Frame()
	dlg, _ = tt.AccessByRole(ui.RoleDialog, "Search tabs")
	if _, ok := accessInRect(tt, dlg.Bounds, ui.RoleButton, "API Spec"); !ok {
		t.Fatal("expected API Spec to match subtitle query OPENAPI")
	}
	if _, ok := accessInRect(tt, dlg.Bounds, ui.RoleButton, "Overview"); ok {
		t.Fatal("Overview should be filtered out by OPENAPI")
	}
	if _, ok := accessInRect(tt, dlg.Bounds, ui.RoleButton, "Metrics Snapshot"); !ok {
		t.Fatal("expected recently closed Metrics Snapshot to match subtitle query OPENAPI")
	}
	if _, ok := accessInRect(tt, dlg.Bounds, ui.RoleButton, "Draft Plan"); ok {
		t.Fatal("Draft Plan should be filtered out by OPENAPI")
	}

	// Non-matching query displays empty state and hides both sections.
	tt.Type("zzz-no-match")
	tt.Frame()
	if !tt.HasText("No matching tabs") {
		t.Fatal("missing empty match message")
	}
	if tt.HasText("Recently closed") {
		t.Fatal("recently closed section should not render when zero entries match query")
	}

	// First Escape clears query without closing popover.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	dlg, ok = tt.AccessByRole(ui.RoleDialog, "Search tabs")
	if !ok {
		t.Fatal("first Escape closed popover instead of clearing query")
	}
	if _, ok := accessInRect(tt, dlg.Bounds, ui.RoleButton, "Overview"); !ok {
		t.Fatal("clearing query with Escape did not restore all open tabs")
	}

	// Closing a tab via popover close button keeps popover open; host refusal is respected.
	allowClose = false
	betaClose, ok := accessInRect(tt, dlg.Bounds, ui.RoleButton, "Close API Spec")
	if !ok {
		t.Fatal("missing Close API Spec inside popover")
	}
	clickAccess(tt, betaClose)
	tt.Frame()
	dlg, ok = tt.AccessByRole(ui.RoleDialog, "Search tabs")
	if !ok {
		t.Fatal("refused close button closed popover")
	}
	if len(closedIDs) != 1 || closedIDs[0] != "beta" {
		t.Fatalf("closedIDs = %v, want [beta]", closedIDs)
	}
	if _, ok := accessInRect(tt, dlg.Bounds, ui.RoleButton, "API Spec"); !ok {
		t.Fatal("refused close removed API Spec from popover")
	}

	// Accepted close removes the item while keeping popover open for pruning another tab.
	allowClose = true
	betaClose, _ = accessInRect(tt, dlg.Bounds, ui.RoleButton, "Close API Spec")
	clickAccess(tt, betaClose)
	tt.Frame()
	dlg, ok = tt.AccessByRole(ui.RoleDialog, "Search tabs")
	if !ok {
		t.Fatal("accepted close inside popover closed popover")
	}
	if _, ok := accessInRect(tt, dlg.Bounds, ui.RoleButton, "API Spec"); ok {
		t.Fatal("API Spec still listed after accepted close")
	}
	// Prune the currently active tab too while keeping the popover open.
	alphaClose, ok := accessInRect(tt, dlg.Bounds, ui.RoleButton, "Close Overview")
	if !ok {
		t.Fatal("missing Close Overview for sequential pruning")
	}
	clickAccess(tt, alphaClose)
	tt.Frame()
	dlg, ok = tt.AccessByRole(ui.RoleDialog, "Search tabs")
	if !ok {
		t.Fatal("second sequential close inside popover closed popover")
	}
	if _, ok := accessInRect(tt, dlg.Bounds, ui.RoleButton, "Overview"); ok {
		t.Fatal("Overview still listed after sequential close")
	}
	if selected != "gamma" {
		t.Fatalf("closing active tab did not advance selection to enabled tab gamma: got %q", selected)
	}

	// Recently closed section collapses and expands cleanly.
	recentToggle, ok := accessInRect(tt, dlg.Bounds, ui.RoleButton, "Recently closed")
	if !ok || !recentToggle.Expanded {
		t.Fatalf("recently closed toggle should default expanded: ok=%t info=%+v", ok, recentToggle)
	}
	clickAccess(tt, recentToggle)
	tt.Frame()
	dlg, _ = tt.AccessByRole(ui.RoleDialog, "Search tabs")
	recentToggle, _ = accessInRect(tt, dlg.Bounds, ui.RoleButton, "Recently closed")
	if recentToggle.Expanded {
		t.Fatal("recently closed toggle did not collapse")
	}
	if _, ok := accessInRect(tt, dlg.Bounds, ui.RoleButton, "Draft Plan"); ok {
		t.Fatal("collapsed recently closed section still rendered rows")
	}
	clickAccess(tt, recentToggle)
	tt.Frame()
	dlg, _ = tt.AccessByRole(ui.RoleDialog, "Search tabs")
	draftRow, ok := accessInRect(tt, dlg.Bounds, ui.RoleButton, "Draft Plan")
	if !ok {
		t.Fatal("re-expanded recently closed section missing Draft Plan")
	}

	// Clicking a recently closed row calls OnRestoreClosed and closes popover.
	clickAccess(tt, draftRow)
	tt.Frame()
	if restoredID != "old-1" {
		t.Fatalf("restoredID = %q, want old-1", restoredID)
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Search tabs"); ok {
		t.Fatal("popover remained open after restoring recently closed tab")
	}

	// Re-open, filter by Label, click Release Notes: selects tab, closes popover, resets query.
	trigger, _ = tt.AccessByRole(ui.RoleButton, "Search tabs")
	clickAccess(tt, trigger)
	tt.Frame()
	tt.Type("release")
	tt.Frame()
	dlg, _ = tt.AccessByRole(ui.RoleDialog, "Search tabs")
	gammaRow, ok := accessInRect(tt, dlg.Bounds, ui.RoleButton, "Release Notes")
	if !ok {
		t.Fatal("Release Notes missing after filtering by label")
	}
	clickAccess(tt, gammaRow)
	tt.Frame()
	if selected != "gamma" {
		t.Fatalf("selected = %q, want gamma", selected)
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Search tabs"); ok {
		t.Fatal("popover remained open after selecting open tab")
	}

	// Re-open verifies query was reset on close; second Escape closes and restores focus to trigger.
	trigger, _ = tt.AccessByRole(ui.RoleButton, "Search tabs")
	clickAccess(tt, trigger)
	tt.Frame()
	dlg, _ = tt.AccessByRole(ui.RoleDialog, "Search tabs")
	searchBox, _ = accessInRect(tt, dlg.Bounds, ui.RoleTextField, "Search tabs")
	if searchBox.Value != "" {
		t.Fatalf("query was not reset on close: got %q", searchBox.Value)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Search tabs"); ok {
		t.Fatal("Escape on empty query did not close popover")
	}
	if !tt.Focused("Search tabs") {
		t.Fatal("Escape did not restore focus to search trigger")
	}

	// Empty RecentlyClosed omits the section entirely.
	recent = nil
	clickAccess(tt, trigger)
	tt.Frame()
	if tt.HasText("Recently closed") {
		t.Fatal("Recently closed section rendered when slice is empty")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	assertNoIdleFrames(t, tt, &builds)
}

func TestTabSearchShortcutScopingAndEscapeRestore(t *testing.T) {
	selA, selB, selHintOnly := "a1", "b1", "h1"
	showModal := false

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Gap(8).Children(func() {
			button.Button(c.Key("outside"), "Outside action", button.Options{
				Style: button.Style{ReduceMotion: true},
			})
			tabs.Tabs(c.Key("strip-a"), &selA, []tabs.TabItem{
				{ID: "a1", Label: "Alpha One", Content: func(c *ui.Context) {
					button.Button(c.Key("panel-action-a"), "Panel Action A", button.Options{
						Style: button.Style{ReduceMotion: true},
					})
				}},
				{ID: "a2", Label: "Alpha Two"},
			}, tabs.Options{
				Overflow:     tabs.TabOverflowCompress,
				ReduceMotion: true,
				Search: &tabs.TabSearchOptions{
					Label:          "Search strip A",
					EnableShortcut: true,
					ShortcutHint:   "Ctrl+Shift+A",
				},
			})
			tabs.Tabs(c.Key("strip-b"), &selB, []tabs.TabItem{
				{ID: "b1", Label: "Beta One"},
			}, tabs.Options{
				Overflow:     tabs.TabOverflowCompress,
				ReduceMotion: true,
				Search: &tabs.TabSearchOptions{
					Label:          "Search strip B",
					EnableShortcut: true,
				},
			})
			tabs.Tabs(c.Key("strip-hint"), &selHintOnly, []tabs.TabItem{
				{ID: "h1", Label: "Hint Only Tab"},
			}, tabs.Options{
				Overflow:     tabs.TabOverflowCompress,
				ReduceMotion: true,
				Search: &tabs.TabSearchOptions{
					Label:          "Search hint only",
					EnableShortcut: false,
					ShortcutHint:   "Ctrl+Shift+A",
				},
			})
			surface.Surface(c.Key("modal"), &showModal, surface.Options{Label: "Blocking modal"}, nil, func() {
				button.Button(c.Key("modal-btn"), "Modal button", button.Options{
					Style: button.Style{ReduceMotion: true},
				})
			}, nil, nil)
		})
	}, 800, 520)
	tt.SetLocale("en")
	tt.Advance(200 * time.Millisecond)

	// Unfocused / outside focus: shortcut must not open any popover.
	if err := tt.Click("Outside action"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyA)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Search strip A"); ok {
		t.Fatal("shortcut fired while focus was outside strip A")
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Search strip B"); ok {
		t.Fatal("shortcut fired while focus was outside strip B")
	}

	// Focus inside strip A's active panel opens ONLY strip A's popover.
	if err := tt.Click("Panel Action A"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyA)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Search strip A"); !ok {
		t.Fatal("Ctrl+Shift+A did not open strip A search from active panel")
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Search strip B"); ok {
		t.Fatal("Ctrl+Shift+A hijacked sibling strip B")
	}
	// Type query, first Escape clears, second Escape closes and restores focus to strip A's trigger.
	tt.Type("two")
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Search strip A"); !ok {
		t.Fatal("first Escape closed shortcut-opened popover instead of clearing query")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Search strip A"); ok {
		t.Fatal("second Escape did not close shortcut-opened popover")
	}
	if !tt.Focused("Search strip A") {
		t.Fatal("second Escape did not restore focus to strip A trigger")
	}

	// Focus on strip B tab opens ONLY strip B.
	if err := tt.Click("Beta One"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyA)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Search strip B"); !ok {
		t.Fatal("Ctrl+Shift+A did not open strip B search from focused tab")
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Search strip A"); ok {
		t.Fatal("Ctrl+Shift+A hijacked sibling strip A")
	}
	// Outside click closes popover and focuses the clicked outside control without stealing focus back.
	if err := tt.Click("Outside action"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Search strip B"); ok {
		t.Fatal("outside click did not close popover")
	}
	if !tt.Focused("Outside action") {
		t.Fatal("outside click lost focus to search trigger")
	}

	// EnableShortcut: false with non-empty ShortcutHint must NOT bind shortcut.
	if err := tt.Click("Hint Only Tab"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyA)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Search hint only"); ok {
		t.Fatal("ShortcutHint enabled keyboard shortcut despite EnableShortcut: false")
	}

	// Modal dialog blocks Tabs shortcut even when strip A previously held focus.
	if err := tt.Click("Alpha One"); err != nil {
		t.Fatal(err)
	}
	showModal = true
	tt.Frame()
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyA)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Search strip A"); ok {
		t.Fatal("shortcut fired while a modal dialog was open")
	}
}

func TestTabSearchNilDisabledAndKeyboardCloseFocus(t *testing.T) {
	selected := "one"
	items := []tabs.TabItem{
		{ID: "one", Label: "One", Closable: true},
		{ID: "two", Label: "Two", Closable: true},
	}
	var search *tabs.TabSearchOptions
	tt := ui.NewTester(func(c *ui.Context) {
		tabs.Tabs(c, &selected, items, tabs.Options{
			Overflow:     tabs.TabOverflowCompress,
			ReduceMotion: true,
			Search:       search,
			OnClose: func(id string) {
				for i := range items {
					if items[i].ID == id {
						items = append(items[:i], items[i+1:]...)
						break
					}
				}
			},
		})
	}, 600, 360)
	tt.SetLocale("en")
	tt.Advance(100 * time.Millisecond)

	if _, ok := tt.AccessByRole(ui.RoleButton, "Search tabs"); ok {
		t.Fatal("search trigger rendered when Options.Search is nil")
	}

	// Enable search, open popover, Tab to Close Two, press Enter: popover stays open and focus stays inside popover.
	search = &tabs.TabSearchOptions{Label: "Search tabs"}
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	trigger, _ := tt.AccessByRole(ui.RoleButton, "Search tabs")
	clickAccess(tt, trigger)
	tt.Frame()

	// Tab forward until "Close Two" inside popover has focus.
	dlg, _ := tt.AccessByRole(ui.RoleDialog, "Search tabs")
	focusedClose := false
	for range 10 {
		tt.Key(0, ui.KeyTab)
		if cBtn, ok := accessInRect(tt, dlg.Bounds, ui.RoleButton, "Close Two"); ok && cBtn.Focused {
			focusedClose = true
			break
		}
	}
	if !focusedClose {
		t.Fatal("could not Tab to Close Two button inside popover")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	dlg, ok := tt.AccessByRole(ui.RoleDialog, "Search tabs")
	if !ok {
		t.Fatal("keyboard close dismissed popover")
	}
	if len(items) != 1 || items[0].ID != "one" {
		t.Fatalf("unexpected items after keyboard close: %+v", items)
	}
	searchBox, ok := accessInRect(tt, dlg.Bounds, ui.RoleTextField, "Search tabs")
	if !ok || !searchBox.Focused {
		t.Fatalf("focus not recovered to search input after keyboard close: ok=%t info=%+v", ok, searchBox)
	}
}

func TestTabSearchSelectRevealsExtremeOverflowTab(t *testing.T) {
	items := make([]tabs.TabItem, 40)
	for i := range items {
		items[i] = tabs.TabItem{
			ID:       fmt.Sprint(i),
			Label:    fmt.Sprintf("Sheet %d", i),
			Subtitle: fmt.Sprintf("section-%d", i),
		}
	}
	selected := "0"
	tt := ui.NewTester(func(c *ui.Context) {
		tabs.Tabs(c, &selected, items, tabs.Options{
			Overflow:     tabs.TabOverflowCompress,
			Compact:      true,
			ReduceMotion: true,
			OnAdd:        func() {},
			Search:       &tabs.TabSearchOptions{Label: "Search tabs"},
		})
	}, 640, 420)
	tt.SetLocale("en")
	tt.Advance(200 * time.Millisecond)

	trigger, _ := tt.AccessByRole(ui.RoleButton, "Search tabs")
	clickAccess(tt, trigger)
	tt.Frame()
	tt.Type("section-37")
	tt.Frame()
	dlg, _ := tt.AccessByRole(ui.RoleDialog, "Search tabs")
	row, ok := accessInRect(tt, dlg.Bounds, ui.RoleButton, "Sheet 37")
	if !ok {
		t.Fatal("Sheet 37 missing from filtered search results")
	}
	clickAccess(tt, row)
	tt.Advance(300 * time.Millisecond)
	if selected != "37" {
		t.Fatalf("selected = %q, want 37", selected)
	}
	t37, _ := tt.AccessByRole(ui.RoleTab, "Sheet 37")
	addBtn, _ := tt.AccessByRole(ui.RoleButton, "Add tab")
	if t37.Bounds.X < trigger.Bounds.X+trigger.Bounds.W-1 || t37.Bounds.X+t37.Bounds.W > addBtn.Bounds.X+1 {
		t.Fatalf("selected extreme-overflow tab not revealed: tab=%+v trigger=%+v add=%+v", t37.Bounds, trigger.Bounds, addBtn.Bounds)
	}
}

func TestTabSearchLeadingTriggerRTLAndChineseLocale(t *testing.T) {
	selected := "a"
	tt := ui.NewTester(func(c *ui.Context) {
		tabs.Tabs(c, &selected, []tabs.TabItem{{ID: "a", Label: "首页"}}, tabs.Options{
			Overflow:     tabs.TabOverflowCompress,
			ReduceMotion: true,
			Search: &tabs.TabSearchOptions{
				RecentlyClosed: []tabs.TabSearchEntry{{ID: "r1", Label: "历史记录"}},
			},
		})
	}, 640, 400)
	tt.SetLocale("zh-Hans")
	tt.SetDirection(ui.RightToLeft)
	tt.Advance(200 * time.Millisecond)

	trigger, ok := tt.AccessByRole(ui.RoleButton, "搜索标签页")
	if !ok {
		t.Fatal("missing localized zh-Hans search trigger")
	}
	tabA, _ := tt.AccessByRole(ui.RoleTab, "首页")
	if trigger.Bounds.X <= tabA.Bounds.X {
		t.Fatalf("RTL leading trigger must sit right of first tab: trigger=%+v tab=%+v", trigger.Bounds, tabA.Bounds)
	}
	clickAccess(tt, trigger)
	tt.Frame()
	if !tt.HasText("打开的标签页") || !tt.HasText("最近关闭的标签页") {
		t.Fatalf("missing zh-Hans popover section headings: %v", tt.Texts())
	}
	tt.Type("不存在")
	tt.Frame()
	if !tt.HasText("没有匹配的标签页") {
		t.Fatal("missing zh-Hans empty match text")
	}
}

func TestTabOverflowCompressDragReorderRelaxedAndCompressed(t *testing.T) {
	for _, tc := range []struct {
		name  string
		count int
		hostW int
	}{
		{"relaxed", 4, 960},
		{"compressed", 12, 960},
		{"icon-only", 18, 860},
	} {
		t.Run(tc.name, func(t *testing.T) {
			items := make([]tabs.TabItem, tc.count)
			for i := range items {
				items[i] = tabs.TabItem{
					ID:    fmt.Sprintf("t%d", i),
					Label: fmt.Sprintf("Tab %d", i),
					Icon:  icons.FileText(),
				}
			}
			selected := "t3"
			var gotID string
			var gotTo, calls int
			tt := ui.NewTester(func(c *ui.Context) {
				tabs.Tabs(c, &selected, items, tabs.Options{
					Variant:      tabs.TabsDeck,
					Overflow:     tabs.TabOverflowCompress,
					Compact:      true,
					ReduceMotion: true,
					OnAdd:        func() {},
					Search:       &tabs.TabSearchOptions{Label: "Search tabs"},
					OnReorder: func(id string, to int) {
						gotID, gotTo = id, to
						calls++
						for i := range items {
							if items[i].ID == id {
								items = moveSliceItem(items, i, to)
								break
							}
						}
					},
				})
			}, tc.hostW, 180)
			tt.SetLocale("en")
			tt.Advance(200 * time.Millisecond)

			x0, y0, tab0 := tabCenter(t, tt, "Tab 0")
			x2, _, _ := tabCenter(t, tt, "Tab 2")
			if tc.name == "compressed" && (tab0.W < 56 || tab0.W >= 110) {
				t.Fatalf("expected compressed width in [56, 110), got %.1f", tab0.W)
			}
			if tc.name == "icon-only" && tab0.W >= 56 {
				t.Fatalf("expected icon-only width < 56, got %.1f", tab0.W)
			}

			tt.Press(x0, y0)
			tt.Move(x0+8, y0)
			tt.Move(x2+tab0.W*0.25, y0)
			tt.Release(x2+tab0.W*0.25, y0)
			tt.Advance(500 * time.Millisecond)

			if calls != 1 || gotID != "t0" || gotTo != 2 {
				t.Fatalf("reorder = (%q, %d) calls=%d, want (t0, 2) calls=1", gotID, gotTo, calls)
			}
			if selected != "t3" {
				t.Fatalf("drag reorder changed selection to %q, want t3", selected)
			}
			if items[2].ID != "t0" {
				t.Fatalf("unexpected reordered slice: %q at index 2", items[2].ID)
			}
			if tt.FramePending() {
				t.Fatal("drag reorder left pending animation frames")
			}
		})
	}
}

func TestTabsOnSelectAndSubtitleTooltip(t *testing.T) {
	selected := "a"
	var activations []string
	items := []tabs.TabItem{
		{ID: "a", Label: "README.md", Subtitle: "Session A · README.md", Closable: true},
		{ID: "b", Label: "README.md", Subtitle: "Session B · docs/README.md", Closable: true},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		tabs.Tabs(c, &selected, items, tabs.Options{
			Variant:      tabs.TabsDeck,
			Overflow:     tabs.TabOverflowCompress,
			Compact:      true,
			ReduceMotion: true,
			Search:       &tabs.TabSearchOptions{Label: "Search tabs"},
			OnSelect:     func(id string) { activations = append(activations, id) },
			OnClose:      func(string) {},
		})
	}, 640, 200)
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Normal renders and programmatic changes never fire OnSelect.
	if len(activations) != 0 {
		t.Fatalf("initial render fired OnSelect: %v", activations)
	}
	selected = "b"
	tt.Frame()
	if len(activations) != 0 {
		t.Fatalf("programmatic selection fired OnSelect: %v", activations)
	}

	// Collect both README.md tab elements.
	var tabNodes []ui.AccessInfo
	for _, n := range tt.AccessAll() {
		if n.Role == ui.RoleTab && n.Name == "README.md" {
			tabNodes = append(tabNodes, n)
		}
	}
	if len(tabNodes) != 2 {
		t.Fatalf("expected 2 README.md tabs, got %d", len(tabNodes))
	}

	// Re-clicking already-active tab B fires OnSelect("b") exactly once.
	clickAccess(tt, tabNodes[1])
	tt.Frame()
	if !slices.Equal(activations, []string{"b"}) {
		t.Fatalf("re-click active tab activations = %v, want [b]", activations)
	}
	// Hovering tab B after leaving reveals tooltip with Subtitle for duplicate filename disambiguation.
	tt.Move(600, 180)
	tt.Frame()
	tt.Move(tabNodes[1].Bounds.X+tabNodes[1].Bounds.W/2, tabNodes[1].Bounds.Y+tabNodes[1].Bounds.H/2)
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "README.md\nSession B · docs/README.md"); !ok {
		t.Fatal("expected tab tooltip to include Subtitle for duplicate filename disambiguation")
	}

	// Clicking tab A switches selection and fires OnSelect("a").
	clickAccess(tt, tabNodes[0])
	tt.Frame()
	if selected != "a" || !slices.Equal(activations, []string{"b", "a"}) {
		t.Fatalf("switch to tab A: selected=%q activations=%v", selected, activations)
	}

	// Keyboard arrow navigation switches to tab B, fires OnSelect("b"), and surfaces tab B's Subtitle tooltip.
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if selected != "b" || !slices.Equal(activations, []string{"b", "a", "b"}) {
		t.Fatalf("arrow switch to tab B: selected=%q activations=%v", selected, activations)
	}
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "README.md\nSession B · docs/README.md"); !ok {
		t.Fatal("expected focus tooltip to include Subtitle for tab B")
	}

	// Extra idle frames never re-fire OnSelect.
	tt.Frame()
	tt.Frame()
	if len(activations) != 3 {
		t.Fatalf("idle frames re-fired OnSelect: %v", activations)
	}

	// Choosing tab A from search popover fires OnSelect("a"), then re-selecting tab A also fires OnSelect("a").
	for _, wantLen := range []int{4, 5} {
		if err := tt.Click("Search tabs"); err != nil {
			t.Fatalf("open search: %v", err)
		}
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if len(activations) != wantLen || activations[wantLen-1] != "a" {
			t.Fatalf("search select activations = %v, want len %d ending in a", activations, wantLen)
		}
	}
}
