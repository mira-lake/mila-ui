package gallery

import (
	"fmt"

	"github.com/mira-lake/mila-ui/ui/textarea"
)

func textAreaOptions(id string, locale string) textarea.Options {
	o := textarea.Options{
		Label: galleryText(locale, "textAreaLabel"), Placeholder: galleryText(locale, "textAreaPlaceholder"),
		MinLines: 3, MaxLines: 8,
	}
	if id == "textarea-fixed" {
		o.MinLines, o.MaxLines = 4, 4
	}
	return o
}

func textAreaCode(id string, d *inputExample, locale string) string {
	o := textAreaOptions(id, locale)
	return fmt.Sprintf(`value := ui.NewSignal("")
textarea.TextArea(value, textarea.Options{
    Label: %q, Placeholder: %q,
    MinLines: %d, MaxLines: %d,
    Disabled: %t, ReadOnly: %t, Invalid: %t,
})`, o.Label, o.Placeholder, o.MinLines, o.MaxLines, d.Disabled.Get(), d.ReadOnly.Get(), d.Invalid.Get())
}
