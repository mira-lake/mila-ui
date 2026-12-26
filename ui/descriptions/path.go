package descriptions

import (
	"sort"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/go-text/typesetting/segmenter"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// PathValueOptions controls the density and font family of a read-only path
// display. Compact matches compact Descriptions typography; Mono switches to
// the active theme's monospace font stack.
type PathValueOptions struct {
	// Compact uses compact label typography matching Compact Descriptions rows.
	Compact bool
	// Mono selects the active theme's monospace font stack.
	Mono bool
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
	display                   string
	isASCII                   bool
	tail                      int
	count                     int
	offsets                   []int
	size, zoom, width         float32
	shownW, shownH            float32
	paint                     func(p *ui.Painter, x, y float32, color s.Color)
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
	return mountPathValue(readers.StringGetter(value), o)
}

func mountPathValue(readValue func() string, o PathValueOptions) ui.Element {
	c := ui.Current()
	tokens := theme.TokensOf()

	box := ui.Box().
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Height(func() s.Length {
				tok := tokens.Get()
				size := tok.Typography.Body
				if o.Compact {
					size = tok.Typography.Label
				}
				return s.Px(size * 1.5)
			}),
			s.Overflow(s.Clip),
		).
		Role(ui.RoleText)
	box.Label(readValue).Tooltip(readValue)

	var state pathDrawState
	var ready bool
	readers.WatchAny(func() any {
		tok := tokens.Get()
		size := tok.Typography.Body
		if o.Compact {
			size = tok.Typography.Label
		}
		font := tok.Typography.UIFont
		if o.Mono {
			font = tok.Typography.MonoFont
		}
		return pathDrawState{
			text:   readValue(),
			font:   font,
			locale: c.Locale(),
			size:   size,
			zoom:   c.Zoom(),
			color:  tok.Text.Primary,
			rtl:    mount.Direction(c, box) == ui.RightToLeft,
		}
	}, func(nextRaw, _ any) {
		state = nextRaw.(pathDrawState)
		if !ready {
			ready = true
			return
		}
		if box.Valid() {
			box.Repaint()
		}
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
			if fit.text != state.text || fit.width < 0 {
				fit.prepareText(state.text)
			}
			shown := fitPathPrepared(fit.display, fit.isASCII, fit.tail, fit.count, fit.offsets, r.W, state.size, measure)
			fit.text = state.text
			fit.font = state.font
			fit.locale = state.locale
			fit.shown = shown
			fit.size = state.size
			fit.zoom = state.zoom
			fit.width = r.W
			fit.shownW, fit.shownH = 0, 0
			fit.paint = nil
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

func (f *pathFit) prepareText(raw string) {
	display, isASCII := sanitizeDisplayPath(raw)
	f.display = display
	f.isASCII = isASCII
	f.tail = max(0, strings.LastIndexAny(display, "/\\"))
	if isASCII {
		f.count = len(display)
		f.offsets = nil
		return
	}
	offsets := graphemeOffsets(display, utf8.RuneCountInString(display))
	// A separator joined to adjacent text belongs to that whole cluster.
	f.tail = sort.Search(len(offsets), func(i int) bool { return offsets[i] > f.tail }) - 1
	f.count = len(offsets) - 1
	f.offsets = offsets
}

func sanitizeDisplayPath(raw string) (display string, isASCII bool) {
	hasNonASCII := false
	needsMap := false
	hasOtherCtrl := false
	for i := 0; i < len(raw); i++ {
		b := raw[i]
		if b >= 0x80 {
			hasNonASCII = true
			break
		}
		switch b {
		case '\t', '\n', '\v', '\f', '\r':
			needsMap = true
		default:
			if b < 0x20 || b == 0x7f {
				hasOtherCtrl = true
			}
		}
	}
	if !hasNonASCII {
		if !needsMap {
			return raw, !hasOtherCtrl
		}
		return replaceControlSpaces(raw), !hasOtherCtrl
	}
	if !needsMap {
		for i := 0; i < len(raw); {
			r, sz := utf8.DecodeRuneInString(raw[i:])
			if r == utf8.RuneError && sz == 1 {
				needsMap = true
				break
			}
			switch r {
			case '\t', '\n', '\v', '\f', '\r', '\u0085', '\u2028', '\u2029':
				needsMap = true
			}
			if needsMap {
				break
			}
			i += sz
		}
	}
	if !needsMap {
		return raw, false
	}
	mapped := strings.Map(func(ch rune) rune {
		switch ch {
		case '\t', '\n', '\v', '\f', '\r', '\u0085', '\u2028', '\u2029':
			return ' '
		}
		return ch
	}, raw)
	return mapped, false
}

func replaceControlSpaces(raw string) string {
	buf := make([]byte, len(raw))
	for i := range len(raw) {
		b := raw[i]
		switch b {
		case '\t', '\n', '\v', '\f', '\r':
			buf[i] = ' '
		default:
			buf[i] = b
		}
	}
	return string(buf)
}

func fitPathPrepared(value string, isASCII bool, tail, count int, offsets []int, width, fontSize float32, measure func(string) float32) string {
	// For long printable ASCII paths, avoid shaping the full kilobyte string
	// when a short prefix already exceeds width by a wide margin.
	definitelyOverflows := false
	if isASCII && len(value) > 128 && width >= 0 {
		probe := max(64, int(width/max(1, fontSize*0.25))+32)
		if probe < len(value) && measure(value[:probe]) > width+fontSize*2 {
			definitelyOverflows = true
		}
	}
	if !definitelyOverflows && measure(value) <= width {
		return value
	}
	if measure("…") > width {
		return ""
	}
	offset := func(i int) int { return i }
	if !isASCII {
		offset = func(i int) int { return offsets[i] }
	}
	suffixCount := gallopSearch(count-tail+1, func(n int) bool {
		return measure("…"+value[offset(count-n):]) > width
	}) - 1
	suffix := value[offset(count-suffixCount):]
	prefixCount := gallopSearch(count-suffixCount+1, func(n int) bool {
		return measure(value[:offset(n)]+"…"+suffix) > width
	}) - 1
	return value[:offset(prefixCount)] + "…" + suffix
}

// gallopSearch returns the smallest index i in [0, n) where overflow(i) is
// true (or n if none), matching sort.Search while probing exponentially from 1
// so narrow fits on very long paths avoid shaping kilobyte intermediate slices.
func gallopSearch(n int, overflow func(int) bool) int {
	if n <= 0 {
		return 0
	}
	if overflow(0) {
		return 0
	}
	lo, hi := 0, 1
	for hi < n && !overflow(hi) {
		lo = hi
		hi <<= 1
	}
	if hi > n {
		hi = n
	}
	return lo + 1 + sort.Search(hi-lo-1, func(i int) bool {
		return overflow(lo + 1 + i)
	})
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
