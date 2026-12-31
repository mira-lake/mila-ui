package gallery

import (
	"math"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/codeinput"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/numberinput"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type inputExample struct {
	Value, Second, Choice                              *ui.Signal[string]
	ChoiceLocale                                       string
	Last, Sent                                         *ui.Signal[string]
	Disabled, ReadOnly, Invalid, Reveal, Busy, Reduced *ui.Signal[bool]
	Code                                               *codeinput.State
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
		d.Code = codeinput.NewState(6)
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
	o := input.Options{
		Label:       prop.Str(galleryText(language, "inputOptions01")),
		Placeholder: prop.Str(galleryText(language, "inputOptions02")),
		ReadOnly:    d.ReadOnly.Get,
		Invalid:     d.Invalid.Get,
	}
	switch id {
	case "plain":
		o.Label, o.Placeholder = prop.Str(galleryText(language, "inputOptions03")), prop.Str(galleryText(language, "inputOptions04"))
	case "icon":
		o.Label, o.Placeholder, o.Icon = prop.Str(galleryText(language, "inputOptions05")), prop.Str(galleryText(language, "inputOptions06")), icons.Search
	case "end-icon":
		o.Label, o.Placeholder, o.EndIcon = prop.Str(galleryText(language, "inputOptions07")), prop.Str("name@example.com"), icons.Mail
	case "prefix":
		o.Label, o.Placeholder, o.Prefix = prop.Str(galleryText(language, "inputOptions08")), prop.Str(galleryText(language, "inputOptions09")), prop.Str("$")
	case "affixes":
		o.Label, o.Prefix, o.Suffix = prop.Str(galleryText(language, "inputOptions10")), prop.Str("¥"), prop.Str(galleryText(language, "inputMonthlySuffix"))
	case "placeholder":
		o.Label, o.Placeholder = prop.Str(galleryText(language, "inputOptions11")), prop.Str(galleryText(language, "inputOptions13"))
	case "label-help":
		o.Label, o.Placeholder = prop.Str(galleryText(language, "inputOptions12")), prop.Str(galleryText(language, "inputOptions13"))
	case "tooltip":
		o.Label, o.Placeholder = prop.Str(galleryText(language, "inputOptions14")), prop.Str(galleryText(language, "inputOptions15"))
	case "password":
		o.Label, o.Placeholder, o.Password, o.Reveal = prop.Str(galleryText(language, "inputOptions16")), prop.Str(galleryText(language, "inputOptions17")), true, d.Reveal
	case "password-outside":
		o.Label, o.Placeholder = prop.Str(galleryText(language, "inputOptions18")), prop.Str(galleryText(language, "inputOptions19"))
	case "password-disabled":
		o.Label, o.Password = prop.Str(galleryText(language, "inputOptions20")), true
	case "filled":
		o.Appearance = input.Filled
	case "underlined":
		o.Appearance = input.Underlined
	case "custom-edge":
		o.Label = prop.Str(galleryText(language, "inputOptions21"))
	case "action-text":
		o.Label, o.Placeholder = prop.Str(galleryText(language, "inputOptions22")), prop.Str(galleryText(language, "inputOptions23"))
	case "action-prefix":
		o.Label, o.Placeholder, o.Prefix = prop.Str(galleryText(language, "inputOptions24")), prop.Str("example.com"), prop.Str("https://")
	case "select":
		o.Label, o.Placeholder = prop.Str(galleryText(language, "inputOptions25")), prop.Str(galleryText(language, "inputOptions26"))
	case "loading-icon", "loading-text":
		o.Label, o.Placeholder = prop.Str(galleryText(language, "inputOptions27")), prop.Str(galleryText(language, "inputOptions28"))
	}
	return o
}

func inputFormCode(kind string) string {
	switch kind {
	case "input-text":
		return "Input-01"
	case "input-icon":
		return "Input-02"
	case "input-prefix":
		return "Input-03"
	case "input-affixes":
		return "Input-04"
	case "input-placeholder":
		return "Input-05"
	case "input-label-help":
		return "Input-06"
	case "input-tooltip":
		return "Input-07"
	case "input-password":
		return "Input-08"
	case "input-appearance":
		return "Input-09"
	case "input-segments":
		return "InputGroup-01"
	case "input-action":
		return "InputGroup-02"
	case "input-select":
		return "InputGroup-03"
	case "input-loading":
		return "InputGroup-04"
	case "input-code":
		return "CodeInput-01"
	case "input-number":
		return "NumberInput-01"
	case "textarea-fixed":
		return "TextArea-01"
	case "textarea-auto":
		return "TextArea-02"
	default:
		return ""
	}
}

func inputStageCaptionStyle(tok ui.Reader[*theme.Tokens]) style.Attr {
	return style.Of(theme.TextRoleStyle(theme.TextCaption), paintutil.MutedText(tok))
}

func inputReservedLineHeight(tok *theme.Tokens) float32 {
	if tok == nil {
		return 0
	}
	return float32(math.Ceil(float64(tok.Typography.Caption * theme.LineHeightBody)))
}

func inputLabelHelpReservedHeight(tok *theme.Tokens) float32 {
	if tok == nil {
		return 0
	}
	labelH := float32(math.Ceil(float64(tok.Typography.Body * theme.LineHeightBody)))
	lineH := inputReservedLineHeight(tok)
	return labelH + theme.SpaceInline + theme.ControlHeightMedium + 2*(theme.SpaceMicro+lineH)
}

func inputErrorText(invalid *ui.Signal[bool], key string) prop.Text {
	c := ui.Current()
	return func() string {
		if !invalid.Get() {
			return ""
		}
		return galleryText(c.Locale(), key)
	}
}

func inputErrorKey(id string) string {
	switch id {
	case "plain", "placeholder":
		return "renderInputExample01"
	case "icon":
		return "inputSearchError"
	case "end-icon":
		return "floatInputBasicError"
	case "prefix", "affixes":
		return "inputAmountError"
	case "tooltip":
		return "inputIdentifierError"
	case "password", "password-outside":
		return "inputPasswordError"
	case "segments":
		return "inputPhoneError"
	case "action-text":
		return "inputSubmissionError"
	case "action-prefix":
		return "inputWebsiteError"
	case "select":
		return "inputAddressError"
	case "textarea-fixed", "textarea-auto":
		return "textAreaError"
	}
	return ""
}

func renderInputReservedFeedback(align style.Alignment, visible func() bool, text func() string) {
	tok := theme.TokensOf()
	ui.Column().Style(
		style.Width(style.Fill),
		style.MinWidth(0),
		style.MinHeight(func() float32 { return inputReservedLineHeight(tok.Get()) }),
		style.Justify(style.Start),
		style.Align(align),
	).Children(func() {
		ui.Show(visible, func() {
			el := ui.Text(text).Role(ui.RoleStatus).Tooltip(text).Style(
				inputStageCaptionStyle(tok), style.MaxWidth(style.Percent(100)), style.SingleLine(true),
			)
			if align == style.Center {
				el.Style(style.TextAlign(style.Center))
			}
		})
	})
}

func (s *State) inputDetail(kind string) documentDetail {
	specs := inputSpecs(kind, s.locale)
	stages := make([]documentStage, 0, len(specs))
	states := &s.InputFamily.Examples
	module := s.Browser.ModuleStageOnly
	if module {
		states = &s.InputFamily.Modules
	}
	previewWidth := float32(420)
	if kind == "textarea-fixed" || kind == "textarea-auto" {
		previewWidth = 560
	}
	for _, spec := range specs {
		d := inputExampleState(states, spec.ID)
		processing := func() {
			checkbox.Checkbox(d.Busy, checkbox.Options{Label: browserLabel("inputSections03")})
		}
		stage := documentStage{
			ID:    spec.ID,
			Title: spec.Title,
			Preview: func(width float32) {
				c := ui.Current()
				tok := theme.TokensOf()
				content := s.previewWidth(width)
				col := ui.Column().Style(style.Width(style.Fill), style.MaxWidth(func() float32 {
					return min(previewWidth, max(0, content()-2*documentExampleInset))
				}), style.MinWidth(0), style.Gap(theme.SpaceControl))
				if module && kind == "input-loading" {
					// The overview mounts only previews, without the settings below them.
					col.Style(style.Direction(style.Horizontal), style.Align(style.Center)).Children(func() {
						ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
							renderInputExample(spec.ID, d)
						})
						processing()
					})
					return
				}
				if kind == "input-code" || kind == "input-number" {
					col.Style(style.Align(style.Center))
				}
				errorKey := ""
				if !module {
					errorKey = inputErrorKey(spec.ID)
				}
				if errorKey != "" {
					col.Style(style.Gap(theme.SpaceInline))
				}
				switch spec.ID {
				case "label-help":
					col.Style(style.Justify(style.Start), style.MinHeight(func() float32 { return inputLabelHelpReservedHeight(tok.Get()) }))
				case "textarea-auto":
					col.Style(style.Justify(style.Start), style.MinHeight(func() float32 {
						height := textAreaAutoReservedHeight(tok.Get())
						if errorKey != "" {
							height += theme.SpaceInline + inputReservedLineHeight(tok.Get())
						}
						return height
					}))
				}
				col.Children(func() {
					editors := renderInputExample(spec.ID, d)
					if errorKey != "" {
						message := ui.Text(inputErrorText(d.Invalid, errorKey)).Style(
							paintutil.DangerCaption(tok), style.LineHeight(theme.LineHeightBody),
							style.MinHeight(func() float32 { return inputReservedLineHeight(tok.Get()) }))
						for _, editor := range editors {
							editor.ErrorMessage(message)
						}
					}
					switch {
					case kind == "input-action":
						renderInputReservedFeedback(style.Start, textDiffers(d.Last, ""), func() string {
							return galleryText(c.Locale(), d.Last.Get(), map[string]any{"value": d.Sent.Get()})
						})
					case spec.ID == "decimal":
						ui.Text(func() string {
							return galleryText(c.Locale(), "inputSpecDecimalDescription")
						}).Style(inputStageCaptionStyle(tok), style.TextAlign(style.Center))
					}
				})
			},
			Settings: func() {
				c := ui.Current()
				ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(16)).Children(func() {
					checkbox.Checkbox(d.Disabled, checkbox.Options{Label: func() string { return galleryText(c.Locale(), "inputSections01") }})
					if kind != "input-number" || spec.ID == "rolling" {
						checkbox.Checkbox(d.ReadOnly, checkbox.Options{Label: func() string { return galleryText(c.Locale(), "inputSections02") }})
					}
					if spec.ID == "rolling" {
						checkbox.Checkbox(d.Reduced, checkbox.Options{Label: func() string { return badgeCopy(c.Locale(), "OptReduceMotion") }})
					}
					if kind == "input-loading" {
						processing()
					} else if kind != "input-code" && kind != "input-number" {
						checkbox.Checkbox(d.Invalid, checkbox.Options{Label: func() string { return galleryText(c.Locale(), "inputSections04") }})
					}
					if kind == "textarea-fixed" || kind == "textarea-auto" {
						button.Button(func() string { return floatInputCopy(c.Locale(), "Prefill") }, button.Options{
							Style: button.Style{Size: button.Small},
						}).Disabled(d.Disabled.Get).OnClick(func() {
							d.Value.Set(textAreaSampleText(c.Locale()))
						})
						button.Button(func() string { return floatInputCopy(c.Locale(), "Clear") }, button.Options{
							Style: button.Style{Variant: button.Quiet, Size: button.Small},
						}).Disabled(func() bool { return d.Disabled.Get() || d.Value.Get() == "" }).OnClick(setText(d.Value, ""))
					}
				})
			},
		}
		if kind == "input-loading" {
			stage.Feedback = func() {
				c := ui.Current()
				ui.Show(textDiffers(d.Last, ""), func() {
					ui.Text(func() string { return galleryText(c.Locale(), d.Last.Get(), map[string]any{"value": d.Sent.Get()}) }).Role(ui.RoleStatus).Style(paintutil.BodySize(theme.TokensOf()), style.LineHeight(1.6))
				})
			}
		}
		stages = append(stages, stage)
	}
	return documentDetail{
		Stages: stages,
		Code:   compiledExample(inputFormCode(kind)),
	}
}

func inputProvinces(language string) []string {
	return []string{
		galleryText(language, "inputProvinceZhejiang"),
		galleryText(language, "inputProvinceJiangsu"),
		galleryText(language, "inputProvinceShanghai"),
	}
}

// Return the native editors that share the example's error caption.
func renderInputExample(id string, d *inputExample) []ui.Element {
	c := ui.Current()
	msg := func(key string) func() string { return func() string { return galleryText(c.Locale(), key) } }
	if id == "textarea-fixed" || id == "textarea-auto" {
		o := textAreaOptions(id, ui.Untrack(c.Locale))
		o.Label, o.Placeholder = msg("textAreaLabel"), msg("textAreaPlaceholder")
		o.ReadOnly, o.Invalid = d.ReadOnly.Get, d.Invalid.Get
		return []ui.Element{textarea.TextArea(d.Value, o).Disabled(d.Disabled.Get)}
	}
	o := inputOptions(id, d, ui.Untrack(c.Locale))
	var curLabels [3]string
	var hasLabels bool
	labelsVer := memoVersion(func() bool {
		localized := inputOptions(id, d, c.Locale())
		next := [3]string{prop.ReadText(localized.Label), prop.ReadText(localized.Placeholder), prop.ReadText(localized.Suffix)}
		if !hasLabels || next != curLabels {
			curLabels, hasLabels = next, true
			return true
		}
		return false
	})
	labels := func() [3]string { labelsVer.Get(); return curLabels }
	o.Label = func() string { return labels()[0] }
	o.Placeholder = func() string { return labels()[1] }
	if id == "affixes" {
		o.Suffix = func() string { return labels()[2] }
	}
	switch id {
	case "label-help":
		input.SettingRow(input.FieldOptions{
			Label: msg("renderInputExample02"), Help: msg("renderInputExample03"), Stacked: true,
			Error: inputErrorText(d.Invalid, "renderInputExample01"),
		}, func() ui.Element {
			ed := input.Input(d.Value, o)
			ed.Disabled(d.Disabled.Get)
			return ed.Element
		})
	case "tooltip":
		ed := input.Input(d.Value, o)
		ed.Disabled(d.Disabled.Get)
		ed.Tooltip(msg("renderInputExample04"))
		return []ui.Element{ed.Element}
	case "password":
		return []ui.Element{input.PasswordInput(d.Value, o).Disabled(d.Disabled.Get)}
	case "password-disabled":
		input.PasswordInput(d.Value, o).Disabled(true)
	case "password-outside":
		var editor ui.Element
		ui.Row().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
				ed := input.Input(d.Value, o)
				ed.Password(inverted(d.Reveal))
				editor = ed.Disabled(d.Disabled.Get)
			})
			button.Button(func() string {
				if d.Reveal.Get() {
					return galleryText(c.Locale(), "renderInputExample06")
				}
				return galleryText(c.Locale(), "renderInputExample05")
			}, button.Options{Style: button.Style{}}).Disabled(d.Disabled.Get).OnClick(toggleFlag(d.Reveal))
		})
		return []ui.Element{editor}
	case "custom-edge":
		tok := theme.TokensOf()
		o.BorderColor = func() style.Color { return tok.Get().Brand.Primary.Alpha(.6) }
		input.Input(d.Value, o).Disabled(d.Disabled.Get)
	case "textarea":
		tok := theme.TokensOf()
		input.StyleInput(ui.TextArea(d.Value)).
			Placeholder(msg("renderInputExample08")).
			ReadOnly(d.ReadOnly).
			Style(style.Height(100), style.Dynamic(func() style.Attr {
				if d.ReadOnly.Get() {
					return style.Background(tok.Get().Surface.Inset)
				}
				return style.Attr{}
			})).
			Label(msg("renderInputExample07")).
			Disabled(d.Disabled).
			Invalid(d.Invalid)
	case "segments":
		segment := func(label, placeholder string) input.Options {
			return input.Options{Label: msg(label), Placeholder: msg(placeholder), ReadOnly: d.ReadOnly.Get, Invalid: d.Invalid.Get}
		}
		editors := make([]ui.Element, 2)
		input.Group(msg("renderInputExample09"), []input.InputSegment{
			{ID: "area", Value: d.Value, Ref: &editors[0], Width: 88, Disabled: d.Disabled.Get, Options: segment("renderInputExample10", "renderInputExample11")},
			{ID: "phone", Value: d.Second, Ref: &editors[1], Disabled: d.Disabled.Get, Options: segment("renderInputExample12", "renderInputExample13")},
		})
		return editors
	case "select":
		editor := input.SelectInput(d.Choice, d.Value, input.SelectInputOptions{
			Input:       o,
			SelectLabel: msg("renderInputExample14"),
			Choices:     func() []string { return inputProvinces(c.Locale()) },
		})
		editor.Disabled(d.Disabled.Get)
		syncSelectLocale := func(language string) {
			choice := d.Choice.Peek()
			if choice == "" || language == "" || language == d.ChoiceLocale {
				return
			}
			prevLocale := d.ChoiceLocale
			i := max(0, stringIndex(inputProvinces(prevLocale), choice))
			d.ChoiceLocale = language
			d.Choice.Set(inputProvinces(language)[i])
			if d.Value.Peek() == galleryText(prevLocale, "inputAddressInitial") {
				d.Value.Set(galleryText(language, "inputAddressInitial"))
			}
		}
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
		} else if lang := ui.Untrack(c.Locale); lang != "" && lang != d.ChoiceLocale {
			c.Post(func() {
				if editor.Valid() {
					syncSelectLocale(ui.Untrack(c.Locale))
				}
			})
		}
		ui.Watch(c.Locale, func(language, _ string) {
			syncSelectLocale(language)
		})
		return []ui.Element{editor.Element}
	case "action-text", "action-prefix", "loading-icon", "loading-text":
		progress := id == "loading-icon" || id == "loading-text"
		action := input.ActionInputOptions{Input: o, Action: msg("renderInputExample15"), Progress: progress, Busy: d.Busy.Get, Variant: button.Primary}
		if id == "action-prefix" || id == "loading-icon" {
			action.Action, action.Icon, action.IconOnly = msg("renderInputExample16"), icons.Search, true
		}
		if id == "action-prefix" {
			action.Variant = button.Neutral
		}
		if id == "loading-text" {
			action.Action = msg("renderInputExample17")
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
		return []ui.Element{input.ActionInput(d.Value, action).Disabled(d.Disabled.Get)}
	case "code-digits", "code-uppercase":
		label, key := msg("renderInputExample20"), "verification-code-digits"
		if id == "code-uppercase" {
			label, key = msg("renderInputExample21"), "verification-code-uppercase"
		}
		codeinput.Input(d.Code, codeinput.Options{Label: label, Uppercase: id == "code-uppercase", ReadOnly: d.ReadOnly.Get}).Disabled(d.Disabled.Get).Key(key)
		renderInputReservedFeedback(style.Center, d.Code.Complete, msg("renderInputExample22"))
	case "rolling", "number", "decimal":
		tok := theme.TokensOf()
		ui.Row().Style(style.Width(240), style.MaxWidth(style.Percent(100)), style.Justify(style.Center),
			style.Align(style.Start),
			style.MinHeight(func() float32 {
				return theme.ControlHeightMedium + theme.SpaceMicro + inputReservedLineHeight(tok.Get())
			})).Children(func() {
			if id == "rolling" {
				theme.WithReducedMotion(d.Reduced, func() {
					numberinput.NumberInput(d.Value, numberinput.NumberOptions{
						Label: msg("inputSpecRollingLabel"), Prefix: prop.Str("$"), Min: "0.00", Max: "500.00", Step: "1.00", Scrub: true,
						ReadOnly: d.ReadOnly.Get,
					}).Disabled(d.Disabled.Get)
				}).Style(style.Width(style.Fill), style.MinWidth(0))
				return
			}
			lo, hi, step, label := "0", "10", "1", msg("renderInputExample23")
			if id == "decimal" {
				lo, hi, step, label = "0.00", "100.00", "0.05", msg("renderInputExample24")
			}
			numberinput.DecimalInput(d.Value, numberinput.DecimalInputOptions{Label: label, Min: lo, Max: hi, Step: step}).Style(style.AlignSelf(style.Center)).Disabled(d.Disabled.Get)
		})
	default:
		return []ui.Element{input.Input(d.Value, o).Disabled(d.Disabled.Get)}
	}
	return nil
}

func inputCatalogEntry(id, name, module, purpose string) CatalogEntry {
	topic := "input"
	guide := "input"
	if id == "textarea-fixed" || id == "textarea-auto" {
		topic = "textarea"
		guide = "textarea"
	}
	return CatalogEntry{key: id, Name: name, ShortName: name, Purpose: purpose, NavigationGroup: "基础控件", NavigationModule: module, Category: "输入与选择", Topic: topic, Guide: guide, sourceFile: "input_family.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.inputDetail(id) },
	}
}

func selectInputPreview(e CatalogEntry) previewSpec {
	if e.key == floatInputID {
		return previewSpec{draw: previewFloatInput}
	}
	if e.key == autoValueInputID {
		return previewSpec{draw: previewAutoValueInput}
	}
	if len(inputSpecs(e.key)) == 0 {
		return previewSpec{}
	}
	return previewSpec{draw: previewInputForm, index: e.slot}
}

func previewFloatInput(s *State, _ int) {
	renderFloatInputPreview(&s.FloatInputs.ensure().Preview)
}

func previewAutoValueInput(s *State, _ int) {
	renderAutoValueInputPreview(&s.AutoValueInputs.ensure().Preview)
}

func previewInputForm(s *State, slot int) {
	id := catalogEntries[slot].key
	specs := inputSpecs(id)
	if len(specs) == 0 {
		return
	}
	renderInputExample(specs[0].ID, inputExampleState(&s.InputFamily.Previews, id))
}
