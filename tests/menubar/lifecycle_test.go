package menubar_test

import (
	"runtime"
	"testing"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/menubar"
)

func TestMenuBarPreopenReturnsToTrigger(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEscape, ui.KeyTab} {
		open := ui.NewSignal("edit")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill)).Children(func() {
				ui.Button("Before").Focus()
				menubar.MenuBar(open, barMenus(nil), menubar.Options{OnAction: func(string) {}})
				ui.Button("After")
			})
		}, testkit.WithSize(500, 320))
		if !menuAccess(t, h.Tester, ui.RoleMenu, "Edit").Focused || h.Focused("Copy") {
			t.Fatal("opening did not give the unhighlighted panel keyboard focus")
		}
		h.Key(0, key)
		if open.Peek() != "" || !h.Focused("Edit") {
			t.Errorf("%v returned focus to Edit=%v Before=%v open=%q", key, h.Focused("Edit"), h.Focused("Before"), open.Peek())
		}
		h.Key(0, ui.KeyTab)
		if !h.Focused("After") {
			t.Errorf("Tab after %v did not leave the bar", key)
		}
	}
}

func TestMenuBarReattachWithOpenRequest(t *testing.T) {
	first, next := ui.NewSignal("file"), ui.NewSignal("edit")
	owner := ui.NewSignal(first)
	hidden := ui.NewSignal(false)
	menus := barMenus(nil)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill)).Hidden(hidden).Children(func() {
			ui.DynamicOn(owner.Get, func(sig *ui.Signal[string]) {
				menubar.MenuBar(sig, menus, menubar.Options{OnAction: func(string) {}})
			})
		})
	}, testkit.WithSize(500, 320))
	if !h.HasText("New file") {
		t.Fatal("first popup did not open")
	}
	checkIdle := func() {
		t.Helper()
		if h.FrameRequested() || h.Animating() || h.Timers() != 0 {
			t.Fatalf("menu still scheduled work: frame=%t animating=%t timers=%d", h.FrameRequested(), h.Animating(), h.Timers())
		}
	}
	owner.Set(nil)
	h.SettleFrames(2)
	if first.Peek() != "" || h.HasText("File") {
		t.Fatal("first binding was not retired")
	}
	menus[2].Label = "Changed after mount"
	owner.Set(next)
	h.SettleFrames(2)
	if next.Peek() != "edit" || !h.HasText("Changed after mount") || !h.HasText("Copy") || h.HasText("New file") {
		t.Fatalf("reattached open=%q texts=%v", next.Peek(), h.Texts())
	}
	checkIdle()
	h.Key(0, ui.KeyEscape)
	if next.Peek() != "" || !h.Focused("Changed after mount") {
		t.Fatal("Escape did not return to the reattached trigger")
	}
	checkIdle()
	menuClick(t, h.Tester, "File")
	hidden.Set(true)
	h.SettleFrames(2)
	if next.Peek() != "" || h.HasText("New file") {
		t.Fatal("hiding the reattached bar left a popup open")
	}

	owner.Set(nil)
	h.Frame()
	first.Set("file")
	owner.Set(first)
	h.SettleFrames(2)
	if first.Peek() != "" || h.HasText("New file") {
		t.Fatal("reattaching inside a hidden route kept the request")
	}
	hidden.Set(false)
	h.SettleFrames(2)
	if h.HasText("New file") {
		t.Fatal("showing the route resurrected the hidden request")
	}

	// An already closed binding has no request change to cancel a frame loop.
	hidden.Set(true)
	owner.Set(nil)
	h.Frame()
	owner.Set(next)
	h.SettleFrames(3)
	checkIdle()
}

func TestMenuBarReattachUsesLatestRequest(t *testing.T) {
	owner := ui.NewSignal[*ui.Signal[string]](nil)
	h := testkit.New(t, func() {
		ui.DynamicOn(owner.Get, func(sig *ui.Signal[string]) {
			menubar.MenuBar(sig, barMenus(nil), menubar.Options{OnAction: func(string) {}})
		})
	}, testkit.WithSize(500, 320))
	open := ui.NewSignal("file")
	owner.Set(open)
	open.Set("edit")
	h.SettleFrames(2)
	if open.Peek() != "edit" || !h.HasText("Copy") {
		t.Fatalf("request changed before layout: open=%q texts=%v", open.Peek(), h.Texts())
	}
	h.Key(0, ui.KeyDown)
	if !h.Focused("Copy") {
		t.Fatal("Down did not highlight the first item")
	}
	next := ui.NewSignal("edit")
	owner.Set(next)
	h.Frame()
	if open.Peek() != "" || next.Peek() != "edit" || !h.HasText("Copy") {
		t.Fatal("rebinding open popup lost target state")
	}
	h.Key(0, ui.KeyEscape)
	if next.Peek() != "" || !h.Focused("Edit") {
		t.Fatal("rebinding lost the return target")
	}
}

func TestMenuBarUnboundSkipsMenuSource(t *testing.T) {
	owner := ui.NewSignal[*ui.Signal[string]](nil)
	revision := ui.NewSignal("First")
	reads := 0
	menus := func() []menubar.MenuBarMenu {
		reads++
		if owner.Get() == nil {
			t.Error("menu source called without a binding")
		}
		return []menubar.MenuBarMenu{{ID: "file", Label: revision.Get()}}
	}
	if menubar.MenuBar(nil, menus, menubar.Options{}).Valid() {
		t.Fatal("missing binding rendered a control")
	}
	h := testkit.New(t, func() {
		ui.DynamicOn(owner.Get, func(sig *ui.Signal[string]) {
			menubar.MenuBar(sig, menus, menubar.Options{})
		})
	}, testkit.WithSize(500, 320))
	if reads != 0 {
		t.Errorf("initial reads=%d, want 0", reads)
	}
	owner.Set(ui.NewSignal(""))
	h.Frame()
	if !h.HasText("First") {
		t.Fatal("first binding did not render")
	}
	before := reads
	owner.Set(nil)
	h.Frame()
	revision.Set("Second")
	h.Frame()
	if reads != before {
		t.Errorf("unbound reads=%d", reads-before)
	}
	owner.Set(ui.NewSignal(""))
	h.Frame()
	if !h.HasText("Second") || h.HasText("First") {
		t.Fatal("reattaching did not load the current menus")
	}
}

func TestMenuBarClosedPopupReleasesSubtree(t *testing.T) {
	open := ui.NewSignal("")
	items := barMenus(nil)
	branch := make([]menu.MenuGroup, 256)
	branch[0] = items[0].Groups[0].Items[1].Children[0]
	items[0].Groups[0].Items[1].Children = branch
	old := weak.Make(&branch[0])
	menus := ui.NewSignalFunc(items, nil)
	h := testkit.New(t, func() {
		menubar.MenuBar(open, menus, menubar.Options{OnAction: func(string) {}})
	}, testkit.WithSize(500, 320))
	menuClick(t, h.Tester, "File")
	h.Key(0, ui.KeyEscape)
	menuClick(t, h.Tester, "File")
	menuClick(t, h.Tester, "Recent")
	if !h.HasText("Project") {
		t.Fatal("same-source reopen lost submenu")
	}
	h.Key(0, ui.KeyEscape)
	h.Key(0, ui.KeyEscape)
	if open.Peek() != "" || h.HasText("Project") {
		t.Fatal("submenu did not close")
	}
	menus.Set(barMenus(nil))
	h.SettleFrames(2)
	for range 3 {
		runtime.GC()
	}
	if old.Value() != nil {
		t.Fatal("closed popup retained the replaced submenu")
	}
	runtime.KeepAlive(h)
}

func TestMenuBarUnavailableDoesNotTakeExternalFocus(t *testing.T) {
	for _, reason := range []string{"closed", "missing", "disabled", "hidden"} {
		t.Run(reason, func(t *testing.T) {
			open := ui.NewSignal(map[string]string{"missing": "missing", "disabled": "blocked", "hidden": "file"}[reason])
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill)).Children(func() {
					ui.Button("Before").Focus()
					ui.Column().Hidden(reason == "hidden").Children(func() {
						menubar.MenuBar(open, barMenus(nil), menubar.Options{OnAction: func(string) {}})
					})
				})
			}, testkit.WithSize(500, 320))
			h.SettleFrames(2)
			if !h.Focused("Before") || open.Peek() != "" {
				t.Fatalf("unavailable popup: focus outside=%t open=%q", h.Focused("Before"), open.Peek())
			}
		})
	}
}

func TestMenuBarInertOrHiddenRejectsProgrammaticOpen(t *testing.T) {
	for _, inert := range []bool{false, true} {
		name := "hidden"
		if inert {
			name = "inert"
		}
		t.Run(name, func(t *testing.T) {
			open := ui.NewSignal("")
			blocked := ui.NewSignal(true)

			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill)).Children(func() {
					ui.Button("Before").Focus()
					holder := ui.Column()
					if inert {
						holder.IgnoreInput(blocked.Get)
					} else {
						holder.Hidden(blocked.Get)
					}
					holder.Children(func() {
						menubar.MenuBar(open, barMenus(nil), menubar.Options{OnAction: func(string) {}})
					})
				})
			}, testkit.WithSize(500, 320))

			open.Set("file")
			h.SettleFrames(2)
			if open.Peek() != "" || h.HasText("New") {
				t.Fatalf("programmatic open on %s MenuBar kept openID=%q hasNew=%v", name, open.Peek(), h.HasText("New"))
			}

			blocked.Set(false)
			h.SettleFrames(2)
			if open.Peek() != "" || h.HasText("New") {
				t.Fatalf("unblocking %s MenuBar unexpectedly opened popup: open=%q hasNew=%v", name, open.Peek(), h.HasText("New"))
			}
		})
	}
}
