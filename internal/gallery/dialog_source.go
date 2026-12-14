package gallery

import (
	"fmt"
	"strings"

	"github.com/mira-lake/mila-ui/ui/prop"
)

func (d *dialogDemo) source(index int, language string) string {
	d.init()
	cacheKey := dialogCodeKey{language, d.width(), d.Busy.Get(), d.Footerless.Get()}
	if d.code.matches(cacheKey) {
		return d.code.text
	}
	return d.code.build(cacheKey, func() string {
		o := dialogOptions(index, language, d.width())
		icon := ""
		if index == 1 {
			icon = ", Icon: icons.Info()"
		}
		if index == 4 {
			icon = ", Icon: icons.TriangleAlert()"
		}
		body := fmt.Sprintf("ui.Text(%q).Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Body) })).Style(style.LineHeight(1.6))", dialogCopy(language, fmt.Sprintf("Body%d", index)))
		switch index {
		case 2:
			body = fmt.Sprintf(`errorText := func() string {
            if m.Attempted.Get() && strings.TrimSpace(m.Value.Get()) == "" { return %q }
            return ""
        }
        input.SettingRow(input.FieldOptions{Label: prop.Str(%q), Help: prop.Str(%q), Error: errorText, Stacked: true}, func() ui.Element {
            return input.Input(m.Value, input.Options{Label: prop.Str(%q), Placeholder: prop.Str(%q),
                Invalid: func() bool { return errorText() != "" },
            }).OnSubmit(m.submit).AutoFocus().Disabled(m.Busy.Get)
        })`, dialogCopy(language, "Required"), dialogCopy(language, "Field"), dialogCopy(language, "FieldHelp"), dialogCopy(language, "Field"), dialogCopy(language, "Placeholder"))
		case 3:
			body = fmt.Sprintf(`for i := range 12 {
            ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
                ui.Text(fmt.Sprintf("%%02d · %%s", i+1, %q)).Style(style.FontWeight(500))
                ui.Text(%q).Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Body) })).Style(style.TextColor(style.Palette.TextMuted)).Style(style.LineHeight(1.6))
            })
        }`, dialogCopy(language, "Section"), dialogCopy(language, "Paragraph"))
		case 5:
			body = fmt.Sprintf(`ui.Text(%q).Style(style.LineHeight(1.6))
        button.StyleButton(ui.Button(%q), button.Style{}).AutoFocus().OnClick(func() { m.Child.Set(true) })
        ui.OnCleanup(func() { m.Child.Set(false) })
        surface.Dialog(m.Child, surface.DialogOptions{Title: prop.Str(%q), Description: prop.Str(%q), Width: 360}, func() {
            ui.Text(%q).Style(style.LineHeight(1.6))
        }, func() {
            button.StyleButton(ui.Button(%q), button.Style{Variant: button.Primary}).AutoFocus().OnClick(func() { m.Child.Set(false) })
        }, m.ChildScroll)`, dialogCopy(language, "NestedBody"), dialogCopy(language, "OpenChild"), dialogCopy(language, "ChildTitle"), dialogCopy(language, "ChildDescription"), dialogCopy(language, "ChildBody"), dialogCopy(language, "Back"))
		}
		label, variant := dialogCopy(language, "Continue"), "button.Primary"
		if index == 2 {
			label = dialogCopy(language, "Submit")
		}
		cancelFocus := ""
		entry := "Dialog"
		if index == 4 {
			entry = "AlertDialog"
			label = dialogCopy(language, "Confirm")
			variant = "button.Danger"
			cancelFocus = ".AutoFocus()"
		}
		confirmButton := fmt.Sprintf(`button.StyleButton(ui.Button(%q), button.Style{Variant: %s, Busy: m.Busy.Get}).OnClick(m.submit)`, label, variant)
		if index == 2 {
			confirmButton = fmt.Sprintf(`button.LoadingButton(%q, button.Options{Style: button.Style{Variant: %s, Busy: m.Busy.Get}}).OnClick(m.submit)`, label, variant)
		}
		actions := fmt.Sprintf(`func() {
        button.StyleButton(ui.Button(%q), button.Style{Variant: button.Quiet})%s.OnClick(func() { m.Open.Set(false) })
        %s
    }`, dialogCopy(language, "Cancel"), cancelFocus, confirmButton)
		if index == 0 && d.Footerless.Get() {
			actions = "nil"
		}
		validation := ""
		if index == 2 {
			validation = "\n    if strings.TrimSpace(m.Value.Peek()) == \"\" { return }"
		}
		imports := []string{`"github.com/egoist/mygo/ui"`, `"github.com/mira-lake/mila-ui/ui/button"`, `"github.com/mira-lake/mila-ui/ui/prop"`, `"github.com/mira-lake/mila-ui/ui/surface"`}
		if index != 2 {
			imports = append(imports, `"github.com/egoist/mygo/style"`)
		}
		if index != 2 && index != 5 {
			imports = append(imports, `"github.com/mira-lake/mila-ui/ui/theme"`)
		}
		if index == 1 || index == 4 {
			imports = append(imports, `"github.com/mira-lake/mila-ui/ui/icons"`)
		}
		if index == 2 {
			imports = append(imports, `"strings"`, `"github.com/mira-lake/mila-ui/ui/input"`)
		}
		if index == 3 {
			imports = append(imports, `"fmt"`)
		}
		return fmt.Sprintf(`import (
    %s
)

// Keep one instance per window. The host supplies real execution and receipts.
type DialogExample struct {
    Open, Child, Busy, Attempted, Confirmed *ui.Signal[bool]
    Value *ui.Signal[string]
    Scroll, ChildScroll *ui.ScrollState
}

func NewDialogExample() *DialogExample {
    return &DialogExample{
        Open: ui.NewSignal(false), Child: ui.NewSignal(false), Busy: ui.NewSignal(%t),
        Attempted: ui.NewSignal(false), Confirmed: ui.NewSignal(false), Value: ui.NewSignal(""),
        Scroll: ui.NewScrollState(), ChildScroll: ui.NewScrollState(),
    }
}

func (m *DialogExample) View() {
    ui.Row().Children(func() {
        button.StyleButton(ui.Button(%q), button.Style{}).OnClick(func() { m.Open.Set(true) })
    })
    surface.%s(m.Open, surface.DialogOptions{
        Title: prop.Str(%q), Description: prop.Str(%q), Width: %.0f%s,
    }, func() {
        %s
    }, %s, m.Scroll)
}

func (m *DialogExample) submit() {
    if !m.Open.Peek() || m.Child.Peek() || m.Busy.Peek() { return }
    m.Attempted.Set(true)%s
    // This example records local intent only.
    m.Confirmed.Set(true)
    m.Open.Set(false)
}`, strings.Join(imports, "\n    "), d.Busy.Get(), dialogCopy(language, "Open"), entry, prop.ReadText(o.Title), prop.ReadText(o.Description), o.Width, icon, body, actions, validation)
	})
}
