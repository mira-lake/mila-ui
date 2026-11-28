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
			// Native span padding adds visual separation without adding copy
			// characters or changing the comparison's exact-source ranges.
			body := strings.TrimRight(s.Text, " \t\r\n")
			if body == "" {
				body = s.Text
			}
			span := ui.Span{Text: body}
			role := ui.RoleNone
			switch s.Kind {
			case Deleted:
				span.Color, span.Background, span.Strikethrough = diff.DeletedText, diff.DeletedSurface, true
				role = ui.RoleDeletion
			case Inserted:
				span.Color, span.Background, span.Underline = diff.AddedText, diff.AddedSurface, true
				role = ui.RoleInsertion
			}
			span.PaddingX, span.Radius = 2, 2
			ui.RichText(c.Key(i), span, ui.Span{Text: s.Text[len(body):]}).Role(role)
		}
	})
	return root
}
