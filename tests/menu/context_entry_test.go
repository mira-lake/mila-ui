package menu_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestContextMenuKeyboardHostPriority(t *testing.T) {
	for _, nativeOn := range []string{"target", "ancestor"} {
		t.Run(nativeOn, func(t *testing.T) {
			open, native := ui.NewSignal(false), ui.NewSignal(false)
			mounted, disabled := ui.NewSignal(true), ui.NewSignal(false)
			var target ui.Element
			h := testkit.New(t, func() {
				parent := ui.Column().Style(s.Padding(40))
				parent.Children(func() {
					target = ui.Box().Style(s.Size(280, 110), s.Padding(16)).Focusable().Label("Target")
					target.Children(func() { ui.Button("Child") })
					el := target
					if nativeOn == "ancestor" {
						el = parent
					}
					base := ui.ContextMenuBase(el, native)
					base.Popup(func(panel ui.Element) { ui.Text("Host menu") })
					ui.Show(mounted, func() {
						menu.ContextMenu(target, open, []menu.MenuGroup{{Items: []menu.Entry{{ID: "run", Label: "Run"}}}},
							menu.ContextMenuOptions{Disabled: disabled.Get, OnAction: func(string) { t.Fatal("unexpected action") }})
					})
				})
			}, testkit.WithSize(620, 410), testkit.WithReduceMotion(true))
			tt := h.Tester
			for _, name := range []string{"Target", "Child"} {
				h.MustFocus(name)
				tt.RightClickAt(target.Bounds().Center())
				if !open.Peek() || native.Peek() || !tt.HasText("Run") {
					t.Fatal("right click missed the bound menu")
				}
				tt.Key(0, ui.KeyEscape)
				for _, k := range []ui.Key{ui.KeyContextMenu, ui.KeyF10} {
					var mods ui.Modifiers
					if k == ui.KeyF10 {
						mods = ui.Shift
					}
					tt.Key(mods, k)
					if !open.Peek() || native.Peek() || !tt.Focused("Run") {
						t.Errorf("keyboard from %s opened the wrong menu: shared=%v native=%v", name, open.Peek(), native.Peek())
					}
					tt.Key(0, ui.KeyEscape)
					if !tt.Focused(name) {
						t.Fatal("keyboard dismissal lost invoking focus")
					}
				}
			}
			disabled.Set(true)
			tt.Frame()
			tt.Key(ui.Shift, ui.KeyF10)
			if !native.Peek() || open.Peek() {
				t.Fatal("disabled binding intercepted the native menu")
			}
			tt.Key(0, ui.KeyEscape)
			disabled.Set(false)
			mounted.Set(false)
			tt.Frame()
			tt.Key(0, ui.KeyContextMenu)
			if !native.Peek() || open.Peek() {
				t.Fatal("unmount removed the native keyboard handler")
			}
		})
	}
}

func TestContextMenuChildMenuOwnership(t *testing.T) {
	open, native := ui.NewSignal(false), ui.NewSignal(false)
	disabled, mounted := ui.NewSignal(false), ui.NewSignal(true)
	bound := ui.NewSignal(ui.Element{}).OwnedWrite()
	var target, child, other ui.Element
	intercept, intercepted := false, 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(28), s.Gap(20)).Children(func() {
			target = ui.Column().Style(s.Size(300, 120), s.Padding(20))
			target.Children(func() {
				child = ui.Button("Child").OnKey(func(k ui.KeyEvent) bool {
					if intercept && (k.Key == ui.KeyContextMenu || k.Key == ui.KeyF10 && k.Mods == ui.Shift) {
						intercepted++
						return true
					}
					return false
				})
				base := ui.ContextMenuBase(child, native)
				base.Popup(func(ui.Element) { ui.Text("Child menu") })
			})
			other = ui.Button("Other")
			bound.Set(target)
			ui.Show(mounted, func() {
				ui.DynamicOn(bound.Get, func(el ui.Element) {
					menu.ContextMenu(el, open, []menu.MenuGroup{{Items: []menu.Entry{{ID: "run", Label: "Run"}}}},
						menu.ContextMenuOptions{Disabled: disabled.Get, OnAction: func(string) { t.Fatal("unexpected action") }})
				})
			})
		})
	}, testkit.WithSize(620, 410), testkit.WithReduceMotion(true))
	tt := h.Tester
	h.MustFocus("Child")
	check := func(wantBound bool) {
		t.Helper()
		tt.Frame()
		for _, entry := range []string{"right click", "menu key", "Shift+F10"} {
			switch entry {
			case "right click":
				tt.RightClickAt(child.Bounds().Center())
			case "Shift+F10":
				tt.Key(ui.Shift, ui.KeyF10)
			default:
				tt.Key(0, ui.KeyContextMenu)
			}
			if open.Peek() != wantBound || native.Peek() == wantBound || tt.HasText("Child menu") == wantBound {
				t.Fatalf("%s: shared=%v native=%v want shared=%v", entry, open.Peek(), native.Peek(), wantBound)
			}
			if wantBound && entry != "right click" && !tt.Focused("Run") {
				t.Fatal("keyboard did not enter the bound menu")
			}
			tt.Key(0, ui.KeyEscape)
			if !tt.Focused("Child") || open.Peek() || native.Peek() {
				t.Fatal("Escape did not return to the invoking child")
			}
		}
	}
	check(true)
	intercept = true
	tt.Key(0, ui.KeyContextMenu)
	tt.Key(ui.Shift, ui.KeyF10)
	if intercepted != 2 || open.Peek() || native.Peek() {
		t.Fatal("child key handler lost priority")
	}
	intercept = false
	disabled.Set(true)
	check(false)
	disabled.Set(false)
	check(true)
	bound.Set(other)
	check(false)
	bound.Set(target)
	check(true)
	mounted.Set(false)
	check(false)
}

func TestContextMenuKeyboardInitialContent(t *testing.T) {
	for _, mode := range []string{"immediate", "when open", "delayed", "enable", "header"} {
		t.Run(mode, func(t *testing.T) {
			open := ui.NewSignal(false)
			ready := ui.NewSignal(mode == "immediate" || mode == "when open")
			calls := 0
			var tt *ui.Tester
			beforeLayout := false
			h := testkit.New(t, func() {
				target := ui.Button("Target")
				menu.ContextMenu(target, open, func() []menu.MenuGroup {
					if mode == "when open" && !open.Get() {
						return nil
					}
					if !ready.Get() && mode != "enable" {
						return nil
					}
					group := menu.MenuGroup{Items: []menu.Entry{
						{ID: "disabled", Label: "Disabled", Disabled: true},
						{ID: "run", Label: "Run", Disabled: !ready.Get()},
						{ID: "stop", Label: "Stop", Disabled: !ready.Get()},
					}}
					if mode == "header" {
						group.ActionLabel = "Clear"
						group.OnAction = func() { calls++ }
					}
					return []menu.MenuGroup{group}
				}, menu.ContextMenuOptions{OnAction: func(string) { calls++ }})
				ui.Watch(open.Get, func(show, _ bool) {
					if show {
						// Posted work runs before the next frame lays out.
						ui.Current().Post(func() { beforeLayout = tt.Focused("Run") })
					}
				})
			}, testkit.WithSize(520, 380), testkit.WithReduceMotion(true))
			tt = h.Tester
			h.MustFocus("Target")
			tt.Key(0, ui.KeyContextMenu)
			if ready.Peek() && !beforeLayout {
				t.Error("initial command did not own focus before layout")
			}
			ready.Set(true)
			tt.Frame()
			want := "Run"
			if mode == "header" {
				want = "Clear"
			}
			if !tt.Focused(want) || calls != 0 {
				t.Fatalf("wanted focus on %q without activation, calls=%d", want, calls)
			}
			tt.Key(0, ui.KeyEnd)
			if !tt.Focused("Stop") {
				t.Fatal("End did not move focus")
			}
			tt.Key(0, ui.KeyEnter)
			if open.Peek() || calls != 1 {
				t.Fatalf("confirmation: open=%v, calls=%d", open.Peek(), calls)
			}
		})
	}
}

func TestContextMenuKeyboardPointStaysInView(t *testing.T) {
	for _, move := range []string{"translate", "scale", "scroll", "collapse"} {
		t.Run(move, func(t *testing.T) {
			open := ui.NewSignal(false)
			angle := ui.NewSignal(float32(0))
			scroll := ui.NewScrollState()
			var target ui.Element
			h := testkit.New(t, func() {
				ui.ScrollView().Style(s.Size(s.Fill, s.Fill), s.Padding(20)).TrackScroll(scroll).Children(func() {
					ui.Box().Style(s.Height(40), s.NoShrink(true))
					target = ui.Box().Style(s.Size(300, 200), s.NoShrink(true)).Focusable().Label("Target")
					switch move {
					case "translate":
						target.Style(s.Y(-130))
					case "scale":
						target.Style(s.Scale(.65))
					case "collapse":
						target.Style(s.RotateY(angle))
					}
					menu.ContextMenu(target, open, []menu.MenuGroup{{Items: []menu.Entry{{ID: "run", Label: "Run"}}}},
						menu.ContextMenuOptions{Label: prop.Str("Commands"), OnAction: func(string) {}})
					ui.Box().Style(s.Height(500), s.NoShrink(true))
				})
			}, testkit.WithSize(640, 380), testkit.WithReduceMotion(true))
			tt := h.Tester
			h.MustFocus("Target")
			tt.Key(ui.Shift, ui.KeyF10)
			if !open.Peek() || !tt.Focused("Run") {
				t.Fatal("keyboard menu did not open on the command")
			}
			if move == "collapse" {
				angle.Set(90)
				h.SettleFrames(3)
				if open.Peek() || tt.HasText("Run") || tt.FrameRequested() {
					t.Fatal("menu left behind after its target collapsed")
				}
				return
			}
			if move == "scroll" {
				scroll.ScrollTo(0, 170)
				h.SettleFrames(3)
			}
			r := target.Bounds()
			if r.Y+r.H <= 0 {
				t.Fatal("target must remain partially visible")
			}
			if move == "scroll" && !open.Peek() {
				if tt.HasText("Run") {
					t.Fatal("closed popup remained visible")
				}
				return
			}
			p := menuAccess(t, tt, ui.RoleMenu, "Commands").Bounds
			want := max(float32(12), r.Y+min(r.H, 32))
			if p.Y < 12 || p.Y+p.H > 380-12 || math.Abs(float64(p.Y-want)) > .001 || p.H <= 0 {
				t.Errorf("target=%+v produced keyboard panel %+v", r, p)
			}
		})
	}
}

func TestContextMenuKeyboardReopenAtPointer(t *testing.T) {
	open := ui.NewSignal(false)
	dismisses := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(32)).Children(func() {
			target := ui.ButtonBase().Style(s.Size(400, 140)).Label("Target")
			menu.ContextMenu(target, open, []menu.MenuGroup{{Items: []menu.Entry{{ID: "run", Label: "Run"}}}},
				menu.ContextMenuOptions{Label: prop.Str("Commands"), Width: 160, OnAction: func(string) {},
					OnDismiss: func() { dismisses++; open.Set(dismisses == 1) }})
		})
	}, testkit.WithSize(640, 380), testkit.WithReduceMotion(true))
	tt := h.Tester
	h.MustFocus("Target")
	tt.Key(ui.Shift, ui.KeyF10)
	pt := ui.Point{X: 330, Y: 140}
	tt.RightClickAt(pt)
	p := menuAccess(t, tt, ui.RoleMenu, "Commands").Bounds
	if p.X != pt.X || p.Y != pt.Y || tt.Focused("Run") || dismisses != 1 {
		t.Fatalf("right click at %v after reopen: panel=%+v first=%v dismisses=%d", pt, p, tt.Focused("Run"), dismisses)
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || dismisses != 2 || !tt.Focused("Target") {
		t.Fatalf("pointer close: open=%v dismisses=%d focused=%v", open.Peek(), dismisses, tt.Focused("Target"))
	}
}

func TestContextMenuKeyboardRespectsModal(t *testing.T) {
	open, modal, native := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	h := testkit.New(t, func() {
		target := ui.Column().Style(s.Size(300, 150)).Focusable().Label("Target")
		target.Children(func() { ui.Button("Child") })
		menu.ContextMenu(target, open, []menu.MenuGroup{{Items: []menu.Entry{{ID: "run", Label: "Run"}}}},
			menu.ContextMenuOptions{OnAction: func(string) { t.Fatal("unexpected action") }})
		ui.Dialog(modal, func(panel ui.Element) {
			child := ui.Button("Inside").AutoFocus()
			base := ui.ContextMenuBase(child, native)
			base.Popup(func(ui.Element) { ui.Text("Inside command") })
		})
	}, testkit.WithSize(600, 400), testkit.WithReduceMotion(true))
	tt := h.Tester
	h.MustFocus("Child")
	modal.Set(true)
	h.SettleFrames(2)
	tt.Key(ui.Shift, ui.KeyF10)
	if open.Peek() || !native.Peek() {
		t.Fatal("context binding took input from a modal")
	}
	tt.Key(0, ui.KeyEscape)
	modal.Set(false)
	h.SettleFrames(2)
	tt.Key(ui.Shift, ui.KeyF10)
	if !open.Peek() || !tt.Focused("Run") {
		t.Fatal("shortcut did not resume on return from modal")
	}
}

func TestContextMenuDelayedContentDoesNotTakeFocusBack(t *testing.T) {
	open, ready := ui.NewSignal(false), ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			target := ui.Button("Target")
			menu.ContextMenu(target, open, func() []menu.MenuGroup {
				if !ready.Get() {
					return nil
				}
				return []menu.MenuGroup{{Items: []menu.Entry{{ID: "run", Label: "Run"}}}}
			}, menu.ContextMenuOptions{OnAction: func(string) { t.Fatal("unexpected action") }})
			ui.Button("Other")
		})
	}, testkit.WithSize(520, 350), testkit.WithReduceMotion(true))
	tt := h.Tester
	h.MustFocus("Target")
	tt.Key(0, ui.KeyContextMenu)
	h.MustFocus("Other")
	ready.Set(true)
	h.SettleFrames(3)
	if !tt.Focused("Other") || tt.FrameRequested() {
		t.Fatal("late menu content stole focus or kept scheduling frames")
	}
}
