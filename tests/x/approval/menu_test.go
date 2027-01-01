package approval_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/x/approval"
)

const rejectMenu = "Reject · More actions"

func TestActionMenuDecisions(t *testing.T) {
	var st approval.State
	st.SetOpen(true)
	var decisions string
	h := startApprovalKeyboard(t, func() {
		approval.Card(&st, approval.Options{
			Name: prop.Str("Review"), Questions: []approval.Question{{Header: "Notes"}},
			OnConfirmKey: func(e ui.KeyEvent) bool { return e.Mods == ui.Ctrl },
			Actions: []approval.Action{
				{Key: "reject", Label: "Reject", OnClick: func() { decisions += "R" }, Menu: []approval.MenuItem{
					{Key: "stop", Label: "Reject and stop", Danger: true, OnClick: func() { decisions += "S" }},
					{Key: "later", Label: "Decide later", OnClick: func() { decisions += "L" }},
				}},
				{Key: "approve", Label: "Approve this request", Primary: true, OnClick: func() { decisions += "A" }},
			},
		})
	})
	h.MustFocus("Reject")
	h.keys(ui.KeySpace, ui.KeyEscape, ui.KeyTab)
	if !h.Focused(rejectMenu) {
		t.Fatal("Tab skipped arrow")
	}
	h.keys(ui.KeyTab)
	if !h.Focused("Approve this request") {
		t.Fatal("Tab skipped next action")
	}
	h.keys(ui.KeyEnter)
	if decisions != "A" {
		t.Fatalf("Enter after Tab = %q", decisions)
	}
	decisions = ""
	h.Key(ui.Shift, ui.KeyTab)
	h.keys(ui.KeyDown)
	if !h.Focused("Reject and stop") {
		t.Fatal("Down did not reach first choice")
	}
	h.keys(ui.KeySpace)
	h.repeat(ui.Ctrl, ui.KeyEnter)
	if !h.Focused("Reject and stop") || decisions != "" {
		t.Fatalf("unexpected activation %q or dismissal", decisions)
	}
	h.keys(ui.KeyEscape)
	if !st.Open() || !h.Focused(rejectMenu) || decisions != "" {
		t.Fatal("Escape did not dismiss only the menu")
	}
	h.keys(ui.KeyDown, ui.KeyDown)
	h.Key(ui.Ctrl, ui.KeyEnter)
	if decisions != "L" || h.HasText("Reject and stop") {
		t.Fatalf("modified Enter = %q", decisions)
	}
	h.MustClick(rejectMenu)
	h.MustClick("Reject and stop")
	h.MustClick("Reject")
	if decisions != "LSR" {
		t.Fatalf("clicks = %q", decisions)
	}
	h.MustFocus("Reject")
	decisions = ""
	h.keys(ui.KeyEnter, ui.KeyTab)
	h.KeyPress(0, ui.KeyEnter)
	h.repeat(0, ui.KeyEnter)
	if !h.Focused("Reject and stop") || decisions != "R" {
		t.Fatalf("opening menu with held Enter = %q", decisions)
	}
	h.KeyPress(0, ui.KeyEnter)
	h.repeat(0, ui.KeyEnter)
	if decisions != "RS" || h.HasText("Reject and stop") || !h.Focused(rejectMenu) {
		t.Fatalf("focused menu Enter = %q", decisions)
	}
	h.Resize(220, 650)
	main, arrow, next := h.MustFind("Reject"), h.MustFind(rejectMenu), h.MustFind("Approve this request")
	if main.Y != arrow.Y || main.X >= arrow.X || next.Y <= main.Y {
		t.Fatalf("wrapped footer: %v %v %v", main, arrow, next)
	}
}

func menuAction(run func()) approval.Action {
	return approval.Action{
		Key: "reject", Label: "Reject", OnClick: run,
		Menu: []approval.MenuItem{{Key: "stop", Label: "Stop", OnClick: run}},
	}
}

func TestActionMenuRevoked(t *testing.T) {
	for _, mode := range []string{"readonly", "disabled", "card"} {
		t.Run(mode, func(t *testing.T) {
			var st approval.State
			ro, off, card := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
			hits := 0
			act := menuAction(func() { hits++ })
			act.Disabled = off.Get
			h := startApprovalKeyboard(t, func() {
				approval.Card(&st, approval.Options{Name: prop.Str("Review"), ReadOnly: ro.Get, Actions: []approval.Action{act}}).Disabled(card)
			})
			h.MustFocus(rejectMenu)
			h.keys(ui.KeyDown)
			if !h.Focused("Stop") {
				t.Fatal("menu not focused")
			}
			gate := map[string]*ui.Signal[bool]{"readonly": ro, "disabled": off, "card": card}[mode]
			gate.Set(true)
			h.Frame()
			if h.HasText("Stop") || hits != 0 || !h.MustAccessByRole(ui.RoleButton, "Reject").Disabled || !h.MustAccessByRole(ui.RoleMenuButton, rejectMenu).Disabled {
				t.Fatal("split remained available")
			}
			if mode != "card" && !h.MustAccessByRole(ui.RoleGroup, "Approval actions").Focused {
				t.Error("lost focus on revocation")
			}
			gate.Set(false)
			h.Frame()
			h.MustClick(rejectMenu)
			h.MustClick("Stop")
			if hits != 1 {
				t.Errorf("after enabling got %d decisions", hits)
			}
		})
	}
}

func TestActionMenuStale(t *testing.T) {
	for _, mode := range []string{"click", "confirm", "inactive", "no shortcut", "replace", "unmount"} {
		t.Run(mode, func(t *testing.T) {
			id := ui.NewSignal(0)
			stale := false
			act := menuAction(func() { t.Error("unexpected decision") })
			act.Disabled = func() bool { return stale }
			h := startApprovalKeyboard(t, func() {
				ui.DynamicOn(id.Get, func(request int) {
					if request < 0 {
						return
					}
					o := approval.Options{Name: prop.Str("Review"), Actions: []approval.Action{act}}
					if mode != "no shortcut" {
						o.OnConfirmKey = func(ev ui.KeyEvent) bool {
							if mode == "replace" {
								id.Set(1)
							}
							return ev.Mods == ui.Ctrl
						}
					}
					approval.Card(new(approval.State), o)
				})
			})
			h.MustFocus(rejectMenu)
			h.keys(ui.KeyDown)
			if !h.Focused("Stop") {
				t.Fatal("menu not focused")
			}
			switch mode {
			case "click", "confirm":
				stale = true
			case "inactive":
				h.SetWindowActive(false)
			case "unmount":
				id.Set(-1)
				h.Frame()
			}
			if mode == "click" {
				h.MustClick("Stop")
			} else {
				h.Key(ui.Ctrl, ui.KeyEnter)
			}
			if mode == "replace" && id.Peek() != 1 {
				t.Fatal("confirm did not replace request")
			}
			if (mode == "replace" || mode == "unmount") && h.HasText("Stop") {
				t.Fatal("retired menu still visible")
			}
		})
	}
}

func TestActionMenuDisabledCallbacks(t *testing.T) {
	act := menuAction(nil)
	act.Menu[0].OnClick = func() { t.Error("disabled parent allowed choice") }
	other := approval.Action{Label: "Allow", OnClick: func() {}, Menu: []approval.MenuItem{{Label: "Unavailable"}, {Label: "Once", OnClick: func() {}}}}
	h := startApprovalKeyboard(t, func() {
		approval.Card(new(approval.State), approval.Options{Name: prop.Str("Review"), Actions: []approval.Action{act, other}})
	})
	if !h.MustAccessByRole(ui.RoleButton, "Reject").Disabled || !h.MustAccessByRole(ui.RoleMenuButton, rejectMenu).Disabled {
		t.Fatal("missing parent callback left split enabled")
	}
	h.MustFocus("Allow · More actions")
	h.keys(ui.KeyDown)
	if !h.MustAccessByRole(ui.RoleMenuItem, "Unavailable").Disabled || !h.Focused("Once") {
		t.Fatal("nil menu callback still selectable")
	}
}

func TestActionMenuHeldEscape(t *testing.T) {
	open := ui.NewSignal(false)
	h := startApprovalKeyboard(t, func() {
		surface.Dialog(open, surface.DialogOptions{Title: prop.Str("Review")}, func() {
			approval.Card(new(approval.State), approval.Options{
				Name:    prop.Str("Request"),
				Actions: []approval.Action{menuAction(func() { t.Fatal("unexpected decision") })},
			})
		}, nil, nil)
	})
	open.Set(true)
	h.Frame()
	h.MustFocus(rejectMenu)
	h.keys(ui.KeyDown)
	if !h.Focused("Stop") {
		t.Fatal("menu not focused")
	}
	h.KeyPress(0, ui.KeyEscape)
	h.repeat(0, ui.KeyEscape)
	if !open.Peek() || !h.Focused(rejectMenu) {
		t.Fatal("held Escape dismissed dialog or lost arrow focus")
	}
	h.keys(ui.KeyEscape)
	if open.Peek() {
		t.Fatal("fresh Escape failed to dismiss dialog")
	}
}

func TestActionMenuShortcuts(t *testing.T) {
	var shortcuts, decisions int
	h := startApprovalKeyboard(t, func() {
		ui.Shortcut(0, ui.KeyEnter, func() { shortcuts++ })
		ui.Shortcut(0, ui.KeySpace, func() { shortcuts++ })
		ui.Column().OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods == ui.Ctrl && (ev.Key == ui.KeyDown || ev.Key == ui.KeyEnter) {
				shortcuts++
				return true
			}
			return false
		}).Children(func() {
			approval.Card(new(approval.State), approval.Options{
				Name:         prop.Str("Review"),
				OnConfirmKey: func(ev ui.KeyEvent) bool { return ev.Mods == ui.Ctrl },
				Actions:      []approval.Action{menuAction(func() { decisions++ })},
			})
		})
	})
	h.MustClick(rejectMenu)
	if !h.MustAccessByRole(ui.RoleMenu, rejectMenu).Focused {
		t.Fatal("expected focus on menu panel")
	}
	h.keys(ui.KeyEnter, ui.KeySpace)
	if shortcuts != 0 || decisions != 0 || !h.HasText("Stop") {
		t.Errorf("bare keys escaped menu, shortcuts=%d decisions=%d", shortcuts, decisions)
	}
	shortcuts = 0
	h.keys(ui.KeyDown)
	h.KeyPress(ui.Ctrl, ui.KeyEnter)
	h.repeat(ui.Ctrl, ui.KeyEnter)
	if decisions != 1 || shortcuts != 0 || !h.Focused(rejectMenu) {
		t.Fatalf("held confirm, shortcuts=%d decisions=%d", shortcuts, decisions)
	}
	h.KeyPress(ui.Ctrl, ui.KeyDown)
	h.repeat(ui.Ctrl, ui.KeyDown)
	if shortcuts != 2 {
		t.Errorf("modified Down shortcut fired %d times", shortcuts)
	}
}

func TestActionMenuGestures(t *testing.T) {
	for _, layout := range []string{"plain", "scroll"} {
		for _, gesture := range []string{
			"click", "tap", "hold", "keyboard", "hold-down", "hold-letter", "repeat-letter", "reopen",
			"drag", "drag-after-escape", "release-right-first", "release-left-first", "unsafe", "swipe",
		} {
			t.Run(layout+"/"+gesture, func(t *testing.T) {
				testMenuGesture(t, layout == "scroll", gesture)
			})
		}
	}
}

func testMenuGesture(t *testing.T, scroll bool, gesture string) {
	var st approval.State
	st.SetOpen(true)
	var hits int
	var c *ui.Context
	sv := ui.NewScrollState()
	card := func() {
		act := menuAction(func() { hits++ })
		act.Menu = append(act.Menu, approval.MenuItem{Label: "Later", OnClick: func() { t.Error("unexpected alternative") }})
		approval.Card(&st, approval.Options{
			Name: prop.Str("Review"), Questions: []approval.Question{{Header: "Notes"}},
			OnConfirmKey: func(ev ui.KeyEvent) bool { return ev.Mods == ui.Ctrl },
			Actions:      []approval.Action{act},
		})
	}
	h := testkit.New(t, func() {
		c = ui.Current()
		if !scroll {
			card()
			return
		}
		ui.ScrollView().Style(s.Size(s.Fill)).TrackScroll(sv).Children(func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				ui.Box().Style(s.Height(240))
				card()
				ui.Box().Style(s.Height(800))
			})
		})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	if scroll {
		sv.ScrollTo(0, 220)
		h.Frame()
		if sv.Y() <= 0 {
			t.Fatal("expected the card to be on a scrolled page")
		}
	}
	arrow := h.MustFind(rejectMenu).Center()
	tap := func(p ui.Point) {
		h.FingerDown(p)
		if gesture == "hold" {
			h.Advance(150 * time.Millisecond)
		}
		h.FingerUp(p)
	}
	switch gesture {
	case "tap", "hold":
		tap(arrow)
	case "keyboard":
		h.MustFocus(rejectMenu)
		h.Key(0, ui.KeyDown)
	case "hold-down":
		h.MustFocus(rejectMenu)
		h.KeyPress(0, ui.KeyDown)
	case "hold-letter", "repeat-letter":
		h.ClickAt(arrow)
		h.KeyPress(0, ui.KeyA)
	case "reopen":
		h.ClickAt(arrow)
		c.Post(func() {
			if h.HasText("Stop") {
				t.Error("second click did not close menu")
			}
			h.Key(0, ui.KeyDown)
		})
		h.ClickCount(arrow, 2)
	case "drag-after-escape":
		h.ClickAt(arrow)
		// Neither the menu nor the card receives the release in empty space.
		h.Drag(h.MustFind("Stop").Center(), ui.Point{X: 1, Y: 470})
		if hits != 0 || !h.HasText("Stop") {
			t.Fatal("releasing outside the card selected or dismissed the menu")
		}
		h.Key(0, ui.KeyEscape)
		if h.HasText("Stop") {
			t.Fatal("Escape did not close the menu")
		}
		fallthrough
	case "drag", "release-right-first", "release-left-first":
		if gesture == "release-right-first" || gesture == "release-left-first" {
			h.PressButton(arrow, 1, 1)
		}
		h.Press(arrow, 0)
		p := h.MustFind("Stop").Center()
		h.MoveTo(p)
		if gesture == "release-right-first" {
			h.ReleaseButton(p, 1)
		}
		h.Release(p)
		if gesture == "release-left-first" {
			h.ReleaseButton(p, 1)
		}
	case "swipe":
		before := sv.Y()
		h.FingerDown(arrow)
		p := arrow
		p.Y -= 50
		h.FingerMove(p)
		p.Y -= 30
		h.FingerMove(p)
		h.Advance(200 * time.Millisecond)
		h.FingerUp(p)
		if hits != 0 || scroll && sv.Y() <= before {
			t.Fatalf("swipe: decisions=%d scroll=%v", hits, sv.Y())
		}
		if h.HasText("Stop") {
			h.Key(0, ui.KeyEscape)
		}
		sv.ScrollTo(0, before)
		h.Frame()
		h.MustClick(rejectMenu)
	default:
		h.ClickAt(arrow)
	}
	if hits != 0 || !h.HasText("Stop") {
		t.Fatalf("before selection: decisions=%d menu open=%v", hits, h.HasText("Stop"))
	}
	p := h.MustFind("Stop").Center()
	switch gesture {
	case "tap", "hold":
		tap(p)
	case "keyboard":
		h.Key(ui.Ctrl, ui.KeyEnter)
	case "hold-down", "hold-letter":
		key := ui.KeyDown
		if gesture == "hold-letter" {
			key = ui.KeyA
		}
		h.Press(p, 0)
		h.KeyRelease(0, key)
		h.Release(p)
	case "repeat-letter":
		h.Press(p, 0)
		h.KeyRepeat(0, ui.KeyA)
		h.Release(p)
		h.KeyRelease(0, ui.KeyA)
	case "unsafe":
		h.RightClickAt(p)
		h.ClickCount(p, 2)
		h.Drag(p, h.MustFind("Later").Center())
		h.FingerDown(p)
		h.FingerCancel()
		h.SetWindowActive(false)
		h.ClickAt(p)
		h.SetWindowActive(true)
		h.Press(p, 0)
		h.SetWindowActive(false)
		h.SetWindowActive(true)
		h.Release(p)
		if hits != 0 || !h.HasText("Stop") {
			t.Fatal("unexpected decision or dismissal")
		}
		h.ClickAt(p)
	default:
		h.ClickAt(p)
	}
	if hits != 1 || h.HasText("Stop") {
		t.Fatalf("after selection: decisions=%d menu open=%v", hits, h.HasText("Stop"))
	}
}

func TestActionMenuPointer(t *testing.T) {
	var approved bool
	var rejected int
	h := startApprovalKeyboard(t, func() {
		approval.Card(new(approval.State), approval.Options{
			Name: prop.Str("Review"),
			Actions: []approval.Action{
				menuAction(func() { rejected++ }),
				{Label: "Approve", OnClick: func() { approved = true }},
			},
		})
	})
	h.Press(h.MustFind(rejectMenu).Center(), 0)
	p := h.MustFind("Stop").Center()
	h.MoveTo(p)
	h.Release(p)
	if rejected != 0 || !h.HasText("Stop") {
		t.Fatal("drag from arrow chose item")
	}
	h.ClickAt(p)
	if rejected != 1 || h.HasText("Stop") {
		t.Fatal("fresh click after drag did not choose the item once")
	}
	h.MustClick(rejectMenu)
	p = h.MustFind("Stop").Center()
	h.RightClickAt(p)
	h.ClickCount(p, 2)
	h.Drag(p, ui.Point{X: 1, Y: 1})
	if rejected != 1 || !h.HasText("Stop") {
		t.Fatal("secondary click, double click or drag selected item")
	}
	h.MustClick("Approve")
	if !approved || rejected != 1 || h.HasText("Stop") {
		t.Error("outside click did not approve and dismiss")
	}
}

func TestActionMenuTriggerGuards(t *testing.T) {
	var st approval.State
	st.SetOpen(true)
	fail := func() { t.Error("unrequested decision") }
	h := startApprovalKeyboard(t, func() {
		approval.Card(&st, approval.Options{
			Name: prop.Str("Review"), Questions: []approval.Question{{Header: "Notes"}},
			Actions: []approval.Action{menuAction(fail)},
		})
	})
	h.MustClick("Notes")
	h.Compose("ni", 2)
	h.MustClick(rejectMenu)
	if !h.HasText("Stop") {
		t.Fatal("composition prevented opening the menu")
	}
	h.keys(ui.KeyEscape)
	h.MustFocus(rejectMenu)
	h.repeat(0, ui.KeyDown)
	if h.HasText("Stop") {
		t.Error("repeat opened menu")
		h.keys(ui.KeyEscape)
	}
	h.keys(ui.KeyEscape)
	if !st.Open() || !h.Focused(rejectMenu) {
		t.Fatal("arrow Escape collapsed card")
	}
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		h.keys(key)
		if !h.Focused("Stop") {
			t.Fatalf("%v did not open menu", key)
		}
		h.KeyPress(0, ui.KeyEscape)
		h.repeat(0, ui.KeyEscape)
		if !st.Open() || !h.Focused(rejectMenu) || h.HasText("Stop") {
			t.Fatalf("Escape after %v did not dismiss just the menu", key)
		}
	}
}

func TestActionMenuPlainEnter(t *testing.T) {
	var stale bool
	var hits int
	h := startApprovalKeyboard(t, func() {
		act := menuAction(func() { hits++ })
		act.Disabled = func() bool { return stale }
		approval.Card(new(approval.State), approval.Options{Name: prop.Str("Review"), Actions: []approval.Action{act}})
	})
	h.MustFocus(rejectMenu)
	h.keys(ui.KeyDown)
	stale = true
	h.keys(ui.KeyEnter)
	if hits != 0 || !h.Focused("Stop") {
		t.Fatal("Enter chose or dismissed a stale menu item")
	}
	stale = false
	h.keys(ui.KeyEnter)
	if hits != 1 || h.HasText("Stop") {
		t.Fatal("Enter did not choose the available menu item")
	}
}
