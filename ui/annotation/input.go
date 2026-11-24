package annotation

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func selectionInput(c *ui.Context, s *State, o ReaderOptions, available func() bool) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Text(c, i18n.Text(c, "annotationSelection", nil)).FontSize(theme.FontLabel).FontWeight(600).Grow(1)
		ui.Text(c, i18n.Text(c, "annotationShortcut", nil)).FontSize(11).TextColor(c.Theme().TextMuted)
	})
	input := textarea.TextArea(c.Key("draft"), &s.Draft, textarea.Options{Label: i18n.Text(c, "annotationComment", nil), Placeholder: i18n.Text(c, "annotationPlaceholder", nil), MinLines: 2, MaxLines: 4}).Bind(&s.editor)
	composing := inputComposing(input)
	collect := func() {
		if composing || !available() {
			return
		}
		if _, err := s.Collect(); err == nil {
			s.reader.Focus(c)
		}
	}
	input.OnShortcut(ui.Ctrl, ui.KeyEnter, collect).OnShortcut(ui.Super, ui.KeyEnter, collect).
		OnShortcut(0, ui.KeyEscape, func() {
			if !composing && available() {
				s.Cancel()
				s.reader.Focus(c)
			}
		})
	ui.Row(c).FillWidth().Justify(ui.End).Gap(6).Children(func() {
		button.Button(c.Key("cancel"), i18n.Text(c, "annotationCancel", nil), button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet, ReduceMotion: o.ReduceMotion}, Icon: icons.X()}).OnClick(func() {
			if available() {
				s.Cancel()
				s.reader.Focus(c)
			}
		})
		button.Button(c.Key("collect"), i18n.Text(c, "annotationAdd", nil), button.Options{Style: button.Style{Size: button.Small, Variant: button.Primary, Disabled: strings.TrimSpace(s.Draft) == "", ReduceMotion: o.ReduceMotion}, Icon: icons.Plus()}).OnClick(collect)
	})
}

// inputComposing also protects the frame in which an IME confirms its text.
func inputComposing(input ui.Element) bool {
	was := ui.Local(input, "composing", func() bool { return false })
	current := input.Composing()
	composing := *was || current
	*was = current
	return composing
}
