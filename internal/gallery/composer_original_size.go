package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (s *State) composerOriginalSizeAction(c *ui.Context) {
	c.Key("composer-original-size")
	trigger := button.Button(c, galleryText(c.Locale(), "composerOriginalSizeOpen"), button.ButtonOptions{
		Icon:  icons.Maximize(),
		Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small},
	}).AlignSelf(ui.Start).OnClick(func() {
		s.Browser.OriginalSizeOpen = true
	})
	if s.Browser.RestoreOriginalSizeFocus {
		s.Browser.RestoreOriginalSizeFocus = false
		trigger.Focus()
	}
}

func (s *State) composerOriginalSize(c *ui.Context) {
	locale := c.Locale()
	w, h := c.Size()
	gutter := documentExampleInset
	if w < composerAttachmentsWidth+2*documentExampleInset {
		gutter = theme.SpaceControl
	}
	d := &s.Composers.AttachmentsForm
	closeStage := func() {
		s.Browser.OriginalSizeOpen = false
		s.Browser.RestoreOriginalSizeFocus = true
	}
	var composing bool

	// The detail and stage are mutually exclusive mounts of the same Form.
	// The detail's tracked scroll and host settings survive on the window model.
	c.Key("composer-original-size-stage")
	ui.Column(c).Fill().Background(c.Theme().Background).Children(func() {
		ui.Row(c).FillWidth().Height(44).Shrink(0).Padding(0, theme.SpaceControl).
			Gap(theme.SpaceControl).AlignItems(ui.Center).
			BorderWidth(0, 0, 1, 0).BorderColor(c.Theme().Border.Alpha(.5)).Children(func() {
			c.Key("composer-original-size-back")
			button.Button(c, galleryText(locale, "composerOriginalSizeBack"), button.ButtonOptions{
				Icon:  icons.ArrowLeft(),
				Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small},
			}).AutoFocus().OnClick(closeStage)
			ui.Spacer(c)
			ui.Text(c, fmt.Sprintf("%.0f × %.0f DIP", w, h)).FontSize(theme.FontCaption).
				FontFeatures("tnum").TextColor(c.Theme().TextMuted).SingleLine()
		})

		c.Key("conversation")
		ui.Scroll(c).FillWidth().Grow(1).MinHeight(0).Padding(theme.SpaceSection, gutter).
			AlignItems(ui.Center).Label(galleryText(locale, "composerOriginalSizeTopic")).Children(func() {
			ui.Column(c).FillWidth().MaxWidth(composerAttachmentsWidth).MinWidth(0).Gap(20).Children(func() {
				ui.Text(c, galleryText(locale, "composerOriginalSizeTopic")).
					Role(ui.RoleHeading).FontSize(theme.FontSection).FontWeight(600)
				c.Key("request")
				speechbubble.Bubble(c, speechbubble.Options{
					Text: galleryText(locale, "composerOriginalSizeRequest"), PreviewLines: -1,
				})
				c.Key("response")
				speechbubble.Bubble(c, speechbubble.Options{
					Text: galleryText(locale, "composerOriginalSizeResponse"), PreviewLines: -1,
					Alignment: speechbubble.Start, Unframed: true,
				})
				if d.LastAction == "submitted" && strings.TrimSpace(d.LastEvent.Text) != "" {
					c.Key("sent")
					speechbubble.Bubble(c, speechbubble.Options{Text: d.LastEvent.Text})
				}
			})
		})
		c.Key("composer")
		ui.Column(c).FillWidth().Shrink(0).Padding(0, gutter, theme.SpaceControl).
			AlignItems(ui.Center).Children(func() {
			renderComposerAttachments(c, d, false, func(editor ui.Element) {
				composing = editor.Composing()
			})
		})
	})

	// Window-scope shortcuts run behind native overlay shortcuts. Some hosts
	// can also deliver Escape alongside preedit; leave that key to the IME.
	if c.Shortcut(0, ui.KeyEscape) && !c.ShortcutRepeated() && !composing {
		closeStage()
	}
}
