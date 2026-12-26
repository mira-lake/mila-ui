package toolcall

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func resolveAvailableWidth(c *ui.Context, elSize ui.Reader[ui.Size]) float32 {
	if elSize != nil {
		if width := elSize.Get().Width; kernelbase.PosFinite32(width) {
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
	name prop.Text,
	nameWidth float32,
	hasIcon bool,
	readSummary func() string,
	status prop.Text,
	compactStatus prop.Text,
	elapsed prop.Text,
	readShowStatusPill func() bool,
	hasHeaderMetadata bool,
	readMetadataWidth func() float32,
	diffStats func() *DiffStats,
	readHasDiffStats func() bool,
	readShowFailure func() bool,
	failureText prop.Text,
) ui.Reader[*cardcore.RowPlan] {
	// Match the environment used by textmeasure even on cache hits, when
	// WidthIn cannot register those dependencies itself.
	type measurementEnv struct {
		zoom, fontSize float32
		font           string
	}
	var (
		previous measurementEnv
		cache    cardcore.RowPlanCache
		mt       textmeasure.Table
	)
	return ui.NewMemoFunc(func() *cardcore.RowPlan {
		tok := tokens.Get()
		env := measurementEnv{zoom: c.Zoom()}
		if th := c.Theme(); th != nil {
			env.font, env.fontSize = th.Font, th.FontSize
		}
		if env != previous {
			cache = cardcore.RowPlanCache{}
			previous = env
		}
		key := cardcore.RowPlanKey{
			AvailW:            availW(),
			Font:              tok.Typography.UIFont,
			MonoFont:          tok.Typography.MonoFont,
			LabelSize:         tok.Typography.Label,
			CaptionSize:       tok.Typography.Caption,
			MicroSize:         tok.Typography.Micro,
			Locale:            c.Locale(),
			Name:              prop.ReadText(name),
			NameWidth:         nameWidth,
			HasIcon:           hasIcon,
			HasSummary:        readSummary() != "",
			Status:            prop.ReadText(status),
			CompactStatus:     prop.ReadText(compactStatus),
			Elapsed:           prop.ReadText(elapsed),
			ShowStatusPill:    readShowStatusPill(),
			HasHeaderMetadata: hasHeaderMetadata,
			MetadataWidth:     readMetadataWidth(),
			HasDiffStats:      readHasDiffStats(),
			ShowFailure:       readShowFailure(),
		}
		if key.HasDiffStats && diffStats != nil {
			if ds := diffStats(); ds != nil {
				key.DiffAdded = ds.Added
				key.DiffDeleted = ds.Deleted
			}
		}
		if key.ShowFailure {
			key.FailureText = prop.ReadText(failureText)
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
