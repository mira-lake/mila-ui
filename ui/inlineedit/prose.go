package inlineedit

import (
	"sort"
	"strings"
	"unicode/utf8"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/textdiff"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Runs are part of one native paragraph. Mirror the selected run into an
// inert layout box so clipping and layer placement follow that range.
type rangeLayout struct {
	layer, run, anchor ui.Element
	markers            []ui.Element
	diff               *ui.Memo[*inlineDiff]
	boxes              []ui.Rect
}

// ContentSize leaves the intrinsic size to the underlying text.
func (*rangeLayout) ContentSize() (float32, float32) { return 0, 0 }

// Place positions the inline change markers within the text bounds.
func (p *rangeLayout) Place(w, h float32) {
	b, r := p.layer.LayoutBounds(), p.run.LayoutBounds()
	x, y := r.X-b.X, r.Y-b.Y
	if r.H <= 0 {
		x, y = 0, 0
		r.W, r.H = w, h
	}
	p.anchor.Place(x, y, max(1, r.W), max(1, r.H))
	if diff := p.diff.Peek(); diff != nil && w > 0 {
		p.placeMarkers(diff, w)
	}
}

type changeRange struct {
	start, end int
	label      string
	role       ui.AccessRole
}

type inlineDiff struct {
	spans  []ui.Span
	ranges []changeRange
	style  st.Attr
	rtl    bool
}

// Run nodes only expose the union of all their spans. Map changed ranges to
// shaped clusters in one pass, including when visual order differs from source.
func (p *rangeLayout) placeMarkers(d *inlineDiff, w float32) {
	if cap(p.boxes) < len(d.ranges) {
		p.boxes = make([]ui.Rect, len(d.ranges))
	}
	p.boxes = p.boxes[:len(d.ranges)]
	clear(p.boxes)
	layout := ui.ShapeRichTextWith(d.spans, d.style, ui.TextShape{Width: w, RTL: d.rtl})
	for _, line := range layout.Lines {
		for _, g := range line.Glyphs {
			if g.Runes <= 0 || g.Advance <= 0 {
				continue
			}
			index := sort.Search(len(d.ranges), func(i int) bool { return d.ranges[i].end > g.Cluster })
			for ; index < len(d.ranges) && d.ranges[index].start < g.Cluster+g.Runes; index++ {
				b := &p.boxes[index]
				if b.H == 0 {
					*b = ui.Rect{X: g.X, Y: line.Y, W: g.Advance, H: line.Height}
					continue
				}
				right := max(b.X+b.W, g.X+g.Advance)
				b.X = min(b.X, g.X)
				b.W, b.H = right-b.X, line.Y+line.Height-b.Y
			}
		}
	}
	for i, marker := range p.markers {
		r := p.boxes[i]
		marker.Place(r.X, r.Y, r.W, r.H)
	}
}

func (v *documentView) prose(reading st.Attr) *rangeLayout {
	s := v.state
	p := &rangeLayout{}
	v.scope = ui.Column().Style(full).Selectable()
	v.scope.Children(func() {
		tokens := theme.TokensOf()
		type passage struct {
			before, selected, after string
			cmp                     *textdiff.Comparison
			dim                     bool
		}
		part := ui.NewMemoFunc(func() *passage {
			if s.Phase() == Idle || s.source != v.text() {
				return &passage{before: v.text()}
			}
			a := passage{before: s.before, selected: s.selected, after: s.after}
			if s.phase != Prompt && s.proposal != nil {
				a.dim = s.phase == Generating
				if s.proposal.Original() != s.proposal.Replacement() {
					a.cmp = s.proposal
				}
			}
			return &a
		}, func(a, b *passage) bool { return *a == *b })
		c := ui.Current()
		p.diff = ui.NewMemo(func() *inlineDiff {
			a := part.Get()
			if a.cmp == nil {
				return nil
			}
			t := tokens.Get()
			d := diffSpans(a.cmp, t, a.before, a.after, a.dim)
			d.style = v.readingStyle(t)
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
		}).Style(full, reading).Description(v.description)
		p.layer = ui.Box().Style(st.Position(st.Absolute), st.Insets(0)).IgnoreInput(true).Placer(p)
		p.layer.Children(func() {
			p.anchor = ui.Box().AccessHidden(true).IgnoreInput(true)
			ui.DynamicOn(func() *textdiff.Comparison { return part.Get().cmp }, func(cmp *textdiff.Comparison) {
				p.markers = nil
				if cmp == nil {
					p.boxes = nil
					return
				}
				for _, m := range p.diff.Peek().ranges {
					p.markers = append(p.markers, ui.Box().IgnoreInput(true).Role(m.role).Label(m.label))
				}
			})
		})
		ui.Effect(func() { tokens.Get(); p.diff.Get(); part.Get(); p.layer.Relayout() })
	})
	v.selectionKeys()
	return p
}

// The paragraph must stay continuous for native selection and copying.
// Render the supplied comparison's segments inline without re-diffing.
func diffSpans(cmp *textdiff.Comparison, t *theme.Tokens, before, after string, dim bool) *inlineDiff {
	colors := t.Diff
	if t.Traits.FlatRestingSurfaces {
		colors.AddedSurface = t.Surface.Canvas.Mix(t.Status.Success.Mark, .28)
		colors.DeletedSurface = t.Surface.Canvas.Mix(t.Status.Danger.Mark, .30)
		colors.AddedText = paintutil.FitInk(colors.AddedText, colors.AddedSurface, theme.ContrastNormalText, t.Text.Primary)
		colors.DeletedText = paintutil.FitInk(colors.DeletedText, colors.DeletedSurface, theme.ContrastNormalText, t.Text.Primary)
	}
	ink := t.Text.Primary
	if dim {
		ink = theme.MutedDiffColor(ink)
		colors.DeletedText, colors.DeletedSurface = theme.MutedDiffColor(colors.DeletedText), theme.MutedDiffColor(colors.DeletedSurface)
		colors.AddedText, colors.AddedSurface = theme.MutedDiffColor(colors.AddedText), theme.MutedDiffColor(colors.AddedSurface)
	}
	plain := st.TextColor(ink)
	tag := st.Of(st.Padding(0, 2), st.Radius(t.Radius.Micro))
	removed := st.Of(tag, st.TextColor(colors.DeletedText), st.Background(colors.DeletedSurface))
	strike := st.Of(removed, st.Strikethrough(true))
	added := st.Of(tag, st.TextColor(colors.AddedText), st.Background(colors.AddedSurface), st.Underline(true))
	d := &inlineDiff{spans: []ui.Span{{Text: before}}}
	pos := utf8.RuneCountInString(before)
	for _, seg := range cmp.Segments() {
		if seg.Kind == textdiff.Unchanged {
			d.spans = append(d.spans, ui.Span{Text: seg.Text, Style: plain})
			pos += utf8.RuneCountInString(seg.Text)
			continue
		}
		str := seg.Text
		role, attr := ui.RoleDeletion, strike
		if strings.Trim(str, " \t\r\n") == "" {
			if seg.Kind == textdiff.Inserted {
				str = insertedSpaces.Replace(str)
			} else {
				str = deletedSpaces.Replace(str)
				attr = removed
			}
		}
		if seg.Kind == textdiff.Inserted {
			role, attr = ui.RoleInsertion, added
		}
		end := pos + utf8.RuneCountInString(str)
		d.ranges = append(d.ranges, changeRange{pos, end, str, role})
		pos = end
		left := len(str) - len(strings.TrimLeft(str, " \t\r\n"))
		right := len(strings.TrimRight(str, " \t\r\n"))
		if left > 0 {
			d.spans = append(d.spans, ui.Span{Text: str[:left], Style: plain})
		}
		d.spans = append(d.spans, ui.Span{Text: str[left:right], Style: attr})
		if right < len(str) {
			d.spans = append(d.spans, ui.Span{Text: str[right:], Style: plain})
		}
	}
	d.spans = append(d.spans, ui.Span{Text: after})
	return d
}

var (
	deletedSpaces  = strings.NewReplacer("\r\n", "⏎", "\r", "⏎", "\n", "⏎", " ", "·", "\t", "→")
	insertedSpaces = strings.NewReplacer("\r\n", "⏎\n", "\r", "⏎\n", "\n", "⏎\n", " ", "·", "\t", "→")
)
