package annotation

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/annotationcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/textdiff"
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

func (s *State) ensureDiff(next *Document) {
	if s.doc == nil || next == nil {
		s.diff = revisionDiff{}
		return
	}
	if s.diff.from == s.doc && s.diff.to == next {
		return
	}
	old := s.doc
	aligned := annotationcore.AlignRevision(old.coreDoc(), next.coreDoc(), s.diffScratch)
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
	s.diffScratch = aligned[:0]
	s.diff = revisionDiff{from: old, to: next, rows: rows}
}

func renderRevisionBar(c *ui.Context, s *State, o ReaderOptions) {
	ui.Row(c.Key("revision-bar")).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Gap(8).Children(func() {
		sourceChangedNotice(c.Key("notice")).Grow(1).MinWidth(180)
		segmented.Segmented(c.Key("revision-view"), s.core.DiffViewModePtr(), []segmented.SegmentOption{
			{ID: annotationcore.DiffViewDocument, Label: i18n.Text(c, "annotationViewNew", nil)},
			{ID: annotationcore.DiffViewDiff, Label: i18n.Text(c, "annotationViewDiff", nil)},
		}, segmented.Options{
			Label:        i18n.Text(c, "annotationViewMode", nil),
			Size:         button.Small,
			ReduceMotion: o.ReduceMotion,
		})
	})
}

func renderRevisionDiff(c *ui.Context, s *State, d *Document, size, lineHeight float32) {
	s.ensureDiff(d)
	for _, row := range s.diff.rows {
		pSize := annotationcore.HeadingFontSize(size, row.heading)
		if row.comparison != nil {
			v := textdiff.View(c.Key(row.key), row.comparison, textdiff.Options{FontSize: pSize, LineHeight: lineHeight})
			if row.heading > 0 {
				v.FontWeight(600).Role(ui.RoleHeading).Level(row.heading)
			}
		} else {
			v := ui.RichText(c.Key(row.key), row.spans...).FillWidth().MinWidth(0).FontSize(pSize).LineHeight(lineHeight).Selectable()
			if row.heading > 0 {
				v.FontWeight(600).Role(ui.RoleHeading).Level(row.heading)
			}
		}
	}
}
