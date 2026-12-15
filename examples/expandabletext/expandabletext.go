// Package expandabletextexamples contains canonical, compilable Mila UI expandable text usage examples.
package expandabletextexamples

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/expandabletext"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Message holds host-owned text content and disclosure state for expandable text examples.
type Message struct {
	ID       string
	Text     string
	Expanded *ui.Signal[bool]
}

// ExpandableText01 demonstrates standard 3-line expandable text matched to an opaque card surface.
//
//mila:example ExpandableText-01
func ExpandableText01(message *Message) {
	// Match the fade gradient to the opaque surface hosting the text.
	tokens := theme.TokensOf()
	background := func() style.Color {
		tok := tokens.Get()
		switch tok.Mode {
		case theme.AppearanceBlack:
			return tok.Surface.Canvas
		case theme.AppearanceDark:
			return tok.Surface.Subtle
		}
		return tok.Surface.Raised
	}
	// Keep message.Expanded = ui.NewSignal(false) with the original message.
	ui.Column().Key(message.ID).Style(
		style.Width(style.Fill),
		style.MaxWidth(620),
		style.MinWidth(0),
		style.Padding(12, 16),
		style.Background(background),
	).Children(func() {
		expandabletext.Text(message.Expanded, message.Text, expandabletext.Options{
			Duration:       240 * time.Millisecond,
			Lines:          3,
			FadeBackground: background,
			MoreLabel:      prop.Str("Read more"),
			LessLabel:      prop.Str("Show less"),
		}).Style(style.Width(style.Fill), style.MaxWidth(style.Percent(100)))
	})
}

// ExpandableText02 demonstrates compact 2-line expandable text for dense list previews.
//
//mila:example ExpandableText-02
func ExpandableText02(message *Message) {
	// Match the fade gradient to the opaque surface hosting the text.
	tokens := theme.TokensOf()
	background := func() style.Color {
		tok := tokens.Get()
		switch tok.Mode {
		case theme.AppearanceBlack:
			return tok.Surface.Canvas
		case theme.AppearanceDark:
			return tok.Surface.Subtle
		}
		return tok.Surface.Raised
	}
	// Keep message.Expanded = ui.NewSignal(false) with the original message.
	ui.Column().Key(message.ID).Style(
		style.Width(style.Fill),
		style.MaxWidth(620),
		style.MinWidth(0),
		style.Padding(12, 16),
		style.Background(background),
	).Children(func() {
		expandabletext.Text(message.Expanded, message.Text, expandabletext.Options{
			Duration:       240 * time.Millisecond,
			Lines:          2,
			FadeBackground: background,
			MoreLabel:      prop.Str("Read more"),
			LessLabel:      prop.Str("Show less"),
		}).Style(style.Width(style.Fill), style.MaxWidth(style.Percent(100)))
	})
}

// ExpandableText03 demonstrates extended 6-line expandable text for longer excerpts.
//
//mila:example ExpandableText-03
func ExpandableText03(message *Message) {
	// Match the fade gradient to the opaque surface hosting the text.
	tokens := theme.TokensOf()
	background := func() style.Color {
		tok := tokens.Get()
		switch tok.Mode {
		case theme.AppearanceBlack:
			return tok.Surface.Canvas
		case theme.AppearanceDark:
			return tok.Surface.Subtle
		}
		return tok.Surface.Raised
	}
	// Keep message.Expanded = ui.NewSignal(false) with the original message.
	ui.Column().Key(message.ID).Style(
		style.Width(style.Fill),
		style.MaxWidth(620),
		style.MinWidth(0),
		style.Padding(12, 16),
		style.Background(background),
	).Children(func() {
		expandabletext.Text(message.Expanded, message.Text, expandabletext.Options{
			Duration:       240 * time.Millisecond,
			Lines:          6,
			FadeBackground: background,
			MoreLabel:      prop.Str("Read more"),
			LessLabel:      prop.Str("Show less"),
		}).Style(style.Width(style.Fill), style.MaxWidth(style.Percent(100)))
	})
}
