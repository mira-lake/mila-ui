package gallery

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type inputExample struct {
	Value, Second, Choice, ChoiceLocale, Last, Sent string
	Disabled, ReadOnly, Invalid, Reveal, Busy       bool
	Reduced                                         bool
	Code                                            *input.CodeInputState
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
		d := &inputExample{Code: input.NewCodeInput(6)}
		switch strings.TrimPrefix(id, "input-") {
		case "segments":
			d.Value, d.Second = "0571", "26888888"
		case "number":
			d.Value = "5"
		case "rolling":
			d.Value = "24.00"
		case "decimal":
			d.Value = "12.50"
		case "affixes":
			d.Value = "100"
		case "password-disabled":
			d.Value = "demo-only"
		}
		(*states)[id] = d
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
	o := input.Options{Label: galleryText(language, "inputOptions01"), Placeholder: galleryText(language, "inputOptions02"), Disabled: d.Disabled, ReadOnly: d.ReadOnly, Invalid: d.Invalid}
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
		o.Label, o.Placeholder, o.Password, o.Reveal = galleryText(language, "inputOptions16"), galleryText(language, "inputOptions17"), true, &d.Reveal
	case "password-outside":
		o.Label, o.Placeholder, o.Password = galleryText(language, "inputOptions18"), galleryText(language, "inputOptions19"), !d.Reveal
	case "password-disabled":
		o.Label, o.Password, o.Disabled = galleryText(language, "inputOptions20"), true, true
	case "filled":
		o.Appearance = input.InputFilled
	case "underlined":
		o.Appearance = input.InputUnderlined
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

const (
	inputCodeDisabled = 1 << iota
	inputCodeReadOnly
	inputCodeInvalid
	inputCodeReduced
)

func inputCodeFlags(d *inputExample) byte {
	if d == nil {
		return 0
	}
	var flags byte
	if d.Disabled {
		flags |= inputCodeDisabled
	}
	if d.ReadOnly {
		flags |= inputCodeReadOnly
	}
	if d.Invalid {
		flags |= inputCodeInvalid
	}
	if d.Reduced {
		flags |= inputCodeReduced
	}
	return flags
}

func (s *State) inputDetail(kind string) documentDetail {
	specs := inputSpecs(kind, s.locale)
	stages := make([]documentStage, 0, len(specs))
	var codeFlags strings.Builder
	codeFlags.Grow(len(specs))
	states := &s.InputFamily.Examples
	if s.Browser.ModuleStageOnly {
		states = &s.InputFamily.Modules
	}
	previewWidth := float32(420)
	if kind == "textarea-fixed" || kind == "textarea-auto" {
		previewWidth = 560
	}
	for _, spec := range specs {
		spec := spec
		d := inputExampleState(states, spec.ID)
		codeFlags.WriteByte(inputCodeFlags(s.InputFamily.Examples[spec.ID]))
		stage := documentStage{
			ID:    spec.ID,
			Title: spec.Title,
			Preview: func(c *ui.Context, width float32) {
				col := ui.Column(c).Width(min(previewWidth, max(float32(0), width-48))).MinWidth(0).Gap(12)
				if kind == "input-code" || kind == "input-number" {
					col.AlignItems(ui.Center)
				}
				col.Children(func() { renderInputExample(c, spec.ID, d) })
			},
			Settings: func(c *ui.Context) {
				ui.Row(c).Wrap().Gap(16).Children(func() {
					checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: galleryText(c.Locale(), "inputSections01")})
					if kind != "input-number" || spec.ID == "rolling" {
						checkbox.Checkbox(c, &d.ReadOnly, checkbox.Options{Label: galleryText(c.Locale(), "inputSections02")})
					}
					if spec.ID == "rolling" {
						checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: badgeCopy(c.Locale(), "OptReduceMotion")})
					}
					if kind == "input-loading" {
						checkbox.Checkbox(c, &d.Busy, checkbox.Options{Label: galleryText(c.Locale(), "inputSections03")})
					} else if kind != "input-code" && kind != "input-number" {
						checkbox.Checkbox(c, &d.Invalid, checkbox.Options{Label: galleryText(c.Locale(), "inputSections04")})
					}
				})
			},
		}
		if d.Last != "" {
			stage.Feedback = func(c *ui.Context) {
				ui.Text(c, galleryText(c.Locale(), d.Last, map[string]any{"value": d.Sent})).Role(ui.RoleStatus).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.6)
			}
		}
		stages = append(stages, stage)
	}
	key := struct{ language, flags string }{language: s.locale, flags: codeFlags.String()}
	return documentDetail{
		Stages:  stages,
		CodeKey: key,
		BuildCode: func() string {
			var parts []string
			for i, spec := range specs {
				flags := key.flags[i]
				d := inputExample{
					Disabled: flags&inputCodeDisabled != 0,
					ReadOnly: flags&inputCodeReadOnly != 0,
					Invalid:  flags&inputCodeInvalid != 0,
					Reduced:  flags&inputCodeReduced != 0,
				}
				snippet := inputCode(spec.ID, &d, key.language)
				if len(specs) > 1 {
					if i > 0 {
						snippet = strings.TrimPrefix(snippet, "// value and flags belong to the retained host model.\n")
					}
					if varName := mergedInputVarName(spec.ID); varName != "" {
						snippet = strings.ReplaceAll(snippet, "&value", "&"+varName)
					}
					parts = append(parts, "// "+spec.Title+"\n"+snippet)
				} else {
					parts = append(parts, snippet)
				}
			}
			return strings.Join(parts, "\n\n")
		},
	}
}

func mergedInputVarName(id string) string {
	var b strings.Builder
	upper := false
	for _, r := range id {
		if r == '-' || r == '_' {
			upper = true
			continue
		}
		if upper {
			if r >= 'a' && r <= 'z' {
				r -= 'a' - 'A'
			}
			upper = false
		}
		b.WriteRune(r)
	}
	if b.Len() == 0 {
		return ""
	}
	return b.String() + "Value"
}

func inputProvinces(language string) []string {
	return []string{
		galleryText(language, "inputProvinceZhejiang"),
		galleryText(language, "inputProvinceJiangsu"),
		galleryText(language, "inputProvinceShanghai"),
	}
}

func renderInputExample(c *ui.Context, id string, d *inputExample) {
	if id == "textarea-fixed" || id == "textarea-auto" {
		textarea.TextArea(c, &d.Value, textAreaOptions(id, d, c.Locale()))
		return
	}
	o := inputOptions(id, d, c.Locale())
	switch id {
	case "label-help":
		errorText := ""
		if d.Invalid {
			errorText = galleryText(c.Locale(), "renderInputExample01")
		}
		input.SettingRow(c, input.FieldOptions{Label: galleryText(c.Locale(), "renderInputExample02"), Help: galleryText(c.Locale(), "renderInputExample03"), Error: errorText, Stacked: true}, func() ui.Element { return input.Input(c, &d.Value, o) })
	case "tooltip":
		input.Input(c, &d.Value, o).Tooltip(galleryText(c.Locale(), "renderInputExample04"))
	case "password", "password-disabled":
		input.PasswordInput(c, &d.Value, o)
	case "password-outside":
		ui.Row(c).FillWidth().Gap(8).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Children(func() { input.Input(c, &d.Value, o) })
			label := galleryText(c.Locale(), "renderInputExample05")
			if d.Reveal {
				label = galleryText(c.Locale(), "renderInputExample06")
			}
			button.Button(c, label, button.Options{Style: button.Style{Disabled: d.Disabled}}).OnClick(func() { d.Reveal = !d.Reveal })
		})
	case "custom-edge":
		edge := theme.TokensOf(c).Brand.Primary.Alpha(.6)
		o.BorderColor = &edge
		input.Input(c, &d.Value, o)
	case "textarea":
		input.StyleInput(c, ui.TextArea(c, &d.Value)).Height(100).Label(galleryText(c.Locale(), "renderInputExample07")).Placeholder(galleryText(c.Locale(), "renderInputExample08")).Disabled(d.Disabled).ReadOnly(d.ReadOnly).Invalid(d.Invalid)
	case "segments":
		input.InputGroup(c, galleryText(c.Locale(), "renderInputExample09"), []input.InputSegment{
			{ID: "area", Value: &d.Value, Width: 88, Options: input.Options{Label: galleryText(c.Locale(), "renderInputExample10"), Placeholder: galleryText(c.Locale(), "renderInputExample11"), Disabled: d.Disabled, ReadOnly: d.ReadOnly, Invalid: d.Invalid}},
			{ID: "phone", Value: &d.Second, Options: input.Options{Label: galleryText(c.Locale(), "renderInputExample12"), Placeholder: galleryText(c.Locale(), "renderInputExample13"), Disabled: d.Disabled, ReadOnly: d.ReadOnly, Invalid: d.Invalid}},
		})
	case "select":
		language := c.Locale()
		choices := inputProvinces(language)
		if d.Choice == "" {
			d.Value = galleryText(language, "inputAddressInitial")
			d.Choice, d.ChoiceLocale = choices[0], language
		} else if language != d.ChoiceLocale {
			i := max(0, slices.Index(inputProvinces(d.ChoiceLocale), d.Choice))
			d.Choice, d.ChoiceLocale = choices[i], language
		}
		input.SelectInput(c, &d.Choice, choices, &d.Value, input.SelectInputOptions{Input: o, SelectLabel: galleryText(language, "renderInputExample14")})
	case "action-text", "action-prefix", "loading-icon", "loading-text":
		action, icon, iconOnly, progress := galleryText(c.Locale(), "renderInputExample15"), (*ui.SVG)(nil), false, false
		if id == "action-prefix" || id == "loading-icon" {
			action, icon, iconOnly = galleryText(c.Locale(), "renderInputExample16"), icons.Search(), true
		}
		if id == "loading-text" {
			action = galleryText(c.Locale(), "renderInputExample17")
		}
		if id == "loading-icon" || id == "loading-text" {
			progress = true
		}
		variant := button.Primary
		if id == "action-prefix" {
			variant = button.Neutral
		}
		input.ActionInput(c, &d.Value, input.ActionInputOptions{Input: o, Action: action, Icon: icon, IconOnly: iconOnly, Progress: progress, Busy: d.Busy, Variant: variant, Submit: func(value string) {
			d.Sent = value
			d.Last = "renderInputExample18"
			if value == "" {
				d.Last = "inputSubmittedEmpty"
			}
			if progress {
				d.Busy = true
			}
		}})
	case "code-digits", "code-uppercase":
		label := galleryText(c.Locale(), "renderInputExample20")
		if id == "code-uppercase" {
			label = galleryText(c.Locale(), "renderInputExample21")
		}
		input.CodeInput(c, d.Code, input.CodeInputOptions{Label: label, Uppercase: id == "code-uppercase", Disabled: d.Disabled, ReadOnly: d.ReadOnly})
		if d.Code.Complete() {
			ui.Text(c, galleryText(c.Locale(), "renderInputExample22")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
		}
	case "rolling":
		ui.Column(c).MaxWidth(240).MaxWidthPercent(100).AlignItems(ui.Center).Children(func() {
			input.NumberInput(c, &d.Value, input.NumberOptions{
				Label:        galleryText(c.Locale(), "inputSpecRollingLabel"),
				Prefix:       "$",
				Min:          "0.00",
				Max:          "500.00",
				Step:         "1.00",
				Scrub:        true,
				Disabled:     d.Disabled,
				ReadOnly:     d.ReadOnly,
				ReduceMotion: d.Reduced,
			})
		})
	case "number", "decimal":
		lo, hi, step, label := "0", "10", "1", galleryText(c.Locale(), "renderInputExample23")
		if id == "decimal" {
			lo, hi, step, label = "0.00", "100.00", "0.05", galleryText(c.Locale(), "renderInputExample24")
		}
		ui.Column(c).MaxWidth(240).MaxWidthPercent(100).AlignItems(ui.Center).Children(func() {
			input.DecimalInput(c, &d.Value, input.DecimalInputOptions{Label: label, Min: lo, Max: hi, Step: step, Disabled: d.Disabled})
		})
	default:
		input.Input(c, &d.Value, o)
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
		render: func(s *State, c *ui.Context, d demoSize) {
			s.renderDocumentDetail(c, s.inputDetail(id), d.ContentWidth)
		},
		sections: func(s *State) documentDetail { return s.inputDetail(id) },
	}
}
func selectInputPreview(id string) catalogCardRenderer {
	if id == floatInputID {
		return func(s *State, c *ui.Context) { renderFloatInputPreview(c, &s.FloatInputs.Preview) }
	}
	if id == autoValueInputID {
		return func(s *State, c *ui.Context) { renderAutoValueInputPreview(c, &s.AutoValueInputs.Preview) }
	}
	specs := inputSpecs(id)
	if len(specs) == 0 {
		return nil
	}
	specID := specs[0].ID
	return func(s *State, c *ui.Context) {
		renderInputExample(c, specID, inputExampleState(&s.InputFamily.Previews, id))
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
		return []string{"TextArea(c, value *string, textarea.Options) → ui.Element", galleryText(language, "textAreaAPI"), galleryText(language, "textAreaOwnership")}
	}
	if kind == "input-code" {
		return []string{"CodeInput(c, *CodeInputState, CodeInputOptions) → ui.Element", galleryText(language, "inputAPI01"), galleryText(language, "inputAPI02")}
	}
	if kind == "input-number" {
		return []string{
			"DecimalInput(c, value *string, DecimalInputOptions) → ui.Element",
			galleryText(language, "inputAPI03"),
			galleryText(language, "inputAPI04"),
			"NumberInput(c, value *string, NumberOptions) → ui.Element",
			galleryText(language, "inputAPI10"),
		}
	}
	signature := galleryText(language, "inputAPI05")
	switch kind {
	case "input-password":
		signature = galleryText(language, "inputAPI06")
	case "input-segments":
		signature = galleryText(language, "inputAPI07")
	case "input-select":
		signature = "SelectInput(c, selection, choices, value, SelectInputOptions) → ui.Element"
	case "input-action", "input-loading":
		signature = galleryText(language, "inputAPI08")
	}
	return []string{signature, galleryText(language, "inputOptionsReference"), galleryText(language, "inputAPI09")}
}
