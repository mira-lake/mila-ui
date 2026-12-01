package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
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
	phaseCode    [5]string
}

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

func (s *State) statusIndicatorSections() []documentSection {
	d := &s.StatusIndicator
	sections := []documentSection{{ID: "changes", Title: galleryText(s.locale, "indicatorChangesTitle"), Body: func(c *ui.Context, width float32) {
		label := galleryText(c.Locale(), "indicatorSample")
		symbol := "status.StatusUnknown"
		for _, spec := range indicatorSpecs {
			if spec.State == d.State {
				symbol = spec.Symbol
			}
		}
		if !s.Browser.ModuleStageOnly {
			ui.Text(c, galleryText(c.Locale(), "indicatorChangesDescription")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.6).TextColor(c.Theme().TextMuted)
		}
		currentCode := d.code.get(statusIndicatorCodeKey{language: c.Locale(), state: d.State, reduceMotion: d.ReduceMotion}, func() string {
			return indicatorCode(symbol, label, d.ReduceMotion)
		})
		s.documentExample(c, documentExampleOptions{ID: "changes", Label: galleryText(c.Locale(), "indicatorChangesTitle"), Code: currentCode, Preview: func() {
			c.Key("current")
			status.StatusIndicator(c, status.StatusIndicatorOptions{State: d.State, Label: label, ReduceMotion: d.ReduceMotion})
		}, Settings: func() {
			button.ActionGroup(c).Children(func() {
				for _, spec := range indicatorSpecs {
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
		}})
	}}}
	for i, spec := range indicatorSpecs {
		sections = append(sections, documentSection{ID: spec.ID, Title: galleryText(s.locale, spec.TitleKey), Body: func(c *ui.Context, width float32) {
			if d.phaseCode[i] == "" {
				d.phaseCode[i] = indicatorCode(spec.Symbol, "", false)
			}
			if !s.Browser.ModuleStageOnly {
				ui.Text(c, galleryText(c.Locale(), spec.DescriptionKey)).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.6).TextColor(c.Theme().TextMuted)
			}
			s.documentExample(c, documentExampleOptions{ID: spec.ID, Label: galleryText(c.Locale(), spec.TitleKey), Code: d.phaseCode[i], Preview: func() {
				status.StatusIndicator(c, status.StatusIndicatorOptions{State: spec.State})
			}})
		}})
	}
	return append(sections, documentSection{ID: "contract", Title: galleryText(s.locale, "indicatorContractTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, galleryText(c.Locale(), "indicatorContract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
	}})
}

func statusIndicatorCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 113, ID: "status-indicator", Name: galleryText("zh-Hans", "catalog_status_indicator_name"), ShortName: galleryText("zh-Hans", "catalog_status_indicator_name"),
		Purpose: galleryText("zh-Hans", "catalog_status_indicator_purpose"), NavigationGroup: "基础控件", NavigationModule: "状态与反馈", Category: "反馈与状态",
		Topic:      "status-indicator",
		sourceFile: "status_indicator.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.statusIndicatorSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.statusIndicatorSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
