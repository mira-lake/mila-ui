package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/status"
)

type statusIndicatorCodeKey struct {
	language     string
	state        status.State
	reduceMotion bool
}

type statusIndicatorDemo struct {
	statusIndicatorSettings
	Module statusIndicatorSettings
}

type statusIndicatorSettings struct {
	State        *ui.Signal[uint8]
	ReduceMotion *ui.Signal[bool]
	code         exampleCodeCache
}

var statusIndicatorCodeFormatObserver func()

type indicatorSpec struct {
	ID, TitleKey, DescriptionKey, Symbol string
	State                                status.State
}

var indicatorSpecs = []indicatorSpec{
	{"done", "indicatorDoneTitle", "indicatorDoneDescription", "status.StatusDone", status.StatusDone},
	{"pending", "indicatorPendingTitle", "indicatorPendingDescription", "status.StatusPending", status.StatusPending},
	{"running", "indicatorRunningTitle", "indicatorRunningDescription", "status.StatusRunning", status.StatusRunning},
	{"failed", "indicatorFailedTitle", "indicatorFailedDescription", "status.StatusFailed", status.StatusFailed},
	{"unknown", "indicatorUnknownTitle", "indicatorUnknownDescription", "status.StatusUnknown", status.StatusUnknown},
}

func indicatorCode(symbol, label string, reduced bool) string {
	return fmt.Sprintf(`status.StatusIndicator(status.StatusIndicatorOptions{
    State: %s,
    Label: %q,
    ReduceMotion: %t,
})`, symbol, label, reduced)
}

func (d *statusIndicatorSettings) detail(locale string) documentDetail {
	if d.State == nil {
		d.State = ui.NewSignal(uint8(status.StatusUnknown))
		d.ReduceMotion = ui.NewSignal(false)
	}
	stages := []documentStage{{
		ID:    "changes",
		Title: galleryText(locale, "indicatorChangesTitle"),
		Preview: func(_ float32) {
			c := ui.Current()
			status.StatusIndicator(status.StatusIndicatorOptions{StateFunc: func() status.State { return status.State(d.State.Get()) }, Label: galleryText(c.Locale(), "indicatorSample"), ReduceMotionFunc: d.ReduceMotion.Get})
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
						button.Button(galleryText(c.Locale(), spec.TitleKey), button.Options{Style: button.Style{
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
		stages = append(stages, documentStage{
			ID:    spec.ID,
			Title: galleryText(locale, spec.TitleKey),
			Preview: func(_ float32) {
				status.StatusIndicator(status.StatusIndicatorOptions{State: spec.State})
			},
		})
	}
	return documentDetail{
		Stages: stages,
		BuildCode: func() string {
			key := statusIndicatorCodeKey{language: locale, state: status.State(d.State.Get()), reduceMotion: d.ReduceMotion.Get()}
			if d.code.matches(key) {
				return d.code.text
			}
			return d.code.build(key, func() string {
				if statusIndicatorCodeFormatObserver != nil {
					statusIndicatorCodeFormatObserver()
				}
				symbol := "status.StatusUnknown"
				for _, spec := range indicatorSpecs {
					if spec.State == key.state {
						symbol = spec.Symbol
					}
				}
				var b strings.Builder
				b.WriteString("// Current task status\n")
				b.WriteString(indicatorCode(symbol, galleryText(key.language, "indicatorSample"), key.reduceMotion))
				b.WriteString("\n\n// All task status phases")
				for _, spec := range indicatorSpecs {
					fmt.Fprintf(&b, "\nstatus.StatusIndicator(status.StatusIndicatorOptions{State: %s})", spec.Symbol)
				}
				return b.String()
			})
		},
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
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.statusIndicatorDetail(), d.ContentWidth)
		},
	}
}
