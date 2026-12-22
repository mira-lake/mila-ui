package approvalexamples

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/approval"
)

// Approval01 previews a local choice without executing the displayed command.
//
//mila:example Approval-01
func Approval01(state *approval.State, decision *ui.Signal[string]) {
	// Initialize once per request on the window model before mounting the view.
	// state := &approval.State{}
	// state.SetOpen(true)
	// decision := ui.NewSignal("")

	answered := func() bool { return decision.Get() != "" }
	approval.Card(state, approval.Options{
		Name: prop.Str("Command"), Summary: prop.Str("Check files"),
		Command:  &approval.Command{CWD: "/project", Text: "git status --short"},
		Note:     prop.Str("This example records your choice locally. No command runs."),
		Failed:   func() bool { return decision.Get() == "Declined" },
		ReadOnly: answered, Attention: prop.Not(answered),
		Status: func() string {
			if answered() {
				return decision.Get()
			}
			return "Needs approval"
		},
		Actions: []approval.Action{
			{Key: "decline", Label: "Decline", OnClick: func() { decision.Set("Declined") }},
			{Key: "accept", Label: "Allow once", Primary: true, OnClick: func() { decision.Set("Allowed once") }},
		},
	})
	ui.Show(answered, func() {
		button.Button("Reset example", button.Options{Style: button.Style{Variant: button.Quiet}}).OnClick(func() { decision.Set("") })
	})
}

// Approval02 reviews two proposed edits together.
//
//mila:example Approval-02
func Approval02(state *approval.State, decision *ui.Signal[string]) {
	// Initialize once per request on the window model before mounting the view.
	// state := &approval.State{}
	// state.SetOpen(true)
	// decision := ui.NewSignal("")

	replaceLine := func(path, before, after string) approval.File {
		patch := editor.DiffPatch(path, path, before, after)
		return approval.File{Name: path, Kind: "Modify", Text: after, Added: 1, Deleted: 1, Patch: &patch}
	}
	files := []approval.File{
		replaceLine("config/export.toml", "format = \"pdf\"\n", "format = \"markdown\"\n"),
		replaceLine("docs/export.md", "Default format: PDF\n", "Default format: Markdown\n"),
	}
	answered := func() bool { return decision.Get() != "" }
	approval.Card(state, approval.Options{
		Name: prop.Str("Files"), Files: files,
		Note:     prop.Str("Your decision covers both files for this change only. No files are written."),
		Failed:   func() bool { return decision.Get() == "Declined" },
		ReadOnly: answered, Attention: prop.Not(answered),
		Status: func() string {
			if answered() {
				return decision.Get()
			}
			return "Needs approval"
		},
		Actions: []approval.Action{
			{Key: "decline", Label: "Decline", OnClick: func() { decision.Set("Declined") }},
			{Key: "accept", Label: "Allow once", Primary: true, OnClick: func() { decision.Set("Allowed once") }},
		},
	})
	ui.Show(answered, func() {
		button.Button("Reset example", button.Options{Style: button.Style{Variant: button.Quiet}}).OnClick(func() { decision.Set("") })
	})
}

// Approval03 displays completed changes that needed no approval.
//
//mila:example Approval-03
func Approval03(state *approval.State) {
	// Initialize once per request on the window model before mounting the view.
	// state := &approval.State{}
	// state.SetOpen(true)

	replaceLine := func(path, before, after string) approval.File {
		patch := editor.DiffPatch(path, path, before, after)
		return approval.File{Name: path, Kind: "Modify", Text: after, Added: 1, Deleted: 1, Patch: &patch}
	}
	files := []approval.File{
		replaceLine("config/export.toml", "format = \"pdf\"\n", "format = \"markdown\"\n"),
		replaceLine("docs/export.md", "Default format: PDF\n", "Default format: Markdown\n"),
	}
	approval.Card(state, approval.Options{
		Name: prop.Str("Files"), Files: files, ReadOnly: prop.True,
		Succeeded: prop.True, Status: prop.Str("Completed"), Note: prop.Str("Both files were updated without requiring approval."),
	})
}

// Approval04 collects two local answers in question order.
//
//mila:example Approval-04
func Approval04(state *approval.State, submitted *ui.Signal[bool]) {
	// Initialize once per request on the window model before mounting the view.
	// state := &approval.State{}
	// state.SetOpen(true)
	// submitted := ui.NewSignal(false)

	approval.Card(state, approval.Options{
		Name: prop.Str("Questions"), Summary: prop.Str("Export report"),
		ReadOnly: submitted.Get, Attention: prop.Not(submitted.Get),
		Status: func() string {
			if submitted.Get() {
				return "Answered"
			}
			return "Awaiting answers"
		},
		Questions: []approval.Question{
			{Text: "Which export format should the report use?", Options: []approval.Option{{Label: "Markdown"}, {Label: "PDF"}}},
			{Text: "What title should the report have?"},
		},
		Actions: []approval.Action{{Key: "submit", Label: "Submit answers", Primary: true,
			Disabled: func() bool { return state.Answer(0) == "" || strings.TrimSpace(state.Answer(1)) == "" },
			OnClick:  func() { submitted.Set(true) },
		}},
		Note: func() string {
			if !submitted.Get() {
				return ""
			}
			return "Local answers · " + state.Answer(0) + " · " + state.Answer(1)
		},
	})
	ui.Show(submitted.Get, func() {
		button.Button("Reset example", button.Options{Style: button.Style{Variant: button.Quiet}}).OnClick(func() {
			state.SetAnswer(0, "")
			state.SetAnswer(1, "")
			submitted.Set(false)
		})
	})
}
