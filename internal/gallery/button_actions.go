package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/icons"
)

func isActionButton(id string) bool {
	return id == "button-copy-icon" || id == "button-copy-text" || id == "button-expand"
}

func actionButtonCatalogEntry(index int, id, kind string) CatalogEntry {
	return buttonCatalogEntry(index, id, galleryText("zh-Hans", "action"+kind+"Name"), galleryText("zh-Hans", "action"+kind+"Purpose"))
}

func renderActionButton(c *ui.Context, id string, d *buttonExample) {
	style := buttonStyle(d)
	style.Size, style.Variant = mila.Small, mila.Quiet
	style.IconOnly = id == "button-copy-icon"
	mila.ActionGroup(c).Gap(6).Children(func() {
		c.Key("copy-reply")
		mila.CopyButton(c, galleryText(c.Locale(), "actionCopyLabel"), galleryText(c.Locale(), "actionSample"), mila.CopyButtonOptions{Style: style, ExpandLabel: id == "button-expand"})
		if id == "button-expand" {
			c.Key("branch-reply")
			mila.ExpandingIconButton(c, galleryText(c.Locale(), "actionBranchLabel"), icons.GitFork(), style).OnClick(func() { d.Last = "actionBranchFeedback" })
		}
	})
}

func (s *State) actionButtonSections(id string) []documentSection {
	kind, family := "CopyIcon", "Copy"
	if id == "button-copy-text" {
		kind = "CopyText"
	} else if id == "button-expand" {
		kind, family = "Expand", "Expand"
	}
	return []documentSection{
		{ID: "action", Title: galleryText(s.locale, "action"+kind+"Name"), Body: func(c *ui.Context, width float32) {
			d := buttonExampleState(&s.ButtonFamily.Examples, id)
			if !s.Browser.ModuleStageOnly {
				ui.Text(c, galleryText(c.Locale(), "action"+family+"Description")).FontSize(mila.FontBody).LineHeight(1.6).TextColor(mila.Colors(s.Dark).Secondary)
			}
			o := documentExampleOptions{ID: id, Label: galleryText(c.Locale(), "action"+kind+"Name"), Code: d.actionCode(id, c.Locale()), Preview: func() {
				ui.Column(c).AlignItems(ui.Start).Gap(12).Children(func() {
					ui.Text(c, galleryText(c.Locale(), "actionSample")).FontSize(mila.FontBody).LineHeight(1.6)
					renderActionButton(c, id, d)
				})
			}, Settings: func() {
				ui.Row(c).Wrap().Gap(16).Children(func() {
					mila.Checkbox(c, &d.Disabled, mila.CheckboxOptions{Label: galleryText(c.Locale(), "buttonSpecimen01")})
					mila.Checkbox(c, &d.Reduced, mila.CheckboxOptions{Label: galleryText(c.Locale(), "buttonSpecimen02")})
				})
			}}
			if d.Last != "" {
				o.Feedback = func() { ui.Text(c, galleryText(c.Locale(), d.Last)).FontSize(mila.FontBody).LineHeight(1.6) }
			}
			s.documentExample(c, o)
		}},
		{ID: "contract", Title: galleryText(s.locale, "buttonSections60"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, galleryText(c.Locale(), "action"+family+"Contract")).FontSize(mila.FontBody).LineHeight(1.7)
		}},
		{ID: "api", Title: "API", Body: func(c *ui.Context, width float32) {
			ui.Text(c, galleryText(c.Locale(), "action"+family+"API")).FontSize(mila.FontBody).LineHeight(1.7)
		}},
	}
}

type actionCodeKey struct {
	id, language      string
	disabled, reduced bool
}

func (d *buttonExample) actionCode(id, language string) string {
	return d.actionSource.get(actionCodeKey{id, language, d.Disabled, d.Reduced}, func() string {
		code := fmt.Sprintf(`c.Key("copy-reply")
mila.CopyButton(c, %q, %q, mila.CopyButtonOptions{
    Style: mila.ButtonStyle{Size: mila.Small, Variant: mila.Quiet,
        IconOnly: %t, Disabled: %t, ReduceMotion: %t},
    ExpandLabel: %t,
})`, galleryText(language, "actionCopyLabel"), galleryText(language, "actionSample"), id == "button-copy-icon", d.Disabled, d.Reduced, id == "button-expand")
		if id == "button-expand" {
			code = "mila.ActionGroup(c).Gap(6).Children(func() {\n" + code + fmt.Sprintf(`
c.Key("branch-reply")
mila.ExpandingIconButton(c, %q, icons.GitFork(), mila.ButtonStyle{
    Size: mila.Small, Variant: mila.Quiet, Disabled: %t, ReduceMotion: %t,
}).OnClick(branchFromOriginalReply)
})`, galleryText(language, "actionBranchLabel"), d.Disabled, d.Reduced)
		}
		return code
	})
}
