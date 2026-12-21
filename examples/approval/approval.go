package approvalexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/approval"
)

// Approval01 previews a local choice without executing the displayed command.
//
//mila:example Approval-01
func Approval01() {
	var state approval.State
	state.SetOpen(true)
	decision := ui.NewSignal("")
	answered := func() bool { return decision.Get() != "" }
	approval.Card(&state, approval.Options{
		Name: prop.Str("Command"), Summary: prop.Str("Check files"),
		Command:  &approval.Command{CWD: "/project", Text: "git status --short"},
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
}
