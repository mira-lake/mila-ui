package gallery

import (
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPathPickerCatalogRegistrationAndRoutes(t *testing.T) {
	forms := []struct {
		code, id string
		index    int
	}{
		{"PathPicker-01", pathPickerDialogID, 786},
		{"PathPicker-02", pathPickerInputID, 787},
	}
	for _, f := range forms {
		entry, ok := LookupCatalogCode(f.code)
		if !ok || entry.ID != f.id || entry.Index != f.index || !entry.LivePreview {
			t.Fatalf("catalog entry %s mismatch: %+v", f.code, entry)
		}
		if navigationGroup(entry) != "阅读与开发" || entry.NavigationModule != "路径选择器" {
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
	s.RestoreBrowserLocation("#components/module/path-picker")
	if s.Mode != "module" || s.BrowserLocation() != "#components/module/path-picker" {
		t.Fatalf("module route #components/module/path-picker resolved to %s (%s)", s.Mode, s.BrowserLocation())
	}
	tt := ui.NewTester(s.View, 1280, 900)
	tt.Frame()
	if s.PathPickers.BrowserPreview.DialogOpen {
		t.Fatal("compact preview must not spawn a modal dialog before user interaction")
	}
}

func TestPathPickerGalleryLoadingScenarioToggle(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/PathPicker-01")
	tt := ui.NewTester(s.View, 1280, 900)
	tt.SetLocale("en")
	tt.Frame()

	if !tt.HasText("atlas-api") {
		t.Fatal("expected initial ready directory list to show atlas-api")
	}
	// Switching to simulated loading on the same ready directory must enter loading state.
	s.PathPickers.BrowserForm.applyScenario("loading")
	tt.Frame()
	if !tt.HasText("Loading directory") {
		t.Fatal("expected loading state when switching ready directory to loading scenario")
	}
	// Leaving simulated loading must force-reload and restore normal entries.
	s.PathPickers.BrowserForm.applyScenario("ready")
	tt.Frame()
	if !tt.HasText("atlas-api") {
		t.Fatal("expected normal directory list to restore when leaving loading scenario")
	}
}

func TestPathPickerVisualEvidence(t *testing.T) {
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

	for _, m := range modes {
		s := New()
		s.fontFamily = galleryfont.Family
		s.ComponentsOnly = true
		s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: m.mode}))
		s.RestoreBrowserLocation("#components/PathPicker-01")
		tt := ui.NewTester(s.View, 1280, 860)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		// Highlight first folder so active row + Tab▸ drill pill + settled footer CTA are visible.
		if cb, ok := tt.AccessByRole(ui.RoleComboBox, ""); ok {
			tt.ClickAt(cb.Bounds.X+cb.Bounds.W-16, cb.Bounds.Y+cb.Bounds.H/2)
			tt.Key(0, ui.KeyDown)
			tt.Frame()
			tt.Advance(200 * time.Millisecond)
		}
		shot(t, tt, "pathpicker-01-"+m.name)

		// Open real modal dialog.
		if btn, ok := tt.AccessByRole(ui.RoleButton, "以模态对话框打开"); ok {
			tt.ClickAt(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
			tt.Frame()
			tt.Key(0, ui.KeyDown)
			tt.Frame()
			tt.Advance(200 * time.Millisecond)
			shot(t, tt, "pathpicker-01-dialog-"+m.name)
		}
		s.Close()
	}

	// Capture key states: CreateAuto, Inline Create, Permission Denied + Narrow.
	{
		s := New()
		s.fontFamily = galleryfont.Family
		s.ComponentsOnly = true
		s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		s.RestoreBrowserLocation("#components/PathPicker-01")
		tt := ui.NewTester(s.View, 1280, 860)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		s.PathPickers.BrowserForm.PolicyKey = "auto"
		tt.Frame()
		if cb, ok := tt.AccessByRole(ui.RoleComboBox, ""); ok {
			tt.ClickAt(cb.Bounds.X+cb.Bounds.W-16, cb.Bounds.Y+cb.Bounds.H/2)
			tt.Type("sandbox-v2")
			tt.Frame()
			tt.Advance(200 * time.Millisecond)
		}
		shot(t, tt, "pathpicker-01-create-auto")

		s.PathPickers.BrowserForm.PolicyKey = "explicit"
		s.PathPickers.BrowserForm.applyScenario("ready")
		tt.Frame()
		s.PathPickers.BrowserForm.Picker.BeginCreateFolder("mila-ui")
		tt.Frame()
		tt.Advance(200 * time.Millisecond)
		shot(t, tt, "pathpicker-01-inline-create")

		s.PathPickers.BrowserForm.Picker.CancelCreateFolder()
		s.PathPickers.BrowserForm.Narrow = true
		s.PathPickers.BrowserForm.applyScenario("denied")
		tt.Frame()
		tt.Advance(200 * time.Millisecond)
		shot(t, tt, "pathpicker-01-denied-narrow")
		s.Close()
	}

	// Capture PathPicker-02 PathInput completion popover across Light, Dark, and OLED,
	// plus CreateAuto inline indicator + popover card.
	for _, m := range modes {
		s := New()
		s.fontFamily = galleryfont.Family
		s.ComponentsOnly = true
		s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: m.mode}))
		s.RestoreBrowserLocation("#components/PathPicker-02")
		tt := ui.NewTester(s.View, 1280, 860)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if cb, ok := tt.AccessByRole(ui.RoleComboBox, "Workspace 目录"); ok {
			tt.ClickAt(cb.Bounds.X+cb.Bounds.W-16, cb.Bounds.Y+cb.Bounds.H/2)
			tt.Frame()
			tt.Type("mi")
			tt.Frame()
		}
		shot(t, tt, "pathpicker-02-popover-"+m.name)
		if m.name == "dark" {
			tt.Type("ssing-app")
			tt.Frame()
			shot(t, tt, "pathpicker-02-create-auto-dark")
		}
		s.Close()
	}
}

func TestPathPickerParentMissingErrorLocalized(t *testing.T) {
	tree := newPathDemoTree(false)
	req := pathpicker.CreateRequest{
		RequestID:  1,
		ParentPath: "~/missing-parent",
		Name:       "child",
		FullPath:   "~/missing-parent/child",
	}
	zh := tree.createDir(req, "zh-Hans")
	if zh.ErrorMessage != "父目录不存在：~/missing-parent" {
		t.Fatalf("zh-Hans parent missing error = %q", zh.ErrorMessage)
	}
	en := tree.createDir(req, "en")
	if en.ErrorMessage != "Parent directory does not exist: ~/missing-parent" {
		t.Fatalf("en parent missing error = %q", en.ErrorMessage)
	}
}
