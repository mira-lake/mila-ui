package settings_test

import (
	"fmt"
	"image/color"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSubNavPillFollowsRealTabBounds(t *testing.T) {
	for _, tc := range []struct {
		name string
		dir  ui.Direction
	}{
		{"LTR", ui.LeftToRight},
		{"RTL", ui.RightToLeft},
	} {
		t.Run(tc.name, func(t *testing.T) {
			items := []settings.SubNavItem{
				{ID: "models", Label: "Models and defaults", Badge: "3"},
				{ID: "appearance", Label: "Appearance", Modified: true},
				{ID: "account", Label: "Account and quota"},
				{ID: "tools", Label: "Tool integration"},
			}
			tok := theme.Resolve(theme.AppearanceBlack, false)
			border := tok.Selection.Border
			outline := color.RGBA{R: border.R, G: border.G, B: border.B, A: border.A}
			active := ui.NewSignal(items[0].ID)
			width := ui.NewSignal[float32](620)

			h := testkit.New(t, func() {
				ui.Column().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Padding(20),
					s.Background(tok.Surface.Canvas),
				).Children(func() {
					ui.Column().Style(s.Width(func() s.Length { return s.Px(width.Get()) })).Children(func() {
						settings.SubNavLayout(active, items, settings.SubNavOptions{
							Orientation: settings.SubNavHorizontal,
						}, nil)
					})
				})
			}, testkit.WithSize(680, 330), testkit.WithMode(theme.AppearanceBlack))
			h.SetDirection(tc.dir)
			h.SettleFrames(2)

			tabBounds := func(i int) ui.Rect {
				t.Helper()
				tab, ok := h.AccessByRole(ui.RoleTab, items[i].Label)
				if !ok || tab.Selected != (items[i].ID == active.Peek()) {
					t.Fatalf("tab %q with active ID %q: %+v", items[i].Label, active.Peek(), tab)
				}
				return tab.Bounds
			}
			assertPill := func(i int) {
				t.Helper()
				h.Advance(time.Second)
				img := h.Image()
				for n, item := range items {
					r := tabBounds(n)
					samples := [][2]int{
						{int(r.X + r.W/2), int(r.Y)},
						{int(r.X + r.W/2), int(r.Y + r.H - 1)},
					}
					for _, p := range samples {
						if got := img.RGBAAt(p[0], p[1]); (got == outline) != (i == n) {
							t.Errorf("tab %q outline pixel at %v = %v, want selection outline %v present=%t", item.Label, p, got, outline, i == n)
						}
					}
				}
			}
			assertPill(0)
			first, last := tabBounds(0), tabBounds(3)
			if first.Y != last.Y || (last.X < first.X) != (tc.dir == ui.RightToLeft) {
				t.Fatalf("unwrapped %s tab order: first=%v last=%v", tc.name, first, last)
			}

			// Pure-paint spring glide: Made == 0, Measured == 0 throughout glide!
			active.Set(items[3].ID)
			h.Frame()
			h.AssertBudget("pill-spring-glide", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
				h.Advance(30 * time.Millisecond)
			})
			dest := tabBounds(3)
			if got := h.Image().RGBAAt(int(dest.X+dest.W/2), int(dest.Y)); got == outline {
				t.Fatal("selection pill snapped to the new tab before the spring finished")
			}
			assertPill(3)

			width.Set(260)
			h.SettleFrames(2)
			if tabBounds(3).Y <= tabBounds(0).Y {
				t.Fatal("narrow layout did not wrap")
			}
			assertPill(3)
			active.Set(items[0].ID)
			h.Frame()
			assertPill(0)
			width.Set(620)
			h.SettleFrames(2)
			assertPill(0)

			for _, item := range items {
				// Each tab renders a single visible text node; MyGo 1.0 deduplicates
				// the element's accessible label from Texts() unless inner text differs
				// (for example when a badge adds another text node). The active panel
				// also carries the selected tab's label.
				want := 1
				if item.Badge != "" {
					want++
				}
				if item.ID == active.Peek() {
					want++
				}
				count := 0
				for _, label := range h.Texts() {
					if label == item.Label {
						count++
					}
				}
				if count != want {
					t.Errorf("tab %q has %d label entries, want %d", item.Label, count, want)
				}
			}
		})
	}
}

func TestSubNavDynamicTabs(t *testing.T) {
	items := []settings.SubNavItem{
		{ID: "a", Label: "A"}, {ID: "b", Label: "B"}, {ID: "c", Label: "C"},
	}
	itemsSig := ui.NewSignalFunc(slices.Clone(items), nil)
	active := ui.NewSignal("a")
	var changes []string
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			settings.SubNavLayout(active, itemsSig, settings.SubNavOptions{
				OnChange: func(id string) { changes = append(changes, id) },
			}, func(id string) {
				ui.Button("Inside " + id)
			})
			ui.Button("Done")
		})
	}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	check := func(name string) {
		t.Helper()
		tab, ok := h.AccessByRole(ui.RoleTab, name)
		if !ok || !tab.Focused || !tab.Selected || !slices.Equal(tab.Controls, []string{name}) {
			t.Fatalf("expected selected, focused tab %q linked to its panel; got %+v", name, tab)
		}
	}
	clickNode(t, h, ui.RoleTab, "B")
	items[0], items[1] = items[1], items[0]
	itemsSig.Set(slices.Clone(items))
	h.SettleFrames(2)
	check("B")
	items[0].Disabled = true
	itemsSig.Set(slices.Clone(items))
	h.SettleFrames(2)
	check("A")
	h.Key(0, ui.KeyEnd)
	h.Frame()
	check("C")
	items = items[:2]
	itemsSig.Set(slices.Clone(items))
	h.SettleFrames(2)
	check("A")
	items[1].Disabled = true
	itemsSig.Set(slices.Clone(items))
	h.SettleFrames(2)
	for _, item := range items {
		tab, ok := h.AccessByRole(ui.RoleTab, item.Label)
		if !ok || tab.Focused || tab.Selected || !tab.Disabled {
			t.Fatalf("all-disabled list retained an active tab: %+v", tab)
		}
	}
	if h.HasText("Inside a") || h.HasText("Inside b") {
		t.Fatal("all-disabled tablist still built a panel body")
	}
	h.Key(0, ui.KeyTab)
	h.Frame()
	if done, _ := h.AccessByRole(ui.RoleButton, "Done"); !done.Focused {
		t.Fatal("Tab did not leave the disabled list")
	}
	items = nil
	itemsSig.Set(nil)
	h.SettleFrames(2)
	h.Advance(time.Second)
	if h.FrameRequested() || h.Animating() || h.Timers() != 0 {
		t.Fatal("empty tablist kept requesting frames")
	}
	if _, ok := h.AccessByRole(ui.RoleTab, ""); ok || !slices.Equal(changes, []string{"b", "c"}) {
		t.Fatalf("empty tablist or callbacks after host updates: tab=%v changes=%v", ok, changes)
	}
}

func TestSubNavSelectionKeepsTabIdentityWhenCallbackReordersItems(t *testing.T) {
	items := []settings.SubNavItem{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}}
	itemsSig := ui.NewSignalFunc(slices.Clone(items), nil)
	active := ui.NewSignal("a")
	changes := 0

	h := testkit.New(t, func() {
		settings.SubNavLayout(active, itemsSig, settings.SubNavOptions{
			Orientation: settings.SubNavHorizontal,
			OnChange: func(string) {
				changes++
				items[0], items[1] = items[1], items[0]
				items[0].Disabled = true
				items[1].Label = "Renamed A"
				itemsSig.Set(slices.Clone(items))
			},
		}, func(id string) {
			ui.Text("Inside " + id)
		})
	}, testkit.WithSize(420, 250), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	h.Key(0, ui.KeyTab)
	h.Frame()
	h.Key(0, ui.KeyRight)
	h.SettleFrames(2)
	if active.Peek() != "b" || changes != 1 {
		t.Fatalf("selection = %q after %d changes, want b after one change", active.Peek(), changes)
	}
	tab, ok := h.AccessByRole(ui.RoleTab, "Renamed A")
	_, panelOK := h.AccessByRole(ui.RoleRegion, "Renamed A")
	if !ok || !tab.Focused || !tab.Selected || !slices.Equal(tab.Controls, []string{"Renamed A"}) ||
		!panelOK || !h.HasText("Inside a") {
		t.Fatalf("host fallback lost focus or panel linkage: tab %+v, panel present %t", tab, panelOK)
	}
}

func TestBoundedSubNavResizeAndIndependentScroll(t *testing.T) {
	scroll := ui.NewScrollState()
	items := make([]settings.SubNavItem, 16)
	for i := range items {
		label := fmt.Sprintf("Category %02d", i)
		items[i] = settings.SubNavItem{ID: label, Label: label}
	}
	itemsSig := ui.NewSignalFunc(slices.Clone(items), nil)
	width := ui.NewSignal[float32](820)

	h := testkit.New(t, func() {
		ui.Column().Style(
			s.Width(func() s.Length { return s.Px(width.Get()) }),
			s.Height(280),
		).Children(func() {
			settings.SubNavLayout(nil, itemsSig, settings.SubNavOptions{
				Label: prop.Str("Categories"), FillHeight: true, Scroll: scroll,
			}, func(id string) {
				ui.Box().Label("Options").Style(s.Height(760), s.NoShrink(true))
			})
		})
	}, testkit.WithSize(860, 400), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	clickNode(t, h, ui.RoleTab, items[0].Label)
	panel, _ := h.AccessByRole(ui.RoleRegion, items[0].Label)
	h.Scroll(ui.Point{X: panel.Bounds.X + 20, Y: panel.Bounds.Y + 20}, 0, 120)
	h.Frame()
	offset := scroll.Y()
	if offset <= 0 {
		t.Fatal("wheel did not scroll the panel")
	}
	width.Set(280)
	h.SettleFrames(2)
	list, _ := h.AccessByRole(ui.RoleTabList, "Categories")
	tab, _ := h.AccessByRole(ui.RoleTab, items[0].Label)
	panel, _ = h.AccessByRole(ui.RoleRegion, items[0].Label)
	if !list.Horizontal || !tab.Focused || panel.Bounds.H < 32 || panel.Bounds.Y+panel.Bounds.H > 281 {
		t.Fatalf("resized list horizontal=%v focused=%v panel=%+v", list.Horizontal, tab.Focused, panel.Bounds)
	}
	h.Scroll(ui.Point{X: tab.Bounds.X + 10, Y: tab.Bounds.Y + 10}, 0, 128)
	h.Frame()
	after, _ := h.AccessByRole(ui.RoleTab, items[0].Label)
	if (after.Bounds.Y >= tab.Bounds.Y && !after.Offscreen) || scroll.Y() != offset {
		t.Fatalf("nav wheel did not independently scroll: tab %v -> %v, panel %.1f -> %.1f", tab.Bounds, after.Bounds, offset, scroll.Y())
	}
	h.Key(0, ui.KeyEnd)
	h.SettleFrames(2)
	last, ok := h.AccessByRole(ui.RoleTab, items[len(items)-1].Label)
	if !ok || !last.Focused || last.Offscreen || last.Bounds.H < 1 || last.Bounds.Y < 0 || last.Bounds.Y >= panel.Bounds.Y {
		t.Fatalf("last tab inaccessible from the keyboard: %+v", last)
	}
	width.Set(160)
	h.SettleFrames(2)
	last, _ = h.AccessByRole(ui.RoleTab, items[len(items)-1].Label)
	panel, _ = h.AccessByRole(ui.RoleRegion, items[len(items)-1].Label)
	if !last.Focused || last.Offscreen || last.Bounds.Y >= panel.Bounds.Y {
		t.Fatalf("narrower wrapping hid the focused tab: %+v panel=%+v", last, panel.Bounds)
	}
	width.Set(820)
	h.SettleFrames(2)
	last, _ = h.AccessByRole(ui.RoleTab, items[len(items)-1].Label)
	list, _ = h.AccessByRole(ui.RoleTabList, "Categories")
	if !list.Vertical || !last.Focused || last.Offscreen || last.Bounds.Y >= 280 {
		t.Fatalf("restored rail vertical=%v, last tab %+v", list.Vertical, last)
	}
	// The focused ID is now at the opposite end of the scrollable rail.
	items[0], items[len(items)-1] = items[len(items)-1], items[0]
	itemsSig.Set(slices.Clone(items))
	h.SettleFrames(2)
	moved, ok := h.AccessByRole(ui.RoleTab, items[0].Label)
	if h.FrameRequested() || h.Animating() {
		t.Fatal("bounded navigation did not settle after layout")
	}
	if !ok || !moved.Focused || !moved.Selected || moved.Bounds.H < 1 || moved.Bounds.Y < 0 || moved.Bounds.Y >= 280 {
		t.Fatalf("reordered tab is outside the rail: %+v", moved)
	}
}

func TestSubNavRevealsHostSelectionInBoundedRail(t *testing.T) {
	items := make([]settings.SubNavItem, 12)
	for i := range items {
		label := fmt.Sprintf("Page %02d", i)
		items[i] = settings.SubNavItem{ID: label, Label: label}
	}
	active := ui.NewSignal(items[0].ID)
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Button("Change page").OnClick(func() { active.Set(items[len(items)-1].ID) })
			settings.SubNavLayout(active, items, settings.SubNavOptions{
				Orientation: settings.SubNavVertical, ViewportHeight: 180,
			}, func(id string) { ui.Text("Options for " + id) })
		})
	}, testkit.WithSize(620, 300), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	h.MustClick("Change page")
	h.SettleFrames(2)
	tab, ok := h.AccessByRole(ui.RoleTab, active.Peek())
	if !ok || !tab.Selected || tab.Offscreen || tab.Bounds.H == 0 || tab.Bounds.Y >= 210 {
		t.Fatalf("host-selected tab should scroll into view: %+v", tab)
	}
	if !h.Focused("Change page") {
		t.Fatal("revealing the selected tab stole focus from the host control")
	}
}

func TestSubNavCanSelectDisplayedFallback(t *testing.T) {
	items := []settings.SubNavItem{{ID: "available", Label: "Available"}, {ID: "removed", Label: "Unavailable", Disabled: true}}
	itemsSig := ui.NewSignalFunc(slices.Clone(items), nil)
	active := ui.NewSignal("removed")
	var changes []string
	h := testkit.New(t, func() {
		settings.SubNavLayout(active, itemsSig, settings.SubNavOptions{
			OnChange: func(id string) { changes = append(changes, id) },
		}, func(id string) { ui.Text("Options for " + id) })
	}, testkit.WithSize(480, 300), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	if active.Peek() != "removed" || !h.HasText("Options for available") {
		t.Fatalf("fallback display should leave caller selection alone: active=%q", active.Peek())
	}
	clickNode(t, h, ui.RoleTab, "Available")
	if active.Peek() != "available" || !slices.Equal(changes, []string{"available"}) {
		t.Fatalf("explicitly selecting the displayed fallback: active=%q, changes=%v", active.Peek(), changes)
	}
	items[1].Disabled = false
	itemsSig.Set(slices.Clone(items))
	h.SettleFrames(2)
	if !h.HasText("Options for available") {
		t.Fatal("re-enabling the previous tab unexpectedly changed the displayed selection")
	}
}

func TestForcedSubNavRailLeavesRoomForNarrowPanel(t *testing.T) {
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(112)).Children(func() {
			settings.SubNavLayout(nil, []settings.SubNavItem{{ID: "a", Label: "Appearance"}},
				settings.SubNavOptions{Orientation: settings.SubNavVertical, ViewportHeight: 180},
				func(string) { ui.Box().Label("Panel content").Style(s.Width(s.Fill), s.Height(20)) })
		})
	}, testkit.WithSize(300, 250), testkit.WithReduceMotion(true))
	h.SettleFrames(2)
	panel, ok := h.AccessByRole(ui.RoleRegion, "Appearance")
	if !ok || panel.Bounds.W < 30 || panel.Bounds.X+panel.Bounds.W > 112.5 {
		t.Fatalf("forced rail squeezed the panel outside its container: %+v", panel)
	}
}

func TestSubNavReduceMotionSnapsPillImmediately(t *testing.T) {
	items := []settings.SubNavItem{
		{ID: "models", Label: "Models"},
		{ID: "appearance", Label: "Appearance"},
		{ID: "account", Label: "Account"},
	}
	tok := theme.Resolve(theme.AppearanceBlack, false)
	outline := color.RGBA{tok.Selection.Border.R, tok.Selection.Border.G, tok.Selection.Border.B, tok.Selection.Border.A}
	active := ui.NewSignal(items[0].ID)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(tok.Surface.Canvas)).Children(func() {
			settings.SubNavLayout(active, items, settings.SubNavOptions{
				Orientation: settings.SubNavHorizontal,
			}, nil)
		})
	}, testkit.WithSize(520, 220), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	active.Set(items[2].ID)
	h.Frame()
	dest, ok := h.AccessByRole(ui.RoleTab, "Account")
	if !ok {
		t.Fatal("missing Account tab")
	}
	if got := h.Image().RGBAAt(int(dest.Bounds.X+dest.Bounds.W/2), int(dest.Bounds.Y)); got != outline || h.Animating() || h.FrameRequested() {
		t.Fatalf("ReduceMotion did not snap selection pill immediately: pixel=%v want=%v anim=%v frame=%v", got, outline, h.Animating(), h.FrameRequested())
	}

	// Toggling ReduceMotion on mid-flight also settles immediately.
	h.SetPreferences(ui.Preferences{ReduceMotion: false})
	h.Frame()
	active.Set(items[0].ID)
	h.Frame()
	h.Advance(30 * time.Millisecond)
	h.SetPreferences(ui.Preferences{ReduceMotion: true})
	h.Frame()
	first, _ := h.AccessByRole(ui.RoleTab, "Models")
	if got := h.Image().RGBAAt(int(first.Bounds.X+first.Bounds.W/2), int(first.Bounds.Y)); got != outline || h.Animating() || h.FrameRequested() {
		t.Fatalf("mid-flight ReduceMotion toggle did not settle pill: pixel=%v want=%v anim=%v frame=%v", got, outline, h.Animating(), h.FrameRequested())
	}
}

func TestSubNavPanelOwnsScrollWithPinnedStage(t *testing.T) {
	for _, orient := range []struct {
		name string
		mode settings.SubNavOrientation
	}{
		{"vertical", settings.SubNavVertical},
		{"horizontal", settings.SubNavHorizontal},
	} {
		t.Run(orient.name, func(t *testing.T) {
			items := []settings.SubNavItem{
				{ID: "models", Label: "Models"},
				{ID: "appearance", Label: "Appearance"},
			}
			active := ui.NewSignal("appearance")
			pinned := ui.NewSignal(true)
			stageScroll := ui.NewScrollState()
			outerScroll := ui.NewScrollState()
			disabled := ui.NewSignal(false)

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Disabled(disabled).Children(func() {
					settings.SubNavLayout(active, items, settings.SubNavOptions{
						Label:           prop.Str("Sections"),
						Orientation:     orient.mode,
						ViewportHeight:  440,
						PanelOwnsScroll: true,
						Scroll:          outerScroll,
					}, func(id string) {
						if id == "appearance" {
							settings.PinnedStage(pinned, settings.PinnedStageOptions{
								Title:      prop.Str("Live preview"),
								Scroll:     stageScroll,
								FillHeight: true,
							}, func() {
								ui.Box().Style(s.Width(s.Fill), s.Height(64)).Children(func() {
									ui.Text("Pinned card body").Style(s.FontSize(13))
								})
							}, func() {
								for i := range 14 {
									ui.Box().Style(s.Width(s.Fill), s.Height(48)).Children(func() {
										ui.Text(fmt.Sprintf("Setting item %02d", i)).Style(s.FontSize(13))
									})
								}
							})
							return
						}
						ui.Box().Style(s.Width(s.Fill), s.Height(720)).Children(func() {
							ui.Text("Models body").Style(s.FontSize(13))
						})
					})
				})
			}, testkit.WithAlwaysShowScrollbars(), testkit.WithSize(900, 620), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(3)

			previewBefore, ok := h.Find("Pinned card body")
			if !ok {
				t.Fatalf("missing pinned preview card: texts=%v", h.Texts())
			}
			itemBefore, ok := h.Find("Setting item 00")
			if !ok {
				t.Fatalf("missing first setting item: texts=%v", h.Texts())
			}
			navBefore, ok := h.AccessByRole(ui.RoleTab, "Appearance")
			if !ok {
				t.Fatal("missing Appearance tab")
			}

			// Wheel-scrolling inside the settings body scrolls only PinnedStage's
			// inner body without moving the pinned preview card or outer SubNav scroll.
			h.Scroll(ui.Point{X: itemBefore.X + 20, Y: itemBefore.Y + 10}, 0, 140)
			h.Frame()
			if stageScroll.Y() <= 0 {
				t.Fatalf("expected PinnedStage body to scroll, got stageScroll.Y=%.1f", stageScroll.Y())
			}
			if outerScroll.Y() != 0 {
				t.Fatalf("PanelOwnsScroll must not scroll outer SubNav ScrollState, got %.1f", outerScroll.Y())
			}
			previewAfter, ok := h.Find("Pinned card body")
			if !ok {
				t.Fatal("pinned preview card disappeared after body scroll")
			}
			assertNear(t, "pinned preview Y after body scroll", previewAfter.Y, previewBefore.Y)
			navAfter, _ := h.AccessByRole(ui.RoleTab, "Appearance")
			assertNear(t, "nav tab Y after body scroll", navAfter.Bounds.Y, navBefore.Bounds.Y)
			itemAfter, ok := h.Find("Setting item 00")
			if ok && itemAfter.Y >= itemBefore.Y {
				t.Fatalf("setting item did not scroll upward: before=%.1f after=%.1f", itemBefore.Y, itemAfter.Y)
			}

			// Disabled ancestor and hidden window settle with no leaked frames.
			disabled.Set(true)
			h.SettleFrames(2)
			if h.FrameRequested() || h.Animating() || h.Timers() != 0 {
				t.Fatal("disabled PanelOwnsScroll SubNavLayout leaked a pending frame")
			}
			disabled.Set(false)
			h.SetWindowHidden(true)
			h.SettleFrames(2)
			if h.FrameRequested() || h.Animating() || h.Timers() != 0 {
				t.Fatal("hidden PanelOwnsScroll SubNavLayout leaked a pending frame")
			}
			h.SetWindowHidden(false)
			h.SettleFrames(2)
			if h.FrameRequested() || h.Animating() || h.Timers() != 0 {
				t.Fatal("restored PanelOwnsScroll SubNavLayout did not settle")
			}
		})
	}
}

func TestSubNavLiveLabelsRetargetSelection(t *testing.T) {
	for _, bounded := range []bool{false, true} {
		items := []settings.SubNavItem{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}, {ID: "c", Label: "C"}, {ID: "d", Label: "D"}}
		sig := ui.NewSignalFunc(slices.Clone(items), nil)
		opts := settings.SubNavOptions{Orientation: settings.SubNavHorizontal}
		if bounded {
			opts.ViewportHeight = 130
		}
		h := testkit.New(t, func() {
			settings.SubNavLayout(ui.NewSignal("d"), sig, opts, nil)
		}, testkit.WithSize(480, 220), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
		h.SettleFrames(3)
		items[0].Label = "A longer label for the first option"
		if bounded {
			items[1].Label = "Another option with a much longer label"
			items[2].Label = "An equally long label for a third option"
		}
		sig.Set(items)
		h.SettleFrames(5)
		r := h.MustAccessByRole(ui.RoleTab, "D")
		if r.Offscreen || r.Bounds.Y > 65 {
			t.Errorf("selection not revealed: %v", r.Bounds)
			continue
		}
		tok := theme.Resolve(theme.AppearanceBlack, false)
		edge := tok.Selection.Border
		if got := h.Image().RGBAAt(int(r.Bounds.X+r.Bounds.W/2), int(r.Bounds.Y)); got != (color.RGBA{edge.R, edge.G, edge.B, edge.A}) {
			t.Errorf("bounded=%t: outline %v at %v", bounded, got, r.Bounds)
		}
	}
}

func TestSubNavCallbackRemovesTargets(t *testing.T) {
	for _, mode := range []string{"items", "ancestor", "remove", "outside"} {
		for _, mouse := range []bool{false, true} {
			items := ui.NewSignalFunc([]settings.SubNavItem{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}}, nil)
			show, disabled := ui.NewSignal(true), ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Children(func() {
					ui.Show(show, func() {
						settings.SubNavLayout(ui.NewSignal("a"), items, settings.SubNavOptions{Orientation: settings.SubNavHorizontal, OnChange: func(string) {
							switch mode {
							case "items":
								items.Set([]settings.SubNavItem{{ID: "a", Label: "A", Disabled: true}, {ID: "b", Label: "B", Disabled: true}})
							case "ancestor":
								disabled.Set(true)
							case "remove":
								show.Set(false)
							}
						}}, nil).Disabled(disabled)
					})
					ui.Button("Outside").OnClick(func() { items.Set([]settings.SubNavItem{{ID: "b", Label: "B"}}) })
				})
			}, testkit.WithSize(480, 280), testkit.WithReduceMotion(true))
			h.MustFocus("A")
			if mode == "outside" {
				h.MustClick("Outside")
			} else if mouse {
				clickNode(t, h, ui.RoleTab, "B")
			} else {
				h.Key(0, ui.KeyRight)
			}
			h.SettleFrames(3)
			if r, ok := h.AccessByRole(ui.RoleTab, "B"); ok && r.Focused {
				t.Errorf("mode=%s mouse=%v focus returned to B", mode, mouse)
			}
		}
	}
}

func BenchmarkSubNavUpdates(b *testing.B) {
	items := make([]settings.SubNavItem, 24)
	for i := range items {
		id := fmt.Sprint(i)
		items[i] = settings.SubNavItem{ID: id, Label: id}
	}
	for _, mode := range []string{"equal", "key", "badge"} {
		b.Run(mode, func(b *testing.B) {
			sig := ui.NewSignalFunc(slices.Clone(items), nil)
			h := testkit.New(b, func() {
				settings.SubNavLayout(nil, sig, settings.SubNavOptions{Orientation: settings.SubNavHorizontal}, nil)
			}, testkit.WithSize(800, 300), testkit.WithReduceMotion(true))
			h.MustFocus("0")
			h.SettleFrames(3)
			b.ReportAllocs()
			for b.Loop() {
				if mode == "key" {
					h.Key(0, ui.KeyRight)
				} else {
					if mode == "badge" {
						items[1].Modified = !items[1].Modified
					}
					sig.Set(items)
				}
				h.Frame()
			}
		})
	}
}

func TestSubNavRespectsHostFocus(t *testing.T) {
	var external ui.Element
	h := testkit.New(t, func() {
		external = ui.Button("External")
		items := []settings.SubNavItem{{ID: "A", Label: "A"}, {ID: "B", Label: "B"}}
		settings.SubNavLayout(ui.NewSignal("A"), items, settings.SubNavOptions{
			OnChange: func(string) { external.Focus() },
		}, func(id string) { ui.Text(id) })
	}, testkit.WithSize(500, 400))
	clickNode(t, h, ui.RoleTab, "B")
	if !h.Focused("External") {
		t.Fatal("selection stole host focus")
	}
}

func TestSubNavSynchronousFallbackFocus(t *testing.T) {
	for _, remove := range []bool{false, true} {
		for _, redirect := range []bool{false, true} {
			items := ui.NewSignalFunc([]settings.SubNavItem{{ID: "A", Label: "A"}, {ID: "B", Label: "B"}}, nil)
			h := testkit.New(t, func() {
				external := ui.Button("External")
				settings.SubNavLayout(ui.NewSignal("A"), items, settings.SubNavOptions{OnChange: func(string) {
					next := slices.Clone(items.Peek())
					if remove {
						next = next[:1]
					} else {
						next[1].Disabled = true
					}
					items.Set(next)
					ui.Flush()
					if redirect {
						external.Focus()
					}
				}}, func(id string) { ui.Text("Body " + id) })
			}, testkit.WithSize(500, 400))
			clickNode(t, h, ui.RoleTab, "B")
			h.SettleFrames(2)
			a := h.MustAccessByRole(ui.RoleTab, "A")
			if !a.Selected || a.Focused == redirect || h.Focused("External") != redirect {
				t.Errorf("remove=%t redirect=%t fallback focus=%t", remove, redirect, a.Focused)
			}
		}
	}
}
