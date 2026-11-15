package descriptions

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// PathValueOptions controls the density of a read-only path display.
// Compact matches compact Descriptions typography.
type PathValueOptions struct {
	Compact bool
}

type pathFit struct {
	text, font, shown string
	size, width       float32
}

// PathValue displays a single-line path with middle ellipsis, preferring the
// final segment and, at very narrow widths, its ending. It accepts either path
// separator without interpreting or accessing a filesystem. The full original
// value is its accessible name and tooltip. This display is not selectable;
// compose an existing CopyButton with the original value for explicit copying.
// Key each instance before construction and retain no returned element.
func PathValue(c *ui.Context, value string, o PathValueOptions) ui.Element {
	size := theme.FontBody
	if o.Compact {
		size = 13
	}
	box := ui.Box(c).FillWidth().MinWidth(0).Height(size * 1.5).Clip().Role(ui.RoleText).Label(value).Tooltip(value)
	fit := ui.Local(box, "path-fit", func() pathFit { return pathFit{width: -1} })
	font, color := c.Theme().Font, c.Theme().Text
	return box.Draw(func(p *ui.Painter, r ui.Rect) {
		span := ui.Span{Font: font, Size: size, Color: color}
		measure := func(text string) float32 {
			span.Text = text
			w, _ := p.MeasureText(0, span)
			return w
		}
		if fit.text != value || fit.font != font || fit.size != size || fit.width != r.W {
			display := strings.Map(func(r rune) rune {
				switch r {
				case '\t', '\n', '\v', '\f', '\r', '\u0085', '\u2028', '\u2029':
					return ' '
				}
				return r
			}, value)
			*fit = pathFit{text: value, font: font, size: size, width: r.W, shown: fitPath(display, r.W, measure)}
		}
		span.Text = fit.shown
		_, height := p.MeasureText(0, span)
		p.RichText(r.X, r.Y+(r.H-height)/2, 0, span)
	})
}

func fitPath(value string, width float32, measure func(string) float32) string {
	if measure(value) <= width {
		return value
	}
	if measure("…") > width {
		return ""
	}
	runes := []rune(value)
	// Reserve the final segment first. If it alone is too wide, keep as much
	// of its ending as fits. Work in runes so multilingual names stay valid UTF-8.
	tailStart := strings.LastIndexAny(value, "/\\")
	if tailStart < 0 {
		tailStart = 0
	}
	tail := []rune(value[tailStart:])
	if len(tail) == 0 {
		tail = runes
	}
	end := len(tail)
	lo, hi := 0, end
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if measure("…"+string(tail[end-mid:])) <= width {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	suffix := string(tail[end-lo:])
	lo, hi = 0, len(runes)-lo
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if measure(string(runes[:mid])+"…"+suffix) <= width {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return string(runes[:lo]) + "…" + suffix
}
