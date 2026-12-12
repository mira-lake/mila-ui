package descriptions

import (
	"reflect"
	"sort"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/go-text/typesetting/segmenter"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// PathValueOptions controls the density and font family of a read-only path
// display. Compact matches compact Descriptions typography; Mono switches to
// the active theme's monospace font stack. Optional CompactReader and
// MonoReader update those flags reactively in place without remounting.
type PathValueOptions struct {
	Compact       bool
	Mono          bool
	CompactReader ui.Reader[bool]
	MonoReader    ui.Reader[bool]
}

type pathDrawState struct {
	text   string
	font   string
	locale string
	size   float32
	zoom   float32
	color  s.Color
	rtl    bool
}

type pathFit struct {
	text, font, locale, shown string
	size, zoom, width         float32
	shownW, shownH            float32
	paint                     func(p *ui.Painter, x, y float32, color s.Color)
}

func bindPathStringValue[V ui.StringValue](v V) (read func() string, static string, reactive bool) {
	switch x := any(v).(type) {
	case string:
		return func() string { return x }, x, false
	case func() string:
		if x == nil {
			return func() string { return "" }, "", false
		}
		return x, "", true
	case ui.Reader[string]:
		if readers.IsNil(x) {
			return func() string { return "" }, "", false
		}
		return x.Get, "", true
	default:
		str := reflect.ValueOf(v).String()
		return func() string { return str }, str, false
	}
}

func pathTextAttr(font string, size float32) s.Attr {
	if font != "" {
		return s.Of(s.Font(font), s.FontSize(size))
	}
	return s.FontSize(size)
}

// PathValue displays a single-line path with middle ellipsis, preferring the
// final segment and, at very narrow widths, its ending. It accepts either path
// separator without interpreting or accessing a filesystem. Text starts at
// the container's reading edge and follows theme.TokensOf(), locale, and
// layout direction reactively. The full original value is its accessible name
// and tooltip. This display is not selectable; compose a copy control with the
// original value for explicit copying.
func PathValue[V ui.StringValue](value V, o PathValueOptions) ui.Element {
	c := ui.Current()
	tokens := theme.TokensOf()
	readValue, staticValue, reactiveValue := bindPathStringValue(value)
	hasCompactReader := !readers.IsNil(o.CompactReader)
	hasMonoReader := !readers.IsNil(o.MonoReader)

	isCompact := func() bool {
		if hasCompactReader {
			return o.CompactReader.Get()
		}
		return o.Compact
	}
	isMono := func() bool {
		if hasMonoReader {
			return o.MonoReader.Get()
		}
		return o.Mono
	}

	box := ui.Box().
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Height(func() s.Length {
				tok := tokens.Get()
				size := tok.Typography.Body
				if isCompact() {
					size = tok.Typography.Label
				}
				return s.Px(size * 1.5)
			}),
			s.Overflow(s.Clip),
		).
		Role(ui.RoleText)
	if reactiveValue {
		box.Label(readValue).Tooltip(readValue)
	} else {
		box.Label(staticValue).Tooltip(staticValue)
	}

	var state pathDrawState
	var watchInit bool
	readers.WatchSnapshot(func() pathDrawState {
		tok := tokens.Get()
		size := tok.Typography.Body
		if isCompact() {
			size = tok.Typography.Label
		}
		font := tok.Typography.UIFont
		if isMono() {
			font = tok.Typography.MonoFont
		}
		dir := c.Direction()
		if box.Valid() {
			box.Children(func() {
				dir = ui.Untrack(c.Direction)
			})
		}
		return pathDrawState{
			text:   readValue(),
			font:   font,
			locale: c.Locale(),
			size:   size,
			zoom:   c.Zoom(),
			color:  tok.Text.Primary,
			rtl:    dir == ui.RightToLeft,
		}
	}, func(next, _ pathDrawState) {
		state = next
		if watchInit && box.Valid() {
			box.Repaint()
		}
		watchInit = true
	})

	fit := pathFit{width: -1}
	ui.OnCleanup(func() {
		fit = pathFit{width: -1}
	})

	return box.Draw(func(p *ui.Painter, r ui.Rect) {
		if fit.text != state.text || fit.font != state.font || fit.locale != state.locale ||
			fit.size != state.size || fit.zoom != state.zoom || fit.width != r.W {
			textAttr := pathTextAttr(state.font, state.size)
			measure := func(text string) float32 {
				if text == "" {
					return 0
				}
				return p.ShapeText(text, textAttr, 0).Width
			}
			display := strings.Map(func(ch rune) rune {
				switch ch {
				case '\t', '\n', '\v', '\f', '\r', '\u0085', '\u2028', '\u2029':
					return ' '
				}
				return ch
			}, state.text)
			shown := fitPath(display, r.W, measure)
			fit = pathFit{
				text:   state.text,
				font:   state.font,
				locale: state.locale,
				shown:  shown,
				size:   state.size,
				zoom:   state.zoom,
				width:  r.W,
			}
			if shown != "" {
				layout := p.ShapeText(shown, textAttr, 0)
				fit.shownW, fit.shownH = layout.Width, layout.Height
				fit.paint = func(p *ui.Painter, x, y float32, col s.Color) {
					p.Text(layout, x, y, col)
				}
			}
		}
		if fit.paint == nil {
			return
		}
		x := r.X
		if state.rtl {
			x += r.W - fit.shownW
		}
		fit.paint(p, x, r.Y+(r.H-fit.shownH)/2, state.color)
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
