package annotation

import (
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/annotationcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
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
		Tone: surface.BannerNeutral,
		MessageFunc: func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "annotationChanged", nil)
		},
		Borderless: true,
		Wrap:       true,
		Role:       ui.RoleStatus,
	}).Style(s.Width(s.Fill), s.MinWidth(0))
}

func sameSegmentOptions(a, b []segmented.SegmentOption) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ID != b[i].ID || a[i].Label != b[i].Label {
			return false
		}
	}
	return true
}

func renderRevisionBar(c *ui.Context, st *State, reducedMemo *ui.Memo[bool]) {
	diffSig := st.diffViewSignal()
	segOpts := ui.NewMemoFunc(func() []segmented.SegmentOption {
		loc := i18n.ResolveLocaleIn(c)
		return []segmented.SegmentOption{
			{ID: annotationcore.DiffViewDocument, Label: i18n.TextFor(loc, "annotationViewNew", nil)},
			{ID: annotationcore.DiffViewDiff, Label: i18n.TextFor(loc, "annotationViewDiff", nil)},
		}
	}, sameSegmentOptions)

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
				LabelFunc: func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "annotationViewMode", nil)
				},
				Size:             theme.ControlSmall,
				ReduceMotionFunc: reducedMemo.Get,
				OnChange: func(mode string) {
					st.setDiffView(mode)
				},
			}).Key("revision-view")
		})
}

type diffRowKey keyutil.Indexed

// String returns the compact key shown in the automation tree.
func (k diffRowKey) String() string {
	return keyutil.HashKey("annotation-diff-", k.ID, strconv.Itoa(k.Index))
}

func renderRevisionDiff(
	st *State,
	docMemo *ui.Memo[*Document],
	versionSig *ui.Signal[uint64],
	sizeMemo *ui.Memo[float32],
	heightMemo *ui.Memo[float32],
	tokens ui.Reader[*theme.Tokens],
) {
	rowsMemo := ui.NewMemoFunc(func() []diffParagraph {
		_ = versionSig.Get()
		d := docMemo.Get()
		if d == nil {
			return nil
		}
		return st.ensureDiff(d)
	}, nil)

	keysMemo := ui.NewMemoFunc(func() []keyutil.Indexed {
		rows := rowsMemo.Get()
		out := make([]keyutil.Indexed, len(rows))
		for i, r := range rows {
			out[i] = keyutil.Indexed{ID: r.key, Index: i}
		}
		return out
	}, slices.Equal)

	ui.For(keysMemo, func(k keyutil.Indexed) diffRowKey { return diffRowKey(k) }, func(k keyutil.Indexed) {
		rows := rowsMemo.Peek()
		if k.Index >= len(rows) {
			return
		}
		row := rows[k.Index]
		pSizeMemo := ui.NewMemo(func() float32 {
			return annotationcore.HeadingFontSize(sizeMemo.Get(), row.heading)
		})
		if row.comparison != nil {
			v := textdiff.View(row.comparison, textdiff.Options{
				FontSizeReader:   pSizeMemo,
				LineHeightReader: heightMemo,
			}).Key(row.key)
			if row.heading > 0 {
				v.Style(s.FontWeight(600)).Role(ui.RoleHeading).Level(row.heading)
			}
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
