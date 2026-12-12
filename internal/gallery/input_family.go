package gallery

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type inputExample struct {
	Value, Second, Choice                              *ui.Signal[string]
	ChoiceLocale                                       string
	Last, Sent                                         *ui.Signal[string]
	Disabled, ReadOnly, Invalid, Reveal, Busy, Reduced *ui.Signal[bool]
	Code                                               *input.CodeInputState
}

func initialInputValue(id string) string {
	switch strings.TrimPrefix(id, "input-") {
	case "segments":
		return "0571"
	case "number":
		return "5"
	case "rolling":
		return "24.00"
	case "decimal":
		return "12.50"
	case "affixes":
		return "100"
	case "password-disabled":
		return "demo-only"
	}
	return ""
}

func newInputExample(id string) *inputExample {
	value := initialInputValue(id)
	d := &inputExample{
		Value: ui.NewSignal(value), Last: ui.NewSignal(""), Sent: ui.NewSignal(""),
		Disabled: ui.NewSignal(false), ReadOnly: ui.NewSignal(false), Invalid: ui.NewSignal(false),
		Reveal: ui.NewSignal(false), Busy: ui.NewSignal(false), Reduced: ui.NewSignal(false),
	}
	switch strings.TrimPrefix(id, "input-") {
	case "segments":
		d.Second = ui.NewSignal("26888888")
	case "select":
		d.Choice = ui.NewSignal("")
	case "code", "code-digits", "code-uppercase":
		d.Code = input.NewCodeInput(6)
	}
	return d
}

type inputFamilyDemo struct {
	Examples map[string]*inputExample
	Previews map[string]*inputExample
	Modules  map[string]*inputExample
}

func inputExampleState(states *map[string]*inputExample, id string) *inputExample {
	if *states == nil {
		*states = map[string]*inputExample{}
	}
	if (*states)[id] == nil {
		(*states)[id] = newInputExample(id)
	}
	return (*states)[id]
}

type inputSpec struct{ ID, Title, Description string }

func inputSpecs(kind string, lang ...string) []inputSpec {
	language := exampleLocale(lang)
	switch kind {
	case "textarea-fixed":
		return []inputSpec{{"textarea-fixed", galleryText(language, "textAreaFixedTitle"), galleryText(language, "textAreaFixedDescription")}}
	case "textarea-auto":
		return []inputSpec{{"textarea-auto", galleryText(language, "textAreaAutoTitle"), galleryText(language, "textAreaAutoDescription")}}
	case "input-text":
		return []inputSpec{{"plain", galleryText(language, "inputSpecPlainTitle"), galleryText(language, "inputSpecPlainDescription")}}
	case "input-icon":
		return []inputSpec{{"icon", galleryText(language, "inputSpecIconTitle"), galleryText(language, "inputSpecIconDescription")}, {"end-icon", galleryText(language, "inputSpecEndIconTitle"), galleryText(language, "inputSpecEndIconDescription")}}
	case "input-prefix":
		return []inputSpec{{"prefix", galleryText(language, "inputSpecPrefixTitle"), galleryText(language, "inputSpecPrefixDescription")}}
	case "input-affixes":
		return []inputSpec{{"affixes", galleryText(language, "inputSpecAffixesTitle"), galleryText(language, "inputSpecAffixesDescription")}}
	case "input-placeholder":
		return []inputSpec{{"placeholder", galleryText(language, "inputSpecPlaceholderTitle"), galleryText(language, "inputSpecPlaceholderDescription")}}
	case "input-label-help":
		return []inputSpec{{"label-help", galleryText(language, "inputSpecLabelHelpTitle"), galleryText(language, "inputSpecLabelHelpDescription")}}
	case "input-tooltip":
		return []inputSpec{{"tooltip", galleryText(language, "inputSpecTooltipTitle"), galleryText(language, "inputSpecTooltipDescription")}}
	case "input-password":
		return []inputSpec{{"password", galleryText(language, "inputSpecPasswordTitle"), galleryText(language, "inputSpecPasswordDescription")}, {"password-outside", galleryText(language, "inputSpecPasswordOutsideTitle"), galleryText(language, "inputSpecPasswordOutsideDescription")}, {"password-disabled", galleryText(language, "inputSpecPasswordDisabledTitle"), galleryText(language, "inputSpecPasswordDisabledDescription")}}
	case "input-appearance":
		return []inputSpec{{"outlined", galleryText(language, "inputSpecOutlinedTitle"), galleryText(language, "inputSpecOutlinedDescription")}, {"filled", galleryText(language, "inputSpecFilledTitle"), galleryText(language, "inputSpecFilledDescription")}, {"underlined", galleryText(language, "inputSpecUnderlinedTitle"), galleryText(language, "inputSpecUnderlinedDescription")}, {"custom-edge", galleryText(language, "inputSpecCustomEdgeTitle"), galleryText(language, "inputSpecCustomEdgeDescription")}, {"textarea", galleryText(language, "inputSpecTextareaTitle"), galleryText(language, "inputSpecTextareaDescription")}}
	case "input-segments":
		return []inputSpec{{"segments", galleryText(language, "inputSpecSegmentsTitle"), galleryText(language, "inputSpecSegmentsDescription")}}
	case "input-action":
		return []inputSpec{{"action-text", galleryText(language, "inputSpecActionTextTitle"), galleryText(language, "inputSpecActionTextDescription")}, {"action-prefix", galleryText(language, "inputSpecActionPrefixTitle"), galleryText(language, "inputSpecActionPrefixDescription")}}
	case "input-select":
		return []inputSpec{{"select", galleryText(language, "inputSpecSelectTitle"), galleryText(language, "inputSpecSelectDescription")}}
	case "input-loading":
		return []inputSpec{{"loading-icon", galleryText(language, "inputSpecLoadingIconTitle"), galleryText(language, "inputSpecLoadingIconDescription")}, {"loading-text", galleryText(language, "inputSpecLoadingTextTitle"), galleryText(language, "inputSpecLoadingTextDescription")}}
	case "input-code":
		return []inputSpec{{"code-digits", galleryText(language, "inputSpecCodeDigitsTitle"), galleryText(language, "inputSpecCodeDigitsDescription")}, {"code-uppercase", galleryText(language, "inputSpecCodeUppercaseTitle"), galleryText(language, "inputSpecCodeUppercaseDescription")}}
	case "input-number":
		return []inputSpec{
			{"number", galleryText(language, "inputSpecNumberTitle"), galleryText(language, "inputSpecNumberDescription")},
			{"rolling", galleryText(language, "inputSpecRollingTitle"), galleryText(language, "inputSpecRollingDescription")},
			{"decimal", galleryText(language, "inputSpecDecimalTitle"), galleryText(language, "inputSpecDecimalDescription")},
		}
	}
	return nil
}

func inputOptions(id string, d *inputExample, lang ...string) input.Options {
	language := exampleLocale(lang)
	o := input.Options{Label: galleryText(language, "inputOptions01"), Placeholder: galleryText(language, "inputOptions02"), DisabledFunc: d.Disabled.Get, ReadOnlyFunc: d.ReadOnly.Get, InvalidFunc: d.Invalid.Get}
	switch id {
	case "plain":
		o.Label, o.Placeholder = galleryText(language, "inputOptions03"), galleryText(language, "inputOptions04")
	case "icon":
		o.Label, o.Placeholder, o.Icon = galleryText(language, "inputOptions05"), galleryText(language, "inputOptions06"), icons.Search()
	case "end-icon":
		o.Label, o.Placeholder, o.EndIcon = galleryText(language, "inputOptions07"), "name@example.com", icons.Mail()
	case "prefix":
		o.Label, o.Placeholder, o.Prefix = galleryText(language, "inputOptions08"), galleryText(language, "inputOptions09"), "$"
	case "affixes":
		o.Label, o.Prefix, o.Suffix = galleryText(language, "inputOptions10"), "¥", galleryText(language, "inputMonthlySuffix")
	case "placeholder":
		o.Label, o.Placeholder = galleryText(language, "inputOptions11"), galleryText(language, "inputOptions13")
	case "label-help":
		o.Label, o.Placeholder = galleryText(language, "inputOptions12"), galleryText(language, "inputOptions13")
	case "tooltip":
		o.Label, o.Placeholder = galleryText(language, "inputOptions14"), galleryText(language, "inputOptions15")
	case "password":
		o.Label, o.Placeholder, o.Password, o.Reveal = galleryText(language, "inputOptions16"), galleryText(language, "inputOptions17"), true, d.Reveal
	case "password-outside":
		o.Label, o.Placeholder, o.PasswordFunc = galleryText(language, "inputOptions18"), galleryText(language, "inputOptions19"), func() bool { return !d.Reveal.Get() }
	case "password-disabled":
		o.DisabledFunc = nil
		o.Label, o.Password, o.Disabled = galleryText(language, "inputOptions20"), true, true
	case "filled":
		o.Appearance = input.Filled
	case "underlined":
		o.Appearance = input.Underlined
	case "custom-edge":
		o.Label = galleryText(language, "inputOptions21")
	case "action-text":
		o.Label, o.Placeholder = galleryText(language, "inputOptions22"), galleryText(language, "inputOptions23")
	case "action-prefix":
		o.Label, o.Placeholder, o.Prefix = galleryText(language, "inputOptions24"), "example.com", "https://"
	case "select":
		o.Label, o.Placeholder = galleryText(language, "inputOptions25"), galleryText(language, "inputOptions26")
	case "loading-icon", "loading-text":
		o.Label, o.Placeholder = galleryText(language, "inputOptions27"), galleryText(language, "inputOptions28")
	}
	return o
}

func (s *State) inputDetail(kind string) documentDetail {
	specs := inputSpecs(kind, s.locale)
	stages := make([]documentStage, 0, len(specs))
	states := &s.InputFamily.Examples
	if s.Browser.ModuleStageOnly {
		states = &s.InputFamily.Modules
	}
	previewWidth := float32(420)
	if kind == "textarea-fixed" || kind == "textarea-auto" {
		previewWidth = 560
	}
	for _, spec := range specs {
		d := inputExampleState(states, spec.ID)
		stage := documentStage{
			ID:    spec.ID,
			Title: spec.Title,
			Preview: func(width float32) {
				content := s.previewWidth(width)
				col := ui.Column().Style(style.Width(style.Fill), style.MaxWidth(func() float32 {
					return min(previewWidth, max(0, content()-2*documentExampleInset))
				}), style.MinWidth(0), style.Gap(12))
				if kind == "input-code" || kind == "input-number" {
					col.Style(style.Align(style.Center))
				}
				col.Children(func() { renderInputExample(spec.ID, d) })
			},
			Settings: func() {
				c := ui.Current()
				ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
					checkbox.Checkbox(d.Disabled, checkbox.Options{LabelFunc: func() string { return galleryText(c.Locale(), "inputSections01") }})
					if kind != "input-number" || spec.ID == "rolling" {
						checkbox.Checkbox(d.ReadOnly, checkbox.Options{LabelFunc: func() string { return galleryText(c.Locale(), "inputSections02") }})
					}
					if spec.ID == "rolling" {
						checkbox.Checkbox(d.Reduced, checkbox.Options{LabelFunc: func() string { return badgeCopy(c.Locale(), "OptReduceMotion") }})
					}
					if kind == "input-loading" {
						checkbox.Checkbox(d.Busy, checkbox.Options{LabelFunc: func() string { return galleryText(c.Locale(), "inputSections03") }})
					} else if kind != "input-code" && kind != "input-number" {
						checkbox.Checkbox(d.Invalid, checkbox.Options{LabelFunc: func() string { return galleryText(c.Locale(), "inputSections04") }})
					}
				})
			},
		}
		if kind == "input-action" || kind == "input-loading" {
			stage.Feedback = func() {
				c := ui.Current()
				ui.Show(func() bool { return d.Last.Get() != "" }, func() {
					ui.Text(func() string { return galleryText(c.Locale(), d.Last.Get(), map[string]any{"value": d.Sent.Get()}) }).Role(ui.RoleStatus).Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Body) }), style.LineHeight(1.6))
				})
			}
		}
		stages = append(stages, stage)
	}
	return documentDetail{
		Stages: stages,
		BuildCode: func() string {
			language := s.locale
			var parts []string
			for _, spec := range inputSpecs(kind, language) {
				snippet := inputCode(spec.ID, (*states)[spec.ID], language)
				if len(specs) > 1 {
					parts = append(parts, "// "+spec.Title+"\n"+snippet)
				} else {
					parts = append(parts, snippet)
				}
			}
			return strings.Join(parts, "\n\n")
		},
	}
}

func inputProvinces(language string) []string {
	return []string{
		galleryText(language, "inputProvinceZhejiang"),
		galleryText(language, "inputProvinceJiangsu"),
		galleryText(language, "inputProvinceShanghai"),
	}
}

func renderInputExample(id string, d *inputExample) {
	c := ui.Current()
	msg := func(key string) func() string { return func() string { return galleryText(c.Locale(), key) } }
	if id == "textarea-fixed" || id == "textarea-auto" {
		o := textAreaOptions(id, ui.Untrack(c.Locale))
		o.LabelFunc, o.PlaceholderFunc = msg("textAreaLabel"), msg("textAreaPlaceholder")
		o.DisabledFunc, o.ReadOnlyFunc, o.InvalidFunc = d.Disabled.Get, d.ReadOnly.Get, d.Invalid.Get
		textarea.TextArea(d.Value, o)
		return
	}
	o := inputOptions(id, d, ui.Untrack(c.Locale))
	labels := ui.NewMemo(func() [3]string {
		localized := inputOptions(id, d, c.Locale())
		return [3]string{localized.Label, localized.Placeholder, localized.Suffix}
	})
	o.LabelFunc = func() string { return labels.Get()[0] }
	o.PlaceholderFunc = func() string { return labels.Get()[1] }
	if id == "affixes" {
		o.SuffixFunc = func() string { return labels.Get()[2] }
	}
	switch id {
	case "label-help":
		input.SettingRow(input.FieldOptions{
			LabelFunc: msg("renderInputExample02"), HelpFunc: msg("renderInputExample03"), Stacked: true,
			ErrorFunc: func() string {
				if d.Invalid.Get() {
					return galleryText(c.Locale(), "renderInputExample01")
				}
				return ""
			},
		}, func() ui.Element { return input.Input(d.Value, o).Element })
	case "tooltip":
		input.Input(d.Value, o).Tooltip(msg("renderInputExample04"))
	case "password", "password-disabled":
		input.PasswordInput(d.Value, o)
	case "password-outside":
		ui.Row().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() { input.Input(d.Value, o) })
			button.Button(func() string {
				if d.Reveal.Get() {
					return galleryText(c.Locale(), "renderInputExample06")
				}
				return galleryText(c.Locale(), "renderInputExample05")
			}, button.Options{Style: button.Style{DisabledFunc: d.Disabled.Get}}).OnClick(func() { d.Reveal.Set(!d.Reveal.Peek()) })
		})
	case "custom-edge":
		tok := theme.TokensOf()
		o.BorderColorFunc = func() style.Color { return tok.Get().Brand.Primary.Alpha(.6) }
		input.Input(d.Value, o)
	case "textarea":
		input.StyleInput(ui.TextArea(d.Value)).Placeholder(msg("renderInputExample08")).ReadOnly(d.ReadOnly).Style(style.Height(100)).Label(msg("renderInputExample07")).Disabled(d.Disabled).Invalid(d.Invalid)
	case "segments":
		segment := func(label, placeholder string) input.Options {
			return input.Options{LabelFunc: msg(label), PlaceholderFunc: msg(placeholder), DisabledFunc: d.Disabled.Get, ReadOnlyFunc: d.ReadOnly.Get, InvalidFunc: d.Invalid.Get}
		}
		input.InputGroup(msg("renderInputExample09"), []input.InputSegment{
			{ID: "area", Value: d.Value, Width: 88, Options: segment("renderInputExample10", "renderInputExample11")},
			{ID: "phone", Value: d.Second, Options: segment("renderInputExample12", "renderInputExample13")},
		})
	case "select":
		editor := input.SelectInput(d.Choice, func() []string { return inputProvinces(c.Locale()) }, d.Value, input.SelectInputOptions{Input: o, SelectLabelFunc: msg("renderInputExample14")})
		if d.Choice.Peek() == "" {
			// A route can mount before the window publishes its new locale.
			// Seed once on the original editor, then leave the address to its owner.
			c.Post(func() {
				if !editor.Valid() || d.Choice.Peek() != "" {
					return
				}
				language := c.Locale()
				if d.Value.Peek() == "" {
					d.Value.Set(galleryText(language, "inputAddressInitial"))
				}
				d.ChoiceLocale = language
				d.Choice.Set(inputProvinces(language)[0])
			})
		}
		ui.Watch(c.Locale, func(language, _ string) {
			choice := d.Choice.Peek()
			if choice == "" || language == d.ChoiceLocale {
				return
			}
			i := max(0, slices.Index(inputProvinces(d.ChoiceLocale), choice))
			d.ChoiceLocale = language
			d.Choice.Set(inputProvinces(language)[i])
		})
	case "action-text", "action-prefix", "loading-icon", "loading-text":
		progress := id == "loading-icon" || id == "loading-text"
		action := input.ActionInputOptions{Input: o, ActionFunc: msg("renderInputExample15"), Progress: progress, BusyFunc: d.Busy.Get, Variant: button.Primary}
		if id == "action-prefix" || id == "loading-icon" {
			action.ActionFunc, action.Icon, action.IconOnly = msg("renderInputExample16"), icons.Search(), true
		}
		if id == "action-prefix" {
			action.Variant = button.Neutral
		}
		if id == "loading-text" {
			action.ActionFunc = msg("renderInputExample17")
		}
		action.OnSubmit = func(value string) {
			d.Sent.Set(value)
			if value == "" {
				d.Last.Set("inputSubmittedEmpty")
			} else {
				d.Last.Set("renderInputExample18")
			}
			if progress {
				d.Busy.Set(true)
			}
		}
		input.ActionInput(d.Value, action)
	case "code-digits", "code-uppercase":
		label, key := msg("renderInputExample20"), "verification-code-digits"
		if id == "code-uppercase" {
			label, key = msg("renderInputExample21"), "verification-code-uppercase"
		}
		input.CodeInput(d.Code, input.CodeInputOptions{LabelFunc: label, Uppercase: id == "code-uppercase", DisabledFunc: d.Disabled.Get, ReadOnlyFunc: d.ReadOnly.Get}).Key(key)
		ui.Show(d.Code.Complete, func() {
			ui.Text(msg("renderInputExample22")).Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Caption) }), style.TextColor(style.Palette.TextMuted))
		})
	case "rolling", "number", "decimal":
		ui.Row().Style(style.Width(240), style.MaxWidth(style.Percent(100)), style.Justify(style.Center)).Children(func() {
			if id == "rolling" {
				input.NumberInput(d.Value, input.NumberOptions{
					LabelFunc: msg("inputSpecRollingLabel"), Prefix: "$", Min: "0.00", Max: "500.00", Step: "1.00", Scrub: true,
					DisabledFunc: d.Disabled.Get, ReadOnlyFunc: d.ReadOnly.Get, ReduceMotionFunc: d.Reduced.Get,
				})
				return
			}
			lo, hi, step, label := "0", "10", "1", msg("renderInputExample23")
			if id == "decimal" {
				lo, hi, step, label = "0.00", "100.00", "0.05", msg("renderInputExample24")
			}
			input.DecimalInput(d.Value, input.DecimalInputOptions{LabelFunc: label, Min: lo, Max: hi, Step: step, DisabledFunc: d.Disabled.Get})
		})
	default:
		input.Input(d.Value, o)
	}
}

func inputCatalogEntry(index int, id, name, module, purpose string) CatalogEntry {
	topic := "input"
	guide := "input"
	if id == "textarea-fixed" || id == "textarea-auto" {
		topic = "textarea"
		guide = "textarea"
	}
	return CatalogEntry{Index: index, ID: id, Name: name, ShortName: name, Purpose: purpose, NavigationGroup: "基础控件", NavigationModule: module, Category: "输入与选择", Topic: topic, Guide: guide, sourceFile: "input_family.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.inputDetail(id), d.ContentWidth)
		},
		sections: func(s *State) documentDetail { return s.inputDetail(id) },
	}
}

func selectInputPreview(id string) catalogCardRenderer {
	if id == floatInputID {
		return func(s *State) { renderFloatInputPreview(&s.FloatInputs.Preview) }
	}
	if id == autoValueInputID {
		return func(s *State) { renderAutoValueInputPreview(&s.AutoValueInputs.Preview) }
	}
	specs := inputSpecs(id)
	if len(specs) == 0 {
		return nil
	}
	specID := specs[0].ID
	return func(s *State) {
		renderInputExample(specID, inputExampleState(&s.InputFamily.Previews, id))
	}
}

func inputContract(kind string, lang ...string) string {
	language := exampleLocale(lang)
	switch kind {
	case "textarea-fixed", "textarea-auto":
		return galleryText(language, "textAreaContract")
	case "input-code":
		return galleryText(language, "inputContract01")
	case "input-number":
		return galleryText(language, "inputContract02")
	case "input-password":
		return galleryText(language, "inputContract03")
	case "input-loading":
		return galleryText(language, "inputContract04")
	case "input-segments", "input-select":
		return galleryText(language, "inputContract05")
	default:
		return galleryText(language, "inputContract06")
	}
}
func inputAPI(kind string, lang ...string) []string {
	language := exampleLocale(lang)
	if kind == "textarea-fixed" || kind == "textarea-auto" {
		return []string{"TextArea(value *ui.Signal[string], textarea.Options) → *ui.TextAreaElement", galleryText(language, "textAreaAPI"), galleryText(language, "textAreaOwnership")}
	}
	if kind == "input-code" {
		return []string{"CodeInput(*CodeInputState, CodeInputOptions) → ui.Element", galleryText(language, "inputAPI01"), galleryText(language, "inputAPI02")}
	}
	if kind == "input-number" {
		return []string{
			"DecimalInput(value *ui.Signal[string], DecimalInputOptions) → ui.Element",
			galleryText(language, "inputAPI03"),
			galleryText(language, "inputAPI04"),
			"NumberInput(value *ui.Signal[string], NumberOptions) → ui.Element",
			galleryText(language, "inputAPI10"),
		}
	}
	signature := "Input(value *ui.Signal[string], input.Options) → *ui.TextInputElement"
	switch kind {
	case "input-password":
		signature = "PasswordInput(value *ui.Signal[string], input.Options) → *ui.TextInputElement"
	case "input-segments":
		signature = "InputGroup(label, []InputSegment) → ui.Element"
	case "input-select":
		signature = "SelectInput(selection, choices, value, SelectInputOptions) → *ui.TextInputElement"
	case "input-action", "input-loading":
		signature = "ActionInput(value *ui.Signal[string], ActionInputOptions) → *ui.TextInputElement"
	}
	return []string{signature, galleryText(language, "inputOptionsReference"), inputContract(kind, language)}
}
