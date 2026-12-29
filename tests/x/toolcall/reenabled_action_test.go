package toolcall_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func TestHeaderActionBeforeRepaint(t *testing.T) {
	for _, label := range []string{"Open file", "Open diff"} {
		t.Run(label, func(t *testing.T) {
			off := ui.NewSignal(true)
			expanded := ui.NewSignal(false)
			var calls []string
			act := &toolcall.Action{
				Icon:  icons.FileDiff(),
				Label: "Open diff",
				OnClick: func() {
					calls = append(calls, "Open diff")
				},
			}
			h := testkit.New(t, func() {
				toolcall.ToolCall(expanded, toolcall.Options{
					Name:             prop.Str("Edit"),
					Icon:             icons.FilePenLine(),
					Succeeded:        prop.True,
					Summary:          prop.Str("file.go"),
					OpenSummaryLabel: prop.Str("Open file"),
					OnOpenSummary: func() {
						calls = append(calls, "Open file")
					},
					TrailingAction: func() *toolcall.Action {
						return act
					},
					Style:  toolcall.Outlined,
					Detail: func() { ui.Text("Body") },
				}).Disabled(off)
			}, testkit.WithSize(640, 230),
				testkit.WithReduceMotion(true))
			a, ok := h.AccessByRole(ui.RoleButton, label)
			if !ok || !a.Disabled {
				t.Fatal("expected disabled button")
			}
			p := testkit.AccessCenter(a)
			// Press before the next paint updates the disabled probe.
			off.Set(false)
			h.Press(p, 0)
			if !h.Focused(label) {
				t.Fatal("button did not take focus")
			}
			h.Release(p)
			if len(calls) != 1 ||
				calls[0] != label ||
				expanded.Peek() {
				t.Fatalf("calls=%q expanded=%v",
					calls, expanded.Peek())
			}
		})
	}
}
