package chart

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func chartStatus(t theme.Tokens, loading bool, message string) {
	if loading {
		ui.Text(i18n.Text("lineLoading", nil)).Style(s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Secondary))
	}
	if message != "" {
		ui.Text(message).Style(s.FontSize(t.Typography.Caption), s.TextColor(t.Status.Danger.Text)).Selectable()
	}
}

func chartEmpty(t theme.Tokens, height float32, loading bool, message string) {
	if loading || message != "" {
		return
	}
	ui.Box().Style(s.Width(s.Fill), s.Height(height), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
		ui.Text(i18n.Text("lineEmpty", nil)).Style(s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Secondary))
	})
}

// Give the caller its own disabled layer so chained overrides cannot
// clear a chart's internal input policy.
func chartRoot(disabled func() bool, build func()) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(10)).Disabled(disabled).Children(build)
	})
}

func plotBody(height func() float32, loading func() bool, message func() string, status func() string, build func()) {
	tokens := theme.TokensOf()
	ui.Dynamic(func() { chartStatus(*tokens.Get(), loading(), message()) })
	ui.DynamicOn(status, func(key string) {
		switch key {
		case "":
			build()
		case "empty":
			ui.Dynamic(func() { chartEmpty(*tokens.Get(), height(), loading(), message()) })
		default:
			ui.Text(i18n.Text(key, nil)).Style(s.Dynamic(func() s.Attr {
				t := tokens.Get()
				base := s.Of(s.FontSize(t.Typography.Caption), s.TextColor(t.Status.Danger.Text))
				if key == "lineInvalidRange" {
					return base
				}
				return s.Of(base, s.Height(height))
			}))
		}
	})
}
