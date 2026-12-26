package textdiff

import (
	"math"
	"strconv"
	"unicode/utf8"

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

type diffRenderState struct {
	keys    []string
	index   map[string]int
	spans   []ui.Span
	markers []diffspans.Marker
	runs    []ui.Element
}

// Each marker covers complete spans, including any unpainted padding
// text. Keep a handle to that run so the native paragraph is the only
// source of shaping, line breaks and inherited typography.
func (st *diffRenderState) renderRuns() {
	span, offset := 0, 0
	emit := func(end int) ui.Element {
		first := span
		for span < len(st.spans) && offset < end {
			offset += utf8.RuneCountInString(st.spans[span].Text)
			span++
		}
		return ui.Spans(st.spans[first:span])
	}
	for i, m := range st.markers {
		if offset < m.StartRune {
			emit(m.StartRune)
		}
		st.runs[i] = emit(m.EndRune)
	}
	if span < len(st.spans) {
		ui.Spans(st.spans[span:])
	}
}

type diffMarkerPlacer struct {
	paragraph ui.Element
	state     *ui.Memo[*diffRenderState]
	elements  map[int]ui.Element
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
	box := p.paragraph.LayoutBounds()
	for i, m := range st.markers {
		el := p.elements[m.ID]
		if !el.Valid() {
			continue
		}
		if w > 0 && w <= math.MaxFloat32 {
			if b := st.runs[i].LayoutBounds(); b.W > 0 && b.H > 0 {
				el.Place(b.X-box.X, b.Y-box.Y, b.W, b.H)
				continue
			}
		}
		el.Place(0, 0, 0, 0)
	}
}

// View renders native selectable, wrapping text with deletion/insertion roles,
// following theme.TokensOf() reactively across Light, Dark, Pure Black OLED,
// and HighContrast switches without remounting or dropping text selection.
// Pass a reactive getter func() *Comparison to update content in place while
// preserving compatible selection. An active drag can continue across updates.
// Remount the view when switching documents to start a fresh selection.
// Source-only views return the selectable text itself. Combined changes use
// a container with a selectable child and accessible change markers.
// View performs no comparison, request, editing or persistence. Combined copy
// follows the visible flow including both changed versions. Use Original and
// Replacement for exact-source exports. A nil comparison renders empty text.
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
	textStyle := theme.Style(func(tok *theme.Tokens) s.Attr {
		font := tok.Typography.UIFont
		if font == "" {
			font = c.Theme().Font
		}
		return s.Of(paragraphAttr(font, resolveFontSize(o.FontSize, o.Compact, tok), lineHeight), s.TextColor(tok.Text.Primary))
	})

	if o.Display == OriginalOnly || o.Display == ReplacementOnly || readCmp == nil && (staticCmp == nil || len(staticCmp.coreSegs) == 0) {
		textEl := ui.Text(func() string {
			cmp := staticCmp
			if readCmp != nil {
				cmp = readCmp()
			}
			if cmp == nil {
				return ""
			}
			if o.Display == ReplacementOnly {
				return cmp.Replacement()
			}
			return cmp.Original()
		}).Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			textStyle,
		).Selectable()
		if o.Description != nil {
			textEl.Description(o.Description)
		}
		return textEl
	}

	root := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0))

	stateMemo := ui.NewMemoFunc(func() *diffRenderState {
		tok := tokens.Get()
		cmp := staticCmp
		if readCmp != nil {
			cmp = readCmp()
		}
		var spans []ui.Span
		var markers []diffspans.Marker
		if cmp != nil {
			spans, markers = diffspans.BuildSpans(cmp.coreSegs, diffspans.Combined, tok, s.Attr{})
		}
		keys := make([]string, len(markers))
		index := make(map[string]int, len(markers))
		for i, marker := range markers {
			keys[i] = markerKey(marker)
			index[keys[i]] = i
		}
		return &diffRenderState{
			keys: keys, index: index,
			spans:   spans,
			markers: markers,
			runs:    make([]ui.Element, len(markers)),
		}
	}, nil)

	placer := &diffMarkerPlacer{state: stateMemo}

	var overlay ui.Element
	root.Children(func() {
		textEl := ui.RichText(func() {
			mount.KeyedAny(func() any { return stateMemo.Get() }, func(value any) {
				value.(*diffRenderState).renderRuns()
			})
		}).Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			textStyle,
		).Selectable()
		placer.paragraph = textEl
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

	type layoutKey struct {
		state     *diffRenderState
		locale    string
		zoom      float32
		direction ui.Direction
	}
	var watchInit bool
	readers.WatchChange(func() any {
		return layoutKey{stateMemo.Get(), c.Locale(), c.Zoom(), mount.Direction(c, root)}
	}, func() {
		if watchInit && overlay.Valid() {
			overlay.Relayout()
		}
		watchInit = true
	})

	return root
}
