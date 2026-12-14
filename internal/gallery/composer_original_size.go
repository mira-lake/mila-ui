package gallery

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (s *State) composerOriginalSize() {
	c := ui.Current()
	locale := c.Locale()

	size := c.Size()
	gutter := func() float32 {
		if size.Get().Width < composerAttachmentsWidth+2*documentExampleInset {
			return theme.SpaceControl
		}
		return documentExampleInset
	}
	d := &s.Composers.AttachmentsForm
	d.seed(locale)
	var editor *ui.TextAreaElement

	// The detail and stage are mutually exclusive mounts of the same Form.
	// The detail's tracked scroll and host settings survive on the window model.

	ui.Column().Key("composer-original-size-stage").Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Background)).Children(func() {
		s.originalSizeHeader("composer-original-size-back")

		ui.ScrollView().Key("conversation").Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Dynamic(func() style.Attr { return style.Padding(theme.SpaceSection, gutter()) }), style.Align(style.Center)).Label(galleryText(locale, "composerOriginalSizeTopic")).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.MaxWidth(composerAttachmentsWidth), style.MinWidth(0), style.Gap(20)).Children(func() {
				ui.Text(galleryText(locale, "composerOriginalSizeTopic")).
					Role(ui.RoleHeading).Style(theme.Style(func(tok *theme.Tokens) style.Attr { return style.FontSize(tok.Typography.Section) }), style.FontWeight(600))

				speechbubble.Bubble(speechbubble.Options{
					Text: prop.Str(galleryText(locale, "composerOriginalSizeRequest")), PreviewLines: -1,
				}).Key("request")

				speechbubble.Bubble(speechbubble.Options{
					Text: prop.Str(galleryText(locale, "composerOriginalSizeResponse")), PreviewLines: -1,
					Alignment: speechbubble.Start, Unframed: true,
				}).Key("response")
				ui.DynamicOn(func() string {
					d.receipt.Get()
					if d.LastAction == "submitted" {
						return d.LastEvent.Text
					}
					return ""
				}, func(text string) {
					if strings.TrimSpace(text) != "" {
						speechbubble.Bubble(speechbubble.Options{Text: prop.Str(text)}).Key("sent")
					}
				})
			})
		})
		ui.Column().Key("composer").Style(style.Width(style.Fill), style.NoShrink(true), style.Align(style.Center)).Style(style.Dynamic(func() style.Attr { return style.Padding(0, gutter(), theme.SpaceControl) })).
			Children(func() {
				renderComposerAttachments(d, false, func(ed *ui.TextAreaElement) { editor = ed })
			})
	})
	ui.Shortcut(0, ui.KeyEscape, func() {
		if c.ShortcutRepeated() || editor != nil && editor.Valid() && editor.Composing() {
			return
		}
		if d.Composer.Expanded {
			d.Composer.Expanded = false
			d.Composer.Refresh()
			return
		}
		s.closeOriginalSize()
	})
}
