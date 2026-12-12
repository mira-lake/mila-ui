package gallery

import (
	"fmt"
	"strings"

	"github.com/mira-lake/mila-ui/ui/input"
)

func inputOptionCode(id string, d *inputExample, lang ...string) string {
	o := inputOptions(id, d, lang...)
	var b strings.Builder
	b.WriteString("input.Options{\n")
	fmt.Fprintf(&b, "    Label: %q, Placeholder: %q,\n", o.Label, o.Placeholder)
	if o.Prefix != "" {
		fmt.Fprintf(&b, "    Prefix: %q,\n", o.Prefix)
	}
	if o.Suffix != "" {
		fmt.Fprintf(&b, "    Suffix: %q,\n", o.Suffix)
	}
	if o.Icon != nil {
		b.WriteString("    Icon: icons.Search(),\n")
	}
	if o.EndIcon != nil {
		b.WriteString("    EndIcon: icons.Mail(),\n")
	}
	switch o.Appearance {
	case input.Filled:
		b.WriteString("    Appearance: input.Filled,\n")
	case input.Underlined:
		b.WriteString("    Appearance: input.Underlined,\n")
	}
	if id == "custom-edge" {
		b.WriteString("    BorderColorFunc: func() style.Color { return tokens.Get().Brand.Primary.Alpha(.6) },\n")
	}
	if id == "password-outside" {
		b.WriteString("    PasswordFunc: func() bool { return !visible.Get() },\n")
	} else if o.Password {
		b.WriteString("    Password: true,\n")
	}
	if o.Reveal != nil {
		b.WriteString("    Reveal: reveal,\n")
	}
	fmt.Fprintf(&b, "    Disabled: %t, ReadOnly: %t, Invalid: %t,\n", o.Disabled || d.Disabled.Get(), d.ReadOnly.Get(), d.Invalid.Get())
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
	switch id {
	case "segments":
		return fmt.Sprintf(`area, phone := ui.NewSignal("0571"), ui.NewSignal("26888888")
input.InputGroup(%q, []input.InputSegment{
    {ID: "area", Value: area, Width: 88, Options: input.Options{
        Label: %q, Placeholder: %q, Disabled: %t, ReadOnly: %t, Invalid: %t,
    }},
    {ID: "phone", Value: phone, Options: input.Options{
        Label: %q, Placeholder: %q, Disabled: %t, ReadOnly: %t, Invalid: %t,
    }},
})`, galleryText(language, "renderInputExample09"),
			galleryText(language, "renderInputExample10"), galleryText(language, "renderInputExample11"), d.Disabled.Get(), d.ReadOnly.Get(), d.Invalid.Get(),
			galleryText(language, "renderInputExample12"), galleryText(language, "renderInputExample13"), d.Disabled.Get(), d.ReadOnly.Get(), d.Invalid.Get())
	case "select":
		return fmt.Sprintf(`choices := %#v
province, address := ui.NewSignal(choices[0]), ui.NewSignal(%q)
input.SelectInput(province, choices, address,
    input.SelectInputOptions{SelectLabel: %q, Input: %s})`,
			inputProvinces(language), galleryText(language, "inputAddressInitial"), galleryText(language, "renderInputExample14"), nestedOptions)
	case "action-text", "action-prefix", "loading-icon", "loading-text":
		action, iconOnly, progress := galleryText(language, "renderInputExample15"), false, false
		icon := ""
		variant := "button.Primary"
		if id == "action-prefix" || id == "loading-icon" {
			action, iconOnly, icon = galleryText(language, "renderInputExample16"), true, "    Icon: icons.Search(),\n"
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
			feedback += fmt.Sprintf("\ncheckbox.Checkbox(%sBusy, checkbox.Options{Label: %q})", name, galleryText(language, "inputSections03"))
		}
		return prefix + fmt.Sprintf(`%sBusy := ui.NewSignal(%t)
%sSubmitted := ui.NewSignal("")
input.ActionInput(%s, input.ActionInputOptions{
    Input: %s,
    Action: %q, Variant: %s,
%s    IconOnly: %t, Progress: %t, BusyFunc: %sBusy.Get,
    OnSubmit: func(text string) {
        %s
    },
})
%s`, name, d.Busy.Get(), name, name, nestedOptions, action, variant, icon, iconOnly, progress, name, submit, feedback)
	case "code-digits", "code-uppercase":
		label := galleryText(language, "renderInputExample20")
		varName, keyName := "digitCode", "verification-code-digits"
		if id == "code-uppercase" {
			label = galleryText(language, "renderInputExample21")
			varName, keyName = "upperCode", "verification-code-uppercase"
		}
		return fmt.Sprintf(`%s := input.NewCodeInput(6)
input.CodeInput(%s, input.CodeInputOptions{
    Label: %q, Uppercase: %t,
    Disabled: %t, ReadOnly: %t,
}).Key(%q)
// %s.Complete() checks slots; %s.Value() reads current text.
// Completion does not perform verification or submit automatically.`, varName, varName, label, id == "code-uppercase", d.Disabled.Get(), d.ReadOnly.Get(), keyName, varName, varName)
	case "rolling":
		return prefix + fmt.Sprintf(`input.NumberInput(%s, input.NumberOptions{
    Label: %q, Prefix: "$", Min: "0.00", Max: "500.00", Step: "1.00",
    Scrub: true, Disabled: %t, ReadOnly: %t, ReduceMotion: %t,
})`, name, galleryText(language, "inputSpecRollingLabel"), d.Disabled.Get(), d.ReadOnly.Get(), d.Reduced.Get())
	case "number", "decimal":
		lo, hi, step, label := "0", "10", "1", galleryText(language, "renderInputExample23")
		if id == "decimal" {
			lo, hi, step, label = "0.00", "100.00", "0.05", galleryText(language, "renderInputExample24")
		}
		return prefix + fmt.Sprintf(`input.DecimalInput(%s, input.DecimalInputOptions{
    Label: %q, Min: %q, Max: %q, Step: %q, Disabled: %t,
})`, name, label, lo, hi, step, d.Disabled.Get())
	case "label-help":
		errorText := ""
		if d.Invalid.Get() {
			errorText = galleryText(language, "renderInputExample01")
		}
		return prefix + fmt.Sprintf(`input.SettingRow(input.FieldOptions{
    Label: %q, Help: %q, Error: %q, Stacked: true,
}, func() ui.Element {
    return input.Input(%s, %s).Element
})`, galleryText(language, "renderInputExample02"), galleryText(language, "renderInputExample03"), errorText, name, nestedOptions)
	case "tooltip":
		return prefix + fmt.Sprintf(`input.Input(%s, %s).Tooltip(%q)`, name, options, galleryText(language, "renderInputExample04"))
	case "password", "password-disabled":
		if id == "password" {
			prefix += "reveal := ui.NewSignal(false)\n"
		}
		return prefix + "input.PasswordInput(" + name + ", " + options + ")"
	case "password-outside":
		return prefix + fmt.Sprintf(`visible := ui.NewSignal(false)
ui.Row().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
    ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
        input.Input(%s, %s)
    })
    button.Button(func() string {
        if visible.Get() { return %q }
        return %q
    }, button.Options{
        Style: button.Style{Disabled: %t},
    }).OnClick(func() { visible.Set(!visible.Peek()) })
})`, name, options,
			galleryText(language, "renderInputExample06"), galleryText(language, "renderInputExample05"), d.Disabled.Get())
	case "custom-edge":
		return "tokens := theme.TokensOf()\n" + prefix + `input.Input(` + name + `, ` + options + `)`
	case "textarea":
		return prefix + fmt.Sprintf(`input.StyleInput(ui.TextArea(%s)).
    Placeholder(%q).ReadOnly(%t).Style(style.Height(100)).
    Label(%q).Disabled(%t).Invalid(%t)`, name, galleryText(language, "renderInputExample08"), d.ReadOnly.Get(), galleryText(language, "renderInputExample07"), d.Disabled.Get(), d.Invalid.Get())
	default:
		return prefix + `input.Input(` + name + `, ` + options + `)`
	}
}
