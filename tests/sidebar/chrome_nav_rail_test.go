package sidebar_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestNavRailLayoutSelectionAndModes(t *testing.T) {
	modes := []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack}
	for _, mode := range modes {
		activeID := "home"
		toggleClicks := 0
		usageClicks := 0
		settingsClicks := 0

		tt := ui.NewTesterWith(func(c *ui.Context) {
			theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
			tok := theme.TokensOf(c)
			ui.Row(c).Width(320).Height(420).Background(tok.Surface.Canvas).Children(func() {
				c.Key("nav-rail")
				sidebar.NavRail(c, []sidebar.NavRailItem{
					{ID: "home", Label: "Home", Icon: icons.Home(), OnClick: func() { activeID = "home" }},
					{ID: "tasks", Label: "Tasks", Icon: icons.ListChecks(), OnClick: func() { activeID = "tasks" }},
					{ID: "locked", Label: "Locked", Icon: icons.Clock(), Disabled: true, OnClick: func() { activeID = "locked" }},
				}, sidebar.NavRailOptions{
					Label:        "Main Rail",
					ActiveID:     activeID,
					Background:   tok.Surface.Subtle,
					ReduceMotion: true,
					TopHeader: func(c *ui.Context) {
						c.Key("rail-toggle")
						button.IconButton(c, "Toggle Sidebar", icons.PanelLeft(), button.Style{
							Variant:      button.Quiet,
							Size:         button.Small,
							ReduceMotion: true,
						}).OnClick(func() { toggleClicks++ })
					},
					Middle: func(c *ui.Context) {
						ui.Box(c).Fill().Center().Children(func() {
							ui.Text(c, "M").SingleLine()
						})
					},
					Lower: func(c *ui.Context) {
						c.Key("rail-usage")
						button.IconButton(c, "Usage", icons.Gauge(), button.Style{
							Variant:      button.Quiet,
							Size:         button.Small,
							ReduceMotion: true,
						}).OnClick(func() { usageClicks++ })
					},
					Footer: func(c *ui.Context) {
						c.Key("rail-settings")
						button.IconButton(c, "Settings", icons.Settings(), button.Style{
							Variant:      button.Quiet,
							Size:         button.Small,
							ReduceMotion: true,
						}).OnClick(func() { settingsClicks++ })
					},
				})

				ui.Column(c).Grow(1).FillHeight().MinWidth(0).Children(func() {
					c.Key("sb-header")
					sidebar.Header(c, sidebar.HeaderOptions{
						Label: "Sidebar Header",
						Leading: func(c *ui.Context) {
							ui.Text(c, "Workspace").SingleLine()
						},
						Trailing: func(c *ui.Context) {
							c.Key("hdr-search")
							button.IconButton(c, "Search", icons.Search(), button.Style{
								Variant:      button.Quiet,
								Size:         button.Small,
								ReduceMotion: true,
							})
						},
					})
					ui.Box(c).FillWidth().Grow(1).MinHeight(0)
					c.Key("sb-footer")
					sidebar.Footer(c, sidebar.FooterOptions{
						Label: "Sidebar Footer",
						Content: func(c *ui.Context) {
							c.Key("sb-archived")
							sidebar.ActionRow(c, "Archived", icons.Archive(), sidebar.ActionRowOptions{
								Height: 28,
								Count:  7,
							})
						},
					})
				})
			})
		}, 320, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()

		railNode, ok := tt.AccessByRole(ui.RoleNavigation, "Main Rail")
		if !ok {
			t.Fatalf("mode=%v missing NavRail navigation landmark", mode)
		}
		if railNode.Bounds.W != 44 {
			t.Fatalf("mode=%v NavRail width = %.1f, want 44", mode, railNode.Bounds.W)
		}

		// Verify skyline alignment: NavRail TopHeader and sidebar.Header both share 36-DIP height.
		toggleBtn, ok := tt.AccessByRole(ui.RoleButton, "Toggle Sidebar")
		if !ok {
			t.Fatalf("mode=%v missing TopHeader toggle button", mode)
		}
		searchBtn, ok := tt.AccessByRole(ui.RoleButton, "Search")
		if !ok {
			t.Fatalf("mode=%v missing Header trailing search button", mode)
		}
		if diff := toggleBtn.Bounds.Y + toggleBtn.Bounds.H/2 - (searchBtn.Bounds.Y + searchBtn.Bounds.H/2); diff < -1 || diff > 1 {
			t.Fatalf("mode=%v TopHeader center Y=%.1f vs Header center Y=%.1f misaligned", mode, toggleBtn.Bounds.Y+toggleBtn.Bounds.H/2, searchBtn.Bounds.Y+searchBtn.Bounds.H/2)
		}

		// Verify footer skyline alignment: NavRail Settings button and sidebar.Footer Archived row share the 36-DIP bottom band.
		settingsBtn, ok := tt.AccessByRole(ui.RoleButton, "Settings")
		if !ok {
			t.Fatalf("mode=%v missing NavRail Footer Settings button", mode)
		}
		archivedBtn, ok := tt.AccessByRole(ui.RoleButton, "Archived")
		if !ok {
			t.Fatalf("mode=%v missing Footer Archived row", mode)
		}
		if archivedBtn.Value != "7" {
			t.Fatalf("mode=%v Footer Archived accessibility value = %q, want %q", mode, archivedBtn.Value, "7")
		}
		settingsCenterY := settingsBtn.Bounds.Y + settingsBtn.Bounds.H/2
		archivedCenterY := archivedBtn.Bounds.Y + archivedBtn.Bounds.H/2
		if diff := settingsCenterY - archivedCenterY; diff < -1 || diff > 1 {
			t.Fatalf("mode=%v NavRail footer center Y=%.1f vs sidebar.Footer center Y=%.1f misaligned", mode, settingsCenterY, archivedCenterY)
		}
		// Bottom band center sits 18 DIP above the 420-DIP bottom edge (= 402 DIP).
		if settingsCenterY < 400 || settingsCenterY > 404 {
			t.Fatalf("mode=%v expected 36-DIP footer band center near 402, got %.1f", mode, settingsCenterY)
		}

		// Primary selection & click behavior.
		homeBtn, ok := tt.AccessByRole(ui.RoleButton, "Home")
		if !ok || !homeBtn.Checked {
			t.Fatalf("mode=%v Home item expected Checked=true, got ok=%v node=%+v", mode, ok, homeBtn)
		}
		if err := tt.Click("Tasks"); err != nil {
			t.Fatalf("mode=%v click Tasks: %v", mode, err)
		}
		if activeID != "tasks" {
			t.Fatalf("mode=%v activeID = %q, want tasks", mode, activeID)
		}
		tasksBtn, _ := tt.AccessByRole(ui.RoleButton, "Tasks")
		if !tasksBtn.Checked {
			t.Fatalf("mode=%v Tasks item expected Checked=true after click", mode)
		}

		// Disabled item does not fire.
		_ = tt.Click("Locked")
		if activeID != "tasks" {
			t.Fatalf("mode=%v disabled rail item changed activeID to %q", mode, activeID)
		}

		// TopHeader, Lower, and Footer controls all fire.
		if err := tt.Click("Toggle Sidebar"); err != nil {
			t.Fatalf("mode=%v click Toggle Sidebar: %v", mode, err)
		}
		if err := tt.Click("Usage"); err != nil {
			t.Fatalf("mode=%v click Usage: %v", mode, err)
		}
		if err := tt.Click("Settings"); err != nil {
			t.Fatalf("mode=%v click Settings: %v", mode, err)
		}
		if toggleClicks != 1 || usageClicks != 1 || settingsClicks != 1 {
			t.Fatalf("mode=%v slot clicks = (%d,%d,%d), want (1,1,1)", mode, toggleClicks, usageClicks, settingsClicks)
		}
	}
}

func TestHeaderFooterCustomGeometryAndActionRowCount(t *testing.T) {
	count := 0
	showCount := false
	useTrailing := false
	tooltip := ""
	customValue := ""
	var headerRect, footerRect ui.Rect

	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Column(c).Width(260).Height(200).Children(func() {
			c.Key("hdr")
			hdr := sidebar.Header(c, sidebar.HeaderOptions{
				Height:  40,
				NoDrag:  true,
				Leading: func(c *ui.Context) { ui.Text(c, "Title").SingleLine() },
			})
			headerRect = hdr.Bounds()

			c.Key("act")
			var trailing func(*ui.Context)
			if useTrailing {
				trailing = func(c *ui.Context) { ui.Text(c, "Custom").SingleLine() }
			}
			row := sidebar.ActionRow(c, "Archived", icons.Archive(), sidebar.ActionRowOptions{
				Count:     count,
				ShowCount: showCount,
				Tooltip:   tooltip,
				Trailing:  trailing,
			})
			if customValue != "" {
				row.Value(customValue)
			}

			ui.Box(c).FillWidth().Grow(1).MinHeight(0)

			c.Key("ftr")
			ftr := sidebar.Footer(c, sidebar.FooterOptions{
				Height:         42,
				HideTopDivider: true,
				Content:        func(c *ui.Context) { ui.Text(c, "Bottom").SingleLine() },
			})
			footerRect = ftr.Bounds()
		})
	}, 280, 220, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	tt.Frame()

	if headerRect.H != 40 {
		t.Fatalf("custom Header height = %.1f, want 40", headerRect.H)
	}
	if footerRect.H != 42 {
		t.Fatalf("custom Footer height (HideTopDivider=true) = %.1f, want 42", footerRect.H)
	}
	if tt.HasText("0") {
		t.Fatal("ActionRow with Count=0 and ShowCount=false rendered 0")
	}
	if btn, ok := tt.AccessByRole(ui.RoleButton, "Archived"); !ok || btn.Value != "" {
		t.Fatalf("Count=0 ShowCount=false access value = %q (ok=%v), want empty", btn.Value, ok)
	}

	showCount = true
	tt.Frame()
	if !tt.HasText("0") {
		t.Fatal("ActionRow with Count=0 and ShowCount=true did not render 0")
	}
	if btn, ok := tt.AccessByRole(ui.RoleButton, "Archived"); !ok || btn.Value != "0" {
		t.Fatalf("Count=0 ShowCount=true access value = %q (ok=%v), want 0", btn.Value, ok)
	}

	count = -3
	tt.Frame()
	if tt.HasText("-3") {
		t.Fatal("ActionRow with negative Count rendered negative number")
	}
	if btn, ok := tt.AccessByRole(ui.RoleButton, "Archived"); !ok || btn.Value != "" {
		t.Fatalf("negative Count access value = %q (ok=%v), want empty", btn.Value, ok)
	}

	count = 12
	showCount = false
	tt.Frame()
	if !tt.HasText("12") {
		t.Fatal("ActionRow with Count=12 did not render 12")
	}
	if btn, ok := tt.AccessByRole(ui.RoleButton, "Archived"); !ok || btn.Value != "12" {
		t.Fatalf("Count=12 access value = %q (ok=%v), want 12", btn.Value, ok)
	}

	tooltip = "View archived items"
	tt.Frame()
	if btn, ok := tt.AccessByRole(ui.RoleButton, "Archived"); !ok || btn.Value != "12" || btn.Description != "View archived items" {
		t.Fatalf("Tooltip + Count=12 access = (value=%q, desc=%q, ok=%v), want (12, View archived items, true)", btn.Value, btn.Description, ok)
	}

	customValue = "12 archived sessions"
	tt.Frame()
	if btn, ok := tt.AccessByRole(ui.RoleButton, "Archived"); !ok || btn.Value != "12 archived sessions" {
		t.Fatalf("caller Value override = %q (ok=%v), want %q", btn.Value, ok, "12 archived sessions")
	}
	customValue = ""
	tooltip = ""

	useTrailing = true
	tt.Frame()
	if !tt.HasText("Custom") || tt.HasText("12") {
		t.Fatal("ActionRow explicit Trailing did not take precedence over Count")
	}
	if btn, ok := tt.AccessByRole(ui.RoleButton, "Archived"); !ok || btn.Value != "" {
		t.Fatalf("explicit Trailing access value = %q (ok=%v), want empty", btn.Value, ok)
	}
}

func TestNavRailAnonymousFallbackKeyDisjointFromRealIDs(t *testing.T) {
	activeID := "item-idx-0"
	clicks := map[string]int{}

	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		c.Key("nav-rail-keys")
		sidebar.NavRail(c, []sidebar.NavRailItem{
			{ID: "", Label: "Anonymous Zero", Icon: icons.Home(), OnClick: func() { clicks["empty"]++ }},
			{ID: "item-idx-0", Label: "Real ItemIdx0", Icon: icons.ListChecks(), OnClick: func() { activeID = "item-idx-0"; clicks["item-idx-0"]++ }},
			{ID: "idx-0", Label: "Real Idx0", Icon: icons.Clock(), OnClick: func() { activeID = "idx-0"; clicks["idx-0"]++ }},
			{ID: "anon-0", Label: "Real Anon0", Icon: icons.Settings(), OnClick: func() { activeID = "anon-0"; clicks["anon-0"]++ }},
		}, sidebar.NavRailOptions{
			Label:        "Disjoint Rail",
			ActiveID:     activeID,
			ReduceMotion: true,
		})
	}, 120, 320, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()

	anonBtn, ok := tt.AccessByRole(ui.RoleButton, "Anonymous Zero")
	if !ok || anonBtn.Checked {
		t.Fatalf("Anonymous Zero button: ok=%v checked=%v, want ok=true checked=false", ok, anonBtn.Checked)
	}
	realBtn, ok := tt.AccessByRole(ui.RoleButton, "Real ItemIdx0")
	if !ok || !realBtn.Checked {
		t.Fatalf("Real ItemIdx0 button: ok=%v checked=%v, want ok=true checked=true", ok, realBtn.Checked)
	}

	if err := tt.Click("Anonymous Zero"); err != nil {
		t.Fatalf("click Anonymous Zero: %v", err)
	}
	if err := tt.Click("Real Idx0"); err != nil {
		t.Fatalf("click Real Idx0: %v", err)
	}
	if err := tt.Click("Real Anon0"); err != nil {
		t.Fatalf("click Real Anon0: %v", err)
	}
	if clicks["empty"] != 1 || clicks["idx-0"] != 1 || clicks["anon-0"] != 1 || activeID != "anon-0" {
		t.Fatalf("unexpected click counts=%v activeID=%q", clicks, activeID)
	}
	anonRealBtn, ok := tt.AccessByRole(ui.RoleButton, "Real Anon0")
	if !ok || !anonRealBtn.Checked {
		t.Fatalf("Real Anon0 expected Checked=true after click, got ok=%v node=%+v", ok, anonRealBtn)
	}
}

func TestNavRailLegacyFooterKeepsFixedFooterHeight(t *testing.T) {
	var railBounds, footerChildBounds ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		rail := sidebar.NavRail(c, nil, sidebar.NavRailOptions{
			Width:        48,
			FooterHeight: 36,
			ReduceMotion: true,
			Footer: func(c *ui.Context) {
				b := ui.Box(c).FillWidth().Height(52)
				footerChildBounds = b.LayoutBounds()
			},
		})
		railBounds = rail.LayoutBounds()
	}, 120, 320)
	tt.Frame()
	// Legacy Footer band keeps exact FooterHeight (36 DIP) aligned at rail bottom
	// even when custom Footer content exceeds 36 DIP.
	bandTop := railBounds.Y + railBounds.H - 36
	if footerChildBounds.Y+footerChildBounds.H/2 < bandTop-1 {
		t.Fatalf("legacy Footer band grew beyond fixed FooterHeight=36: rail=%+v child=%+v", railBounds, footerChildBounds)
	}
}
