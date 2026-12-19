package markdown

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

// FlowLayout remembers measured section heights for an inline Markdown reply.
// Keep one per document with its source when virtualizing a transcript.
// The zero value is ready to use. It retains no widgets or document text.
type FlowLayout struct {
	sizes *flowSizes
}

type flowSizes struct {
	heights  []float32
	estimate float32
}

type flowSection struct {
	text   string
	gap    float32
	sealed bool
}

type flowDocument struct {
	sections []flowSection
}

func (m *readerBodyMount) mountInline(source *ui.Memo[string], opts *nativemd.Options) {
	doc := ui.NewMemo(func() *flowDocument {
		src := source.Get()
		// Small documents and single blocks are cheaper in the native view.
		// A reference definition can affect any block, including earlier ones.
		if len(src) < 4096 || strings.Count(src, "\n") < 80 || strings.Contains(src, "]:") {
			return nil
		}
		return splitFlow(m.d.st.document(src), opts.Theme)
	})
	ui.Show(func() bool {
		if doc.Get() == nil {
			return false
		}
		// Growing past the threshold must not replace the selection
		// owner under a drag or before the reader finishes copying.
		v := m.d.st.viewSignal().Get()
		return v == nil || !v.Element.Selecting() && len(v.Element.SelectedTexts()) == 0
	}, func() {
		m.mountSections(doc, source, opts)
	}, func() { m.mountSingleView(source, opts) })
}

// splitFlow only cuts between complete top-level blocks. Nested list items,
// table rows and lines of code always stay with their containing block.
func splitFlow(d *parser.Document, th *nativemd.Theme) *flowDocument {
	const blocksPerSection = 12
	src := d.Source()
	if strings.Contains(src, "](") {
		for i := 1; i < d.Len(); i++ {
			switch d.Block(i).Kind {
			case parser.Paragraph, parser.Heading, parser.TableCell:
				for _, in := range d.Inlines(i) {
					if in.Kind == parser.Link && strings.HasPrefix(in.Dest, "#") {
						return nil
					}
				}
			}
		}
	}
	p := &flowDocument{}
	start, n, cost, prev := 0, 0, 0, 0
	var gap float32
	for i := range d.Children(0) {
		b := d.Block(i)
		if b.Kind == parser.FootnoteDefinition {
			return nil
		}
		if n == blocksPerSection {
			offset := b.Start
			for offset > 0 && src[offset-1] != '\n' && src[offset-1] != '\r' {
				offset--
			}
			if offset <= start {
				return nil
			}
			p.sections = append(p.sections, flowSection{text: src[start:offset], gap: gap, sealed: true})
			start, n = offset, 0
			// The first block of a native view has no leading margin.
			gap = th.BlockSpacing
			if prev > 0 {
				gap = th.Headings[prev-1].Bottom
			}
			if b.Kind == parser.Heading {
				gap = max(gap, th.Headings[b.Level-1].Top)
			}
			gap *= th.FontSize
		}
		if b.Kind != parser.Paragraph {
			cost += b.Next - i
		}
		prev = b.Level
		n++
	}
	if len(p.sections) < 3 || cost < 48 {
		return nil
	}
	p.sections = append(p.sections, flowSection{text: src[start:], gap: gap})
	return p
}

func (m *readerBodyMount) mountSections(doc *ui.Memo[*flowDocument], source *ui.Memo[string], opts *nativemd.Options) {
	layout := m.d.o.Flow
	sizes := &flowSizes{estimate: opts.Theme.FontSize * opts.Theme.LineHeight * 36}
	if prev := layout.sizes; prev != nil {
		// A retiring view can still lay out during its exit.
		sizes.estimate, sizes.heights = prev.estimate, slices.Clone(prev.heights)
	}
	layout.sizes = sizes
	f := &flowWindow{sizes: sizes, mounted: make(map[int]*nativemd.ViewElement)}
	f.el = ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Placer(f)
	mount.BindLabel(f.el, m.d.o.Label)
	f.bindSelection(m.d.c, source)
	m.view.flow = f
	m.bindViewInput(f.el)
	ui.OnCleanup(func() {
		if m.view.flow == f {
			m.view.flow = nil
		}
	})
	f.active = ui.NewSignalFunc([]int{0, 1, len(doc.Peek().sections) - 1}, slices.Equal)
	ui.Watch(doc.Get, func(p, prev *flowDocument) {
		if p == nil {
			return
		}
		f.sections = p.sections
		heights := f.sizes.heights
		if n := len(f.sections) - len(heights); n > 0 {
			// A previous tail may still have been growing when its
			// reader went away, even if it is now far above the clip.
			if len(heights) > 0 {
				heights[len(heights)-1] = 0
			}
			heights = append(heights, make([]float32, n)...)
		}
		f.sizes.heights = heights[:len(f.sections)]
		if prev != nil {
			for i := range min(len(prev.sections), len(f.sections)) {
				if f.sections[i] != prev.sections[i] {
					f.sizes.heights[i] = 0
				}
			}
		}
		f.el.Relayout()
	})
	f.el.Children(func() {
		ui.For(f.active, func(i int) int { return i }, func(i int) {
			part := ui.NewMemo(func() flowSection {
				if p := doc.Get(); p != nil && i < len(p.sections) {
					return p.sections[i]
				}
				return flowSection{sealed: true}
			})
			local := cloneNativeOptions(opts)
			local.ShareSelection = true
			v := nativemd.Stream(func() string {
				next := part.Get()
				local.Reveal = opts.Reveal
				if next.sealed {
					// Finish an old tail before it leaves the window. Its
					// partially revealed height must not become its estimate.
					local.Reveal = &markdownStillReveal
				}
				return next.text
			}, func() bool { return part.Get().sealed || !m.readStreaming() }, local)
			v.Element.Style(s.Width(s.Fill), s.MinWidth(0), s.PaddingTop(func() float32 { return part.Get().gap }))
			f.mounted[i] = v
			f.el.Relayout()
			ui.OnCleanup(func() {
				if f.mounted[i] == v {
					delete(f.mounted, i)
				}
			})
		})
	})
}
