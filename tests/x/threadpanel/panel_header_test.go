package threadpanel_test

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func workbenchPanelTabs(locale string) []threadpanel.PanelTab {
	if locale == "zh-Hans" {
		return []threadpanel.PanelTab{
			{ID: "overview", Key: "wb-c1-overview", Label: "会话信息", Icon: icons.Info()},
			{ID: "files", Key: "wb-c1-files", Label: "文件", Icon: icons.FolderOpen()},
			{ID: "collaboration", Key: "wb-c1-collab", Label: "协作", Icon: icons.Users()},
			{ID: "changes", Key: "wb-c1-changes", Label: "变更", Icon: icons.FileDiff()},
			{ID: "git", Key: "wb-c1-git", Label: "Git", Icon: icons.GitBranch()},
		}
	}
	return []threadpanel.PanelTab{
		{ID: "overview", Key: "wb-c1-overview", Label: "Overview", Icon: icons.Info()},
		{ID: "files", Key: "wb-c1-files", Label: "Files", Icon: icons.FolderOpen()},
		{ID: "collaboration", Key: "wb-c1-collab", Label: "Collaboration", Icon: icons.Users()},
		{ID: "changes", Key: "wb-c1-changes", Label: "Changes", Icon: icons.FileDiff()},
		{ID: "git", Key: "wb-c1-git", Label: "Git", Icon: icons.GitBranch()},
	}
}

func collectTabBounds(t *testing.T, tt *ui.Tester, tabs []threadpanel.PanelTab) []ui.Rect {
	t.Helper()
	out := make([]ui.Rect, len(tabs))
	for i, tab := range tabs {
		info, ok := tt.AccessByRole(ui.RoleButton, tab.Label)
		if !ok {
			t.Fatalf("missing tab %q; access=%v", tab.Label, formatAccess(tt))
		}
		out[i] = info.Bounds
	}
	return out
}

func assertTabsWithinWidth(t *testing.T, rects []ui.Rect, collapse ui.Rect, width float32) {
	t.Helper()
	if collapse.W <= 0 || collapse.X+collapse.W > width+0.5 {
		t.Fatalf("collapse button clipped at width %.1f: %+v", width, collapse)
	}
	for i, r := range rects {
		if r.W <= 0 || r.H <= 0 {
			t.Fatalf("tab %d has degenerate bounds %+v", i, r)
		}
		if r.X < -0.5 || r.X+r.W > collapse.X+0.5 {
			t.Fatalf("tab %d clipped or overlaps collapse at width %.1f: tab=%+v collapse=%+v", i, width, r, collapse)
		}
		if i > 0 && r.X < rects[i-1].X+rects[i-1].W-0.5 {
			t.Fatalf("tab %d overlaps previous tab: prev=%+v cur=%+v", i, rects[i-1], r)
		}
	}
}

func collapseButtonName(locale string) string {
	if locale == "zh-Hans" {
		return "收起右侧面板"
	}
	return "Collapse tool panel"
}

func TestPanelHeaderFixedSlotGeometryAndStationaryClicks(t *testing.T) {
	modes := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"black", theme.AppearanceBlack},
	}
	for _, mc := range modes {
		for _, locale := range []string{"zh-Hans", "en"} {
			for _, reduceMotion := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s-%s-rm-%v", mc.name, locale, reduceMotion), func(t *testing.T) {
					active := ui.NewSignal("overview")
					localeSig := ui.NewSignal(locale)
					var selectedLog []string
					collapsed := 0

					tt := panelTester(t, func() {
						theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mc.mode}))
						tabs := func() []threadpanel.PanelTab { return workbenchPanelTabs(localeSig.Get()) }
						threadpanel.PanelHeader(active, tabs, threadpanel.PanelHeaderOptions{
							CollapseKey: "close-panel",
							OnSelect: func(id string) {
								selectedLog = append(selectedLog, id)
								active.Set(id)
							},
							OnCollapse: func() { collapsed++ },
						}).Key("wb-c1-header")
					}, 340, 60, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduceMotion}})
					tt.SetLocale(locale)
					tt.Frame()
					tt.Frame()

					tabs := workbenchPanelTabs(locale)
					colName := collapseButtonName(locale)
					if _, ok := tt.AccessByRole(ui.RoleButton, colName); !ok {
						t.Fatalf("missing collapse button %q; access=%v", colName, formatAccess(tt))
					}

					// At 280 and 340 DIP, all 5 tabs fit unclipped uniformly (all icons when narrow,
					// or all labeled when the active font fits) and never shift on hover or click.
					for _, w := range []float32{280, 340} {
						tt.Resize(w, 60)
						tt.Frame()
						tt.Frame()
						colInfo, _ := tt.AccessByRole(ui.RoleButton, colName)
						base := collectTabBounds(t, tt, tabs)
						assertTabsWithinWidth(t, base, colInfo.Bounds, w)

						allIconOnly := base[0].W == button.Compact.Height()
						if w == 280 && !allIconOnly {
							t.Fatalf("width 280 expected icon-only slots, got widths=%v", base)
						}
						for i, r := range base {
							info, _ := tt.AccessByRole(ui.RoleButton, tabs[i].Label)
							if allIconOnly {
								if r.W != button.Compact.Height() {
									t.Fatalf("width %.0f tab %d expected uniform icon-only width %.0f, got %.1f", w, i, button.Compact.Height(), r.W)
								}
								if info.Description != tabs[i].Label {
									t.Fatalf("narrow icon tab %q missing tooltip/description, got %q", tabs[i].Label, info.Description)
								}
							} else if r.W <= button.Compact.Height() {
								t.Fatalf("width %.0f tab %d expected uniform labeled width > %.0f, got %.1f", w, i, button.Compact.Height(), r.W)
							}
						}

						// Hover before/after clicking every tab: geometry must stay invariant even under normal motion.
						for i := range tabs {
							tt.MoveTo(base[i].Center())
							tt.Frame()
							tt.Advance(250 * time.Millisecond)
							afterHover := collectTabBounds(t, tt, tabs)
							if !slices.Equal(afterHover, base) {
								t.Fatalf("width %.0f hover on tab %d shifted geometry: before=%v after=%v", w, i, base, afterHover)
							}
						}

						// Stationary double-click at Changes center: must hit changes both times and never drift to Git.
						selectedLog = nil
						active.Set("overview")
						tt.Frame()
						changesPt := base[3].Center()
						tt.ClickAt(changesPt)
						tt.Frame()
						tt.Advance(300 * time.Millisecond)
						if active.Peek() != "changes" || !slices.Equal(selectedLog, []string{"changes"}) {
							t.Fatalf("width %.0f first click at changes center: active=%q log=%v", w, active.Peek(), selectedLog)
						}
						afterFirst := collectTabBounds(t, tt, tabs)
						if !slices.Equal(afterFirst, base) {
							t.Fatalf("width %.0f click shifted tab geometry: before=%v after=%v", w, base, afterFirst)
						}

						tt.ClickAt(changesPt)
						tt.Frame()
						tt.Advance(300 * time.Millisecond)
						if active.Peek() != "changes" || !slices.Equal(selectedLog, []string{"changes", "changes"}) {
							t.Fatalf("width %.0f stationary second click: active=%q log=%v (want two changes clicks)", w, active.Peek(), selectedLog)
						}
						afterSecond := collectTabBounds(t, tt, tabs)
						if !slices.Equal(afterSecond, base) {
							t.Fatalf("width %.0f second click shifted tab geometry: before=%v after=%v", w, base, afterSecond)
						}

						// Rapid sequential clicks across all 5 tabs keep fixed bounds.
						for i, tab := range tabs {
							tt.ClickAt(base[i].Center())
							tt.Frame()
							tt.Advance(120 * time.Millisecond)
							if active.Peek() != tab.ID {
								t.Fatalf("width %.0f click tab %d selected %q, want %q", w, i, active.Peek(), tab.ID)
							}
							info, _ := tt.AccessByRole(ui.RoleButton, tab.Label)
							if !info.Checked {
								t.Fatalf("tab %q not marked Checked when active", tab.Label)
							}
							if got := collectTabBounds(t, tt, tabs); !slices.Equal(got, base) {
								t.Fatalf("width %.0f sequential click on %q shifted bounds: want=%v got=%v", w, tab.ID, base, got)
							}
						}
					}

					// Wide 560 DIP: all 5 tabs show labels simultaneously, still with 0 geometry shift on hover/select.
					tt.Resize(560, 60)
					tt.Frame()
					tt.Frame()
					colWide, _ := tt.AccessByRole(ui.RoleButton, colName)
					wideBase := collectTabBounds(t, tt, tabs)
					assertTabsWithinWidth(t, wideBase, colWide.Bounds, 560)
					for i, r := range wideBase {
						if r.W <= button.Compact.Height() {
							t.Fatalf("wide 560 tab %q expected visible label wider than %.0f, got %.1f", tabs[i].Label, button.Compact.Height(), r.W)
						}
					}
					tt.MoveTo(wideBase[4].Center())
					tt.Frame()
					tt.Advance(250 * time.Millisecond)
					tt.ClickAt(wideBase[2].Center())
					tt.Frame()
					tt.Advance(250 * time.Millisecond)
					if active.Peek() != "collaboration" {
						t.Fatalf("wide click selected %q, want collaboration", active.Peek())
					}
					if got := collectTabBounds(t, tt, tabs); !slices.Equal(got, wideBase) {
						t.Fatalf("wide selection shifted tab geometry: before=%v after=%v", wideBase, got)
					}

					// Locale switch dynamically updates labels and re-evaluates fit without clipping.
					other := "en"
					if locale == "en" {
						other = "zh-Hans"
					}
					localeSig.Set(other)
					tt.SetLocale(other)
					tt.Resize(380, 60)
					tt.Frame()
					tt.Frame()
					otherTabs := workbenchPanelTabs(other)
					otherCollapseName := collapseButtonName(other)
					colOther, ok := tt.AccessByRole(ui.RoleButton, otherCollapseName)
					if !ok {
						t.Fatalf("missing localized collapse %q after locale switch", otherCollapseName)
					}
					otherBounds := collectTabBounds(t, tt, otherTabs)
					assertTabsWithinWidth(t, otherBounds, colOther.Bounds, 380)

					// Collapse action still works and never fires spuriously.
					beforeCollapse := collapsed
					tt.ClickAt(colOther.Bounds.Center())
					tt.Frame()
					if collapsed != beforeCollapse+1 {
						t.Fatalf("collapse count = %d, want %d", collapsed, beforeCollapse+1)
					}
				})
			}
		}
	}
}

func TestPanelHeaderCriticalWidthAndZoom(t *testing.T) {
	for _, locale := range []string{"zh-Hans", "en"} {
		for _, zoom := range []float32{0.85, 1.0, 1.25, 1.5} {
			t.Run(fmt.Sprintf("%s-zoom-%.2f", locale, zoom), func(t *testing.T) {
				active := ui.NewSignal("overview")
				var selectedLog []string
				tabs := workbenchPanelTabs(locale)
				colName := collapseButtonName(locale)

				startW := float32(math.Ceil(float64(640 * zoom)))
				iconW := button.Compact.Height() * zoom

				tt := panelTester(t, func() {
					theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
					threadpanel.PanelHeader(active, tabs, threadpanel.PanelHeaderOptions{
						CollapseKey: "close-panel",
						OnSelect: func(id string) {
							selectedLog = append(selectedLog, id)
							active.Set(id)
						},
						OnCollapse: func() {},
					}).Key("wb-c1-header")
				}, startW, 60, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: false}})
				tt.SetLocale(locale)
				tt.SetZoom(zoom)
				tt.Frame()
				tt.Frame()

				// Measure actual rendered labeled span for the active font and zoom, then verify
				// exact boundary behavior: fits -> all 5 labels shown without clipping; just below ->
				// all 5 icons with full tooltips; workbench minimum 280 DIP -> never clips.
				colWide, ok := tt.AccessByRole(ui.RoleButton, colName)
				if !ok {
					t.Fatalf("missing collapse button %q", colName)
				}
				wideBounds := collectTabBounds(t, tt, tabs)
				assertTabsWithinWidth(t, wideBounds, colWide.Bounds, startW)
				for i, r := range wideBounds {
					if r.W <= iconW+0.5 {
						t.Fatalf("wide start (%.0f, zoom %.2f) tab %q expected labeled width > %.1f, got %.1f", startW, zoom, tabs[i].Label, iconW, r.W)
					}
				}
				tabsSpan := wideBounds[len(wideBounds)-1].X + wideBounds[len(wideBounds)-1].W - wideBounds[0].X
				chrome := startW - (colWide.Bounds.X - theme.SpaceHairline*zoom - wideBounds[0].X)
				fitWidth := float32(math.Ceil(float64(tabsSpan + chrome)))

				// Right at fitWidth (+2 px zoom rounding slack): all 5 labels show simultaneously unclipped.
				fitTestW := fitWidth + float32(math.Ceil(float64(2*zoom)))
				tt.Resize(fitTestW, 60)
				tt.Frame()
				tt.Frame()
				colFit, _ := tt.AccessByRole(ui.RoleButton, colName)
				fitBounds := collectTabBounds(t, tt, tabs)
				assertTabsWithinWidth(t, fitBounds, colFit.Bounds, fitTestW)
				for i, r := range fitBounds {
					if r.W <= iconW+0.5 {
						t.Fatalf("at fitWidth (%.0f, zoom %.2f) tab %q collapsed to icon (w=%.1f)", fitTestW, zoom, tabs[i].Label, r.W)
					}
				}
				selectedLog = nil
				changesPt := fitBounds[3].Center()
				tt.ClickAt(changesPt)
				tt.Frame()
				tt.ClickAt(changesPt)
				tt.Frame()
				if !slices.Equal(selectedLog, []string{"changes", "changes"}) {
					t.Fatalf("fitWidth stationary double-click log=%v, want [changes changes]", selectedLog)
				}
				if got := collectTabBounds(t, tt, tabs); !slices.Equal(got, fitBounds) {
					t.Fatalf("fitWidth stationary clicks shifted bounds: before=%v after=%v", fitBounds, got)
				}

				// Just below fitWidth: switches cleanly to fixed icon-only slots with full hover tooltips.
				narrowW := fitWidth - float32(math.Ceil(float64(3*zoom)))
				tt.Resize(narrowW, 60)
				tt.Frame()
				tt.Frame()
				colNarrow, _ := tt.AccessByRole(ui.RoleButton, colName)
				narrowBounds := collectTabBounds(t, tt, tabs)
				assertTabsWithinWidth(t, narrowBounds, colNarrow.Bounds, narrowW)
				for i, r := range narrowBounds {
					if math.Abs(float64(r.W-iconW)) > 0.6 {
						t.Fatalf("below fitWidth (%.0f, zoom %.2f) tab %q expected icon width %.1f, got %.1f", narrowW, zoom, tabs[i].Label, iconW, r.W)
					}
					info, _ := tt.AccessByRole(ui.RoleButton, tabs[i].Label)
					if info.Description != tabs[i].Label {
						t.Fatalf("narrow tab %q missing full hover tooltip, got %q", tabs[i].Label, info.Description)
					}
				}

				// Workbench minimum 280 DIP stays unclipped at every zoom with full keyboard reachability.
				minW := float32(math.Ceil(float64(280 * zoom)))
				tt.Resize(minW, 60)
				tt.Frame()
				tt.Frame()
				colMin, _ := tt.AccessByRole(ui.RoleButton, colName)
				minBounds := collectTabBounds(t, tt, tabs)
				assertTabsWithinWidth(t, minBounds, colMin.Bounds, minW)
				// Focus is currently on Changes (tabs[3]); Tab advances cleanly through Git to collapse.
				tt.Key(0, ui.KeyTab)
				if !tt.Focused(tabs[4].Label) {
					t.Fatalf("280 DIP zoom %.2f Tab from Changes did not focus %q", zoom, tabs[4].Label)
				}
				tt.Key(0, ui.KeyTab)
				if !tt.Focused(colName) {
					t.Fatalf("280 DIP zoom %.2f Tab from Git did not focus collapse %q", zoom, colName)
				}
			})
		}
	}
}

func TestPanelHeaderMixedTextOnlyTabsNarrowNoClip(t *testing.T) {
	longLabel := strings.Repeat("W", 80)
	tabs := []threadpanel.PanelTab{
		{ID: "long", Label: longLabel},
		{ID: "files", Label: "Files", Icon: icons.FolderOpen()},
		{ID: "git", Label: "Git", Icon: icons.GitBranch()},
	}
	active := ui.NewSignal("files")
	var selectedLog []string

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.PanelHeader(active, tabs, threadpanel.PanelHeaderOptions{
			CollapseKey: "close-panel",
			OnSelect: func(id string) {
				selectedLog = append(selectedLog, id)
				active.Set(id)
			},
			OnCollapse: func() {},
		}).Key("mixed-header")
	}, 340, 60, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: false}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	for _, w := range []float32{340, 280} {
		tt.Resize(w, 60)
		tt.Frame()
		tt.Frame()
		colInfo, ok := tt.AccessByRole(ui.RoleButton, "Collapse tool panel")
		if !ok {
			t.Fatal("missing collapse button in mixed header")
		}
		base := collectTabBounds(t, tt, tabs)
		assertTabsWithinWidth(t, base, colInfo.Bounds, w)

		// Text-only tab keeps a visible shrunk slot >= compact button height and exposes full tooltip.
		if base[0].W < button.Compact.Height() || base[0].W >= w {
			t.Fatalf("width %.0f text-only tab unexpected width %.1f", w, base[0].W)
		}
		longInfo, _ := tt.AccessByRole(ui.RoleButton, longLabel)
		if longInfo.Description != longLabel {
			t.Fatalf("width %.0f text-only tab missing full tooltip: got %q", w, longInfo.Description)
		}
		// Trailing icon tabs stay fixed compact squares and never get clipped out.
		if base[1].W != button.Compact.Height() || base[2].W != button.Compact.Height() {
			t.Fatalf("width %.0f icon tabs shifted from compact width %.0f: files=%.1f git=%.1f", w, button.Compact.Height(), base[1].W, base[2].W)
		}

		// Hovering and clicking all three tabs works without shifting geometry.
		selectedLog = nil
		for i, tab := range tabs {
			tt.MoveTo(base[i].Center())
			tt.Frame()
			tt.ClickAt(base[i].Center())
			tt.Frame()
			if active.Peek() != tab.ID {
				t.Fatalf("width %.0f click mixed tab %d selected %q, want %q", w, i, active.Peek(), tab.ID)
			}
			if got := collectTabBounds(t, tt, tabs); !slices.Equal(got, base) {
				t.Fatalf("width %.0f mixed tab interaction shifted bounds: before=%v after=%v", w, base, got)
			}
		}
		if !slices.Equal(selectedLog, []string{"long", "files", "git"}) {
			t.Fatalf("width %.0f mixed selection log = %v, want [long files git]", w, selectedLog)
		}
	}
}

func TestPanelHeaderKeyboardEmptyActiveDynamicAndTrailing(t *testing.T) {
	active := ui.NewSignal("")
	tabsSig := ui.NewSignalFunc(workbenchPanelTabs("en"), slices.Equal)
	trailingClicks := 0
	collapsed := 0
	var selections []string

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			threadpanel.PanelHeader(active, tabsSig, threadpanel.PanelHeaderOptions{
				CollapseKey:   "custom-close",
				CollapseLabel: prop.Str("Hide inspector"),
				OnSelect: func(id string) {
					selections = append(selections, id)
					active.Set(id)
				},
				Trailing: func() {
					button.IconButton("Pin panel", icons.Pin(), button.Style{
						Variant: button.Quiet,
						Size:    button.Compact,
					}).Key("trailing-pin").Style(s.NoShrink(true)).OnClick(func() {
						trailingClicks++
					})
				},
				OnCollapse: func() { collapsed++ },
			}).Key("hdr")
		})
	}, 280, 60, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: false}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Empty activeID: zero tabs checked, all 5 tabs + trailing + collapse fit inside 280 DIP.
	tabs := tabsSig.Peek()
	base := collectTabBounds(t, tt, tabs)
	pinBtn, ok := tt.AccessByRole(ui.RoleButton, "Pin panel")
	if !ok {
		t.Fatal("missing Trailing button")
	}
	hideBtn, ok := tt.AccessByRole(ui.RoleButton, "Hide inspector")
	if !ok {
		t.Fatal("missing custom CollapseLabel button")
	}
	assertTabsWithinWidth(t, base, pinBtn.Bounds, 280)
	if hideBtn.Bounds.X+hideBtn.Bounds.W > 280.5 || pinBtn.Bounds.X+pinBtn.Bounds.W > hideBtn.Bounds.X+0.5 {
		t.Fatalf("trailing/collapse clipped at 280 DIP: pin=%+v hide=%+v", pinBtn.Bounds, hideBtn.Bounds)
	}
	for _, tab := range tabs {
		info, _ := tt.AccessByRole(ui.RoleButton, tab.Label)
		if info.Checked {
			t.Fatalf("empty activeID should leave %q unchecked", tab.Label)
		}
	}

	// Keyboard Tab order covers tabs -> Trailing -> Collapse; Enter activates without shifting geometry.
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Overview") {
		t.Fatalf("first Tab did not focus Overview; access=%v", formatAccess(tt))
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Changes") {
		t.Fatal("Tab order did not reach Changes in slot 4")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if active.Peek() != "changes" {
		t.Fatalf("Enter on Changes selected %q", active.Peek())
	}
	if got := collectTabBounds(t, tt, tabs); !slices.Equal(got, base) {
		t.Fatalf("keyboard activation shifted tab bounds: before=%v after=%v", base, got)
	}
	tt.Key(0, ui.KeyTab) // Git
	tt.Key(0, ui.KeyTab) // Pin panel
	if !tt.Focused("Pin panel") {
		t.Fatal("Tab did not reach Trailing control")
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if trailingClicks != 1 {
		t.Fatalf("trailingClicks = %d, want 1", trailingClicks)
	}
	tt.Key(0, ui.KeyTab) // Hide inspector
	if !tt.Focused("Hide inspector") {
		t.Fatal("Tab did not reach Collapse control")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if collapsed != 1 {
		t.Fatalf("collapsed = %d, want 1", collapsed)
	}

	// Dynamic list updates: remove Collaboration, reorder Git before Changes, and empty list.
	reordered := []threadpanel.PanelTab{tabs[0], tabs[1], tabs[4], tabs[3]}
	tabsSig.Set(reordered)
	tt.Frame()
	reorderedBounds := collectTabBounds(t, tt, reordered)
	assertTabsWithinWidth(t, reorderedBounds, pinBtn.Bounds, 280)
	if _, still := tt.AccessByRole(ui.RoleButton, "Collaboration"); still {
		t.Fatal("removed dynamic tab Collaboration still mounted")
	}
	tt.ClickAt(reorderedBounds[2].Center())
	tt.Frame()
	if active.Peek() != "git" {
		t.Fatalf("clicking reordered Git tab selected %q", active.Peek())
	}
	if !slices.Equal(selections, []string{"changes", "git"}) {
		t.Fatalf("selections = %v, want [changes git]", selections)
	}

	// Empty dynamic tab list keeps Trailing and Collapse alive with zero timers.
	tabsSig.Set(nil)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Hide inspector"); !ok {
		t.Fatal("empty dynamic tab list hid Collapse button")
	}
	if tt.Timers() != 0 {
		t.Fatalf("idle PanelHeader kept %d timers", tt.Timers())
	}
}
