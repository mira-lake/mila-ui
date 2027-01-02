package overlaychrome

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/helptipcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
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
	return mount.Text(
		heading,
		paintutil.MicroSize(toks),
		paintutil.MutedText(toks),
		s.FontWeight(s.Semibold),
		s.SingleLine(true),
	)
}

// HelpInlineSpans converts parsed inline help Markdown runs into styled spans.
func HelpInlineSpans(tok theme.Tokens, runs []helptipcore.InlineRun) []ui.Span {
	return helpInlineSpans(&tok, runs)
}

func helpInlineSpans(tok *theme.Tokens, runs []helptipcore.InlineRun) []ui.Span {
	var styles [helptipcore.RunCode + 1]s.Attr
	spans := make([]ui.Span, len(runs))
	for i, r := range runs {
		kind := r.Kind
		if kind > helptipcore.RunCode {
			kind = helptipcore.RunText
		}
		if styles[kind] == (s.Attr{}) {
			styles[kind] = inlineStyle(tok, kind)
		}
		spans[i] = ui.Span{Text: r.Text, Style: styles[kind]}
	}
	return spans
}

func inlineStyle(tok *theme.Tokens, kind helptipcore.RunKind) s.Attr {
	switch kind {
	case helptipcore.RunStrong:
		return s.Of(s.TextColor(tok.Text.Primary), s.FontWeight(s.Semibold))
	case helptipcore.RunEmphasis:
		return s.Of(s.TextColor(tok.Text.Secondary), s.Italic(true))
	case helptipcore.RunCode:
		return s.Of(
			s.Font(tok.Typography.MonoFont),
			s.FontSize(tok.Typography.Micro),
			s.FontWeight(s.Medium),
			s.TextColor(tok.Text.Primary),
			s.Background(tok.RestingSurface(tok.Surface.Hover)),
			s.Radius(tok.Radius.Small),
			s.Padding(1, 4),
		)
	default:
		return s.TextColor(tok.Text.Secondary)
	}
}

// HelpShortcutRows renders the wrapping action-and-shortcut rows shared by
// contextual help surfaces. renderKey mounts one keycap widget per key label.
func HelpShortcutRows(tokens ui.Reader[*theme.Tokens], items []HelpShortcut, renderKey func(string)) {
	toks := resolveTokensReader(tokens)
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(5)).Children(func() {
		for _, item := range items {
			ui.Row().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Wrap(true),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				s.GapX(10),
				s.GapY(4),
			).Children(func() {
				mount.Text(
					item.Label,
					s.Grow(1),
					s.MinWidth(0),
					s.MaxWidth(s.Percent(100)),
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
						for _, keyLabel := range item.Keys {
							renderKey(keyLabel)
						}
					}
					if item.Note != nil {
						helpShortcutNote(toks, item.Note)
					}
				})
			})
		}
	})
}

// helpShortcutNote renders an inline help shortcut note, formatting a lone
// inline code span as a compact monospace pill and mixed prose as styled spans.
func helpShortcutNote(toks ui.Reader[*theme.Tokens], note prop.Text) {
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
					return helpInlineSpans(toks.Get(), runs.Get())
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
