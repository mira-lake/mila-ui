package gallery

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDialogFormsAndLayout(t *testing.T) {
	for index := range dialogIDs {
		e, ok := LookupCatalogCode(fmt.Sprintf("Dialog-%02d", index+1))
		if !ok || e.ID != dialogIDs[index] || e.NavigationModule != "对话框" {
			t.Fatal("missing dialog identity")
		}
		for _, lang := range []string{"zh-Hans", "en"} {
			for _, dark := range []bool{false, true} {
				for _, width := range []int{390, 1280} {
					d := &dialogDemo{}
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(theme.Theme(dark))
						ui.Column(c).Fill().Padding(20).Children(func() { renderDialog(c, index, d, false) })
					}, width, 680)
					tt.SetLocale(lang)
					mustClick(t, tt, dialogCopy(lang, "Open"))
					role := ui.RoleDialog
					if index == 4 {
						role = ui.RoleAlertDialog
					}
					panel, ok := tt.AccessByRole(role, dialogOptions(index, lang, 0).Title)
					if !ok || panel.Bounds.X < 11 || panel.Bounds.Y < 11 || panel.Bounds.X+panel.Bounds.W > float32(width)-11 || panel.Bounds.Y+panel.Bounds.H > 669 {
						t.Fatalf("form %d %s %d unbounded: %+v", index, lang, width, panel)
					}
					shot(t, tt, fmt.Sprintf("Dialog-%02d-%s-%d-dark-%t", index+1, lang, width, dark))
					if index == 2 {
						if !tt.Focused(dialogCopy(lang, "Field")) {
							t.Fatal("form input not focused")
						}
						tt.Key(0, ui.KeyEnter)
						if !d.Open || !tt.HasText(dialogCopy(lang, "Required")) {
							t.Fatal("blank submission not validated")
						}
						tt.Type("你好 · example")
						d.Busy = true
						tt.Frame()
						tt.Key(0, ui.KeyEnter)
						if !d.Open || d.Confirmed {
							t.Fatal("busy form submitted")
						}
						d.Busy = false
						tt.Frame()
						tt.Key(0, ui.KeyEnter)
						if d.Open || !d.Confirmed || d.Value != "你好 · example" {
							t.Fatal("form failed to submit original value")
						}
					} else {
						tt.Key(0, ui.KeyEscape)
						if d.Open || d.Confirmed {
							t.Fatal("dismissal confirmed an action")
						}
					}
				}
			}
		}
	}
}

func TestDialogNestedAndIndependentInstances(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Dialog-06")
	tt := ui.NewTester(s.View, 1280, 900)
	mustClick(t, tt, dialogCopy("zh-Hans", "Open"))
	mustClick(t, tt, dialogCopy("zh-Hans", "OpenChild"))
	tt.Key(0, ui.KeyEscape)
	d := &s.Dialogs.Forms[5]
	if !d.Open || d.Child || !tt.Focused(dialogCopy("zh-Hans", "OpenChild")) {
		t.Fatalf("child dismissal: parent=%t child=%t focused=%t", d.Open, d.Child, tt.Focused(dialogCopy("zh-Hans", "OpenChild")))
	}
	tt.Key(0, ui.KeyEscape)
	if d.Open || !tt.Focused(dialogCopy("zh-Hans", "Open")) {
		t.Fatal("parent dismissal lost trigger")
	}
	mustClick(t, tt, dialogCopy("zh-Hans", "Open"))
	mustClick(t, tt, dialogCopy("zh-Hans", "OpenChild"))
	tt.ClickAt(2, 2)
	if !d.Open || d.Child || !tt.Focused(dialogCopy("zh-Hans", "OpenChild")) {
		t.Fatal("child backdrop did not dismiss only the child and restore its trigger")
	}
	tt.Key(0, ui.KeyEscape)
	s.RestoreBrowserLocation("#components/module/dialog")
	tt.Frame()
	for i := range s.Dialogs.Modules {
		if s.Dialogs.Modules[i].code.ready {
			t.Fatalf("module %d generated unused source", i)
		}
	}
	mustClick(t, tt, dialogCopy("zh-Hans", "Open"))
	if !s.Dialogs.Modules[0].Open || s.Dialogs.Forms[0].Open || s.Dialogs.Previews[0].Open {
		t.Fatal("module shares another instance")
	}
	tt.Key(0, ui.KeyEscape)
	s.RestoreBrowserLocation("#components/Dialog-01")
	tt.Frame()
	mustClick(t, tt, dialogCopy("zh-Hans", "Footerless"))
	mustClick(t, tt, dialogCopy("zh-Hans", "Open"))
	if _, ok := tt.Find(dialogCopy("zh-Hans", "Continue")); ok {
		t.Fatal("footerless dialog kept actions")
	}
	if !strings.Contains(s.Dialogs.Forms[0].source(0, "en"), "}, nil, &m.Scroll)") {
		t.Fatal("source omitted footer setting")
	}
}

func TestCopiedDialogUsage(t *testing.T) {
	dir := t.TempDir()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	replacements := map[string]string{}
	for index := range dialogIDs {
		for _, language := range []string{"zh-Hans", "en"} {
			configurations := []dialogDemo{{}}
			if index == 0 {
				configurations = append(configurations, dialogDemo{Width: 360, Footerless: true})
			}
			if index == 2 {
				configurations = append(configurations, dialogDemo{Width: 640, Busy: true})
			}
			for _, demo := range configurations {
				number := len(replacements)
				name := fmt.Sprintf("DialogExample%d", number)
				init := "&" + name + "{}"
				if demo.Busy {
					init = "New" + name + "()"
				}
				source := "package surface_test\n" + strings.Replace(demo.source(index, language), "import (", "import (\n\"testing\"", 1)
				source = strings.ReplaceAll(source, "DialogExample", name)
				if index == 2 {
					source += fmt.Sprintf(`
func TestDialogCopyForm%d(t *testing.T) {
 m := %s
 tt := ui.NewTester(m.View, 820, 680)
 tt.SetLocale(%q)
 if err := tt.Click(%q); err != nil { t.Fatal(err) }
 checkBusy := func(want bool) {
    t.Helper()
    submit, ok := tt.AccessByRole(ui.RoleButton, %q)
    if !ok || submit.Busy != want || submit.Disabled != want {
        t.Fatalf("submit busy=%%t disabled=%%t found=%%t, want busy and disabled=%%t", submit.Busy, submit.Disabled, ok, want)
    }
 }
 checkBusy(%t)
 m.Busy = !m.Busy
 tt.Frame()
 checkBusy(%t)
}
`, number, init, language, dialogCopy(language, "Open"), dialogCopy(language, "Submit"), demo.Busy, !demo.Busy)
				}
				source += fmt.Sprintf(`
func TestDialogCopy%d(t *testing.T) {
 m := %s
 tt := ui.NewTester(m.View, 820, 680)
 tt.SetLocale(%q)
 if err := tt.Click(%q); err != nil { t.Fatal(err) }
 if !m.Open { t.Fatal("did not open") }
 tt.Key(0, ui.KeyEscape)
 if m.Open || m.Confirmed { t.Fatal("dismissal submitted an action") }
}
`, number, init, language, dialogCopy(language, "Open"))
				file := filepath.Join(dir, fmt.Sprintf("dialog_%d_test.go", number))
				if err := os.WriteFile(file, []byte(source), 0600); err != nil {
					t.Fatal(err)
				}
				// Imports stay with each consumer so missing/unused imports cannot be
				// supplied or hidden by another form, while one compiler runs the batch.
				replacements[filepath.Join(root, "tests", "surface", filepath.Base(file))] = file
			}
		}
	}
	overlay, err := json.Marshal(map[string]any{"Replace": replacements})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "overlay.json")
	if err := os.WriteFile(path, overlay, 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "test", "-overlay="+path, "./tests/surface", "-run", "^TestDialogCopy", "-count=1")
	cmd.Dir = root
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("independent dialog consumers: %v\n%s", err, output)
	}
}

func TestDialogNestedClosePaths(t *testing.T) {
	for _, closeBy := range []string{"cancel", "submit", "escape", "header", "backdrop", "host"} {
		t.Run(closeBy, func(t *testing.T) {
			d := &dialogDemo{}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				renderDialog(c, 5, d, false)
			}, 820, 680)
			mustClick(t, tt, dialogCopy("zh-Hans", "Open"))
			mustClick(t, tt, dialogCopy("zh-Hans", "OpenChild"))
			if closeBy == "host" {
				// Hosts may intentionally discard the parent while the child is open.
				d.Open = false
				tt.Frame()
			} else {
				mustClick(t, tt, dialogCopy("zh-Hans", "Back"))
				if !d.Open || d.Child || !tt.Focused(dialogCopy("zh-Hans", "OpenChild")) {
					t.Fatal("child did not return focus")
				}
				switch closeBy {
				case "cancel":
					mustClick(t, tt, dialogCopy("zh-Hans", "Cancel"))
				case "submit":
					mustClick(t, tt, dialogCopy("zh-Hans", "Continue"))
				case "escape":
					tt.Key(0, ui.KeyEscape)
				case "header":
					mustClick(t, tt, "关闭对话框")
				case "backdrop":
					tt.ClickAt(2, 2)
				}
			}
			if d.Open || d.Child || d.Confirmed != (closeBy == "submit") {
				t.Fatal("close changed intent or retained child")
			}
			mustClick(t, tt, dialogCopy("zh-Hans", "Open"))
			if d.Child {
				t.Fatal("reopening parent resurrected child")
			}
			if _, ok := tt.AccessByRole(ui.RoleDialog, dialogCopy("zh-Hans", "ChildTitle")); ok {
				t.Fatal("child remains mounted")
			}
			mustClick(t, tt, dialogCopy("zh-Hans", "OpenChild"))
			tt.Key(0, ui.KeyEscape)
			if !d.Open || !tt.Focused(dialogCopy("zh-Hans", "OpenChild")) {
				t.Fatal("second child cycle lost focus")
			}
		})
	}
}

func TestDialogSettingsUpdateSourceAndPreview(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Dialog-01")
	tt := ui.NewTester(s.View, 1280, 900)
	mustClick(t, tt, "360")
	mustClick(t, tt, dialogCopy("zh-Hans", "Footerless"))
	d := &s.Dialogs.Forms[0]
	if !strings.Contains(d.source(0, "zh-Hans"), "Width: 360") {
		t.Fatal("source ignored selected width")
	}
	mustClick(t, tt, dialogCopy("zh-Hans", "Open"))
	panel, ok := tt.AccessByRole(ui.RoleDialog, dialogOptions(0, "zh-Hans", 0).Title)
	if !ok || panel.Bounds.W != 360 {
		t.Fatalf("width not applied: %+v", panel)
	}
	tt.Key(0, ui.KeyEscape)
	s.RestoreBrowserLocation("#components/Dialog-03")
	tt.Frame()
	mustClick(t, tt, "640")
	mustClick(t, tt, dialogCopy("zh-Hans", "Busy"))
	d = &s.Dialogs.Forms[2]
	source := d.source(2, "en")
	if !strings.Contains(source, "Width: 640") || !strings.Contains(source, "Busy: true") {
		t.Fatal("source ignored form settings")
	}
	mustClick(t, tt, dialogCopy("zh-Hans", "Open"))
	panel, _ = tt.AccessByRole(ui.RoleDialog, dialogOptions(2, "zh-Hans", 0).Title)
	submit, ok := tt.AccessByRole(ui.RoleButton, dialogCopy("zh-Hans", "Submit"))
	if panel.Bounds.W != 640 || !ok || !submit.Busy || !submit.Disabled {
		t.Fatal("form preview ignored settings")
	}
}
