package markdown

import (
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// FlowLayout remembers an inline reply's measured width and section heights.
// A returning reader can resume the stream without replaying its text.
// Keep one per document with its source when virtualizing a transcript.
// The zero value is ready to use. It retains no widgets or document text.
type FlowLayout struct {
	sizes *flowSizes
	seen  bool
}

type flowSizes struct {
	heights  []float32
	estimate float32
	width    float32
	edge     int
}

type flowSection struct {
	text   string
	gap    float32
	sealed bool
}

type flowDocument struct {
	sections []flowSection
}

func (m *readerBodyMount) mountInline(source *ui.Memo[renderedSource], opts *nativemd.Options) {
	doc := readers.MemoFunc(func() *flowDocument {
		src := source.Get().text
		// Small documents and single blocks are cheaper in the native view.
		// A reference definition can affect any block, including earlier ones.
		if len(src) >= 4096 && strings.Count(src, "\n") >= 80 && !strings.Contains(src, "]:") {
			if p := splitFlow(m.d.st.document(src), opts.Theme); p != nil {
				return p
			}
		}
		return m.view.flow.whileSelected(src)
	}, func(a, b *flowDocument) bool { return a == b })
	windowed := ui.NewSignal(false)
	var anchor flowAnchor
	ui.Watch(func() bool {
		if doc.Get() == nil {
			return false
		}
		// Growing past the threshold must not replace the selection
		// owner under a drag or before the reader finishes copying.
		v := m.d.st.viewSignal().Get()
		return v == nil || !v.Element.Selecting() && len(v.Element.SelectedTexts()) == 0
	}, func(next, _ bool) {
		anchor = m.readingAnchor(next, source.Peek().text)
		if m.d.o.Flow.seen {
			// Returning to a live reply or changing its layout must not
			// replay the existing text. The next source update restores
			// the normal reveal for new text.
			opts.Reveal = &markdownStillReveal
		}
		m.d.o.Flow.seen = true
		windowed.Set(next)
	})
	ui.Show(windowed.Get, func() {
		m.mountSections(doc, source, opts, anchor.slice)
	}, func() {
		a := anchor
		opts.Block = a.blockHook()
		m.mountSingleView(source, opts)
		if a.start > 0 {
			root, _ := m.currentView()
			root.Children(func() { a.probe = flowMarker().Placer(&a) })
		}
	})
}

// splitFlow only cuts between complete top-level blocks. Nested list items,
// table rows and lines of code always stay with their containing block.
func splitFlow(d *parser.Document, th *nativemd.Theme) *flowDocument {
	const blocksPerSection = 12
	src := d.Source()
	// Ordinary URLs cannot be local links. Leave escapes, entities, angle
	// destinations and leading whitespace to the parser.
	for rest := src; ; {
		_, tail, ok := strings.Cut(rest, "](")
		if !ok || tail == "" {
			break
		}
		rest = tail
		if strings.IndexByte("#&<\\ \t\n\r", rest[0]) < 0 {
			continue
		}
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
		break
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

func (m *readerBodyMount) mountSections(doc ui.Reader[*flowDocument], source *ui.Memo[renderedSource], opts *nativemd.Options, initial ui.Rect) {
	layout := m.d.o.Flow
	sizes := &flowSizes{estimate: thFontSize(opts.Theme) * thLineHeight(opts.Theme) * 36, edge: -1}
	if prev := layout.sizes; prev != nil && initial.Y == 0 {
		// A retiring view can still lay out during its exit.
		*sizes = *prev
		sizes.heights = slices.Clone(prev.heights)
	}
	layout.sizes = sizes
	f := &flowWindow{sizes: sizes, mounted: make(map[int]*nativemd.ViewElement), initial: initial}
	f.el = ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Placer(f)
	mount.BindLabel(f.el, m.d.o.Label)
	f.bindSelection(m.d.c, source, m.guards)
	m.view.flow = f
	m.bindViewInput(f.el)
	ui.OnCleanup(func() {
		if m.view.flow == f {
			m.view.flow = nil
		}
	})
	f.setActive([]int{0, 1, len(doc.Peek().sections) - 1})
	f.activeRev = ui.NewSignal[uint64](0)
	readers.WatchFunc(doc.Get, func(p, prev *flowDocument) {
		if p == nil {
			return
		}
		f.sections = p.sections
		f.prefix = f.prefix[:0]
		heights := f.sizes.heights
		if n := len(f.sections) - len(heights); n > 0 {
			// A previous tail may still have been growing when its
			// reader went away, even if it is now far above the clip.
			if prev == nil && len(heights) > 0 {
				heights[len(heights)-1] = 0
			}
			heights = append(heights, make([]float32, n)...)
		}
		f.sizes.heights = heights[:len(f.sections)]
		if prev != nil {
			for i := range min(len(prev.sections), len(f.sections)) {
				// Mounted sections are remeasured in Place. Keep their last
				// height until then so an append cannot shrink the scroll
				// range under someone reading a tall code block.
				if f.mounted[i] == nil && f.sections[i] != prev.sections[i] {
					f.sizes.heights[i] = 0
				}
			}
		}
		f.el.Relayout()
	}, func(a, b *flowDocument) bool { return a == b })
	f.el.Children(func() {
		mount.ForStrings(func() []string {
			f.activeRev.Get()
			return f.activeKeys
		}, func(key string) {
			i, _ := strconv.Atoi(key)
			var curPart flowSection
			var hasPart bool
			partVer := readers.VersionMemo(func() bool {
				next := flowSection{sealed: true}
				if p := doc.Get(); p != nil && i < len(p.sections) {
					next = p.sections[i]
				}
				if !hasPart || next != curPart {
					curPart = next
					hasPart = true
					return true
				}
				return false
			})
			readPart := func() flowSection {
				partVer.Get()
				return curPart
			}
			local := cloneNativeOptions(opts)
			local.Block = nil
			local.ShareSelection = true
			v := nativemd.Stream(func() string {
				next := readPart()
				local.Reveal = opts.Reveal
				if next.sealed {
					// Finish an old tail before it leaves the window. Its
					// partially revealed height must not become its estimate.
					local.Reveal = &markdownStillReveal
				}
				return next.text
			}, func() bool { return readPart().sealed || !m.readStreaming() || source.Get().revealWhole }, local)
			v.Element.Style(s.Width(s.Fill), s.MinWidth(0), s.PaddingTop(func() float32 { return readPart().gap }))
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
