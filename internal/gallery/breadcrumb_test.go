package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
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
			clickBreadcrumbLink := func(label string) {
				t.Helper()
				for _, node := range tt.AccessAll() {
					if node.Name == label && node.Role == ui.RoleLink && node.Bounds.W > 0 {
						tt.ClickAt(node.Bounds.Center())
						return
					}
				}
				t.Fatalf("missing breadcrumb link %q", label)
			}
			clickBreadcrumbMenu := func(label string) {
				t.Helper()
				for _, node := range tt.AccessAll() {
					if node.Name == label && node.HasPopup == ui.PopupMenu && node.Bounds.W > 0 {
						tt.ClickAt(node.Bounds.Center())
						return
					}
				}
				t.Fatalf("missing breadcrumb menu trigger %q", label)
			}
			if index == 0 {
				clickBreadcrumbLink(breadcrumbCopy("zh-Hans", "Components"))
				if !tt.HasText("/components") {
					t.Fatalf("Breadcrumb-01 missing local location feedback after clicking Components: %v", tt.Texts())
				}
				clickBreadcrumbLink(breadcrumbCopy("zh-Hans", "Home"))
				if len(tt.OpenedURLs()) != 0 {
					t.Fatalf("Breadcrumb-01 opened external URLs instead of local demo router: %v", tt.OpenedURLs())
				}
				if !tt.HasText("（/）") && !tt.HasText("(/)") {
					t.Fatalf("Breadcrumb-01 missing home path feedback after clicking Home: %v", tt.Texts())
				}
				mustClick(t, tt, breadcrumbCopy("zh-Hans", "ResetPath"))
				if !tt.HasText("/components/breadcrumb") {
					t.Fatalf("Breadcrumb-01 reset did not return to /components/breadcrumb: %v", tt.Texts())
				}
			} else if index == 3 {
				clickBreadcrumbMenu(breadcrumbCopy("zh-Hans", "Components"))
				mustClick(t, tt, breadcrumbCopy("zh-Hans", "Source"))
			} else if index == 4 {
				mustClick(t, tt, "更多层级")
				mustClick(t, tt, breadcrumbCopy("zh-Hans", "Workspace"))
			} else {
				clickBreadcrumbLink(breadcrumbCopy("zh-Hans", "Home"))
			}
			if index != 0 && len(tt.OpenedURLs()) != 1 {
				t.Fatal("gallery replaced real navigation")
			}
			if index >= 3 {
				if index == 3 {
					clickBreadcrumbMenu(breadcrumbCopy("zh-Hans", "Components"))
					mustClick(t, tt, breadcrumbCopy("zh-Hans", "Themes"))
				} else {
					mustClick(t, tt, "更多层级")
					mustClick(t, tt, breadcrumbCopy("zh-Hans", "Design"))
				}
				want := []string{repositoryURL + "/tree/test-revision/ui", repositoryURL + "/blob/test-revision/ui/theme/theme.go"}
				if index == 4 {
					want[0] = repositoryURL + "/tree/test-revision"
					mustClick(t, tt, "更多层级")
					mustClick(t, tt, breadcrumbCopy("zh-Hans", "Source"))
					want = append(want, repositoryURL+"/tree/test-revision/ui")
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
			clickBreadcrumbLink(breadcrumbCopy("zh-Hans", "Home"))
			if index == 0 && !tt.HasText("/components/breadcrumb") {
				t.Fatalf("disabled Breadcrumb-01 navigated away from /components/breadcrumb: %v", tt.Texts())
			}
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

func TestBreadcrumbCollapsedCopyMatchesEnglishDestinations(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Breadcrumb-05")
	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.SetLocale("en")
	mustClick(t, tt, "Copy: Breadcrumb-05 · Go")
	code := tt.Clipboard()
	if code != compiledExample("Breadcrumb-05") {
		t.Fatal("copied code differs from the compiled example")
	}
	for _, item := range breadcrumbItems(4, "en", "main")[1:4] {
		if !strings.Contains(code, fmt.Sprintf("Label: %q, URL: %q", item.Label, item.URL)) {
			t.Errorf("missing destination for %q in copied code", item.ID)
		}
	}
}
