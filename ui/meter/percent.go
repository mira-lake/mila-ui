package meter

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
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
	return contextPercentTone(theme.TokensFor(c.Theme()), ratio, known).Text
}

func contextPercentRatio(v ContextSnapshot) (float64, bool) {
	ratio, known := ContextRatio(v)
	return ratio, known && contextFinite(ratio*100)
}

func contextPercentTone(tok theme.Tokens, ratio float64, known bool) theme.Tone {
	if !known {
		return tok.Status.Neutral
	}
	if ratio >= .9 {
		return tok.Status.Danger
	}
	if ratio >= .7 {
		return tok.Status.Warning
	}
	return tok.Status.Success
}

func contextPercentText(c *ui.Context, v ContextSnapshot, ratio float64, known bool) string {
	if !known {
		return i18n.Text(c, "usageUnknownValue", nil)
	}
	if v.Percent != "" {
		return v.Percent
	}
	return fmt.Sprintf("%.1f%%", ratio*100)
}

// ContextPercent is the reusable, unboxed context occupancy reading. Used and
// Window determine its tone; a supplied Percent preserves host formatting for
// those same observations, otherwise it uses one decimal place. Unknown is a
// neutral dash and overflow remains above 100%. FontSize and FontWeight can be
// adjusted on the returned native element to express local visual hierarchy.
func ContextPercent(c *ui.Context, v ContextSnapshot) ui.Element {
	return contextPercent(c, v, !c.Preferences().ReduceMotion)
}

func contextPercent(c *ui.Context, v ContextSnapshot, animate bool) ui.Element {
	ratio, known := contextPercentRatio(v)
	val := math.NaN()
	if known {
		val = ratio
	}
	return motion.NumericText(c, contextPercentText(c, v, ratio, known), val, motion.NumericOptions{
		Tempo:        motion.NumericMetric,
		ReduceMotion: !animate,
	}).FontSize(theme.FontBody).FontWeight(500).TextColor(contextPercentTone(theme.TokensFor(c.Theme()), ratio, known).Text)
}
