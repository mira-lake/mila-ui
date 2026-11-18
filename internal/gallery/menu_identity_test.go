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

	"github.com/egoist/mygo/ui"
)

func TestIdentityMenuGallerySelectionAndIsolation(t *testing.T) {
	s := New()
	defer s.Close()
	d := &s.IdentityMenus.Forms[1]
	tt := ui.NewTester(func(c *ui.Context) { ui.Column(c).Padding(20).Children(func() { renderIdentityMenu(c, 1, d) }) }, 500, 500)
	if err := tt.Click(identityMenuCopy("zh-Hans", "AccountActions")); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Sam Rivera"); err != nil {
		t.Fatal(err)
	}
	if d.AccountID != "sam" || s.IdentityMenus.Previews[1].AccountID != "" || s.IdentityMenus.Forms[0].AccountID != "" {
		t.Fatal("identity selection leaked")
	}
	for index := range identityMenuIDs {
		for _, language := range []string{"zh-Hans", "en"} {
			code := identityMenuCode(language, index, d)
			if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc view(c *ui.Context){\n"+code+"\n}", 0); err != nil {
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
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
)

func workspaceMenu%d(c *ui.Context, model *struct{ Open bool }, requestedAction func(string)) {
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
	tt := ui.NewTester(func(c *ui.Context) { ui.Column(c).Padding(20).Children(func() { renderDescriptiveMenu(c, d) }) }, 500, 500)
	if err := tt.Click(descriptiveMenuCopy("zh-Hans", "Add")); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click(descriptiveMenuCopy("zh-Hans", "Plan")); err != nil {
		t.Fatal(err)
	}
	if d.Last != "plan" || s.DescriptiveMenus.Preview.Last != "" {
		t.Fatal("descriptive menu action leaked")
	}
	for _, language := range []string{"zh-Hans", "en"} {
		code := descriptiveMenuCode(language)
		if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc view(c *ui.Context){\n"+code+"\n}", 0); err != nil {
			t.Fatal(err)
		}
	}
}
