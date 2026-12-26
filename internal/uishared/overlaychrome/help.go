package overlaychrome

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/helptipcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// HelpShortcut describes one action-and-keybinding row inside a contextual help
// surface. Label and Note accept reactive getters so text updates in place.
type HelpShortcut struct {
	Label prop.Text
	Keys  []string
	Note  prop.Text
}

// HelpSectionHeading renders the compact muted heading above a help section.
func HelpSectionHeading(tokens ui.Reader[*theme.Tokens], heading prop.Text) ui.Element {
	toks := resolveTokensReader(tokens)
	return ui.Text(heading).Style(
		paintutil.MicroSize(toks),
		paintutil.MutedText(toks),
		s.FontWeight(s.Semibold),
		s.SingleLine(true),
	)
}

// HelpInlineSpans converts parsed inline help Markdown runs into styled spans.
func HelpInlineSpans(tok theme.Tokens, runs []helptipcore.InlineRun) []ui.Span {
	spans := make([]ui.Span, 0, len(runs))
	for _, r := range runs {
		switch r.Kind {
		case helptipcore.RunStrong:
			spans = append(spans, ui.Span{
				Text:  r.Text,
				Style: s.Of(s.TextColor(tok.Text.Primary), s.FontWeight(s.Semibold)),
			})
		case helptipcore.RunEmphasis:
			spans = append(spans, ui.Span{
				Text:  r.Text,
				Style: s.Of(s.TextColor(tok.Text.Secondary), s.Italic(true)),
			})
		case helptipcore.RunCode:
			spans = append(spans, ui.Span{
				Text: r.Text,
				Style: s.Of(
					s.Font(tok.Typography.MonoFont),
					s.FontSize(tok.Typography.Micro),
					s.FontWeight(s.Medium),
					s.TextColor(tok.Text.Primary),
					s.Background(tok.RestingSurface(tok.Surface.Hover)),
					s.Radius(tok.Radius.Small),
					s.Padding(1, 4),
				),
			})
		default:
			spans = append(spans, ui.Span{
				Text:  r.Text,
				Style: s.TextColor(tok.Text.Secondary),
			})
		}
	}
	return spans
}

// HelpShortcutRows renders the wrapping action-and-shortcut rows shared by
// contextual help surfaces. renderKey mounts one keycap widget per key label.
func HelpShortcutRows(tokens ui.Reader[*theme.Tokens], items []HelpShortcut, renderKey func(string)) {
	toks := resolveTokensReader(tokens)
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
				ui.Text(it.Label).Style(
					s.Grow(1),
					s.MinWidth(72),
					s.SingleLine(true),
					s.Ellipsis("…"),
					paintutil.SecondaryCaption(toks),
				)
				ui.Row().Style(
					s.MaxWidth(s.Percent(100)),
					s.MinWidth(0),
					s.Shrink(1),
					s.Wrap(true),
					s.Align(s.Center),
					s.Gap(3),
				).Children(func() {
					if renderKey != nil {
						for _, keyLabel := range it.Keys {
							renderKey(keyLabel)
						}
					}
					if it.Note != nil {
						HelpShortcutNote(toks, it.Note)
					}
				})
			})
		}
	})
}

// HelpShortcutNote renders an inline help shortcut note, formatting a lone
// inline code span as a compact monospace pill and mixed prose as styled spans.
func HelpShortcutNote(tokens ui.Reader[*theme.Tokens], note prop.Text) {
	if note == nil {
		return
	}
	toks := resolveTokensReader(tokens)
	runs := ui.NewMemoFunc(func() []helptipcore.InlineRun {
		return helptipcore.ParseInline(note())
	}, slices.Equal)
	singleCode := ui.NewMemo(func() bool {
		r := runs.Get()
		return len(r) == 1 && r[0].Kind == helptipcore.RunCode
	})
	ui.Show(singleCode, func() {
		ui.Row().Style(
			s.MaxWidth(s.Percent(100)),
			s.MinWidth(0),
			s.Shrink(1),
			s.Align(s.Center),
			s.Height(20),
			s.Padding(0, 6),
			s.BorderWidth(theme.BorderWidthBase),
			s.Radius(func() float32 { return toks.Get().Radius.Small }),
			s.Background(func() s.Color { tok := toks.Get(); return tok.RestingSurface(tok.Surface.Hover) }),
			s.BorderColor(func() s.Color { return toks.Get().Border.Quiet }),
		).Children(func() {
			ui.Text(func() string {
				if r := runs.Get(); len(r) > 0 {
					return r[0].Text
				}
				return ""
			}).Style(
				s.MinWidth(0),
				s.Shrink(1),
				s.SingleLine(true),
				s.Ellipsis("…"),
				s.FontWeight(s.Semibold),
				s.Font(func() string { return toks.Get().Typography.MonoFont }),
				paintutil.MicroSize(toks),
				paintutil.PrimaryText(toks),
			)
		})
	}, func() {
		ui.Show(func() bool { return len(runs.Get()) > 0 }, func() {
			ui.Row().Style(s.MaxWidth(s.Percent(100)), s.MinWidth(0), s.Shrink(1), s.Align(s.Center)).Children(func() {
				ui.Spans(func() []ui.Span {
					return HelpInlineSpans(*toks.Get(), runs.Get())
				}).Style(
					s.MinWidth(0),
					s.Shrink(1),
					s.LineHeight(theme.LineHeightCaption),
					paintutil.CaptionSize(toks),
				)
			})
		})
	})
}
