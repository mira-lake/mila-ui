package approval_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/approval"
)

func TestRejectedCompositionDoesNotBlockApproval(t *testing.T) {
	for _, kind := range []string{"free", "single", "multi"} {
		for _, mode := range []string{"readonly", "blur", "clear", "switch", "disable", "reset", "active"} {
			t.Run(kind+"/"+mode, func(t *testing.T) {
				var st approval.State
				st.SetOpen(true)
				q := approval.Question{Header: "Reason", Other: kind != "free", MultiSelect: kind == "multi"}
				if q.Other {
					q.Options = []approval.Option{{Label: "Preset"}}
				}
				ro, off := ui.NewSignal(false), ui.NewSignal(false)
				hits := 0
				h := testkit.New(t, func() {
					approval.Card(&st, approval.Options{
						Name:         prop.Str("Review"),
						Questions:    []approval.Question{q, {Header: "Next"}},
						ReadOnly:     ro.Get,
						Actions:      []approval.Action{{Label: "Approve", Primary: true, OnClick: func() { hits++ }}},
						OnConfirmKey: func(ev ui.KeyEvent) bool { return ev.Mods == ui.Ctrl && ev.Key == ui.KeyEnter },
					}).Disabled(off)
				}, testkit.WithSize(540, 700), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				label := "Reason"
				if q.Other {
					h.MustClick("Other")
					label = "Custom answer"
				}
				focus := func(name string) { h.ClickAt(testkit.AccessCenter(h.MustAccessByRole(ui.RoleTextField, name))) }
				focus(label)
				switch mode {
				case "clear":
					h.Compose("ni", 2)
					h.Compose("", 0)
				case "reset":
					h.Compose("ni", 2)
					st.SetAnswer(0, "")
					h.Frame()
				case "active":
					h.Compose("ni", 2)
					h.SetWindowActive(false)
					h.SetWindowActive(true)
				case "blur":
					h.SetFocused(false)
					// Keep the editor targeted while the surface rejects composition.
					focus(label)
					h.Compose("ni", 2)
					h.SetFocused(true)
				default:
					ro.Set(true)
					h.Frame()
					focus(label)
					h.Compose("ni", 2)
					ro.Set(false)
					h.Frame()
					switch mode {
					case "switch":
						focus("Next")
					case "disable":
						off.Set(true)
						h.Frame()
						off.Set(false)
						h.Frame()
					}
				}
				if mode == "active" {
					h.MustClick("Approve")
					if hits != 0 {
						t.Fatal("approved marked text")
					}
				}
				h.MustClick("Approve")
				if hits != 1 {
					t.Errorf("click count = %d", hits)
				}
				h.MustFocus("Approve")
				h.Key(ui.Ctrl, ui.KeyEnter)
				if hits != 2 {
					t.Errorf("count after confirm key = %d", hits)
				}
			})
		}
	}
}
