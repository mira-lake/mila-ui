package gallery

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/approval"
)

type approvalDemo struct {
	state    approval.State
	decision *ui.Signal[string]
}

func (d *approvalDemo) ensure(open bool) {
	if d.decision != nil {
		return
	}
	d.state.SetOpen(open)
	d.decision = ui.NewSignal("")
}

func (s *State) approvalOwner() *approvalDemo {
	if s.Browser.ModuleStageOnly {
		return &s.Approvals[2]
	}
	return &s.Approvals[0]
}

func approvalCatalogEntry() CatalogEntry {
	name := galleryText("zh-Hans", "requestReviewName")
	return CatalogEntry{
		Index: 850, ID: "request-review", Name: name, ShortName: name,
		PurposeKey: "requestReviewPurpose", Purpose: galleryText("zh-Hans", "requestReviewPurpose"),
		Category: "Mila 专用组合", Topic: "request-review", Guide: "approval",
		sourceFile: "approval.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail {
			d := s.approvalOwner()
			return documentDetail{Stages: []documentStage{{
				ID: "command", Title: galleryText(s.locale, "requestReviewTitle"),
				Preview: func(_ float32) {
					renderApprovalExample(d, false)
				},
			}}, Code: compiledExample("Approval-01")}
		},
	}
}

func renderApprovalExample(d *approvalDemo, compact bool) {
	d.ensure(!compact)
	c := ui.Current()
	answered := func() bool { return d.decision.Get() != "" }
	allowed := func() bool { return d.decision.Get() == "Allowed" }
	declined := func() bool { return d.decision.Get() == "Declined" }

	ui.Column().Key("approval-example").Style(
		style.Width(style.Fill),
		style.MinWidth(0),
		style.Gap(theme.SpaceTight),
	).Children(func() {
		ui.DynamicOn(c.Locale, func(locale string) {
			label := func(key string) string { return galleryText(locale, "requestReview"+key) }
			approval.Card(&d.state, approval.Options{
				Name:      prop.Str(label("Command")),
				Summary:   prop.Str(label("Summary")),
				Command:   &approval.Command{Text: "git status --short", CWD: "/project"},
				Attention: prop.Not(answered),
				Succeeded: allowed,
				Failed:    declined,
				ReadOnly:  answered,
				Status: func() string {
					if answered() {
						return label(d.decision.Get())
					}
					return label("Pending")
				},
				Actions: []approval.Action{
					{Key: "decline", Label: label("Decline"), OnClick: func() { d.decision.Set("Declined") }},
					{Key: "accept", Label: label("Allow"), Primary: true, OnClick: func() { d.decision.Set("Allowed") }},
				},
			}).Key("approval-card")
		})
		if !compact {
			ui.Show(answered, func() {
				ui.Row().Key("approval-reset-row").Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
					button.Button(func() string {
						return galleryText(c.Locale(), "requestReviewReset")
					}, button.Options{
						Style: button.Style{Variant: button.Quiet},
					}).Key("approval-reset").OnClick(func() { d.decision.Set("") })
				})
			})
		}
	})
}
