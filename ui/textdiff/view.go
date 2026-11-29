package textdiff

import (
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Display selects which source contributions appear in the text flow.
type Display int

const (
	// Combined displays deletions and insertions together in reading order.
	Combined Display = iota
	// OriginalOnly displays the original text without review decorations.
	OriginalOnly
	// ReplacementOnly displays the replacement text without review decorations.
	ReplacementOnly
)

// Options controls plain-text presentation. Zero FontSize and LineHeight use
// 14 DIP and 1.7. Display defaults to Combined. Description is caller-localized
// context; the native text keeps its complete visible content as its name.
type Options struct {
	Description          string
	Display              Display
	FontSize, LineHeight float32
}

// View renders native selectable, wrapping text with deletion/insertion roles.
// It performs no comparison, request, editing or persistence. Key before calling;
// retain the Comparison, never the returned build-scoped Element. Combined copy
// follows the visible flow including both changed versions. Use Original and
// Replacement for exact-source exports. A nil comparison renders empty text.
func View(c *ui.Context, comparison *Comparison, o Options) ui.Element {
	size, lineHeight := o.FontSize, o.LineHeight
	if !(size > 0 && size <= math.MaxFloat32) {
		size = theme.FontBody
	}
	if !(lineHeight > 0 && lineHeight <= math.MaxFloat32) {
		lineHeight = 1.7
	}
	var source string
	var segments []Segment
	if comparison != nil {
		switch o.Display {
		case OriginalOnly:
			source = comparison.Original()
		case ReplacementOnly:
			source = comparison.Replacement()
		default:
			segments = comparison.segments
		}
	}
	root := ui.Text(c, source).FillWidth().MinWidth(0).FontSize(size).LineHeight(lineHeight).Selectable()
	if o.Description != "" {
		root.Description(o.Description)
	}
	if len(segments) == 0 {
		return root
	}
	diff := theme.TokensFor(c.Theme()).Diff
	root.Children(func() {
		for i, s := range segments {
			if s.Kind == Unchanged {
				ui.Text(c.Key(i), s.Text)
				continue
			}
			role := ui.RoleNone
			switch s.Kind {
			case Deleted:
				role = ui.RoleDeletion
			case Inserted:
				role = ui.RoleInsertion
			}
			trimmedLeft := strings.TrimLeft(s.Text, " \t\r\n")
			if trimmedLeft == "" {
				ui.RichText(c.Key(i), whitespaceSpans(s.Text, s.Kind, diff)...).Role(role)
				continue
			}
			// Native span padding adds visual separation without adding copy
			// characters or changing the comparison's exact-source ranges.
			lead := s.Text[:len(s.Text)-len(trimmedLeft)]
			body := strings.TrimRight(trimmedLeft, " \t\r\n")
			trail := trimmedLeft[len(body):]
			span := ui.Span{Text: body, PaddingX: 2, Radius: 2}
			switch s.Kind {
			case Deleted:
				span.Color, span.Background, span.Strikethrough = diff.DeletedText, diff.DeletedSurface, true
			case Inserted:
				span.Color, span.Background, span.Underline = diff.AddedText, diff.AddedSurface, true
			}
			var buf [3]ui.Span
			spans := buf[:0]
			if lead != "" {
				spans = append(spans, ui.Span{Text: lead})
			}
			spans = append(spans, span)
			if trail != "" {
				spans = append(spans, ui.Span{Text: trail})
			}
			ui.RichText(c.Key(i), spans...).Role(role)
		}
	})
	return root
}

// whitespaceSpans renders pure ASCII whitespace and line-break differences with
// visible markers (· for space, → for tab, ⏎ for line breaks). Deleted markers
// omit strikethrough so · and → remain readable; inserted line breaks emit a
// trailing real newline so subsequent text wraps to the next line.
func whitespaceSpans(text string, kind Kind, diff theme.DiffTokens) []ui.Span {
	style := ui.Span{PaddingX: 2, Radius: 2}
	switch kind {
	case Deleted:
		style.Color, style.Background = diff.DeletedText, diff.DeletedSurface
	case Inserted:
		style.Color, style.Background, style.Underline = diff.AddedText, diff.AddedSurface, true
	}
	var spans []ui.Span
	var run strings.Builder
	flush := func() {
		if run.Len() == 0 {
			return
		}
		s := style
		s.Text = run.String()
		spans = append(spans, s)
		run.Reset()
	}
	for i := 0; i < len(text); {
		switch text[i] {
		case ' ':
			run.WriteRune('·')
			i++
		case '\t':
			run.WriteRune('→')
			i++
		case '\r':
			if i+1 < len(text) && text[i+1] == '\n' {
				i += 2
			} else {
				i++
			}
			run.WriteRune('⏎')
			if kind == Inserted {
				flush()
				spans = append(spans, ui.Span{Text: "\n"})
			}
		case '\n':
			i++
			run.WriteRune('⏎')
			if kind == Inserted {
				flush()
				spans = append(spans, ui.Span{Text: "\n"})
			}
		default:
			run.WriteByte(text[i])
			i++
		}
	}
	flush()
	return spans
}
