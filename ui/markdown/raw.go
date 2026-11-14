package markdown

import (
	"bytes"
	"encoding/json"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// FormatJSON indents JSON without decoding values. Key order, duplicate keys,
// number spellings and string escapes survive. On invalid or partial JSON it
// returns the exact input and an error. The caller retains the original source.
func FormatJSON(source string) (string, error) {
	var b bytes.Buffer
	if err := json.Indent(&b, []byte(source), "", "  "); err != nil {
		return source, err
	}
	return b.String(), nil
}

// jsonPresentation retains only the last exact input and its display result for
// one reader. Formatting never changes authoritative bytes or reading state.
type jsonPresentation struct {
	source, formatted string
	ready, valid      bool
}

func (p *jsonPresentation) format(source string) (string, bool) {
	if !p.ready || p.source != source {
		formatted, err := FormatJSON(source)
		*p = jsonPresentation{source: source, formatted: formatted, ready: true, valid: err == nil}
	}
	return p.formatted, p.valid
}

// ReadingMarkdown returns native Markdown options with Mila typography and no
// per-fence copy button. It shares MarkdownReader's compact 14 DIP reading scale.
// Keep the options per reading object; set OnLink and
// LoadImage only to caller-authorized actions. Nil LoadImage does not load media.
// View, not Stream, renders completed/local updates without reveal animation.
func ReadingMarkdown() markdown.Options {
	th := &markdown.Theme{}
	applyReadingTypography(th, theme.FontBody)
	return markdown.Options{
		Theme: th,
		CodeBlock: func(c *ui.Context, b *markdown.CodeBlockView) {
			ui.Column(c).MinWidth(0).Gap(theme.SpaceInline).Children(func() {
				if b.Language != "" {
					ui.Text(c, b.Language).Unselectable().FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
				}
				b.Body(c)
			})
		},
	}
}

// RawBlock shows source verbatim in a bounded, two-axis native scroll area.
// Set a stable Context key before calling; retain a separate scroll per object
// and presentation. Selection/Ctrl+C copies selected raw text, not Markdown.
// No copy action or I/O is attached. The returned element expires this build.
func RawBlock(c *ui.Context, source string, scroll *ui.ScrollState, height float32) ui.Element {
	return ui.ScrollBoth(c).TrackScroll(scroll).FillWidth().MinWidth(0).Height(height).
		Background(theme.Colors(c.Theme().Dark).Inset).Radius(c.Theme().Radius).Padding(12).KeepScrollbars(true).Children(func() {
		ui.Text(c, source).Font("monospace").FontSize(13).LineHeight(1.5).NoWrap().Shrink(0).Selectable()
	})
}
