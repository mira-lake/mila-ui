package gallery

import (
	"fmt"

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
			button.CopyButton(galleryText(c.Locale(), "actionCopyLabel"), galleryText(c.Locale(), "actionSample"), button.CopyButtonOptions{Style: face, ExpandLabel: id == "button-expand"}).Disabled(d.Disabled.Get)
			if id == "button-expand" {
				button.ExpandingIconButton(galleryText(c.Locale(), "actionBranchLabel"), icons.GitFork(), face).Disabled(d.Disabled.Get).OnClick(setText(d.Last, "actionBranchFeedback"))
			}
		})
	})
}

func (s *State) actionButtonDetail(id string) documentDetail {
	kind := "CopyIcon"
	if id == "button-copy-text" {
		kind = "CopyText"
	} else if id == "button-expand" {
		kind = "Expand"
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
	return documentDetail{Stages: []documentStage{stage}, BuildCode: func() string { return d.actionCode(id, s.locale) }}
}

type actionCodeKey struct {
	id, language      string
	disabled, reduced bool
}

func (d *buttonExample) actionCode(id, language string) string {
	cacheKey := actionCodeKey{id, language, d.Disabled.Get(), d.Reduced.Get()}
	if d.actionSource.matches(cacheKey) {
		return d.actionSource.text
	}
	return d.actionSource.build(cacheKey, func() string {
		code := fmt.Sprintf(`button.CopyButton(%q, %q, button.CopyButtonOptions{
    Style: button.Style{Size: button.Small, Variant: button.Quiet, IconOnly: %t},
    ExpandLabel: %t,
}).Disabled(%t)`, galleryText(language, "actionCopyLabel"), galleryText(language, "actionSample"), id == "button-copy-icon", id == "button-expand", cacheKey.disabled)
		if id == "button-expand" {
			code = "button.ActionGroup().Style(style.Gap(6)).Children(func() {\n" + code + fmt.Sprintf(`
button.ExpandingIconButton(%q, icons.GitFork(), button.Style{
    Size: button.Small, Variant: button.Quiet,
}).Disabled(%t).OnClick(branchFromOriginalReply)
})`, galleryText(language, "actionBranchLabel"), cacheKey.disabled)
		}
		return fmt.Sprintf("theme.WithReducedMotion(ui.NewSignal(%t), func() {\n%s\n})", cacheKey.reduced, code)
	})
}
