package approval_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/approval"
)

func TestApprovalZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	var st approval.State
	readOnly := ui.NewSignal(false)
	status := ui.NewSignal("Needs approval")

	testkit.AssertStandardIdleAndUnmount(t, testkit.IdleUnmountConfig{
		Width:  540,
		Height: 460,
		Locale: "en",
		Build: func() {
			approval.Card(&st, approval.Options{
				Name:      prop.Str("Shell"),
				Summary:   prop.Str("Check repository status"),
				Status:    status.Get,
				Attention: prop.Not(readOnly.Get),
				Succeeded: readOnly.Get,
				ReadOnly:  readOnly.Get,
				Command: &approval.Command{
					CWD:  "/workspace/app",
					Text: "git status --short",
				},
				Actions: []approval.Action{
					{Key: "deny", Label: "Deny", OnClick: func() {}},
					{Key: "allow", Label: "Allow", Primary: true, OnClick: func() {}},
				},
			}).Key("approval-idle")
		},
		Interact: func(h *testkit.Harness) {
			st.SetOpen(true)
			h.Frame()
			readOnly.Set(true)
			status.Set("Approved")
			h.Frame()
		},
	})
}

func TestApprovalDisabledContract(t *testing.T) {
	clicks := 0
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			var st approval.State
			return approval.Card(&st, approval.Options{
				Name:      prop.Str("Shell"),
				Summary:   prop.Str("Run tests"),
				Status:    prop.Str("Pending"),
				Attention: prop.True,
				Command: &approval.Command{
					CWD:  "/workspace/app",
					Text: "go test ./...",
				},
				Actions: []approval.Action{
					{Key: "allow", Label: "Approve", Primary: true, OnClick: func() { clicks++ }},
				},
			})
		},
		Trigger: func(h *testkit.Harness) {
			_ = h.Click("Approve")
		},
		Fires: func() int { return clicks },
	})
}

func TestApprovalIdleOpenMenuUnmount(t *testing.T) {
	testkit.AssertStandardIdleAndUnmount(t, testkit.IdleUnmountConfig{
		Width: 540, Height: 460, Locale: "en",
		Build: func() {
			approval.Card(new(approval.State), approval.Options{Name: prop.Str("Review"), Actions: []approval.Action{menuAction(func() {})}})
		},
		Interact: func(h *testkit.Harness) {
			h.MustClick(rejectMenu)
			if !h.HasText("Stop") {
				t.Fatal("menu did not open")
			}
		},
	})
}
