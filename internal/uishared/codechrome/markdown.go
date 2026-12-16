package codechrome

import "github.com/egoist/mygo/ui"

// MarkdownBaseline belongs to one editor. Embedding it privately lets the
// panel acknowledge an earlier save without exposing setters on the editor.
type MarkdownBaseline struct {
	saved markdownText
}

func (b *MarkdownBaseline) savedMarkdown() *markdownText { return &b.saved }

type markdownText struct {
	// Loads and explicit saves publish the entire editor revision. Only a
	// late receipt needs to notify dirty observers independently.
	Text    string
	changed *ui.Signal[uint64]
}

func (m *markdownText) Get() string {
	if m.changed == nil {
		m.changed = ui.NewSignal(uint64(0))
	}
	m.changed.Get()
	return m.Text
}

func (m *markdownText) Set(text string) {
	if m.Text != text {
		m.Text = text
		if m.changed != nil {
			m.changed.Set(m.changed.Peek() + 1)
		}
	}
}

// SavedMarkdown tracks the exact Markdown last loaded or confirmed by the host.
func SavedMarkdown(doc interface{ savedMarkdown() *markdownText }) *markdownText {
	return doc.savedMarkdown()
}
