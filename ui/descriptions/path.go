package descriptions

import (
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/go-text/typesetting/segmenter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// PathValueOptions controls the density and font family of a read-only path
// display. Compact matches compact Descriptions typography; Mono switches to
// the active theme's monospace font stack.
type PathValueOptions struct {
	Compact bool
	Mono    bool
}

type pathFit struct {
	text, font, locale, shown   string
	size, width, shownW, shownH float32
}

// PathValue displays a single-line path with middle ellipsis, preferring the
// final segment and, at very narrow widths, its ending. It accepts either path
// separator without interpreting or accessing a filesystem. Text starts at
// the container's reading edge. The full original value is its accessible
// name and tooltip. This display is not selectable;
// compose an existing CopyButton with the original value for explicit copying.
// Key each instance before construction and retain no returned element.
func PathValue(c *ui.Context, value string, o PathValueOptions) ui.Element {
	tok := theme.TokensOf(c)
	size := tok.Typography.Body
	if o.Compact {
		size = tok.Typography.Label
	}
	box := ui.Box(c).FillWidth().MinWidth(0).Height(size * 1.5).Clip().Role(ui.RoleText).Label(value).Tooltip(value)
	fit := ui.Local(box, "path-fit", func() pathFit { return pathFit{width: -1} })
	font, color := tok.Typography.UIFont, tok.Text.Primary
	if o.Mono {
		font = tok.Typography.MonoFont
	}
	locale, rtl := c.Locale(), c.Direction() == ui.RightToLeft
	return box.Draw(func(p *ui.Painter, r ui.Rect) {
		span := ui.Span{Font: font, Size: size, Color: color}
		measure := func(text string) float32 {
			span.Text = text
			w, _ := p.MeasureText(0, span)
			return w
		}
		if fit.text != value || fit.font != font || fit.locale != locale || fit.size != size || fit.width != r.W {
			display := strings.Map(func(r rune) rune {
				switch r {
				case '\t', '\n', '\v', '\f', '\r', '\u0085', '\u2028', '\u2029':
					return ' '
				}
				return r
			}, value)
			*fit = pathFit{text: value, font: font, locale: locale, size: size, width: r.W, shown: fitPath(display, r.W, measure)}
			span.Text = fit.shown
			fit.shownW, fit.shownH = p.MeasureText(0, span)
		}
		span.Text = fit.shown
		width, height := fit.shownW, fit.shownH
		x := r.X
		if rtl {
			x += r.W - width
		}
		p.RichText(x, r.Y+(r.H-height)/2, 0, span)
	})
}

func fitPath(value string, width float32, measure func(string) float32) string {
	if measure(value) <= width {
		return value
	}
	if measure("…") > width {
		return ""
	}
	// Reserve the final segment first. If it alone is too wide, keep as much
	// of its ending as fits. ASCII display text can use byte offsets directly.
	tail := max(0, strings.LastIndexAny(value, "/\\"))
	count := len(value)
	offset := func(i int) int { return i }
	if n := utf8.RuneCountInString(value); n != len(value) {
		offsets := graphemeOffsets(value, n)
		// A separator joined to adjacent text belongs to that whole cluster.
		tail = sort.Search(len(offsets), func(i int) bool { return offsets[i] > tail }) - 1
		count = len(offsets) - 1
		offset = func(i int) int { return offsets[i] }
	}
	suffixCount := sort.Search(count-tail+1, func(n int) bool {
		return measure("…"+value[offset(count-n):]) > width
	}) - 1
	suffix := value[offset(count-suffixCount):]
	prefixCount := sort.Search(count-suffixCount+1, func(n int) bool {
		return measure(value[:offset(n)]+"…"+suffix) > width
	}) - 1
	return value[:offset(prefixCount)] + "…" + suffix
}

func graphemeOffsets(value string, runeCount int) []int {
	var seg segmenter.Segmenter
	// The display mapping replaces invalid UTF-8 before fitting.
	_ = seg.InitWithString(value)
	it := seg.GraphemeIterator()
	offsets := make([]int, 0, runeCount+1)
	for it.Next() {
		offsets = append(offsets, it.Grapheme().OffsetInBytes)
	}
	return append(offsets, len(value))
}
