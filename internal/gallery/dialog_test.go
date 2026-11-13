package gallery

import (
	"fmt"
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
	s.RestoreBrowserLocation("#components/module/dialog")
	tt.Frame()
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
	var source strings.Builder
	source.WriteString("package input_test\n")
	// Separate renamed consumers allow one compiler invocation for every form/locale.
	imports := `import ("fmt"; "strings"; "testing"; "github.com/egoist/mygo/ui"; "github.com/mira-lake/mila-ui/ui/button"; "github.com/mira-lake/mila-ui/ui/icons"; "github.com/mira-lake/mila-ui/ui/input"; "github.com/mira-lake/mila-ui/ui/surface"; "github.com/mira-lake/mila-ui/ui/theme")` + "\n"
	source.WriteString(imports)
	for index := range dialogIDs {
		for l, lang := range []string{"zh-Hans", "en"} {
			d := dialogDemo{}
			snippet := d.source(index, lang)
			snippet = snippet[strings.Index(snippet, "// Keep one instance"):]
			snippet = strings.ReplaceAll(snippet, "DialogExample", fmt.Sprintf("DialogExample%d%d", index, l))
			source.WriteString(snippet + "\n")
			fmt.Fprintf(&source, "func TestDialogCopy%d%d(t *testing.T){m:=DialogExample%d%d{};tt:=ui.NewTester(m.View,390,680);tt.SetLocale(%q);if err:=tt.Click(%q);err!=nil{t.Fatal(err)};tt.Key(0,ui.KeyEscape);if m.Open{t.Fatal(\"did not dismiss\")}}\n", index, l, index, l, lang, dialogCopy(lang, "Open"))
		}
	}
	testCopiedUsage(t, source.String(), "TestDialogCopy.*")
}
