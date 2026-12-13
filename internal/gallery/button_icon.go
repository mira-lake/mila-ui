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

func (action iconAction) button(style button.Style) ui.Element {
	c := ui.Current()
	style.Variant = action.variant
	return button.IconButton(galleryText(c.Locale(), action.labelKey), icons.Must(action.glyph), style).Key(action.id)
}

func (s *State) iconButtonDetail() documentDetail {
	const id = "button-icon-actions"
	d := s.buttonExample(id)
	return documentDetail{
		Stages: []documentStage{
			s.buttonSpecimenStage(id, galleryText(s.locale, "buttonSections16"),
				func(d *buttonExample) {
					for _, action := range iconActions {
						action.button(buttonStyle(d)).Disabled(d.Disabled.Get).OnClick(func() {
							d.report("buttonSections24", action.labelKey)
						})
					}
				}, true),
		},
		BuildCode: func() string {
			key := actionCodeKey{id, s.locale, d.Disabled.Get(), d.Reduced.Get()}
			if d.actionSource.matches(key) {
				return d.actionSource.text
			}
			return d.actionSource.store(key, iconButtonCode(d, s.locale))
		},
	}
}

func iconButtonCode(d *buttonExample, language string) string {
	variants := [...]string{button.Quiet: "Quiet", button.Primary: "Primary", button.Neutral: "Neutral", button.Danger: "Danger"}
	var b strings.Builder
	disabled := d.Disabled.Get()
	fmt.Fprintf(&b, "theme.WithReducedMotion(ui.NewSignal(%t), func() {\n    button.ActionGroup().Style(style.Gap(12)).Children(func() {\n        face := button.Style{}\n", d.Reduced.Get())
	for _, action := range iconActions {
		fmt.Fprintf(&b, `
        face.Variant = button.%s
        button.IconButton(%q, icons.Must(%q), face).Key(%q).Disabled(%t).OnClick(%s)
`, variants[action.variant], galleryText(language, action.labelKey), action.glyph, action.id, disabled, action.callback)
	}
	b.WriteString("    })\n})")
	return b.String()
}
