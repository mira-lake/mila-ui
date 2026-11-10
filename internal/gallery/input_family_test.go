package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestInputFamilyRoutesVisibleControlsAndMatchingUsage(t *testing.T) {
	cases := []struct{ id, label string }{
		{"input-text", "项目名称"}, {"input-icon", "按名称搜索"}, {"input-prefix", "金额（美元）"}, {"input-affixes", "金额（人民币）"},
		{"input-placeholder", "新的 API Key"}, {"input-label-help", "项目名称"}, {"input-tooltip", "补充提示示例"}, {"input-password", "本地密码"},
		{"input-appearance", "输入示例"}, {"input-segments", "区号"}, {"input-action", "提交内容"}, {"input-select", "详细地址"}, {"input-loading", "搜索内容"},
		{"input-code", "数字验证码第1位"}, {"input-number", "Increase"},
	}
	for _, item := range cases {
		entry, ok := LookupCatalogID(item.id)
		if !ok || entry.Legacy || entry.sections == nil || entry.Doc != "docs/inputs.md" {
			t.Fatal("missing discoverable form: " + item.id)
		}
		for _, width := range []int{1440, 390} {
			for _, dark := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%d/%v", item.id, width, dark), func(t *testing.T) {
					s := New()
					defer s.Close()
					s.ComponentsOnly, s.Dark = true, dark
					s.RestoreBrowserLocation("#components/" + item.id)
					tt := ui.NewTester(s.View, width, 844)
					role := ui.RoleTextField
					if item.id == "input-number" {
						role = ui.RoleButton
					}
					control, ok := tt.AccessByRole(role, item.label)
					if !ok || control.Bounds.H < 20 || control.Bounds.W <= 0 || control.Bounds.X < 0 || control.Bounds.X+control.Bounds.W > float32(width)+1 || control.Bounds.Y+control.Bounds.H > 844 {
						t.Fatalf("first field not visible: %s %+v", item.label, control.Bounds)
					}
					for _, section := range s.documentSections() {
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
		for _, spec := range inputSpecs(item.id) {
			d := inputExampleState(new(map[string]*inputExample), spec.ID)
			source := "package example\nfunc view(c *ui.Context) {\n" + inputCode(spec.ID, d) + "\n}"
			if _, err := parser.ParseFile(token.NewFileSet(), "input-example.go", source, 0); err != nil {
				t.Fatalf("usage %s: %v", spec.ID, err)
			}
		}
	}
}

func TestInputDocumentSettingsAndCardDraftsStayIndependent(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/input-prefix")
	tt := ui.NewTester(s.View, 1440, 844)
	mustClick(t, tt, "金额（美元）")
	tt.Type("123")
	d := inputExampleState(&s.InputFamily.Examples, "prefix")
	if d.Value != "123" {
		t.Fatalf("draft contains decoration: %q", d.Value)
	}
	mustClick(t, tt, "只读此示例")
	input, _ := tt.Access("金额（美元）")
	if !input.ReadOnly || d.Value != "123" {
		t.Fatal("readonly changed the current draft")
	}
	if !strings.Contains(inputCode("prefix", d), "ReadOnly: true") {
		t.Fatal("usage does not match current setting")
	}
	s.Mode = "catalog"
	s.Query = "文字前缀输入框"
	tt.Frame()
	if card := inputExampleState(&s.InputFamily.Previews, "input-prefix"); card.Value != "" {
		t.Fatal("document draft leaked into directory card")
	}
	mustClick(t, tt, "金额（美元）")
	tt.Type("9")
	if s.Mode != "catalog" || d.Value != "123" {
		t.Fatal("card editing navigated or changed document")
	}
	s.RestoreBrowserLocation("#components/input-prefix")
	tt.Frame()
	if d.Value != "123" || !d.ReadOnly {
		t.Fatal("returning lost the original field state")
	}
}
