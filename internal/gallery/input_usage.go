package gallery

import (
	"fmt"
	"strings"

	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func propBoolExpr(v bool) string {
	if v {
		return "prop.True"
	}
	return "prop.False"
}

func inputOptionCode(id string, d *inputExample, lang ...string) string {
	o := inputOptions(id, d, lang...)
	var b strings.Builder
	b.WriteString("input.Options{\n")
	fmt.Fprintf(&b, "    Label: prop.Str(%q), Placeholder: prop.Str(%q),\n", prop.ReadText(o.Label), prop.ReadText(o.Placeholder))
	if prefix := prop.ReadText(o.Prefix); prefix != "" {
		fmt.Fprintf(&b, "    Prefix: prop.Str(%q),\n", prefix)
	}
	if suffix := prop.ReadText(o.Suffix); suffix != "" {
		fmt.Fprintf(&b, "    Suffix: prop.Str(%q),\n", suffix)
	}
	if o.Icon != nil {
		b.WriteString("    Icon: icons.Search,\n")
	}
	if o.EndIcon != nil {
		b.WriteString("    EndIcon: icons.Mail,\n")
	}
	switch o.Appearance {
	case input.Filled:
		b.WriteString("    Appearance: input.Filled,\n")
	case input.Underlined:
		b.WriteString("    Appearance: input.Underlined,\n")
	}
	if id == "custom-edge" {
		b.WriteString("    BorderColor: func() style.Color { return tokens.Get().Brand.Primary.Alpha(.6) },\n")
	}
	if id != "password-outside" && o.Password {
		b.WriteString("    Password: true,\n")
	}
	if o.Reveal != nil {
		b.WriteString("    Reveal: reveal,\n")
	}
	fmt.Fprintf(&b, "    ReadOnly: %s, Invalid: %s,\n", propBoolExpr(d.ReadOnly.Get()), propBoolExpr(d.Invalid.Get()))
	b.WriteString("}")
	return b.String()
}

func inputCode(id string, d *inputExample, lang ...string) string {
	if id == "textarea-fixed" || id == "textarea-auto" {
		return textAreaCode(id, d, exampleLocale(lang))
	}
	language := exampleLocale(lang)
	options := inputOptionCode(id, d, language)
	nestedOptions := strings.ReplaceAll(options, "\n", "\n    ")
	name := strings.ReplaceAll(id, "-", "") + "Value"
	prefix := fmt.Sprintf("%s := ui.NewSignal(%q)\n", name, initialInputValue(id))
	disabled := id == "password-disabled" || d.Disabled.Get()
	switch id {
	case "segments":
		return fmt.Sprintf(`area, phone := ui.NewSignal("0571"), ui.NewSignal("26888888")
input.InputGroup(prop.Str(%q), []input.InputSegment{
    {ID: "area", Value: area, Width: 88, Disabled: %s, Options: input.Options{
        Label: prop.Str(%q), Placeholder: prop.Str(%q), ReadOnly: %s, Invalid: %s,
    }},
    {ID: "phone", Value: phone, Disabled: %s, Options: input.Options{
        Label: prop.Str(%q), Placeholder: prop.Str(%q), ReadOnly: %s, Invalid: %s,
    }},
})`, galleryText(language, "renderInputExample09"),
			propBoolExpr(d.Disabled.Get()), galleryText(language, "renderInputExample10"), galleryText(language, "renderInputExample11"), propBoolExpr(d.ReadOnly.Get()), propBoolExpr(d.Invalid.Get()),
			propBoolExpr(d.Disabled.Get()), galleryText(language, "renderInputExample12"), galleryText(language, "renderInputExample13"), propBoolExpr(d.ReadOnly.Get()), propBoolExpr(d.Invalid.Get()))
	case "select":
		return fmt.Sprintf(`choices := %#v
province, address := ui.NewSignal(choices[0]), ui.NewSignal(%q)
input.SelectInput(province, address, input.SelectInputOptions{
    SelectLabel: prop.Str(%q),
    Choices:     func() []string { return choices },
    Input:       %s,
}).Disabled(%t)`,
			inputProvinces(language), galleryText(language, "inputAddressInitial"), galleryText(language, "renderInputExample14"), nestedOptions, disabled)
	case "action-text", "action-prefix", "loading-icon", "loading-text":
		action, iconOnly, progress := galleryText(language, "renderInputExample15"), false, false
		icon := ""
		variant := "button.Primary"
		if id == "action-prefix" || id == "loading-icon" {
			action, iconOnly, icon = galleryText(language, "renderInputExample16"), true, "    Icon: icons.Search,\n"
		}
		if id == "loading-text" {
			action = galleryText(language, "renderInputExample17")
		}
		if id == "loading-icon" || id == "loading-text" {
			progress = true
		}
		if id == "action-prefix" {
			variant = "button.Neutral"
		}
		submit := fmt.Sprintf("%sSubmitted.Set(text)", name)
		feedback := fmt.Sprintf("ui.Text(%sSubmitted).Role(ui.RoleStatus)", name)
		if progress {
			submit += fmt.Sprintf("\n        %sBusy.Set(true)", name)
			feedback += fmt.Sprintf("\ncheckbox.Checkbox(%sBusy, checkbox.Options{Label: prop.Str(%q)})", name, galleryText(language, "inputSections03"))
		}
		return prefix + fmt.Sprintf(`%sBusy := ui.NewSignal(%t)
%sSubmitted := ui.NewSignal("")
input.ActionInput(%s, input.ActionInputOptions{
    Input: %s,
    Action: prop.Str(%q), Variant: %s,
%s    IconOnly: %t, Progress: %t, Busy: %sBusy.Get,
    OnSubmit: func(text string) {
        %s
    },
}).Disabled(%t)
%s`, name, d.Busy.Get(), name, name, nestedOptions, action, variant, icon, iconOnly, progress, name, submit, disabled, feedback)
	case "code-digits", "code-uppercase":
		label := galleryText(language, "renderInputExample20")
		varName, keyName := "digitCode", "verification-code-digits"
		if id == "code-uppercase" {
			label = galleryText(language, "renderInputExample21")
			varName, keyName = "upperCode", "verification-code-uppercase"
		}
		return fmt.Sprintf(`%s := input.NewCodeInput(6)
input.CodeInput(%s, input.CodeInputOptions{
    Label: prop.Str(%q), Uppercase: %t,
    ReadOnly: %s,
}).Disabled(%t).Key(%q)
// %s.Complete() checks slots; %s.Value() reads current text.
// Completion does not perform verification or submit automatically.`, varName, varName, label, id == "code-uppercase", propBoolExpr(d.ReadOnly.Get()), disabled, keyName, varName, varName)
	case "rolling":
		return prefix + fmt.Sprintf(`theme.WithReducedMotion(ui.NewSignal(%t), func() {
    input.NumberInput(%s, input.NumberOptions{
        Label: prop.Str(%q), Prefix: prop.Str("$"), Min: "0.00", Max: "500.00", Step: "1.00",
        Scrub: true, ReadOnly: %s,
    }).Disabled(%t)
})`, d.Reduced.Get(), name, galleryText(language, "inputSpecRollingLabel"), propBoolExpr(d.ReadOnly.Get()), disabled)
	case "number", "decimal":
		lo, hi, step, label := "0", "10", "1", galleryText(language, "renderInputExample23")
		if id == "decimal" {
			lo, hi, step, label = "0.00", "100.00", "0.05", galleryText(language, "renderInputExample24")
		}
		return prefix + fmt.Sprintf(`input.DecimalInput(%s, input.DecimalInputOptions{
    Label: prop.Str(%q), Min: %q, Max: %q, Step: %q,
}).Disabled(%t)`, name, label, lo, hi, step, disabled)
	case "label-help":
		errorText := ""
		if d.Invalid.Get() {
			errorText = galleryText(language, "renderInputExample01")
		}
		return prefix + fmt.Sprintf(`input.SettingRow(input.FieldOptions{
    Label: prop.Str(%q), Help: prop.Str(%q), Error: prop.Str(%q), Stacked: true,
}, func() ui.Element {
    ed := input.Input(%s, %s)
    ed.Disabled(%t)
    return ed.Element
})`, galleryText(language, "renderInputExample02"), galleryText(language, "renderInputExample03"), errorText, name, nestedOptions, disabled)
	case "tooltip":
		return prefix + fmt.Sprintf(`ed := input.Input(%s, %s)
ed.Disabled(%t)
ed.Tooltip(%q)`, name, options, disabled, galleryText(language, "renderInputExample04"))
	case "password", "password-disabled":
		if id == "password" {
			prefix += "reveal := ui.NewSignal(false)\n"
		}
		return prefix + fmt.Sprintf("input.PasswordInput(%s, %s).Disabled(%t)", name, options, disabled)
	case "password-outside":
		return prefix + fmt.Sprintf(`visible := ui.NewSignal(false)
ui.Row().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
    ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
        ed := input.Input(%s, %s)
        ed.Password(func() bool { return !visible.Get() })
        ed.Disabled(%t)
    })
    button.Button(func() string {
        if visible.Get() { return %q }
        return %q
    }, button.Options{}).Disabled(%t).OnClick(func() { visible.Set(!visible.Peek()) })
})`, name, options, disabled,
			galleryText(language, "renderInputExample06"), galleryText(language, "renderInputExample05"), disabled)
	case "custom-edge":
		return "tokens := theme.TokensOf()\n" + prefix + fmt.Sprintf("input.Input(%s, %s).Disabled(%t)", name, options, disabled)
	case "textarea":
		return prefix + fmt.Sprintf(`input.StyleInput(ui.TextArea(%s)).
    Placeholder(%q).ReadOnly(%t).Style(style.Height(100)).
    Label(%q).Disabled(%t).Invalid(%t)`, name, galleryText(language, "renderInputExample08"), d.ReadOnly.Get(), galleryText(language, "renderInputExample07"), disabled, d.Invalid.Get())
	default:
		return prefix + fmt.Sprintf("input.Input(%s, %s).Disabled(%t)", name, options, disabled)
	}
}
