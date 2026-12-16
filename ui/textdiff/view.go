package textdiff

import (
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/diffspans"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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

func toDiffSpansDisplay(d Display) diffspans.Display {
	switch d {
	case OriginalOnly:
		return diffspans.OriginalOnly
	case ReplacementOnly:
		return diffspans.ReplacementOnly
	default:
		return diffspans.Combined
	}
}

// ComparisonValue is the positional data accepted by View: either a static
// *Comparison snapshot or a reactive getter returning one.
type ComparisonValue interface {
	*Comparison | func() *Comparison
}

// Options controls plain-text presentation. Zero FontSize uses the active
// theme's body size (or label size when Compact is true); zero LineHeight uses
// 1.7. Display defaults to Combined. Description is caller-localized context;
// the native text keeps its complete visible content as its name.
type Options struct {
	// Description provides optional caller-localized accessible context for the diff view.
	Description prop.Text
	// Display chooses whether Combined, OriginalOnly, or ReplacementOnly text is shown.
	Display Display
	// FontSize overrides the text font size in DIPs when positive; zero uses the theme body or label size.
	FontSize float32
	// Compact uses the theme label font size instead of body size when FontSize is zero.
	Compact bool
	// LineHeight overrides the line-height multiplier when positive; nonpositive values default to 1.7.
	LineHeight float32
}

func resolveFontSize(size float32, compact bool, tok *theme.Tokens) float32 {
	if size > 0 && size <= math.MaxFloat32 {
		return size
	}
	if compact {
		return tok.Typography.Label
	}
	return tok.Typography.Body
}

func resolveLineHeight(lh float32) float32 {
	if lh > 0 && lh <= math.MaxFloat32 {
		return lh
	}
	return 1.7
}

func paragraphAttr(font string, size, lineHeight float32) s.Attr {
	if font != "" {
		return s.Of(s.Font(font), s.FontSize(size), s.LineHeight(lineHeight))
	}
	return s.Of(s.FontSize(size), s.LineHeight(lineHeight))
}

func markerKey(m diffspans.Marker) string {
	return keyutil.HashKey("textdiff-marker-", strconv.Itoa(m.ID), strconv.Itoa(int(m.Role)),
		m.Label, strconv.Itoa(m.StartRune), strconv.Itoa(m.EndRune))
}

type diffLayoutKey struct {
	cmp        *Comparison
	display    Display
	font       string
	fontSize   float32
	lineHeight float32
	locale     string
	zoom       float32
	rtl        bool
}

type diffRenderState struct {
	keys     []string
	index    map[string]int
	spans    []ui.Span
	markers  []diffspans.Marker
	paraAttr s.Attr
	key      diffLayoutKey
}

type diffMarkerPlacer struct {
	c        *ui.Context
	state    *ui.Memo[*diffRenderState]
	elements map[int]ui.Element
}

func (p *diffMarkerPlacer) bind(id int, el ui.Element) {
	if p.elements == nil {
		p.elements = make(map[int]ui.Element)
	}
	p.elements[id] = el
}

func (p *diffMarkerPlacer) unbind(id int, el ui.Element) {
	if cur, ok := p.elements[id]; ok && cur == el {
		delete(p.elements, id)
		if len(p.elements) == 0 {
			p.elements = nil
		}
	}
}

// ContentSize leaves the intrinsic size to the underlying text.
func (p *diffMarkerPlacer) ContentSize() (float32, float32) {
	return 0, 0
}

// Place positions change markers beside the shaped text.
func (p *diffMarkerPlacer) Place(w, _ float32) {
	st := p.state.Peek()
	if len(st.markers) == 0 || w <= 0 {
		return
	}
	draws := diffspans.PlaceMarkers(p.c, st.spans, st.paraAttr, w, st.key.fontSize, st.key.rtl, st.markers)
	for _, d := range draws {
		el, ok := p.elements[d.Marker.ID]
		if !ok || !el.Valid() {
			continue
		}
		if !d.Valid {
			el.Place(0, 0, 0, 0)
			continue
		}
		el.Place(d.Bounds.X, d.Bounds.Y, d.Bounds.W, d.Bounds.H)
	}
}

// View renders native selectable, wrapping text with deletion/insertion roles,
// following theme.TokensOf() reactively across Light, Dark, Pure Black OLED,
// and HighContrast switches without remounting or dropping text selection.
// Pass a reactive getter func() *Comparison to update content in place while
// preserving compatible selection. It performs no comparison, request, editing
// or persistence. Combined copy follows the visible flow including both changed
// versions. Use Original and Replacement for exact-source exports. A nil
// comparison renders empty text.
func View[C ComparisonValue](comparison C, o Options) ui.Element {
	switch v := any(comparison).(type) {
	case *Comparison:
		return mountView(v, nil, o)
	case func() *Comparison:
		return mountView(nil, v, o)
	default:
		return mountView(nil, nil, o)
	}
}

func mountView(staticCmp *Comparison, readCmp func() *Comparison, o Options) ui.Element {
	c := ui.Current()
	tokens := theme.TokensOf()
	lineHeight := resolveLineHeight(o.LineHeight)

	// Plain-text fast path for static source-only or empty comparisons: emits
	// one native ui.Text with zero overlay or span overhead.
	if readCmp == nil {
		var source string
		plain := staticCmp == nil
		if staticCmp != nil {
			switch o.Display {
			case OriginalOnly:
				source = staticCmp.Original()
				plain = true
			case ReplacementOnly:
				source = staticCmp.Replacement()
				plain = true
			default:
				plain = len(staticCmp.segments) == 0
			}
		}
		if plain {
			textEl := ui.Text(source).Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					font := tok.Typography.UIFont
					if font == "" {
						font = c.Theme().Font
					}
					return s.Of(
						paragraphAttr(font, resolveFontSize(o.FontSize, o.Compact, tok), lineHeight),
						s.TextColor(tok.Text.Primary),
					)
				}),
			).Selectable()
			if o.Description != nil {
				textEl.Description(o.Description)
			}
			return textEl
		}
	}

	root := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0))

	stateMemo := ui.NewMemoFunc(func() *diffRenderState {
		tok := tokens.Get()
		cmp := staticCmp
		if readCmp != nil {
			cmp = readCmp()
		}
		size := resolveFontSize(o.FontSize, o.Compact, tok)
		font := tok.Typography.UIFont
		if font == "" {
			font = c.Theme().Font
		}
		var spans []ui.Span
		var markers []diffspans.Marker
		if cmp != nil {
			spans, markers = diffspans.BuildSpans(cmp.coreSegs, toDiffSpansDisplay(o.Display), tok, s.Attr{})
		}
		keys := make([]string, len(markers))
		index := make(map[string]int, len(markers))
		for i, marker := range markers {
			keys[i] = markerKey(marker)
			index[keys[i]] = i
		}
		return &diffRenderState{
			keys: keys, index: index,
			spans:    spans,
			markers:  markers,
			paraAttr: paragraphAttr(font, size, lineHeight),
			key: diffLayoutKey{
				cmp:        cmp,
				display:    o.Display,
				font:       font,
				fontSize:   size,
				lineHeight: lineHeight,
				locale:     c.Locale(),
				zoom:       c.Zoom(),
				rtl:        mount.Direction(c, root) == ui.RightToLeft,
			},
		}
	}, nil)

	placer := &diffMarkerPlacer{c: c, state: stateMemo}

	var overlay ui.Element
	root.Children(func() {
		textEl := ui.Spans(func() []ui.Span {
			return stateMemo.Get().spans
		}).Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(
					stateMemo.Get().paraAttr,
					s.TextColor(tok.Text.Primary),
				)
			}),
		).Selectable()
		if o.Description != nil {
			textEl.Description(o.Description)
		}

		overlay = ui.Box().
			Style(paintutil.CanvasStyle).
			IgnoreInput(true).
			Placer(placer)

		overlay.Children(func() {
			mount.ForStrings(func() []string { return stateMemo.Get().keys }, func(k string) {
				state := stateMemo.Peek()
				m := state.markers[state.index[k]]
				el := ui.Box().IgnoreInput(true).Role(m.Role).Label(m.Label)
				placer.bind(m.ID, el)
				ui.OnCleanup(func() { placer.unbind(m.ID, el) })
			})
		})
	})

	var watchInit bool
	readers.WatchChange(func() any {
		return stateMemo.Get().key
	}, func() {
		if watchInit && overlay.Valid() {
			overlay.Relayout()
		}
		watchInit = true
	})

	return root
}
