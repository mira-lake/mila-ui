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

func TestQuestionDraftDuringComposition(t *testing.T) {
	for _, change := range []string{"replace", "switch", "disable"} {
		t.Run(change, func(t *testing.T) {
			var st [2]approval.State
			var c *ui.Context
			id, locked := ui.NewSignal(0), ui.NewSignal(false)
			for i := range st {
				st[i].SetOpen(true)
			}
			h := testkit.New(t, func() {
				c = ui.Current()
				ui.DynamicOn(id.Get, func(i int) {
					approval.Card(&st[i], approval.Options{
						Name:      prop.Str("Review"),
						Questions: []approval.Question{{Header: "Notes"}},
					}).Disabled(locked.Get)
				})
			}, testkit.WithReduceMotion(true))
			focus := func() { h.ClickAt(testkit.AccessCenter(h.MustAccessByRole(ui.RoleTextField, "Notes"))) }
			focus()
			h.Type("draft")
			if change == "switch" {
				h.Key(ui.Ctrl, ui.KeyA)
			}
			h.TextInputState().Client.SetMarkedText(nil, "ni", ui.TextInputRange{Start: 2, End: 2})
			h.Frame()
			want := "draft"
			switch change {
			case "switch":
				id.Set(1)
				h.Frame()
				id.Set(0)
			default:
				c.Post(func() {
					if change == "replace" {
						want = "approved"
						st[0].SetAnswer(0, want)
					}
					locked.Set(true)
				})
				h.Frame()
				locked.Set(false)
			}
			h.Frame()
			if got, visible := st[0].Answer(0), h.MustAccessByRole(ui.RoleTextField, "Notes").Value; got != want || visible != want {
				t.Fatalf("answer=%q editor=%q, want %q", got, visible, want)
			}
			focus()
			h.Key(ui.Ctrl, ui.KeyA)
			h.Compose("ni", 2)
			h.Type("你")
			if got, visible := st[0].Answer(0), h.MustAccessByRole(ui.RoleTextField, "Notes").Value; got != "你" || visible != got || st[1].Answer(0) != "" {
				t.Fatalf("answers after commit = %q, %q, editor=%q", got, st[1].Answer(0), visible)
			}
		})
	}
}

func TestConfirmKeySwitchesRequest(t *testing.T) {
	var st [2]approval.State
	id := ui.NewSignal(0)
	fired, current := -1, -1

	h := testkit.New(t, func() {
		ui.DynamicOn(id.Get, func(i int) {
			approval.Card(&st[i], approval.Options{
				Name:    prop.Str("Review"),
				Command: &approval.Command{Text: "pwd"},
				OnConfirmKey: func(e ui.KeyEvent) bool {
					id.Set(1)
					return e.Mods == ui.Ctrl
				},
				Actions: []approval.Action{{
					Key: "ok", Label: "Approve",
					OnClick: func() {
						fired, current = i, id.Peek()
					},
				}},
			})
		})
	}, testkit.WithReduceMotion(true))

	h.MustFocus("Approve")
	h.Key(ui.Ctrl, ui.KeyEnter)

	if fired != -1 {
		t.Fatalf("current=%d fired=%d", current, fired)
	}
	h.MustFocus("Approve")
	h.Key(ui.Ctrl, ui.KeyEnter)
	if fired != 1 {
		t.Fatalf("next confirm fired for %d", fired)
	}
}
