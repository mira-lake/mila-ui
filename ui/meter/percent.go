package meter

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ContextPercentColor returns the shared context occupancy tone: below 70% is
// Success, 70% to below 90% is Warning, and 90% or above is Danger. Invalid or
// unknown observations use TextMuted. These are presentation bands, independent
// of a host's compaction threshold or execution policy.
func ContextPercentColor(c *ui.Context, v ContextSnapshot) ui.Color {
	ratio, known := contextPercentRatio(v)
	return contextPercentTone(c, ratio, known)
}

func contextPercentRatio(v ContextSnapshot) (float64, bool) {
	ratio, known := ContextRatio(v)
	return ratio, known && contextFinite(ratio*100)
}

func contextPercentTone(c *ui.Context, ratio float64, known bool) ui.Color {
	if !known {
		return c.Theme().TextMuted
	}
	if ratio >= .9 {
		return c.Theme().Danger
	}
	if ratio >= .7 {
		return c.Theme().Warning
	}
	return c.Theme().Success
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

type contextPercentLocal struct {
	ratio       float64
	known, down bool
}

// ContextPercent is the reusable, unboxed context occupancy reading. Used and
// Window determine its tone; a supplied Percent preserves host formatting for
// those same observations, otherwise it uses one decimal place. Unknown is a
// neutral dash and overflow remains above 100%. FontSize and FontWeight can be
// adjusted on the returned native element to express local visual hierarchy.
func ContextPercent(c *ui.Context, v ContextSnapshot) ui.Element {
	return contextPercent(c, v, true)
}

func contextPercent(c *ui.Context, v ContextSnapshot, animate bool) ui.Element {
	ratio, known := contextPercentRatio(v)
	e := ui.Text(c, contextPercentText(c, v, ratio, known)).FontSize(theme.FontBody).FontWeight(500).
		FontFeatures("tnum").TextColor(contextPercentTone(c, ratio, known))
	if !animate {
		return e
	}
	s := ui.Local(e, "context-percent", func() contextPercentLocal { return contextPercentLocal{} })
	if known && (!s.known || s.ratio != ratio) {
		s.down = s.known && ratio < s.ratio
		s.ratio = ratio
	}
	s.known = known
	return e.ContentTransition(ui.ContentTransition{Numeric: true, Down: s.down})
}
