package annotation

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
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

func (s *State) ensureDiff(next *Document) {
	if s.document == nil || next == nil {
		s.diff = revisionDiff{}
		return
	}
	if s.diff.from == s.document && s.diff.to == next {
		return
	}
	old := s.document
	rows := make([]diffParagraph, 0, max(len(old.paragraphs), len(next.paragraphs)))
	emitted := make([]bool, len(old.paragraphs))
	oldCursor := 0

	emitRemoved := func(i int) {
		emitted[i] = true
		oldP := old.paragraphs[i]
		cmp, _ := textdiff.Compare(oldP.text, "", textdiff.Words)
		rows = append(rows, diffParagraph{
			key:        annotationSafeKey("ann-rem-", oldP.ID),
			heading:    oldP.Heading,
			spans:      oldP.Spans,
			comparison: cmp,
		})
	}

	for _, p := range next.paragraphs {
		if oldIdx, ok := old.index[p.ID]; ok {
			for oldCursor < oldIdx {
				if !emitted[oldCursor] {
					if _, kept := next.index[old.paragraphs[oldCursor].ID]; !kept {
						emitRemoved(oldCursor)
					}
				}
				oldCursor++
			}
			emitted[oldIdx] = true
			oldP := old.paragraphs[oldIdx]
			if oldP.text == p.text {
				rows = append(rows, diffParagraph{
					key:     annotationSafeKey("ann-same-", p.ID),
					heading: p.Heading,
					spans:   p.Spans,
				})
			} else {
				cmp, err := textdiff.Compare(oldP.text, p.text, textdiff.Words)
				if err != nil {
					rows = append(rows, diffParagraph{
						key:     annotationSafeKey("ann-same-", p.ID),
						heading: p.Heading,
						spans:   p.Spans,
					})
				} else {
					rows = append(rows, diffParagraph{
						key:        annotationSafeKey("ann-chg-", p.ID),
						heading:    p.Heading,
						comparison: cmp,
					})
				}
			}
		} else {
			cmp, _ := textdiff.Compare("", p.text, textdiff.Words)
			rows = append(rows, diffParagraph{
				key:        annotationSafeKey("ann-add-", p.ID),
				heading:    p.Heading,
				spans:      p.Spans,
				comparison: cmp,
			})
		}
	}
	for i := range old.paragraphs {
		if !emitted[i] {
			emitRemoved(i)
		}
	}
	s.diff = revisionDiff{from: old, to: next, rows: rows}
}

func renderRevisionBar(c *ui.Context, s *State, o ReaderOptions) {
	if s.diffView == "" {
		s.diffView = "document"
	}
	ui.Row(c.Key("revision-bar")).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Row(c.Key("notice")).Grow(1).MinWidth(180).Gap(8).AlignItems(ui.Start).Children(func() {
			ui.Icon(c, icons.Info()).Size(14, 14).TextColor(c.Theme().TextMuted)
			ui.Text(c, i18n.Text(c, "annotationChanged", nil)).Grow(1).MinWidth(0).FontSize(theme.TokensOf(c).Typography.Label).LineHeight(1.5).TextColor(c.Theme().TextMuted).Role(ui.RoleStatus)
		})
		segmented.Segmented(c.Key("revision-view"), &s.diffView, []segmented.SegmentOption{
			{ID: "document", Label: i18n.Text(c, "annotationViewNew", nil)},
			{ID: "diff", Label: i18n.Text(c, "annotationViewDiff", nil)},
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
		pSize := size
		if row.heading > 0 {
			pSize = size + float32(7-row.heading)*2
		}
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
