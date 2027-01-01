package gallery

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/approval"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

const (
	approvalCommand = iota
	approvalFiles
	approvalResult
	approvalQuestions
)

var approvalIDs = [...]string{"request-review", "file-change-approval", "file-change-result", "pending-questions"}
var approvalCodes = [...]string{"Approval-01", "Approval-02", "Approval-03", "Approval-04"}
var approvalPrefixes = [...]string{"requestReview", "requestReviewFiles", "requestReviewResult", "requestReviewQuestions"}

type approvalOwners struct {
	detail, module, preview approvalDemo
}

type approvalDemo struct {
	state    approval.State
	decision *ui.Signal[string]
}

func approvalIndex(id string) int { return stringIndex(approvalIDs[:], id) }

func previewApproval(s *State, index int) {
	renderApprovalExample(&s.Approvals[index].preview, index, true)
}

func approvalCatalogEntry(index int) CatalogEntry {
	prefix := approvalPrefixes[index]
	name := galleryText("zh-Hans", prefix+"Name")
	return CatalogEntry{
		key: approvalIDs[index], Name: name, ShortName: name,
		PurposeKey: prefix + "Purpose", Purpose: galleryText("zh-Hans", prefix+"Purpose"),
		Category: "Mila 专用组合", Topic: "request-review", Guide: "approval",
		sourceFile: "approval.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail {
			d := &s.Approvals[index].detail
			if s.Browser.ModuleStageOnly {
				d = &s.Approvals[index].module
			}
			return documentDetail{Stages: []documentStage{{
				ID: approvalIDs[index], Title: galleryText(s.locale, prefix+"Title"),
				Preview: func(_ float32) { renderApprovalExample(d, index, false) },
			}}, Code: compiledExample(approvalCodes[index])}
		},
	}
}

func renderApprovalExample(d *approvalDemo, index int, compact bool) {
	if d.decision == nil {
		d.state.SetOpen(!compact)
		d.decision = ui.NewSignal("")
	}
	c := ui.Current()
	ui.Column().Key("approval-example").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceTight)).Children(func() {
		ui.DynamicOn(c.Locale, func(locale string) {
			o := d.options(index, locale)
			if compact {
				switch index {
				case approvalFiles:
					// The catalog description shows the proposal. A nil summary
					// would repeat the file count already shown in the name.
					o.Summary = func() string { return "" }
				case approvalResult:
					// Leave room for the file count and outcome beside the simulation label.
					o.NameWidth = 72
					o.DiffStats = func() *toolcall.DiffStats { return nil }
				}
			}
			approval.Card(&d.state, o).Key("approval-card")
		})
		if !compact && index != approvalResult {
			ui.Show(func() bool { return d.decision.Get() != "" }, func() {
				ui.Row().Key("approval-reset-row").Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
					reset := func() string { return galleryText(c.Locale(), "requestReviewReset") }
					button.Button(reset, button.Options{Style: button.Style{Variant: button.Quiet}}).
						Key("approval-reset").OnClick(func() {
						if index == approvalQuestions {
							d.state.SetAnswer(0, "")
							d.state.SetAnswer(1, "")
						}
						d.decision.Set("")
					})
				})
			})
		}
	})
}

func (d *approvalDemo) options(index int, locale string) approval.Options {
	label := func(key string, args ...map[string]any) string {
		return galleryText(locale, "requestReview"+key, args...)
	}
	if index == approvalResult {
		files := reviewFiles(label("Modify"))
		return approval.Options{
			Name:      prop.Str(label("ResultExample")),
			Files:     files,
			Summary:   prop.Str(label("Completed", map[string]any{"count": len(files)})),
			Status:    prop.Str(label("Simulated")),
			ReadOnly:  prop.True,
			Succeeded: prop.True,
			Note:      prop.Str(label("ResultNote")),
		}
	}
	answered := func() bool { return d.decision.Get() != "" }
	o := approval.Options{
		Attention: prop.Not(answered), ReadOnly: answered,
		Status: func() string {
			if answered() {
				return label(d.decision.Get())
			}
			if index == approvalQuestions {
				return label("Unanswered")
			}
			return label("Pending")
		},
	}
	if index == approvalQuestions {
		o.Name = prop.Str(label("Questions"))
		o.Summary = prop.Str(label("Export"))
		o.Questions = []approval.Question{
			{Text: label("Format"), Options: []approval.Option{{Label: "Markdown"}, {Label: "PDF"}}},
			{Text: label("ReportTitle")},
		}
		// The shortcut supplements plain Enter on the focused submit button.
		o.OnConfirmKey = func(ev ui.KeyEvent) bool { return ev.Mods == ui.Cmd }
		o.Actions = []approval.Action{{Key: "submit", Label: label("Submit"), Primary: true,
			Disabled: func() bool { return d.state.Answer(0) == "" || strings.TrimSpace(d.state.Answer(1)) == "" },
			OnClick:  func() { d.decision.Set("Answered") },
		}}
		o.Note = func() string {
			if !answered() {
				return ""
			}
			return label("LocalAnswer") + " · " + d.state.Answer(0) + " · " + d.state.Answer(1)
		}
		return o
	}
	o.Actions = []approval.Action{
		{Key: "decline", Label: label("Decline"), OnClick: func() { d.decision.Set("Declined") }},
		{Key: "accept", Label: label("Allow"), Primary: true, OnClick: func() { d.decision.Set("Allowed") }},
	}
	if index == approvalCommand {
		o.Actions[0].Menu = []approval.MenuItem{{
			Key: "decline-stop", Label: label("DeclineStop"), Danger: true,
			OnClick: func() { d.decision.Set("DeclinedStopped") },
		}}
		// A successful execution would hide the decision label behind a status dot.
		o.StatusColor = theme.Color(func(t *theme.Tokens) style.Color {
			if d.decision.Get() == "Allowed" {
				return t.Status.Success.Mark
			}
			return style.Color{}
		})
		o.Failed = func() bool { return d.decision.Get() == "Declined" || d.decision.Get() == "DeclinedStopped" }
		o.Name = prop.Str(label("Command"))
		o.Summary = prop.Str(label("Summary"))
		o.Command = &approval.Command{Text: "git status --short", CWD: "/project"}
		o.Note = prop.Str(label("CommandNote"))
	} else {
		o.Files = reviewFiles(label("Modify"))
		o.Name = prop.Str(label("Files", map[string]any{"count": len(o.Files)}))
		o.Summary = prop.Str(label("Proposal"))
		pending := label("FilesPending")
		o.CompactStatus = func() string {
			if answered() {
				return ""
			}
			return pending
		}
		o.Note = prop.Str(label("Scope"))
	}
	return o
}

func reviewFiles(kind string) []approval.File {
	replaceLine := func(path, before, after string) approval.File {
		patch := editor.DiffPatch(path, path, before, after)
		return approval.File{Name: path, Kind: kind, Text: after, Added: 1, Deleted: 1, Patch: &patch}
	}
	return []approval.File{
		replaceLine("config/export.toml", "format = \"pdf\"\n", "format = \"markdown\"\n"),
		replaceLine("docs/export.md", "Default format: PDF\n", "Default format: Markdown\n"),
	}
}
