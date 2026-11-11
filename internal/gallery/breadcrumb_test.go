package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"
)

func TestBreadcrumbGalleryFormsSettingsAndUsage(t *testing.T) {
	for index, id := range breadcrumbIDs {
		entry, ok := LookupCatalogID(id)
		if !ok || entry.Index != 163+index || entry.Code != fmt.Sprintf("Breadcrumb-%02d", index+1) || entry.Legacy || navigationGroup(entry) == pendingGroup {
			t.Fatalf("registration: %+v", entry)
		}
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + entry.Code)
			tt := ui.NewTester(s.View, width, 844)
			if index == 3 {
				mustClick(t, tt, breadcrumbCopy("zh-Hans", "Components"))
				mustClick(t, tt, breadcrumbCopy("zh-Hans", "Documentation"))
			} else if index == 4 {
				mustClick(t, tt, "更多层级")
				mustClick(t, tt, breadcrumbCopy("zh-Hans", "Workspace"))
			} else {
				mustClick(t, tt, breadcrumbCopy("zh-Hans", "Home"))
			}
			if len(tt.OpenedURLs()) != 1 {
				t.Fatal("gallery replaced real navigation")
			}
			mustClick(t, tt, breadcrumbCopy("zh-Hans", "Disabled"))
			if !s.Breadcrumbs.Forms[index].Disabled || s.Breadcrumbs.Previews[index].Disabled || s.Breadcrumbs.Forms[(index+1)%5].Disabled {
				t.Fatal("settings crossed instance owners")
			}
			mustClick(t, tt, breadcrumbCopy("zh-Hans", "Home"))
			if len(tt.OpenedURLs()) != 1 {
				t.Fatal("disabled gallery navigated")
			}
			s.Close()
		}
		d := breadcrumbDemo{}
		for _, language := range []string{"zh-Hans", "en"} {
			for _, disabled := range []bool{false, true} {
				d.Disabled = disabled
				code := breadcrumbCode(index, &d, language)
				if !strings.Contains(code, "Disabled: "+strconv.FormatBool(disabled)) {
					t.Fatal("usage does not match preview")
				}
				if _, err := parser.ParseFile(token.NewFileSet(), "usage.go", "package example\nfunc view(c *ui.Context){\n"+code+"\n}", 0); err != nil {
					t.Fatal(err)
				}
				if allocs := testing.AllocsPerRun(100, func() { breadcrumbCode(index, &d, language) }); allocs != 0 {
					t.Fatal("unchanged code regenerates")
				}
			}
		}
	}
}
