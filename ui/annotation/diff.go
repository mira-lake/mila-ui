package annotation

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/annotationcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/textdiff"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const diffChunkByteBudget = 8 << 10

type diffParagraph struct {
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

type revisionDiff struct {
	from, to     *Document
	gen          uint64
	rows         []diffParagraph
	nextRow      int
	justPrepared bool
}

func (st *State) clearDiff() {
	if st == nil {
		return
	}
	nextGen := st.diff.gen + 1
	st.diff = revisionDiff{gen: nextGen}
	clear(st.diffScratch[:cap(st.diffScratch)])
	st.diffScratch = st.diffScratch[:0]
}

func (st *State) hasPendingDiff() bool {
	return st != nil && st.diff.nextRow < len(st.diff.rows)
}

func computeRowComparison(row *diffParagraph) {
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
}

func (st *State) advanceDiffChunk(budget int) (progressed, more bool) {
	if st == nil {
		return false, false
	}
	rows := st.diff.rows
	i := st.diff.nextRow
	spent := 0
	for i < len(rows) {
		row := &rows[i]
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
	st.diff.nextRow = i
	more = i < len(rows)
	if !more {
		st.diff.justPrepared = false
	}
	return progressed, more
}

func (st *State) ensureDiff(next *Document) ([]diffParagraph, uint64) {
	if st == nil || !st.doc.valid() || !next.valid() {
		st.clearDiff()
		return nil, 0
	}
	if st.diff.from == st.doc && st.diff.to == next {
		return st.diff.rows, st.diff.gen
	}
	old := st.doc
	var prevByID map[string]*diffParagraph
	if st.diff.from == old && len(st.diff.rows) > 0 {
		prevByID = make(map[string]*diffParagraph, len(st.diff.rows))
		for i := range st.diff.rows {
			if st.diff.rows[i].comparison != nil {
				prevByID[st.diff.rows[i].paraID] = &st.diff.rows[i]
			}
		}
	}

	nextGen := st.diff.gen + 1
	aligned := annotationcore.AlignRevision(old.coreDoc(), next.coreDoc(), st.diffScratch)
	rows := make([]diffParagraph, len(aligned))
	for i, row := range aligned {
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
		dp := diffParagraph{
			key:     annotationSafeKey(prefix, row.ParagraphID),
			paraID:  row.ParagraphID,
			rev:     nextGen,
			kind:    row.Kind,
			heading: row.Heading,
			oldText: row.OldText,
			newText: row.NewText,
			spans:   spans,
		}
		if row.Kind != annotationcore.DiffUnchanged && prevByID != nil {
			if prev, ok := prevByID[row.ParagraphID]; ok &&
				prev.kind == row.Kind &&
				prev.heading == row.Heading &&
				prev.oldText == row.OldText &&
				prev.newText == row.NewText {
				dp.comparison = prev.comparison
				dp.rev = prev.rev
			}
		}
		rows[i] = dp
	}
	clear(aligned)
	st.diffScratch = aligned[:0]

	st.diff = revisionDiff{
		from: old,
		to:   next,
		gen:  nextGen,
		rows: rows,
	}
	_, more := st.advanceDiffChunk(diffChunkByteBudget)
	if more {
		for i := st.diff.nextRow; i < len(st.diff.rows); i++ {
			if st.diff.rows[i].kind != annotationcore.DiffUnchanged && st.diff.rows[i].comparison == nil {
				st.diff.rows[i].pending = true
			}
		}
		st.diff.justPrepared = true
	}
	return st.diff.rows, nextGen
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
	row *diffParagraph,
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
	scope ui.Element,
	st *State,
	docMemo *ui.Memo[*Document],
	versionSig *ui.Signal[uint64],
	fontSize, lineHeight float32,
	tokens ui.Reader[*theme.Tokens],
) {
	alive := true
	ui.OnCleanup(func() { alive = false })
	progressSig := ui.NewSignal[uint64](0)

	type revisionRows struct {
		paragraphIndex
		rows []diffParagraph
	}
	snapshot := ui.NewMemoFunc(func() *revisionRows {
		_ = versionSig.Get()
		d := docMemo.Get()
		if !d.valid() {
			return &revisionRows{}
		}
		rows, _ := st.ensureDiff(d)
		idx := indexParagraphs(len(rows), "annotation-diff-", func(i int) string {
			return rows[i].key + "-" + strconv.FormatUint(rows[i].rev, 36)
		})
		return &revisionRows{idx, rows}
	}, nil)

	ui.AfterFrame(func() {
		if !alive || !st.hasPendingDiff() {
			return
		}
		if st.diff.justPrepared {
			st.diff.justPrepared = false
			if scope.Valid() {
				scope.Repaint()
			}
			return
		}
		progressed, more := st.advanceDiffChunk(diffChunkByteBudget)
		if progressed {
			progressSig.Set(progressSig.Peek() + 1)
		}
		if more && scope.Valid() {
			scope.Repaint()
		}
	})

	ui.For(func() []string { return snapshot.Get().keys }, func(k string) string { return k }, func(key string) {
		snap := snapshot.Peek()
		i, ok := snap.positions[key]
		if !ok {
			return
		}
		renderDiffParagraphBody(&snap.rows[i], progressSig, fontSize, lineHeight, tokens)
	})
}
