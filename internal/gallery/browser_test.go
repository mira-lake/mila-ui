package gallery

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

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
		for _, entry := range Catalog() {
			if liveBrowserPreview(entry.Code) || (os.Getenv("MILA_PREVIEW_CODE") != "" && os.Getenv("MILA_PREVIEW_CODE") != entry.Code) {
				continue
			}
			s := New()
			s.Code = entry.Code
			s.Dark = dark
			appearance := theme.AppearanceLight
			if dark {
				appearance = theme.AppearanceDark
			}
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: appearance}))
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				c.SetTheme(s.Appearance.Theme)
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Background)).Children(func() { s.componentBody(360, 16, true) })
			}, 360, 600)
			top := float32(600)
			for _, role := range []ui.AccessRole{ui.RoleButton, ui.RoleTextField, ui.RoleCheckBox, ui.RolePopUpButton, ui.RoleTab} {
				if info, ok := tt.AccessByRole(role, ""); ok && info.Bounds.H > 0 && info.Bounds.Y < top {
					top = info.Bounds.Y
				}
			}
			y := max(0, min(424, int(top)-20))
			if top == 600 {
				y = 72
			}
			img := tt.Image().SubImage(image.Rect(0, y, 360, y+176))
			f, err := os.Create(fmt.Sprintf("preview-assets/%s-%s.png", mode, entry.Code))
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
	seen := map[string]bool{}
	for _, group := range browserGroups {
		entries := browserMatches("", group)
		for _, e := range entries {
			if seen[e.Code] {
				t.Fatalf("duplicate %s", e.Code)
			}
			seen[e.Code] = true
			if browserUsage()[e.Topic] == "" {
				t.Fatalf("missing usage for %s: %s", e.Code, e.Topic)
			}
			if !liveBrowserPreview(e.Code) {
				for _, mode := range []string{"light", "dark"} {
					if _, err := browserPreviewFiles.ReadFile(fmt.Sprintf("preview-assets/%s-%s.png", mode, e.Code)); err != nil {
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
	s.browserNavigate("Button-01", "~")
	detail := s.BrowserLocation()
	s.RestoreBrowserLocation(catalog)
	if s.Mode != "catalog" || s.Query != "按钮" || s.Category != browserGroups[1] {
		t.Fatal("catalog round trip")
	}
	s.RestoreBrowserLocation(detail)
	if s.Code != "Button-01" || s.Mode != "" {
		t.Fatal("detail round trip")
	}
	before := s.BrowserLocation()
	s.RestoreBrowserLocation("#components/999")
	if s.BrowserLocation() != before {
		t.Fatal("invalid page changed route")
	}
}

func TestBrowserDetailBeforeFirstWindowSize(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/MarkdownReader-13")
	// A web deep link can mount before the window reports its size.
	tt := newGalleryTester(t, s.View, 0, 0)
	tt.Resize(1440, 900)
	for _, text := range []string{"README.md", "上下文压缩指南"} {
		if r, ok := tt.Find(text); !ok || r.Empty() {
			t.Errorf("%q missing after the first resize: %+v", text, r)
		}
	}
}

func TestBrowserResizeRetainsCatalogAndDraft(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.Mode = "catalog"
	s.Query = "普通输入框"
	tt := newGalleryTester(t, s.View, 1440, 900)
	mustClick(t, tt, "项目名称")
	tt.Type("目录里的当前稿")
	for _, width := range []int{1180, 768, 390, 1440} {
		tt.Resize(float32(width), 844)
		tt.Frame()
	}
	if inputExampleState(&s.InputFamily.Previews, "input-text").Value.Peek() != "目录里的当前稿" {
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
		s.Badges.ensure().Forms[0].LiveCount.Set(77)
		s.RestoreBrowserLocation("#components/module/badge")
		tt := newGalleryTester(t, s.View, 1280, 960, reduced)
		tt.SetLocale("en")
		tt.Frame()
		btn, ok := tt.AccessByRole(ui.RoleButton, badgeCopy("en", "Increase"))
		if !ok {
			t.Fatal("missing Badge-01 increase button in module view")
		}
		tt.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
		if s.Badges.Modules[0].LiveCount.Peek() != 13 || s.Badges.Forms[0].LiveCount.Peek() != 77 {
			t.Fatalf("module badge aliased form: module=%d form=%d", s.Badges.Modules[0].LiveCount.Peek(), s.Badges.Forms[0].LiveCount.Peek())
		}
	})

	// 2. HelpTips: interacting in module overview updates BasicModule without touching disabled BasicForm.
	t.Run("help-tips", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.HelpTips.BasicForm.seed()
		s.HelpTips.ShortcutsForm.seed()
		s.HelpTips.SectionsForm.seed()
		s.HelpTips.BasicForm.Disabled.Set(true)
		s.HelpTips.ShortcutsForm.Disabled.Set(true)
		s.HelpTips.SectionsForm.Disabled.Set(true)
		s.RestoreBrowserLocation("#components/module/help-tip")
		tt := newGalleryTester(t, s.View, 1280, 960, reduced)
		tt.SetLocale("en")
		tt.Frame()
		trigger, ok := tt.AccessByRole(ui.RoleButton, helpTipCopy("en", "QuotaHelpTitle"))
		if !ok || trigger.Disabled {
			t.Fatalf("module HelpTip inherited disabled Form state: ok=%v disabled=%v", ok, trigger.Disabled)
		}
		tt.ClickAt(ui.Point{X: trigger.Bounds.X + trigger.Bounds.W/2, Y: trigger.Bounds.Y + trigger.Bounds.H/2})
		actionBtn, ok := tt.AccessByRole(ui.RoleButton, helpTipCopy("en", "OpenPolicyAction"))
		if !ok {
			t.Fatal("module HelpTip popover footer action did not open")
		}
		tt.ClickAt(ui.Point{X: actionBtn.Bounds.X + actionBtn.Bounds.W/2, Y: actionBtn.Bounds.Y + actionBtn.Bounds.H/2})
		if s.HelpTips.BasicModule.Receipt.Peek() == "" || s.HelpTips.BasicForm.Receipt.Peek() != "" || !s.HelpTips.BasicForm.Disabled.Peek() {
			t.Fatalf("module HelpTip aliased Form: moduleReceipt=%q formReceipt=%q formDisabled=%v",
				s.HelpTips.BasicModule.Receipt.Peek(), s.HelpTips.BasicForm.Receipt.Peek(), s.HelpTips.BasicForm.Disabled.Peek())
		}
	})

	// 3. HoldMenus, IdentityMenus, and DescriptiveMenus isolate Module/Modules from Form/Forms.
	t.Run("menus", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.HoldMenus.ensure().Form.Disabled.Set(true)
		s.IdentityMenus.Forms[0].init()
		s.IdentityMenus.Forms[1].init()
		s.DescriptiveMenus.Form.init()
		s.IdentityMenus.Forms[0].Disabled.Set(true)
		s.IdentityMenus.Forms[1].AccountID.Set("lin")
		s.DescriptiveMenus.Form.Last.Set("goal")
		s.RestoreBrowserLocation("#components/module/menu")
		tt := newGalleryTester(t, s.View, 1280, 960, reduced)
		tt.SetLocale("en")
		tt.Frame()

		jump := func(entryID string) {
			s.activeContentsState().jump(entryID)
			tt.Frame()
			tt.Frame()
		}

		// HoldMenu: render module stage and select second session row without touching Form.
		holdTT := newGalleryTester(t, func() {
			c := ui.Current()
			c.SetTheme(s.Appearance.Theme)
			s.Mode = "module"
			s.withModuleStage("ActionMenu-02", func() {
				s.renderDocumentDetail(s.holdMenuSections(), 720)
			})
		}, 800, 600, reduced)
		holdTT.SetLocale("en")
		holdTT.Frame()
		releaseName := contextSessionName("en", "release")
		row, ok := holdTT.AccessByRole(ui.RoleListItem, releaseName)
		if !ok {
			t.Fatalf("missing HoldMenu row %q in module stage", releaseName)
		}
		holdTT.ClickAt(ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2})
		if s.HoldMenus.Module.Current.Peek() != "release" || s.HoldMenus.Form.Current.Peek() != "design" || !s.HoldMenus.Form.Disabled.Peek() {
			t.Fatalf("module HoldMenu aliased Form: module=%+v form=%+v", s.HoldMenus.Module, s.HoldMenus.Form)
		}

		// IdentityMenu (account switcher): switch account in module stage.
		jump("Menu-10")
		acctBtn, ok := tt.AccessByRole(ui.RoleMenuButton, identityMenuCopy("en", "AccountActions"))
		if !ok || acctBtn.Disabled {
			t.Fatalf("missing IdentityMenu trigger in module view: ok=%v disabled=%v", ok, acctBtn.Disabled)
		}
		tt.ClickAt(ui.Point{X: acctBtn.Bounds.X + acctBtn.Bounds.W/2, Y: acctBtn.Bounds.Y + acctBtn.Bounds.H/2})
		sam, ok := tt.AccessByRole(ui.RoleMenuItemRadio, "Sam Rivera")
		if !ok {
			t.Fatal("missing Sam Rivera option in module IdentityMenu")
		}
		tt.ClickAt(ui.Point{X: sam.Bounds.X + sam.Bounds.W/2, Y: sam.Bounds.Y + sam.Bounds.H/2})
		if s.IdentityMenus.Modules[1].AccountID.Peek() != "sam" || s.IdentityMenus.Forms[1].AccountID.Peek() != "lin" {
			t.Fatalf("module IdentityMenu aliased Form: module=%q form=%q",
				s.IdentityMenus.Modules[1].AccountID.Peek(), s.IdentityMenus.Forms[1].AccountID.Peek())
		}

		// DescriptiveMenu: choose an item in module stage.
		jump("Menu-11")
		descBtn, ok := tt.AccessByRole(ui.RoleMenuButton, descriptiveMenuCopy("en", "Add"))
		if !ok {
			t.Fatal("missing DescriptiveMenu trigger in module view")
		}
		tt.ClickAt(ui.Point{X: descBtn.Bounds.X + descBtn.Bounds.W/2, Y: descBtn.Bounds.Y + descBtn.Bounds.H/2})
		planItem, ok := tt.AccessByRole(ui.RoleMenuItem, descriptiveMenuCopy("en", "Plan"))
		if !ok {
			t.Fatal("missing Plan item in module DescriptiveMenu")
		}
		tt.ClickAt(ui.Point{X: planItem.Bounds.X + planItem.Bounds.W/2, Y: planItem.Bounds.Y + planItem.Bounds.H/2})
		if s.DescriptiveMenus.Module.Last.Peek() != "plan" || s.DescriptiveMenus.Form.Last.Peek() != "goal" {
			t.Fatalf("module DescriptiveMenu aliased Form: module=%q form=%q",
				s.DescriptiveMenus.Module.Last.Peek(), s.DescriptiveMenus.Form.Last.Peek())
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
	s.browserNavigate("Button-01", "~")
	assertCleared("browserNavigate")

	arm()
	s.browserNavigateModule(browserModuleKey("操作与导航", "按钮"))
	assertCleared("browserNavigateModule")

	arm()
	s.RestoreBrowserLocation("#components")
	assertCleared("RestoreBrowserLocation")

	// Search bar OnChange transition path.
	s.RestoreBrowserLocation("#components/Button-01")
	tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	arm()
	searchField, ok := tt.AccessByRole(ui.RoleTextField, galleryText("en", "shellSearchLabel"))
	if !ok {
		t.Fatal("missing top-bar search input")
	}
	tt.ClickAt(ui.Point{X: searchField.Bounds.X + searchField.Bounds.W/2, Y: searchField.Bounds.Y + searchField.Bounds.H/2})
	tt.Type("badge")
	if s.Mode != "catalog" {
		t.Fatalf("browserSearch change did not switch to catalog mode: %q", s.Mode)
	}
	assertCleared("browserSearch")

	// Command palette OnSearch transition path (Tab submits query to catalog search).
	s.RestoreBrowserLocation("#components/Button-01")
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyK)
	if !s.Browser.Palette.Open.Peek() {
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
		view := ui.NewSignalFunc(&moduleSlot{visible: true, active: true}, func(a, b *moduleSlot) bool { return *a == *b })
		entry := notificationCenterCatalogEntry()
		tt := newGalleryTester(t, func() {
			ui.Current().SetTheme(s.Appearance.Theme)
			s.moduleBody(entry, view, func() {
				s.withModuleStage(entry.Code, func() {
					s.renderDocumentDetail(entry.sections(s), 720)
				})
			})
		}, 800, 600, reduced)
		tt.SetLocale("en")
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, ""); !ok {
			t.Fatal("visible notification center module stage did not mount trigger")
		}
		view.Set(&moduleSlot{visible: true})
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, ""); ok {
			t.Fatal("hidden notification center module stage kept overlay trigger mounted")
		}
	})

	// A running timer updates its reading without rebuilding its owner.
	t.Run("timer stageActive and previewStageActive", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Timer-06")
		var now func() time.Time
		builds := 0
		tt := newGalleryTester(t, func() {
			now = ui.Current().Now
			builds++
			s.View()
		}, 1280, 900, reduced)
		tt.SetLocale("en")
		tt.Frame()
		startBtn, ok := tt.AccessByRole(ui.RoleButton, "Start timer")
		if !ok {
			t.Fatal("missing Start timer button on Timer-06")
		}
		tt.ClickAt(ui.Point{X: startBtn.Bounds.X + startBtn.Bounds.W/2, Y: startBtn.Bounds.Y + startBtn.Bounds.H/2})
		tt.Frame()
		if s.Timers.Forms[5].clock.Peek().Phase != timer.Running {
			t.Fatalf("Timer-06 did not enter Running phase: %v", s.Timers.Forms[5].clock.Peek().Phase)
		}
		beforeVisible := builds
		tt.Advance(2200 * time.Millisecond)
		if builds != beforeVisible || tt.Timers() == 0 {
			t.Fatalf("visible timer lost its wakeup or rebuilt the host: %d -> %d, timers=%d", beforeVisible, builds, tt.Timers())
		}
		assertTimerReadingCurrent(t, tt, 5, &s.Timers.Forms[5], now())

		tt.SetWindowHidden(true)
		tt.Frame()
		beforeHidden := builds
		tt.Advance(3 * time.Second)
		if builds != beforeHidden || tt.Timers() != 0 || tt.FrameRequested() {
			t.Fatalf("hidden timer kept waking the window: %d -> %d, timers=%d", beforeHidden, builds, tt.Timers())
		}
		tt.SetWindowHidden(false)
		tt.Advance(1100 * time.Millisecond)
		assertTimerReadingCurrent(t, tt, 5, &s.Timers.Forms[5], now())
		s.RestoreBrowserLocation("#components?q=Timer-06")
		tt.Frame()

		preview := New()
		defer preview.Close()
		preview.Mode = "catalog"
		hidden := ui.NewSignal(true)
		d := &preview.Timers.Previews[5]
		d.ensure()
		d.Total.Set(time.Minute)
		prevBuilds := 0
		prevTT := newGalleryTester(t, func() {
			prevBuilds++
			now = ui.Current().Now
			ui.Current().SetTheme(preview.Appearance.Theme)
			ui.Column().Hidden(hidden).Children(func() { renderTimer(5, d, true, true) })
		}, 400, 240, reduced)
		d.clock.Set(&timerClock{Started: now(), Phase: timer.Running})
		prevTT.Frame()
		before := prevBuilds
		prevTT.Advance(3 * time.Second)
		if prevBuilds != before || prevTT.Timers() != 0 || prevTT.FrameRequested() {
			t.Fatalf("hidden preview kept waking: %d -> %d, timers=%d", before, prevBuilds, prevTT.Timers())
		}
		hidden.Set(false)
		prevTT.Frame()
		prevTT.Advance(2200 * time.Millisecond)
		if prevBuilds != before || prevTT.Timers() == 0 {
			t.Fatalf("visible preview lost its wakeup or rebuilt: %d -> %d, timers=%d", before, prevBuilds, prevTT.Timers())
		}
		assertTimerReadingCurrent(t, prevTT, 5, d, now())
		hidden.Set(true)
		prevTT.Frame()
		if prevTT.Timers() != 0 {
			t.Fatalf("stopped preview left %d timers", prevTT.Timers())
		}
	})
}

func TestBrowserModuleIconLookupAndCatalogRowHeightsReuse(t *testing.T) {
	if browserModuleIcon("nonexistent-module-name") != nil {
		t.Fatal("unknown module returned non-nil icon")
	}
	for _, entry := range Catalog() {
		if entry.NavigationModule != "" && browserModuleIcon(entry.NavigationModule) == nil {
			t.Fatalf("missing module icon for %q (entry %s)", entry.NavigationModule, entry.Code)
		}
	}

	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.Mode = "catalog"
	tt := newGalleryTester(t, s.View, 1440, 900)
	if s.Browser.CatalogRowHeights == nil {
		t.Fatal("CatalogRowHeights was not initialized")
	}
	beforePtr := reflect.ValueOf(s.Browser.CatalogRowHeights).Pointer()
	sentinel := catalogRowKey{subKey: "sentinel", row: 999}
	s.Browser.CatalogRowHeights[sentinel] = 42

	// Changing width triggers layoutChanged, which clears CatalogRowHeights in place without reallocating.
	tt.Resize(960, 900)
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
			tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(locale)
			tt.Frame()

			searchLabel := galleryText(locale, "shellSearchLabel")
			helpText := galleryText(locale, "shellSearchHelp")

			// Focus search box via click, type a component code, and press Enter.
			mustClick(t, tt, searchLabel)
			if field, ok := tt.AccessByRole(ui.RoleTextField, searchLabel); !ok || field.Description != helpText {
				t.Fatalf("empty search description = %q, want %q", field.Description, helpText)
			}
			tt.Type("Badge-05")
			tt.Frame()
			if field, ok := tt.AccessByRole(ui.RoleTextField, searchLabel); !ok || strings.Contains(field.Description, helpText) {
				t.Fatalf("search prompt still bound after typing, field present = %v", ok)
			}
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

func TestNavigationAndModuleVisibilityCleanup(t *testing.T) {
	reduced := ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}}

	t.Run("hover-card hidden module stage unmounts interactive trigger", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.Mode = "module"
		entry := hoverCardCatalogEntry(0)
		s.Browser.Module = browserModuleKey(navigationGroup(entry), entry.NavigationModule)
		view := ui.NewSignalFunc(&moduleSlot{visible: true, active: true}, func(a, b *moduleSlot) bool { return *a == *b })
		tt := newGalleryTester(t, func() {
			ui.Current().SetTheme(s.Appearance.Theme)
			s.moduleBody(entry, view, func() {
				s.withModuleStage(entry.Code, func() {
					s.renderDocumentDetail(entry.sections(s), 720)
				})
			})
		}, 800, 600, reduced)
		tt.SetLocale("en")
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, "internal/http/router.go"); !ok {
			t.Fatal("visible hover-card module stage did not mount trigger")
		}
		view.Set(&moduleSlot{visible: true})
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, "internal/http/router.go"); ok {
			t.Fatal("hidden hover-card module stage kept trigger mounted")
		}
	})

	t.Run("navigation closes browser palette and appearance drawer", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components")
		tt := newGalleryTester(t, s.View, 1280, 820, reduced)
		tt.SetLocale("en")
		tt.Frame()

		s.openBrowserPalette()
		s.Browser.AppearanceDrawerOpen = true
		s.drawerChanged()
		tt.Frame()
		if !s.Browser.Palette.Open.Peek() || !s.Browser.AppearanceDrawerOpen {
			t.Fatal("expected palette and appearance drawer to be open")
		}

		s.RestoreBrowserLocation("#components/Button-01")
		tt.Frame()
		if s.Browser.Palette.Open.Peek() || s.Browser.AppearanceDrawerOpen {
			t.Fatalf("navigation left overlays open: palette=%v drawer=%v", s.Browser.Palette.Open.Peek(), s.Browser.AppearanceDrawerOpen)
		}
	})

	t.Run("fallbackPage closes open image viewers", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ImageViewers.Forms[0].Viewer.Open(imageviewer.Item{
			Origin: imageviewer.Origin{Window: "w", Source: "s", Item: "i"},
		})
		s.MessageImages.Form.Viewer.Open(imageviewer.Item{
			Origin: imageviewer.Origin{Window: "w", Source: "m", Item: "i"},
		})
		if !s.ImageViewers.Forms[0].Viewer.IsOpen() || !s.MessageImages.Form.Viewer.IsOpen() {
			t.Fatal("expected image viewers to be open before fallbackPage")
		}
		s.fallbackPage("")
		if s.ImageViewers.Forms[0].Viewer.IsOpen() || s.MessageImages.Form.Viewer.IsOpen() {
			t.Fatalf("fallbackPage left image viewers open: standard=%v message=%v",
				s.ImageViewers.Forms[0].Viewer.IsOpen(), s.MessageImages.Form.Viewer.IsOpen())
		}
	})
}

func liveBrowserPreview(code string) bool { return catalogEntry(code).LivePreview }
