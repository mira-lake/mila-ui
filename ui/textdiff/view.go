package textdiff

import (
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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

// Options controls plain-text presentation. Zero FontSize and LineHeight use
// the active theme's body size (14 DIP by default) and 1.7. Display defaults
// to Combined. Description is caller-localized context; the native text keeps
// its complete visible content as its name.
//
// Optional DisplayReader, ComparisonReader, FontSizeReader, and
// LineHeightReader update a mounted View in place without remounting or losing
// native text selection across compatible updates.
type Options struct {
	Description          string
	Display              Display
	DisplayReader        ui.Reader[Display]
	ComparisonReader     ui.Reader[*Comparison]
	FontSize, LineHeight float32
	FontSizeReader       ui.Reader[float32]
	LineHeightReader     ui.Reader[float32]
}

func isNilReader[T any](r ui.Reader[T]) bool {
	if r == nil {
		return true
	}
	switch x := any(r).(type) {
	case *ui.Signal[T]:
		return x == nil
	case *ui.Memo[T]:
		return x == nil
	}
	v := reflect.ValueOf(r)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
}

func resolveFontSize(size float32, tok *theme.Tokens) float32 {
	if size > 0 && size <= math.MaxFloat32 {
		return size
	}
	return tok.Typography.Body
}

func resolveLineHeight(lh float32) float32 {
	if lh > 0 && lh <= math.MaxFloat32 {
		return lh
	}
	return 1.7
}

func diffColors(tok *theme.Tokens) (addedText, addedSurface, deletedText, deletedSurface s.Color) {
	diff := tok.Diff
	addedText, addedSurface = diff.AddedText, diff.AddedSurface
	deletedText, deletedSurface = diff.DeletedText, diff.DeletedSurface
	if tok.Traits.FlatRestingSurfaces {
		// On pure black OLED surfaces, lift inline diff washes so characters
		// and color emoji stand out cleanly while preserving >= 4.5:1 text contrast.
		addedSurface = tok.Surface.Canvas.Mix(tok.Status.Success.Mark, 0.28)
		deletedSurface = tok.Surface.Canvas.Mix(tok.Status.Danger.Mark, 0.30)
		addedText = paintutil.FitInk(addedText, addedSurface, theme.ContrastNormalText, tok.Text.Primary)
		deletedText = paintutil.FitInk(deletedText, deletedSurface, theme.ContrastNormalText, tok.Text.Primary)
	}
	return addedText, addedSurface, deletedText, deletedSurface
}

func paragraphAttr(font string, size, lineHeight float32) s.Attr {
	if font != "" {
		return s.Of(s.Font(font), s.FontSize(size), s.LineHeight(lineHeight))
	}
	return s.Of(s.FontSize(size), s.LineHeight(lineHeight))
}

type diffMarkerSpec struct {
	id        int
	role      ui.AccessRole
	label     string
	startRune int
	endRune   int
}

// String returns the compact key shown in the automation tree.
func (m diffMarkerSpec) String() string {
	return keyutil.HashKey("textdiff-marker-", strconv.Itoa(m.id), strconv.Itoa(int(m.role)),
		m.label, strconv.Itoa(m.startRune), strconv.Itoa(m.endRune))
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
	spans    []ui.Span
	markers  []diffMarkerSpec
	paraAttr s.Attr
	key      diffLayoutKey
}

type markerBounds struct {
	valid          bool
	x0, y0, x1, y1 float32
}

func (b *markerBounds) include(x0, y0, x1, y1 float32) {
	if !b.valid {
		b.valid = true
		b.x0, b.y0, b.x1, b.y1 = x0, y0, x1, y1
		return
	}
	b.x0 = min(b.x0, x0)
	b.y0 = min(b.y0, y0)
	b.x1 = max(b.x1, x1)
	b.y1 = max(b.y1, y1)
}

func clusterEdge(left, right float32, runes int, rtl bool, at int) float32 {
	if rtl {
		at = runes - at
	}
	switch at {
	case 0:
		return left
	case runes:
		return right
	}
	return left + (right-left)*(float32(at)/float32(runes))
}

func accumulateClusterBounds(
	active []diffMarkerSpec,
	bounds []markerBounds,
	y0, y1 float32,
	cStart, cRunes int,
	cLeft, cRight float32,
	cRTL bool,
	cursor *int,
) {
	cEnd := cStart + cRunes
	mi := *cursor
	if mi > 0 && (mi >= len(active) || active[mi].startRune > cStart) && active[mi-1].endRune > cStart {
		lo, hi := 0, mi
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			if active[mid].endRune <= cStart {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		mi = lo
	} else {
		for mi < len(active) && active[mi].endRune <= cStart {
			mi++
		}
	}
	*cursor = mi
	for k := mi; k < len(active) && active[k].startRune < cEnd; k++ {
		a := max(active[k].startRune, cStart)
		z := min(active[k].endRune, cEnd)
		if a >= z {
			continue
		}
		x0 := clusterEdge(cLeft, cRight, cRunes, cRTL, a-cStart)
		x1 := clusterEdge(cLeft, cRight, cRunes, cRTL, z-cStart)
		lo, hi := min(x0, x1), max(x0, x1)
		if hi > lo {
			bounds[k].include(lo, y0, hi, y1)
		}
	}
}

func buildDiffSpans(cmp *Comparison, display Display, tok *theme.Tokens) ([]ui.Span, []diffMarkerSpec) {
	if cmp == nil {
		return nil, nil
	}
	switch display {
	case OriginalOnly:
		if orig := cmp.Original(); orig != "" {
			return []ui.Span{{Text: orig}}, nil
		}
		return nil, nil
	case ReplacementOnly:
		if repl := cmp.Replacement(); repl != "" {
			return []ui.Span{{Text: repl}}, nil
		}
		return nil, nil
	}
	if len(cmp.segments) == 0 {
		return nil, nil
	}

	addedText, addedSurface, deletedText, deletedSurface := diffColors(tok)
	delWSAttr := s.Of(s.Padding(0, 2), s.Radius(tok.Radius.Micro), s.TextColor(deletedText), s.Background(deletedSurface))
	insWSAttr := s.Of(s.Padding(0, 2), s.Radius(tok.Radius.Micro), s.TextColor(addedText), s.Background(addedSurface), s.Underline(true))
	delTextAttr := s.Of(s.Padding(0, 2), s.Radius(tok.Radius.Micro), s.TextColor(deletedText), s.Background(deletedSurface), s.Strikethrough(true))
	insTextAttr := s.Of(s.Padding(0, 2), s.Radius(tok.Radius.Micro), s.TextColor(addedText), s.Background(addedSurface), s.Underline(true))

	spans := make([]ui.Span, 0, len(cmp.segments))
	var markers []diffMarkerSpec
	runePos := 0

	for i, seg := range cmp.segments {
		if seg.Kind == Unchanged {
			spans = append(spans, ui.Span{Text: seg.Text})
			runePos += utf8.RuneCountInString(seg.Text)
			continue
		}
		role := ui.RoleDeletion
		if seg.Kind == Inserted {
			role = ui.RoleInsertion
		}
		trimmedLeft := strings.TrimLeft(seg.Text, " \t\r\n")
		if trimmedLeft == "" {
			ws := cmp.whitespaceDisplay(i)
			attr := delWSAttr
			if seg.Kind == Inserted {
				attr = insWSAttr
			}
			spans = append(spans, ui.Span{Text: ws, Style: attr})
			n := utf8.RuneCountInString(ws)
			markers = append(markers, diffMarkerSpec{
				id:        i,
				role:      role,
				label:     ws,
				startRune: runePos,
				endRune:   runePos + n,
			})
			runePos += n
			continue
		}
		// Inline span padding adds visual separation without adding copy
		// characters or changing the comparison's exact-source ranges.
		lead := seg.Text[:len(seg.Text)-len(trimmedLeft)]
		body := strings.TrimRight(trimmedLeft, " \t\r\n")
		trail := trimmedLeft[len(body):]
		startRune := runePos
		if lead != "" {
			spans = append(spans, ui.Span{Text: lead})
			runePos += utf8.RuneCountInString(lead)
		}
		attr := delTextAttr
		if seg.Kind == Inserted {
			attr = insTextAttr
		}
		spans = append(spans, ui.Span{Text: body, Style: attr})
		runePos += utf8.RuneCountInString(body)
		if trail != "" {
			spans = append(spans, ui.Span{Text: trail})
			runePos += utf8.RuneCountInString(trail)
		}
		markers = append(markers, diffMarkerSpec{
			id:        i,
			role:      role,
			label:     seg.Text,
			startRune: startRune,
			endRune:   runePos,
		})
	}
	return spans, markers
}

type diffMarkerPlacer struct {
	c        *ui.Context
	state    *ui.Memo[diffRenderState]
	elements map[int]ui.Element
	bounds   []markerBounds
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

func shapeForDirection[T any](
	rtl bool,
	shapeRTL func([]ui.Span, s.Attr, ui.TextShape) T,
	shapeLTR func([]ui.Span, s.Attr, float32) T,
	spans []ui.Span,
	attr s.Attr,
	width float32,
) T {
	if rtl {
		return shapeRTL(spans, attr, ui.TextShape{Width: width, RTL: true})
	}
	return shapeLTR(spans, attr, width)
}

// Place positions change markers beside the shaped text.
func (p *diffMarkerPlacer) Place(w, _ float32) {
	st := p.state.Peek()
	n := len(st.markers)
	if n == 0 || w <= 0 {
		return
	}
	width := max(w, 0.01)
	layout := shapeForDirection(st.key.rtl, ui.ShapeRichTextWith, p.c.ShapeRichText, st.spans, st.paraAttr, width)
	if cap(p.bounds) < n {
		p.bounds = make([]markerBounds, n)
	} else {
		p.bounds = p.bounds[:n]
		clear(p.bounds)
	}

	newlineW := st.key.fontSize / 3
	firstMarker := 0
	for li := range layout.Lines {
		line := &layout.Lines[li]
		for firstMarker < n && st.markers[firstMarker].endRune <= line.Start {
			firstMarker++
		}
		if firstMarker >= n {
			break
		}
		lastMarker := firstMarker
		for lastMarker < n && st.markers[lastMarker].startRune <= line.End {
			lastMarker++
		}
		if lastMarker == firstMarker {
			continue
		}
		active := st.markers[firstMarker:lastMarker]
		activeBounds := p.bounds[firstMarker:lastMarker]
		mi := 0
		for gIdx := 0; gIdx < len(line.Glyphs); {
			g := line.Glyphs[gIdx]
			cStart, cRunes, cRTL := g.Cluster, g.Runes, g.RTL
			cLeft, cRight := g.X, g.X+g.Advance
			gIdx++
			for ; gIdx < len(line.Glyphs); gIdx++ {
				ng := line.Glyphs[gIdx]
				if ng.Cluster != cStart || ng.Runes != cRunes {
					break
				}
				cLeft = min(cLeft, ng.X)
				cRight = max(cRight, ng.X+ng.Advance)
			}
			if cRunes <= 0 {
				continue
			}
			accumulateClusterBounds(active, activeBounds, line.Y, line.Y+line.Height, cStart, cRunes, cLeft, cRight, cRTL, &mi)
		}
		if li < len(layout.Lines)-1 && layout.Lines[li+1].Start > line.End && newlineW > 0 {
			nx := line.X + line.Width
			if line.RTL {
				nx = line.X - newlineW
			}
			for k := len(active) - 1; k >= 0 && active[k].endRune > line.End; k-- {
				if active[k].startRune <= line.End {
					activeBounds[k].include(nx, line.Y, nx+newlineW, line.Y+line.Height)
				}
			}
		}
	}

	for i, m := range st.markers {
		el, ok := p.elements[m.id]
		if !ok || !el.Valid() {
			continue
		}
		b := p.bounds[i]
		if !b.valid {
			el.Place(0, 0, 0, 0)
			continue
		}
		el.Place(b.x0, b.y0, max(b.x1-b.x0, 0), max(b.y1-b.y0, 0))
	}
}

// View renders native selectable, wrapping text with deletion/insertion roles,
// following theme.TokensOf() reactively across Light, Dark, Pure Black OLED,
// and HighContrast switches without remounting or dropping text selection.
// It performs no comparison, request, editing or persistence. Combined copy
// follows the visible flow including both changed versions. Use Original and
// Replacement for exact-source exports. A nil comparison renders empty text.
func View(comparison *Comparison, o Options) ui.Element {
	c := ui.Current()
	tokens := theme.TokensOf()

	hasDisplayReader := !isNilReader(o.DisplayReader)
	hasComparisonReader := !isNilReader(o.ComparisonReader)
	hasFontSizeReader := !isNilReader(o.FontSizeReader)
	hasLineHeightReader := !isNilReader(o.LineHeightReader)

	readFontSize := func(tok *theme.Tokens) float32 {
		if hasFontSizeReader {
			return resolveFontSize(o.FontSizeReader.Get(), tok)
		}
		return resolveFontSize(o.FontSize, tok)
	}
	readLineHeight := func() float32 {
		if hasLineHeightReader {
			return resolveLineHeight(o.LineHeightReader.Get())
		}
		return resolveLineHeight(o.LineHeight)
	}

	// Plain-text fast path for static source-only or empty comparisons: emits
	// one native ui.Text with zero overlay or span overhead.
	if !hasDisplayReader && !hasComparisonReader {
		var source string
		plain := comparison == nil
		if comparison != nil {
			switch o.Display {
			case OriginalOnly:
				source = comparison.Original()
				plain = true
			case ReplacementOnly:
				source = comparison.Replacement()
				plain = true
			default:
				plain = len(comparison.segments) == 0
			}
		}
		if plain {
			textEl := ui.Text(source).Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					font := tok.Typography.UIFont
					if font == "" {
						font = c.Theme().Font
					}
					return s.Of(
						paragraphAttr(font, readFontSize(tok), readLineHeight()),
						s.TextColor(tok.Text.Primary),
					)
				}),
			).Selectable()
			if o.Description != "" {
				textEl.Description(o.Description)
			}
			return textEl
		}
	}

	root := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0))

	stateMemo := ui.NewMemoFunc(func() diffRenderState {
		tok := tokens.Get()
		cmp := comparison
		if hasComparisonReader {
			cmp = o.ComparisonReader.Get()
		}
		disp := o.Display
		if hasDisplayReader {
			disp = o.DisplayReader.Get()
		}
		size := readFontSize(tok)
		lh := readLineHeight()
		font := tok.Typography.UIFont
		if font == "" {
			font = c.Theme().Font
		}
		dir := c.Direction()
		if root.Valid() {
			root.Children(func() {
				dir = ui.Untrack(c.Direction)
			})
		}
		spans, markers := buildDiffSpans(cmp, disp, tok)
		return diffRenderState{
			spans:    spans,
			markers:  markers,
			paraAttr: paragraphAttr(font, size, lh),
			key: diffLayoutKey{
				cmp:        cmp,
				display:    disp,
				font:       font,
				fontSize:   size,
				lineHeight: lh,
				locale:     c.Locale(),
				zoom:       c.Zoom(),
				rtl:        dir == ui.RightToLeft,
			},
		}
	}, nil)

	markerSpecsMemo := ui.NewMemoFunc(func() []diffMarkerSpec {
		return stateMemo.Get().markers
	}, slices.Equal)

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
		if o.Description != "" {
			textEl.Description(o.Description)
		}

		overlay = ui.Box().
			Style(s.Position(s.Absolute), s.Insets(0)).
			IgnoreInput(true).
			Placer(placer)

		overlay.Children(func() {
			ui.For(markerSpecsMemo, func(m diffMarkerSpec) diffMarkerSpec { return m }, func(m diffMarkerSpec) {
				el := ui.Box().IgnoreInput(true).Role(m.role).Label(m.label)
				placer.bind(m.id, el)
				ui.OnCleanup(func() { placer.unbind(m.id, el) })
			})
		})
	})

	var watchInit bool
	ui.Watch(func() diffLayoutKey {
		return stateMemo.Get().key
	}, func(_, _ diffLayoutKey) {
		if watchInit && overlay.Valid() {
			overlay.Relayout()
		}
		watchInit = true
	})

	return root
}
