package settings_test

import (
	"fmt"
	"image/color"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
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
			appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
			tok := theme.TokensForAppearance(appearance)
			border := tok.Selection.Border
			outline := color.RGBA{R: border.R, G: border.G, B: border.B, A: border.A}
			active := items[0].ID
			width := float32(620)
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(appearance.Theme)
				ui.Column(c).Fill().Padding(20).Background(tok.Surface.Canvas).Children(func() {
					ui.Column(c).Width(width).Children(func() {
						settings.SubNavLayout(c, &active, items, settings.SubNavOptions{
							Orientation: settings.SubNavHorizontal,
						}, nil)
					})
				})
			}, 680, 330)
			tt.SetDirection(tc.dir)
			tabBounds := func(i int) ui.Rect {
				t.Helper()
				tab, ok := tt.AccessByRole(ui.RoleTab, items[i].Label)
				if !ok || tab.Selected != (items[i].ID == active) {
					t.Fatalf("tab %q with active ID %q: %+v", items[i].Label, active, tab)
				}
				return tab.Bounds
			}
			assertPill := func(i int) {
				t.Helper()
				tt.Advance(time.Second)
				img := tt.Image()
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

			active = items[3].ID
			tt.Frame()
			tt.Advance(30 * time.Millisecond)
			dest := tabBounds(3)
			if got := tt.Image().RGBAAt(int(dest.X+dest.W/2), int(dest.Y)); got == outline {
				t.Fatal("selection pill snapped to the new tab before the spring finished")
			}
			assertPill(3)

			width = 260
			tt.Frame()
			if tabBounds(3).Y <= tabBounds(0).Y {
				t.Fatal("narrow layout did not wrap")
			}
			assertPill(3)
			active = items[0].ID
			tt.Frame()
			assertPill(0)
			width = 620
			tt.Frame()
			assertPill(0)

			for _, item := range items {
				// The real tab contributes a named control and its text node.
				// The active panel also uses the selected tab's label.
				want := 2
				if item.ID == active {
					want++
				}
				count := 0
				for _, label := range tt.Texts() {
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
	active := "a"
	var changes []string
	tt := ui.NewTester(func(c *ui.Context) {
		settings.SubNavLayout(c, &active, items, settings.SubNavOptions{
			OnChange: func(id string) { changes = append(changes, id) },
		}, func(id string) {
			ui.Button(c, "Inside "+id)
		})
		ui.Button(c, "Done")
	}, 480, 320)
	check := func(name string) {
		t.Helper()
		tab, ok := tt.AccessByRole(ui.RoleTab, name)
		if !ok || !tab.Focused || !tab.Selected || !slices.Equal(tab.Controls, []string{name}) {
			t.Fatalf("expected selected, focused tab %q linked to its panel; got %+v", name, tab)
		}
	}
	clickNode(t, tt, ui.RoleTab, "B")
	items[0], items[1] = items[1], items[0]
	tt.Frame()
	check("B")
	items[0].Disabled = true
	tt.Frame()
	check("A")
	tt.Key(0, ui.KeyEnd)
	check("C")
	items = items[:2]
	tt.Frame()
	check("A")
	items[1].Disabled = true
	tt.Frame()
	for _, item := range items {
		tab, ok := tt.AccessByRole(ui.RoleTab, item.Label)
		if !ok || tab.Focused || tab.Selected || !tab.Disabled {
			t.Fatalf("all-disabled list retained an active tab: %+v", tab)
		}
	}
	if tt.HasText("Inside a") || tt.HasText("Inside b") {
		t.Fatal("all-disabled tablist still built a panel body")
	}
	tt.Key(0, ui.KeyTab)
	if done, _ := tt.AccessByRole(ui.RoleButton, "Done"); !done.Focused {
		t.Fatal("Tab did not leave the disabled list")
	}
	items = nil
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("empty tablist kept requesting frames")
	}
	if _, ok := tt.AccessByRole(ui.RoleTab, ""); ok || !slices.Equal(changes, []string{"b", "c"}) {
		t.Fatalf("empty tablist or callbacks after host updates: tab=%v changes=%v", ok, changes)
	}
}

func TestSubNavSelectionKeepsTabIdentityWhenCallbackReordersItems(t *testing.T) {
	items := []settings.SubNavItem{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}}
	active := "a"
	changes := 0
	var firstPanel string
	tt := ui.NewTesterWith(func(c *ui.Context) {
		settings.SubNavLayout(c, &active, items, settings.SubNavOptions{
			Orientation: settings.SubNavHorizontal,
			OnChange: func(string) {
				changes++
				items[0], items[1] = items[1], items[0]
				items[0].Disabled = true
				items[1].Label = "Renamed A"
			},
		}, func(id string) {
			if changes > 0 && firstPanel == "" {
				firstPanel = id
			}
			ui.Text(c, "Inside "+id)
		})
	}, 420, 250, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if active != "b" || changes != 1 || firstPanel != "b" {
		t.Fatalf("selection = %q after %d changes, first panel = %q, want b after one change", active, changes, firstPanel)
	}
	tt.Frame()
	tab, ok := tt.AccessByRole(ui.RoleTab, "Renamed A")
	_, panelOK := tt.AccessByRole(ui.RoleRegion, "Renamed A")
	if !ok || !tab.Focused || !tab.Selected || !slices.Equal(tab.Controls, []string{"Renamed A"}) ||
		!panelOK || !tt.HasText("Inside a") {
		t.Fatalf("host fallback lost focus or panel linkage: tab %+v, panel present %t", tab, panelOK)
	}
}

func TestBoundedSubNavResizeAndIndependentScroll(t *testing.T) {
	var scroll ui.ScrollState
	items := make([]settings.SubNavItem, 16)
	for i := range items {
		label := fmt.Sprintf("Category %02d", i)
		items[i] = settings.SubNavItem{ID: label, Label: label}
	}
	width := float32(820)
	tt := ui.NewTesterWith(func(c *ui.Context) {
		ui.Column(c).Width(width).Height(280).Children(func() {
			settings.SubNavLayout(c, nil, items, settings.SubNavOptions{
				Label: "Categories", FillHeight: true, Scroll: &scroll,
			}, func(id string) {
				ui.Box(c).Height(760).Shrink(0).Label("Options")
			})
		})
	}, 860, 400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	clickNode(t, tt, ui.RoleTab, items[0].Label)
	panel, _ := tt.AccessByRole(ui.RoleRegion, items[0].Label)
	tt.Wheel(panel.Bounds.X+20, panel.Bounds.Y+20, 0, 120)
	offset := scroll.Y
	if offset <= 0 {
		t.Fatal("wheel did not scroll the panel")
	}
	width = 280
	tt.Frame()
	list, _ := tt.AccessByRole(ui.RoleTabList, "Categories")
	tab, _ := tt.AccessByRole(ui.RoleTab, items[0].Label)
	panel, _ = tt.AccessByRole(ui.RoleRegion, items[0].Label)
	if !list.Horizontal || !tab.Focused || panel.Bounds.H < 32 || panel.Bounds.Y+panel.Bounds.H > 281 {
		t.Fatalf("resized list horizontal=%v focused=%v panel=%+v", list.Horizontal, tab.Focused, panel.Bounds)
	}
	tt.Wheel(tab.Bounds.X+10, tab.Bounds.Y+10, 0, 128)
	after, _ := tt.AccessByRole(ui.RoleTab, items[0].Label)
	if (after.Bounds.Y >= tab.Bounds.Y && !after.Offscreen) || scroll.Y != offset {
		t.Fatalf("nav wheel did not independently scroll: tab %v -> %v, panel %.1f -> %.1f", tab.Bounds, after.Bounds, offset, scroll.Y)
	}
	tt.Key(0, ui.KeyEnd)
	last, ok := tt.AccessByRole(ui.RoleTab, items[len(items)-1].Label)
	if !ok || !last.Focused || last.Offscreen || last.Bounds.H < 1 || last.Bounds.Y < 0 || last.Bounds.Y >= panel.Bounds.Y {
		t.Fatalf("last tab inaccessible from the keyboard: %+v", last)
	}
	width = 160
	tt.Frame()
	last, _ = tt.AccessByRole(ui.RoleTab, items[len(items)-1].Label)
	if !last.Focused || last.Offscreen || last.Bounds.Y >= panel.Bounds.Y {
		t.Fatalf("narrower wrapping hid the focused tab: %+v", last)
	}
	width = 820
	tt.Frame()
	last, _ = tt.AccessByRole(ui.RoleTab, items[len(items)-1].Label)
	list, _ = tt.AccessByRole(ui.RoleTabList, "Categories")
	if !list.Vertical || !last.Focused || last.Offscreen || last.Bounds.Y >= 280 {
		t.Fatalf("restored rail vertical=%v, last tab %+v", list.Vertical, last)
	}
	// The focused ID is now at the opposite end of the scrollable rail.
	items[0], items[len(items)-1] = items[len(items)-1], items[0]
	tt.Frame()
	moved, ok := tt.AccessByRole(ui.RoleTab, items[0].Label)
	if tt.FramePending() {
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
	active := items[0].ID
	tt := ui.NewTesterWith(func(c *ui.Context) {
		ui.Button(c, "Change page").OnClick(func() { active = items[len(items)-1].ID })
		settings.SubNavLayout(c, &active, items, settings.SubNavOptions{
			Orientation: settings.SubNavVertical, ViewportHeight: 180,
		}, func(id string) { ui.Text(c, "Options for "+id) })
	}, 620, 300, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	if err := tt.Click("Change page"); err != nil {
		t.Fatal(err)
	}
	tab, ok := tt.AccessByRole(ui.RoleTab, active)
	if !ok || !tab.Selected || tab.Offscreen || tab.Bounds.H == 0 || tab.Bounds.Y >= 210 {
		t.Fatalf("host-selected tab should scroll into view: %+v", tab)
	}
	if !tt.Focused("Change page") {
		t.Fatal("revealing the selected tab stole focus from the host control")
	}
}

func TestSubNavCanSelectDisplayedFallback(t *testing.T) {
	items := []settings.SubNavItem{{ID: "available", Label: "Available"}, {ID: "removed", Label: "Unavailable", Disabled: true}}
	active := "removed"
	var changes []string
	tt := ui.NewTester(func(c *ui.Context) {
		settings.SubNavLayout(c, &active, items, settings.SubNavOptions{
			OnChange: func(id string) { changes = append(changes, id) },
		}, func(id string) { ui.Text(c, "Options for "+id) })
	}, 480, 300)
	if active != "removed" || !tt.HasText("Options for available") {
		t.Fatalf("fallback display should leave caller selection alone: active=%q", active)
	}
	clickNode(t, tt, ui.RoleTab, "Available")
	if active != "available" || !slices.Equal(changes, []string{"available"}) {
		t.Fatalf("explicitly selecting the displayed fallback: active=%q, changes=%v", active, changes)
	}
	items[1].Disabled = false
	tt.Frame()
	if !tt.HasText("Options for available") {
		t.Fatal("re-enabling the previous tab unexpectedly changed the displayed selection")
	}
}

func TestForcedSubNavRailLeavesRoomForNarrowPanel(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(112).Children(func() {
			settings.SubNavLayout(c, nil, []settings.SubNavItem{{ID: "a", Label: "Appearance"}},
				settings.SubNavOptions{Orientation: settings.SubNavVertical, ViewportHeight: 180},
				func(string) { ui.Box(c).FillWidth().Height(20).Label("Panel content") })
		})
	}, 300, 250)
	panel, ok := tt.AccessByRole(ui.RoleRegion, "Appearance")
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
	appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := theme.TokensForAppearance(appearance)
	outline := color.RGBA{tok.Selection.Border.R, tok.Selection.Border.G, tok.Selection.Border.B, tok.Selection.Border.A}
	active := items[0].ID
	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(appearance.Theme)
		ui.Column(c).Fill().Padding(20).Background(tok.Surface.Canvas).Children(func() {
			settings.SubNavLayout(c, &active, items, settings.SubNavOptions{
				Orientation: settings.SubNavHorizontal,
			}, nil)
		})
	}, 520, 220, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	active = items[2].ID
	tt.Frame()
	dest, ok := tt.AccessByRole(ui.RoleTab, "Account")
	if !ok {
		t.Fatal("missing Account tab")
	}
	if got := tt.Image().RGBAAt(int(dest.Bounds.X+dest.Bounds.W/2), int(dest.Bounds.Y)); got != outline || tt.FramePending() {
		t.Fatalf("ReduceMotion did not snap selection pill immediately: pixel=%v want=%v pending=%v", got, outline, tt.FramePending())
	}

	// Toggling ReduceMotion on mid-flight also settles immediately.
	tt.SetPreferences(ui.Preferences{ReduceMotion: false})
	active = items[0].ID
	tt.Frame()
	tt.Advance(30 * time.Millisecond)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	first, _ := tt.AccessByRole(ui.RoleTab, "Models")
	if got := tt.Image().RGBAAt(int(first.Bounds.X+first.Bounds.W/2), int(first.Bounds.Y)); got != outline || tt.FramePending() {
		t.Fatalf("mid-flight ReduceMotion toggle did not settle pill: pixel=%v want=%v pending=%v", got, outline, tt.FramePending())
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
			active := "appearance"
			pinned := true
			var stageScroll ui.ScrollState
			var outerScroll ui.ScrollState
			disabled := false

			tt := ui.NewTesterWith(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Column(c).Fill().Padding(16).Disabled(disabled).Children(func() {
					settings.SubNavLayout(c.Key("subnav"), &active, items, settings.SubNavOptions{
						Label:           "Sections",
						Orientation:     orient.mode,
						ViewportHeight:  440,
						PanelOwnsScroll: active == "appearance",
						Scroll:          &outerScroll,
					}, func(id string) {
						if id == "appearance" {
							settings.PinnedStage(c.Key("stage"), &pinned, settings.PinnedStageOptions{
								Title:      "Live preview",
								Scroll:     &stageScroll,
								FillHeight: true,
							}, func() {
								ui.Box(c).FillWidth().Height(64).Children(func() {
									ui.Text(c, "Pinned card body").FontSize(13)
								})
							}, func() {
								for i := range 14 {
									ui.Box(c.Key(i)).FillWidth().Height(48).Children(func() {
										ui.Text(c, fmt.Sprintf("Setting item %02d", i)).FontSize(13)
									})
								}
							})
							return
						}
						ui.Box(c).FillWidth().Height(720).Children(func() {
							ui.Text(c, "Models body").FontSize(13)
						})
					})
				})
			}, 900, 620, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()

			previewBefore, ok := tt.Find("Pinned card body")
			if !ok {
				t.Fatalf("missing pinned preview card: texts=%v", tt.Texts())
			}
			itemBefore, ok := tt.Find("Setting item 00")
			if !ok {
				t.Fatalf("missing first setting item: texts=%v", tt.Texts())
			}
			navBefore, ok := tt.AccessByRole(ui.RoleTab, "Appearance")
			if !ok {
				t.Fatal("missing Appearance tab")
			}

			// Wheel-scrolling inside the settings body scrolls only PinnedStage's
			// inner body without moving the pinned preview card or outer SubNav scroll.
			tt.Wheel(itemBefore.X+20, itemBefore.Y+10, 0, 140)
			if stageScroll.Y <= 0 {
				t.Fatalf("expected PinnedStage body to scroll, got stageScroll.Y=%.1f", stageScroll.Y)
			}
			if outerScroll.Y != 0 {
				t.Fatalf("PanelOwnsScroll must not scroll outer SubNav ScrollState, got %.1f", outerScroll.Y)
			}
			previewAfter, ok := tt.Find("Pinned card body")
			if !ok {
				t.Fatal("pinned preview card disappeared after body scroll")
			}
			assertNear(t, "pinned preview Y after body scroll", previewAfter.Y, previewBefore.Y)
			navAfter, _ := tt.AccessByRole(ui.RoleTab, "Appearance")
			assertNear(t, "nav tab Y after body scroll", navAfter.Bounds.Y, navBefore.Bounds.Y)
			itemAfter, ok := tt.Find("Setting item 00")
			if ok && itemAfter.Y >= itemBefore.Y {
				t.Fatalf("setting item did not scroll upward: before=%.1f after=%.1f", itemBefore.Y, itemAfter.Y)
			}

			// Disabled ancestor and hidden window settle with no leaked frames.
			disabled = true
			tt.Frame()
			if tt.FramePending() {
				t.Fatal("disabled PanelOwnsScroll SubNavLayout leaked a pending frame")
			}
			disabled = false
			tt.SetWindowHidden(true)
			tt.Frame()
			if tt.FramePending() {
				t.Fatal("hidden PanelOwnsScroll SubNavLayout leaked a pending frame")
			}
			tt.SetWindowHidden(false)
			tt.Frame()
			if tt.FramePending() {
				t.Fatal("restored PanelOwnsScroll SubNavLayout did not settle")
			}
		})
	}
}
