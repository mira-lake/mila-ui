package toolcall_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func TestHeaderPressRequiresSameTarget_Action(t *testing.T) {
	var got string
	a := ui.NewSignal(&toolcall.Action{
		Icon: icons.FileDiff(), Label: "Open diff",
		OnClick: func() { got = "diff" },
	})
	h := testkit.New(t, func() {
		toolcall.ToolCall(nil, toolcall.Options{
			Name: prop.Str("Edit"), Summary: prop.Str("a.go"),
			Succeeded: prop.True, TrailingAction: a.Get,
		})
	}, testkit.WithSize(440, 120), testkit.WithReduceMotion(true))

	p := h.MustAccessByRole(ui.RoleButton, "Open diff").Bounds.Center()
	h.MoveTo(p)
	h.Press(p, 0)
	a.Set(&toolcall.Action{
		Icon: icons.Undo(), Label: "Revert edit",
		OnClick: func() { got = "revert" },
	})
	h.Frame()
	h.MustAccessByRole(ui.RoleButton, "Revert edit")
	h.Release(p)

	if got != "" {
		t.Fatal("called", got)
	}
	h.Press(p, 0)
	h.Release(p)
	if got != "revert" {
		t.Fatalf("fresh click got %q", got)
	}
}

func TestHeaderPressRequiresSameTarget_Summary(t *testing.T) {
	f := ui.NewSignal("a.go")
	var got string
	h := testkit.New(t, func() {
		toolcall.ToolCall(nil, toolcall.Options{
			Name: prop.Str("Read"), Summary: f.Get, OpenSummaryLabel: f.Get,
			OnOpenSummary: func() { got = f.Peek() },
		})
	}, testkit.WithSize(420, 100), testkit.WithReduceMotion(true))

	p := h.MustAccessByRole(ui.RoleButton, "a.go").Bounds.Center()
	h.Press(p, 0)
	f.Set("b.go")
	h.Frame()
	h.MustAccessByRole(ui.RoleButton, "b.go")
	h.Release(p)
	if got != "" {
		t.Fatal("opened", got)
	}
	h.Press(p, 0)
	h.Release(p)
	if got != "b.go" {
		t.Fatalf("fresh click got %q", got)
	}
}

func TestHeaderPressDuringUpdates(t *testing.T) {
	for _, target := range []string{"Open diff", "Open file", "a.go", "icon"} {
		t.Run(target, func(t *testing.T) {
			summary := ui.NewSignal("a.go")
			icon := ui.NewSignal(icons.FileDiff())
			got := ""
			var label prop.Text
			if target == "Open file" {
				label = prop.Str(target)
			}
			h := testkit.New(t, func() {
				toolcall.ToolCall(nil, toolcall.Options{
					Name: prop.Str("Edit"), Summary: summary.Get, OpenSummaryLabel: label,
					OnOpenSummary: func() { got = summary.Peek() }, Succeeded: prop.True,
					TrailingAction: func() *toolcall.Action {
						return &toolcall.Action{Label: "Open diff", Icon: icon.Get(), OnClick: func() { got = "diff" }}
					},
				})
			}, testkit.WithSize(520, 140), testkit.WithReduceMotion(true))
			name, want := target, "a.go (14 lines)"
			if target == "icon" {
				name, want = "Open diff", ""
			} else if target == "Open diff" {
				want = "diff"
			} else if target == "a.go" {
				want = "b.go"
			}
			p := h.MustAccessByRole(ui.RoleButton, name).Bounds.Center()
			h.MoveTo(p)
			h.Press(p, 0)
			switch target {
			case "icon":
				icon.Set(icons.Undo())
			case "a.go":
				summary.Set("b.go")
			default:
				summary.Set("a.go (14 lines)")
			}
			h.Frame()
			h.Release(p)
			if got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		})
	}
}
