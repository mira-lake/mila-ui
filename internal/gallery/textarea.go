package gallery

import (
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
