package expandablecardexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ExpandableCard06 demonstrates a single flat unframed information section inside a host column.
//
//mila:example ExpandableCard-06
func ExpandableCard06(model *Model) {
	// Keep model.Open initialized to ui.NewSignal(true) and model.Version to ui.NewSignal(1).
	c := ui.Current()
	caption := theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Caption) })
	muted := style.TextColor(style.Palette.TextMuted)
	secondary := style.TextColor(func() style.Color { t := c.Theme(); return t.Text.Mix(t.TextMuted, .4) })
	count := func(value string) {
		ui.Text(value).Style(caption, style.FontFeatures("tnum"), muted)
	}
	ui.Column().Style(
		style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(380), style.Gap(0),
		style.AlignSelf(style.Start), style.BorderWidth(1, 1, 0, 1), style.Background(style.Palette.Background),
		style.BorderColor(func() style.Color { t := c.Theme(); return t.Border.Mix(t.Surface, .45) }),
	).Children(func() {
		card.ExpandableCard(model.Open, card.ExpandableCardOptions{
			Flat:    true,
			Title:   prop.Str("Reference documents"),
			Summary: func() { count("3") },
			Actions: func() {
				button.IconButton("Refresh documents", icons.RefreshCw(), button.Style{
					Variant: button.Quiet,
					Size:    button.Small,
				}).OnClick(func() { model.Version.Set(model.Version.Peek() + 1) })
			},
		}, func() {
			for _, pair := range [][2]string{
				{"Editorial checklist", "Ready"},
				{"Image guidelines", "Draft"},
				{"Release notes", "Updated"},
			} {
				ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceInline), style.Align(style.Center)).Children(func() {
					ui.Icon(icons.FileText()).Style(style.Width(theme.IconSmall), style.Height(theme.IconSmall), style.NoShrink(true), muted)
					ui.Text(pair[0]).Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.FontSize(13), secondary)
					ui.Text(pair[1]).Style(style.Width(64), style.SingleLine(true), style.TextAlign(style.End), caption, muted)
				})
			}
		})
	})
}

// ExpandableCard07 demonstrates stacked flat information sections sharing one sidebar column container.
//
//mila:example ExpandableCard-07
func ExpandableCard07(model *Model) {
	// Keep Open and More initialized to ui.NewSignal(true), EmptyOpen to ui.NewSignal(false), and Version to ui.NewSignal(1).
	c := ui.Current()
	caption := theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Caption) })
	muted := style.TextColor(style.Palette.TextMuted)
	secondary := style.TextColor(func() style.Color { t := c.Theme(); return t.Text.Mix(t.TextMuted, .4) })
	count := func(value string) {
		ui.Text(value).Style(caption, style.FontFeatures("tnum"), muted)
	}
	ui.Column().Style(
		style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(380), style.Gap(0),
		style.AlignSelf(style.Start), style.BorderWidth(1, 1, 0, 1), style.Background(style.Palette.Background),
		style.BorderColor(func() style.Color { t := c.Theme(); return t.Border.Mix(t.Surface, .45) }),
	).Children(func() {
		card.ExpandableCard(model.Open, card.ExpandableCardOptions{
			Flat:    true,
			Title:   prop.Str("Reference documents"),
			Summary: func() { count("3") },
			Actions: func() {
				button.IconButton("Refresh documents", icons.RefreshCw(), button.Style{
					Variant: button.Quiet,
					Size:    button.Small,
				}).OnClick(func() { model.Version.Set(model.Version.Peek() + 1) })
			},
		}, func() {
			for _, pair := range [][2]string{
				{"Editorial checklist", "Ready"},
				{"Image guidelines", "Draft"},
				{"Release notes", "Updated"},
			} {
				ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceInline), style.Align(style.Center)).Children(func() {
					ui.Icon(icons.FileText()).Style(style.Width(theme.IconSmall), style.Height(theme.IconSmall), style.NoShrink(true), muted)
					ui.Text(pair[0]).Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.FontSize(13), secondary)
					ui.Text(pair[1]).Style(style.Width(64), style.SingleLine(true), style.TextAlign(style.End), caption, muted)
				})
			}
		})
		card.ExpandableCard(model.More, card.ExpandableCardOptions{
			Flat:    true,
			Title:   prop.Str("Review activity"),
			Summary: func() { count("2") },
		}, func() {
			for _, text := range []string{"Illustration guidelines reviewed", "A revised style guide was published"} {
				ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceInline), style.Align(style.Start)).Children(func() {
					ui.Box().Style(style.Width(4), style.Height(4), style.NoShrink(true), style.Radius(2), style.Margin(7, 0, 0), style.Background(style.Palette.TextMuted))
					ui.Text(text).Style(style.Grow(1), style.MinWidth(0), style.FontSize(13), secondary)
				})
			}
		})
		card.ExpandableCard(model.EmptyOpen, card.ExpandableCardOptions{
			Flat:    true,
			Title:   prop.Str("Saved views"),
			Summary: func() { count("0") },
		}, func() {
			ui.Text("No saved views yet.").Style(caption, muted)
		})
	})
}
