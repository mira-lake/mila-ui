// Package quotapoolexamples contains canonical, compilable Mila UI quota pool usage examples.
package quotapoolexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/x/quotapool"
)

// RailModel holds host-owned state for quota pool rail examples.
type RailModel struct {
	Rail quotapool.RailState
	Mode *ui.Signal[quotapool.DisplayMode]
}

// QuotaPool01 demonstrates a corner-badge quota pool indicator with primary and secondary cycles.
//
//mila:example QuotaPool-01
func QuotaPool01() {
	quotapool.Indicator(func() quotapool.Pool {
		return quotapool.Pool{
			ID:           "interactive-pool",
			Label:        "Subscription quota",
			Icon:         brands.OpenAI(),
			Primary:      72,
			HasSecondary: true,
			Secondary:    58,
		}
	}, quotapool.IndicatorOptions{
		Variant:     quotapool.VariantCornerBadge,
		Size:        48,
		HidePercent: false,
		Interactive: true,
	})
}

// QuotaPool02 demonstrates a submerged-logo quota pool indicator with primary and secondary cycles.
//
//mila:example QuotaPool-02
func QuotaPool02() {
	quotapool.Indicator(func() quotapool.Pool {
		return quotapool.Pool{
			ID:           "interactive-pool",
			Label:        "Subscription quota",
			Icon:         brands.Gemini(),
			Primary:      64,
			HasSecondary: true,
			Secondary:    78,
		}
	}, quotapool.IndicatorOptions{
		Variant:     quotapool.VariantSubmergedLogo,
		Size:        48,
		HidePercent: false,
		Interactive: true,
	})
}

// QuotaPool03 demonstrates a vertical quota pool rail with bottom alignment and detail popover.
//
//mila:example QuotaPool-03
func QuotaPool03(model *RailModel, pools func() []quotapool.Pool) {
	// Retain one RailModel per window; initialize model.Mode with ui.NewSignal(quotapool.DisplayUsed).
	ui.OnCleanup(model.Rail.Reset)
	quotapool.Rail(&model.Rail, pools, quotapool.RailOptions{
		Width:               quotapool.DefaultRailWidth,
		AlignBottom:         true,
		Variant:             quotapool.VariantSubmergedLogo,
		HidePercent:         true,
		OpenOnHover:         false,
		DisplayMode:         model.Mode.Get,
		OnDisplayModeChange: model.Mode.Set,
	})
}

// QuotaPool04 demonstrates placing a quota pool rail in the lower region of shell.Layout A1
// with persisted display-mode and refresh callbacks.
//
//mila:example QuotaPool-04
func QuotaPool04(model *RailModel, pools func() []quotapool.Pool, onRefresh func(quotapool.Pool)) {
	// Place the rail in the lower region of shell.Layout A1.
	// Retain one RailModel per window; initialize model.Mode with ui.NewSignal(quotapool.DisplayUsed).
	ui.OnCleanup(model.Rail.Reset)
	quotapool.Rail(&model.Rail, pools, quotapool.RailOptions{
		Width:               quotapool.DefaultRailWidth,
		AlignBottom:         true,
		Variant:             quotapool.VariantSubmergedLogo,
		HidePercent:         true,
		OpenOnHover:         false,
		DisplayMode:         model.Mode.Get,
		OnDisplayModeChange: model.Mode.Set,
		OnRefresh:           onRefresh,
	})
}
