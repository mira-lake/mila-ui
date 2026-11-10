package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestButtonFormsHaveDistinctRoutesAndMatchingDocuments(t *testing.T) {
	forms := []string{"button", "button-icon-text", "button-icon", "button-toggle", "button-mode", "button-menu", "button-split", "button-loading", "button-motion"}
	firstAction := map[string]string{"button": "保存", "button-icon-text": "添加项目", "button-icon": "复制示例", "button-toggle": "Fast", "button-mode": "Plan, switch to Build", "button-menu": "操作", "button-split": "导出", "button-loading": "提交", "button-motion": "转动图标"}
	for _, id := range forms {
		entry, ok := LookupCatalogID(id)
		if !ok || entry.Legacy || entry.NavigationModule != "按钮与动作" || entry.sections == nil || !entry.LivePreview {
			t.Fatalf("missing explicit form: %s", id)
		}
		for _, width := range []int{1440, 390} {
			for _, dark := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%d/%v", id, width, dark), func(t *testing.T) {
					s := New()
					defer s.Close()
					s.ComponentsOnly, s.Dark = true, dark
					s.RestoreBrowserLocation("#components/" + id)
					tt := ui.NewTester(s.View, width, 844)
					if !tt.HasText(entry.Name) {
						t.Fatal("new component title missing")
					}
					action, found := tt.Access(firstAction[id])
					if !found || action.Bounds.H < 28 {
						t.Fatal("first viewport has no real component")
					}
					if action.Bounds.X < 0 || action.Bounds.X+action.Bounds.W > float32(width)+1 || action.Bounds.Y+action.Bounds.H > 844 {
						t.Fatalf("first specimen is not visible: %+v", action.Bounds)
					}

					sections := s.documentSections()
					for _, section := range sections {
						if width < 1200 {
							mustClick(t, tt, "本页目录")
						}
						mustClick(t, tt, "跳转到"+section.Title)
						tt.Frame()
						tt.Frame()
					}
				})
			}
		}
	}
	for _, id := range []string{"faces", "sizes", "disabled", "leading", "trailing", "icon", "toggle", "star", "mode", "menu", "icon-menu", "split", "loading-text", "loading-replace", "loading-icon", "motion", "motion-toggle"} {
		snippet := buttonCode(id)
		if snippet == "" {
			t.Fatal("missing usage: " + id)
		}
		if _, err := parser.ParseFile(token.NewFileSet(), "button-example.go", "package example\nfunc view(c *ui.Context) {\n"+snippet+"\n}", 0); err != nil {
			t.Fatalf("invalid usage %s: %v", id, err)
		}
	}
	if !catalogEntry(1).Legacy || catalogEntry(1).ID != "buttons-actions" {
		t.Fatal("original numeric route was replaced")
	}
}

func TestButtonCardAndDocumentStateAreIndependent(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/button-mode")
	tt := ui.NewTester(s.View, 1440, 844)
	mustClick(t, tt, "Plan, switch to Build")
	state := buttonExampleState(&s.ButtonFamily.Examples, "button-plan-build")
	if !state.Build || s.Mode != "" {
		t.Fatal("document mode did not switch in place")
	}
	s.Mode = "catalog"
	s.Query = "模式切换按钮"
	tt.Frame()
	if state := buttonExampleState(&s.ButtonFamily.Previews, "button-mode"); state.Build {
		t.Fatal("document mode leaked into card")
	}
	mustClick(t, tt, "Plan, switch to Build")
	if s.Mode != "catalog" || !strings.Contains(s.Query, "模式") {
		t.Fatal("card control navigated away")
	}
	s.RestoreBrowserLocation("#components/button-mode")
	tt.Frame()
	if !state.Build {
		t.Fatal("returning discarded document state")
	}
}

func TestLoadingSpecimensKeepContentWidthWhenBusy(t *testing.T) {
	for _, width := range []int{1440, 390} {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d/%v", width, dark), func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly, s.Dark = true, dark
				s.RestoreBrowserLocation("#components/button-loading")
				tt := ui.NewTester(s.View, width, 844)
				before, ok := tt.AccessByRole(ui.RoleButton, "提交")
				if !ok || before.Bounds.W < 60 || before.Bounds.W > 120 {
					t.Fatalf("text loading specimen stretched beyond its content: %+v", before.Bounds)
				}
				mustClick(t, tt, "提交")
				after, _ := tt.AccessByRole(ui.RoleButton, "提交")
				if !after.Busy || before.Bounds.W != after.Bounds.W {
					t.Fatal("loading changed the specimen width")
				}
			})
		}
	}
}
