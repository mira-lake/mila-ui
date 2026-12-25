package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
)

type iconAction struct {
	id, labelKey, glyph string
	variant             button.Variant
}

// Button-03 shows all five actions in its document and the first two on its card.
var iconActions = []iconAction{
	{"icon-copy", "buttonSections18", "copy", button.Quiet},
	{"icon-refresh", "buttonSections19", "refresh-cw", button.Quiet},
	{"icon-undo", "buttonSections20", "undo-2", button.Quiet},
	{"icon-redo", "buttonSections21", "redo-2", button.Quiet},
	{"icon-remove", "buttonSections22", "trash", button.Danger},
}

func (action iconAction) button(style button.Style) ui.Element {
	c := ui.Current()
	style.Variant = action.variant
	return button.IconButton(galleryText(c.Locale(), action.labelKey), icons.Must(action.glyph), style).Key(action.id)
}

func (s *State) iconButtonDetail() documentDetail {
	const id = "button-icon-actions"
	stage := s.buttonSpecimenStage(id, galleryText(s.locale, "buttonSections16"),
		func(d *buttonExample) {
			for _, action := range iconActions {
				action.button(buttonStyle(d)).Disabled(d.Disabled.Get).OnClick(func() {
					d.report("buttonSections24", action.labelKey)
				})
			}
		}, true)
	stage.Feedback = reserveFeedbackLineFor(stage.Feedback, buttonFeedbackLineHeight, func(loc string) string {
		return galleryText(loc, "buttonSections24", map[string]any{"action": galleryText(loc, iconActions[0].labelKey)})
	})
	return documentDetail{
		Stages: []documentStage{stage},
		Code:   compiledExample("Button-03"),
	}
}
