package approval_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/x/approval"
)

type approvalKeyboard struct{ *testkit.Harness }

func (h approvalKeyboard) keys(ks ...ui.Key) {
	for _, k := range ks {
		h.Key(0, k)
	}
}

func (h approvalKeyboard) repeat(m ui.Modifiers, k ui.Key) {
	h.KeyRepeat(m, k)
	h.KeyRelease(m, k)
}

func startApprovalKeyboard(t *testing.T, body func()) approvalKeyboard {
	t.Helper()
	h := approvalKeyboard{testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Button("Before")
			body()
			ui.Button("After")
		})
	}, testkit.WithSize(800, 650), testkit.WithReduceMotion(true))}
	h.SetLocale("en")
	h.keys(ui.KeyTab)
	if !h.Focused("Before") {
		t.Fatal("initial focus")
	}
	return h
}

func TestApprovalKeepsFocusAfterActivation(t *testing.T) {
	for _, m := range []ui.Modifiers{0, ui.Ctrl} {
		var s approval.State
		var card ui.Element
		busy := ui.NewSignal(false)
		calls := 0
		h := startApprovalKeyboard(t, func() {
			ui.Shortcut(m, ui.KeyEnter, func() { calls++ })
			card = approval.Card(&s, approval.Options{
				Name: prop.Str("Review"),
				Questions: []approval.Question{{
					Header: "Pick", Optional: true, Other: true,
					Options: []approval.Option{{Label: "A"}},
				}},
				OnConfirmKey: func(e ui.KeyEvent) bool {
					return e.Mods == ui.Ctrl
				},
				Actions: []approval.Action{{
					Label:    "Allow",
					Primary:  true,
					Disabled: busy.Get,
					OnClick:  func() { busy.Set(true) },
				}},
			})
		})
		h.keys(ui.KeyTab)
		if m == 0 {
			h.keys(ui.KeySpace, ui.KeyTab, ui.KeyDown, ui.KeyTab)
			h.Type("draft")
			if s.Answer(0) != "draft" {
				t.Fatal("draft missing")
			}
		}
		h.keys(ui.KeyTab)
		h.KeyPress(m, ui.KeyEnter)
		if calls != 0 || s.Answer(0) != "" || busy.Peek() != (m != 0) {
			t.Fatal("first press")
		}
		kept := card.FocusWithin()
		h.repeat(m, ui.KeyEnter)
		h.keys(ui.KeyTab)
		if !kept || calls != 0 || h.Focused("Before") {
			t.Errorf("modifiers=%v retained=%t shortcuts=%d restarted=%t", m, kept, calls, h.Focused("Before"))
		}
	}
}

func approvalDialog(t *testing.T) (approvalKeyboard, *approval.State, *ui.Signal[bool]) {
	t.Helper()
	s := new(approval.State)
	open := ui.NewSignal(false)
	h := startApprovalKeyboard(t, func() {
		ui.Button("Launch").OnClick(func() { open.Set(true) })
		surface.Dialog(open, surface.DialogOptions{
			Title: prop.Str("Confirm"),
		}, func() {
			approval.Card(s, approval.Options{
				Name:      prop.Str("Review"),
				Questions: []approval.Question{{Header: "Note"}},
				Actions: []approval.Action{{
					Label: "Allow", OnClick: func() {},
				}},
			})
		}, nil, nil)
	})
	h.keys(ui.KeyTab, ui.KeyEnter, ui.KeyTab)
	return h, s, open
}

func TestCollapsedApprovalAllowsDialogEscape(t *testing.T) {
	h, s, open := approvalDialog(t)
	h.keys(ui.KeyTab)
	if s.Open() || !h.Focused("Allow") {
		t.Fatal("setup")
	}
	h.keys(ui.KeyEscape)
	if open.Peek() {
		t.Fatal("dialog still open")
	}
}
