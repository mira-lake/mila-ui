package inlineedit

import (
	"unicode/utf8"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/textdiffcore"
	"github.com/mira-lake/mila-ui/internal/uishared/diffspans"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/textdiff"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type prosePassage struct {
	before, selected, after string
	cmp                     *textdiff.Comparison
	dim                     bool
}

type rangeCache struct {
	valid      bool
	part       *prosePassage
	diff       *inlineDiff
	font       string
	fontSize   float32
	lineHeight float32
	rtl        bool
	w          float32
	startX     float32
	hasStartX  bool
	hasMarkers bool
	draws      []diffspans.MarkerDraw
}

// Runs are part of one native paragraph. Mirror the selected run into an
// inert layout box so clipping and layer placement follow that range.
type rangeLayout struct {
	c                  *ui.Context
	v                  *documentView
	layer, run, anchor ui.Element
	markers            []ui.Element
	part               *ui.Memo[*prosePassage]
	diff               *ui.Memo[*inlineDiff]
	cache              rangeCache
}

// ContentSize leaves the intrinsic size to the underlying text.
func (*rangeLayout) ContentSize() (float32, float32) { return 0, 0 }

func (p *rangeLayout) syncCache(w float32) {
	if p.c == nil || p.v == nil || p.part == nil || w <= 0 {
		p.cache = rangeCache{}
		return
	}
	a := p.part.Peek()
	d := p.diff.Peek()
	tok := p.v.tokens.Peek()
	font := tok.Typography.ReadingFont
	fontSize, lineHeight := resolveReadingTypography(p.v.FontSize, p.v.LineHeight, tok)
	rtl := p.c.Direction() == ui.RightToLeft
	if d != nil {
		rtl = d.rtl
	}
	needAnchor := !p.v.Embedded && a != nil && a.selected != ""
	needMarkers := d != nil && len(d.markers) > 0
	if !needAnchor && !needMarkers {
		p.cache = rangeCache{}
		return
	}
	if p.cache.valid && p.cache.part == a && p.cache.diff == d &&
		p.cache.font == font && p.cache.fontSize == fontSize && p.cache.lineHeight == lineHeight &&
		p.cache.rtl == rtl && p.cache.w == w {
		return
	}
	next := rangeCache{
		valid:      true,
		part:       a,
		diff:       d,
		font:       font,
		fontSize:   fontSize,
		lineHeight: lineHeight,
		rtl:        rtl,
		w:          w,
	}
	if needAnchor {
		var spans []ui.Span
		var base st.Attr
		if d != nil && len(d.spans) > 0 {
			spans, base = d.spans, d.style
		} else {
			base = readingStyleAttr(p.v.FontSize, p.v.LineHeight, tok)
			spans = []ui.Span{{Text: a.before}, {Text: a.selected}, {Text: a.after}}
		}
		shapeW := max(w, 0.01)
		var lay *ui.TextLayout
		if !rtl {
			lay = p.c.ShapeRichText(spans, base, shapeW)
		} else {
			lay = ui.ShapeRichTextWith(spans, base, ui.TextShape{Width: shapeW, RTL: true})
		}
		if lay != nil && len(lay.Lines) > 0 {
			startX, _, _ := lay.Caret(utf8.RuneCountInString(a.before))
			next.startX = startX
			next.hasStartX = true
		}
	}
	if needMarkers {
		next.draws = diffspans.PlaceMarkers(p.c, d.spans, d.style, w, d.fontSize, d.rtl, d.markers)
		next.hasMarkers = true
	}
	p.cache = next
}

// Place positions the inline change markers and keeps the floating bar anchor
// pinned horizontally to the start of the selection's first line.
func (p *rangeLayout) Place(w, h float32) {
	if !p.layer.Valid() || !p.anchor.Valid() {
		return
	}
	p.syncCache(w)
	b := p.layer.LayoutBounds()
	var r ui.Rect
	if p.run.Valid() {
		r = p.run.LayoutBounds()
	}
	x, y := r.X-b.X, r.Y-b.Y
	anchorW, anchorH := max(1, r.W), max(1, r.H)
	if r.H <= 0 {
		x, y = 0, 0
		anchorW, anchorH = max(1, w), max(1, h)
	} else if p.cache.hasStartX {
		if p.cache.rtl {
			clamped := max(float32(1), min(p.cache.startX, w))
			anchorX := min(x, clamped-1)
			x = anchorX
			anchorW = max(float32(1), clamped-anchorX)
		} else {
			clamped := max(float32(0), min(p.cache.startX, max(float32(0), w-1)))
			anchorW = max(float32(1), (x+r.W)-clamped)
			x = clamped
		}
	}
	p.anchor.Place(x, y, anchorW, anchorH)
	if p.cache.hasMarkers {
		for i, marker := range p.markers {
			if !marker.Valid() {
				continue
			}
			if i < len(p.cache.draws) && p.cache.draws[i].Valid {
				mr := p.cache.draws[i].Bounds
				marker.Place(mr.X, mr.Y, mr.W, mr.H)
			} else {
				marker.Place(0, 0, 0, 0)
			}
		}
	}
}

type inlineDiff struct {
	spans    []ui.Span
	markers  []diffspans.Marker
	style    st.Attr
	fontSize float32
	rtl      bool
}

func (v *documentView) prose(reading st.Attr) *rangeLayout {
	s := v.state
	c := ui.Current()
	p := &rangeLayout{c: c, v: v}
	ui.OnCleanup(func() {
		p.markers = nil
		p.cache = rangeCache{}
		p.layer = ui.Element{}
		p.run = ui.Element{}
		p.anchor = ui.Element{}
	})
	v.scope = ui.Column().Style(full).Selectable()
	v.scope.Children(func() {
		tokens := v.tokens
		part := ui.NewMemoFunc(func() *prosePassage {
			if s.Phase() == Idle || s.source != v.text() {
				return &prosePassage{before: v.text()}
			}
			a := prosePassage{before: s.before, selected: s.selected, after: s.after}
			if s.phase != Prompt && s.proposal != nil {
				a.dim = s.phase == Generating
				if s.proposal.Original() != s.proposal.Replacement() {
					a.cmp = s.proposal
				}
			}
			return &a
		}, func(a, b *prosePassage) bool { return *a == *b })
		p.part = part

		var builder diffBuilder
		p.diff = ui.NewMemo(func() *inlineDiff {
			a := part.Get()
			if a.cmp == nil {
				builder = diffBuilder{}
				return nil
			}
			t := tokens.Get()
			d := builder.build(a.cmp, t, a.before, a.after, a.dim)
			d.fontSize, _ = resolveReadingTypography(v.FontSize, v.LineHeight, t)
			d.style = readingStyleAttr(v.FontSize, v.LineHeight, t)
			d.rtl = c.Direction() == ui.RightToLeft
			return d
		})
		v.body = ui.RichText(func() {
			ui.Text(func() string { return part.Get().before })
			p.run = ui.Spans(func() []ui.Span {
				a := part.Get()
				if a.selected == "" {
					return nil
				}
				if d := p.diff.Get(); d != nil {
					return d.spans[1 : len(d.spans)-1]
				}
				t := tokens.Get()
				ink, surface := t.Text.Primary, t.Selection.TextSurface
				if a.dim {
					ink, surface = theme.MutedDiffColor(ink), theme.MutedDiffColor(surface)
				}
				return []ui.Span{{Text: a.selected, Style: st.Of(st.TextColor(ink), st.Background(surface))}}
			})
			ui.Text(func() string { return part.Get().after })
		}).Style(full, reading)
		mount.BindDescription(v.body, v.Description)

		p.layer = ui.Box().Style(st.Position(st.Absolute), st.Insets(0)).PassThrough(true).Placer(p)
		p.layer.Children(func() {
			p.anchor = ui.Box().AccessHidden(true).PassThrough(true)
			ui.DynamicOn(func() *textdiff.Comparison { return part.Get().cmp }, func(cmp *textdiff.Comparison) {
				p.markers = nil
				if cmp == nil {
					return
				}
				if d := p.diff.Peek(); d != nil {
					for _, m := range d.markers {
						p.markers = append(p.markers, ui.Box().IgnoreInput(true).Role(m.Role).Label(m.Label))
					}
				}
			})
		})
		ui.Effect(func() {
			tokens.Get()
			p.diff.Get()
			part.Get()
			if p.layer.Valid() {
				p.layer.Relayout()
			}
		})
	})
	v.selectionKeys()
	return p
}

func toCoreSegments(segs []textdiff.Segment) []textdiffcore.Segment {
	out := make([]textdiffcore.Segment, len(segs))
	for i, seg := range segs {
		kind := textdiffcore.Equal
		switch seg.Kind {
		case textdiff.Deleted:
			kind = textdiffcore.Delete
		case textdiff.Inserted:
			kind = textdiffcore.Insert
		}
		out[i] = textdiffcore.Segment{Kind: kind, Text: seg.Text}
	}
	return out
}

// Keep one conversion across palette changes and retries of the same proposal.
type diffBuilder struct {
	cmp      *textdiff.Comparison
	segments []textdiffcore.Segment
}

// The paragraph must stay continuous for native selection and copying.
// Render the supplied comparison's segments inline via shared diffspans.
func (b *diffBuilder) build(cmp *textdiff.Comparison, t *theme.Tokens, before, after string, dim bool) *inlineDiff {
	if b.cmp != cmp {
		b.segments = toCoreSegments(cmp.Segments())
		b.cmp = cmp
	}
	ink := t.Text.Primary
	if dim {
		ink = theme.MutedDiffColor(ink)
	}
	plain := st.TextColor(ink)
	midSpans, markers := diffspans.BuildSpansWith(
		b.segments,
		diffspans.Combined,
		t,
		plain,
		utf8.RuneCountInString(before),
		dim,
	)
	spans := make([]ui.Span, 0, len(midSpans)+2)
	spans = append(spans, ui.Span{Text: before})
	spans = append(spans, midSpans...)
	spans = append(spans, ui.Span{Text: after})
	return &inlineDiff{
		spans:   spans,
		markers: markers,
	}
}
