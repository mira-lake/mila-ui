package markdown

import (
	"bytes"
	"encoding/json"
	"math"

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

// ReadingMarkdown returns native Markdown options with Mila typography and no
// per-fence copy button. It shares MarkdownReader's reading scale.
// Keep the options per reading object; set OnLink and
// LoadImage only to caller-authorized actions. Nil LoadImage does not load media.
// View, not Stream, renders completed/local updates without reveal animation.
func ReadingMarkdown(c *ui.Context) markdown.Options {
	typ := theme.TokensOf(c).Typography
	th := &markdown.Theme{Font: typ.ReadingFont, CodeFont: typ.MonoFont}
	applyReadingTypography(th, typ.ReadingSize)
	return markdown.Options{
		Theme: th,
		CodeBlock: func(c *ui.Context, b *markdown.CodeBlockView) {
			ui.Column(c).MinWidth(0).Gap(theme.SpaceInline).Children(func() {
				if b.Language != "" {
					ui.Text(c, b.Language).Unselectable().FontSize(theme.TokensOf(c).Typography.Caption).TextColor(theme.TokensOf(c).Text.Muted)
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
	if !(height > 0 && height <= math.MaxFloat32) {
		height = 0
	}
	tok := theme.TokensOf(c)
	well := ui.ScrollBoth(c).TrackScroll(scroll).FillWidth().MinWidth(0).Height(height)
	if scroll != nil && (scroll.MaxY > 0.5 || scroll.MaxX > 0.5) {
		well.KeepScrollbars(true)
	}
	return tok.ApplyInset(well).Padding(12).Children(func() {
		ui.Text(c, source).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Label).LineHeight(1.5).NoWrap().Shrink(0).Selectable()
	})
}
