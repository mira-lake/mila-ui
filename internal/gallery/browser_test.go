package gallery

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func TestBrowserScreenshots(t *testing.T) {
	if os.Getenv("MILA_EVIDENCE") == "" {
		t.Skip("explicit screenshot capture only")
	}
	for _, dark := range []bool{false, true} {
		for _, width := range []int{1440, 1180, 768, 390} {
			s := New()
			s.ComponentsOnly = true
			s.Mode = "catalog"
			s.Dark = dark
			height := 900
			if width == 390 {
				height = 844
			}
			tt := ui.NewTester(s.View, width, height)
			prefix := fmt.Sprintf("browser-dark%v-%d", dark, width)
			shot(t, tt, prefix+"-top")
			x := float32(width) / 2
			tt.Scroll(x, 600, 0, 850)
			tt.Frame()
			shot(t, tt, prefix+"-middle")
			tt.Scroll(x, 600, 0, 1800)
			tt.Frame()
			shot(t, tt, prefix+"-end")
			s.Close()
		}
	}
}

// Static directory excerpts are generated offline from the original consumer.
func TestGenerateBrowserPreviews(t *testing.T) {
	if os.Getenv("MILA_GENERATE_PREVIEWS") != "1" {
		t.Skip("explicit asset generation only")
	}
	for _, dark := range []bool{false, true} {
		mode := "light"
		if dark {
			mode = "dark"
		}
		for page := range pageNames {
			if pageNames[page] == "" || liveBrowserPreview(page) || (os.Getenv("MILA_PREVIEW_PAGE") != "" && os.Getenv("MILA_PREVIEW_PAGE") != fmt.Sprint(page)) {
				continue
			}
			s := New()
			s.Page = page
			s.Dark = dark
			appearance := theme.AppearanceLight
			if dark {
				appearance = theme.AppearanceDark
			}
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: appearance}))
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(s.Appearance.Theme)
				ui.Column(c).Fill().Background(c.Theme().Background).Children(func() { s.componentBody(c, 360, 16, true) })
			}, 360, 600)
			top := float32(600)
			for _, role := range []ui.Role{ui.RoleButton, ui.RoleTextField, ui.RoleCheckBox, ui.RolePopUpButton, ui.RoleTab} {
				if info, ok := tt.AccessByRole(role, ""); ok && info.Bounds.H > 0 && info.Bounds.Y < top {
					top = info.Bounds.Y
				}
			}
			y := max(0, min(424, int(top)-20))
			if top == 600 {
				y = 72
			}
			img := tt.Image().SubImage(image.Rect(0, y, 360, y+176))
			f, err := os.Create(fmt.Sprintf("preview-assets/%s-%02d.png", mode, page))
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(f, img)
			closeErr := f.Close()
			if err != nil {
				t.Fatal(err)
			}
			if closeErr != nil {
				t.Fatal(closeErr)
			}
			s.Close()
		}
	}
}

func TestBrowserTaxonomyAndAssets(t *testing.T) {
	if len(Catalog()) != PageCount() {
		t.Fatal("catalogue/page count mismatch")
	}
	seen := map[int]bool{}
	for _, group := range browserGroups {
		entries := browserMatches("", group)
		for _, e := range entries {
			if seen[e.Index] {
				t.Fatalf("duplicate %d", e.Index)
			}
			seen[e.Index] = true
			if browserUsage()[e.Topic] == "" {
				t.Fatalf("missing usage for %d: %s", e.Index, e.Topic)
			}
			if !liveBrowserPreview(e.Index) {
				for _, mode := range []string{"light", "dark"} {
					if _, err := browserPreviewFiles.ReadFile(fmt.Sprintf("preview-assets/%s-%02d.png", mode, e.Index)); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
	}
	if len(seen) != PageCount() {
		t.Fatalf("unclassified parts: %d", len(seen))
	}
}

func TestBrowserNavigationAndRoundTrip(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.Mode = "catalog"
	s.Query = "按钮"
	s.Category = browserGroups[1]
	catalog := s.BrowserLocation()
	s.browserNavigate(86, "~")
	detail := s.BrowserLocation()
	s.RestoreBrowserLocation(catalog)
	if s.Mode != "catalog" || s.Query != "按钮" || s.Category != browserGroups[1] {
		t.Fatal("catalog round trip")
	}
	s.RestoreBrowserLocation(detail)
	if s.Page != 86 || s.Mode != "" {
		t.Fatal("detail round trip")
	}
	before := s.BrowserLocation()
	s.RestoreBrowserLocation("#components/999")
	if s.BrowserLocation() != before {
		t.Fatal("invalid page changed route")
	}
}

func TestBrowserResizeRetainsCatalogAndDraft(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.Mode = "catalog"
	s.Query = "普通输入框"
	tt := ui.NewTester(s.View, 1440, 900)
	mustClick(t, tt, "项目名称")
	tt.Type("目录里的当前稿")
	for _, width := range []int{1180, 768, 390, 1440} {
		tt.SetSize(width, 844)
		tt.Frame()
	}
	if inputExampleState(&s.InputFamily.Previews, "input-text").Value != "目录里的当前稿" {
		t.Fatal("resize cleared draft")
	}
}

func TestBrowserModuleStageIsolatesOwners(t *testing.T) {
	reduced := ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}}

	// 1. Badges: interacting in module overview updates Modules[0] without touching Forms[0].
	t.Run("badges", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.Badges.Forms[0].LiveCount = 77
		s.RestoreBrowserLocation("#components/module/badge")
		tt := ui.NewTesterWith(s.View, 1280, 960, reduced)
		tt.SetLocale("en")
		tt.Frame()
		btn, ok := tt.AccessByRole(ui.RoleButton, badgeCopy("en", "Increase"))
		if !ok {
			t.Fatal("missing Badge-01 increase button in module view")
		}
		tt.ClickAt(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
		if s.Badges.Modules[0].LiveCount != 13 || s.Badges.Forms[0].LiveCount != 77 {
			t.Fatalf("module badge aliased form: module=%d form=%d", s.Badges.Modules[0].LiveCount, s.Badges.Forms[0].LiveCount)
		}
	})

	// 2. HelpTips: interacting in module overview updates BasicModule without touching disabled BasicForm.
	t.Run("help-tips", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.HelpTips.BasicForm.Disabled = true
		s.HelpTips.ShortcutsForm.Disabled = true
		s.HelpTips.SectionsForm.Disabled = true
		s.RestoreBrowserLocation("#components/module/help-tip")
		tt := ui.NewTesterWith(s.View, 1280, 960, reduced)
		tt.SetLocale("en")
		tt.Frame()
		trigger, ok := tt.AccessByRole(ui.RoleButton, helpTipCopy("en", "QuotaHelpTitle"))
		if !ok || trigger.Disabled {
			t.Fatalf("module HelpTip inherited disabled Form state: ok=%v disabled=%v", ok, trigger.Disabled)
		}
		tt.ClickAt(trigger.Bounds.X+trigger.Bounds.W/2, trigger.Bounds.Y+trigger.Bounds.H/2)
		actionBtn, ok := tt.AccessByRole(ui.RoleButton, helpTipCopy("en", "OpenPolicyAction"))
		if !ok {
			t.Fatal("module HelpTip popover footer action did not open")
		}
		tt.ClickAt(actionBtn.Bounds.X+actionBtn.Bounds.W/2, actionBtn.Bounds.Y+actionBtn.Bounds.H/2)
		if s.HelpTips.BasicModule.Receipt == "" || s.HelpTips.BasicForm.Receipt != "" || !s.HelpTips.BasicForm.Disabled {
			t.Fatalf("module HelpTip aliased Form: moduleReceipt=%q formReceipt=%q formDisabled=%v",
				s.HelpTips.BasicModule.Receipt, s.HelpTips.BasicForm.Receipt, s.HelpTips.BasicForm.Disabled)
		}
	})

	// 3. HoldMenus, IdentityMenus, and DescriptiveMenus isolate Module/Modules from Form/Forms.
	t.Run("menus", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.HoldMenus.Form.Disabled = true
		s.IdentityMenus.Forms[0].Disabled = true
		s.IdentityMenus.Forms[1].AccountID = "lin"
		s.DescriptiveMenus.Form.Last = "goal"
		s.RestoreBrowserLocation("#components/module/menu")
		tt := ui.NewTesterWith(s.View, 1280, 960, reduced)
		tt.SetLocale("en")
		tt.Frame()

		jump := func(entryID string) {
			s.activeContentsState().Pending = entryID
			tt.Frame()
			s.activeContentsState().Pending = ""
			tt.Frame()
		}

		// HoldMenu: render module stage and select second session row without touching Form.
		holdTT := ui.NewTesterWith(func(c *ui.Context) {
			c.SetTheme(s.Appearance.Theme)
			s.Mode = "module"
			s.withModuleStage(202, func() {
				s.renderDocumentDetail(c, s.holdMenuSections(), 720)
			})
		}, 800, 600, reduced)
		holdTT.SetLocale("en")
		holdTT.Frame()
		releaseName := contextSessionName("en", "release")
		row, ok := holdTT.AccessByRole(ui.RoleListItem, releaseName)
		if !ok {
			t.Fatalf("missing HoldMenu row %q in module stage", releaseName)
		}
		holdTT.ClickAt(row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2)
		if s.HoldMenus.Module.Current != "release" || s.HoldMenus.Form.Current != "design" || !s.HoldMenus.Form.Disabled {
			t.Fatalf("module HoldMenu aliased Form: module=%+v form=%+v", s.HoldMenus.Module, s.HoldMenus.Form)
		}

		// IdentityMenu (account switcher): switch account in module stage.
		jump(identityMenuIDs[1])
		acctBtn, ok := tt.AccessByRole(ui.RoleMenuButton, identityMenuCopy("en", "AccountActions"))
		if !ok || acctBtn.Disabled {
			t.Fatalf("missing IdentityMenu trigger in module view: ok=%v disabled=%v", ok, acctBtn.Disabled)
		}
		tt.ClickAt(acctBtn.Bounds.X+acctBtn.Bounds.W/2, acctBtn.Bounds.Y+acctBtn.Bounds.H/2)
		sam, ok := tt.AccessByRole(ui.RoleMenuItemRadio, "Sam Rivera")
		if !ok {
			t.Fatal("missing Sam Rivera option in module IdentityMenu")
		}
		tt.ClickAt(sam.Bounds.X+sam.Bounds.W/2, sam.Bounds.Y+sam.Bounds.H/2)
		if s.IdentityMenus.Modules[1].AccountID != "sam" || s.IdentityMenus.Forms[1].AccountID != "lin" {
			t.Fatalf("module IdentityMenu aliased Form: module=%q form=%q",
				s.IdentityMenus.Modules[1].AccountID, s.IdentityMenus.Forms[1].AccountID)
		}

		// DescriptiveMenu: choose an item in module stage.
		jump(descriptiveMenuID)
		descBtn, ok := tt.AccessByRole(ui.RoleMenuButton, descriptiveMenuCopy("en", "Add"))
		if !ok {
			t.Fatal("missing DescriptiveMenu trigger in module view")
		}
		tt.ClickAt(descBtn.Bounds.X+descBtn.Bounds.W/2, descBtn.Bounds.Y+descBtn.Bounds.H/2)
		planItem, ok := tt.AccessByRole(ui.RoleMenuItem, descriptiveMenuCopy("en", "Plan"))
		if !ok {
			t.Fatal("missing Plan item in module DescriptiveMenu")
		}
		tt.ClickAt(planItem.Bounds.X+planItem.Bounds.W/2, planItem.Bounds.Y+planItem.Bounds.H/2)
		if s.DescriptiveMenus.Module.Last != "plan" || s.DescriptiveMenus.Form.Last != "goal" {
			t.Fatalf("module DescriptiveMenu aliased Form: module=%q form=%q",
				s.DescriptiveMenus.Module.Last, s.DescriptiveMenus.Form.Last)
		}
	})
}

func TestBrowserLeaveCurrentViewClearsOriginalSizeAndImageViewers(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true

	arm := func() {
		s.Browser.OriginalSizeOpen = true
		s.Browser.RestoreOriginalSizeFocus = true
		s.ImageViewers.Forms[0].Viewer.Open(imageviewer.Item{Origin: imageviewer.Origin{Source: "sample"}})
	}
	assertCleared := func(name string) {
		t.Helper()
		if s.Browser.OriginalSizeOpen || s.Browser.RestoreOriginalSizeFocus {
			t.Fatalf("%s left original-size flags set: open=%v restore=%v",
				name, s.Browser.OriginalSizeOpen, s.Browser.RestoreOriginalSizeFocus)
		}
		if s.ImageViewers.Forms[0].Viewer.IsOpen() {
			t.Fatalf("%s left image viewer open", name)
		}
	}

	arm()
	s.browserNavigate(86, "~")
	assertCleared("browserNavigate")

	arm()
	s.browserNavigateModule(browserModuleKey("操作与导航", "按钮"))
	assertCleared("browserNavigateModule")

	arm()
	s.RestoreBrowserLocation("#components")
	assertCleared("RestoreBrowserLocation")

	// Search bar OnChange transition path.
	s.RestoreBrowserLocation("#components/Button-01")
	tt := ui.NewTesterWith(s.View, 1280, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	arm()
	searchField, ok := tt.AccessByRole(ui.RoleTextField, galleryText("en", "shellSearchLabel"))
	if !ok {
		t.Fatal("missing top-bar search input")
	}
	tt.ClickAt(searchField.Bounds.X+searchField.Bounds.W/2, searchField.Bounds.Y+searchField.Bounds.H/2)
	tt.Type("badge")
	if s.Mode != "catalog" {
		t.Fatalf("browserSearch change did not switch to catalog mode: %q", s.Mode)
	}
	assertCleared("browserSearch")

	// Command palette OnSearch transition path (Tab submits query to catalog search).
	s.RestoreBrowserLocation("#components/Button-01")
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyK)
	if !s.Browser.Palette.Open {
		t.Fatal("Cmd+K did not open command palette")
	}
	arm()
	tt.Type("zzzunmatched")
	tt.Key(0, ui.KeyTab)
	if s.Mode != "catalog" || s.Query != "zzzunmatched" {
		t.Fatalf("browserPalette OnSearch did not transition to catalog search: mode=%q query=%q", s.Mode, s.Query)
	}
	assertCleared("browserPalette.OnSearch")
}

func TestBrowserStageActiveGuardsHiddenViews(t *testing.T) {
	reduced := ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}}

	// 1. NotificationCenter overlay trigger unmounts when ModuleStageHidden is true.
	t.Run("notification-center hidden module stage", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.Mode = "module"
		hidden := false
		tt := ui.NewTesterWith(func(c *ui.Context) {
			c.SetTheme(s.Appearance.Theme)
			s.Browser.ModuleStageOnly = true
			s.Browser.ModuleStageHidden = hidden
			defer func() {
				s.Browser.ModuleStageOnly = false
				s.Browser.ModuleStageHidden = false
			}()
			s.renderDocumentDetail(c, notificationCenterCatalogEntry().sections(s), 720)
		}, 800, 600, reduced)
		tt.SetLocale("en")
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, ""); !ok {
			t.Fatal("visible notification center module stage did not mount trigger")
		}
		hidden = true
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, ""); ok {
			t.Fatal("hidden notification center module stage kept overlay trigger mounted")
		}
	})

	// 2. Running Timer advances builds while visible and stops rebuilding when window or preview is hidden.
	t.Run("timer stageActive and previewStageActive", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Timer-06")
		builds := 0
		tt := ui.NewTesterWith(func(c *ui.Context) {
			builds++
			s.View(c)
		}, 1280, 900, reduced)
		tt.SetLocale("en")
		tt.Frame()
		startBtn, ok := tt.AccessByRole(ui.RoleButton, "Start timer")
		if !ok {
			t.Fatal("missing Start timer button on Timer-06")
		}
		tt.ClickAt(startBtn.Bounds.X+startBtn.Bounds.W/2, startBtn.Bounds.Y+startBtn.Bounds.H/2)
		tt.Frame()
		if s.Timers.Forms[5].Phase != timer.Running {
			t.Fatalf("Timer-06 did not enter Running phase: %v", s.Timers.Forms[5].Phase)
		}
		beforeVisible := builds
		tt.Advance(2200 * time.Millisecond)
		if builds <= beforeVisible {
			t.Fatalf("visible running Timer-06 did not advance builds: %d -> %d", beforeVisible, builds)
		}

		tt.SetWindowHidden(true)
		tt.Frame()
		beforeHidden := builds
		tt.Advance(3 * time.Second)
		if builds != beforeHidden {
			t.Fatalf("hidden window kept rebuilding Timer-06: %d -> %d", beforeHidden, builds)
		}
		tt.SetWindowHidden(false)

		// Catalog preview builds only when CatalogPreviewHidden is false.
		s.Mode = "catalog"
		previewHidden := true
		prevBuilds := 0
		var previewStarted bool
		prevTT := ui.NewTesterWith(func(c *ui.Context) {
			prevBuilds++
			c.SetTheme(s.Appearance.Theme)
			if !previewStarted {
				previewStarted = true
				s.Timers.Previews[5].Total = time.Minute
				s.Timers.Previews[5].Started = c.Now()
				s.Timers.Previews[5].Phase = timer.Running
			}
			s.Browser.CatalogPreviewHidden = previewHidden
			defer func() { s.Browser.CatalogPreviewHidden = false }()
			renderTimer(c, 5, &s.Timers.Previews[5], true, s.previewStageActive(c))
		}, 400, 240, reduced)
		prevTT.Frame()
		beforePrevHidden := prevBuilds
		prevTT.Advance(3 * time.Second)
		if prevBuilds != beforePrevHidden {
			t.Fatalf("hidden catalog timer preview kept rebuilding: %d -> %d", beforePrevHidden, prevBuilds)
		}
		previewHidden = false
		prevTT.Frame()
		beforePrevVisible := prevBuilds
		prevTT.Advance(2200 * time.Millisecond)
		if prevBuilds <= beforePrevVisible {
			t.Fatalf("visible catalog timer preview did not rebuild: %d -> %d", beforePrevVisible, prevBuilds)
		}
	})
}

func TestBrowserModuleIconLookupAndCatalogRowHeightsReuse(t *testing.T) {
	if browserModuleIcon("nonexistent-module-name") != nil {
		t.Fatal("unknown module returned non-nil icon")
	}
	for _, entry := range Catalog() {
		if entry.NavigationModule != "" && browserModuleIcon(entry.NavigationModule) == nil {
			t.Fatalf("missing module icon for %q (entry %s)", entry.NavigationModule, entry.ID)
		}
	}

	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.Mode = "catalog"
	tt := ui.NewTester(s.View, 1440, 900)
	if s.Browser.CatalogRowHeights == nil {
		t.Fatal("CatalogRowHeights was not initialized")
	}
	beforePtr := reflect.ValueOf(s.Browser.CatalogRowHeights).Pointer()
	sentinel := catalogRowKey{subKey: "sentinel", row: 999}
	s.Browser.CatalogRowHeights[sentinel] = 42

	// Changing width triggers layoutChanged, which clears CatalogRowHeights in place without reallocating.
	tt.SetSize(960, 900)
	tt.Frame()
	if _, exists := s.Browser.CatalogRowHeights[sentinel]; exists {
		t.Fatal("layoutChanged did not clear stale row height measurements")
	}
	if afterPtr := reflect.ValueOf(s.Browser.CatalogRowHeights).Pointer(); afterPtr != beforePtr {
		t.Fatalf("layoutChanged replaced CatalogRowHeights map (%#x -> %#x) instead of clearing in place", beforePtr, afterPtr)
	}
}

func TestBrowserSearchSubmitDismissesHelpTooltip(t *testing.T) {
	for _, locale := range []string{"zh-Hans", "en"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components")
			tt := ui.NewTesterWith(s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(locale)
			tt.Frame()

			searchLabel := galleryText(locale, "shellSearchLabel")
			helpText := galleryText(locale, "shellSearchHelp")

			// Focus search box via click, type a component code, and press Enter.
			mustClick(t, tt, searchLabel)
			tt.Type("Badge-05")
			tt.Key(0, ui.KeyEnter)
			tt.Advance(time.Second)

			if s.Mode != "" || s.BrowserLocation() != "#components/Badge-05?q=Badge-05" {
				t.Fatalf("Enter did not navigate to Badge-05: mode=%q loc=%q", s.Mode, s.BrowserLocation())
			}
			if tt.HasText(helpText) {
				t.Fatalf("search help tooltip %q stayed visible after Enter navigation", helpText)
			}
			if _, ok := tt.AccessByRole(ui.RoleTooltip, helpText); ok {
				t.Fatalf("search help tooltip role remained mounted after Enter navigation")
			}
			if field, ok := tt.AccessByRole(ui.RoleTextField, searchLabel); ok && field.Focused {
				t.Fatalf("search field retained focus after Enter navigation")
			}

			// Verify back button is visible and clickable without tooltip obstruction.
			if _, ok := tt.AccessByRole(ui.RoleButton, galleryText(locale, "shellBack")); !ok {
				t.Fatalf("missing back button after Enter navigation")
			}
		})
	}
}
