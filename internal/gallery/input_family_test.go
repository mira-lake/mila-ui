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
		{"input-text", "项目名称"}, {"input-icon", "按名称搜索"}, {"input-prefix", "金额（美元）"}, {"input-affixes", "每月预算（人民币）"},
		{"input-placeholder", "项目名称"}, {"input-label-help", "项目名称"}, {"input-tooltip", "补充提示示例"}, {"input-password", "本地密码"},
		{"input-appearance", "输入示例"}, {"input-segments", "区号"}, {"input-action", "提交内容"}, {"input-select", "详细地址"}, {"input-loading", "搜索内容"},
		{"input-code", "数字验证码第1位"}, {"input-number", "增加"},
		{"textarea-fixed", "多行正文"}, {"textarea-auto", "多行正文"},
	}
	for _, item := range cases {
		entry, ok := LookupCatalogID(item.id)
		topic := "input"
		if strings.HasPrefix(item.id, "textarea-") {
			topic = "textarea"
		}
		if !ok || entry.Legacy || entry.sections == nil || entry.Topic != topic {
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
					detail, reading, isReading := s.activeDocumentContent()
					if outline := documentOutline(detail, reading, isReading); len(outline) > 1 {
						for _, section := range outline {
							if width < 1200 {
								mustClick(t, tt, "本页目录")
							}
							mustClick(t, tt, "跳转到"+section.Title)
							tt.Frame()
							tt.Frame()
						}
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
	mustClick(t, tt, "设为只读")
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

func TestInputCodeGalleryCompositionAndPasteKeepOriginalDraft(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/input-code")
	tt := ui.NewTester(s.View, 390, 844)
	d := inputExampleState(&s.InputFamily.Examples, "code-digits")
	mustClick(t, tt, "数字验证码第1位")
	tt.Type("4")
	tt.Compose("a", 1)
	tt.Key(0, ui.KeyBackspace)
	if d.Code.Value() != "4" || !tt.Focused("数字验证码第2位") {
		t.Fatal("real gallery caller cleared a neighboring cell during composition")
	}
	tt.SetClipboard("12-34 56")
	tt.Key(ui.Ctrl, ui.KeyV)
	if d.Code.Value() != "123456" || !d.Code.Complete() || !tt.Focused("数字验证码第6位") {
		t.Fatalf("real gallery paste lost the original code draft: %q", d.Code.Cells)
	}
	tt.SetClipboard("12x456")
	tt.Key(ui.Ctrl, ui.KeyV)
	if d.Code.Value() != "123456" || d.Last != "" || d.Sent != "" {
		t.Fatal("invalid paste changed or automatically submitted the gallery draft")
	}
}

func TestInputCodeGalleryPasteInLastCellAllowsImmediateReplacement(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/input-code")
	tt := ui.NewTester(s.View, 390, 844)
	d := inputExampleState(&s.InputFamily.Examples, "code-digits")
	mustClick(t, tt, "数字验证码第6位")
	tt.SetClipboard("12-34 56")
	tt.Key(ui.Ctrl, ui.KeyV)
	if d.Code.Value() != "123456" || !tt.Focused("数字验证码第6位") {
		t.Fatalf("paste changed the target cell or lost digits: %q", d.Code.Cells)
	}
	tt.Type("9")
	if d.Code.Value() != "123459" {
		t.Fatalf("pasted cell could not be replaced: %q", d.Code.Cells)
	}
}

func TestEnglishInputActionAndSelectKeepCallerData(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/InputGroup-02")
	tt := ui.NewTester(s.View, 1440, 900)
	tt.SetLocale("en")
	mustClick(t, tt, "Text to submit")
	tt.Type("Release notes")
	bound := inputExampleState(&s.InputFamily.Examples, "action-text")
	tt.Key(0, ui.KeyEnter)
	if bound.Sent != "Release notes" || !tt.HasText("Submitted: Release notes") {
		t.Fatal("English feedback did not identify the submitted value")
	}
	tt.SetLocale("zh-Hans")
	if !tt.HasText("已提交：Release notes") {
		t.Fatal("the current locale did not update the receipt")
	}
	s.RestoreBrowserLocation("#components/InputGroup-03")
	tt.SetLocale("en")
	selectInput := inputExampleState(&s.InputFamily.Examples, "select")
	mustClick(t, tt, "Province")
	mustClick(t, tt, "Jiangsu")
	if selectInput.Choice != "Jiangsu" || selectInput.Value != "Xihu District, Hangzhou" {
		t.Fatalf("selecting a province changed the address or did not select: %+v", selectInput)
	}
	tt.SetLocale("zh-Hans")
	if selectInput.Choice != "江苏" || selectInput.Value != "Xihu District, Hangzhou" {
		t.Fatalf("language switch changed choice identity or address: %+v", selectInput)
	}
}

func TestInputActionGalleryReadOnlyDraftCanBeSubmittedByKeyboard(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/input-action")
	tt := ui.NewTester(s.View, 390, 844)
	d := inputExampleState(&s.InputFamily.Examples, "action-text")
	mustClick(t, tt, "提交内容")
	tt.Type("synthetic draft")
	mustClick(t, tt, "设为只读")
	mustClick(t, tt, "提交内容")
	tt.Key(0, ui.KeyEnter)
	if d.Sent != "synthetic draft" || d.Value != d.Sent {
		t.Fatalf("Enter did not submit the unchanged read-only draft: sent=%q value=%q", d.Sent, d.Value)
	}
}

func TestInputNumberGalleryCompactKeyboardAndNativeFeedback(t *testing.T) {
	const width = 390
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/input-number")
	tt := ui.NewTester(s.View, width, 844)
	tt.SetLocale("en")
	d := inputExampleState(&s.InputFamily.Examples, "number")
	editor, ok := tt.AccessByRole(ui.RoleTextField, "")
	if !ok || editor.Value != "5" || editor.Bounds.W <= 0 {
		t.Fatalf("missing compact integer editor: %+v", editor)
	}
	for _, label := range []string{"Decrease", "Increase"} {
		step, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok || step.Bounds.W <= 0 || step.Bounds.X < 0 ||
			step.Bounds.X+step.Bounds.W > width || step.Bounds.Y < editor.Bounds.Y ||
			step.Bounds.Y+step.Bounds.H > editor.Bounds.Y+editor.Bounds.H {
			t.Fatalf("%s is outside the compact editor row: editor=%+v button=%+v", label, editor.Bounds, step.Bounds)
		}
	}
	tt.ClickAt(editor.Bounds.X+8, editor.Bounds.Y+editor.Bounds.H/2)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("3.5")
	editor, _ = tt.AccessByRole(ui.RoleTextField, "")
	if !editor.Focused || !editor.Invalid || editor.Value != "3.5" || d.Value != "5" ||
		editor.Description == "" || !tt.HasText(editor.Description) {
		t.Fatalf("overprecise draft was rounded or lost its native reason: editor=%+v value=%q", editor, d.Value)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Decrease") || d.Value != "5" {
		t.Fatalf("Tab did not reach the decrease button with the accepted value intact: %q", d.Value)
	}
	tt.Key(0, ui.KeySpace)
	editor, _ = tt.AccessByRole(ui.RoleTextField, "")
	if editor.Invalid || editor.Value != "4" || d.Value != "4" {
		t.Fatalf("keyboard step did not replace the invalid draft: editor=%+v value=%q", editor, d.Value)
	}
	copyLabel := galleryText("en", "codeAction", map[string]any{
		"action": galleryText("en", "documentCodeCopy"), "example": "NumberInput-01 · Go",
	})
	s.documentState().Scroll.Y = s.documentState().Scroll.MaxY
	tt.Frame()
	mustClick(t, tt, copyLabel)
	if source := tt.Clipboard(); !strings.Contains(source, `Min: "0", Max: "10", Step: "1"`) ||
		!strings.Contains(source, "input.DecimalInput(") {
		t.Fatalf("copied usage disagrees with the integer stepper: %s", source)
	}
}

func TestPlaceholderAndFieldHelpKeepEnglishUsageAndEditingAligned(t *testing.T) {
	for _, id := range []string{"placeholder", "label-help"} {
		d := &inputExample{}
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Width(320).Children(func() { renderInputExample(c, id, d) })
		}, 390, 240)
		mustClick(t, tt, "项目名称")
		tt.Type("Readable name")
		tt.SetLocale("en")
		info, ok := tt.AccessByRole(ui.RoleTextField, "Project name")
		if !ok || info.Password || !tt.Focused("Project name") || d.Value != "Readable name" {
			t.Fatal("translated example masked, replaced or lost its native draft")
		}
		if id == "label-help" {
			d.Invalid = true
			tt.Frame()
			code := inputCode(id, d, "en")
			if !tt.HasText("Check the project name.") || !strings.Contains(code, `Help: "Use a name you can recognize."`) || !strings.Contains(code, `Error: "Check the project name."`) {
				t.Fatal("English field help/error and copyable usage disagree")
			}
		}
	}
}

func TestTextAreaGalleryKeepsDraftUndoAndSeparateForms(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/textarea-auto")
	tt := ui.NewTester(s.View, 390, 844)
	mustClick(t, tt, "多行正文")
	tt.Type("中文 draft")
	tt.Key(0, ui.KeyEnter)
	tt.Type("second line")
	d := inputExampleState(&s.InputFamily.Examples, "textarea-auto")
	if d.Value != "中文 draft\nsecond line" {
		t.Fatalf("multiline gallery did not edit current draft: %q", d.Value)
	}
	tt.SetLocale("en")
	if !tt.Focused("Body text") || !tt.HasText("Grow with content") {
		t.Fatal("switching to English lost editor focus or the translated heading")
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if d.Value == "中文 draft\nsecond line" {
		t.Fatal("locale change lost native multiline undo")
	}
	tt.SetLocale("zh-Hans")
	mustClick(t, tt, "设为只读")
	if !strings.Contains(inputCode("textarea-auto", d), "ReadOnly: true") || !strings.Contains(inputCode("textarea-auto", d), "MinLines: 3, MaxLines: 8") {
		t.Fatal("multiline usage does not match the actual options")
	}
	retained := d.Value
	s.RestoreBrowserLocation("#components/textarea-fixed")
	tt.Frame()
	fixed := inputExampleState(&s.InputFamily.Examples, "textarea-fixed")
	if fixed.Value != "" || fixed.ReadOnly {
		t.Fatal("auto-growing form leaked its draft or settings into the fixed form")
	}
	s.RestoreBrowserLocation("#components/textarea-auto")
	tt.Frame()
	if d.Value != retained || !d.ReadOnly {
		t.Fatal("navigation discarded the host-owned multiline draft")
	}
}

func TestTextAreaGalleryInvalidSettingAndCopiedUsage(t *testing.T) {
	for _, tc := range []struct {
		id, code, bounds string
	}{
		{"textarea-fixed", "TextArea-01", "MinLines: 4, MaxLines: 4"},
		{"textarea-auto", "TextArea-02", "MinLines: 3, MaxLines: 8"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + tc.id)
			tt := ui.NewTester(s.View, 1440, 900)
			mustClick(t, tt, "多行正文")
			draft := "e\u0301 👩‍💻\n第二行"
			tt.SetClipboard(draft)
			tt.Command("paste")
			mustClick(t, tt, "展示错误状态")
			editor, ok := tt.Access("多行正文")
			if !ok || !editor.Multiline || !editor.Invalid || editor.Value != draft {
				t.Fatalf("validation mark changed the draft or editor semantics: %+v", editor)
			}
			copyLabel := galleryText("zh-Hans", "codeAction", map[string]any{
				"action": galleryText("zh-Hans", "documentCodeCopy"), "example": tc.code + " · Go",
			})
			s.documentState().Scroll.Y = s.documentState().Scroll.MaxY
			tt.Frame()
			mustClick(t, tt, copyLabel)
			source := tt.Clipboard()
			if !strings.Contains(source, "textarea.TextArea(") || !strings.Contains(source, "Invalid: true") || !strings.Contains(source, tc.bounds) {
				t.Fatalf("copied code did not match the active editor: %s", source)
			}
			s.documentState().Scroll.Y = 0
			tt.Frame()
			mustClick(t, tt, "展示错误状态")
			editor, ok = tt.Access("多行正文")
			if !ok || editor.Invalid || editor.Value != draft {
				t.Fatalf("clearing validation changed the draft or left it invalid: %+v", editor)
			}
		})
	}
}

func BenchmarkTextAreaGalleryWarmFrame(b *testing.B) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/textarea-auto")
	tt := ui.NewTester(s.View, 1440, 900)
	if err := tt.Click("多行正文"); err != nil {
		b.Fatal(err)
	}
	tt.Type("正文\nSecond line 👩‍💻")
	b.ReportAllocs()
	for b.Loop() {
		tt.Frame()
	}
}
