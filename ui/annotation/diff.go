package annotation

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/annotationcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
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
	rows     []diffParagraph
}

func (st *State) ensureDiff(next *Document) []diffParagraph {
	if st == nil || st.doc == nil || next == nil {
		if st != nil {
			st.diff = revisionDiff{}
		}
		return nil
	}
	if st.diff.from == st.doc && st.diff.to == next {
		return st.diff.rows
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
	st.diff = revisionDiff{from: old, to: next, rows: rows}
	return rows
}

func sourceChangedNotice(c *ui.Context) ui.Element {
	return surface.Banner(surface.BannerOptions{
		Tone: func() surface.BannerTone { return surface.BannerNeutral },
		Message: func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "annotationChanged", nil)
		},
		Borderless: true,
		Wrap:       true,
		Role:       ui.RoleStatus,
	}).Style(s.Width(s.Fill), s.MinWidth(0))
}

func renderRevisionBar(c *ui.Context, st *State, reducedMemo ui.Reader[bool]) {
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
			theme.WithReducedMotion(reducedMemo, func() {
				segmented.Segmented(diffSig, segOpts, segmented.Options{
					Label: func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "annotationViewMode", nil)
					},
					Size: theme.ControlSmall,
					OnChange: func(mode string) {
						st.setDiffView(mode)
					},
				}).Key("revision-view")
			})
		})
}

func renderRevisionDiff(
	st *State,
	docMemo *ui.Memo[*Document],
	versionSig *ui.Signal[uint64],
	sizeMemo *ui.Memo[float32],
	heightMemo *ui.Memo[float32],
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
		rows := st.ensureDiff(d)
		idx := indexParagraphs(len(rows), "annotation-diff-", func(i int) string { return rows[i].key })
		return &revisionRows{idx, rows}
	}, nil)
	ui.For(func() []string { return snapshot.Get().keys }, func(k string) string { return k }, func(key string) {
		snap := snapshot.Peek()
		i, ok := snap.positions[key]
		if !ok {
			return
		}
		row := snap.rows[i]
		pSizeMemo := ui.NewMemo(func() float32 {
			return annotationcore.HeadingFontSize(sizeMemo.Get(), row.heading)
		})
		if row.comparison != nil {
			mount.Keyed(func() uint64 {
				return uint64(math.Float32bits(pSizeMemo.Get()))<<32 | uint64(math.Float32bits(heightMemo.Get()))
			}, func(bits uint64) {
				v := textdiff.View(row.comparison, textdiff.Options{
					FontSize:   math.Float32frombits(uint32(bits >> 32)),
					LineHeight: math.Float32frombits(uint32(bits)),
				}).Key(row.key)
				if row.heading > 0 {
					v.Style(s.FontWeight(600)).Role(ui.RoleHeading).Level(row.heading)
				}
			})
		} else {
			spans := row.spans
			v := ui.Spans(spans).
				Key(row.key).
				Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(
							s.FontSize(pSizeMemo.Get()),
							s.LineHeight(heightMemo.Get()),
							s.TextColor(tok.Text.Primary),
						)
					}),
				).
				Selectable()
			if row.heading > 0 {
				v.Style(s.FontWeight(600)).Role(ui.RoleHeading).Level(row.heading)
			}
		}
	})
}
