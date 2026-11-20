package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestInformationListCatalogAndNativeRoutes(t *testing.T) {
	for index, id := range listIDs {
		code := fmt.Sprintf("List-%02d", index+1)
		if index == 3 {
			code = "Timeline-01"
		}
		e, ok := LookupCatalogCode(code)
		if !ok || e.ID != id || e.Index != 500+index {
			t.Fatalf("registration: %+v", e)
		}
		for _, language := range []string{"zh-Hans", "en"} {
			d := listDemo{}
			source := listSource(index, language, &d)
			if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\n"+source, parser.AllErrors); err != nil {
				t.Fatal(err)
			}
			d.Disabled = true
			d.Wide = true
			if source = listSource(index, language, &d); !strings.Contains(source, "Disabled: true") || strings.Contains(source, "MaxWidth(380)") {
				t.Fatal("usage did not follow settings")
			}
			if dir := os.Getenv("MILA_LIST_USAGE"); dir != "" {
				imports := "\"github.com/egoist/mygo/ui\"\n\"github.com/mira-lake/mila-ui/ui/list\"\n\"github.com/mira-lake/mila-ui/ui/icons\"\n"
				if index == 1 || index == 3 {
					imports += "\"github.com/mira-lake/mila-ui/ui/button\"\n"
				}
				if index == 1 || index == 3 {
					imports += "\"github.com/mira-lake/mila-ui/ui/theme\"\n"
				}
				dir = filepath.Join(dir, fmt.Sprintf("form%d_%s", index, strings.ReplaceAll(language, "-", "")))
				if err := os.MkdirAll(dir, 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "example.go"), []byte("package example\nimport (\n"+imports+")\n"+source), 0644); err != nil {
					t.Fatal(err)
				}
			}
			for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
				for _, width := range []int{390, 1280} {
					if mode == theme.AppearanceBlack && width == 390 {
						continue
					}
					t.Run(fmt.Sprintf("%s/%s/%s/%d", code, language, mode, width), func(t *testing.T) {
						s := New()
						defer s.Close()
						s.ComponentsOnly = true
						s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
						s.RestoreBrowserLocation("#components/" + code)
						tt := ui.NewTester(s.View, width, 900)
						tt.SetLocale(language)
						tt.Advance(time.Second)
						if !tt.HasText(code) {
							t.Fatal("missing code")
						}
						name, ok := tt.AccessByRole(ui.RoleButton, listCopy(language, "Name0"))
						if !ok || name.Bounds.W < 40 || name.Bounds.Y > 600 || name.Bounds.X+name.Bounds.W > float32(width) {
							t.Fatalf("first viewport title: %+v", name)
						}
						if dir := os.Getenv("MILA_EVIDENCE"); dir != "" {
							if err := os.MkdirAll(dir, 0755); err != nil {
								t.Fatal(err)
							}
							shot(t, tt, fmt.Sprintf("%s-%s-%d-%s", code, language, width, mode))
						}
					})
				}
			}
		}
	}
}

func TestInformationListWindowAndIndependentInstances(t *testing.T) {
	s := New()
	defer s.Close()
	d := &s.Lists.Forms[2]
	tt := ui.NewTester(func(c *ui.Context) { renderInformationList(c, 2, d, false) }, 390, 420)
	tt.SetLocale("en")
	if _, ok := tt.Find(listCopy("en", "Name7")); ok {
		t.Fatal("hidden record exposed")
	}
	mustClick(t, tt, "3 more")
	if !d.Expanded {
		t.Fatal("expansion failed")
	}
	mustClick(t, tt, "Show less")
	if d.Expanded {
		t.Fatal("collapse failed")
	}
	if s.Lists.Modules[2].Expanded || s.Lists.Previews[2].Expanded {
		t.Fatal("instances shared expansion")
	}
	// Actions and names are separate native targets.
	a := &s.Lists.Forms[1]
	tt = ui.NewTester(func(c *ui.Context) { renderInformationList(c, 1, a, false) }, 390, 220)
	tt.SetLocale("en")
	mustClick(t, tt, "Pin item · Design notes")
	if a.Pinned != "item-0" || a.Selected != "" || a.Activated != "" {
		t.Fatal("pin leaked into selection/activation")
	}
	name, _ := tt.AccessByRole(ui.RoleButton, "Design notes")
	tt.ClickAt(name.Bounds.X+name.Bounds.W/2, name.Bounds.Y+name.Bounds.H/2)
	if a.Activated != "item-0" || a.Selected != "" {
		t.Fatal("primary action was not independent")
	}
	if dir := os.Getenv("MILA_EVIDENCE"); dir != "" {
		if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("Native MyGo Tester list/timeline evidence at narrow/wide widths, in English/Chinese and both themes. This is native rendering/input evidence; Web artifacts and user acceptance are separate.\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestInformationListActionKeysOnRoutes(t *testing.T) {
	for _, form := range []struct {
		index int
		code  string
	}{{1, "List-02"}, {3, "Timeline-01"}} {
		t.Run(form.code, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + form.code)
			d := &s.Lists.Forms[form.index]
			d.Selected = "item-1"
			tt := ui.NewTester(s.View, 1280, 900)
			tt.SetLocale("en")
			tt.Advance(time.Second)
			mustClick(t, tt, "Pin item · Design notes")
			for _, step := range []struct {
				key  ui.Key
				want string
			}{{ui.KeyEnter, ""}, {ui.KeySpace, "item-0"}} {
				tt.Key(0, step.key)
				if d.Pinned != step.want || d.Selected != "item-1" || d.Activated != "" {
					t.Fatalf("key %v leaked or missed action: pinned=%q selected=%q activated=%q", step.key, d.Pinned, d.Selected, d.Activated)
				}
			}
		})
	}
}
