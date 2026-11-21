package gallery

import (
	"fmt"
	"strings"
)

func (d *dialogDemo) source(index int, language string) string {
	return d.code.get(dialogCodeKey{language, d.Width, d.Busy, d.Footerless}, func() string {
		o := dialogOptions(index, language, d.Width)
		icon := ""
		if index == 1 {
			icon = ", Icon: icons.Info()"
		}
		if index == 4 {
			icon = ", Icon: icons.TriangleAlert()"
		}
		body := fmt.Sprintf("ui.Text(c, %q).FontSize(theme.FontBody).LineHeight(1.6)", dialogCopy(language, fmt.Sprintf("Body%d", index)))
		switch index {
		case 2:
			body = fmt.Sprintf(`errorText := ""
        if m.Attempted && strings.TrimSpace(m.Value) == "" { errorText = %q }
        c.Key("value-field")
        input.SettingRow(c, input.FieldOptions{Label: %q, Help: %q, Error: errorText, Stacked: true}, func() ui.Element {
            c.Key("value")
            return input.Input(c, &m.Value, input.InputOptions{Label: %q, Placeholder: %q, Invalid: errorText != "", Disabled: m.Busy}).AutoFocus().OnSubmit(m.submit)
        })`, dialogCopy(language, "Required"), dialogCopy(language, "Field"), dialogCopy(language, "FieldHelp"), dialogCopy(language, "Field"), dialogCopy(language, "Placeholder"))
		case 3:
			body = fmt.Sprintf(`for i := range 12 {
            c.Key(i)
            ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
                ui.Text(c, fmt.Sprintf("%%02d · %%s", i+1, %q)).FontWeight(500)
                ui.Text(c, %q).FontSize(theme.FontBody).TextColor(c.Theme().TextMuted).LineHeight(1.6)
            })
        }`, dialogCopy(language, "Section"), dialogCopy(language, "Paragraph"))
		case 5:
			body = fmt.Sprintf(`ui.Text(c, %q).LineHeight(1.6)
        c.Key("child-trigger")
        button.StyleButton(c, ui.Button(c, %q), button.ButtonStyle{}).Bind(&m.ChildTrigger).AutoFocus().OnClick(func() { m.Child = true })
        c.Key(&m.Child)
        surface.Dialog(c, &m.Child, surface.DialogOptions{Title: %q, Description: %q, Width: 360}, func() {
            ui.Text(c, %q).LineHeight(1.6)
        }, func() {
            button.StyleButton(c, ui.Button(c, %q), button.ButtonStyle{Variant: button.Primary}).AutoFocus().OnClick(func() { m.Child = false })
        }, &m.ChildScroll)
        if m.ChildWasOpen && !m.Child { m.ChildTrigger.Focus(c) }
        m.ChildWasOpen = m.Child`, dialogCopy(language, "NestedBody"), dialogCopy(language, "OpenChild"), dialogCopy(language, "ChildTitle"), dialogCopy(language, "ChildDescription"), dialogCopy(language, "ChildBody"), dialogCopy(language, "Back"))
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
		confirmButton := fmt.Sprintf(`button.StyleButton(c, ui.Button(c, %q), button.ButtonStyle{Variant: %s, Busy: m.Busy}).OnClick(m.submit)`, label, variant)
		if index == 2 {
			confirmButton = fmt.Sprintf(`button.LoadingButton(c, %q, button.ButtonOptions{Style: button.ButtonStyle{Variant: %s, Busy: m.Busy}}).OnClick(m.submit)`, label, variant)
		}
		actions := fmt.Sprintf(`func() {
        button.StyleButton(c, ui.Button(c, %q), button.ButtonStyle{Variant: button.Quiet})%s.OnClick(func() { m.Open = false })
        %s
    }`, dialogCopy(language, "Cancel"), cancelFocus, confirmButton)
		if index == 0 && d.Footerless {
			actions = "nil"
		}
		validation := ""
		if index == 2 {
			validation = "\n    if strings.TrimSpace(m.Value) == \"\" { return }"
		}
		imports := []string{`"github.com/egoist/mygo/ui"`, `"github.com/mira-lake/mila-ui/ui/button"`, `"github.com/mira-lake/mila-ui/ui/surface"`}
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
		constructor := ""
		if index == 2 && d.Busy {
			constructor = `
// NewDialogExample starts with a pending operation. Update Busy as work finishes.
func NewDialogExample() *DialogExample {
    return &DialogExample{Busy: true}
}
`
		}
		return fmt.Sprintf(`import (
    %s
)

// Keep one instance per window. The host supplies real execution and receipts.
type DialogExample struct {
    Open, Child, Busy, Attempted, Confirmed bool
    ChildWasOpen bool
    ChildTrigger ui.Handle
    Value string
    Scroll, ChildScroll ui.ScrollState
}%s

func (m *DialogExample) View(c *ui.Context) {
    ui.Row(c).Children(func() {
        button.StyleButton(c, ui.Button(c, %q), button.ButtonStyle{}).OnClick(func() { m.Open = true })
    })
    c.Key(m)
    surface.%s(c, &m.Open, surface.DialogOptions{
        Title: %q, Description: %q, Width: %.0f%s,
    }, func() {
        %s
    }, %s, &m.Scroll)
    if !m.Open { m.Child = false }
}

func (m *DialogExample) submit() {
    if m.Busy { return }
    m.Attempted = true%s
    // This example records local intent only.
    m.Confirmed, m.Open = true, false
}`, strings.Join(imports, "\n    "), constructor, dialogCopy(language, "Open"), entry, o.Title, o.Description, o.Width, icon, body, actions, validation)
	})
}
