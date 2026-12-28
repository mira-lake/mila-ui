package chart

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func chartRoot(build func(root ui.Element, disabled ui.Reader[bool])) ui.Element {
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(10))
	disabled := paintutil.EffectiveDisabled(root)
	root.Children(func() {
		build(root, disabled)
	})
	return root
}

func plotBody(height float32, loading prop.Bool, message prop.Text, status func() string, build func()) {
	c := ui.Current()
	tokens := theme.TokensOf()
	if loading != nil {
		ui.Show(loading, func() {
			ui.Text(i18n.Live(c, "lineLoading")).Style(paintutil.SecondaryCaption(tokens))
		})
	}
	if message != nil {
		hasMsg := ui.NewMemo(func() bool { return message() != "" })
		ui.Show(hasMsg, func() {
			ui.Text(message).Style(paintutil.DangerCaption(tokens)).Selectable()
		})
	}
	mount.KeyedString(status, func(key string) {
		switch key {
		case "":
			build()
		case "empty":
			showEmpty := func() bool {
				return !prop.ReadBool(loading) && prop.ReadText(message) == ""
			}
			ui.Show(showEmpty, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(height), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
					ui.Text(i18n.Live(c, "lineEmpty")).Style(paintutil.SecondaryCaption(tokens))
				})
			})
		default:
			el := ui.Text(i18n.Live(c, key)).Style(paintutil.DangerCaption(tokens))
			if key != "lineInvalidRange" {
				el.Style(s.Height(height))
			}
		}
	})
}
