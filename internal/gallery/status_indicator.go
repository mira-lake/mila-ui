package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type statusIndicatorCodeKey struct {
	language     string
	state        mila.StatusState
	reduceMotion bool
}

type statusIndicatorDemo struct {
	State        mila.StatusState
	ReduceMotion bool
	code         exampleCodeCache[statusIndicatorCodeKey]
	phaseCode    [5]string
}

type indicatorSpec struct {
	ID, TitleKey, DescriptionKey, Symbol string
	State                                mila.StatusState
}

var indicatorSpecs = []indicatorSpec{
	{"done", "indicatorDoneTitle", "indicatorDoneDescription", "mila.StatusDone", mila.StatusDone},
	{"pending", "indicatorPendingTitle", "indicatorPendingDescription", "mila.StatusPending", mila.StatusPending},
	{"running", "indicatorRunningTitle", "indicatorRunningDescription", "mila.StatusRunning", mila.StatusRunning},
	{"failed", "indicatorFailedTitle", "indicatorFailedDescription", "mila.StatusFailed", mila.StatusFailed},
	{"unknown", "indicatorUnknownTitle", "indicatorUnknownDescription", "mila.StatusUnknown", mila.StatusUnknown},
}

func indicatorCode(symbol, label string, reduced bool) string {
	return fmt.Sprintf(`c.Key("task-status") // stable per task and window
mila.StatusIndicator(c, mila.StatusIndicatorOptions{
    State: %s,
    Label: %q,
    ReduceMotion: %t,
})`, symbol, label, reduced)
}

func (s *State) statusIndicatorSections() []documentSection {
	d := &s.StatusIndicator
	sections := []documentSection{{ID: "changes", Title: galleryText(s.locale, "indicatorChangesTitle"), Body: func(c *ui.Context, width float32) {
		label := galleryText(c.Locale(), "indicatorSample")
		symbol := "mila.StatusUnknown"
		for _, spec := range indicatorSpecs {
			if spec.State == d.State {
				symbol = spec.Symbol
			}
		}
		if !s.Browser.ModuleStageOnly {
			ui.Text(c, galleryText(c.Locale(), "indicatorChangesDescription")).FontSize(mila.FontBody).LineHeight(1.6).TextColor(c.Theme().TextMuted)
		}
		currentCode := d.code.get(statusIndicatorCodeKey{language: c.Locale(), state: d.State, reduceMotion: d.ReduceMotion}, func() string {
			return indicatorCode(symbol, label, d.ReduceMotion)
		})
		s.documentExample(c, documentExampleOptions{ID: "changes", Label: galleryText(c.Locale(), "indicatorChangesTitle"), Code: currentCode, Preview: func() {
			c.Key("current")
			mila.StatusIndicator(c, mila.StatusIndicatorOptions{State: d.State, Label: label, ReduceMotion: d.ReduceMotion})
		}, Settings: func() {
			mila.ActionGroup(c).Children(func() {
				for _, spec := range indicatorSpecs {
					variant := mila.Quiet
					if d.State == spec.State {
						variant = mila.Neutral
					}
					c.Key(spec.ID)
					mila.Button(c, galleryText(c.Locale(), spec.TitleKey), mila.ButtonOptions{Style: mila.ButtonStyle{Variant: variant, Size: mila.Small, ReduceMotion: true}}).
						OnClick(func() { d.State = spec.State })
				}
			})
			mila.Checkbox(c, &d.ReduceMotion, mila.CheckboxOptions{Label: galleryText(c.Locale(), "indicatorReduceMotion")})
		}})
	}}}
	for i, spec := range indicatorSpecs {
		sections = append(sections, documentSection{ID: spec.ID, Title: galleryText(s.locale, spec.TitleKey), Body: func(c *ui.Context, width float32) {
			if d.phaseCode[i] == "" {
				d.phaseCode[i] = indicatorCode(spec.Symbol, "", false)
			}
			if !s.Browser.ModuleStageOnly {
				ui.Text(c, galleryText(c.Locale(), spec.DescriptionKey)).FontSize(mila.FontBody).LineHeight(1.6).TextColor(c.Theme().TextMuted)
			}
			s.documentExample(c, documentExampleOptions{ID: spec.ID, Label: galleryText(c.Locale(), spec.TitleKey), Code: d.phaseCode[i], Preview: func() {
				mila.StatusIndicator(c, mila.StatusIndicatorOptions{State: spec.State})
			}})
		}})
	}
	return append(sections, documentSection{ID: "contract", Title: galleryText(s.locale, "indicatorContractTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, galleryText(c.Locale(), "indicatorContract")).FontSize(mila.FontBody).LineHeight(1.7)
	}})
}

func statusIndicatorCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 113, ID: "status-indicator", Name: galleryText("zh-Hans", "catalog_status_indicator_name"), ShortName: galleryText("zh-Hans", "catalog_status_indicator_name"),
		Purpose: galleryText("zh-Hans", "catalog_status_indicator_purpose"), NavigationGroup: "基础控件", NavigationModule: "状态与反馈", Category: "反馈与状态",
		Doc: "docs/status-indicator.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.statusIndicatorSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.statusIndicatorSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(mila.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
