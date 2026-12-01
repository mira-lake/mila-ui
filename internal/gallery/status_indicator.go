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
	State        status.State
	ReduceMotion bool
	code         exampleCodeCache[statusIndicatorCodeKey]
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
	return fmt.Sprintf(`c.Key("task-status") // stable per task and window
status.StatusIndicator(c, status.StatusIndicatorOptions{
    State: %s,
    Label: %q,
    ReduceMotion: %t,
})`, symbol, label, reduced)
}

func (s *State) statusIndicatorDetail() documentDetail {
	d := &s.StatusIndicator
	stages := []documentStage{{
		ID:    "changes",
		Title: galleryText(s.locale, "indicatorChangesTitle"),
		Preview: func(c *ui.Context, _ float32) {
			c.Key("current")
			status.StatusIndicator(c, status.StatusIndicatorOptions{State: d.State, Label: galleryText(c.Locale(), "indicatorSample"), ReduceMotion: d.ReduceMotion})
		},
		Settings: func(c *ui.Context) {
			button.ActionGroup(c).Children(func() {
				for _, spec := range indicatorSpecs {
					spec := spec
					variant := button.Quiet
					if d.State == spec.State {
						variant = button.Neutral
					}
					c.Key(spec.ID)
					button.Button(c, galleryText(c.Locale(), spec.TitleKey), button.Options{Style: button.Style{Variant: variant, Size: button.Small, ReduceMotion: true}}).
						OnClick(func() { d.State = spec.State })
				}
			})
			checkbox.Checkbox(c, &d.ReduceMotion, checkbox.Options{Label: galleryText(c.Locale(), "indicatorReduceMotion")})
		},
	}}
	for _, spec := range indicatorSpecs {
		spec := spec
		stages = append(stages, documentStage{
			ID:    spec.ID,
			Title: galleryText(s.locale, spec.TitleKey),
			Preview: func(c *ui.Context, _ float32) {
				status.StatusIndicator(c, status.StatusIndicatorOptions{State: spec.State})
			},
		})
	}
	locale := s.locale
	return documentDetail{
		Stages: stages,
		BuildCode: func() string {
			return d.code.get(statusIndicatorCodeKey{language: locale, state: d.State, reduceMotion: d.ReduceMotion}, func() string {
				if statusIndicatorCodeFormatObserver != nil {
					statusIndicatorCodeFormatObserver()
				}
				symbol := "status.StatusUnknown"
				for _, spec := range indicatorSpecs {
					if spec.State == d.State {
						symbol = spec.Symbol
					}
				}
				var b strings.Builder
				b.WriteString("// Current task status\n")
				b.WriteString(indicatorCode(symbol, galleryText(locale, "indicatorSample"), d.ReduceMotion))
				b.WriteString("\n\n// All task status phases")
				for _, spec := range indicatorSpecs {
					fmt.Fprintf(&b, "\nc.Key(%q)\nstatus.StatusIndicator(c, status.StatusIndicatorOptions{State: %s})", "task-"+spec.ID, spec.Symbol)
				}
				return b.String()
			})
		},
	}
}

func statusIndicatorCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 113, ID: "status-indicator", Name: galleryText("zh-Hans", "catalog_status_indicator_name"), ShortName: galleryText("zh-Hans", "catalog_status_indicator_name"),
		Purpose: galleryText("zh-Hans", "catalog_status_indicator_purpose"), NavigationGroup: "基础控件", NavigationModule: "状态与反馈", Category: "反馈与状态",
		Topic:      "status-indicator",
		Guide:      "status-indicator",
		sourceFile: "status_indicator.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.statusIndicatorDetail() },
		render: func(s *State, c *ui.Context, d demoSize) {
			s.renderDocumentDetail(c, s.statusIndicatorDetail(), d.ContentWidth)
		},
	}
}
