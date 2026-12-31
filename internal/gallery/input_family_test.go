package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"image/color"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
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
		entry, ok := lookupCatalogKeyForTest(item.id)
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
					s.RestoreBrowserLocation("#components/" + codeForKeyForTest(item.id))
					tt := newGalleryTester(t, s.View, float32(width), 844)
					role := ui.RoleTextField
					if item.id == "input-number" {
						role = ui.RoleButton
					}
					control, ok := tt.AccessByRole(role, item.label)
					if !ok || control.Bounds.H < 20 || control.Bounds.W <= 0 || control.Bounds.X < 0 || control.Bounds.X+control.Bounds.W > float32(width)+1 || control.Bounds.Y+control.Bounds.H > 844 {
						t.Fatalf("first field not visible: %s %+v", item.label, control.Bounds)
					}
					detail, reading, isReading := s.entryContent(catalogEntry(s.Code))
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
		s := New()
		want := compiledExample(entry.Code)
		for _, lang := range []string{"zh-Hans", "en"} {
			s.locale = lang
			detail := s.inputDetail(item.id)
			if detail.BuildCode != nil || detail.resolveCode() != want {
				t.Fatalf("%s (%s): expected static compiled example, dynamic=%v", entry.Code, lang, detail.BuildCode != nil)
			}
		}
		s.Close()
		source := "package example\nfunc view() {\n" + want + "\n}"
		if _, err := parser.ParseFile(token.NewFileSet(), "input-example.go", source, 0); err != nil {
			t.Fatalf("usage %s: %v", entry.Code, err)
		}
	}
}

func TestInputDocumentSettingsAndCardDraftsStayIndependent(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Input-03")
	tt := newGalleryTester(t, s.View, 1440, 844)
	mustClick(t, tt, "金额（美元）")
	tt.Type("123")
	d := inputExampleState(&s.InputFamily.Examples, "prefix")
	if d.Value.Get() != "123" {
		t.Fatalf("draft contains decoration: %q", d.Value.Get())
	}
	mustClick(t, tt, "设为只读")
	input, _ := tt.AccessNamed("金额（美元）")
	if !input.ReadOnly || d.Value.Get() != "123" {
		t.Fatal("readonly changed the current draft")
	}
	if detail := s.inputDetail("input-prefix"); detail.BuildCode != nil || detail.resolveCode() != compiledExample("Input-03") {
		t.Fatal("Input-03 did not retain static compiled example")
	}
	s.RestoreBrowserLocation("#components?q=文字前缀输入框")
	tt.Frame()
	if card := inputExampleState(&s.InputFamily.Previews, "input-prefix"); card.Value.Get() != "" {
		t.Fatal("document draft leaked into directory card")
	}
	mustClick(t, tt, "金额（美元）")
	tt.Type("9")
	if s.Mode != "catalog" || d.Value.Get() != "123" {
		t.Fatal("card editing navigated or changed document")
	}
	s.RestoreBrowserLocation("#components/Input-03")
	tt.Frame()
	if d.Value.Get() != "123" || !d.ReadOnly.Get() {
		t.Fatal("returning lost the original field state")
	}
}

func TestInputCodeGalleryCompositionAndPasteKeepOriginalDraft(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/CodeInput-01")
	tt := newGalleryTester(t, s.View, 390, 844)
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
		t.Fatalf("real gallery paste lost the original code draft: %q", d.Code.Value())
	}
	tt.SetClipboard("12x456")
	tt.Key(ui.Ctrl, ui.KeyV)
	if d.Code.Value() != "123456" || d.Last.Get() != "" || d.Sent.Get() != "" {
		t.Fatal("invalid paste changed or automatically submitted the gallery draft")
	}
}

func TestInputCodeGalleryPasteInLastCellAllowsImmediateReplacement(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/CodeInput-01")
	tt := newGalleryTester(t, s.View, 390, 844)
	d := inputExampleState(&s.InputFamily.Examples, "code-digits")
	mustClick(t, tt, "数字验证码第6位")
	tt.SetClipboard("12-34 56")
	tt.Key(ui.Ctrl, ui.KeyV)
	if d.Code.Value() != "123456" || !tt.Focused("数字验证码第6位") {
		t.Fatalf("paste changed the target cell or lost digits: %q", d.Code.Value())
	}
	tt.Type("9")
	if d.Code.Value() != "123459" {
		t.Fatalf("pasted cell could not be replaced: %q", d.Code.Value())
	}
}

func TestEnglishInputActionAndSelectKeepCallerData(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/InputGroup-02")
	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.SetLocale("en")
	mustClick(t, tt, "Text to submit")
	tt.Type("Release notes")
	bound := inputExampleState(&s.InputFamily.Examples, "action-text")
	tt.Key(0, ui.KeyEnter)
	if bound.Sent.Get() != "Release notes" || !tt.HasText("Submitted: Release notes") {
		t.Fatal("English feedback did not identify the submitted value")
	}
	mustClick(t, tt, "Show an error")
	checkInputGroupError(t, tt, "Text to submit", "inputSubmissionError")
	if _, ok := tt.AccessByRole(ui.RoleStatus, "Submitted: Release notes"); !ok {
		t.Fatal("the input error replaced the submission receipt")
	}
	tt.SetLocale("zh-Hans")
	if !tt.HasText("已提交：Release notes") {
		t.Fatal("the current locale did not update the receipt")
	}
	s.RestoreBrowserLocation("#components/InputGroup-03")
	tt.SetLocale("en")
	selectInput := inputExampleState(&s.InputFamily.Examples, "select")
	address, ok := tt.AccessByRole(ui.RoleTextField, "Street address")
	if !ok || address.Value != "Xihu District, Hangzhou" || address.Value != selectInput.Value.Get() || selectInput.Choice.Get() != "Zhejiang" {
		t.Fatalf("initial province or address does not match the mounted locale: choice=%q address=%q draft=%q", selectInput.Choice.Get(), address.Value, selectInput.Value.Get())
	}
	mustClick(t, tt, "Show an error")
	checkInputGroupError(t, tt, "Street address", "inputAddressError")
	mustClick(t, tt, "Province")
	mustClick(t, tt, "Jiangsu")
	if selectInput.Choice.Get() != "Jiangsu" || selectInput.Value.Get() != "Xihu District, Hangzhou" {
		t.Fatalf("selecting a province changed the address or did not select: %+v", selectInput)
	}
	tt.SetLocale("zh-Hans")
	if selectInput.Choice.Get() != "江苏" || selectInput.Value.Get() != "西湖区，杭州" {
		t.Fatalf("language switch changed choice identity or failed to localize untouched address: %+v", selectInput)
	}
	mustClick(t, tt, "详细地址")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	tt.SetLocale("en")
	if !tt.Focused("Street address") || selectInput.Choice.Get() != "Jiangsu" || selectInput.Value.Get() != "" {
		t.Fatal("switching languages replaced the cleared address or changed its owner")
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if selectInput.Value.Get() != "西湖区，杭州" {
		t.Fatal("language switch lost the address editor's native undo history")
	}
}

func checkInputGroupError(t *testing.T, tt *ui.Tester, name, key string) {
	t.Helper()
	reason := galleryText("en", key)
	editor, ok := tt.AccessByRole(ui.RoleTextField, name)
	if !ok || !editor.Invalid || len(editor.ErrorMessage) != 1 || editor.ErrorMessage[0] != reason || !tt.HasText(reason) {
		t.Fatalf("%s is missing its visible and linked error %q: %+v", name, reason, editor)
	}
}

func TestInputGroupSegmentsShareError(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/InputGroup-01")
	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.SetLocale("en")
	mustClick(t, tt, "Show an error")
	checkInputGroupError(t, tt, "Area code", "inputPhoneError")
	checkInputGroupError(t, tt, "Phone number", "inputPhoneError")
}

func TestInputActionGalleryReadOnlyDraftCanBeSubmittedByKeyboard(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/InputGroup-02")
	tt := newGalleryTester(t, s.View, 390, 844)
	d := inputExampleState(&s.InputFamily.Examples, "action-text")
	mustClick(t, tt, "提交内容")
	tt.Type("synthetic draft")
	mustClick(t, tt, "设为只读")
	mustClick(t, tt, "提交内容")
	tt.Key(0, ui.KeyEnter)
	if d.Sent.Get() != "synthetic draft" || d.Value.Get() != d.Sent.Get() {
		t.Fatalf("Enter did not submit the unchanged read-only draft: sent=%q value=%q", d.Sent.Get(), d.Value.Get())
	}
}

func TestInputNumberGalleryCompactKeyboardAndNativeFeedback(t *testing.T) {
	const width = 390
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/NumberInput-01")
	tt := newGalleryTester(t, s.View, float32(width), 844)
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
	tt.ClickAt(ui.Point{X: editor.Bounds.X + 8, Y: editor.Bounds.Y + editor.Bounds.H/2})
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("3.5")
	editor, _ = tt.AccessByRole(ui.RoleTextField, "")
	if !editor.Focused || !editor.Invalid || editor.Value != "3.5" || d.Value.Get() != "5" ||
		editor.Description == "" || !tt.HasText(editor.Description) {
		t.Fatalf("overprecise draft was rounded or lost its native reason: editor=%+v value=%q", editor, d.Value.Get())
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Decrease") || d.Value.Get() != "5" {
		t.Fatalf("Tab did not reach the decrease button with the accepted value intact: %q", d.Value.Get())
	}
	tt.Key(0, ui.KeySpace)
	editor, _ = tt.AccessByRole(ui.RoleTextField, "")
	if editor.Invalid || editor.Value != "4" || d.Value.Get() != "4" {
		t.Fatalf("keyboard step did not replace the invalid draft: editor=%+v value=%q", editor, d.Value.Get())
	}
	copyLabel := galleryText("en", "codeAction", map[string]any{
		"action": galleryText("en", "documentCodeCopy"), "example": "NumberInput-01 · Go",
	})
	s.documentState().Scroll.ScrollTo(0, s.documentState().Scroll.MaxY())
	tt.Frame()
	mustClick(t, tt, copyLabel)
	if source := tt.Clipboard(); !strings.Contains(source, `Min: "0", Max: "10", Step: "1"`) ||
		!strings.Contains(source, "numberinput.DecimalInput(") {
		t.Fatalf("copied usage disagrees with the integer stepper: %s", source)
	}
}

func TestPlaceholderAndFieldHelpKeepEnglishUsageAndEditingAligned(t *testing.T) {
	for _, id := range []string{"placeholder", "label-help"} {
		d := newInputExample(id)
		tt := newGalleryTester(t, func() {
			ui.Column().Style(style.Width(320)).Children(func() { renderInputExample(id, d) })
		}, 390, 240)
		mustClick(t, tt, "项目名称")
		tt.Type("Readable name")
		tt.SetLocale("en")
		info, ok := tt.AccessByRole(ui.RoleTextField, "Project name")
		if !ok || info.Password || !tt.Focused("Project name") || d.Value.Get() != "Readable name" {
			t.Fatal("translated example masked, replaced or lost its native draft")
		}
		if id == "label-help" {
			d.Invalid.Set(true)
			tt.Frame()
			code := compiledExample("Input-06")
			if !tt.HasText("Choose a unique project name.") || !strings.Contains(code, `Help:    prop.Str("Use a name you can recognize.")`) {
				t.Fatal("English field help/error or compiled usage mismatch")
			}
		}
	}
}

func TestTextAreaGalleryKeepsDraftUndoAndSeparateForms(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/TextArea-02")
	tt := newGalleryTester(t, s.View, 390, 844)
	mustClick(t, tt, "多行正文")
	tt.Type("中文 draft")
	tt.Key(0, ui.KeyEnter)
	tt.Type("second line")
	d := inputExampleState(&s.InputFamily.Examples, "textarea-auto")
	if d.Value.Get() != "中文 draft\nsecond line" {
		t.Fatalf("multiline gallery did not edit current draft: %q", d.Value.Get())
	}
	tt.SetLocale("en")
	if !tt.Focused("Body text") || !tt.HasText("Grow with content") {
		t.Fatal("switching to English lost editor focus or the translated heading")
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if d.Value.Get() == "中文 draft\nsecond line" {
		t.Fatal("locale change lost native multiline undo")
	}
	tt.SetLocale("zh-Hans")
	mustClick(t, tt, "设为只读")
	if field, ok := tt.AccessNamed("多行正文"); !ok || !field.ReadOnly {
		t.Fatalf("live textarea did not adopt ReadOnly setting: ok=%v acc=%+v", ok, field)
	}
	if detail := s.inputDetail("textarea-auto"); detail.BuildCode != nil || detail.resolveCode() != compiledExample("TextArea-02") || !strings.Contains(detail.resolveCode(), "MinLines:    3,") || !strings.Contains(detail.resolveCode(), "MaxLines:    8,") {
		t.Fatal("multiline usage does not match static compiled TextArea-02 example")
	}
	retained := d.Value.Get()
	s.RestoreBrowserLocation("#components/TextArea-01")
	tt.Frame()
	fixed := inputExampleState(&s.InputFamily.Examples, "textarea-fixed")
	if fixed.Value.Get() != "" || fixed.ReadOnly.Get() {
		t.Fatal("auto-growing form leaked its draft or settings into the fixed form")
	}
	s.RestoreBrowserLocation("#components/TextArea-02")
	tt.Frame()
	if d.Value.Get() != retained || !d.ReadOnly.Get() {
		t.Fatal("navigation discarded the host-owned multiline draft")
	}
}

func TestTextAreaGalleryInvalidSettingAndCopiedUsage(t *testing.T) {
	for _, tc := range []struct {
		id, code, minLines, maxLines string
	}{
		{"textarea-fixed", "TextArea-01", "MinLines:    4,", "MaxLines:    4,"},
		{"textarea-auto", "TextArea-02", "MinLines:    3,", "MaxLines:    8,"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + codeForKeyForTest(tc.id))
			tt := newGalleryTester(t, s.View, 1440, 900)
			mustClick(t, tt, "多行正文")
			draft := "e\u0301 👩‍💻\n第二行"
			tt.SetClipboard(draft)
			tt.Command("paste")
			mustClick(t, tt, "展示错误状态")
			editor, ok := tt.AccessNamed("多行正文")
			if !ok || !editor.Multiline || !editor.Invalid || editor.Value != draft {
				t.Fatalf("validation mark changed the draft or editor semantics: %+v", editor)
			}
			reason := galleryText("zh-Hans", "textAreaError")
			if editor.Description != reason || !tt.HasText(reason) {
				t.Fatalf("missing visible or accessible reason %q: %+v", reason, editor)
			}
			copyLabel := galleryText("zh-Hans", "codeAction", map[string]any{
				"action": galleryText("zh-Hans", "documentCodeCopy"), "example": tc.code + " · Go",
			})
			s.documentState().Scroll.ScrollTo(0, s.documentState().Scroll.MaxY())
			tt.Frame()
			mustClick(t, tt, copyLabel)
			source := tt.Clipboard()
			if source != compiledExample(tc.code) || !strings.Contains(source, "textarea.TextArea(") ||
				!strings.Contains(source, galleryText("en", "textAreaPlaceholder")) || !strings.Contains(source, tc.minLines) || !strings.Contains(source, tc.maxLines) {
				t.Fatalf("copied code did not match canonical %s example:\n%s", tc.code, source)
			}
			s.documentState().Scroll.ScrollTo(0, 0)
			tt.Frame()
			mustClick(t, tt, "展示错误状态")
			editor, ok = tt.AccessNamed("多行正文")
			if !ok || editor.Invalid || editor.Value != draft || editor.Description != "" || tt.HasText(reason) {
				t.Fatalf("clearing validation changed the draft or left it invalid: %+v", editor)
			}
		})
	}
}

func BenchmarkTextAreaGalleryWarmFrame(b *testing.B) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/TextArea-02")
	tt := newGalleryTester(b, s.View, 1440, 900)
	if err := tt.Click("多行正文"); err != nil {
		b.Fatal(err)
	}
	tt.Type("正文\nSecond line 👩‍💻")
	b.ReportAllocs()
	for b.Loop() {
		tt.Frame()
	}
}

func TestInputSettingsKeepCompositionAndDraft(t *testing.T) {
	s := New()
	defer s.Close()
	stage := s.inputDetail("input-text").Stages[0]
	d := s.InputFamily.Examples["plain"]
	builds := 0
	tt := newGalleryTester(t, func() {
		builds++
		stage.Preview(420)
	}, 420, 160)
	tt.SetLocale("zh-Hans")
	label := prop.ReadText(inputOptions("plain", d, "zh-Hans").Label)
	mustClick(t, tt, label)
	tt.Type("a")
	tt.Compose("pin", 3)
	before := builds
	original, _ := tt.AccessByRole(ui.RoleTextField, label)
	d.Invalid.Set(true)
	tt.Frame()
	field, ok := tt.AccessNamed(label)
	if !ok || !field.Focused || !field.Invalid || d.Value.Get() != "a" || builds != before {
		t.Fatalf("validation interrupted the field: %+v, %q", field, d.Value.Get())
	}
	reason := galleryText("zh-Hans", "renderInputExample01")
	if field.Description != reason || !tt.HasText(reason) {
		t.Fatalf("missing project name error %q: %+v", reason, field)
	}
	assertStableY(t, "project name", original.Bounds.Y, field.Bounds.Y)
	tt.Type("拼")
	if d.Value.Get() != "a拼" || !tt.Focused(label) {
		t.Fatalf("commit after validation = %q", d.Value.Get())
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if d.Value.Get() != "a" {
		t.Fatalf("undo lost the original draft: %q", d.Value.Get())
	}
}

func TestInputNumberStepperCentered(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/NumberInput-01")
	var stage ui.Element
	s.Browser.documentStageProbe = func(id string, box ui.Element) {
		if id == "number" {
			stage = box
		}
	}
	tt := newGalleryTester(t, s.View, 1920, 1000)
	field, ok := tt.Find(galleryText("zh-Hans", "renderInputExample23"))
	if !ok || field.W <= 0 || !stage.Valid() {
		t.Fatal("missing integer stepper or preview")
	}
	if dx := field.Center().X - stage.Bounds().Center().X; dx < -1 || dx > 1 {
		t.Fatalf("stepper is off center: field=%+v stage=%+v", field, stage.Bounds())
	}
}

func TestInputNumberNativeHistoryUpdatesValue(t *testing.T) {
	d := newInputExample("number")
	tt := newGalleryTester(t, func() { renderInputExample("number", d) }, 320, 100)
	label := galleryText("zh-Hans", "renderInputExample23")
	mustClick(t, tt, label)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("8")
	check := func(want string) {
		t.Helper()
		editor, ok := tt.AccessByRole(ui.RoleTextField, label)
		if !ok || !editor.Focused || editor.Value != want || d.Value.Peek() != want {
			t.Errorf("want %q, editor=%q focused=%t model=%q", want, editor.Value, editor.Focused, d.Value.Peek())
		}
	}
	check("8")
	tt.Key(ui.Ctrl, ui.KeyZ)
	check("5")
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyZ)
	check("8")
}

func TestChoiceRoutesKeepTextAreaUndoAfterLocaleChange(t *testing.T) {
	for _, tc := range []struct{ id, label, setting string }{
		{"checkbox", "checkLabel", "checkReset"},
		{"checkbox-description", "checkDescriptionLabel", "checkDisable"},
		{"checkbox-icon", "checkFavorite", "checkReset"},
		{"checkbox-nested", "checkMail", "checkReverse"},
		{"checkbox-cards-list", "checkboxCardDesktop", "checkboxCardReverse"},
		{"radio-cards-basic", "radioCardCompact", "radioCardReverse"},
		{"segmented-menu", "segmentedMenuTrigger", "segmentedLongSetting"},
		{"slider-elastic", "sliderElasticSegmentsAuto", "sliderElasticAccent"},
		{"stepper-selectable", "stepTitlelogin", "stepDetails"},
		{"task-plan-updates", "stepTodoTitle", "stepAdvance"},
		{"switch-icon-state", "switchIconRowTitle", "switchReduced"},
		{"switch-text-icon", "switchHappyMood", "switchDisable"},
		{"switch-autosave", "switchNotifications", "switchSimulateFailure"},
		{"toggle-group-formatting", "toggleGroupSpecimen", "toggleGroupReverse"},
		{"toggle-group-labels", "toggleGroupRegex", "toggleGroupBlockLast"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			id := tc.id
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + codeForKeyForTest(id))
			tt := newGalleryTester(t, s.View, 1280, 940)
			entry, ok := lookupCatalogKeyForTest(id)
			if !ok || !tt.HasText(entry.Code) {
				t.Fatalf("missing initial page %q", id)
			}
			s.RestoreBrowserLocation("#components/TextArea-02")
			tt.Frame()
			mustClick(t, tt, "多行正文")
			tt.Type("draft")
			d := inputExampleState(&s.InputFamily.Examples, "textarea-auto")
			tt.SetLocale("en")
			if !tt.Focused("Body text") || !tt.HasText("Grow with content") || d.Value.Peek() != "draft" {
				t.Fatal("translation lost focus, the heading or the draft")
			}
			tt.Key(ui.Ctrl, ui.KeyZ)
			if got := d.Value.Peek(); got != "" || !tt.Focused("Body text") {
				t.Fatalf("undo in the translated editor left %q, focused=%t", got, tt.Focused("Body text"))
			}

			s.RestoreBrowserLocation("#components/" + codeForKeyForTest(id))
			tt.Frame()
			for _, language := range []string{"zh-Hans", "en"} {
				body := s.Browser.detailBody
				tt.SetLocale(language)
				if !body.Valid() {
					t.Fatal("translation replaced the mounted page")
				}
				for _, key := range []string{tc.label, tc.setting} {
					label := galleryText(language, key)
					if _, ok := tt.AccessNamed(label); !ok && !tt.HasExactText(label) {
						t.Errorf("missing translated %s: %q", key, label)
					}
				}
			}
		})
	}
}

func TestTextAreaGalleryResizesWithoutReplacingEditor(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/TextArea-02")
	tt := newGalleryTester(t, s.View, 400, 900)
	label := "多行正文"
	width := func() float32 {
		t.Helper()
		a, ok := tt.AccessByRole(ui.RoleTextField, label)
		if !ok || a.Bounds.W <= 0 {
			t.Fatalf("missing editor: %+v", a)
		}
		return a.Bounds.W
	}
	narrow := width()
	mustClick(t, tt, label)
	tt.Type("draft")
	tt.Resize(1440, 900)
	wide := width()
	if wide <= narrow || wide != 560 || !tt.Focused(label) {
		t.Fatalf("width after growing: narrow=%g wide=%g focused=%t", narrow, wide, tt.Focused(label))
	}
	tt.Resize(400, 900)
	if got := width(); got != narrow || !tt.Focused(label) {
		t.Fatalf("width after shrinking: got=%g want=%g focused=%t", got, narrow, tt.Focused(label))
	}
	d := inputExampleState(&s.InputFamily.Examples, "textarea-auto")
	if d.Value.Peek() != "draft" {
		t.Fatal("resize lost the draft")
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if d.Value.Peek() != "" {
		t.Fatal("resize discarded the native undo history")
	}
}

func assertStableY(t *testing.T, name string, before, after float32) {
	t.Helper()
	if diff := after - before; diff < -0.5 || diff > 0.5 {
		t.Fatalf("%s shifted vertically: before=%g after=%g (delta=%g)", name, before, after, diff)
	}
}

func TestInputLabelHelpErrorKeepsFieldPosition(t *testing.T) {
	for _, width := range []float32{1440, 390} {
		for _, lang := range []string{"en", "zh-Hans"} {
			t.Run(fmt.Sprintf("%s/%.0f", lang, width), func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/Input-06")
				tt := newGalleryTester(t, s.View, width, 900)
				tt.SetLocale(lang)

				fieldLabel := galleryText(lang, "renderInputExample02")
				errToggle := galleryText(lang, "inputSections04")
				errMsg := galleryText(lang, "renderInputExample01")

				beforeField, ok := tt.AccessByRole(ui.RoleTextField, fieldLabel)
				if !ok || beforeField.Bounds.H <= 0 {
					t.Fatalf("missing input field %q: %+v", fieldLabel, beforeField)
				}
				beforeToggle, ok := tt.AccessByRole(ui.RoleCheckBox, errToggle)
				if !ok {
					t.Fatalf("missing error toggle %q", errToggle)
				}

				mustClick(t, tt, errToggle)
				if !tt.HasText(errMsg) {
					t.Fatalf("error message %q not shown", errMsg)
				}
				afterField, ok := tt.AccessByRole(ui.RoleTextField, fieldLabel)
				if !ok {
					t.Fatalf("missing input field after enabling error")
				}
				afterToggle, ok := tt.AccessByRole(ui.RoleCheckBox, errToggle)
				if !ok {
					t.Fatalf("missing error toggle after enabling error")
				}
				assertStableY(t, "Input-06 field", beforeField.Bounds.Y, afterField.Bounds.Y)
				assertStableY(t, "Input-06 settings", beforeToggle.Bounds.Y, afterToggle.Bounds.Y)

				other := "en"
				if lang == "en" {
					other = "zh-Hans"
				}
				tt.SetLocale(other)
				if !tt.HasText(galleryText(other, "renderInputExample01")) {
					t.Fatalf("error message did not translate to %s", other)
				}
				switchedField, ok := tt.AccessByRole(ui.RoleTextField, galleryText(other, "renderInputExample02"))
				if !ok {
					t.Fatalf("missing translated input field")
				}
				switchedToggle, ok := tt.AccessByRole(ui.RoleCheckBox, galleryText(other, "inputSections04"))
				if !ok {
					t.Fatalf("missing translated error toggle")
				}

				mustClick(t, tt, galleryText(other, "inputSections04"))
				if tt.HasText(galleryText(other, "renderInputExample01")) {
					t.Fatalf("error message remained visible after clearing")
				}
				clearedField, ok := tt.AccessByRole(ui.RoleTextField, galleryText(other, "renderInputExample02"))
				if !ok {
					t.Fatalf("missing field after clearing error")
				}
				clearedToggle, ok := tt.AccessByRole(ui.RoleCheckBox, galleryText(other, "inputSections04"))
				if !ok {
					t.Fatalf("missing toggle after clearing error")
				}
				assertStableY(t, "Input-06 field after clearing error in "+other, switchedField.Bounds.Y, clearedField.Bounds.Y)
				assertStableY(t, "Input-06 settings after clearing error in "+other, switchedToggle.Bounds.Y, clearedToggle.Bounds.Y)
			})
		}
	}
}

func TestInputGroupOverviewCanEndAndRestartEachSearch(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/module/input-group")
	tt := newGalleryTester(t, s.View, 1440, 1500)
	tt.SetLocale("en")
	var fields, buttons, settings []ui.AccessInfo
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleTextField && a.Name == "Search terms" {
			fields = append(fields, a)
		}
		if a.Role == ui.RoleButton && a.Name == "Search" && len(fields) > 0 {
			buttons = append(buttons, a)
		}
		if a.Role == ui.RoleCheckBox && a.Name == "Processing" {
			settings = append(settings, a)
		}
	}
	if len(fields) != 2 || len(buttons) != 2 || len(settings) != 2 {
		t.Fatalf("overview has %d searches, %d buttons and %d processing controls, want two of each", len(fields), len(buttons), len(settings))
	}
	for i, id := range []string{"loading-icon", "loading-text"} {
		d := s.InputFamily.Modules[id]
		tt.ClickAt(fields[i].Bounds.Center())
		tt.Type("Oak")
		tt.Key(0, ui.KeyEnter)
		tt.Type("s")
		tt.Key(0, ui.KeyEnter)
		tt.ClickAt(buttons[i].Bounds.Center())
		if !d.Busy.Peek() || d.Sent.Peek() != "Oak" || d.Value.Peek() != "Oaks" {
			t.Fatalf("%s: busy search lost focus or accepted a duplicate submission", id)
		}
		tt.ClickAt(settings[i].Bounds.Center())
		if d.Busy.Peek() {
			t.Fatalf("%s: processing control did not stop its search", id)
		}
		tt.ClickAt(buttons[i].Bounds.Center())
		if !d.Busy.Peek() || d.Sent.Peek() != "Oaks" {
			t.Fatalf("%s: could not submit the edited draft after stopping", id)
		}
	}
	s.RestoreBrowserLocation("#components/InputGroup-04")
	tt.Frame()
	if control, ok := tt.AccessByRole(ui.RoleCheckBox, "Processing"); !ok || control.Checked {
		t.Fatal("detail should start idle with its own processing control")
	}
	mustClick(t, tt, "Processing")
	if !s.InputFamily.Examples["loading-icon"].Busy.Peek() {
		t.Fatal("the detail processing control did not start its own search")
	}
	mustClick(t, tt, "Processing")
	if s.InputFamily.Examples["loading-icon"].Busy.Peek() || !s.InputFamily.Modules["loading-icon"].Busy.Peek() {
		t.Fatal("the detail processing control changed the overview search")
	}
}

func TestInputGroupActionFeedbackStaysNearFieldWithReservedSlot(t *testing.T) {
	for _, width := range []float32{1440, 390} {
		for _, lang := range []string{"en", "zh-Hans"} {
			t.Run(fmt.Sprintf("%s/%.0f", lang, width), func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/InputGroup-02")
				tt := newGalleryTester(t, s.View, width, 1100)
				tt.SetLocale(lang)

				if tt.HasText(galleryText(lang, "documentExample02")) {
					t.Fatalf("unexpected separate %q section on InputGroup-02", galleryText(lang, "documentExample02"))
				}

				fieldLabel := galleryText(lang, "inputOptions22")
				secondFieldLabel := galleryText(lang, "inputOptions24")
				disableLabel := galleryText(lang, "inputSections01")

				beforeField, ok := tt.AccessByRole(ui.RoleTextField, fieldLabel)
				if !ok {
					t.Fatalf("missing action input %q", fieldLabel)
				}
				beforeSettings, ok := tt.AccessByRole(ui.RoleCheckBox, disableLabel)
				if !ok {
					t.Fatalf("missing settings checkbox %q", disableLabel)
				}
				beforeSecond, ok := tt.AccessByRole(ui.RoleTextField, secondFieldLabel)
				if !ok {
					t.Fatalf("missing second example field %q", secondFieldLabel)
				}

				mustClick(t, tt, fieldLabel)
				tt.Type("Cedar")
				tt.Key(0, ui.KeyEnter)

				wantReceipt := galleryText(lang, "renderInputExample18", map[string]any{"value": "Cedar"})
				status, ok := tt.AccessByRole(ui.RoleStatus, wantReceipt)
				if !ok || status.Bounds.H <= 0 {
					t.Fatalf("missing inline status receipt %q: %+v", wantReceipt, status)
				}
				afterField, _ := tt.AccessByRole(ui.RoleTextField, fieldLabel)
				afterSettings, _ := tt.AccessByRole(ui.RoleCheckBox, disableLabel)
				afterSecond, _ := tt.AccessByRole(ui.RoleTextField, secondFieldLabel)

				if status.Bounds.Y < afterField.Bounds.Y+afterField.Bounds.H || status.Bounds.Y+status.Bounds.H > afterSettings.Bounds.Y {
					t.Fatalf("receipt is not placed between input and settings: field=%+v status=%+v settings=%+v", afterField.Bounds, status.Bounds, afterSettings.Bounds)
				}
				if dx := status.Bounds.X - afterField.Bounds.X; dx < -2 || dx > 2 {
					t.Fatalf("receipt is not left-aligned with input: field=%+v status=%+v", afterField.Bounds, status.Bounds)
				}
				assertStableY(t, "InputGroup-02 field", beforeField.Bounds.Y, afterField.Bounds.Y)
				assertStableY(t, "InputGroup-02 settings", beforeSettings.Bounds.Y, afterSettings.Bounds.Y)
				assertStableY(t, "InputGroup-02 second stage", beforeSecond.Bounds.Y, afterSecond.Bounds.Y)

				other := "en"
				if lang == "en" {
					other = "zh-Hans"
				}
				tt.SetLocale(other)
				wantOther := galleryText(other, "renderInputExample18", map[string]any{"value": "Cedar"})
				otherStatus, ok := tt.AccessByRole(ui.RoleStatus, wantOther)
				if !ok {
					t.Fatalf("receipt did not translate to %s (%q)", other, wantOther)
				}
				otherSecondBefore, _ := tt.AccessByRole(ui.RoleTextField, galleryText(other, "inputOptions24"))
				mustClick(t, tt, galleryText(other, "inputOptions24"))
				tt.Key(0, ui.KeyEnter)
				if _, ok := tt.AccessByRole(ui.RoleStatus, galleryText(other, "inputSubmittedEmpty")); !ok {
					t.Fatalf("second stage empty submit feedback missing in %s", other)
				}
				otherSecondAfter, _ := tt.AccessByRole(ui.RoleTextField, galleryText(other, "inputOptions24"))
				assertStableY(t, "InputGroup-02 second stage on submit", otherSecondBefore.Bounds.Y, otherSecondAfter.Bounds.Y)
				long := strings.Repeat("Cedar ", 50) + "Oak"
				mustClick(t, tt, galleryText(other, "inputOptions24"))
				tt.Type(long)
				tt.Key(0, ui.KeyEnter)
				receipt, found := tt.AccessByRole(ui.RoleStatus, galleryText(other, "renderInputExample18", map[string]any{"value": long}))
				field, foundField := tt.AccessByRole(ui.RoleTextField, galleryText(other, "inputOptions24"))
				if !found || !foundField || receipt.Bounds.H <= 0 || receipt.Bounds.H > otherStatus.Bounds.H+1 {
					t.Fatalf("expected one line with full accessible receipt, field=%+v receipt=%+v", field, receipt)
				}
				assertStableY(t, "InputGroup-02 long receipt", otherSecondBefore.Bounds.Y, field.Bounds.Y)
			})
		}
	}
}

func TestCodeInputCompletionFeedbackKeepsSlotsStationary(t *testing.T) {
	for _, width := range []float32{1440, 390} {
		for _, lang := range []string{"en", "zh-Hans"} {
			t.Run(fmt.Sprintf("%s/%.0f", lang, width), func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/CodeInput-01")
				tt := newGalleryTester(t, s.View, width, 960)
				tt.SetLocale(lang)

				slotName := func(locale string, pos int) string {
					if locale == "en" {
						return fmt.Sprintf("%s, digit %d", galleryText(locale, "renderInputExample20"), pos)
					}
					return fmt.Sprintf("%s第%d位", galleryText(locale, "renderInputExample20"), pos)
				}
				firstSlot := slotName(lang, 1)
				secondSlot := slotName(lang, 2)
				disableLabel := galleryText(lang, "inputSections01")
				completeMsg := galleryText(lang, "renderInputExample22")

				before1, ok := tt.AccessByRole(ui.RoleTextField, firstSlot)
				if !ok || before1.Bounds.H <= 0 {
					t.Fatalf("missing first code slot %q", firstSlot)
				}
				before2, ok := tt.AccessByRole(ui.RoleTextField, secondSlot)
				if !ok {
					t.Fatalf("missing second code slot %q", secondSlot)
				}
				beforeSettings, ok := tt.AccessByRole(ui.RoleCheckBox, disableLabel)
				if !ok {
					t.Fatalf("missing settings checkbox %q", disableLabel)
				}

				mustClick(t, tt, firstSlot)
				tt.Type("38572")
				if tt.HasText(completeMsg) {
					t.Fatalf("completion feedback appeared with only 5 digits")
				}
				mid1, _ := tt.AccessByRole(ui.RoleTextField, firstSlot)
				assertStableY(t, "CodeInput-01 slot 1 partial", before1.Bounds.Y, mid1.Bounds.Y)

				tt.Type("9")
				status, ok := tt.AccessByRole(ui.RoleStatus, completeMsg)
				if !ok || status.Bounds.H <= 0 {
					t.Fatalf("missing completion status %q", completeMsg)
				}
				after1, _ := tt.AccessByRole(ui.RoleTextField, firstSlot)
				afterSettings, _ := tt.AccessByRole(ui.RoleCheckBox, disableLabel)
				assertStableY(t, "CodeInput-01 slot 1 complete", before1.Bounds.Y, after1.Bounds.Y)
				assertStableY(t, "CodeInput-01 settings complete", beforeSettings.Bounds.Y, afterSettings.Bounds.Y)
				if status.Bounds.Y < after1.Bounds.Y+after1.Bounds.H || status.Bounds.Y+status.Bounds.H > afterSettings.Bounds.Y {
					t.Fatalf("completion status out of slot bounds: slot=%+v status=%+v settings=%+v", after1.Bounds, status.Bounds, afterSettings.Bounds)
				}

				// Click at the pre-completion coordinates of slot 2 to verify direct correction still hits slot 2.
				tt.ClickAt(before2.Bounds.Center())
				tt.Type("4")
				d := inputExampleState(&s.InputFamily.Examples, "code-digits")
				if got := d.Code.Value(); got != "345729" {
					t.Fatalf("clicking pre-completion slot 2 coordinates edited wrong slot: got %q, want 345729", got)
				}

				other := "en"
				if lang == "en" {
					other = "zh-Hans"
				}
				tt.SetLocale(other)
				if _, ok := tt.AccessByRole(ui.RoleStatus, galleryText(other, "renderInputExample22")); !ok {
					t.Fatalf("completion feedback did not translate to %s", other)
				}
				switched1, ok := tt.AccessByRole(ui.RoleTextField, slotName(other, 1))
				if active, _ := tt.TextInputActive(); !ok || !active {
					t.Fatalf("missing slot or lost editing focus after changing locale to %s", other)
				}
				tt.Key(0, ui.KeyBackspace)
				tt.Key(0, ui.KeyBackspace)
				afterDelete1, ok := tt.AccessByRole(ui.RoleTextField, slotName(other, 1))
				_, stillComplete := tt.AccessByRole(ui.RoleStatus, galleryText(other, "renderInputExample22"))
				if active, _ := tt.TextInputActive(); !ok || !active || d.Code.Complete() || stillComplete {
					t.Fatalf("expected focused incomplete code without status, value=%q status=%t", d.Code.Value(), stillComplete)
				}
				assertStableY(t, "CodeInput-01 slot 1 after clearing completion in "+other, switched1.Bounds.Y, afterDelete1.Bounds.Y)
			})
		}
	}
}

func TestCodeInputCatalogCompletion(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components?q=CodeInput-01")
	tt := newGalleryTester(t, s.View, 1440, 900)
	mustClick(t, tt, "数字验证码第1位")
	tt.Type("385729")
	if status, ok := tt.AccessByRole(ui.RoleStatus, galleryText("zh-Hans", "renderInputExample22")); !ok || status.Bounds.H <= 0 {
		t.Fatalf("missing completion feedback in catalog card: %+v", status)
	}
}

func TestNumberInputDecimalShowsStepHint(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/NumberInput-01")
	tt := newGalleryTester(t, s.View, 1440, 1200)

	for _, lang := range []string{"en", "zh-Hans"} {
		tt.SetLocale(lang)
		want := galleryText(lang, "inputSpecDecimalDescription")
		if !tt.HasText(want) {
			t.Fatalf("NumberInput-01 (%s) missing decimal step hint %q", lang, want)
		}
	}

	d := inputExampleState(&s.InputFamily.Examples, "decimal")
	if got := d.Value.Peek(); got != "12.50" {
		t.Fatalf("initial decimal value = %q, want 12.50", got)
	}
	mustClick(t, tt, galleryText("zh-Hans", "renderInputExample24"))
	tt.Key(0, ui.KeyUp)
	if got := d.Value.Peek(); got != "12.55" {
		t.Fatalf("decimal step up = %q, want 12.55", got)
	}
}

func TestInputAppearanceKeepsIndependentStageSettings(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Input-09")
	tt := newGalleryTester(t, s.View, 1440, 1200)
	tt.SetLocale("en")

	outlined := inputExampleState(&s.InputFamily.Examples, "outlined")
	filled := inputExampleState(&s.InputFamily.Examples, "filled")
	mustClick(t, tt, galleryText("en", "inputSections04"))
	if !outlined.Invalid.Peek() || filled.Invalid.Peek() {
		t.Fatalf("Input-09 stage settings are no longer independent: outlined=%v filled=%v", outlined.Invalid.Peek(), filled.Invalid.Peek())
	}
}

func TestInput09MultilineReadOnlyDisabledSurfaceSequence(t *testing.T) {
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode, ReduceMotion: true}))
			s.RestoreBrowserLocation("#components/Input-09")

			d := inputExampleState(&s.InputFamily.Examples, "textarea")
			d.Value.Set("multiline note")
			tt := newGalleryTester(t, s.View, 1440, 2200)
			tt.SetLocale("en")
			tt.Frame()

			tok := theme.Resolve(mode, false)
			editWant := color.RGBA{R: tok.Surface.Inset.R, G: tok.Surface.Inset.G, B: tok.Surface.Inset.B, A: 255}
			if mode == theme.AppearanceLight {
				editWant = white
			} else if mode == theme.AppearanceBlack {
				editWant = color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}
			}
			roWant := color.RGBA{R: tok.Surface.Inset.R, G: tok.Surface.Inset.G, B: tok.Surface.Inset.B, A: 255}
			disWant := color.RGBA{R: tok.Disabled.Surface.R, G: tok.Disabled.Surface.G, B: tok.Disabled.Surface.B, A: 255}

			label := galleryText("en", "renderInputExample07")
			sample := func() color.RGBA {
				t.Helper()
				info, ok := tt.AccessByRole(ui.RoleTextField, label)
				if !ok {
					t.Fatalf("missing multiline field %q", label)
				}
				return tt.Image().RGBAAt(int(info.Bounds.X+info.Bounds.W-12), int(info.Bounds.Y+info.Bounds.H-12))
			}

			// Editable -> ReadOnly -> Disabled -> ReadOnly -> Editable.
			if got := sample(); got != editWant {
				t.Fatalf("%s editable Input-09 textarea = %v, want %v", mode, got, editWant)
			}

			d.ReadOnly.Set(true)
			tt.Frame()
			if got := sample(); got != roWant {
				t.Fatalf("%s read-only Input-09 textarea = %v, want Surface.Inset %v", mode, got, roWant)
			}
			info, _ := tt.AccessByRole(ui.RoleTextField, label)
			if !info.ReadOnly || info.Disabled {
				t.Fatalf("%s read-only Input-09 flags = readOnly:%v disabled:%v", mode, info.ReadOnly, info.Disabled)
			}
			tt.ClickAt(ui.Point{X: info.Bounds.X + 20, Y: info.Bounds.Y + 20})
			tt.Key(ui.Ctrl, ui.KeyA)
			info, _ = tt.AccessByRole(ui.RoleTextField, label)
			if info.SelStart == info.SelEnd {
				t.Fatalf("%s read-only Input-09 did not preserve selection: %d..%d", mode, info.SelStart, info.SelEnd)
			}

			d.Disabled.Set(true)
			tt.Frame()
			if got := sample(); got != disWant {
				t.Fatalf("%s disabled+read-only Input-09 textarea = %v, want Disabled.Surface %v", mode, got, disWant)
			}

			d.Disabled.Set(false)
			tt.Frame()
			if got := sample(); got != roWant {
				t.Fatalf("%s read-only after re-enable Input-09 textarea = %v, want Surface.Inset %v", mode, got, roWant)
			}

			d.ReadOnly.Set(false)
			tt.Frame()
			if got := sample(); got != editWant {
				t.Fatalf("%s restored editable Input-09 textarea = %v, want %v", mode, got, editWant)
			}
		})
	}
}

func TestInputGroupAddressUntouchedValueFollowsLocaleSwitch(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/InputGroup-03")
	tt := newGalleryTester(t, s.View, 1200, 900)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	d := inputExampleState(&s.InputFamily.Examples, "select")
	if got := d.Value.Peek(); got != galleryText("zh-Hans", "inputAddressInitial") {
		t.Fatalf("initial zh-Hans address = %q, want %q", got, galleryText("zh-Hans", "inputAddressInitial"))
	}

	// Switching to English must localize both the province and untouched initial address.
	tt.SetLocale("en")
	tt.Frame()
	if got := d.Choice.Peek(); got != inputProvinces("en")[0] {
		t.Fatalf("province after zh->en = %q, want %q", got, inputProvinces("en")[0])
	}
	if got := d.Value.Peek(); got != galleryText("en", "inputAddressInitial") {
		t.Fatalf("untouched address after zh->en = %q, want %q", got, galleryText("en", "inputAddressInitial"))
	}

	// Once edited by the user, subsequent locale switches must preserve the custom address.
	d.Value.Set("221B Baker St")
	tt.Frame()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if got := d.Value.Peek(); got != "221B Baker St" {
		t.Fatalf("user-edited address overwritten on en->zh = %q", got)
	}
}

func TestRollingAmountEditorFitsExtraDigit(t *testing.T) {
	d := newInputExample("rolling")
	tt := newGalleryTester(t, func() { renderInputExample("rolling", d) }, 320, 140)
	label := galleryText("zh-Hans", "inputSpecRollingLabel")
	mustClick(t, tt, label)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("125.35")
	field, ok := tt.AccessByRole(ui.RoleTextField, label)
	if !ok || !field.Focused || field.Value != "125.35" || field.Bounds.W < 60 {
		t.Fatalf("amount did not fit: %+v", field)
	}
}

func TestNumberErrorKeepsStepperPosition(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/NumberInput-01")
	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.SetLocale("en")
	before, _ := tt.AccessByRole(ui.RoleButton, "Increase")
	mustClick(t, tt, "Quantity")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("999")
	after, _ := tt.AccessByRole(ui.RoleButton, "Increase")
	if before.Bounds != after.Bounds {
		t.Fatalf("stepper moved from %v to %v", before.Bounds, after.Bounds)
	}
}

func TestDecimalFeedbackKeepsBothButtonsStill(t *testing.T) {
	d := newInputExample("decimal")
	tt := newGalleryTester(t, func() { renderInputExample("decimal", d) }, 320, 140)
	tt.SetLocale("en")
	buttons := func() [2]ui.Rect {
		var result [2]ui.Rect
		for i, name := range []string{"Decrease", "Increase"} {
			button, ok := tt.AccessByRole(ui.RoleButton, name)
			if !ok {
				t.Fatalf("missing %s", name)
			}
			result[i] = button.Bounds
		}
		return result
	}
	mustClick(t, tt, "Exact amount")
	before := buttons()
	for _, value := range []string{"1.234", "1.23"} {
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Type(value)
		if got := buttons(); got != before {
			t.Errorf("buttons moved for %s: %v -> %v", value, before, got)
		}
	}
}
