package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/status"
)

type statusIndicatorDemo struct {
	statusIndicatorSettings
	Module statusIndicatorSettings
}

type statusIndicatorSettings struct {
	State        *ui.Signal[uint8]
	ReduceMotion *ui.Signal[bool]
}

type indicatorSpec struct {
	ID, TitleKey, DescriptionKey, Symbol string
	State                                status.State
}

var indicatorSpecs = []indicatorSpec{
	{"done", "indicatorDoneTitle", "indicatorDoneDescription", "status.Done", status.Done},
	{"pending", "indicatorPendingTitle", "indicatorPendingDescription", "status.Pending", status.Pending},
	{"running", "indicatorRunningTitle", "indicatorRunningDescription", "status.Running", status.Running},
	{"failed", "indicatorFailedTitle", "indicatorFailedDescription", "status.Failed", status.Failed},
	{"unknown", "indicatorUnknownTitle", "indicatorUnknownDescription", "status.Unknown", status.Unknown},
}

func (d *statusIndicatorSettings) detail(locale string) documentDetail {
	if d.State == nil {
		d.State = ui.NewSignal(uint8(status.Unknown))
		d.ReduceMotion = ui.NewSignal(false)
	}
	stages := []documentStage{{
		ID:    "changes",
		Title: galleryText(locale, "indicatorChangesTitle"),
		Preview: func(_ float32) {
			c := ui.Current()
			galleryWithReduced(d.ReduceMotion, func() {
				status.Indicator(func() status.State { return status.State(d.State.Get()) }, status.StatusIndicatorOptions{Label: func() string { return galleryText(c.Locale(), "indicatorSample") }})
			})
		},
		Settings: func() {
			c := ui.Current()
			button.ActionGroup().Children(func() {
				for _, spec := range indicatorSpecs {
					spec := spec
					ui.DynamicOn(func() button.Variant {
						if status.State(d.State.Get()) == spec.State {
							return button.Neutral
						}
						return button.Quiet
					}, func(v button.Variant) {
						button.Button(func() string { return galleryText(c.Locale(), spec.TitleKey) }, button.Options{Style: button.Style{
							Size:    button.Small,
							Variant: v,
						}}).OnClick(func() { d.State.Set(uint8(spec.State)) })
					})
				}
			})
			checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: func() string { return galleryText(c.Locale(), "indicatorReduceMotion") }})
		},
	}}
	for _, spec := range indicatorSpecs {
		spec := spec
		stages = append(stages, documentStage{
			ID:    spec.ID,
			Title: galleryText(locale, spec.TitleKey),
			Preview: func(_ float32) {
				status.Indicator(func() status.State { return spec.State }, status.StatusIndicatorOptions{})
			},
		})
	}
	return documentDetail{
		Stages: stages,
		Code:   compiledExample("StatusIndicator-01"),
	}
}

func (s *State) statusIndicatorDetail() documentDetail {
	d := &s.StatusIndicator.statusIndicatorSettings
	if s.Browser.ModuleStageOnly {
		d = &s.StatusIndicator.Module
	}
	return d.detail(s.locale)
}

func statusIndicatorCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 113, ID: "status-indicator", Name: galleryText("zh-Hans", "catalog_status_indicator_name"), ShortName: galleryText("zh-Hans", "catalog_status_indicator_name"),
		Purpose: galleryText("zh-Hans", "catalog_status_indicator_purpose"), NavigationGroup: "基础控件", NavigationModule: "状态与反馈", Category: "反馈与状态",
		Topic:      "status-indicator",
		Guide:      "status-indicator",
		sourceFile: "status_indicator.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.statusIndicatorDetail() },
	}
}
