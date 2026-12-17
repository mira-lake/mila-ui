package gallery

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHelpTipCatalogRegistrationAndRoutes(t *testing.T) {
	forms := []struct {
		code, id string
		index    int
	}{
		{"HelpTip-01", helpTipBasicID, 788},
		{"HelpTip-02", helpTipShortcutsID, 789},
		{"HelpTip-03", helpTipSectionsID, 790},
	}
	for _, f := range forms {
		entry, ok := LookupCatalogCode(f.code)
		if !ok || entry.ID != f.id || entry.Index != f.index || !entry.LivePreview {
			t.Fatalf("catalog entry %s mismatch: %+v", f.code, entry)
		}
		if navigationGroup(entry) != "布局、浮层与设置" || entry.NavigationModule != "帮助气泡" {
			t.Fatalf("%s navigation = %s / %s", f.code, navigationGroup(entry), entry.NavigationModule)
		}
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/" + f.code)
		if s.Page != f.index || s.BrowserLocation() != "#components/"+f.code {
			t.Fatalf("route #components/%s resolved to page %d (%s)", f.code, s.Page, s.BrowserLocation())
		}
		tt := newGalleryTester(t, s.View, 1280, 900)
		tt.Frame()
		if !tt.HasText(f.code) {
			t.Fatalf("page %s did not render its code badge", f.code)
		}
		if detail := entry.sections(s); detail.BuildCode != nil || detail.resolveCode() != compiledExample(f.code) {
			t.Fatalf("%s expected static compiled example, dynamic=%v", f.code, detail.BuildCode != nil)
		}
		s.Close()
	}

	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/module/help-tip")
	if s.Mode != "module" || s.BrowserLocation() != "#components/module/help-tip" {
		t.Fatalf("module route #components/module/help-tip resolved to %s (%s)", s.Mode, s.BrowserLocation())
	}
	tt := newGalleryTester(t, s.View, 1280, 900)
	tt.Frame()
}

func TestHelpTipAndPathPickerHelpVisualEvidence(t *testing.T) {
	if os.Getenv("MILA_EVIDENCE") == "" {
		return
	}
	_ = galleryfont.Register()

	modes := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"oled", theme.AppearanceBlack},
	}

	mustClickDialog := func(tt *ui.Tester, route, btnLabel, dialogLabel string) {
		btn, ok := tt.AccessByRole(ui.RoleButton, btnLabel)
		if !ok {
			t.Fatalf("%s: trigger button %q not found", route, btnLabel)
		}
		tt.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleDialog, dialogLabel); !ok {
			t.Fatalf("%s: RoleDialog %q did not open after clicking %q", route, dialogLabel, btnLabel)
		}
	}

	// Capture HelpTip-01, HelpTip-02, and HelpTip-03 with verified open RoleDialog popovers.
	for _, m := range modes {
		s := New()
		s.fontFamily = galleryfont.Family
		s.ComponentsOnly = true
		s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: m.mode}))

		s.RestoreBrowserLocation("#components/HelpTip-01")
		tt := newGalleryTester(t, s.View, 1280, 860)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		quotaTitle := helpTipCopy("zh-Hans", "QuotaHelpTitle")
		mustClickDialog(tt, "HelpTip-01/"+m.name, quotaTitle, quotaTitle)
		shot(t, tt, "helptip-01-"+m.name)

		s.RestoreBrowserLocation("#components/HelpTip-02")
		tt.Frame()
		shortcutTitle := helpTipCopy("zh-Hans", "ShortcutCardTitle")
		mustClickDialog(tt, "HelpTip-02/"+m.name, shortcutTitle, shortcutTitle)
		shot(t, tt, "helptip-02-"+m.name)

		if m.mode == theme.AppearanceDark {
			s.RestoreBrowserLocation("#components/HelpTip-03")
			tt.Frame()
			legendTitle := helpTipCopy("zh-Hans", "LegendCardTitle")
			mustClickDialog(tt, "HelpTip-03/dark", legendTitle, legendTitle)
			shot(t, tt, "helptip-03-dark")
		}
		s.Close()
	}

	// Capture PathPicker-01 with clean single-line footer AND verified open '?' RoleDialog.
	for _, m := range modes {
		s := New()
		s.fontFamily = galleryfont.Family
		s.ComponentsOnly = true
		s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: m.mode}))
		s.RestoreBrowserLocation("#components/PathPicker-01")
		tt := newGalleryTester(t, s.View, 1280, 1080)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		cb, ok := tt.AccessByRole(ui.RoleComboBox, "")
		if !ok {
			t.Fatalf("PathPicker-01/%s: omnibar combobox not found", m.name)
		}
		tt.ClickAt(ui.Point{X: cb.Bounds.X + cb.Bounds.W - 16, Y: cb.Bounds.Y + cb.Bounds.H/2})
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		tt.Advance(200 * time.Millisecond)
		shot(t, tt, "pathpicker-01-clean-"+m.name)

		mustClickDialog(tt, "PathPicker-01/"+m.name, "路径导航与快捷键", "路径导航与快捷键")
		shot(t, tt, "pathpicker-01-help-open-"+m.name)
		s.Close()
	}

	// Capture PathPicker-02 clean completion popover + verified open hover RoleTooltip.
	{
		s := New()
		s.fontFamily = galleryfont.Family
		s.ComponentsOnly = true
		s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		s.RestoreBrowserLocation("#components/PathPicker-02")
		tt := newGalleryTester(t, s.View, 1280, 860)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		cb, ok := tt.AccessByRole(ui.RoleComboBox, "Workspace 目录")
		if !ok {
			t.Fatal("PathPicker-02: combobox not found")
		}
		tt.ClickAt(ui.Point{X: cb.Bounds.X + cb.Bounds.W - 16, Y: cb.Bounds.Y + cb.Bounds.H/2})
		tt.Frame()
		tt.Type("mi")
		tt.Frame()
		shot(t, tt, "pathpicker-02-clean-dark")

		helpBtn, ok := tt.AccessByRole(ui.RoleButton, "路径导航与快捷键")
		if !ok {
			t.Fatal("PathPicker-02: '?' hover trigger not found inside completion popover")
		}
		tt.MoveTo(ui.Point{X: helpBtn.Bounds.X + helpBtn.Bounds.W/2, Y: helpBtn.Bounds.Y + helpBtn.Bounds.H/2})
		tt.Advance(250 * time.Millisecond)
		if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
			t.Fatal("PathPicker-02: hover HelpTip RoleTooltip did not open")
		}
		shot(t, tt, "pathpicker-02-help-hover-dark")
		s.Close()
	}
}

func TestHelpTipSectionsFooterNotClipped(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.locale = locale
			s.RestoreBrowserLocation("#components/HelpTip-03")
			tt := newGalleryTester(t, s.View, 1440, 900)
			tt.SetLocale(locale)
			tt.Frame()

			title := helpTipCopy(locale, "LegendCardTitle")
			btn, ok := tt.AccessByRole(ui.RoleButton, title)
			if !ok {
				t.Fatalf("trigger button %q not found", title)
			}
			tt.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
			tt.Frame()

			dlg, ok := tt.AccessByRole(ui.RoleDialog, title)
			if !ok {
				t.Fatalf("dialog %q not open", title)
			}
			actionLabel := helpTipCopy(locale, "RefreshCheckAction")
			act, ok := tt.AccessByRole(ui.RoleButton, actionLabel)
			if !ok {
				t.Fatalf("footer button %q not found", actionLabel)
			}
			dlgBottom := dlg.Bounds.Y + dlg.Bounds.H
			actBottom := act.Bounds.Y + act.Bounds.H
			// Require full bottom padding (at least 10 DIP inside the dialog border)
			// so the footer action and text descenders are never clipped.
			if actBottom > dlgBottom-10 {
				t.Fatalf("footer %q clipped at dialog bottom: act=%+v dlg=%+v (clearance=%v)",
					actionLabel, act.Bounds, dlg.Bounds, dlgBottom-actBottom)
			}
		})
	}
}

func TestHelpTipSwitchesTriggerWithoutRetainingOverlay(t *testing.T) {
	var d helpTipBasicDemo
	tt := newGalleryTester(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		renderHelpTipBasicShowcase(&d, false)
	}, 800, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	title := helpTipCopy("en", "QuotaHelpTitle")
	mustClick(t, tt, title)
	if _, ok := tt.AccessByRole(ui.RoleDialog, title); !ok {
		t.Fatal("click did not open the help dialog")
	}
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	d.TriggerKey.Set("hover")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, title); ok {
		t.Fatal("hover mode retained the click dialog")
	}
	b, ok := tt.AccessByRole(ui.RoleButton, title)
	if !ok {
		t.Fatal("missing hover trigger")
	}
	tt.MoveTo(b.Bounds.Center())
	tt.Advance(time.Second)
	if !d.HoverScope.IsOpen() {
		t.Fatal("hover mode did not open a preview")
	}
	d.Disabled.Set(true)
	tt.Frame()
	if d.HoverScope.IsOpen() || tt.Timers() != 0 {
		t.Fatal("disabled trigger retained a preview or timer")
	}
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	d.TriggerKey.Set("click")
	d.Disabled.Set(false)
	tt.Frame()
	mustClick(t, tt, title)
	mustClick(t, tt, helpTipCopy("en", "OpenPolicyAction"))
	if d.Receipt.Peek() == "" || !tt.HasText(d.Receipt.Peek()) {
		t.Fatal("restored action did not expose a receipt")
	}
}

func TestHelpTipShortcutsSingleByDefaultAndEndUserLegend(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run("shortcuts-no-duplicate/"+locale, func(t *testing.T) {
			var d helpTipShortcutsDemo
			tt := newGalleryTester(t, func() {
				ui.Current().SetTheme(theme.Theme(true))
				renderHelpTipShortcutsShowcase(&d, false)
			}, 960, 680, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(locale)

			if d.ShowInline.Peek() {
				t.Fatal("inline anatomy preview should default to hidden")
			}
			shortcutTitle := helpTipCopy(locale, "ShortcutCardTitle")
			if tt.HasExactText(helpTipCopy(locale, "GroupNav")) {
				t.Fatal("shortcut table rendered inline before user opted in")
			}

			toggleLabel := helpTipCopy(locale, "OptShowInline")
			toggleBtn, okToggle := tt.AccessByRole(ui.RoleButton, toggleLabel)
			helpBtn, okHelp := tt.AccessByRole(ui.RoleButton, shortcutTitle)
			if !okToggle || !okHelp {
				t.Fatalf("missing header buttons: toggle=%v help=%v", okToggle, okHelp)
			}
			if toggleBtn.Bounds.X+toggleBtn.Bounds.W > helpBtn.Bounds.X || toggleBtn.Bounds.Y+toggleBtn.Bounds.H < helpBtn.Bounds.Y || helpBtn.Bounds.Y+helpBtn.Bounds.H < toggleBtn.Bounds.Y {
				t.Fatalf("inline preview toggle should sit cleanly beside '?' trigger: toggle=%+v help=%+v", toggleBtn.Bounds, helpBtn.Bounds)
			}

			// Clicking '?' renders one shortcut table without an overlapping inline copy.
			tt.ClickAt(helpBtn.Bounds.Center())
			if _, ok := tt.AccessByRole(ui.RoleDialog, shortcutTitle); !ok {
				t.Fatal("clicking '?' did not open shortcut popover")
			}
			navHeading := helpTipCopy(locale, "GroupNav")
			navCount := 0
			for _, txt := range tt.Texts() {
				if txt == navHeading {
					navCount++
				}
			}
			if navCount != 1 {
				t.Fatalf("expected exactly 1 %q heading with inline preview off, got %d", navHeading, navCount)
			}
			tt.Key(0, ui.KeyEscape)

			// Opting into inline preview reveals the specimen on demand and hides it again.
			tt.ClickAt(toggleBtn.Bounds.Center())
			if !d.ShowInline.Peek() || !tt.HasExactText(navHeading) {
				t.Fatal("enabling inline preview did not show inline shortcut specimen")
			}
			toggleBtn, okToggle = tt.AccessByRole(ui.RoleButton, toggleLabel)
			if !okToggle {
				t.Fatalf("missing header toggle button %q after expanding inline preview", toggleLabel)
			}
			tt.ClickAt(toggleBtn.Bounds.Center())
			if d.ShowInline.Peek() || tt.HasExactText(navHeading) {
				t.Fatal("disabling inline preview did not hide inline shortcut specimen")
			}
		})

		t.Run("sections-end-user-copy/"+locale, func(t *testing.T) {
			var d helpTipSectionsDemo
			tt := newGalleryTester(t, func() {
				ui.Current().SetTheme(theme.Theme(true))
				renderHelpTipSectionsShowcase(&d, false)
			}, 960, 680, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(locale)

			title := helpTipCopy(locale, "LegendCardTitle")
			mustClick(t, tt, title)
			if _, ok := tt.AccessByRole(ui.RoleDialog, title); !ok {
				t.Fatal("sync legend help dialog did not open")
			}
			wantHint := helpTipCopy(locale, "LegendTipsMarkdown")
			if !tt.HasText(wantHint) {
				t.Fatalf("sync legend missing end-user permission guidance %q", wantHint)
			}
			for _, txt := range tt.Texts() {
				if strings.Contains(txt, "RequestID") || strings.Contains(txt, "Window.Update") {
					t.Fatalf("sync legend exposed internal developer symbol in %q", txt)
				}
			}
		})
	}
}
