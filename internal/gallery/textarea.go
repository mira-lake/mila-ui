package gallery

import (
	"fmt"

	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/textarea"
)

func textAreaOptions(id string, locale string) textarea.Options {
	o := textarea.Options{
		Label: prop.Str(galleryText(locale, "textAreaLabel")), Placeholder: prop.Str(galleryText(locale, "textAreaPlaceholder")),
		MinLines: 3, MaxLines: 8,
	}
	if id == "textarea-fixed" {
		o.MinLines, o.MaxLines = 4, 4
	}
	return o
}

func textAreaCode(id string, d *inputExample, locale string) string {
	o := textAreaOptions(id, locale)
	readOnlyExpr, invalidExpr := "prop.False", "prop.False"
	if d.ReadOnly.Get() {
		readOnlyExpr = "prop.True"
	}
	if d.Invalid.Get() {
		invalidExpr = "prop.True"
	}
	return fmt.Sprintf(`value := ui.NewSignal("")
textarea.TextArea(value, textarea.Options{
    Label: prop.Str(%q), Placeholder: prop.Str(%q),
    MinLines: %d, MaxLines: %d,
    ReadOnly: %s, Invalid: %s,
}).Disabled(%t)`, prop.ReadText(o.Label), prop.ReadText(o.Placeholder), o.MinLines, o.MaxLines, readOnlyExpr, invalidExpr, d.Disabled.Get())
}
