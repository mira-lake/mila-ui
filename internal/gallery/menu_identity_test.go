package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestIdentityMenuGallerySelectionAndIsolation(t *testing.T) {
	s := New()
	defer s.Close()
	d := &s.IdentityMenus.Forms[1]
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Padding(20)).Children(func() { renderIdentityMenu(1, d) })
	}, 500, 500)
	if err := tt.Click(identityMenuCopy("zh-Hans", "AccountActions")); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Sam Rivera"); err != nil {
		t.Fatal(err)
	}
	s.IdentityMenus.Previews[1].init()
	s.IdentityMenus.Forms[0].init()
	if d.AccountID.Peek() != "sam" || s.IdentityMenus.Previews[1].AccountID.Peek() != "" || s.IdentityMenus.Forms[0].AccountID.Peek() != "" {
		t.Fatal("identity selection leaked")
	}
	mustClick(t, tt, identityMenuCopy("zh-Hans", "AccountActions"))
	d.AccountID.Set("lin")
	tt.Frame()
	for _, item := range []struct {
		name     string
		selected bool
	}{{"Sam Rivera", false}, {"Lin Chen", true}} {
		opt, ok := tt.AccessByRole(ui.RoleMenuItemRadio, item.name)
		if !ok || opt.Checked != item.selected {
			t.Fatalf("controlled account did not update %q: %+v", item.name, opt)
		}
	}
	tt.Key(0, ui.KeyEscape)
	for index := range identityMenuIDs {
		wantCode := "Menu-09"
		if index == 1 {
			wantCode = "Menu-10"
		}
		want := compiledExample(wantCode)
		for _, language := range []string{"zh-Hans", "en"} {
			s.locale = language
			detail := s.identityMenuSections(index)
			code := detail.resolveCode()
			if detail.BuildCode != nil || code != want {
				t.Fatalf("%s (%s) expected static compiled example, dynamic=%v", wantCode, language, detail.BuildCode != nil)
			}
			if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc view(){\n"+code+"\n}", 0); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(code, "TriggerIdentity") || !strings.Contains(code, "HeaderIdentity") {
				t.Fatal("identity missing from usage")
			}
		}
		e, ok := lookupCatalogKeyForTest(identityMenuIDs[index])
		if !ok || navigationGroup(e) == pendingGroup {
			t.Fatal("unregistered identity menu")
		}
	}
}

func TestWorkspaceMenuCopiedIconUsageCompiles(t *testing.T) {
	dir := t.TempDir()
	src := fmt.Sprintf(`package example

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func workspaceMenu(model *struct{ Open *ui.Signal[bool] }, onAction func(string)) {
%s
}
`, compiledExample("Menu-09"))
	file := filepath.Join(dir, "workspace.go")
	if err := os.WriteFile(file, []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	if output, err := exec.Command("go", "test", "-count=1", file).CombinedOutput(); err != nil {
		t.Fatalf("copied workspace menu example failed to compile: %v\n%s", err, output)
	}
}

func TestDescriptiveMenuUsageAndOriginalAction(t *testing.T) {
	s := New()
	defer s.Close()
	d := &s.DescriptiveMenus.Form
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Padding(20)).Children(func() { renderDescriptiveMenu(d) })
	}, 500, 500)
	if err := tt.Click(descriptiveMenuCopy("zh-Hans", "Add")); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click(descriptiveMenuCopy("zh-Hans", "Plan")); err != nil {
		t.Fatal(err)
	}
	s.DescriptiveMenus.Preview.init()
	if d.Last.Peek() != "plan" || s.DescriptiveMenus.Preview.Last.Peek() != "" {
		t.Fatal("descriptive menu action leaked")
	}
	want := compiledExample("Menu-11")
	for _, language := range []string{"zh-Hans", "en"} {
		s.locale = language
		detail := s.descriptiveMenuSections()
		code := detail.resolveCode()
		if detail.BuildCode != nil || code != want {
			t.Fatalf("Menu-11 (%s) expected static compiled example, dynamic=%v", language, detail.BuildCode != nil)
		}
		if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc view(){\n"+code+"\n}", 0); err != nil {
			t.Fatal(err)
		}
	}
}
