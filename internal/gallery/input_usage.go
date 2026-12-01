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
	case input.InputFilled:
		b.WriteString("    Appearance: input.InputFilled,\n")
	case input.InputUnderlined:
		b.WriteString("    Appearance: input.InputUnderlined,\n")
	}
	if id == "custom-edge" {
		b.WriteString("    BorderColor: &edge,\n")
	}
	if id == "password-outside" {
		b.WriteString("    Password: !visible,\n")
	} else if o.Password {
		b.WriteString("    Password: true,\n")
	}
	if o.Reveal != nil {
		b.WriteString("    Reveal: &visible,\n")
	}
	fmt.Fprintf(&b, "    Disabled: %t, ReadOnly: %t, Invalid: %t,\n", o.Disabled, o.ReadOnly, o.Invalid)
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
	prefix := "// value and flags belong to the retained host model.\nc.Key(\"" + id + "\")\n"
	switch id {
	case "segments":
		return fmt.Sprintf(`// area and phone are independent persistent strings.
c.Key("phone-group")
input.InputGroup(c, %q, []input.InputSegment{
    {ID: "area", Value: &area, Width: 88, Options: input.Options{
        Label: %q, Placeholder: %q, Disabled: %t, ReadOnly: %t, Invalid: %t,
    }},
    {ID: "phone", Value: &phone, Options: input.Options{
        Label: %q, Placeholder: %q, Disabled: %t, ReadOnly: %t, Invalid: %t,
    }},
})`, galleryText(language, "renderInputExample09"),
			galleryText(language, "renderInputExample10"), galleryText(language, "renderInputExample11"), d.Disabled, d.ReadOnly, d.Invalid,
			galleryText(language, "renderInputExample12"), galleryText(language, "renderInputExample13"), d.Disabled, d.ReadOnly, d.Invalid)
	case "select":
		return prefix + fmt.Sprintf(`input.SelectInput(c, &province, %#v, &address,
    input.SelectInputOptions{SelectLabel: %q, Input: %s})`,
			inputProvinces(language), galleryText(language, "renderInputExample14"), nestedOptions)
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
		return prefix + fmt.Sprintf(`input.ActionInput(c, &value, input.ActionInputOptions{
    Input: %s,
    Action: %q, Variant: %s,
%s    IconOnly: %t, Progress: %t, Busy: busy,
    Submit: start, // func(string): owns the submitted snapshot and real work
})`, nestedOptions, action, variant, icon, iconOnly, progress)
	case "code-digits", "code-uppercase":
		label := galleryText(language, "renderInputExample20")
		varName, keyName := "digitCode", "verification-code-digits"
		if id == "code-uppercase" {
			label = galleryText(language, "renderInputExample21")
			varName, keyName = "upperCode", "verification-code-uppercase"
		}
		return fmt.Sprintf(`// Initialize once outside the view: %s := input.NewCodeInput(6).
c.Key(%q)
input.CodeInput(c, %s, input.CodeInputOptions{
    Label: %q, Uppercase: %t,
    Disabled: %t, ReadOnly: %t,
})
// %s.Complete() checks slots; %s.Value() reads current text.
// Completion does not perform verification or submit automatically.`, varName, keyName, varName, label, id == "code-uppercase", d.Disabled, d.ReadOnly, varName, varName)
	case "rolling":
		return prefix + fmt.Sprintf(`input.NumberInput(c, &value, input.NumberOptions{
    Label: %q, Prefix: "$", Min: "0.00", Max: "500.00", Step: "1.00",
    Scrub: true, Disabled: %t, ReadOnly: %t, ReduceMotion: %t,
})`, galleryText(language, "inputSpecRollingLabel"), d.Disabled, d.ReadOnly, d.Reduced)
	case "number", "decimal":
		lo, hi, step, label := "0", "10", "1", galleryText(language, "renderInputExample23")
		if id == "decimal" {
			lo, hi, step, label = "0.00", "100.00", "0.05", galleryText(language, "renderInputExample24")
		}
		return prefix + fmt.Sprintf(`input.DecimalInput(c, &value, input.DecimalInputOptions{
    Label: %q, Min: %q, Max: %q, Step: %q, Disabled: %t,
})`, label, lo, hi, step, d.Disabled)
	case "label-help":
		errorText := ""
		if d.Invalid {
			errorText = galleryText(language, "renderInputExample01")
		}
		return prefix + fmt.Sprintf(`input.SettingRow(c, input.FieldOptions{
    Label: %q, Help: %q, Error: %q, Stacked: true,
}, func() ui.Element {
    return input.Input(c, &value, %s)
})`, galleryText(language, "renderInputExample02"), galleryText(language, "renderInputExample03"), errorText, nestedOptions)
	case "tooltip":
		return prefix + fmt.Sprintf(`input.Input(c, &value, %s).Tooltip(%q)`, options, galleryText(language, "renderInputExample04"))
	case "password", "password-disabled":
		return prefix + `input.PasswordInput(c, &value, ` + options + `)`
	case "password-outside":
		return prefix + fmt.Sprintf(`ui.Row(c).FillWidth().Gap(8).Children(func() {
    ui.Column(c).Grow(1).MinWidth(0).Children(func() {
        input.Input(c, &value, %s)
    })
    label := %q
    if visible { label = %q }
    button.Button(c, label, button.Options{
        Style: button.Style{Disabled: disabled},
    }).OnClick(func() { visible = !visible })
}) // The next build's Password flag follows visible; editor identity is stable.`, options,
			galleryText(language, "renderInputExample05"), galleryText(language, "renderInputExample06"))
	case "custom-edge":
		return "edge := theme.TokensOf(c).Brand.Primary.Alpha(.6)\n" + prefix + `input.Input(c, &value, ` + options + `)`
	case "textarea":
		return prefix + fmt.Sprintf(`input.StyleInput(c, ui.TextArea(c, &value)).Height(100).
    Label(%q).Placeholder(%q).
    Disabled(%t).ReadOnly(%t).Invalid(%t)`, galleryText(language, "renderInputExample07"), galleryText(language, "renderInputExample08"), d.Disabled, d.ReadOnly, d.Invalid)
	default:
		return prefix + `input.Input(c, &value, ` + options + `)`
	}
}
