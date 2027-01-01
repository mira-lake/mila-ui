package approvalexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	approvalexamples "github.com/mira-lake/mila-ui/examples/approval"
	"github.com/mira-lake/mila-ui/x/approval"
)

func mountExample(t *testing.T, view func()) (*ui.Tester, func()) {
	t.Helper()
	visible := ui.NewSignal(true)
	h := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Fill)).Children(func() { ui.Show(visible, view) })
	}, 800, 760)
	t.Cleanup(h.Close)
	h.SetLocale("en")
	return h, func() {
		visible.Set(false)
		h.Frame()
		visible.Set(true)
		h.Frame()
	}
}

func click(t *testing.T, h *ui.Tester, label string) {
	t.Helper()
	if err := h.Click(label); err != nil {
		t.Fatal(err)
	}
}

func TestApproval01(t *testing.T) {
	ui.TakeTurn(t)
	var state approval.State
	state.SetOpen(true)
	decision := ui.NewSignal("")
	h, remount := mountExample(t, func() { approvalexamples.Approval01(&state, decision) })
	if !h.HasText("Needs approval") {
		t.Fatalf("unexpected initial state: %v", h.Texts())
	}
	click(t, h, "Allow once")
	remount()
	if !h.HasText("Allowed once") || decision.Peek() != "Allowed once" {
		t.Fatal("lost command decision on remount")
	}
	click(t, h, "Reset example")
	click(t, h, "Decline")
	if !h.HasText("Declined") || decision.Peek() != "Declined" {
		t.Fatal("could not decline after reset")
	}
	click(t, h, "Reset example")
	click(t, h, "Decline · More actions")
	click(t, h, "Decline and stop")
	if decision.Peek() != "Declined and stopped" {
		t.Fatal("secondary decision missing")
	}
}

func TestApproval02(t *testing.T) {
	ui.TakeTurn(t)
	var state approval.State
	state.SetOpen(true)
	decision := ui.NewSignal("")
	h, remount := mountExample(t, func() { approvalexamples.Approval02(&state, decision) })
	if !h.HasText("2 files") || !h.HasText("PDF → Markdown") || !h.HasText("full proposed file") {
		t.Fatalf("missing scope or source of the proposal: %v", h.Texts())
	}
	click(t, h, "docs/export.md")
	click(t, h, "Allow once")
	remount()
	if state.File() != 1 || !h.HasText("#2 / 2") || !h.HasText("Allowed once") {
		t.Fatal("lost file selection or decision on remount")
	}
	click(t, h, "config/export.toml")
	if state.File() != 0 || decision.Peek() != "Allowed once" {
		t.Fatal("reviewing another file changed the decision")
	}
	click(t, h, "Reset example")
	state.SetOpen(false)
	h.Frame()
	click(t, h, "Decline")
	if !h.HasText("2 files") || !h.HasText("Declined") || h.HasText("Completed") || state.Open() {
		t.Fatal("collapsed proposal lost its scope or decision")
	}
}

func TestApproval03(t *testing.T) {
	ui.TakeTurn(t)
	var state approval.State
	state.SetOpen(true)
	h, remount := mountExample(t, func() { approvalexamples.Approval03(&state) })
	if !h.HasText("2 files · Completed") || !h.HasText("Mock run") || !h.HasText("regardless of your approval decision") || h.HasText("Allow once") || h.HasText("Decline") {
		t.Fatal("expected a completed result without approval actions")
	}
	click(t, h, "docs/export.md")
	if !h.HasText("#2 / 2") {
		t.Fatal("could not inspect the second file")
	}
	state.SetOpen(false)
	remount()
	if state.Open() || state.File() != 1 {
		t.Fatal("remount changed disclosure or file selection")
	}
	if !h.HasExactText("Mock run") || !h.HasExactText("2 files · Completed") {
		t.Fatal("collapsed result lost its simulation label or outcome")
	}
}

func TestApproval04(t *testing.T) {
	ui.TakeTurn(t)
	var state approval.State
	state.SetOpen(true)
	submitted := ui.NewSignal(false)
	h, remount := mountExample(t, func() { approvalexamples.Approval04(&state, submitted) })
	field, ok := h.AccessByRole(ui.RoleTextField, "What title should the report have?")
	if !ok {
		t.Fatal("missing report title field")
	}
	h.ClickAt(field.Bounds.Center())
	h.Type("Spring")
	if submit, ok := h.AccessByRole(ui.RoleButton, "Submit answers"); !ok || !submit.Disabled {
		t.Fatal("expected submission to require a format")
	}
	click(t, h, "PDF")
	remount()
	if err := h.Focus("Submit answers"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyEnter)
	remount()
	if !submitted.Peek() || !h.HasText("Local answers · PDF · Spring") {
		t.Fatal("lost draft or submitted answers on remount")
	}
	click(t, h, "Reset example")
	if submitted.Peek() || state.Answer(0) != "" || state.Answer(1) != "" || !h.HasText("Awaiting answers") {
		t.Fatal("reset did not clear both answers and submission")
	}
}
