package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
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
					tt := newGalleryTester(t, s.View, float32(width), 844)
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
	s.RestoreBrowserLocation("#components/input-prefix")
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
	s.RestoreBrowserLocation("#components/input-prefix")
	tt.Frame()
	if d.Value.Get() != "123" || !d.ReadOnly.Get() {
		t.Fatal("returning lost the original field state")
	}
}

func TestInputCodeGalleryCompositionAndPasteKeepOriginalDraft(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/input-code")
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
	s.RestoreBrowserLocation("#components/input-code")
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
	mustClick(t, tt, "Province")
	mustClick(t, tt, "Jiangsu")
	if selectInput.Choice.Get() != "Jiangsu" || selectInput.Value.Get() != "Xihu District, Hangzhou" {
		t.Fatalf("selecting a province changed the address or did not select: %+v", selectInput)
	}
	tt.SetLocale("zh-Hans")
	if selectInput.Choice.Get() != "江苏" || selectInput.Value.Get() != "Xihu District, Hangzhou" {
		t.Fatalf("language switch changed choice identity or address: %+v", selectInput)
	}
	mustClick(t, tt, "详细地址")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	tt.SetLocale("en")
	if !tt.Focused("Street address") || selectInput.Choice.Get() != "Jiangsu" || selectInput.Value.Get() != "" {
		t.Fatal("switching languages replaced the cleared address or changed its owner")
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if selectInput.Value.Get() != "Xihu District, Hangzhou" {
		t.Fatal("language switch lost the address editor's native undo history")
	}
}

func TestInputActionGalleryReadOnlyDraftCanBeSubmittedByKeyboard(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/input-action")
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
	s.RestoreBrowserLocation("#components/input-number")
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
			if !tt.HasText("Check the project name.") || !strings.Contains(code, `Help:    prop.Str("Use a name you can recognize.")`) {
				t.Fatal("English field help/error or compiled usage mismatch")
			}
		}
	}
}

func TestTextAreaGalleryKeepsDraftUndoAndSeparateForms(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/textarea-auto")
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
	s.RestoreBrowserLocation("#components/textarea-fixed")
	tt.Frame()
	fixed := inputExampleState(&s.InputFamily.Examples, "textarea-fixed")
	if fixed.Value.Get() != "" || fixed.ReadOnly.Get() {
		t.Fatal("auto-growing form leaked its draft or settings into the fixed form")
	}
	s.RestoreBrowserLocation("#components/textarea-auto")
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
			s.RestoreBrowserLocation("#components/" + tc.id)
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
			copyLabel := galleryText("zh-Hans", "codeAction", map[string]any{
				"action": galleryText("zh-Hans", "documentCodeCopy"), "example": tc.code + " · Go",
			})
			s.documentState().Scroll.ScrollTo(0, s.documentState().Scroll.MaxY())
			tt.Frame()
			mustClick(t, tt, copyLabel)
			source := tt.Clipboard()
			if source != compiledExample(tc.code) || !strings.Contains(source, "textarea.TextArea(") || !strings.Contains(source, tc.minLines) || !strings.Contains(source, tc.maxLines) {
				t.Fatalf("copied code did not match canonical %s example:\n%s", tc.code, source)
			}
			s.documentState().Scroll.ScrollTo(0, 0)
			tt.Frame()
			mustClick(t, tt, "展示错误状态")
			editor, ok = tt.AccessNamed("多行正文")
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
	d := newInputExample("plain")
	builds := 0
	tt := newGalleryTester(t, func() {
		builds++
		renderInputExample("plain", d)
	}, 420, 160)
	tt.SetLocale("zh-Hans")
	label := prop.ReadText(inputOptions("plain", d, "zh-Hans").Label)
	mustClick(t, tt, label)
	tt.Type("a")
	tt.Compose("pin", 3)
	before := builds
	d.Invalid.Set(true)
	tt.Frame()
	field, ok := tt.AccessNamed(label)
	if !ok || !field.Focused || !field.Invalid || d.Value.Get() != "a" || builds != before {
		t.Fatalf("validation interrupted the field: %+v, %q", field, d.Value.Get())
	}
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
		{"switch-text-icon", "switchLabel", "switchDisable"},
		{"switch-autosave", "switchNotifications", "switchSimulateFailure"},
		{"toggle-group-formatting", "toggleGroupSpecimen", "toggleGroupReverse"},
		{"toggle-group-labels", "toggleGroupRegex", "toggleGroupBlockLast"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			id := tc.id
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + id)
			tt := newGalleryTester(t, s.View, 1280, 940)
			entry, ok := LookupCatalogID(id)
			if !ok || !tt.HasText(entry.Code) {
				t.Fatalf("missing initial page %q", id)
			}
			s.RestoreBrowserHistory("#components/textarea-auto")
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

			s.RestoreBrowserHistory("#components/" + id)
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
	s.RestoreBrowserLocation("#components/textarea-auto")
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
