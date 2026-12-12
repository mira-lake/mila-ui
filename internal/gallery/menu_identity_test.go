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
		for _, language := range []string{"zh-Hans", "en"} {
			code := identityMenuCode(language, index, d)
			if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc view(){\n"+code+"\n}", 0); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(code, "TriggerIdentity") || !strings.Contains(code, "HeaderIdentity") {
				t.Fatal("identity missing from usage")
			}
		}
		e, ok := LookupCatalogID(identityMenuIDs[index])
		if !ok || navigationGroup(e) == pendingGroup {
			t.Fatal("unregistered identity menu")
		}
	}
}

func TestWorkspaceMenuCopiedIconUsageCompiles(t *testing.T) {
	dir := t.TempDir()
	files := []string{"test", "-count=1"}
	for index, language := range []string{"zh-Hans", "en"} {
		src := fmt.Sprintf(`package example

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
)

func workspaceMenu%d(model *struct{ Open *ui.Signal[bool] }, requestedAction func(string)) {
%s
}
`, index, identityMenuCode(language, 0, &identityMenuDemo{}))
		file := filepath.Join(dir, language+".go")
		if err := os.WriteFile(file, []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	if output, err := exec.Command("go", files...).CombinedOutput(); err != nil {
		t.Fatalf("copied workspace menu examples failed to compile: %v\n%s", err, output)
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
	for _, language := range []string{"zh-Hans", "en"} {
		code := descriptiveMenuCode(language)
		if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc view(){\n"+code+"\n}", 0); err != nil {
			t.Fatal(err)
		}
	}
}
