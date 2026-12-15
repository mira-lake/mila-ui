package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"slices"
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
			s.PreviewCommit = "test-revision"
			s.RestoreBrowserLocation("#components/" + entry.Code)
			tt := newGalleryTester(t, s.View, float32(width), 844)
			if index == 3 {
				mustClick(t, tt, breadcrumbCopy("zh-Hans", "Components"))
				mustClick(t, tt, breadcrumbCopy("zh-Hans", "Source"))
			} else if index == 4 {
				mustClick(t, tt, "更多层级")
				mustClick(t, tt, breadcrumbCopy("zh-Hans", "Workspace"))
			} else {
				mustClick(t, tt, breadcrumbCopy("zh-Hans", "Home"))
			}
			if len(tt.OpenedURLs()) != 1 {
				t.Fatal("gallery replaced real navigation")
			}
			if index >= 3 {
				trigger, destination := breadcrumbCopy("zh-Hans", "Components"), breadcrumbCopy("zh-Hans", "Themes")
				if index == 4 {
					trigger, destination = "更多层级", breadcrumbCopy("zh-Hans", "Design")
				}
				mustClick(t, tt, trigger)
				mustClick(t, tt, destination)
				want := []string{repositoryURL + "/tree/test-revision/ui", repositoryURL + "/blob/test-revision/ui/theme/theme.go"}
				if index == 4 {
					want[0] = repositoryURL + "/tree/test-revision"
				}
				if got := tt.OpenedURLs(); !slices.Equal(got, want) {
					t.Errorf("%s source destinations: got %v, want %v", entry.Code, got, want)
				}
			}
			opened := len(tt.OpenedURLs())
			mustClick(t, tt, breadcrumbCopy("zh-Hans", "Disabled"))
			if !s.Breadcrumbs.Forms[index].disabled().Peek() || s.Breadcrumbs.Previews[index].disabled().Peek() || s.Breadcrumbs.Forms[(index+1)%5].disabled().Peek() {
				t.Fatal("settings crossed instance owners")
			}
			mustClick(t, tt, breadcrumbCopy("zh-Hans", "Home"))
			if len(tt.OpenedURLs()) != opened {
				t.Fatal("disabled gallery navigated")
			}
			tt.Close()
			s.Close()
		}
		s := New()
		want := compiledExample(entry.Code)
		for _, language := range []string{"zh-Hans", "en"} {
			s.locale = language
			for _, disabled := range []bool{false, true} {
				s.Breadcrumbs.Forms[index].disabled().Set(disabled)
				detail := s.breadcrumbSections(index)
				if detail.BuildCode != nil || detail.resolveCode() != want {
					t.Fatalf("%s snippet drifted (lang=%s disabled=%t dynamic=%v)", entry.Code, language, disabled, detail.BuildCode != nil)
				}
			}
		}
		s.Close()
		if _, err := parser.ParseFile(token.NewFileSet(), "usage.go", "package example\nfunc view(){\n"+want+"\n}", 0); err != nil {
			t.Fatal(err)
		}
	}
}
