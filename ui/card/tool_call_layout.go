package card

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func resolveAvailableWidth(c *ui.Context, elSize ui.Reader[ui.Size]) float32 {
	if elSize != nil {
		if width := elSize.Get().Width; cardcore.IsValidWidth(width) {
			return width
		}
	}
	// Subscribe to the window only until the row has a usable measurement.
	return cardcore.ResolveAvailableWidth(0, c.Size().Get().Width)
}

func makeRowPlanMemo(
	c *ui.Context,
	tokens ui.Reader[*theme.Tokens],
	availW func() float32,
	readName func() string,
	readNameWidth func() float32,
	readIcon func() *ui.SVG,
	readSummary func() string,
	readStatus func() string,
	readCompactStatus func() string,
	readElapsed func() string,
	readShowStatusPill func() bool,
	readHasHeaderMetadata func() bool,
	readMetadataWidth func() float32,
	readDiffStats func() (ToolCallDiffStats, bool),
	readHasDiffStats func() bool,
	readShowFailure func() bool,
	readFailureText func() string,
) ui.Reader[*cardcore.RowPlan] {
	var (
		cache cardcore.RowPlanCache
		mt    textmeasure.Table
	)
	return ui.NewMemoFunc(func() *cardcore.RowPlan {
		tok := tokens.Get()
		key := cardcore.RowPlanKey{
			AvailW:            availW(),
			Font:              tok.Typography.UIFont,
			MonoFont:          tok.Typography.MonoFont,
			LabelSize:         tok.Typography.Label,
			CaptionSize:       tok.Typography.Caption,
			MicroSize:         tok.Typography.Micro,
			Locale:            c.Locale(),
			Name:              readName(),
			NameWidth:         readNameWidth(),
			HasIcon:           readIcon() != nil,
			HasSummary:        readSummary() != "",
			Status:            readStatus(),
			CompactStatus:     readCompactStatus(),
			Elapsed:           readElapsed(),
			ShowStatusPill:    readShowStatusPill(),
			HasHeaderMetadata: readHasHeaderMetadata(),
			MetadataWidth:     readMetadataWidth(),
			HasDiffStats:      readHasDiffStats(),
			ShowFailure:       readShowFailure(),
		}
		if key.HasDiffStats {
			if ds, ok := readDiffStats(); ok {
				key.DiffAdded = ds.Added
				key.DiffDeleted = ds.Deleted
			}
		}
		if key.ShowFailure {
			key.FailureText = readFailureText()
		}
		if plan, ok := cache.Lookup(key); ok {
			return &plan
		}
		plan := cardcore.PlanRowLayout(key, func(span cardcore.TextSpan) float32 {
			return textmeasure.WidthIn(c, &mt, span.Text, span.Font, span.Size, s.Weight(span.Weight), span.Features)
		})
		cache.Store(key, plan)
		return &plan
	}, func(a, b *cardcore.RowPlan) bool { return *a == *b })
}
