package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/approval"
)

func approvalCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index: 850, ID: "request-review", Name: "审批卡片", ShortName: "审批卡片",
		PurposeKey: "requestReviewPurpose", Purpose: galleryText("zh-Hans", "requestReviewPurpose"),
		Category: "Mila 专用组合", Topic: "request-review", Guide: "approval",
		sourceFile: "approval.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail {
			return documentDetail{Stages: []documentStage{{
				ID: "command", Title: galleryText(s.locale, "requestReviewTitle"),
				Preview: func(_ float32) {
					s.showApprovalExample(false)
				},
			}}, Code: compiledExample("Approval-01")}
		},
	}
}

func (s *State) showApprovalExample(compact bool) {
	label := func(key string) string { return galleryText(s.locale, "requestReview"+key) }
	var state approval.State
	state.SetOpen(!compact)
	decision := ui.NewSignal("")
	answered := func() bool { return decision.Get() != "" }
	approval.Card(&state, approval.Options{
		Name: prop.Str(label("Command")), Summary: prop.Str(label("Summary")),
		Command:   &approval.Command{Text: "git status --short", CWD: "/project"},
		Attention: prop.Not(answered), ReadOnly: answered,
		Status: func() string {
			if answered() {
				return label(decision.Get())
			}
			return label("Pending")
		},
		Actions: []approval.Action{
			{Key: "decline", Label: label("Decline"), OnClick: func() { decision.Set("Declined") }},
			{Key: "accept", Label: label("Allow"), Primary: true, OnClick: func() { decision.Set("Allowed") }},
		},
	})
	ui.Show(answered, func() {
		button.Button(label("Reset"), button.Options{Style: button.Style{Variant: button.Quiet}}).OnClick(func() { decision.Set("") })
	})
}
