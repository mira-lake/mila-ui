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

// Runs are part of one native paragraph. Mirror the selected run into an
// inert layout box so clipping and layer placement follow that range.
type rangeLayout struct {
	c                  *ui.Context
	v                  *documentView
	layer, run, anchor ui.Element
	markers            []ui.Element
	part               *ui.Memo[*prosePassage]
	diff               *ui.Memo[*inlineDiff]
}

// ContentSize leaves the intrinsic size to the underlying text.
func (*rangeLayout) ContentSize() (float32, float32) { return 0, 0 }

func (p *rangeLayout) firstLineStartX(w float32) (startX float32, rtl, ok bool) {
	if p.c == nil || p.v == nil || p.part == nil || w <= 0 {
		return 0, false, false
	}
	a := p.part.Peek()
	if a == nil || a.selected == "" {
		return 0, false, false
	}
	startRune := utf8.RuneCountInString(a.before)
	var spans []ui.Span
	var base st.Attr
	if diff := p.diff.Peek(); diff != nil && len(diff.spans) > 0 {
		spans, base, rtl = diff.spans, diff.style, diff.rtl
	} else {
		t := p.v.tokens.Peek()
		base = readingStyleAttr(p.v.FontSize, p.v.LineHeight, t)
		rtl = p.c.Direction() == ui.RightToLeft
		spans = []ui.Span{{Text: a.before}, {Text: a.selected}, {Text: a.after}}
	}
	shapeW := max(w, 0.01)
	var lay *ui.TextLayout
	if !rtl {
		lay = p.c.ShapeRichText(spans, base, shapeW)
	} else {
		lay = ui.ShapeRichTextWith(spans, base, ui.TextShape{Width: shapeW, RTL: true})
	}
	if lay == nil {
		return 0, rtl, false
	}
	for li := range lay.Lines {
		line := &lay.Lines[li]
		if line.End < startRune {
			continue
		}
		if line.End == startRune && li+1 < len(lay.Lines) && lay.Lines[li+1].Start == startRune {
			continue
		}
		for _, g := range line.Glyphs {
			if g.Runes <= 0 {
				continue
			}
			if g.Cluster <= startRune && startRune < g.Cluster+g.Runes {
				frac := float32(startRune-g.Cluster) / float32(g.Runes)
				if g.RTL {
					return g.X + g.Advance*(1-frac), rtl, true
				}
				return g.X + g.Advance*frac, rtl, true
			}
			if g.Cluster > startRune {
				if g.RTL {
					return g.X + g.Advance, rtl, true
				}
				return g.X, rtl, true
			}
		}
		if rtl {
			return line.X, rtl, true
		}
		return line.X + line.Width, rtl, true
	}
	return 0, rtl, false
}

// Place positions the inline change markers and keeps the floating bar anchor
// pinned horizontally to the start of the selection's first line.
func (p *rangeLayout) Place(w, h float32) {
	if !p.layer.Valid() || !p.anchor.Valid() {
		return
	}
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
	} else if startX, rtl, ok := p.firstLineStartX(w); ok {
		if rtl {
			clamped := max(float32(1), min(startX, w))
			anchorX := min(x, clamped-1)
			x = anchorX
			anchorW = max(float32(1), clamped-anchorX)
		} else {
			clamped := max(float32(0), min(startX, max(float32(0), w-1)))
			anchorW = max(float32(1), (x+r.W)-clamped)
			x = clamped
		}
	}
	p.anchor.Place(x, y, anchorW, anchorH)
	if diff := p.diff.Peek(); diff != nil && w > 0 && len(diff.markers) > 0 {
		draws := diffspans.PlaceMarkers(p.c, diff.spans, diff.style, w, diff.fontSize, diff.rtl, diff.markers)
		for i, marker := range p.markers {
			if !marker.Valid() {
				continue
			}
			if i < len(draws) && draws[i].Valid {
				mr := draws[i].Bounds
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

		p.diff = ui.NewMemo(func() *inlineDiff {
			a := part.Get()
			if a.cmp == nil {
				return nil
			}
			t := tokens.Get()
			d := buildInlineDiff(a.cmp, t, a.before, a.after, a.dim)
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

// The paragraph must stay continuous for native selection and copying.
// Render the supplied comparison's segments inline via shared diffspans.
func buildInlineDiff(cmp *textdiff.Comparison, t *theme.Tokens, before, after string, dim bool) *inlineDiff {
	ink := t.Text.Primary
	if dim {
		ink = theme.MutedDiffColor(ink)
	}
	plain := st.TextColor(ink)
	midSpans, markers := diffspans.BuildSpansWith(
		toCoreSegments(cmp.Segments()),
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
