package pathpicker

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/helptip"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type helpShortcutSpec struct {
	labelKey string
	keys     []string
	noteKey  string
}

var (
	helpNavShortcuts = []helpShortcutSpec{
		{labelKey: "pathPickerHelpMove", keys: []string{"↑", "↓"}},
		{labelKey: "pathPickerHelpDrill", keys: []string{"Tab", "/", ">"}},
		{labelKey: "pathPickerHelpUp", keys: []string{"⌫"}},
	}
	helpConfirmShortcuts = []helpShortcutSpec{
		{labelKey: "pathPickerHelpConfirm", keys: []string{"↵"}},
		{labelKey: "pathPickerHelpHidden", noteKey: "pathPickerHelpHiddenKey"},
		{labelKey: "pathPickerHelpCancel", keys: []string{"Esc"}},
	}
)

func helpTipOptions(c *ui.Context, tokens ui.Reader[*theme.Tokens]) helptip.Options {
	title := i18n.Live(c, "pathPickerHelpTitle")
	return helptip.Options{
		Label:    title,
		Tooltip:  title,
		Title:    title,
		Markdown: i18n.Live(c, "pathPickerHelpSummary"),
		Sections: []helptip.Section{
			{Body: func() { renderHelpShortcutSection(c, tokens, "pathPickerHelpGroupNav", helpNavShortcuts) }},
			{Body: func() { renderHelpShortcutSection(c, tokens, "pathPickerHelpGroupConfirm", helpConfirmShortcuts) }},
		},
	}
}

func renderHelpShortcutSection(c *ui.Context, tokens ui.Reader[*theme.Tokens], headingKey string, items []helpShortcutSpec) {
	ui.Text(i18n.Live(c, headingKey)).Style(
		paintutil.MicroSize(tokens),
		paintutil.MutedText(tokens),
		s.FontWeight(s.Semibold),
		s.SingleLine(true),
	)
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(5)).Children(func() {
		for _, item := range items {
			it := item
			ui.Row().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Wrap(true),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				s.GapX(10),
				s.GapY(4),
			).Children(func() {
				ui.Text(i18n.Live(c, it.labelKey)).Style(
					s.Grow(1),
					s.MinWidth(72),
					s.SingleLine(true),
					s.Ellipsis("…"),
					paintutil.SecondaryCaption(tokens),
				)
				ui.Row().Style(
					s.MaxWidth(s.Percent(100)),
					s.MinWidth(0),
					s.Shrink(1),
					s.Wrap(true),
					s.Align(s.Center),
					s.Gap(3),
				).Children(func() {
					for _, keyLabel := range it.keys {
						shortcut.Kbd(keyLabel, shortcut.KbdOptions{
							Size: shortcut.CapSmall,
						}).Style(s.BorderColor(func() s.Color {
							return tokens.Get().Border.Subtle
						}))
					}
					if it.noteKey != "" {
						ui.Spans(func() []ui.Span {
							return buildHelpNoteSpans(*tokens.Get(), i18n.TextFor(i18n.ResolveLocaleIn(c), it.noteKey, nil))
						}).Style(
							s.MinWidth(0),
							s.Shrink(1),
							s.LineHeight(theme.LineHeightCaption),
							paintutil.CaptionSize(tokens),
						)
					}
				})
			})
		}
	})
}

func buildHelpNoteSpans(tok theme.Tokens, raw string) []ui.Span {
	if raw == "" {
		return nil
	}
	baseStyle := s.TextColor(tok.Text.Secondary)
	codeStyle := s.Of(
		s.Font(tok.Typography.MonoFont),
		s.FontSize(tok.Typography.Micro),
		s.FontWeight(s.Medium),
		s.TextColor(tok.Text.Primary),
		s.Background(tok.RestingSurface(tok.Surface.Hover)),
		s.Radius(tok.Radius.Small),
		s.Padding(1, 4),
	)
	var spans []ui.Span
	rest := raw
	for len(rest) > 0 {
		openIdx := strings.IndexByte(rest, '`')
		if openIdx < 0 {
			spans = append(spans, ui.Span{Text: rest, Style: baseStyle})
			break
		}
		afterOpen := rest[openIdx+1:]
		closeIdx := strings.IndexByte(afterOpen, '`')
		if closeIdx <= 0 {
			spans = append(spans, ui.Span{Text: rest, Style: baseStyle})
			break
		}
		if openIdx > 0 {
			spans = append(spans, ui.Span{Text: rest[:openIdx], Style: baseStyle})
		}
		spans = append(spans, ui.Span{Text: afterOpen[:closeIdx], Style: codeStyle})
		rest = afterOpen[closeIdx+1:]
	}
	return spans
}
