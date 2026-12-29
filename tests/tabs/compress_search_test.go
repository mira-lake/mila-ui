package tabs_test

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/tabs"
)

func TestTabHideAddButtonStaticOmitsAddButton(t *testing.T) {
	items := []tabs.Item{
		{ID: "a", Label: "Alpha", Content: func() { ui.Text("Draft") }},
		{ID: "b", Label: "Beta"},
		{ID: "c", Label: "Gamma"},
	}

	// HideAddButton: true omits the add button even when OnAdd is provided.
	var hiddenW float32
	{
		selected := ui.NewSignal("a")
		h := testkit.New(t, func() {
			tabs.Tabs(selected, items, tabs.Options{
				Variant:       tabs.Deck,
				Overflow:      tabs.TabOverflowCompress,
				Compact:       true,
				HideAddButton: true,
				OnAdd:         func() { t.Fatal("hidden add button fired") },
			})
		}, testkit.WithSize(480, 200), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(3)
		if _, found := h.AccessByRole(ui.RoleButton, "Add tab"); found {
			t.Fatal("add button rendered despite HideAddButton: true")
		}
		tab, ok := h.AccessByRole(ui.RoleTab, "Alpha")
		if !ok || tab.Bounds.W <= 0 || !h.HasText("Draft") {
			t.Fatalf("tab bounds=%v missing content", tab.Bounds)
		}
		hiddenW = tab.Bounds.W
	}

	// HideAddButton: false shows the add button, shrinks compressed tabs accordingly, and fires OnAdd.
	{
		selected := ui.NewSignal("a")
		added := 0
		h := testkit.New(t, func() {
			tabs.Tabs(selected, items, tabs.Options{
				Variant:  tabs.Deck,
				Overflow: tabs.TabOverflowCompress,
				Compact:  true,
				OnAdd:    func() { added++ },
			})
		}, testkit.WithSize(480, 200), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(3)
		add, found := h.AccessByRole(ui.RoleButton, "Add tab")
		tab, ok := h.AccessByRole(ui.RoleTab, "Alpha")
		if !ok || !found || add.Disabled || add.Offscreen {
			t.Fatalf("expected visible add button: found=%v add=%+v", found, add)
		}
		if hiddenW <= tab.Bounds.W {
			t.Fatalf("expected hidden-add tab width (%.1f) > shown-add width (%.1f)", hiddenW, tab.Bounds.W)
		}
		h.ClickAt(add.Bounds.Center())
		if added != 1 {
			t.Fatalf("expected one add request, got %d", added)
		}
	}
}

func TestTabOverflowCompressTwoTabsAddButtonHugsLastTab(t *testing.T) {
	for _, variant := range []tabs.Variant{tabs.Line, tabs.Deck} {
		for _, compact := range []bool{false, true} {
			for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
				name := fmt.Sprintf("variant=%d/compact=%t/dir=%v", variant, compact, dir)
				t.Run(name, func(t *testing.T) {
					selected := ui.NewSignal("a")
					withSubtitle := ui.NewSignal(false)
					h := testkit.New(t, func() {
						tabs.Tabs(selected, func() []tabs.Item {
							items := []tabs.Item{
								{ID: "a", Label: "Alpha", Closable: true},
								{ID: "b", Label: "Beta", Closable: true},
							}
							if withSubtitle.Get() {
								items[0].Subtitle = "packages/core/very-long-secondary-metadata-path"
								items[1].Subtitle = "packages/runtime/another-long-subtitle-entry"
							}
							return items
						}, tabs.Options{
							Variant:  variant,
							Overflow: tabs.TabOverflowCompress,
							Compact:  compact,
							OnAdd:    func() {},
							OnClose:  func(string) {},
							Trailing: func() {
								button.IconButton("Strip action", icons.Settings(), button.Style{
									Variant: button.Quiet,
									Size:    button.Compact,
								})
							},
						})
					}, testkit.WithSize(1000, 200), testkit.WithReduceMotion(true))
					h.SetLocale("en")
					h.SetDirection(dir)
					h.Advance(200 * time.Millisecond)

					assertNoScrollArrows(t, h)
					assertNoIdleFrames(t, h)

					tabA, okA := h.AccessByRole(ui.RoleTab, "Alpha")
					tabB, okB := h.AccessByRole(ui.RoleTab, "Beta")
					addBtn, okAdd := h.AccessByRole(ui.RoleButton, "Add tab")
					trailBtn, okTrail := h.AccessByRole(ui.RoleButton, "Strip action")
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
					withSubtitle.Set(true)
					h.Frame()
					h.Advance(200 * time.Millisecond)
					tabAAfter, _ := h.AccessByRole(ui.RoleTab, "Alpha")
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
	count := ui.NewSignal(2)
	selected := ui.NewSignal("0")
	var closed []string

	makeItems := func(n int) []tabs.Item {
		items := make([]tabs.Item, n)
		for i := range items {
			item := tabs.Item{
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

	h := testkit.New(t, func() {
		tabs.Tabs(selected, func() []tabs.Item {
			return makeItems(count.Get())
		}, tabs.Options{
			Variant:  tabs.Deck,
			Overflow: tabs.TabOverflowCompress,
			Compact:  true,
			OnAdd:    func() {},
			OnClose:  func(id string) { closed = append(closed, id) },
			Search:   &tabs.TabSearchOptions{Label: prop.Str("Search tabs")},
		})
	}, testkit.WithSize(hostW, 240), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	setCount := func(n int) {
		count.Set(n)
		h.Frame()
		h.Advance(200 * time.Millisecond)
		assertNoScrollArrows(t, h)
		assertNoIdleFrames(t, h)
	}

	// 2 tabs: relaxed (>= 110 DIP), all closable tabs show close buttons.
	setCount(2)
	if _, ok := h.Find("Close Alpha File"); !ok {
		t.Fatal("active close button missing at 2 tabs")
	}
	if _, ok := h.Find("Close   项目计划"); !ok {
		t.Fatal("inactive close button missing at relaxed width (2 tabs)")
	}

	// 8 tabs: around 112 DIP (>= 110 DIP), still relaxed — icon + label + close on all closable tabs.
	setCount(8)
	t0, _ := h.AccessByRole(ui.RoleTab, "Alpha File")
	if t0.Bounds.W < 110 {
		t.Fatalf("expected 8 tabs to be relaxed >= 110 DIP, got %.1f", t0.Bounds.W)
	}
	if _, ok := h.Find("Close Alpha File"); !ok {
		t.Fatal("active close button missing at 8 tabs")
	}
	if _, ok := h.Find("Close Beta Notes"); !ok {
		t.Fatal("inactive close button missing at 8 tabs (relaxed)")
	}

	// 12 tabs: compact band (56..110 DIP) — inactive close hidden, active close visible.
	setCount(12)
	t0, _ = h.AccessByRole(ui.RoleTab, "Alpha File")
	if t0.Bounds.W < 56 || t0.Bounds.W >= 110 {
		t.Fatalf("expected 12 tabs in [56, 110), got %.1f", t0.Bounds.W)
	}
	if _, ok := h.Find("Close Alpha File"); !ok {
		t.Fatal("active close button missing in compact band (56..110 DIP)")
	}
	if _, ok := h.Find("Close Beta Notes"); ok {
		t.Fatal("inactive close button must be hidden in compact band (56..110 DIP)")
	}
	// Switching active tab transfers close button.
	selected.Set("2")
	h.Frame()
	h.Advance(200 * time.Millisecond)
	if _, ok := h.Find("Close Beta Notes"); !ok {
		t.Fatal("newly active tab missing close button in compact band")
	}
	if _, ok := h.Find("Close Alpha File"); ok {
		t.Fatal("previously active tab retained close button in compact band")
	}
	// Truncated visible label in compact band retains full Tooltip on keyboard focus.
	clickAccess(t0Tab(t, h, "Alpha File"))
	h.Key(0, ui.KeyRight)
	h.Key(0, ui.KeyRight)
	h.Advance(time.Second)
	if _, ok := h.AccessByRole(ui.RoleTooltip, "Beta Notes"); !ok {
		t.Fatal("truncated label tooltip missing in compact band (56..110 DIP)")
	}

	// 17 tabs: 48..55 DIP band — label hidden, active keeps close without clipping, text-only falls back to first rune.
	selected.Set("0")
	setCount(17)
	t0, _ = h.AccessByRole(ui.RoleTab, "Alpha File")
	if t0.Bounds.W < 48 || t0.Bounds.W >= 56 {
		t.Fatalf("expected 17 tabs in [48, 56), got %.1f", t0.Bounds.W)
	}
	activeCloseInfo, ok := h.AccessByRole(ui.RoleButton, "Close Alpha File")
	if !ok {
		t.Fatal("active close button must remain visible at 48..55 DIP")
	}
	if !rectContains(t0.Bounds, activeCloseInfo.Bounds, 0.5) {
		t.Fatalf("active close button clipped outside tab at %.1f DIP: tab=%+v close=%+v", t0.Bounds.W, t0.Bounds, activeCloseInfo.Bounds)
	}
	if _, ok := h.Find("Close Beta Notes"); ok {
		t.Fatal("inactive close button must be hidden at 48..55 DIP")
	}
	// Text-only tabs render their first visible rune (never empty).
	texts := h.Texts()
	if !slices.Contains(texts, "项") {
		t.Fatalf("multi-byte text-only tab did not fall back to first visible rune '项': %v", texts)
	}
	if !slices.Contains(texts, "B") {
		t.Fatalf("ASCII text-only tab did not fall back to first rune 'B': %v", texts)
	}
	// Full accessible Label and Tooltip are preserved when label is hidden.
	if _, ok := h.AccessByRole(ui.RoleTab, "Beta Notes"); !ok {
		t.Fatal("full accessible tab label missing when compressed")
	}
	clickAccess(t0Tab(t, h, "  项目计划"))
	h.Key(0, ui.KeyRight)
	h.Advance(time.Second)
	if _, ok := h.AccessByRole(ui.RoleTooltip, "Beta Notes"); !ok {
		t.Fatal("full tooltip missing on focused compressed tab")
	}
	// Text-only active tab close button also stays inside tab bounds at 48..55 DIP.
	t2, _ := h.AccessByRole(ui.RoleTab, "Beta Notes")
	betaClose, ok := h.Find("Close Beta Notes")
	if !ok || !rectContains(t2.Bounds, betaClose, 0.5) {
		t.Fatalf("text-only active close button missing or clipped: ok=%t tab=%+v close=%+v", ok, t2.Bounds, betaClose)
	}

	// 20 tabs: 32..47 DIP band — both active and inactive close buttons hidden, Delete still works.
	selected.Set("0")
	setCount(20)
	t0, _ = h.AccessByRole(ui.RoleTab, "Alpha File")
	if t0.Bounds.W < 32 || t0.Bounds.W >= 48 {
		t.Fatalf("expected 20 tabs in [32, 48), got %.1f", t0.Bounds.W)
	}
	if _, ok := h.Find("Close Alpha File"); ok {
		t.Fatal("active close button must be hidden below 48 DIP")
	}
	clickAccess(t0Tab(t, h, "Alpha File"))
	h.Frame()
	h.Key(0, ui.KeyDelete)
	if len(closed) != 1 || closed[0] != "0" {
		t.Fatalf("Delete on focused narrow tab did not request close: %v", closed)
	}

	// 40 tabs: extreme overflow clamped to 32 DIP floor, zero scrollbars/arrows, active tab revealed & keyboard navigable.
	selected.Set("39")
	setCount(40)
	t39, ok := h.AccessByRole(ui.RoleTab, "Document 39")
	if !ok {
		t.Fatal("missing Document 39")
	}
	if math.Abs(float64(t39.Bounds.W-32)) > 0.5 {
		t.Fatalf("extreme overflow tab width = %.1f, want 32", t39.Bounds.W)
	}
	addBtn, _ := h.AccessByRole(ui.RoleButton, "Add tab")
	if t39.Bounds.X < 0 || t39.Bounds.X+t39.Bounds.W > addBtn.Bounds.X+1 {
		t.Fatalf("active tab 39 not revealed inside compressed viewport: tab=%+v add=%+v", t39.Bounds, addBtn.Bounds)
	}
	// Keyboard navigation returns to tab 0 and reveals it cleanly.
	clickAccess(h, t39)
	h.Key(0, ui.KeyHome)
	h.Advance(200 * time.Millisecond)
	if selected.Peek() != "0" {
		t.Fatalf("KeyHome selected = %q, want 0", selected.Peek())
	}
	t0, _ = h.AccessByRole(ui.RoleTab, "Alpha File")
	trigger, _ := h.AccessByRole(ui.RoleButton, "Search tabs")
	if t0.Bounds.X < trigger.Bounds.X+trigger.Bounds.W-1 || t0.Bounds.X+t0.Bounds.W > addBtn.Bounds.X+1 {
		t.Fatalf("tab 0 not revealed after KeyHome: tab=%+v trigger=%+v add=%+v", t0.Bounds, trigger.Bounds, addBtn.Bounds)
	}
	h.Key(0, ui.KeyRight)
	h.Advance(200 * time.Millisecond)
	if selected.Peek() != "1" {
		t.Fatalf("KeyRight selected = %q, want 1", selected.Peek())
	}
	// Hovering over the overflowing TabsDeck strip must not expose a horizontal
	// scrollbar at the bottom edge of the viewport; clicking near the bottom of
	// tab 2 still selects tab 2 instead of dragging a scrollbar thumb.
	t2, _ = h.AccessByRole(ui.RoleTab, "Beta Notes")
	h.MoveTo(pt(t2.Bounds.X+t2.Bounds.W/2, t2.Bounds.Y+t2.Bounds.H-1))
	h.Advance(50 * time.Millisecond)
	h.ClickAt(pt(t2.Bounds.X+t2.Bounds.W/2, t2.Bounds.Y+t2.Bounds.H-1))
	h.Advance(200 * time.Millisecond)
	if selected.Peek() != "2" {
		t.Fatalf("bottom-edge click on overflowing deck tab did not select tab 2 (got %q); horizontal scrollbar may be intercepting input", selected.Peek())
	}
	assertNoScrollArrows(t, h)
	assertNoIdleFrames(t, h)
}

func t0Tab(t *testing.T, h *testkit.Harness, label string) (*testkit.Harness, ui.AccessInfo) {
	t.Helper()
	a, ok := h.AccessByRole(ui.RoleTab, label)
	if !ok {
		t.Fatalf("missing tab %q", label)
	}
	return h, a
}

func TestTabOverflowCompressDynamicTrailingAndEmptyItemsSettle(t *testing.T) {
	selected := ui.NewSignal("")
	trailingW := ui.NewSignal[float32](48)
	showTrailing := ui.NewSignal(true)
	items := ui.NewSignalFunc([]tabs.Item(nil), nil)
	restored := ""

	trailBuilder := func() {
		ui.Box().Style(s.Height(24), s.Dynamic(func() s.Attr {
			return s.Width(trailingW.Get())
		})).Role(ui.RoleGroup).Label("Trailing Slot")
	}

	h := testkit.New(t, func() {
		tabs.Tabs(selected, items, tabs.Options{
			Variant:  tabs.Line,
			Overflow: tabs.TabOverflowCompress,
			Compact:  true,
			OnAdd:    func() {},
			Trailing: func() {
				ui.Show(showTrailing, trailBuilder)
			},
			Search: &tabs.TabSearchOptions{
				Label: prop.Str("Search tabs"),
				RecentlyClosed: func() []tabs.TabSearchEntry {
					return []tabs.TabSearchEntry{
						{ID: "closed-1", Label: "Archived Doc", Subtitle: "docs/archive.md"},
					}
				},
				OnRestoreClosed: func(id string) { restored = id },
			},
		})
	}, testkit.WithSize(720, 240), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Advance(200 * time.Millisecond)

	// N = 0 renders trigger, +, spacer, trailing cleanly with zero rebuild loops.
	assertNoScrollArrows(t, h)
	assertNoIdleFrames(t, h)
	trigger, okTrig := h.AccessByRole(ui.RoleButton, "Search tabs")
	addBtn, okAdd := h.AccessByRole(ui.RoleButton, "Add tab")
	trail, okTrail := h.AccessByRole(ui.RoleGroup, "Trailing Slot")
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
	clickAccess(h, trigger)
	h.Frame()
	if err := h.Click("Archived Doc"); err != nil {
		t.Fatalf("click Archived Doc when N=0: %v", err)
	}
	if restored != "closed-1" {
		t.Fatalf("restored = %q, want closed-1", restored)
	}
	assertNoIdleFrames(t, h)

	// Grow to 6 tabs and resize Trailing dynamically — widths adjust cleanly without oscillation.
	six := make([]tabs.Item, 6)
	for i := range six {
		six[i] = tabs.Item{ID: fmt.Sprint(i), Label: fmt.Sprintf("Tab %d", i)}
	}
	items.Set(six)
	selected.Set("0")
	h.Frame()
	h.Advance(200 * time.Millisecond)
	assertNoIdleFrames(t, h)
	wSmall, _ := h.AccessByRole(ui.RoleTab, "Tab 0")

	trailingW.Set(240)
	h.Frame()
	h.Advance(200 * time.Millisecond)
	assertNoIdleFrames(t, h)
	wWide, _ := h.AccessByRole(ui.RoleTab, "Tab 0")
	if wWide.Bounds.W >= wSmall.Bounds.W-20 {
		t.Fatalf("expected tabs to shrink when trailing grew: before=%.1f after=%.1f", wSmall.Bounds.W, wWide.Bounds.W)
	}

	showTrailing.Set(false)
	h.Frame()
	h.Advance(200 * time.Millisecond)
	assertNoIdleFrames(t, h)
	wNone, _ := h.AccessByRole(ui.RoleTab, "Tab 0")
	if wNone.Bounds.W <= wSmall.Bounds.W {
		t.Fatalf("expected tabs to expand when trailing removed: small=%.1f none=%.1f", wSmall.Bounds.W, wNone.Bounds.W)
	}

	// Return back to N = 0 cleanly.
	items.Set(nil)
	showTrailing.Set(true)
	h.Frame()
	h.Advance(200 * time.Millisecond)
	if selected.Peek() != "" {
		t.Fatalf("expected empty selected ID when N=0, got %q", selected.Peek())
	}
	assertNoIdleFrames(t, h)
}

func TestTabSearchPopoverFilterSelectCloseDisabledAndRecent(t *testing.T) {
	selected := ui.NewSignal("alpha")
	items := ui.NewSignalFunc([]tabs.Item{
		{ID: "alpha", Label: "Overview", Subtitle: "workspace/home", Icon: icons.FileText(), Closable: true},
		{ID: "beta", Label: "API Spec", Subtitle: "docs/openapi.yaml", Closable: true},
		{ID: "locked", Label: "System Log", Subtitle: "readonly/audit", Disabled: true, Closable: true},
		{ID: "gamma", Label: "Release Notes", Subtitle: "changelog/v2", Closable: true},
	}, nil)
	recent := ui.NewSignalFunc([]tabs.TabSearchEntry{
		{ID: "old-1", Label: "Draft Plan", Subtitle: "notes/q4", Icon: icons.FileText()},
		{ID: "old-2", Label: "Metrics Snapshot", Subtitle: "reports/openapi"},
	}, nil)
	allowClose := true
	var closedIDs []string
	var restoredID string

	h := testkit.New(t, func() {
		tabs.Tabs(selected, items, tabs.Options{
			Overflow: tabs.TabOverflowCompress,
			Compact:  true,
			OnClose: func(id string) {
				closedIDs = append(closedIDs, id)
				if !allowClose {
					return
				}
				cur := slices.Clone(items.Peek())
				for i := range cur {
					if cur[i].ID == id {
						cur = append(cur[:i], cur[i+1:]...)
						break
					}
				}
				items.Set(cur)
			},
			Search: &tabs.TabSearchOptions{
				Label:           prop.Str("Search tabs"),
				Placeholder:     prop.Str("Filter open tabs…"),
				ShortcutHint:    prop.Str("Ctrl+Shift+A"),
				EnableShortcut:  true,
				RecentlyClosed:  recent.Get,
				OnRestoreClosed: func(id string) { restoredID = id },
			},
		})
	}, testkit.WithSize(900, 560), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Advance(200 * time.Millisecond)

	// Open popover by clicking trigger.
	trigger, ok := h.AccessByRole(ui.RoleButton, "Search tabs")
	if !ok || trigger.Expanded || trigger.HasPopup != ui.PopupDialog {
		t.Fatalf("unexpected search trigger access info: ok=%t info=%+v", ok, trigger)
	}
	clickAccess(h, trigger)
	h.Frame()

	dlg, ok := h.AccessByRole(ui.RoleDialog, "Search tabs")
	if !ok {
		t.Fatal("tab search popover did not open")
	}
	if math.Abs(float64(dlg.Bounds.W-320)) > 1 || dlg.Bounds.H > 440.5 {
		t.Fatalf("popover bounds out of spec: %+v", dlg.Bounds)
	}
	if !h.HasText("Ctrl+Shift+A") {
		t.Fatal("shortcut hint badge not rendered")
	}
	// Search input must be autofocused.
	searchBox, ok := accessInRect(h, dlg.Bounds, ui.RoleTextField, "Search tabs")
	if !ok || !searchBox.Focused {
		t.Fatalf("search input not autofocused: ok=%t info=%+v", ok, searchBox)
	}

	// Active tab displays selected state in popover (RoleButton maps Selected to Checked).
	overviewRow, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Overview")
	if !ok || (!overviewRow.Selected && !overviewRow.Checked) {
		t.Fatalf("active tab missing selected indicator in popover: ok=%t info=%+v", ok, overviewRow)
	}
	betaRow, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "API Spec")
	if !ok || betaRow.Selected || betaRow.Checked {
		t.Fatalf("inactive tab unexpectedly marked selected in popover: ok=%t info=%+v", ok, betaRow)
	}

	// Disabled tab cannot be activated or closed via search.
	lockedRow, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "System Log")
	if !ok || !lockedRow.Disabled {
		t.Fatalf("disabled tab must stay disabled in popover: ok=%t info=%+v", ok, lockedRow)
	}
	lockedClose, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Close System Log")
	if !ok || !lockedClose.Disabled {
		t.Fatalf("disabled tab close button must stay disabled: ok=%t info=%+v", ok, lockedClose)
	}
	clickAccess(h, lockedRow)
	clickAccess(h, lockedClose)
	if selected.Peek() != "alpha" || len(closedIDs) != 0 {
		t.Fatalf("disabled tab reacted in popover: selected=%q closed=%v", selected.Peek(), closedIDs)
	}

	// Filter case-insensitively by Subtitle across both open and recently closed.
	clickAccess(h, searchBox)
	h.Type("OPENAPI")
	h.Frame()
	dlg, _ = h.AccessByRole(ui.RoleDialog, "Search tabs")
	if _, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "API Spec"); !ok {
		t.Fatal("expected API Spec to match subtitle query OPENAPI")
	}
	if _, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Overview"); ok {
		t.Fatal("Overview should be filtered out by OPENAPI")
	}
	if _, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Metrics Snapshot"); !ok {
		t.Fatal("expected recently closed Metrics Snapshot to match subtitle query OPENAPI")
	}
	if _, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Draft Plan"); ok {
		t.Fatal("Draft Plan should be filtered out by OPENAPI")
	}

	// Non-matching query displays empty state and hides both sections.
	h.Type("zzz-no-match")
	h.Frame()
	if !h.HasText("No matching tabs") {
		t.Fatal("missing empty match message")
	}
	if h.HasText("Recently closed") {
		t.Fatal("recently closed section should not render when zero entries match query")
	}

	// First Escape clears query without closing popover.
	h.Key(0, ui.KeyEscape)
	h.Frame()
	dlg, ok = h.AccessByRole(ui.RoleDialog, "Search tabs")
	if !ok {
		t.Fatal("first Escape closed popover instead of clearing query")
	}
	if _, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Overview"); !ok {
		t.Fatal("clearing query with Escape did not restore all open tabs")
	}

	// Closing a tab via popover close button keeps popover open; host refusal is respected.
	allowClose = false
	betaClose, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Close API Spec")
	if !ok {
		t.Fatal("missing Close API Spec inside popover")
	}
	clickAccess(h, betaClose)
	h.Frame()
	dlg, ok = h.AccessByRole(ui.RoleDialog, "Search tabs")
	if !ok {
		t.Fatal("refused close button closed popover")
	}
	if len(closedIDs) != 1 || closedIDs[0] != "beta" {
		t.Fatalf("closedIDs = %v, want [beta]", closedIDs)
	}
	if _, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "API Spec"); !ok {
		t.Fatal("refused close removed API Spec from popover")
	}

	// Accepted close removes the item while keeping popover open for pruning another tab.
	allowClose = true
	betaClose, _ = accessInRect(h, dlg.Bounds, ui.RoleButton, "Close API Spec")
	clickAccess(h, betaClose)
	h.Frame()
	dlg, ok = h.AccessByRole(ui.RoleDialog, "Search tabs")
	if !ok {
		t.Fatal("accepted close inside popover closed popover")
	}
	if _, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "API Spec"); ok {
		t.Fatal("API Spec still listed after accepted close")
	}
	// Prune the currently active tab too while keeping the popover open.
	alphaClose, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Close Overview")
	if !ok {
		t.Fatal("missing Close Overview for sequential pruning")
	}
	clickAccess(h, alphaClose)
	h.Frame()
	dlg, ok = h.AccessByRole(ui.RoleDialog, "Search tabs")
	if !ok {
		t.Fatal("second sequential close inside popover closed popover")
	}
	if _, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Overview"); ok {
		t.Fatal("Overview still listed after sequential close")
	}
	if selected.Peek() != "gamma" {
		t.Fatalf("closing active tab did not advance selection to enabled tab gamma: got %q", selected.Peek())
	}

	// Recently closed section collapses and expands cleanly.
	recentToggle, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Recently closed")
	if !ok || !recentToggle.Expanded {
		t.Fatalf("recently closed toggle should default expanded: ok=%t info=%+v", ok, recentToggle)
	}
	clickAccess(h, recentToggle)
	h.Frame()
	dlg, _ = h.AccessByRole(ui.RoleDialog, "Search tabs")
	recentToggle, _ = accessInRect(h, dlg.Bounds, ui.RoleButton, "Recently closed")
	if recentToggle.Expanded {
		t.Fatal("recently closed toggle did not collapse")
	}
	if _, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Draft Plan"); ok {
		t.Fatal("collapsed recently closed section still rendered rows")
	}
	clickAccess(h, recentToggle)
	h.Frame()
	dlg, _ = h.AccessByRole(ui.RoleDialog, "Search tabs")
	draftRow, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Draft Plan")
	if !ok {
		t.Fatal("re-expanded recently closed section missing Draft Plan")
	}

	// Clicking a recently closed row calls OnRestoreClosed and closes popover.
	clickAccess(h, draftRow)
	h.Frame()
	if restoredID != "old-1" {
		t.Fatalf("restoredID = %q, want old-1", restoredID)
	}
	if _, ok := h.AccessByRole(ui.RoleDialog, "Search tabs"); ok {
		t.Fatal("popover remained open after restoring recently closed tab")
	}

	// Re-open, filter by Label, click Release Notes: selects tab, closes popover, resets query.
	trigger, _ = h.AccessByRole(ui.RoleButton, "Search tabs")
	clickAccess(h, trigger)
	h.Frame()
	h.Type("release")
	h.Frame()
	dlg, _ = h.AccessByRole(ui.RoleDialog, "Search tabs")
	gammaRow, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Release Notes")
	if !ok {
		t.Fatal("Release Notes missing after filtering by label")
	}
	clickAccess(h, gammaRow)
	h.Frame()
	if selected.Peek() != "gamma" {
		t.Fatalf("selected = %q, want gamma", selected.Peek())
	}
	if _, ok := h.AccessByRole(ui.RoleDialog, "Search tabs"); ok {
		t.Fatal("popover remained open after selecting open tab")
	}

	// Re-open verifies query was reset on close; second Escape closes and restores focus to trigger.
	trigger, _ = h.AccessByRole(ui.RoleButton, "Search tabs")
	clickAccess(h, trigger)
	h.Frame()
	dlg, _ = h.AccessByRole(ui.RoleDialog, "Search tabs")
	searchBox, _ = accessInRect(h, dlg.Bounds, ui.RoleTextField, "Search tabs")
	if searchBox.Value != "" {
		t.Fatalf("query was not reset on close: got %q", searchBox.Value)
	}
	h.Key(0, ui.KeyEscape)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleDialog, "Search tabs"); ok {
		t.Fatal("Escape on empty query did not close popover")
	}
	if !h.Focused("Search tabs") {
		t.Fatal("Escape did not restore focus to search trigger")
	}

	// Empty RecentlyClosed omits the section entirely.
	recent.Set(nil)
	clickAccess(h, trigger)
	h.Frame()
	if h.HasText("Recently closed") {
		t.Fatal("Recently closed section rendered when slice is empty")
	}
	h.Key(0, ui.KeyEscape)
	h.Frame()
	assertNoIdleFrames(t, h)
}

func TestTabSearchShortcutScopingAndEscapeRestore(t *testing.T) {
	selA := ui.NewSignal("a1")
	selB := ui.NewSignal("b1")
	selHintOnly := ui.NewSignal("h1")
	showModal := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(8)).Children(func() {
			button.Button("Outside action", button.Options{})
			tabs.Tabs(selA, []tabs.Item{
				{ID: "a1", Label: "Alpha One", Content: func() {
					button.Button("Panel Action A", button.Options{})
				}},
				{ID: "a2", Label: "Alpha Two"},
			}, tabs.Options{
				Overflow: tabs.TabOverflowCompress,
				Search: &tabs.TabSearchOptions{
					Label:          prop.Str("Search strip A"),
					EnableShortcut: true,
					ShortcutHint:   prop.Str("Ctrl+Shift+A"),
				},
			})
			tabs.Tabs(selB, []tabs.Item{
				{ID: "b1", Label: "Beta One"},
			}, tabs.Options{
				Overflow: tabs.TabOverflowCompress,
				Search: &tabs.TabSearchOptions{
					Label:          prop.Str("Search strip B"),
					EnableShortcut: true,
				},
			})
			tabs.Tabs(selHintOnly, []tabs.Item{
				{ID: "h1", Label: "Hint Only Tab"},
			}, tabs.Options{
				Overflow: tabs.TabOverflowCompress,
				Search: &tabs.TabSearchOptions{
					Label:          prop.Str("Search hint only"),
					EnableShortcut: false,
					ShortcutHint:   prop.Str("Ctrl+Shift+A"),
				},
			})
			surface.Surface(showModal, surface.Options{Label: prop.Str("Blocking modal")}, nil, func() {
				button.Button("Modal button", button.Options{})
			}, nil, nil)
		})
	}, testkit.WithSize(800, 520), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Advance(200 * time.Millisecond)

	// Unfocused / outside focus: shortcut must not open any popover.
	if err := h.Click("Outside action"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Ctrl|ui.Shift, ui.KeyA)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleDialog, "Search strip A"); ok {
		t.Fatal("shortcut fired while focus was outside strip A")
	}
	if _, ok := h.AccessByRole(ui.RoleDialog, "Search strip B"); ok {
		t.Fatal("shortcut fired while focus was outside strip B")
	}

	// Focus inside strip A's active panel opens ONLY strip A's popover.
	if err := h.Click("Panel Action A"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Ctrl|ui.Shift, ui.KeyA)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleDialog, "Search strip A"); !ok {
		t.Fatal("Ctrl+Shift+A did not open strip A search from active panel")
	}
	if _, ok := h.AccessByRole(ui.RoleDialog, "Search strip B"); ok {
		t.Fatal("Ctrl+Shift+A hijacked sibling strip B")
	}
	// Type query, first Escape clears, second Escape closes and restores focus to strip A's trigger.
	h.Type("two")
	h.Frame()
	h.Key(0, ui.KeyEscape)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleDialog, "Search strip A"); !ok {
		t.Fatal("first Escape closed shortcut-opened popover instead of clearing query")
	}
	h.Key(0, ui.KeyEscape)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleDialog, "Search strip A"); ok {
		t.Fatal("second Escape did not close shortcut-opened popover")
	}
	if !h.Focused("Search strip A") {
		t.Fatal("second Escape did not restore focus to strip A trigger")
	}

	// Focus on strip B tab opens ONLY strip B.
	if err := h.Click("Beta One"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Ctrl|ui.Shift, ui.KeyA)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleDialog, "Search strip B"); !ok {
		t.Fatal("Ctrl+Shift+A did not open strip B search from focused tab")
	}
	if _, ok := h.AccessByRole(ui.RoleDialog, "Search strip A"); ok {
		t.Fatal("Ctrl+Shift+A hijacked sibling strip A")
	}
	// Outside click closes popover and focuses the clicked outside control without stealing focus back.
	if err := h.Click("Outside action"); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleDialog, "Search strip B"); ok {
		t.Fatal("outside click did not close popover")
	}
	if !h.Focused("Outside action") {
		t.Fatal("outside click lost focus to search trigger")
	}

	// EnableShortcut: false with non-empty ShortcutHint must NOT bind shortcut.
	if err := h.Click("Hint Only Tab"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Ctrl|ui.Shift, ui.KeyA)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleDialog, "Search hint only"); ok {
		t.Fatal("ShortcutHint enabled keyboard shortcut despite EnableShortcut: false")
	}

	// Modal dialog blocks Tabs shortcut even when strip A previously held focus.
	if err := h.Click("Alpha One"); err != nil {
		t.Fatal(err)
	}
	showModal.Set(true)
	h.Frame()
	h.Key(ui.Ctrl|ui.Shift, ui.KeyA)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleDialog, "Search strip A"); ok {
		t.Fatal("shortcut fired while a modal dialog was open")
	}
}

func TestTabSearchNilDisabledAndKeyboardCloseFocus(t *testing.T) {
	t.Run("nil search omits trigger", func(t *testing.T) {
		selected := ui.NewSignal("one")
		h := testkit.New(t, func() {
			tabs.Tabs(selected, []tabs.Item{
				{ID: "one", Label: "One", Closable: true},
				{ID: "two", Label: "Two", Closable: true},
			}, tabs.Options{
				Overflow: tabs.TabOverflowCompress,
			})
		}, testkit.WithSize(600, 360), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Advance(100 * time.Millisecond)

		if _, ok := h.AccessByRole(ui.RoleButton, "Search tabs"); ok {
			t.Fatal("search trigger rendered when Options.Search is nil")
		}
	})

	t.Run("keyboard close inside popover retains popover and focus", func(t *testing.T) {
		selected := ui.NewSignal("one")
		items := ui.NewSignalFunc([]tabs.Item{
			{ID: "one", Label: "One", Closable: true},
			{ID: "two", Label: "Two", Closable: true},
		}, nil)

		h := testkit.New(t, func() {
			tabs.Tabs(selected, items, tabs.Options{
				Overflow: tabs.TabOverflowCompress,
				Search:   &tabs.TabSearchOptions{Label: prop.Str("Search tabs")},
				OnClose: func(id string) {
					cur := slices.Clone(items.Peek())
					for i := range cur {
						if cur[i].ID == id {
							cur = append(cur[:i], cur[i+1:]...)
							break
						}
					}
					items.Set(cur)
				},
			})
		}, testkit.WithSize(600, 360), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Advance(100 * time.Millisecond)

		trigger, _ := h.AccessByRole(ui.RoleButton, "Search tabs")
		clickAccess(h, trigger)
		h.Frame()

		// Tab forward until "Close Two" inside popover has focus.
		dlg, _ := h.AccessByRole(ui.RoleDialog, "Search tabs")
		focusedClose := false
		for range 10 {
			h.Key(0, ui.KeyTab)
			if cBtn, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Close Two"); ok && cBtn.Focused {
				focusedClose = true
				break
			}
		}
		if !focusedClose {
			t.Fatal("could not Tab to Close Two button inside popover")
		}
		h.Key(0, ui.KeyEnter)
		h.Frame()
		dlg, ok := h.AccessByRole(ui.RoleDialog, "Search tabs")
		if !ok {
			t.Fatal("keyboard close dismissed popover")
		}
		if cur := items.Peek(); len(cur) != 1 || cur[0].ID != "one" {
			t.Fatalf("unexpected items after keyboard close: %+v", cur)
		}
		searchBox, ok := accessInRect(h, dlg.Bounds, ui.RoleTextField, "Search tabs")
		if !ok || !searchBox.Focused {
			t.Fatalf("focus not recovered to search input after keyboard close: ok=%t info=%+v", ok, searchBox)
		}
	})
}

func TestTabSearchSelectRevealsExtremeOverflowTab(t *testing.T) {
	items := make([]tabs.Item, 40)
	for i := range items {
		items[i] = tabs.Item{
			ID:       fmt.Sprint(i),
			Label:    fmt.Sprintf("Sheet %d", i),
			Subtitle: fmt.Sprintf("section-%d", i),
		}
	}
	selected := ui.NewSignal("0")
	h := testkit.New(t, func() {
		tabs.Tabs(selected, items, tabs.Options{
			Overflow: tabs.TabOverflowCompress,
			Compact:  true,
			OnAdd:    func() {},
			Search:   &tabs.TabSearchOptions{Label: prop.Str("Search tabs")},
		})
	}, testkit.WithSize(640, 420), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Advance(200 * time.Millisecond)

	trigger, _ := h.AccessByRole(ui.RoleButton, "Search tabs")
	clickAccess(h, trigger)
	h.Frame()
	h.Type("section-37")
	h.Frame()
	dlg, _ := h.AccessByRole(ui.RoleDialog, "Search tabs")
	row, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Sheet 37")
	if !ok {
		t.Fatal("Sheet 37 missing from filtered search results")
	}
	clickAccess(h, row)
	h.Advance(300 * time.Millisecond)
	if selected.Peek() != "37" {
		t.Fatalf("selected = %q, want 37", selected.Peek())
	}
	t37, _ := h.AccessByRole(ui.RoleTab, "Sheet 37")
	addBtn, _ := h.AccessByRole(ui.RoleButton, "Add tab")
	if t37.Bounds.X < trigger.Bounds.X+trigger.Bounds.W-1 || t37.Bounds.X+t37.Bounds.W > addBtn.Bounds.X+1 {
		t.Fatalf("selected extreme-overflow tab not revealed: tab=%+v trigger=%+v add=%+v", t37.Bounds, trigger.Bounds, addBtn.Bounds)
	}
}

func TestTabSearchLeadingTriggerRTLAndChineseLocale(t *testing.T) {
	selected := ui.NewSignal("a")
	h := testkit.New(t, func() {
		tabs.Tabs(selected, []tabs.Item{{ID: "a", Label: "首页"}}, tabs.Options{
			Overflow: tabs.TabOverflowCompress,
			Search: &tabs.TabSearchOptions{
				RecentlyClosed: func() []tabs.TabSearchEntry {
					return []tabs.TabSearchEntry{{ID: "r1", Label: "历史记录"}}
				},
			},
		})
	}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
	h.SetLocale("zh-Hans")
	h.SetDirection(ui.RightToLeft)
	h.Advance(200 * time.Millisecond)

	trigger, ok := h.AccessByRole(ui.RoleButton, "搜索标签页")
	if !ok {
		t.Fatal("missing localized zh-Hans search trigger")
	}
	tabA, _ := h.AccessByRole(ui.RoleTab, "首页")
	if trigger.Bounds.X <= tabA.Bounds.X {
		t.Fatalf("RTL leading trigger must sit right of first tab: trigger=%+v tab=%+v", trigger.Bounds, tabA.Bounds)
	}
	clickAccess(h, trigger)
	h.Frame()
	if !h.HasText("打开的标签页") || !h.HasText("最近关闭的标签页") {
		t.Fatalf("missing zh-Hans popover section headings: %v", h.Texts())
	}
	h.Type("不存在")
	h.Frame()
	if !h.HasText("没有匹配的标签页") {
		t.Fatal("missing zh-Hans empty match text")
	}
}

func TestTabOverflowCompressDragReorderRelaxedAndCompressed(t *testing.T) {
	for _, tc := range []struct {
		name  string
		count int
		hostW float32
	}{
		{"relaxed", 4, 960},
		{"compressed", 12, 960},
		{"icon-only", 18, 860},
	} {
		t.Run(tc.name, func(t *testing.T) {
			initItems := make([]tabs.Item, tc.count)
			for i := range initItems {
				initItems[i] = tabs.Item{
					ID:    fmt.Sprintf("t%d", i),
					Label: fmt.Sprintf("Tab %d", i),
					Icon:  icons.FileText(),
				}
			}
			items := ui.NewSignalFunc(initItems, nil)
			selected := ui.NewSignal("t3")
			var gotID string
			var gotTo, calls int
			h := testkit.New(t, func() {
				tabs.Tabs(selected, items, tabs.Options{
					Variant:  tabs.Deck,
					Overflow: tabs.TabOverflowCompress,
					Compact:  true,
					OnAdd:    func() {},
					Search:   &tabs.TabSearchOptions{Label: prop.Str("Search tabs")},
					OnReorder: func(id string, to int) {
						gotID, gotTo = id, to
						calls++
						cur := items.Peek()
						for i := range cur {
							if cur[i].ID == id {
								items.Set(moveSliceItem(cur, i, to))
								break
							}
						}
					},
				})
			}, testkit.WithSize(tc.hostW, 180), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Advance(200 * time.Millisecond)

			x0, y0, tab0 := tabCenter(t, h, "Tab 0")
			x2, _, _ := tabCenter(t, h, "Tab 2")
			if tc.name == "compressed" && (tab0.W < 56 || tab0.W >= 110) {
				t.Fatalf("expected compressed width in [56, 110), got %.1f", tab0.W)
			}
			if tc.name == "icon-only" && tab0.W >= 56 {
				t.Fatalf("expected icon-only width < 56, got %.1f", tab0.W)
			}

			h.Press(pt(x0, y0), 0)
			h.MoveTo(pt(x0+8, y0))
			h.MoveTo(pt(x2+tab0.W*0.25, y0))
			h.Release(pt(x2+tab0.W*0.25, y0))
			h.Advance(500 * time.Millisecond)

			if calls != 1 || gotID != "t0" || gotTo != 2 {
				t.Fatalf("reorder = (%q, %d) calls=%d, want (t0, 2) calls=1", gotID, gotTo, calls)
			}
			if selected.Peek() != "t3" {
				t.Fatalf("drag reorder changed selection to %q, want t3", selected.Peek())
			}
			if items.Peek()[2].ID != "t0" {
				t.Fatalf("unexpected reordered slice: %q at index 2", items.Peek()[2].ID)
			}
			if shortMotionPending(h) {
				t.Fatalf("drag reorder left pending animation frames: %s", framePendingDesc(h))
			}
		})
	}
}

func TestTabsOnSelectAndSubtitleTooltip(t *testing.T) {
	selected := ui.NewSignal("a")
	var activations []string
	items := []tabs.Item{
		{ID: "a", Label: "README.md", Subtitle: "Session A · README.md", Closable: true},
		{ID: "b", Label: "README.md", Subtitle: "Session B · docs/README.md", Closable: true},
	}
	h := testkit.New(t, func() {
		tabs.Tabs(selected, items, tabs.Options{
			Variant:  tabs.Deck,
			Overflow: tabs.TabOverflowCompress,
			Compact:  true,
			Search:   &tabs.TabSearchOptions{Label: prop.Str("Search tabs")},
			OnSelect: func(id string) { activations = append(activations, id) },
			OnClose:  func(string) {},
		})
	}, testkit.WithSize(640, 200), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.Frame()

	// Normal renders and programmatic changes never fire OnSelect.
	if len(activations) != 0 {
		t.Fatalf("initial render fired OnSelect: %v", activations)
	}
	selected.Set("b")
	h.Frame()
	if len(activations) != 0 {
		t.Fatalf("programmatic selection fired OnSelect: %v", activations)
	}

	// Collect both README.md tab elements.
	var tabNodes []ui.AccessInfo
	for _, n := range h.AccessAll() {
		if n.Role == ui.RoleTab && n.Name == "README.md" {
			tabNodes = append(tabNodes, n)
		}
	}
	if len(tabNodes) != 2 {
		t.Fatalf("expected 2 README.md tabs, got %d", len(tabNodes))
	}

	// Re-clicking already-active tab B fires OnSelect("b") exactly once.
	clickAccess(h, tabNodes[1])
	h.Frame()
	if !slices.Equal(activations, []string{"b"}) {
		t.Fatalf("re-click active tab activations = %v, want [b]", activations)
	}
	// Hovering tab B after leaving reveals tooltip with Subtitle for duplicate filename disambiguation.
	h.MoveTo(pt(600, 180))
	h.Frame()
	h.MoveTo(pt(tabNodes[1].Bounds.X+tabNodes[1].Bounds.W/2, tabNodes[1].Bounds.Y+tabNodes[1].Bounds.H/2))
	h.Advance(time.Second)
	if _, ok := h.AccessByRole(ui.RoleTooltip, "README.md\nSession B · docs/README.md"); !ok {
		t.Fatal("expected tab tooltip to include Subtitle for duplicate filename disambiguation")
	}

	// Clicking tab A switches selection and fires OnSelect("a").
	clickAccess(h, tabNodes[0])
	h.Frame()
	if selected.Peek() != "a" || !slices.Equal(activations, []string{"b", "a"}) {
		t.Fatalf("switch to tab A: selected=%q activations=%v", selected.Peek(), activations)
	}

	// Keyboard arrow navigation switches to tab B, fires OnSelect("b"), and surfaces tab B's Subtitle tooltip.
	h.Key(0, ui.KeyRight)
	h.Frame()
	if selected.Peek() != "b" || !slices.Equal(activations, []string{"b", "a", "b"}) {
		t.Fatalf("arrow switch to tab B: selected=%q activations=%v", selected.Peek(), activations)
	}
	if _, ok := h.AccessByRole(ui.RoleTooltip, "README.md\nSession B · docs/README.md"); !ok {
		t.Fatal("expected focus tooltip to include Subtitle for tab B")
	}

	// Extra idle frames never re-fire OnSelect.
	h.Frame()
	h.Frame()
	if len(activations) != 3 {
		t.Fatalf("idle frames re-fired OnSelect: %v", activations)
	}

	// Choosing tab A from search popover fires OnSelect("a"), then re-selecting tab A also fires OnSelect("a").
	for _, wantLen := range []int{4, 5} {
		if err := h.Click("Search tabs"); err != nil {
			t.Fatalf("open search: %v", err)
		}
		h.Frame()
		h.Key(0, ui.KeyEnter)
		h.Frame()
		if len(activations) != wantLen || activations[wantLen-1] != "a" {
			t.Fatalf("search select activations = %v, want len %d ending in a", activations, wantLen)
		}
	}
}

func TestTabSearchEnterSubmitShowsFocusRingUnlikePointerClick(t *testing.T) {
	cloneImg := func(src *image.RGBA) *image.RGBA {
		dst := image.NewRGBA(src.Bounds())
		copy(dst.Pix, src.Pix)
		return dst
	}
	diffIn := func(a, b *image.RGBA, r ui.Rect) int {
		x0, y0 := max(0, int(r.X)-4), max(0, int(r.Y)-4)
		x1, y1 := min(a.Bounds().Max.X, int(r.X+r.W)+4), min(a.Bounds().Max.Y, int(r.Y+r.H)+4)
		diff := 0
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
					diff++
				}
			}
		}
		return diff
	}

	selected := ui.NewSignal("b")
	items := []tabs.Item{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
		{ID: "c", Label: "Gamma"},
	}
	h := testkit.New(t, func() {
		tabs.Tabs(selected, items, tabs.Options{
			Variant:  tabs.Deck,
			Overflow: tabs.TabOverflowCompress,
			Compact:  true,
			Search:   &tabs.TabSearchOptions{Label: prop.Str("Search tabs")},
		})
	}, testkit.WithSize(520, 260), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	// 1. Open search popover with mouse, click Alpha option -> FocusVisible must stay off.
	if err := h.Click("Search tabs"); err != nil {
		t.Fatalf("open search: %v", err)
	}
	h.Frame()
	optAlpha := h.MustAccessByRole(ui.RoleButton, "Alpha")
	clickAccess(h, optAlpha)
	h.MoveTo(pt(500, 240))
	h.Frame()
	tabAlpha := h.MustAccessByRole(ui.RoleTab, "Alpha")
	if !tabAlpha.Focused || selected.Peek() != "a" {
		t.Fatalf("pointer search select did not focus Alpha: %+v selected=%q", tabAlpha, selected.Peek())
	}
	pointerImg := cloneImg(h.Image())

	// 2. Switch back to Beta, open search popover with mouse, press Enter -> FocusVisible must turn on.
	selected.Set("b")
	h.Frame()
	if err := h.Click("Search tabs"); err != nil {
		t.Fatalf("reopen search: %v", err)
	}
	h.Frame()
	h.MoveTo(pt(500, 240))
	h.Key(0, ui.KeyEnter)
	h.Frame()
	tabAlphaKey := h.MustAccessByRole(ui.RoleTab, "Alpha")
	if !tabAlphaKey.Focused || selected.Peek() != "a" {
		t.Fatalf("Enter search submit did not focus Alpha: %+v selected=%q", tabAlphaKey, selected.Peek())
	}
	if d := diffIn(pointerImg, h.Image(), tabAlphaKey.Bounds); d == 0 {
		t.Fatal("Enter submit from mouse-opened tab search produced no FocusVisible ring compared to pointer click")
	}
}

func collapsedRecentSearch(t testing.TB) (*testkit.Harness, func(int)) {
	t.Helper()
	entries := make([]tabs.TabSearchEntry, 1000)
	for i := range entries {
		id := ""
		if i%2 == 0 {
			id = "dup"
		}
		entries[i] = tabs.TabSearchEntry{ID: id, Label: fmt.Sprintf("Record %d", i)}
	}
	recent := ui.NewSignalFunc(entries[:10], nil)
	selected := ui.NewSignal("a")
	h := testkit.New(t, func() {
		tabs.Tabs(selected, []tabs.Item{{ID: "a", Label: "Alpha"}}, tabs.Options{
			Search: &tabs.TabSearchOptions{Label: prop.Str("Search tabs"), RecentlyClosed: recent.Get, OnRestoreClosed: func(string) {}},
		})
	}, testkit.WithSize(900, 640), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(3)
	for _, label := range []string{"Search tabs", "Recently closed"} {
		btn, ok := h.AccessByRole(ui.RoleButton, label)
		if !ok {
			t.Fatalf("missing %s", label)
		}
		clickAccess(h, btn)
		h.Frame()
	}
	return h, func(n int) { recent.Set(entries[:n]); h.Frame() }
}

func TestCollapsedRecentSearch(t *testing.T) {
	h, refresh := collapsedRecentSearch(t)
	cost := func(n int) float64 {
		refresh(n)
		return testing.AllocsPerRun(5, func() { refresh(n) })
	}
	small, large := cost(10), cost(1000)
	if large > small+100 {
		t.Errorf("collapsed allocations grew with row count: 10=%v 1000=%v", small, large)
	}
	box, ok := h.AccessByRole(ui.RoleTextField, "Search tabs")
	if !ok {
		t.Fatal("missing search box")
	}
	clickAccess(h, box)
	for _, part := range []string{"Rec", "ord ", "1"} {
		h.Type(part)
		h.Frame()
	}
	for _, node := range h.AccessAll() {
		if node.Role == ui.RoleButton && strings.HasPrefix(node.Name, "Record 1") {
			t.Fatalf("collapsed result visible: %q", node.Name)
		}
	}
	if !h.HasExactText("111") {
		t.Fatal("expected only count for collapsed matches")
	}
	toggle, ok := h.AccessByRole(ui.RoleButton, "Recently closed")
	if !ok || toggle.Expanded {
		t.Fatal("expected collapsed section")
	}
	clickAccess(h, toggle)
	h.Frame()
	for _, label := range []string{"Record 1", "Record 10", "Record 11", "Record 12"} {
		if _, ok := h.AccessByRole(ui.RoleButton, label); !ok {
			t.Errorf("missing %s after expanding", label)
		}
	}
}

func BenchmarkCollapsedRecentSearch(b *testing.B) {
	_, refresh := collapsedRecentSearch(b)
	refresh(1000)
	b.ReportAllocs()
	for b.Loop() {
		refresh(1000)
	}
}

func TestSearchDelayedCloseFocus(t *testing.T) {
	for _, leave := range []bool{false, true} {
		selected := ui.NewSignal("a")
		items := ui.NewSignalFunc(gestureItems(), nil)
		closed := ""
		h := testkit.New(t, func() {
			tabs.Tabs(selected, items, tabs.Options{Search: &tabs.TabSearchOptions{Label: prop.Str("Search tabs")}, OnClose: func(id string) { closed = id }})
		}, testkit.WithSize(600, 480), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Advance(time.Second)
		h.MustClick("Search tabs")
		h.Frame()
		dlg := h.MustAccessByRole(ui.RoleDialog, "Search tabs")
		for range 12 {
			h.Key(0, ui.KeyTab)
			if btn, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Close Bravo"); ok && btn.Focused {
				break
			}
		}
		h.Key(0, ui.KeyEnter)
		h.Frame()
		if closed != "b" {
			t.Fatalf("close %q", closed)
		}
		next := gestureItems()
		next[0].Attention = "updated"
		items.Set(next)
		h.Frame()
		if leave {
			h.Key(0, ui.KeyTab)
		}
		items.Set(slices.Delete(slices.Clone(next), 1, 2))
		h.Frame()
		if box := h.MustAccessByRole(ui.RoleTextField, "Search tabs"); box.Focused == leave {
			t.Errorf("left=%t input focused=%t", leave, box.Focused)
		}
	}
}

func TestSearchLongShortcut(t *testing.T) {
	selected := ui.NewSignal("a")
	hint := ui.NewSignal("Ctrl+K")
	h := testkit.New(t, func() {
		tabs.Tabs(selected, gestureItems(), tabs.Options{Search: &tabs.TabSearchOptions{Label: prop.Str("Search tabs"), ShortcutHint: hint.Get}})
	}, testkit.WithSize(600, 420), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Advance(time.Second)
	h.MustClick("Search tabs")
	h.Frame()
	for _, text := range []string{"Ctrl+K", fmt.Sprintf("%060d", 1), "Ctrl+K"} {
		hint.Set(text)
		h.Frame()
		if field := h.MustAccessByRole(ui.RoleTextField, "Search tabs"); field.Bounds.W < 100 || !field.Focused {
			t.Errorf("hint length=%d input=%v focused=%t", len(text), field.Bounds, field.Focused)
		}
	}
}

func TestSearchOpenSubmitSkipsRecent(t *testing.T) {
	selected := ui.NewSignal("a")
	calls := 0
	h := testkit.New(t, func() {
		tabs.Tabs(selected, gestureItems(), tabs.Options{Search: &tabs.TabSearchOptions{Label: prop.Str("Search tabs"), RecentlyClosed: func() []tabs.TabSearchEntry { calls++; return nil }, OnRestoreClosed: func(string) {}}})
	}, testkit.WithSize(600, 420), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Advance(time.Second)
	h.MustClick("Search tabs")
	h.Frame()
	h.Type("Bravo")
	h.Frame()
	calls = 0
	h.Key(0, ui.KeyEnter)
	if calls != 0 || selected.Peek() != "b" {
		t.Fatalf("selection %q recent reads %d", selected.Peek(), calls)
	}
}

func TestSearchRestoreCallbackClearedDuringSubmit(t *testing.T) {
	opts := &tabs.TabSearchOptions{Label: prop.Str("Search tabs"), OnRestoreClosed: func(string) { t.Fatal("called stale restore") }}
	clear := false
	opts.RecentlyClosed = func() []tabs.TabSearchEntry {
		if clear {
			opts.OnRestoreClosed = nil
		}
		return []tabs.TabSearchEntry{{ID: "closed", Label: "Archived Doc"}}
	}
	h := testkit.New(t, func() { tabs.Tabs(ui.NewSignal("a"), gestureItems(), tabs.Options{Search: opts}) }, testkit.WithSize(600, 420), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Advance(time.Second)
	h.MustClick("Search tabs")
	h.Frame()
	h.Type("Archived")
	h.Frame()
	clear = true
	h.Key(0, ui.KeyEnter)
	if opts.OnRestoreClosed != nil {
		t.Fatal("submit did not read recent entries")
	}
}

func TestSearchPendingRecentDoesNotSubmitHiddenResult(t *testing.T) {
	selected := ui.NewSignal("a")
	var src *ui.AsyncSource[[]tabs.TabSearchEntry]
	h := testkit.New(t, func() {
		recent, s := ui.NewAsyncSource[[]tabs.TabSearchEntry]()
		src = s
		tabs.Tabs(selected, gestureItems(), tabs.Options{Search: &tabs.TabSearchOptions{Label: prop.Str("Search tabs"), RecentlyClosed: recent.Get, OnRestoreClosed: func(string) {}}})
	}, testkit.WithSize(600, 420), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Advance(time.Second)
	h.MustClick("Search tabs")
	h.Frame()
	h.Type("Bravo")
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if selected.Peek() != "a" {
		t.Fatal("submitted a hidden result")
	}
	src.Resolve(nil)
	h.SettleFrames(2)
	h.Key(0, ui.KeyEnter)
	if selected.Peek() != "b" {
		t.Fatal("visible result was not submitted")
	}
}

func TestTabSearchStaysClosedAfterScrollingAway(t *testing.T) {
	outer := ui.NewScrollState()
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Size(s.Fill, s.Fill)).TrackScroll(outer).Children(func() {
			tabs.Tabs(ui.NewSignal("a"), []tabs.Item{{ID: "a", Label: "Alpha", Content: func() {
				ui.Column().Style(s.Height(900), s.Justify(s.End)).Children(func() { ui.Button("Other") })
			}}, {ID: "b", Label: "Beta"}}, tabs.Options{Search: &tabs.TabSearchOptions{Label: prop.Str("Search tabs")}})
		})
	}, testkit.WithSize(520, 300), testkit.WithReduceMotion(true))
	h.SettleFrames(3)
	clickAccess(h, h.MustAccessByRole(ui.RoleButton, "Search tabs"))
	h.SettleFrames(2)
	h.MustAccessByRole(ui.RoleDialog, "Search tabs")
	outer.ScrollTo(0, 700)
	h.SettleFrames(3)
	if _, ok := h.AccessByRole(ui.RoleDialog, "Search tabs"); ok {
		t.Fatal("offscreen search still visible")
	}
	h.MustFocus("Other")
	outer.ScrollTo(0, 0)
	h.SettleFrames(3)
	if _, ok := h.AccessByRole(ui.RoleDialog, "Search tabs"); ok || !h.Focused("Other") {
		t.Fatalf("search reopened=%v, outside focus=%v", ok, h.Focused("Other"))
	}
}

func TestCompressedTabRepaintsAttention(t *testing.T) {
	t.Run("compress", func(t *testing.T) { checkAttentionDot(t, tabs.TabOverflowCompress, 0) })
	t.Run("scroll", func(t *testing.T) { checkAttentionDot(t, tabs.TabOverflowScroll, 44) })
}

func checkAttentionDot(t *testing.T, mode tabs.TabOverflowMode, maxWidth float32) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		attn := ui.NewSignal("Unsaved")
		selected := ui.NewSignal("0")
		h := testkit.New(t, func() {
			tabs.Tabs(selected, func() []tabs.Item {
				items := make([]tabs.Item, 20)
				for i := range items {
					items[i] = tabs.Item{ID: fmt.Sprint(i), Label: fmt.Sprintf("File %d", i)}
				}
				items[1].Attention = attn.Get()
				return items
			}, tabs.Options{Variant: tabs.Deck, Overflow: mode, Compact: true, MaxTabWidth: maxWidth})
		}, testkit.WithSize(800, 180), testkit.WithReduceMotion(true))
		h.SetDirection(dir)
		h.Frame()
		r := h.MustAccessByRole(ui.RoleTab, "File 1").Bounds
		if r.W >= 48 {
			t.Fatalf("tab not compressed: %v", r)
		}
		x := r.X + r.W - 5
		if dir == ui.RightToLeft {
			x = r.X + 5
		}
		pixel := func() color.RGBA { return h.Image().RGBAAt(int(x), int(r.Y+6)) }
		marked := pixel()
		attn.Set("")
		h.Frame()
		if pixel() == marked {
			t.Errorf("direction %v: dot remained after clearing attention", dir)
		}
		attn.Set("New")
		h.Frame()
		if pixel() != marked {
			t.Errorf("direction %v: dot did not return", dir)
		}
	}
}
