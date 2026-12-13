package markdown

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// maxFormatJSONOutputBytes bounds the formatted output produced by FormatJSON
// so deeply nested valid JSON cannot trigger quadratic indentation expansion.
const maxFormatJSONOutputBytes = 4 << 20

var errFormatJSONOutputLimit = errors.New("markdown: formatted JSON exceeds output size limit")

// FormatJSON indents JSON without decoding values. Key order, duplicate keys,
// number spellings and string escapes survive. Output size is bounded at 4 MiB
// to guard against quadratic indentation expansion on deeply nested JSON. On
// invalid, partial, or budget-exceeding JSON it returns the exact input and an
// error. The caller retains the original source.
func FormatJSON(source string) (string, error) {
	return formatJSONWithLimit(source, maxFormatJSONOutputBytes)
}

func formatJSONWithLimit(source string, maxOutputBytes int) (string, error) {
	if maxOutputBytes <= 0 {
		return source, errFormatJSONOutputLimit
	}
	if _, ok := projectedJSONIndentSize(source, maxOutputBytes); !ok {
		return source, errFormatJSONOutputLimit
	}
	var b bytes.Buffer
	if err := json.Indent(&b, []byte(source), "", "  "); err != nil {
		return source, err
	}
	if b.Len() > maxOutputBytes {
		return source, errFormatJSONOutputLimit
	}
	return b.String(), nil
}

// projectedJSONIndentSize computes the indented output byte length for valid
// JSON in a single O(N) scan with zero allocations, aborting as soon as the
// projected length exceeds limit.
func projectedJSONIndentSize(source string, limit int) (int, bool) {
	projected := 0
	depth := 0
	inString := false
	escaped := false
	openEmpty := false

	for i := 0; i < len(source); i++ {
		c := source[i]
		if inString {
			projected++
			if projected > limit {
				return projected, false
			}
			if escaped {
				escaped = false
				continue
			}
			if c == '\\' {
				escaped = true
			} else if c == '"' {
				inString = false
			}
			continue
		}
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			continue
		}
		if openEmpty && c != '}' && c != ']' {
			projected += 1 + 2*depth
			openEmpty = false
			if projected > limit {
				return projected, false
			}
		}
		switch c {
		case '{', '[':
			projected++
			depth++
			openEmpty = true
		case '}', ']':
			if depth > 0 {
				depth--
			}
			if !openEmpty {
				projected += 1 + 2*depth
			}
			projected++
			openEmpty = false
		case ',':
			projected += 2 + 2*depth
		case ':':
			projected += 2
		case '"':
			projected++
			inString = true
		default:
			projected++
		}
		if projected > limit {
			return projected, false
		}
	}
	return projected, true
}

// ReadingMarkdown returns native Markdown options with Mila typography and no
// per-fence copy button. It shares MarkdownReader's reading scale and is safe
// to call outside a window. Keep the options per reading object; set OnLink and
// LoadImage only to caller-authorized actions. Nil LoadImage does not load media.
func ReadingMarkdown() nativemd.Options {
	typ := theme.TokensFor(nil).Typography
	th := &nativemd.Theme{Font: typ.ReadingFont, CodeFont: typ.MonoFont}
	applyReadingTypography(th, typ.ReadingSize)
	return nativemd.Options{
		Theme: th,
		CodeBlock: func(b *nativemd.CodeBlockView) {
			c := ui.Current()
			col := ui.Column().Style(s.MinWidth(0), s.Gap(theme.SpaceInline))
			probe := paintutil.ObserveHost(col)
			tokens := probe.Tokens().WithPreferences(c)
			col.Children(func() {
				if b.Language != "" {
					ui.Text(b.Language).Unselectable().Style(paintutil.Caption(tokens))
				}
				b.Body()
			})
		},
	}
}

// RawBlock shows source verbatim in a bounded, two-axis native scroll area.
// Retain a separate scroll state per object and presentation. Selection/Ctrl+C
// copies selected raw text, not Markdown. No copy action or I/O is attached.
func RawBlock[S ui.StringValue](source S, scroll *ui.ScrollState, height float32) ui.Element {
	return mountRawBlock(readers.StringGetter(source), dynamicSource(source), scroll, height)
}

func mountRawBlock(source func() string, dynamic bool, scroll *ui.ScrollState, height float32) ui.Element {
	if !(height > 0 && height <= math.MaxFloat32) {
		height = 0
	}
	c := ui.Current()
	well := ui.Box().Style(
		s.Overflow(s.ScrollBoth),
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Padding(12),
	)
	if height > 0 {
		well.Style(s.Height(height))
	}
	if scroll != nil {
		well.TrackScroll(scroll)
		ui.Watch(scrollOverflow(scroll), func(overflow, _ bool) {
			if well.Valid() {
				well.KeepScrollbars(overflow)
			}
		})
	}
	probe := paintutil.ObserveHost(well)
	tokens := probe.Tokens().WithPreferences(c)
	well.Style(s.Dynamic(func() s.Attr {
		return tokens.Get().InsetStyle()
	}))
	well.Children(func() {
		var text ui.Element
		if dynamic {
			text = ui.Text(source)
		} else {
			text = ui.Text(source())
		}
		text.Style(
			s.LineHeight(1.5),
			s.NoWrap(true),
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(
					s.Font(tok.Typography.MonoFont),
					s.FontSize(tok.Typography.Label),
					s.TextColor(tok.Text.Primary),
				)
			}),
		).Selectable()
	})
	return well
}
