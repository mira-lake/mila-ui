package gallery

import (
	"fmt"

	mila "github.com/mira-lake/mila-ui"
)

func textAreaOptions(id string, d *inputExample, locale string) mila.TextAreaOptions {
	o := mila.TextAreaOptions{
		Label: galleryText(locale, "textAreaLabel"), Placeholder: galleryText(locale, "textAreaPlaceholder"),
		MinLines: 3, MaxLines: 8, Disabled: d.Disabled, ReadOnly: d.ReadOnly, Invalid: d.Invalid,
	}
	if id == "textarea-fixed" {
		o.MinLines, o.MaxLines = 4, 4
	}
	return o
}

func textAreaCode(id string, d *inputExample, locale string) string {
	o := textAreaOptions(id, d, locale)
	return fmt.Sprintf(`// Retain value in the host model; reuse the same key across builds.
c.Key(%q)
mila.TextArea(c, &value, mila.TextAreaOptions{
    Label: %q, Placeholder: %q,
    MinLines: %d, MaxLines: %d,
    Disabled: %t, ReadOnly: %t, Invalid: %t,
})`, id, o.Label, o.Placeholder, o.MinLines, o.MaxLines, o.Disabled, o.ReadOnly, o.Invalid)
}
