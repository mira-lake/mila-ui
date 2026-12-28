package annotation

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/annotationcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/textdiff"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const diffChunkByteBudget = 8 << 10

// diffRow holds one independent paragraph diff row so retained For closures
// never pin an entire revision's row slice or superseded span buffers.
type diffRow struct {
	key        string
	paraID     string
	rev        uint64
	kind       annotationcore.DiffRowKind
	heading    int
	oldText    string
	newText    string
	spans      []ui.Span
	comparison *textdiff.Comparison
	pending    bool
}

type revisionRows struct {
	paragraphIndex
	rows []*diffRow
}

var emptyRevisionRows = &revisionRows{}

type readerDiffState struct {
	from, to     *Document
	gen          uint64
	rows         []*diffRow
	snap         *revisionRows
	scratch      []annotationcore.DiffRow
	nextRow      int
	justPrepared bool
}

func (rd *readerDiffState) clear() {
	rd.gen++
	rd.from = nil
	rd.to = nil
	rd.rows = nil
	rd.snap = nil
	rd.nextRow = 0
	rd.justPrepared = false
	clear(rd.scratch[:cap(rd.scratch)])
	rd.scratch = rd.scratch[:0]
}

func (rd *readerDiffState) hasPending() bool {
	return rd.nextRow < len(rd.rows)
}

func computeRowComparison(row *diffRow) {
	switch row.kind {
	case annotationcore.DiffChanged:
		if cmp, err := textdiff.Compare(row.oldText, row.newText, textdiff.Words); err == nil {
			row.comparison = cmp
		}
	case annotationcore.DiffAdded:
		row.comparison, _ = textdiff.Compare("", row.newText, textdiff.Words)
	case annotationcore.DiffRemoved:
		row.comparison, _ = textdiff.Compare(row.oldText, "", textdiff.Words)
	}
	if row.comparison != nil {
		// Release placeholder spans once the immutable comparison is ready so
		// retained rows never keep superseded document span buffers alive.
		row.spans = nil
	}
}

func (rd *readerDiffState) advanceChunk(budget int) (progressed, more bool) {
	rows := rd.rows
	i := rd.nextRow
	spent := 0
	for i < len(rows) {
		row := rows[i]
		if row.kind == annotationcore.DiffUnchanged || row.comparison != nil {
			i++
			continue
		}
		if progressed && spent >= budget {
			break
		}
		computeRowComparison(row)
		row.pending = false
		spent += len(row.oldText) + len(row.newText)
		progressed = true
		i++
	}
	for i < len(rows) && (rows[i].kind == annotationcore.DiffUnchanged || rows[i].comparison != nil) {
		i++
	}
	rd.nextRow = i
	more = i < len(rows)
	if !more {
		rd.justPrepared = false
	}
	return progressed, more
}

func (rd *readerDiffState) ensure(old, next *Document) *revisionRows {
	if !old.valid() || !next.valid() {
		rd.clear()
		return emptyRevisionRows
	}
	if rd.from == old && rd.to == next && rd.snap != nil {
		return rd.snap
	}
	var prevByID map[string]*diffRow
	if rd.from == old && len(rd.rows) > 0 {
		prevByID = make(map[string]*diffRow, len(rd.rows))
		for _, prev := range rd.rows {
			if prev.comparison != nil {
				prevByID[prev.paraID] = prev
			}
		}
	}

	nextGen := rd.gen + 1
	aligned := annotationcore.AlignRevision(old.coreDoc(), next.coreDoc(), rd.scratch)
	rows := make([]*diffRow, len(aligned))
	for i, row := range aligned {
		if row.Kind != annotationcore.DiffUnchanged && prevByID != nil {
			if prev, ok := prevByID[row.ParagraphID]; ok &&
				prev.kind == row.Kind &&
				prev.heading == row.Heading &&
				prev.oldText == row.OldText &&
				prev.newText == row.NewText {
				rows[i] = prev
				continue
			}
		}
		var prefix string
		var spans []ui.Span
		switch row.Kind {
		case annotationcore.DiffUnchanged:
			prefix = "ann-same-"
			spans = next.spans[row.NewIndex]
		case annotationcore.DiffChanged:
			prefix = "ann-chg-"
			spans = next.spans[row.NewIndex]
		case annotationcore.DiffAdded:
			prefix = "ann-add-"
			spans = next.spans[row.NewIndex]
		case annotationcore.DiffRemoved:
			prefix = "ann-rem-"
			spans = old.spans[row.OldIndex]
		}
		rows[i] = &diffRow{
			key:     annotationSafeKey(prefix, row.ParagraphID),
			paraID:  row.ParagraphID,
			rev:     nextGen,
			kind:    row.Kind,
			heading: row.Heading,
			oldText: row.OldText,
			newText: row.NewText,
			spans:   spans,
		}
	}
	clear(aligned)
	rd.scratch = aligned[:0]

	rd.from = old
	rd.to = next
	rd.gen = nextGen
	rd.rows = rows
	idx := indexParagraphs(len(rows), "annotation-diff-", func(i int) string {
		return rows[i].key + "-" + strconv.FormatUint(rows[i].rev, 36)
	})
	rd.snap = &revisionRows{paragraphIndex: idx, rows: rows}
	rd.nextRow = 0
	rd.justPrepared = false

	_, more := rd.advanceChunk(diffChunkByteBudget)
	if more {
		for i := rd.nextRow; i < len(rd.rows); i++ {
			if rd.rows[i].kind != annotationcore.DiffUnchanged && rd.rows[i].comparison == nil {
				rd.rows[i].pending = true
			}
		}
		rd.justPrepared = true
	}
	return rd.snap
}

func sourceChangedNotice(c *ui.Context) ui.Element {
	return surface.Banner(surface.BannerOptions{
		Tone:       func() surface.BannerTone { return surface.BannerNeutral },
		Message:    i18n.Live(c, "annotationChanged"),
		Borderless: true,
		Wrap:       true,
		Role:       ui.RoleStatus,
	}).Style(s.Width(s.Fill), s.MinWidth(0))
}

func renderRevisionBar(c *ui.Context, st *State) {
	diffSig := st.diffViewSignal()
	segOpts := func() []segmented.SegmentOption {
		loc := i18n.ResolveLocaleIn(c)
		return []segmented.SegmentOption{
			{ID: annotationcore.DiffViewDocument, Label: i18n.TextFor(loc, "annotationViewNew", nil)},
			{ID: annotationcore.DiffViewDiff, Label: i18n.TextFor(loc, "annotationViewDiff", nil)},
		}
	}

	ui.Row().
		Key("revision-bar").
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Wrap(true),
			s.Align(s.Center),
			s.Gap(8),
		).
		Children(func() {
			sourceChangedNotice(c).Key("notice").Style(s.Grow(1), s.MinWidth(180))
			segmented.Segmented(diffSig, segOpts, segmented.Options{
				Label: i18n.Live(c, "annotationViewMode"),
				Size:  theme.ControlSmall,
				OnChange: func(mode string) {
					st.setDiffView(mode)
				},
			}).Key("revision-view")
		})
}

func renderDiffParagraphBody(
	c *ui.Context,
	row *diffRow,
	progressSig *ui.Signal[uint64],
	fontSize, lineHeight float32,
	tokens ui.Reader[*theme.Tokens],
) {
	pSize := annotationcore.HeadingFontSize(fontSize, row.heading)
	renderSpans := func(key string) {
		v := ui.Spans(row.spans).
			Key(key).
			Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Font(func() string {
					if font := tokens.Get().Typography.UIFont; font != "" {
						return font
					}
					return c.Theme().Font
				}),
				s.FontSize(pSize),
				s.LineHeight(lineHeight),
				paintutil.PrimaryText(tokens),
			).
			Selectable()
		if row.heading > 0 {
			v.Style(s.FontWeight(600)).Role(ui.RoleHeading).Level(row.heading)
		}
	}
	renderComparison := func() {
		if row.comparison == nil {
			renderSpans(row.key)
			return
		}
		v := textdiff.View(row.comparison, textdiff.Options{
			FontSize:   pSize,
			LineHeight: lineHeight,
		}).Key(row.key)
		if row.heading > 0 {
			v.Style(s.FontWeight(600)).Role(ui.RoleHeading).Level(row.heading)
		}
	}
	if !row.pending {
		renderComparison()
		return
	}
	readyMemo := ui.NewMemo(func() bool {
		_ = progressSig.Get()
		return !row.pending
	})
	notReady := ui.NewMemo(func() bool { return !readyMemo.Get() })
	ui.Show(notReady, func() { renderSpans(row.key + "-pending") })
	ui.Show(readyMemo, renderComparison)
}

func renderRevisionDiff(
	c *ui.Context,
	scope ui.Element,
	st *State,
	docMemo *ui.Memo[*Document],
	versionSig *ui.Signal[uint64],
	fontSize, lineHeight float32,
	tokens ui.Reader[*theme.Tokens],
	gate *overlay.AvailabilityGate,
) {
	alive := true
	var rd readerDiffState
	ui.OnCleanup(func() {
		alive = false
		rd.clear()
	})
	progressSig := ui.NewSignal[uint64](0)

	snapshot := ui.NewMemoFunc(func() *revisionRows {
		_ = versionSig.Get()
		d := docMemo.Get()
		if !d.valid() || !st.doc.valid() {
			rd.clear()
			return emptyRevisionRows
		}
		return rd.ensure(st.doc, d)
	}, func(a, b *revisionRows) bool { return a == b })

	canAdvance := func() bool {
		if gate == nil {
			return true
		}
		a := gate.Peek()
		return !a.Hidden && (a.InView || a.BeforeLayout)
	}
	if gate != nil {
		readers.WatchBool(func() bool {
			a := gate.Get()
			return !a.Hidden && (a.InView || a.BeforeLayout)
		}, func(vis, prev bool) {
			if !alive || !vis || prev || !rd.hasPending() {
				return
			}
			if scope.Valid() {
				scope.Repaint()
			}
		})
	}

	ui.AfterFrame(func() {
		if !alive || !rd.hasPending() || !canAdvance() {
			return
		}
		if rd.justPrepared {
			rd.justPrepared = false
			if scope.Valid() {
				scope.Repaint()
			}
			return
		}
		progressed, more := rd.advanceChunk(diffChunkByteBudget)
		if progressed {
			progressSig.Set(progressSig.Peek() + 1)
		}
		if more && scope.Valid() && canAdvance() {
			scope.Repaint()
		}
	})

	ui.For(func() []string { return snapshot.Get().keys }, func(k string) string { return k }, func(key string) {
		snap := snapshot.Peek()
		i, ok := snap.positions[key]
		if !ok {
			return
		}
		row := snap.rows[i]
		renderDiffParagraphBody(c, row, progressSig, fontSize, lineHeight, tokens)
	})
}
