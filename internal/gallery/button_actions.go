package gallery

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func isActionButton(id string) bool {
	return id == "button-copy-icon" || id == "button-copy-text" || id == "button-expand"
}

func actionButtonCatalogEntry(index int, id, kind string) CatalogEntry {
	entry := buttonCatalogEntry(index, id, galleryText("zh-Hans", "action"+kind+"Name"), galleryText("zh-Hans", "action"+kind+"Purpose"))
	entry.sourceFile = "button_actions.go"
	return entry
}

func renderActionButton(id string, d *buttonExample) {
	c := ui.Current()
	face := buttonStyle(d)
	face.Size, face.Variant = button.Small, button.Quiet
	face.IconOnly = id == "button-copy-icon"
	theme.WithReducedMotion(d.Reduced, func() {
		button.ActionGroup().Style(style.Gap(6)).Children(func() {
			copyBtn := button.CopyButton(galleryText(c.Locale(), "actionCopyLabel"), galleryText(c.Locale(), "actionSample"), button.CopyButtonOptions{Style: face, ExpandLabel: id == "button-expand"}).Disabled(d.Disabled.Get)
			if id == "button-copy-icon" {
				copyBtn.TooltipPlacement(ui.Placement{Side: ui.SideBottom, Align: style.Start, Offset: 6})
			}
			if id == "button-expand" {
				button.ExpandingIconButton(galleryText(c.Locale(), "actionBranchLabel"), icons.GitFork(), face).Disabled(d.Disabled.Get).OnClick(setText(d.Last, "actionBranchFeedback"))
			}
		})
	})
}

func (s *State) actionButtonDetail(id string) documentDetail {
	kind, code := "CopyIcon", "Button-13"
	if id == "button-copy-text" {
		kind, code = "CopyText", "Button-14"
	} else if id == "button-expand" {
		kind, code = "Expand", "Button-15"
	}
	d := s.buttonExample(id)
	stage := documentStage{
		ID:    "action",
		Title: galleryText(s.locale, "action"+kind+"Name"),
		Preview: func(_ float32) {
			c := ui.Current()
			ui.Column().Style(style.Align(style.Start), style.Gap(12)).Children(func() {
				ui.Text(galleryText(c.Locale(), "actionSample")).Style(buttonBodySize(), style.LineHeight(1.6))
				renderActionButton(id, d)
			})
		},
		Settings: func() {
			c := ui.Current()
			ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
				checkbox.Checkbox(d.Disabled, checkbox.Options{Label: func() string { return galleryText(c.Locale(), "buttonSpecimen01") }})
				checkbox.Checkbox(d.Reduced, checkbox.Options{Label: func() string { return galleryText(c.Locale(), "buttonSpecimen02") }})
			})
		},
	}
	if id == "button-expand" {
		stage.Feedback = d.feedback
	}
	return documentDetail{Stages: []documentStage{stage}, Code: compiledExample(code)}
}
