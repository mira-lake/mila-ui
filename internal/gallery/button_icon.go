package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
)

type iconAction struct {
	id, labelKey, glyph string
	variant             button.Variant
	callback            string // Host function in the copied Go example.
}

// Button-03 shows all five actions in its document and the first two on its card.
var iconActions = []iconAction{
	{"icon-copy", "buttonSections18", "copy", button.Quiet, "copyAction"},
	{"icon-refresh", "buttonSections19", "refresh-cw", button.Quiet, "refresh"},
	{"icon-undo", "buttonSections20", "undo-2", button.Quiet, "undo"},
	{"icon-redo", "buttonSections21", "redo-2", button.Quiet, "redo"},
	{"icon-remove", "buttonSections22", "trash", button.Danger, "remove"},
}

func (action iconAction) button(c *ui.Context, style button.Style) ui.Element {
	c.Key(action.id)
	style.Variant = action.variant
	return button.IconButton(c, galleryText(c.Locale(), action.labelKey), icons.Must(action.glyph), style)
}

func (s *State) iconButtonDetail() documentDetail {
	const id = "button-icon-actions"
	var code string
	if !s.Browser.ModuleStageOnly {
		d := buttonExampleState(&s.ButtonFamily.Examples, id)
		key := actionCodeKey{id, s.locale, d.Disabled, d.Reduced}
		code = d.actionSource.get(key, func() string { return iconButtonCode(d, s.locale) })
	}
	return documentDetail{
		Stages: []documentStage{
			s.buttonSpecimenStage(id, galleryText(s.locale, "buttonSections16"),
				func(c *ui.Context, d *buttonExample) {
					for _, action := range iconActions {
						action.button(c, buttonStyle(d)).OnClick(func() {
							d.Last, d.LastActionKey = "buttonSections24", action.labelKey
						})
					}
				}, true),
		},
		Code: code,
	}
}

func iconButtonCode(d *buttonExample, language string) string {
	variants := [...]string{button.Quiet: "Quiet", button.Primary: "Primary", button.Neutral: "Neutral", button.Danger: "Danger"}
	var b strings.Builder
	fmt.Fprintf(&b, "button.ActionGroup(c).Gap(12).Children(func() {\n    style := button.Style{Disabled: %t, ReduceMotion: %t}\n", d.Disabled, d.Reduced)
	for _, action := range iconActions {
		fmt.Fprintf(&b, `
    c.Key(%q)
    style.Variant = button.%s
    button.IconButton(c, %q, icons.Must(%q), style).OnClick(%s)
`, action.id, variants[action.variant], galleryText(language, action.labelKey), action.glyph, action.callback)
	}
	b.WriteString("})")
	return b.String()
}
