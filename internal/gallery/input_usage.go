package gallery

import (
	"fmt"
	"github.com/mira-lake/mila-ui/ui/input"
	"strings"
)

func inputOptionCode(id string, d *inputExample, lang ...string) string {
	o := inputOptions(id, d, lang...)
	var b strings.Builder
	b.WriteString("input.InputOptions{\n")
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
	options := inputOptionCode(id, d, lang...)
	nestedOptions := strings.ReplaceAll(options, "\n", "\n    ")
	prefix := "// value and flags belong to the retained host model.\nc.Key(\"" + id + "\")\n"
	switch id {
	case "segments":
		return fmt.Sprintf(`// area and phone are independent persistent strings.
c.Key("phone-group")
input.InputGroup(c, "联系电话", []input.InputSegment{
    {ID: "area", Value: &area, Width: 88, Options: input.InputOptions{
        Label: "区号", Placeholder: "区号", Disabled: %t, ReadOnly: %t, Invalid: %t,
    }},
    {ID: "phone", Value: &phone, Options: input.InputOptions{
        Label: "电话号码", Placeholder: "电话号码", Disabled: %t, ReadOnly: %t, Invalid: %t,
    }},
})`, d.Disabled, d.ReadOnly, d.Invalid, d.Disabled, d.ReadOnly, d.Invalid)
	case "select":
		return prefix + `input.SelectInput(c, &province, []string{"浙江", "江苏", "上海"}, &address,
    input.SelectInputOptions{SelectLabel: "省份", Input: ` + nestedOptions + `})`
	case "action-text", "action-prefix", "loading-icon", "loading-text":
		action, iconOnly, progress := "提交", false, false
		icon := ""
		variant := "button.Primary"
		if id == "action-prefix" || id == "loading-icon" {
			action, iconOnly, icon = "搜索", true, "    Icon: icons.Search(),\n"
		}
		if id == "loading-text" {
			action = "搜索"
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
		label := "数字验证码"
		if id == "code-uppercase" {
			label = "字母数字验证码"
		}
		return fmt.Sprintf(`// Initialize once outside the view: code := input.NewCodeInput(6).
c.Key("verification-code")
input.CodeInput(c, code, input.CodeInputOptions{
    Label: %q, Uppercase: %t,
    Disabled: %t, ReadOnly: %t,
})
// code.Complete() checks slots; code.Value() reads current text.
// Completion does not perform verification or submit automatically.`, label, id == "code-uppercase", d.Disabled, d.ReadOnly)
	case "number", "decimal":
		lo, hi, step, label := "0", "10", "1", "数量"
		if id == "decimal" {
			lo, hi, step, label = "0.00", "100.00", "0.05", "精确金额"
		}
		return prefix + fmt.Sprintf(`input.DecimalInput(c, &value, input.DecimalInputOptions{
    Label: %q, Min: %q, Max: %q, Step: %q, Disabled: %t,
})`, label, lo, hi, step, d.Disabled)
	case "label-help":
		language := exampleLocale(lang)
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
		return prefix + `input.Input(c, &value, ` + options + `).Tooltip("编号可以包含数字和字母。")`
	case "password", "password-disabled":
		return prefix + `input.PasswordInput(c, &value, ` + options + `)`
	case "password-outside":
		return prefix + `ui.Row(c).FillWidth().Gap(8).Children(func() {
    ui.Column(c).Grow(1).MinWidth(0).Children(func() {
        input.Input(c, &value, ` + options + `)
    })
    label := "显示"
    if visible { label = "隐藏" }
    button.Button(c, label, button.ButtonOptions{
        Style: button.ButtonStyle{Disabled: disabled},
    }).OnClick(func() { visible = !visible })
}) // The next build's Password flag follows visible; editor identity is stable.`
	case "custom-edge":
		return "edge := theme.Colors(c.Theme().Dark).Brand.Alpha(.6)\n" + prefix + `input.Input(c, &value, ` + options + `)`
	case "textarea":
		return prefix + fmt.Sprintf(`input.StyleInput(c, ui.TextArea(c, &value)).Height(100).
    Label("多行正文").Placeholder("写下多行内容…").
    Disabled(%t).ReadOnly(%t).Invalid(%t)`, d.Disabled, d.ReadOnly, d.Invalid)
	default:
		return prefix + `input.Input(c, &value, ` + options + `)`
	}
}
