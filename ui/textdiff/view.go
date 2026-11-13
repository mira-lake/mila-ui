package textdiff

import "github.com/egoist/mygo/ui"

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
	if size <= 0 {
		size = 14
	}
	if lineHeight <= 0 {
		lineHeight = 1.7
	}
	root := ui.Text(c, "").FillWidth().MinWidth(0).FontSize(size).LineHeight(lineHeight).Selectable()
	if o.Description != "" {
		root.Description(o.Description)
	}
	if comparison == nil {
		return root
	}
	root.Children(func() {
		for i, s := range comparison.segments {
			if o.Display == OriginalOnly && s.Kind == Inserted || o.Display == ReplacementOnly && s.Kind == Deleted {
				continue
			}
			e := ui.Text(c.Key(i), s.Text)
			if o.Display == OriginalOnly || o.Display == ReplacementOnly {
				continue
			}
			switch s.Kind {
			case Deleted:
				e.TextColor(c.Theme().Danger).TextBackground(c.Theme().Danger.Alpha(.09)).Strikethrough().Role(ui.RoleDeletion)
			case Inserted:
				e.TextColor(c.Theme().Success).TextBackground(c.Theme().Success.Alpha(.14)).Underline().Role(ui.RoleInsertion)
			}
		}
	})
	return root
}
