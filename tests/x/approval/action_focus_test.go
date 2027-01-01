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
		if m == 0 {
			var inOptions bool
			for _, item := range h.AccessAll() {
				if item.Role == ui.RoleRadio && item.Focused {
					inOptions = true
				}
			}
			if !inOptions || s.Answer(0) != "" {
				t.Error("Tab did not enter the empty choice group")
			}
		}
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

func checkGroupRing(t *testing.T, h approvalKeyboard, group ui.AccessInfo) {
	t.Helper()
	if !group.Focused {
		t.Fatalf("expected focus on %q", group.Name)
	}
	b := group.Bounds
	area := ui.Rect{X: b.X - 5, Y: b.Y - 5, W: b.W + 10, H: b.H + 10}
	focused := testkit.CropRGBA(h.Image(), area)
	h.MustFocus("Before")
	if n := testkit.DiffPixels(focused, testkit.CropRGBA(h.Image(), area)); n != 0 {
		t.Errorf("focus painted %d pixels around %q", n, group.Name)
	}
}

func TestActionGroupOnlyReceivesDisabledButtonFocus(t *testing.T) {
	var state approval.State
	busy := ui.NewSignal(false)
	rejected := 0
	h := startApprovalKeyboard(t, func() {
		approval.Card(&state, approval.Options{
			Name:         prop.Str("Request"),
			OnConfirmKey: func(e ui.KeyEvent) bool { return e.Mods == ui.Ctrl },
			Actions: []approval.Action{
				{Label: "Reject", OnClick: func() { rejected++ }},
				{Label: "Allow", Disabled: busy.Get, OnClick: func() { busy.Set(true) }},
			},
		})
	})
	group := h.MustAccessByRole(ui.RoleGroup, "Approval actions")
	if group.Focusable {
		t.Error("action group focusable before submit")
	}
	h.ClickAt(ui.Point{X: group.Bounds.X + 5, Y: group.Bounds.Center().Y})
	if h.Focused("Approval actions") {
		t.Error("blank footer took focus")
	}
	h.MustFocus("Allow")
	h.Key(ui.Ctrl, ui.KeyEnter)
	if !busy.Peek() {
		t.Fatal("Allow not submitted")
	}
	h.keys(ui.KeyEnter, ui.KeySpace)
	h.Key(ui.Ctrl, ui.KeyEnter)
	if rejected != 0 {
		t.Fatal("disabled decision redirected activation")
	}
	checkGroupRing(t, h, h.MustAccessByRole(ui.RoleGroup, "Approval actions"))
}

func TestClearReturnsFocusWithoutGroupRing(t *testing.T) {
	var state approval.State
	state.SetOpen(true)
	state.SetAnswer(0, "B")
	h := startApprovalKeyboard(t, func() {
		approval.Card(&state, approval.Options{
			Name:      prop.Str("Review"),
			Questions: []approval.Question{{Header: "Pick", Optional: true, Options: []approval.Option{{Label: "A"}, {Label: "B"}}}},
		})
	})
	if h.MustAccessByRole(ui.RoleRadioGroup, "Pick").Focusable {
		t.Error("group focusable before clear")
	}
	h.MustFocus("Clear selection")
	h.KeyPress(0, ui.KeyEnter)
	h.repeat(0, ui.KeyEnter)
	if state.Answer(0) != "" {
		t.Fatal("repeat selected an answer")
	}
	checkGroupRing(t, h, h.MustAccessByRole(ui.RoleRadioGroup, "Pick"))
}

func TestApprovalOtherActivation(t *testing.T) {
	var state approval.State
	state.SetOpen(true)
	h := startApprovalKeyboard(t, func() {
		approval.Card(&state, approval.Options{
			Name:      prop.Str("Review"),
			Questions: []approval.Question{{Header: "Pick", Other: true, Options: []approval.Option{{Label: "Preset"}}}},
		})
	})
	h.MustClick("Other")
	h.Type("draft")
	if state.Answer(0) != "draft" {
		t.Error("click did not enter custom editor")
	}
	h.MustClick("Preset")
	h.KeyPress(0, ui.KeyDown)
	if !h.Focused("Other") {
		t.Fatal("arrow left radio group")
	}
	h.Key(0, ui.KeySpace)
	h.KeyRelease(0, ui.KeyDown)
	h.Type("!")
	if state.Answer(0) != "draft!" {
		t.Errorf("answer = %q", state.Answer(0))
	}
}

func TestApprovalFocusAcrossRequests(t *testing.T) {
	for _, mode := range []string{"click", "enter", "async", "fewer", "menu-enter", "menu-async"} {
		t.Run(mode, func(t *testing.T) {
			var states [2]approval.State
			id := ui.NewSignal(0)
			var hits [2]int
			h := startApprovalKeyboard(t, func() {
				ui.DynamicOn(id.Get, func(i int) {
					decide := func() {
						hits[i]++
						id.Set(1)
					}
					allow := approval.Action{Label: "Allow", Primary: true, OnClick: decide}
					actions := []approval.Action{allow}
					if i == 0 {
						switch mode {
						case "fewer":
							actions = []approval.Action{{Label: "Reject", OnClick: decide}, allow}
						case "menu-enter", "menu-async":
							actions = []approval.Action{menuAction(decide), allow}
						}
					}
					approval.Card(&states[i], approval.Options{Name: prop.Str("Review"), Actions: actions})
				})
			})
			want := 0
			switch mode {
			case "click":
				h.MustClick("Allow")
				want = 1
			case "enter":
				h.MustFocus("Allow")
				h.keys(ui.KeyEnter)
				want = 1
			case "async", "fewer":
				label := "Allow"
				if mode == "fewer" {
					label = "Reject"
				}
				h.MustFocus(label)
				id.Set(1)
			case "menu-enter", "menu-async":
				h.MustFocus(rejectMenu)
				h.keys(ui.KeyDown)
				if !h.Focused("Stop") {
					t.Fatal("menu item not focused")
				}
				if mode == "menu-enter" {
					h.keys(ui.KeyEnter)
					want = 1
				} else {
					id.Set(1)
				}
			}
			h.Frame()
			if id.Peek() != 1 || hits[0] != want || h.HasText("Stop") {
				t.Fatalf("switch failed: id=%d decisions=%v", id.Peek(), hits)
			}
			if h.Focused("Allow") {
				t.Error("new request inherited decision focus")
			}
			h.keys(ui.KeyEnter)
			if hits[1] != 0 {
				t.Fatal("Enter confirmed the replacement request")
			}
			h.MustFocus("Allow")
			h.keys(ui.KeyEnter)
			if hits[1] != 1 {
				t.Fatal("explicit focus did not enable confirmation")
			}
		})
	}
}

func TestApprovalFocusOnRemount(t *testing.T) {
	var state, sibling approval.State
	show := ui.NewSignal(false)
	h := startApprovalKeyboard(t, func() {
		ui.Show(show, func() {
			approval.Card(&sibling, approval.Options{Name: prop.Str("Other"), Actions: []approval.Action{
				{Label: "Reject", OnClick: func() {}},
			}})
		})
		ui.DynamicOn(ui.Current().Locale, func(locale string) {
			label := "Allow"
			if locale == "zh-Hans" {
				label = "允许"
			}
			approval.Card(&state, approval.Options{Name: prop.Str("Review"), Actions: []approval.Action{
				{Label: label, Primary: true, OnClick: func() {}},
			}})
		})
	})
	h.MustFocus("Allow")
	for _, on := range []bool{true, false} {
		show.Set(on)
		h.Frame()
		if !h.Focused("Allow") {
			t.Fatalf("sibling visible=%t moved focus", on)
		}
	}
	h.SetLocale("zh-Hans")
	h.Frame()
	if !h.Focused("允许") {
		t.Fatal("same request lost focus on locale change")
	}
}
