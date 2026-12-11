package meter

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ContextPercentColor returns the shared context occupancy tone: below 70% is
// Success, 70% to below 90% is Warning, and 90% or above is Danger. Invalid or
// unknown observations use neutral status ink. These are presentation bands, independent
// of a host's compaction threshold or execution policy.
func ContextPercentColor(c *ui.Context, v ContextSnapshot) ui.Color {
	ratio, known := contextPercentRatio(v)
	return contextPercentTone(theme.TokensOf(c), ratio, known).Text
}

func contextPercentRatio(v ContextSnapshot) (float64, bool) {
	return metercore.ContextPercentRatio(toCoreAmount(v.Used), toCoreAmount(v.Window))
}

func contextPercentTone(tok theme.Tokens, ratio float64, known bool) theme.Tone {
	return occupancyTone(tok, metercore.ClassifyOccupancy(ratio, known))
}

func occupancyTone(tok theme.Tokens, severity metercore.OccupancySeverity) theme.Tone {
	switch severity {
	case metercore.OccupancyDanger:
		return tok.Status.Danger
	case metercore.OccupancyWarning:
		return tok.Status.Warning
	case metercore.OccupancyNormal:
		return tok.Status.Success
	default:
		return tok.Status.Neutral
	}
}

func contextPercentText(c *ui.Context, v ContextSnapshot, ratio float64, known bool) string {
	return metercore.FormatOccupancyPercent(ratio, known, v.Percent, i18n.Text(c, "usageUnknownValue", nil))
}

// ContextPercent is the reusable, unboxed context occupancy reading. Used and
// Window determine its tone; a supplied Percent preserves host formatting for
// those same observations, otherwise it uses one decimal place. Unknown is a
// neutral dash and overflow remains above 100%. FontSize and FontWeight can be
// adjusted on the returned native element to express local visual hierarchy.
func ContextPercent(c *ui.Context, v ContextSnapshot) ui.Element {
	return contextPercent(c, v, !motion.Reduced(c, false) && c.WindowActive())
}

func contextPercent(c *ui.Context, v ContextSnapshot, animate bool) ui.Element {
	tok := theme.TokensOf(c)
	ratio, known := contextPercentRatio(v)
	val := math.NaN()
	if known {
		val = ratio
	}
	return metricText(c, contextPercentText(c, v, ratio, known), val, !animate).
		FontSize(tok.Typography.Body).FontWeight(500).TextColor(contextPercentTone(tok, ratio, known).Text)
}
