package codechrome

import "github.com/egoist/mygo/ui"

// MarkdownBaseline belongs to one editor. The panel observes its
// confirmations independently of document loads and edits.
type MarkdownBaseline struct {
	saved markdownText
}

func (b *MarkdownBaseline) savedMarkdown() *markdownText { return &b.saved }

// ResumeMarkdown restores a parked document if neither backing model was
// changed while detached. A background save may have advanced its baseline.
type ResumeMarkdown func(saved string) bool

type markdownText struct {
	Park func() ResumeMarkdown
	// CommitRich returns the input that lost focus while committing a mark.
	CommitRich func() ui.Element
	Text       string
	changed    *ui.Signal[uint64]
	confirmed  *ui.Signal[uint64]
}

// Confirmations counts successful acknowledgments, even for identical text.
func (m *markdownText) Confirmations() *ui.Signal[uint64] {
	if m.confirmed == nil {
		m.confirmed = ui.NewSignal(uint64(0))
	}
	return m.confirmed
}

func (m *markdownText) Confirm() {
	seq := m.Confirmations()
	seq.Set(seq.Peek() + 1)
}

func (m *markdownText) Get() string {
	if m.changed == nil {
		m.changed = ui.NewSignal(uint64(0))
	}
	m.changed.Get()
	return m.Text
}

func (m *markdownText) Set(text string) {
	m.Text = text
	// A load can replace a draft without changing its saved text. Paused
	// status displays follow this signal even when edit metrics are idle.
	if m.changed != nil {
		m.changed.Set(m.changed.Peek() + 1)
	}
}

// SavedMarkdown tracks the exact Markdown last loaded or confirmed by the host.
func SavedMarkdown(doc interface{ savedMarkdown() *markdownText }) *markdownText {
	return doc.savedMarkdown()
}
