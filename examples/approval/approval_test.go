package approvalexamples_test

import (
	"github.com/egoist/mygo/ui"
	approvalexamples "github.com/mira-lake/mila-ui/examples/approval"
	"testing"
)

func TestApproval01(t *testing.T) {
	ui.TakeTurn(t)
	h := ui.NewTester(approvalexamples.Approval01, 640, 480)
	defer h.Close()
	if !h.HasText("Needs approval") {
		t.Fatalf("unexpected initial state: %v", h.Texts())
	}
	if err := h.Click("Allow once"); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if !h.HasText("Allowed once") {
		t.Fatalf("decision missing: %v", h.Texts())
	}
}
