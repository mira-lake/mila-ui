package gallery

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (s *State) composerOriginalSize(c *ui.Context) {
	locale := c.Locale()
	w, h := c.Size()
	gutter := documentExampleInset
	if w < composerAttachmentsWidth+2*documentExampleInset {
		gutter = theme.SpaceControl
	}
	d := &s.Composers.AttachmentsForm
	expandedBefore := d.Composer.Expanded
	var composing bool

	// The detail and stage are mutually exclusive mounts of the same Form.
	// The detail's tracked scroll and host settings survive on the window model.
	c.Key("composer-original-size-stage")
	ui.Column(c).Fill().Background(c.Theme().Background).Children(func() {
		s.originalSizeHeader(c, "composer-original-size-back", w, h)

		c.Key("conversation")
		ui.Scroll(c).FillWidth().Grow(1).MinHeight(0).Padding(theme.SpaceSection, gutter).
			AlignItems(ui.Center).Label(galleryText(locale, "composerOriginalSizeTopic")).Children(func() {
			ui.Column(c).FillWidth().MaxWidth(composerAttachmentsWidth).MinWidth(0).Gap(20).Children(func() {
				ui.Text(c, galleryText(locale, "composerOriginalSizeTopic")).
					Role(ui.RoleHeading).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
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

	// Window-scope shortcuts run behind native overlay shortcuts. Yield Escape
	// when the composer was expanded (so Esc collapses it first) or during IME
	// composition.
	if !expandedBefore && !composing && c.Shortcut(0, ui.KeyEscape) && !c.ShortcutRepeated() {
		s.closeOriginalSize()
	}
}
