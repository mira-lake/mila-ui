package menu_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func menuDialog(open *ui.Signal[bool]) {
	surface.Dialog(open, surface.DialogOptions{Title: prop.Str("Dialog")}, func() {
		ui.Button("Continue").Focus()
	}, nil, nil)
}

func TestActionPlacementWaitsForDialog(t *testing.T) {
	state := menu.NewActionMenuState()
	top := ui.NewSignal[float32](420)
	modal := ui.NewSignal(false)
	invoked := 0
	actions := placementActions(14)
	actions[0].OnInvoke = func(string) { invoked++ }
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.PaddingLeft(560), s.PaddingTop(top), s.Align(s.Start)).Children(func() {
			menu.ActionMenu(state, menu.ActionMenuOptions{TriggerLabel: prop.Str("Actions"), Actions: func() []menu.ActionItem { return actions }}, ui.Element{})
		})
		menuDialog(modal)
	}, testkit.WithSize(1440, 900), testkit.WithReduceMotion(true)).Tester
	menuClick(t, tt, "Actions")
	checkActionPlacement(t, tt, ui.SideRight)
	modal.Set(true)
	tt.Frame()
	if !tt.Focused("Continue") {
		t.Fatal("dialog did not take focus")
	}
	top.Set(20)
	tt.Frame()
	tt.Frame()
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	if invoked != 0 || !modal.Peek() || !tt.Focused("Continue") {
		t.Fatalf("dialog focus=%v invoked=%d", tt.Focused("Continue"), invoked)
	}
	modal.Set(false)
	tt.Frame()
	tt.Frame()
	checkActionPlacement(t, tt, ui.SideBottom)
}

func TestSubmenuSearchRespectsDialogFocus(t *testing.T) {
	open, modal := ui.NewSignal(false), ui.NewSignal(false)
	var c *ui.Context
	invoked := 0
	more := menu.Entry{ID: "more", Label: "More", SearchPlaceholder: "Find", Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "item", Label: "Item"}}}}}
	tt := testkit.New(t, func() {
		c = ui.Current()
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			menu.DropdownMenu(open, []menu.MenuGroup{{Items: []menu.Entry{more}}}, menu.Options{Label: prop.Str("Actions"), OnAction: func(string) { invoked++ }})
		})
		menuDialog(modal)
	}, testkit.WithSize(1200, 500), testkit.WithReduceMotion(true)).Tester
	if err := tt.Focus("Actions"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyHome)
	if !tt.Focused("More") {
		t.Fatal("missing opener")
	}
	if _, ok := tt.Find("Find"); ok {
		t.Fatal("search already open")
	}
	c.Post(func() { modal.Set(true) })
	tt.Key(0, ui.KeyRight)
	if _, ok := tt.Find("Find"); !ok {
		t.Error("no search bar")
	}
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if invoked != 0 || !modal.Peek() || !tt.Focused("Continue") {
		t.Fatalf("dialog focus=%v invoked=%d", tt.Focused("Continue"), invoked)
	}
}

func TestDialogMenuHoverYieldsToTab(t *testing.T) {
	open, modal := ui.NewSignal(false), ui.NewSignal(true)
	tt := testkit.New(t, func() {
		surface.Dialog(modal, surface.DialogOptions{Title: prop.Str("Dialog")}, func() {
			menu.DropdownMenu(open, []menu.MenuGroup{{Items: []menu.Entry{{ID: "one", Label: "One"}}}}, menu.Options{Label: prop.Str("Actions"), Hover: true})
			ui.Button("Middle")
		}, nil, nil)
	}, testkit.WithSize(800, 600), testkit.WithReduceMotion(true)).Tester
	if err := tt.Focus("Actions"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Hover("Actions"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(100 * time.Millisecond)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Middle") {
		t.Fatal("Tab did not move focus")
	}
	tt.Advance(300 * time.Millisecond)
	if open.Peek() || !tt.Focused("Middle") {
		t.Fatal("dwell stole focus")
	}
}

func TestDialogMenuHoverDwell(t *testing.T) {
	for _, mode := range []string{"blur-key", "other-key", "focus", "blur", "trigger-blur", "normal"} {
		t.Run(mode, func(t *testing.T) {
			open, modal := ui.NewSignal(false), ui.NewSignal(true)
			var c *ui.Context
			tt := testkit.New(t, func() {
				c = ui.Current()
				surface.Dialog(modal, surface.DialogOptions{Title: prop.Str("Dialog")}, func() {
					menu.DropdownMenu(open, []menu.MenuGroup{{Items: []menu.Entry{{ID: "one", Label: "One"}}}}, menu.Options{Label: prop.Str("Actions"), Hover: true})
					ui.Button("Middle")
				}, nil, nil)
			}, testkit.WithSize(800, 600), testkit.WithReduceMotion(true)).Tester
			if err := tt.Focus("Middle"); err != nil {
				t.Fatal(err)
			}
			if mode == "blur-key" || mode == "focus" {
				c.Blur()
				tt.Frame()
				if c.FocusInOverlay() {
					t.Fatal("unexpected focus")
				}
			}
			if mode == "trigger-blur" {
				if err := tt.Focus("Actions"); err != nil {
					t.Fatal(err)
				}
			}
			hover := func(label string) {
				if err := tt.Hover(label); err != nil {
					t.Fatal(err)
				}
			}
			hover("Actions")
			tt.Advance(100 * time.Millisecond)
			switch mode {
			case "blur-key", "other-key":
				tt.Key(0, ui.KeyA)
			case "focus":
				if err := tt.Focus("Middle"); err != nil {
					t.Fatal(err)
				}
			case "blur", "trigger-blur":
				c.Blur()
				tt.Frame()
			}
			tt.Advance(400 * time.Millisecond)
			if mode == "normal" {
				if !open.Peek() {
					t.Fatal("normal hover did not open")
				}
				return
			}
			if open.Peek() {
				t.Fatal("dwell opened after keyboard or focus change")
			}
			hover("Middle")
			hover("Actions")
			tt.Advance(time.Second)
			if !open.Peek() {
				t.Fatal("reentry did not open")
			}
		})
	}
}
