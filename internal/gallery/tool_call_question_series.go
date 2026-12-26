package gallery

import (
	"github.com/egoist/mygo/ui"
)

func releaseQuestionMaterial(locale string) inventoryMaterial {
	text := func(key string) string { return galleryText(locale, key) }
	return inventoryMaterial{
		Event:   "release-notes-questions",
		Summary: text("callAskSeriesName"),
		question: &recordedQuestion{
			ResponseCapability: "live",
			IsBlocking:         true,
			prompts: []questionPrompt{
				{
					id: "audience", text: text("callAskSeriesAudience"),
					options: []questionOption{
						{ID: "customers", Label: text("callAskSeriesCustomers"), Description: text("callAskSeriesCustomersDetail")},
						{ID: "team", Label: text("callAskSeriesTeam"), Description: text("callAskSeriesTeamDetail")},
					},
				},
				{
					id: "sections", text: text("callAskSeriesSections"), multi: true,
					options: []questionOption{
						{ID: "features", Label: text("callAskSeriesFeatures"), Description: text("callAskSeriesFeaturesDetail")},
						{ID: "fixes", Label: text("callAskSeriesFixes"), Description: text("callAskSeriesFixesDetail")},
						{ID: "upgrade", Label: text("callAskSeriesUpgrade"), Description: text("callAskSeriesUpgradeDetail")},
					},
				},
				{id: "note", text: text("callAskSeriesNote"), allowWriteIn: true},
			},
		},
	}
}

func (d *toolCallDemo) renderQuestionSeries(width float32, frame toolReplayFrame) {
	c := ui.Current()
	if d.questionSeries.phase == questionHistory {
		d.questionSeries.phase = questionPending
	}
	ui.DynamicOn(c.Locale, func(locale string) {
		m := releaseQuestionMaterial(locale)
		d.questionSeries.render(width, &m, &d.iconSettings, frame)
	})
}
