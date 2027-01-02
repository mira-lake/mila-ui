package sidebar_test

import (
	"image"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func hasVisibleGlyph(img *image.RGBA, bounds ui.Rect, bg color.RGBA) bool {
	x0, y0 := int(bounds.X)+4, int(bounds.Y)+4
	x1, y1 := int(bounds.X+bounds.W)-4, int(bounds.Y+bounds.H)-4
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if !testkit.RGBANear(img.RGBAAt(x, y), bg, 16) {
				return true
			}
		}
	}
	return false
}

func TestWorkspaceSectionBarHeaderHoverDecouplingAndCompactActions(t *testing.T) {
	modes := []struct {
		name string
		opts theme.AppearanceOptions
	}{
		{"light", theme.AppearanceOptions{Mode: theme.AppearanceLight}},
		{"dark", theme.AppearanceOptions{Mode: theme.AppearanceDark}},
		{"black", theme.AppearanceOptions{Mode: theme.AppearanceBlack}},
		{"black-hc", theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true}},
	}

	for _, mc := range modes {
		t.Run(mc.name, func(t *testing.T) {
			app := theme.NewAppearance(mc.opts)
			tok := app.Tokens()
			projects := sampleFilterProjects()
			var st sidebar.WorkspaceFilterState
			var prefs sidebar.WorkspacePrefs
			manageClicks, newProjClicks, newSessClicks := 0, 0, 0

			h := testkit.New(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(s.Width(300), s.Height(200), s.Background(tok.Surface.Canvas)).Children(func() {
					sidebar.WorkspaceSectionBar(&st, projects, sidebar.WorkspaceSectionBarOptions{
						Prefs:           &prefs,
						Collapsible:     true,
						DisplayControls: sidebar.WorkspaceDisplayControls{Worktrees: true},
						ManageLabel:     prop.Str("Manage"),
						OnManage:        func() { manageClicks++ },
						OnNewProject:    func() { newProjClicks++ },
						OnNewSession:    func() { newSessClicks++ },
					})
				})
			}, testkit.WithoutTheme(), testkit.WithSize(340, 240), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()
			h.Frame()

			headBtn, ok := h.AccessByRole(ui.RoleButton, "Projects")
			if !ok {
				t.Fatal("missing collapsible Projects header button")
			}
			if headBtn.Bounds.H != 30 {
				t.Fatalf("header height = %.1f, want 30", headBtn.Bounds.H)
			}

			// Verify every inline header action shares button.Compact (24 DIP)
			// height and sits strictly inside the 30 DIP row with symmetric 3 DIP
			// vertical and trailing clearance.
			wantSize := button.Compact.Height()
			type actionSpec struct {
				role  ui.AccessRole
				label string
			}
			actions := []actionSpec{
				{ui.RoleButton, "Manage"},
				{ui.RoleButton, "Quick search"},
				{ui.RoleMenuButton, "View and filter"},
				{ui.RoleButton, "New project"},
				{ui.RoleButton, "New session"},
			}
			actionBounds := make(map[string]ui.Rect, len(actions))
			headRight := headBtn.Bounds.X + headBtn.Bounds.W
			for _, a := range actions {
				node, found := h.AccessByRole(a.role, a.label)
				if !found {
					t.Fatalf("missing header action %q", a.label)
				}
				b := node.Bounds
				actionBounds[a.label] = b
				if b.W != wantSize || b.H != wantSize {
					t.Fatalf("%s size = %.1fx%.1f, want %.1fx%.1f", a.label, b.W, b.H, wantSize, wantSize)
				}
				topGap := b.Y - headBtn.Bounds.Y
				botGap := (headBtn.Bounds.Y + headBtn.Bounds.H) - (b.Y + b.H)
				if topGap < 3 || botGap < 3 {
					t.Fatalf("%s vertical clearance = (top=%.1f, bottom=%.1f), want >= 3 DIP inside 30 DIP row", a.label, topGap, botGap)
				}
				if b.X+b.W > headRight-3 {
					t.Fatalf("%s right edge %.1f exceeds header trailing bound %.1f", a.label, b.X+b.W, headRight-3)
				}
			}
			lastB := actionBounds["New session"]
			if endGap := headRight - (lastB.X + lastB.W); endGap != 3 {
				t.Fatalf("New session trailing clearance = %.1f DIP, want exact 3 DIP", endGap)
			}

			manageB := actionBounds["Manage"]
			searchB := actionBounds["Quick search"]
			blankPt := ui.Point{
				X: (manageB.X + manageB.W + searchB.X) / 2,
				Y: headBtn.Bounds.Y + headBtn.Bounds.H/2,
			}
			outsidePt := ui.Point{X: 330, Y: 230}
			wantCanvas := testkit.ColorFromStyle(tok.Surface.Canvas)
			wantGhostHover := testkit.ColorFromStyle(tok.Action.GhostHover)

			// 1. At rest: blank area is pure Canvas and Manage icon is hidden (opacity 0).
			h.MoveTo(outsidePt)
			h.Frame()
			h.Frame()
			restImg := h.Image()
			canvasPx := restImg.RGBAAt(int(blankPt.X), int(blankPt.Y))
			if !testkit.RGBANear(canvasPx, wantCanvas, 2) {
				t.Fatalf("rest blank pixel = %v, want canvas %v", canvasPx, wantCanvas)
			}
			if hasVisibleGlyph(restImg, manageB, canvasPx) {
				t.Fatal("Manage glyph visible at rest before hover or focus")
			}

			// 2. Hovering blank header area highlights the outer collapse strip once
			//    and reveals the Manage action; High Contrast also strokes GhostBorderHover.
			h.MoveTo(blankPt)
			h.Frame()
			h.Frame()
			headHoverImg := h.Image()
			headHoverPx := headHoverImg.RGBAAt(int(blankPt.X), int(blankPt.Y))
			if !testkit.RGBANear(headHoverPx, wantGhostHover, 4) {
				t.Fatalf("head hover blank pixel = %v, want single-layer GhostHover %v", headHoverPx, wantGhostHover)
			}
			if mc.opts.HighContrast {
				wantBorder := testkit.ColorFromStyle(tok.Action.GhostBorderHover)
				topMidPx := headHoverImg.RGBAAt(int(headBtn.Bounds.X+headBtn.Bounds.W/2), int(headBtn.Bounds.Y))
				if !testkit.RGBANear(topMidPx, wantBorder, 4) {
					t.Fatalf("high-contrast head hover top-edge pixel = %v, want GhostBorderHover %v", topMidPx, wantBorder)
				}
			}
			if !hasVisibleGlyph(headHoverImg, manageB, headHoverPx) {
				t.Fatal("hovering head blank area did not reveal Manage icon")
			}

			// 3. Hovering each child button keeps Manage visible while clearing
			//    the outer head hover fill/border so only the child button highlights.
			for _, a := range actions {
				b := actionBounds[a.label]
				h.MoveTo(b.Center())
				h.Frame()
				h.Frame()
				img := h.Image()

				// Blank strip on head must return to Canvas (no outer highlight or double box).
				stripPx := img.RGBAAt(int(blankPt.X), int(blankPt.Y))
				if !testkit.RGBANear(stripPx, wantCanvas, 2) {
					t.Fatalf("hovering %q left outer header strip painted %v, want canvas %v", a.label, stripPx, wantCanvas)
				}
				// Top outer edge of the 30 DIP row above the button must also stay Canvas
				// (no outer OLED border or overflowing button fill).
				topEdgePx := img.RGBAAt(int(b.X+b.W/2), int(headBtn.Bounds.Y))
				if !testkit.RGBANear(topEdgePx, wantCanvas, 2) {
					t.Fatalf("hovering %q painted outer row top edge %v, want canvas %v", a.label, topEdgePx, wantCanvas)
				}
				// Inside the hovered child button corner, its own GhostHover surface appears.
				btnFillPx := img.RGBAAt(int(b.X)+2, int(b.Y)+2)
				if !testkit.RGBANear(btnFillPx, wantGhostHover, 6) {
					t.Fatalf("hovering %q did not paint button hover fill (got %v, want %v)", a.label, btnFillPx, wantGhostHover)
				}
				// Manage must stay visible (not flicker away) whenever hovering any header child.
				manageBg := canvasPx
				if a.label == "Manage" {
					manageBg = btnFillPx
				}
				if !hasVisibleGlyph(img, manageB, manageBg) {
					t.Fatalf("Manage icon disappeared while hovering %q", a.label)
				}
			}

			// 4. Verify gap between right-side buttons passes through to head for collapse/expand.
			filterB := actionBounds["View and filter"]
			gapPt := ui.Point{
				X: (searchB.X + searchB.W + filterB.X) / 2,
				Y: headBtn.Bounds.Y + headBtn.Bounds.H/2,
			}
			h.ClickAt(gapPt)
			h.Frame()
			if !prefs.SectionCollapsed {
				t.Fatal("clicking gap between header buttons did not pass through to collapse header")
			}
			h.ClickAt(blankPt)
			h.Frame()
			if prefs.SectionCollapsed {
				t.Fatal("clicking blank area did not expand collapsed header")
			}

			// 5. Verify child actions do not collapse the section.
			h.ClickAt(manageB.Center())
			h.ClickAt(actionBounds["New project"].Center())
			h.ClickAt(actionBounds["New session"].Center())
			h.Frame()
			if manageClicks != 1 || newProjClicks != 1 || newSessClicks != 1 || prefs.SectionCollapsed {
				t.Fatalf("actions=(manage=%d newProj=%d newSess=%d collapsed=%v), want (1,1,1,false)",
					manageClicks, newProjClicks, newSessClicks, prefs.SectionCollapsed)
			}
		})
	}
}

func TestWorkspaceSectionBarInteractionsAndTabOrder(t *testing.T) {
	projects := sampleFilterProjects()
	var st sidebar.WorkspaceFilterState
	var prefs sidebar.WorkspacePrefs
	manageClicks := 0
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tok := app.Tokens()

	h := testkit.New(t, func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(s.Width(300), s.Height(360), s.Background(tok.Surface.Canvas)).Children(func() {
			sidebar.WorkspaceSectionBar(&st, projects, sidebar.WorkspaceSectionBarOptions{
				Prefs:           &prefs,
				Collapsible:     true,
				DisplayControls: sidebar.WorkspaceDisplayControls{Worktrees: true},
				ManageLabel:     prop.Str("Manage"),
				OnManage:        func() { manageClicks++ },
			})
		})
	}, testkit.WithoutTheme(), testkit.WithSize(360, 400), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.Frame()

	manageBtn, ok := h.AccessByRole(ui.RoleButton, "Manage")
	if !ok {
		t.Fatal("missing Manage button")
	}
	canvasRGBA := testkit.ColorFromStyle(tok.Surface.Canvas)

	// Park pointer outside the row and verify Tab / Shift+Tab between head and Manage
	// keeps the Manage icon visibly rendered for keyboard users.
	h.MoveTo(ui.Point{X: 350, Y: 390})
	h.Frame()
	if hasVisibleGlyph(h.Image(), manageBtn.Bounds, canvasRGBA) {
		t.Fatal("Manage glyph visible before keyboard focus")
	}
	h.Key(0, ui.KeyTab)
	h.Frame()
	if !h.Focused("Projects") {
		t.Fatal("first Tab did not focus collapsible Projects header")
	}
	if !hasVisibleGlyph(h.Image(), manageBtn.Bounds, canvasRGBA) {
		t.Fatal("Manage glyph not visible when collapsible Projects header has keyboard focus")
	}
	h.Key(0, ui.KeyTab)
	h.Frame()
	if !h.Focused("Manage") {
		t.Fatal("Tab from Projects header did not focus Manage")
	}
	if !hasVisibleGlyph(h.Image(), manageBtn.Bounds, canvasRGBA) {
		t.Fatal("Manage glyph not visible when Manage has keyboard focus")
	}
	h.Key(0, ui.KeyEnter)
	h.Frame()
	if manageClicks != 1 {
		t.Fatalf("Enter on Manage clicks = %d, want 1", manageClicks)
	}
	h.Key(ui.Shift, ui.KeyTab)
	h.Frame()
	if !h.Focused("Projects") {
		t.Fatal("Shift+Tab from Manage did not return focus to Projects header")
	}

	// Quick search expand focuses the text field; Escape restores focus to the trigger button.
	searchBtn, ok := h.AccessByRole(ui.RoleButton, "Quick search")
	if !ok {
		t.Fatal("missing Quick search button")
	}
	h.ClickAt(searchBtn.Bounds.Center())
	h.Frame()
	searchField, fieldOK := h.AccessByRole(ui.RoleTextField, "Quick search")
	if !st.SearchOpen || !fieldOK || !searchField.Focused {
		t.Fatalf("search open=%v fieldPresent=%v fieldFocused=%v, want true/true/true", st.SearchOpen, fieldOK, searchField.Focused)
	}
	h.Key(0, ui.KeyEscape)
	h.Frame()
	h.Frame()
	searchTrigger, triggerOK := h.AccessByRole(ui.RoleButton, "Quick search")
	if st.SearchOpen || !triggerOK || !searchTrigger.Focused {
		t.Fatalf("after Escape search open=%v triggerPresent=%v triggerFocused=%v, want false/true/true", st.SearchOpen, triggerOK, searchTrigger.Focused)
	}

	// View and filter menu opens, toggles filter (marking button Selected), and closes cleanly.
	menuBtn, ok := h.AccessByRole(ui.RoleMenuButton, "View and filter")
	if !ok {
		t.Fatal("missing View and filter button")
	}
	h.ClickAt(menuBtn.Bounds.Center())
	h.Frame()
	h.Frame()
	if !st.ViewMenuOpen {
		t.Fatal("clicking View and filter did not open view menu")
	}
	hideItem, ok := h.AccessByRole(ui.RoleMenuItemCheckBox, "Hide hibernated")
	if !ok {
		t.Fatal("missing Hide hibernated item in view menu")
	}
	h.ClickAt(hideItem.Bounds.Center())
	h.Frame()
	h.Frame()
	if !prefs.HideHibernated {
		t.Fatal("toggling Hide hibernated did not update prefs")
	}
	h.Key(0, ui.KeyEscape)
	h.Frame()
	h.Frame()
	if st.ViewMenuOpen {
		t.Fatal("Escape did not close view menu")
	}
	menuBtn, ok = h.AccessByRole(ui.RoleMenuButton, "View and filter")
	if !ok || !menuBtn.Checked {
		t.Fatalf("View and filter button did not retain checked/selected state with active filter: ok=%v checked=%v", ok, menuBtn.Checked)
	}
}
