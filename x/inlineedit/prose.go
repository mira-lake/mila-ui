package inlineedit

import (
	"unicode/utf8"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/textdiffcore"
	"github.com/mira-lake/mila-ui/internal/uishared/diffspans"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/textdiff"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type prosePassage struct {
	before, selected, after string
	cmp                     *textdiff.Comparison
	dim, reading            bool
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
	startY     float32
	caretH     float32
	hasStartX  bool
	hasMarkers bool
	draws      []diffspans.MarkerDraw
}

// Runs are part of one native paragraph. Mirror the selected run into an
// inert layout box so clipping and layer placement follow that range.
type rangeLayout struct {
	rtl                ui.Reader[bool]
	c                  *ui.Context
	v                  *documentView
	layer, run, anchor ui.Element
	selection          ui.Element
	markers            []ui.Element
	part               *ui.Memo[*prosePassage]
	diff               *ui.Memo[*inlineDiff]
	preview            *ui.Memo[reviewExtent]
	cache              rangeCache
}

type reviewExtent struct {
	bottom, bodyHeight float32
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
	rtl := p.rtl.Peek()
	needAnchor := !p.v.Embedded && a != nil && (a.selected != "" || a.reading)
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
	var spans []ui.Span
	var base st.Attr
	if d != nil && len(d.spans) > 0 {
		spans, base = d.spans, d.style
	} else if needAnchor {
		base = readingStyleAttr(p.v.FontSize, p.v.LineHeight, tok)
		spans = []ui.Span{{Text: a.before}, {Text: a.selected}, {Text: a.after}}
	}
	lay := textmeasure.ShapeRichText(p.c, spans, base, max(w, 0.01), rtl)
	if needAnchor && lay != nil && len(lay.Lines) > 0 {
		next.startX, next.startY, next.caretH = lay.Caret(utf8.RuneCountInString(a.before))
		next.hasStartX = true
	}
	if needMarkers {
		next.draws = diffspans.PlaceMarkers(lay, d.fontSize, d.markers)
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
	if p.cache.hasStartX && (p.cache.part.selected == "" || r.H > 0) {
		// The one-DIP caret ends at the start of the selection in RTL.
		caret := p.cache.startX
		if p.cache.rtl {
			caret--
		}
		caret = max(0, min(caret, w-1))
		switch {
		case p.cache.part.selected == "":
			x, y = caret, p.cache.startY
			anchorW, anchorH = 1, max(1, p.cache.caretH)
		case p.cache.rtl:
			x = min(x, caret)
			anchorW = caret + 1 - x
		default:
			anchorW = max(1, x+r.W-caret)
			x = caret
		}
	} else if r.H <= 0 {
		x, y = 0, 0
		anchorW, anchorH = max(1, w), max(1, h)
	}
	if p.selection.Valid() {
		// Visibility and cancellation still follow only the selected run.
		if p.cache.part != nil && p.cache.part.selected != "" && r.H > 0 {
			p.selection.Place(r.X-b.X, r.Y-b.Y, max(1, r.W), r.H)
		} else {
			p.selection.Place(x, y, anchorW, anchorH)
		}
		// Reserve the full comparison before fitting the anchor to the
		// viewport. Its visible line can change on every scroll.
		if p.cache.part != nil && p.cache.part.reading {
			anchorH = max(anchorH, p.preview.Peek().bottom-y)
		}
		// Subscribe even when no text follows the selection: scrolling can
		// leave neither side of a long passage room for the bar.
		shown := p.layer.Shown()
		top := p.layer.Bounds().Y + y
		if top < minBarRoom && p.c.Size().Peek().Height-top-anchorH < minBarRoom {
			// When neither side fits, attach to the first visible line.
			// Keep the full selection for visibility and retirement.
			bottom := y + anchorH
			y = max(y, shown.Y)
			anchorH = max(1, min(bottom-y, p.cache.caretH))
		} else {
			anchorH += p.followingHeight(y, anchorH, h, shown)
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

// Reserve the next few lines only when the bar still fits on one side.
func (p *rangeLayout) followingHeight(y, height, bodyHeight float32, shown ui.Rect) float32 {
	extra := min(bodyHeight-y-height, 5*p.cache.fontSize*p.cache.lineHeight)
	if extra <= 0 {
		return 0
	}
	extra = min(extra, max(0, shown.Y+shown.H-y-height))
	top := p.layer.Bounds().Y + y
	if top >= promptRoom {
		return extra
	}
	below := p.c.Size().Peek().Height - top - height
	return min(extra, max(0, below-promptRoom))
}

type inlineDiff struct {
	spans    []ui.Span
	markers  []diffspans.Marker
	style    st.Attr
	fontSize float32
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
		p.selection = ui.Element{}
	})
	v.scope = ui.Column().Style(full).Selectable()
	p.rtl = mount.WatchRTL(c, v.scope)
	v.scope.Children(func() {
		tokens := v.tokens
		part := ui.NewMemoFunc(func() *prosePassage {
			if s.Phase() == Idle || s.source != v.text() {
				return &prosePassage{before: v.text()}
			}
			a := prosePassage{before: s.before, selected: s.selected, after: s.after}
			if s.phase == Prompt || s.proposal == nil {
				return &a
			}
			a.dim = s.phase == Generating
			// A deletion has no text to read while a retry is pending.
			// Keep the previous deletion visible until Stop restores its view.
			if s.readRevision && (!a.dim || s.proposal.Replacement() != "") {
				a.reading = true
				a.selected = s.proposal.Replacement()
			} else if s.proposal.Original() != s.proposal.Replacement() {
				a.cmp = s.proposal
			}
			return &a
		}, func(a, b *prosePassage) bool { return *a == *b })
		p.part = part

		var builder diffBuilder
		p.diff = ui.NewMemo(func() *inlineDiff {
			a := part.Get()
			if a.cmp == nil {
				if !a.reading {
					builder = diffBuilder{}
				}
				return nil
			}
			t := tokens.Get()
			d := builder.build(a.cmp, t, a.before, a.after, a.dim)
			d.fontSize, _ = resolveReadingTypography(v.FontSize, v.LineHeight, t)
			d.style = readingStyleAttr(v.FontSize, v.LineHeight, t)
			return d
		})
		// Measure only the current comparison while reading the clean text.
		// A retry can temporarily hide that text without changing the proposal.
		size := v.scope.Size()
		width := ui.NewMemo(func() float32 { return size.Get().Width })
		p.preview = ui.NewMemo(func() reviewExtent {
			a := part.Get()
			if !a.reading || width.Get() <= 0 {
				return reviewExtent{}
			}
			t := tokens.Get()
			d := builder.build(s.Proposal(), t, a.before, a.after, false)
			style := readingStyleAttr(v.FontSize, v.LineHeight, t)
			lay := textmeasure.ShapeRichText(c, d.spans, style, width.Get(), p.rtl.Get())
			end := len(lay.Runes) - utf8.RuneCountInString(a.after)
			result := reviewExtent{bodyHeight: lay.Height}
			for _, line := range lay.Lines {
				if line.Start >= end {
					break
				}
				result.bottom = line.Y + line.Height
			}
			return result
		})
		v.scope.Style(st.MinHeight(func() float32 { return p.preview.Get().bodyHeight }))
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
			if !v.Embedded {
				p.selection = ui.Box().AccessHidden(true).PassThrough(true)
			}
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
			p.rtl.Get()
			p.diff.Get()
			if a := part.Get(); !v.Embedded && (a.selected != "" || a.reading) {
				c.Size().Get()
			}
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
