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

type diffParagraph struct {
	key        string
	heading    int
	spans      []ui.Span
	comparison *textdiff.Comparison
}

type revisionDiff struct {
	from, to *Document
	gen      uint64
	rows     []diffParagraph
}

func (st *State) ensureDiff(next *Document) ([]diffParagraph, uint64) {
	if st == nil || st.doc == nil || next == nil {
		if st != nil {
			st.diff = revisionDiff{gen: st.diff.gen + 1}
		}
		return nil, 0
	}
	if st.diff.from == st.doc && st.diff.to == next {
		return st.diff.rows, st.diff.gen
	}
	old := st.doc
	aligned := annotationcore.AlignRevision(old.coreDoc(), next.coreDoc(), st.diffScratch)
	rows := make([]diffParagraph, 0, len(aligned))
	for _, row := range aligned {
		switch row.Kind {
		case annotationcore.DiffUnchanged:
			rows = append(rows, diffParagraph{
				key:     annotationSafeKey("ann-same-", row.ParagraphID),
				heading: row.Heading,
				spans:   next.spans[row.NewIndex],
			})
		case annotationcore.DiffChanged:
			cmp, err := textdiff.Compare(row.OldText, row.NewText, textdiff.Words)
			if err != nil {
				rows = append(rows, diffParagraph{
					key:     annotationSafeKey("ann-same-", row.ParagraphID),
					heading: row.Heading,
					spans:   next.spans[row.NewIndex],
				})
			} else {
				rows = append(rows, diffParagraph{
					key:        annotationSafeKey("ann-chg-", row.ParagraphID),
					heading:    row.Heading,
					comparison: cmp,
				})
			}
		case annotationcore.DiffAdded:
			cmp, _ := textdiff.Compare("", row.NewText, textdiff.Words)
			rows = append(rows, diffParagraph{
				key:        annotationSafeKey("ann-add-", row.ParagraphID),
				heading:    row.Heading,
				spans:      next.spans[row.NewIndex],
				comparison: cmp,
			})
		case annotationcore.DiffRemoved:
			cmp, _ := textdiff.Compare(row.OldText, "", textdiff.Words)
			rows = append(rows, diffParagraph{
				key:        annotationSafeKey("ann-rem-", row.ParagraphID),
				heading:    row.Heading,
				spans:      old.spans[row.OldIndex],
				comparison: cmp,
			})
		}
	}
	clear(aligned)
	st.diffScratch = aligned[:0]
	nextGen := st.diff.gen + 1
	st.diff = revisionDiff{from: old, to: next, gen: nextGen, rows: rows}
	return rows, nextGen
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

func renderRevisionDiff(
	st *State,
	docMemo *ui.Memo[*Document],
	versionSig *ui.Signal[uint64],
	fontSize, lineHeight float32,
	tokens ui.Reader[*theme.Tokens],
) {
	type revisionRows struct {
		paragraphIndex
		rows []diffParagraph
	}
	snapshot := ui.NewMemoFunc(func() *revisionRows {
		_ = versionSig.Get()
		d := docMemo.Get()
		if d == nil {
			return &revisionRows{}
		}
		rows, gen := st.ensureDiff(d)
		prefix := "annotation-diff-" + strconv.FormatUint(gen, 36) + "-"
		idx := indexParagraphs(len(rows), prefix, func(i int) string { return rows[i].key })
		return &revisionRows{idx, rows}
	}, nil)
	ui.For(func() []string { return snapshot.Get().keys }, func(k string) string { return k }, func(key string) {
		snap := snapshot.Peek()
		i, ok := snap.positions[key]
		if !ok {
			return
		}
		row := snap.rows[i]
		pSize := annotationcore.HeadingFontSize(fontSize, row.heading)
		if row.comparison != nil {
			v := textdiff.View(row.comparison, textdiff.Options{
				FontSize:   pSize,
				LineHeight: lineHeight,
			}).Key(row.key)
			if row.heading > 0 {
				v.Style(s.FontWeight(600)).Role(ui.RoleHeading).Level(row.heading)
			}
		} else {
			v := ui.Spans(row.spans).
				Key(row.key).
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
	})
}
