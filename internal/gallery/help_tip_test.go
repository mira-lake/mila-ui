package gallery

import (
	"os"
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
		if navigationGroup(entry) != "基础控件" || entry.NavigationModule != "帮助气泡" {
			t.Fatalf("%s navigation = %s / %s", f.code, navigationGroup(entry), entry.NavigationModule)
		}
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/" + f.code)
		if s.Page != f.index || s.BrowserLocation() != "#components/"+f.code {
			t.Fatalf("route #components/%s resolved to page %d (%s)", f.code, s.Page, s.BrowserLocation())
		}
		tt := ui.NewTester(s.View, 1280, 900)
		tt.Frame()
		if !tt.HasText(f.code) {
			t.Fatalf("page %s did not render its code badge", f.code)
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
	tt := ui.NewTester(s.View, 1280, 900)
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

	// Capture HelpTip-01 (opened Markdown bubble) & HelpTip-02 (grouped shortcuts) across themes.
	for _, m := range modes {
		s := New()
		s.fontFamily = galleryfont.Family
		s.ComponentsOnly = true
		s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: m.mode}))
		s.RestoreBrowserLocation("#components/HelpTip-01")
		tt := ui.NewTester(s.View, 1280, 860)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if btn, ok := tt.AccessByRole(ui.RoleButton, "配额统计口径"); ok {
			tt.ClickAt(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
			tt.Frame()
		}
		shot(t, tt, "helptip-01-"+m.name)

		s.RestoreBrowserLocation("#components/HelpTip-02")
		tt.Frame()
		if btn, ok := tt.AccessByRole(ui.RoleButton, "路径导航与快捷键"); ok {
			tt.ClickAt(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
			tt.Frame()
		}
		shot(t, tt, "helptip-02-"+m.name)

		if m.mode == theme.AppearanceDark {
			s.RestoreBrowserLocation("#components/HelpTip-03")
			tt.Frame()
			if btn, ok := tt.AccessByRole(ui.RoleButton, "目录同步状态说明"); ok {
				tt.ClickAt(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
				tt.Frame()
			}
			shot(t, tt, "helptip-03-dark")
		}
		s.Close()
	}

	// Capture PathPicker-01 with clean single-line footer AND opened top-right '?' help popover!
	for _, m := range modes {
		s := New()
		s.fontFamily = galleryfont.Family
		s.ComponentsOnly = true
		s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: m.mode}))
		s.RestoreBrowserLocation("#components/PathPicker-01")
		tt := ui.NewTester(s.View, 1280, 1080)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if cb, ok := tt.AccessByRole(ui.RoleComboBox, ""); ok {
			tt.ClickAt(cb.Bounds.X+cb.Bounds.W-16, cb.Bounds.Y+cb.Bounds.H/2)
			tt.Key(0, ui.KeyDown)
			tt.Frame()
			tt.Advance(200 * time.Millisecond)
		}
		shot(t, tt, "pathpicker-01-clean-"+m.name)

		if helpBtn, ok := tt.AccessByRole(ui.RoleButton, "路径导航与快捷键"); ok {
			tt.ClickAt(helpBtn.Bounds.X+helpBtn.Bounds.W/2, helpBtn.Bounds.Y+helpBtn.Bounds.H/2)
			tt.Frame()
		}
		shot(t, tt, "pathpicker-01-help-open-"+m.name)
		s.Close()
	}

	// Capture PathPicker-02 clean completion popover (no bottom bar) + '?' hover trigger.
	{
		s := New()
		s.fontFamily = galleryfont.Family
		s.ComponentsOnly = true
		s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		s.RestoreBrowserLocation("#components/PathPicker-02")
		tt := ui.NewTester(s.View, 1280, 860)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if cb, ok := tt.AccessByRole(ui.RoleComboBox, "工作区目录"); ok {
			tt.ClickAt(cb.Bounds.X+cb.Bounds.W-16, cb.Bounds.Y+cb.Bounds.H/2)
			tt.Frame()
			tt.Type("mi")
			tt.Frame()
		}
		shot(t, tt, "pathpicker-02-clean-dark")
		if helpBtn, ok := tt.AccessByRole(ui.RoleButton, "路径导航与快捷键"); ok {
			tt.Move(helpBtn.Bounds.X+helpBtn.Bounds.W/2, helpBtn.Bounds.Y+helpBtn.Bounds.H/2)
			tt.Advance(250 * time.Millisecond)
		}
		shot(t, tt, "pathpicker-02-help-hover-dark")
		s.Close()
	}
}
