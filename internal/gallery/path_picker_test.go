package gallery

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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
		tt := newGalleryTester(t, s.View, 1280, 900)
		tt.Frame()
		if !tt.HasText(f.code) {
			t.Fatalf("page %s did not render its code badge", f.code)
		}
		detail := entry.sections(s)
		if detail.BuildCode != nil || detail.resolveCode() != compiledExample(f.code) {
			t.Fatalf("%s expected static compiled example, dynamic=%v", f.code, detail.BuildCode != nil)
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
	tt := newGalleryTester(t, s.View, 1280, 900)
	tt.Frame()
	if open := s.PathPickers.BrowserPreview.DialogOpen; open != nil && open.Peek() {
		t.Fatal("compact preview must not spawn a modal dialog before user interaction")
	}
}

func TestPathPickerGalleryLoadingScenarioToggle(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/PathPicker-01")
	tt := newGalleryTester(t, s.View, 1280, 900)
	tt.SetLocale("en")
	tt.Frame()

	if !tt.HasText("atlas-api") {
		t.Fatal("expected initial ready directory list to show atlas-api")
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "atlas-api"); !ok {
		t.Fatal("expected the repository in the ready listing")
	}
	// Switching to simulated loading on the same ready directory must enter loading state.
	s.PathPickers.BrowserForm.applyScenario("loading")
	tt.Frame()
	if !tt.HasText("Loading directory") {
		t.Fatal("expected loading state when switching ready directory to loading scenario")
	}
	tt.SetWindowHidden(true)
	tt.Frame()
	tt.SetWindowHidden(false)
	tt.Frame()
	// The favorites rail also contains atlas-api, even while the listing is loading.
	_, listed := tt.AccessByRole(ui.RoleListItem, "atlas-api")
	if scenario := s.PathPickers.BrowserForm.ScenarioKey.Peek(); scenario != "loading" || !tt.HasText("Loading directory") || listed {
		t.Fatalf("reopened scenario=%q loading=%t repository row=%t", scenario, tt.HasText("Loading directory"), listed)
	}
	// The dialog may finish its own request without satisfying the embedded one.
	d := &s.PathPickers.BrowserForm
	d.PolicyKey.Set("auto")
	mustClick(t, tt, pathPickerCopy("en", "OpenDialog"))
	tt.Frame()
	field, ok := tt.AccessByRole(ui.RoleComboBox, "")
	if !ok || !d.DialogOpen.Peek() {
		t.Fatal("missing dialog input")
	}
	tt.ClickAt(field.Bounds.Center())
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("~/workspaces/fresh-modal")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if d.DialogOpen.Peek() || !strings.Contains(d.Receipt.Peek(), "fresh-modal") || !tt.HasText("Loading directory") {
		t.Fatalf("independent dialog creation: open=%t receipt=%q loading=%t", d.DialogOpen.Peek(), d.Receipt.Peek(), tt.HasText("Loading directory"))
	}
	// Leaving simulated loading must force-reload and restore normal entries.
	s.PathPickers.BrowserForm.applyScenario("ready")
	tt.Frame()
	if !tt.HasText("atlas-api") {
		t.Fatal("expected normal directory list to restore when leaving loading scenario")
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "atlas-api"); !ok || tt.HasText("Loading directory") {
		t.Fatal("leaving the scenario did not restore the repository row")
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
		tt := newGalleryTester(t, s.View, 1280, 860)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		// Highlight first folder so active row + Tab▸ drill pill + settled footer CTA are visible.
		if cb, ok := tt.AccessByRole(ui.RoleComboBox, ""); ok {
			tt.ClickAt(ui.Point{X: cb.Bounds.X + cb.Bounds.W - 16, Y: cb.Bounds.Y + cb.Bounds.H/2})
			tt.Key(0, ui.KeyDown)
			tt.Frame()
			tt.Advance(200 * time.Millisecond)
		}
		shot(t, tt, "pathpicker-01-"+m.name)

		// Open real modal dialog.
		if btn, ok := tt.AccessByRole(ui.RoleButton, "以模态对话框打开"); ok {
			tt.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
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
		tt := newGalleryTester(t, s.View, 1280, 860)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		s.PathPickers.BrowserForm.PolicyKey.Set("auto")
		tt.Frame()
		if cb, ok := tt.AccessByRole(ui.RoleComboBox, ""); ok {
			tt.ClickAt(ui.Point{X: cb.Bounds.X + cb.Bounds.W - 16, Y: cb.Bounds.Y + cb.Bounds.H/2})
			tt.Type("sandbox-v2")
			tt.Frame()
			tt.Advance(200 * time.Millisecond)
		}
		shot(t, tt, "pathpicker-01-create-auto")

		s.PathPickers.BrowserForm.PolicyKey.Set("explicit")
		s.PathPickers.BrowserForm.applyScenario("ready")
		tt.Frame()
		s.PathPickers.BrowserForm.main().BeginCreateFolder("mila-ui")
		tt.Frame()
		tt.Advance(200 * time.Millisecond)
		shot(t, tt, "pathpicker-01-inline-create")

		s.PathPickers.BrowserForm.main().CancelCreateFolder()
		s.PathPickers.BrowserForm.Narrow.Set(true)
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
		tt := newGalleryTester(t, s.View, 1280, 860)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if cb, ok := tt.AccessByRole(ui.RoleComboBox, "Workspace 目录"); ok {
			tt.ClickAt(ui.Point{X: cb.Bounds.X + cb.Bounds.W - 16, Y: cb.Bounds.Y + cb.Bounds.H/2})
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

func TestPathPickerBrowserDrillAndSwitchSource(t *testing.T) {
	var d pathPickerBrowserDemo
	defer d.close()
	tt := newGalleryTester(t, func() { renderPathPickerBrowserShowcase(&d, false) }, 820, 640, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	d.applyScenario("slow")
	tt.Frame()
	row, ok := tt.AccessByRole(ui.RoleListItem, "atlas-api")
	if !ok {
		t.Fatal("missing repository")
	}
	pt := row.Bounds.Center()
	tt.PressButton(pt, 0, 1)
	tt.ReleaseButton(pt, 0)
	tt.PressButton(pt, 0, 2)
	if d.main().CurrentPath() != "~/workspaces" || d.main().SelectedPath() != "~/workspaces/atlas-api" {
		t.Fatal("browser must wait for the second release")
	}
	tt.ReleaseButton(pt, 0)
	tt.Frame()
	if !tt.HasText("Loading directory") {
		t.Fatal("slow directory was not requested")
	}
	tt.SetFocused(false)
	tt.SetWindowHidden(true)
	tt.Frame()
	if tt.Timers() != 0 {
		next, _ := tt.NextTimer()
		t.Fatalf("hidden browser retained %d timers, next %v", tt.Timers(), next)
	}
	tt.SetWindowHidden(false)
	tt.SetFocused(true)
	tt.Advance(time.Second)
	if !tt.HasText("config.yaml") {
		t.Fatal("directory loading did not resume")
	}
	field, ok := tt.AccessByRole(ui.RoleComboBox, "")
	if !ok {
		t.Fatal("missing location field")
	}
	tt.ClickAt(ui.Point{X: field.Bounds.X + field.Bounds.W - 12, Y: field.Bounds.Y + field.Bounds.H/2})
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	if !tt.HasText("Loading directory") {
		t.Fatal("parent load never began")
	}
	d.StyleKey.Set("windows")
	d.resetTree(true)
	tt.Advance(time.Second)
	if d.main().CurrentPath() != `C:\Workspaces` || !tt.HasText("atlas-api") || tt.HasText("data-pipeline") {
		t.Fatal("retired directory replaced the new source")
	}
}

func TestPathPickerInputLiveCompletion(t *testing.T) {
	var d pathPickerInputDemo
	defer d.close()
	tt := newGalleryTester(t, func() { renderPathPickerInputShowcase(&d, false) }, 840, 620)
	tt.SetLocale("en")
	label := pathPickerCopy("en", "WorkspaceField")
	field, ok := tt.AccessByRole(ui.RoleComboBox, label)
	if !ok {
		t.Fatal("missing workspace field")
	}
	tt.ClickAt(ui.Point{X: field.Bounds.X + field.Bounds.W - 16, Y: field.Bounds.Y + field.Bounds.H/2})
	tt.Type("atlas")
	d.ReduceMotion.Set(true)
	tt.Frame()
	if !tt.HasText("atlas-api") || !tt.Focused(label) {
		t.Fatal("live settings interrupted completion")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if d.DirValue.Peek() != "~/workspaces/atlas-api" || !tt.HasText(d.Receipt.Peek()) || d.Receipt.Peek() == "" {
		t.Fatalf("completion value=%q receipt=%q", d.DirValue.Peek(), d.Receipt.Peek())
	}
}

func TestPathPickerModalRetiresSlowLoad(t *testing.T) {
	var d pathPickerBrowserDemo
	defer d.close()
	tt := newGalleryTester(t, func() { renderPathPickerBrowserShowcase(&d, false) }, 920, 760, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	d.applyScenario("slow")
	open := pathPickerCopy("en", "OpenDialog")
	mustClick(t, tt, open)
	tt.Advance(time.Second)
	row, ok := tt.AccessByRole(ui.RoleListItem, "atlas-api")
	if !ok || !d.DialogOpen.Peek() {
		t.Fatal("missing dialog row")
	}
	for clicks := 1; clicks <= 2; clicks++ {
		tt.PressButton(row.Bounds.Center(), 0, clicks)
		tt.ReleaseButton(row.Bounds.Center(), 0)
	}
	tt.Frame()
	if !tt.HasText("Loading directory") || d.secondary().CurrentPath() != "~/workspaces/atlas-api" || d.main().CurrentPath() != "~/workspaces" {
		t.Fatal("dialog drill did not own its directory request")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if d.DialogOpen.Peek() {
		t.Fatal("Escape did not close the dialog")
	}
	mustClick(t, tt, open)
	tt.Advance(time.Second)
	if d.secondary().CurrentPath() != "~/workspaces" || tt.HasText("config.yaml") || tt.HasText("Loading directory") {
		t.Fatal("previous load replaced the reopened dialog")
	}
}

func TestPathPickerAutoCreateAndRevisit(t *testing.T) {
	for _, mode := range []string{"browser", "dialog", "input", "preview"} {
		t.Run(mode, func(t *testing.T) {
			var browser pathPickerBrowserDemo
			var input pathPickerInputDemo
			var d *pathPickerDemo
			var view func()
			var label string
			if mode == "browser" || mode == "dialog" {
				browser.seed()
				browser.PolicyKey.Set("auto")
				d = &browser.pathPickerDemo
				view = func() { renderPathPickerBrowserShowcase(&browser, false) }
			} else {
				input.seed()
				d = &input.pathPickerDemo
				label = pathPickerCopy("en", "WorkspaceField")
				view = func() { renderPathPickerInputShowcase(&input, mode == "preview") }
			}
			defer d.close()
			tt := newGalleryTester(t, view, 900, 720, ui.TesterOptions{ReduceMotion: true})
			tt.SetLocale("en")
			const parent, name = "~/workspaces", "fresh-xyz"
			const path = parent + "/" + name
			tree := d.sourceTree.Peek()
			count := len(tree.dirs[parent])
			edit := func(value string) {
				t.Helper()
				field, ok := tt.AccessByRole(ui.RoleComboBox, label)
				if !ok {
					t.Fatal("missing directory input")
				}
				tt.ClickAt(field.Bounds.Center())
				tt.Key(ui.Cmd, ui.KeyA)
				tt.Type(value)
				tt.Frame()
			}
			recent := tree.recent[0]
			edit("~/missing-parent/fresh-xyz")
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if d.Receipt.Peek() != "" || tree.recent[0].Path != recent.Path || tree.resultFor(pathpicker.LoadRequest{Path: "~/missing-parent/fresh-xyz"}).Status != pathpicker.LoadNotFound {
				t.Fatal("missing parent produced a successful creation")
			}
			if mode == "dialog" {
				edit(parent + "/")
				mustClick(t, tt, pathPickerCopy("en", "OpenDialog"))
				tt.Frame()
				if !browser.DialogOpen.Peek() {
					t.Fatal("dialog did not open")
				}
			}
			edit(path)
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if mode == "dialog" && browser.DialogOpen.Peek() {
				t.Fatal("creation did not dismiss the dialog")
			}
			if !strings.HasPrefix(d.Receipt.Peek(), pathPickerCopy("en", "CreatedAndSelected")+" · "+path) {
				t.Fatalf("missing creation receipt: %q", d.Receipt.Peek())
			}
			if tree.resultFor(pathpicker.LoadRequest{Path: path}).Status != pathpicker.LoadReady || len(tree.dirs[parent]) != count+1 {
				t.Fatalf("directory not reachable from its parent: child=%v parent=%+v", tree.resultFor(pathpicker.LoadRequest{Path: path}), tree.dirs[parent])
			}
			if len(tree.recent) == 0 || tree.recent[0].Path != path {
				t.Fatalf("recent directories: %+v", tree.recent)
			}
			edit(parent + "/fresh")
			if _, ok := tt.AccessByRole(ui.RoleListItem, name); !ok || !tt.HasText(name) {
				t.Fatal("new directory absent from parent completion")
			}
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if !strings.HasPrefix(d.Receipt.Peek(), pathPickerCopy("en", "Selected")+" · "+path) || len(tree.dirs[parent]) != count+1 {
				t.Fatalf("selecting an existing directory created it again: %q", d.Receipt.Peek())
			}
			edit(parent + "/fresh")
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			if d.main().CurrentPath() != path {
				t.Fatalf("Tab did not drill into the newly created directory: %q", d.main().CurrentPath())
			}
		})
	}
}

func TestPathPickerHistoryDismissesDialog(t *testing.T) {
	for _, route := range []string{"#components/PathPicker-01", "#components/module/path-picker"} {
		t.Run(route, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation(route)
			tt := newGalleryTester(t, s.View, 1280, 1200, ui.TesterOptions{ReduceMotion: true})
			tt.SetLocale("en")
			open := pathPickerCopy("en", "OpenDialog")
			d := &s.PathPickers.BrowserForm
			if s.Mode == "module" {
				d = &s.PathPickers.BrowserModule
			}
			mustClick(t, tt, open)
			tt.Frame()
			if !d.DialogOpen.Peek() {
				t.Fatal("dialog did not open")
			}
			s.RestoreBrowserHistory("#components?q=PathPicker")
			tt.Frame()
			if d.DialogOpen.Peek() {
				t.Fatal("dialog stayed open after leaving the page")
			}
			s.RestoreBrowserHistory(route)
			tt.Frame()
			if d.DialogOpen.Peek() {
				t.Fatal("history navigation reopened the previous dialog")
			}
			mustClick(t, tt, open)
			tt.Frame()
			if !d.DialogOpen.Peek() {
				t.Fatal("dialog could not reopen after returning")
			}
		})
	}
}

func TestPathPickerInputBrowseSubtitleFollowsStyle(t *testing.T) {
	s := New()
	defer s.Close()
	stage := s.pathPickerInputSections().Stages[0]
	tt := newGalleryTester(t, func() {
		ui.Column().Children(func() {
			stage.Preview(760)
			stage.Settings()
		})
	}, 960, 980, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	for _, tc := range []struct{ style, path, subtitle string }{
		{"Windows (C:\\)", "C:\\Workspaces\\", "Workstation · C:\\Workspaces"},
		{"POSIX (~/)", "~/workspaces/", "Remote · ~/workspaces"},
	} {
		mustClick(t, tt, tc.style)
		tt.Frame()
		if got := s.PathPickers.InputForm.DirValue.Peek(); got != tc.path {
			t.Fatalf("%s path = %q", tc.style, got)
		}
		mustClick(t, tt, "Browse")
		tt.Frame()
		if !tt.HasText(tc.subtitle) {
			t.Fatalf("%s dialog missing %q", tc.style, tc.subtitle)
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
	}
}

func TestPathPickerOmitsDuplicateHeadingsAndMatchesDialogTitle(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/PathPicker-01")
	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	browserTitle := pathPickerCopy("en", "BrowserTitle")
	if _, dup := tt.AccessByRole(ui.RoleHeading, browserTitle); dup {
		t.Fatalf("PathPicker-01 still renders duplicate stage heading %q", browserTitle)
	}
	dirTitle := i18n.TextFor("en", "pathPickerTitleDir", nil)
	if !tt.HasText(dirTitle) {
		t.Fatalf("PathPicker-01 embedded browser missing %q panel title", dirTitle)
	}

	s.PathPickers.BrowserForm.ModeKey.Set("file")
	tt.Frame()
	fileTitle := i18n.TextFor("en", "pathPickerTitleFile", nil)
	if !tt.HasText(fileTitle) {
		t.Fatalf("PathPicker-01 embedded browser did not switch to %q in file mode", fileTitle)
	}

	tt.SetLocale("zh-Hans")
	tt.Frame()
	if want := i18n.TextFor("zh-Hans", "pathPickerTitleFile", nil); !tt.HasText(want) {
		t.Fatalf("PathPicker-01 embedded browser title did not localize to %q", want)
	}

	s.RestoreBrowserLocation("#components/PathPicker-02")
	tt.SetLocale("en")
	tt.Frame()
	inputTitle := pathPickerCopy("en", "InputTitle")
	if _, dup := tt.AccessByRole(ui.RoleHeading, inputTitle); dup {
		t.Fatalf("PathPicker-02 still renders duplicate stage heading %q", inputTitle)
	}
	if !tt.HasText(pathPickerCopy("en", "WorkspaceHint")) || !tt.HasText(pathPickerCopy("en", "ConfigHint")) {
		t.Fatal("PathPicker-02 lost its field interaction hints")
	}
}
