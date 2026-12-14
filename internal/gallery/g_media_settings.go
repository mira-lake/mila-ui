package gallery

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func mediaCaption() style.Attr {
	return theme.Style(func(t *theme.Tokens) style.Attr {
		return style.Of(style.FontSize(t.Typography.Caption), style.TextColor(style.Palette.TextMuted))
	})
}

func mediaChoice(key, label string, value *ui.Signal[string], choices ...segmented.SegmentOption) {
	ui.Column().Key(key).Style(style.Width(style.Fill), style.Gap(6)).Children(func() {
		ui.Text(label).Style(mediaCaption())
		segmented.Segmented(value, choices, segmented.Options{Label: prop.Str(label), Size: button.Small})
	})
}
