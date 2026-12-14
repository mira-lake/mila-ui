package sidebar_test

import (
	"bytes"
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/sidebar"
)

func TestSidebarLiveSlots(t *testing.T) {
	for _, initial := range []bool{false, true} {
		t.Run(fmt.Sprintf("initial=%t", initial), func(t *testing.T) {
			show := ui.NewSignal(initial)
			refresh := ui.NewSignal(false)
			mounts := 0
			h := testkit.New(t, func() {
				sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
					_ = refresh.Get()
					return []sidebar.SidebarNode{{ID: "inbox", Label: "Inbox"}}
				}, sidebar.Options{
					Header: func() {
						ui.Show(show, func() { mounts++; ui.Text("Workspace") })
					},
					Footer: func() {
						ui.Show(show, func() { mounts++; ui.Text("Account") })
					},
					Trailing: func(_ string, row ui.Element) {
						row.Label(func() string {
							if show.Get() {
								return "Inbox with actions"
							}
							return "Inbox"
						})
						ui.Show(show, func() {
							mounts++
							sidebar.RowAction(row, "Create", icons.Plus())
						})
					},
				}).Style(s.Width(280), s.Height(220))
			}, testkit.WithSize(300, 240), testkit.WithReduceMotion(true))
			h.Key(0, ui.KeyTab)
			for _, on := range []bool{initial, !initial, initial} {
				show.Set(on)
				h.Frame()
				_, action := h.Find("Create")
				if h.HasText("Workspace") != on || h.HasText("Account") != on || action != on {
					t.Fatalf("slots visible=%t, want %t", action, on)
				}
				name := "Inbox"
				if on {
					name = "Inbox with actions"
				}
				if !h.Focused(name) {
					t.Fatalf("expected retained focus on %q", name)
				}
				before := mounts
				refresh.Set(!refresh.Peek())
				h.Frame()
				if mounts != before {
					t.Fatal("unrelated update remounted a slot")
				}
				if on {
					h.Key(0, ui.KeyTab)
					if !h.Focused("Create") {
						t.Fatal("mounted action was unreachable")
					}
					h.Key(ui.Shift, ui.KeyTab)
				}
			}
		})
	}
}

func TestSidebarLiveSelectable(t *testing.T) {
	for _, initial := range []bool{false, true} {
		t.Run(fmt.Sprintf("initial=%t", initial), func(t *testing.T) {
			selectable := ui.NewSignal(initial)
			open := false
			selected, toggled := 0, 0
			h := testkit.New(t, func() {
				sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
					return []sidebar.SidebarNode{{
						ID: "group", Label: "Group", Open: &open, Selectable: selectable.Get(),
						Children: []sidebar.SidebarNode{{ID: "doc", Label: "Document"}},
					}}
				}, sidebar.Options{
					SeparateBranchDisclosure: true,
					OnSelect:                 func(string) { selected++ },
					OnToggle:                 func(string, bool) { toggled++ },
				}).Style(s.Width(280), s.Height(220))
			}, testkit.WithSize(300, 240), testkit.WithReduceMotion(true))
			h.Key(0, ui.KeyTab)
			for _, on := range []bool{initial, !initial, initial} {
				selectable.Set(on)
				h.Frame()
				if !h.Focused("Group") {
					t.Fatal("policy change dropped branch focus")
				}
				selected, toggled = 0, 0
				b := h.MustAccessByRole(ui.RoleTreeItem, "Group").Bounds
				wasOpen := open
				h.ClickAt(ui.Point{X: b.X + b.W - 20, Y: b.Y + b.H/2})
				if open == wasOpen || selected != 0 || toggled != 1 {
					t.Fatalf("chevron selectable=%t selected=%d toggled=%d", on, selected, toggled)
				}
				h.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
				if on && (selected != 1 || toggled != 1) || !on && (selected != 0 || toggled != 2) {
					t.Fatalf("body selectable=%t selected=%d toggled=%d", on, selected, toggled)
				}
			}
		})
	}
}

func TestSidebarActionRowDisabledInput(t *testing.T) {
	local, chained, parent := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	var open ui.Element
	hits := 0
	click := func() { hits++ }
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(260), s.Gap(12)).Children(func() {
			ui.Button("Before")
			sidebar.ActionRow("Fixed", nil, sidebar.ActionRowOptions{OnClick: click}).Disabled(true)
			ui.Column().Style(s.Width(s.Fill)).Disabled(parent).Children(func() {
				open = sidebar.ActionRow("Open", nil, sidebar.ActionRowOptions{
					OnClick: click,
				}).Disabled(func() bool { return local.Get() || chained.Get() })
			})
			ui.Button("After")
		})
	}, testkit.WithSize(300, 220))
	assertBlocked := func(name string) {
		t.Helper()
		b := h.MustAccessByRole(ui.RoleButton, name)
		// The accessibility tree reports an ancestor's Disabled state
		// separately from this element's own focusable flag.
		if !b.Disabled || b.Focusable && !parent.Peek() {
			t.Fatalf("disabled %s remains available: %+v", name, b)
		}
		p := ui.Point{X: b.Bounds.X + 40, Y: b.Bounds.Y + 12}
		start, end := int(b.Bounds.Y), int(b.Bounds.Y+b.Bounds.H)
		pixels := func() []byte {
			img := h.Image()
			return img.Pix[img.PixOffset(0, start):img.PixOffset(0, end)]
		}
		rest := bytes.Clone(pixels())
		h.PressButton(p, 0, 1)
		if h.Focused(name) || !bytes.Equal(rest, pixels()) {
			t.Fatalf("disabled %s took focus or painted a press (local=%t chained=%t parent=%t)", name, local.Peek(), chained.Peek(), parent.Peek())
		}
		h.ReleaseButton(p, 0)
		h.Key(0, ui.KeyEnter)
		h.Key(0, ui.KeySpace)
		if hits != 0 {
			t.Fatalf("disabled %s fired %d times", name, hits)
		}
	}
	assertBlocked("Fixed")
	for _, flags := range [][3]bool{{true, false, false}, {true, true, false}, {false, true, false}, {true, true, false}, {true, false, false}, {false, false, true}} {
		local.Set(flags[0])
		chained.Set(flags[1])
		parent.Set(flags[2])
		h.Frame()
		open.Focus()
		if h.Focused("Open") {
			t.Fatalf("disabled action accepted focus with flags %v", flags)
		}
		assertBlocked("Open")
		if err := h.Click("Before"); err != nil {
			t.Fatal(err)
		}
		h.Key(0, ui.KeyTab)
		if !h.Focused("After") {
			t.Fatalf("Tab stopped on a disabled row with flags %v", flags)
		}
		h.MoveTo(ui.Point{X: 290, Y: 210})
		h.SettleFrames(3)
	}
	parent.Set(false)
	h.Key(ui.Shift, ui.KeyTab)
	if !h.Focused("Open") {
		t.Fatal("enabled row did not regain focus")
	}
	local.Set(true)
	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeySpace)
	if h.Focused("Open") || hits != 0 {
		t.Fatal("newly disabled row kept keyboard input")
	}
	local.Set(false)
	b := h.MustFind("Open")
	p := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	h.PressButton(p, 0, 1)
	local.Set(true)
	h.ReleaseButton(p, 0)
	local.Set(false)
	open.Focus()
	h.Key(0, ui.KeyEnter)
	if !h.Focused("Open") || hits != 1 {
		t.Fatalf("re-enabled action fired %d times", hits)
	}
}

func TestSidebarRowActionsTabOrder(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		for _, tree := range []bool{false, true} {
			t.Run(fmt.Sprintf("rtl=%t/tree=%t", rtl, tree), func(t *testing.T) {
				hide, disabled := ui.NewSignal(false), ui.NewSignal(false)
				mounted := ui.NewSignal(true)
				createHidden, createMounted := ui.NewSignal(false), ui.NewSignal(true)
				var hits []string
				actions := func(_ string, row ui.Element) {
					ui.Show(mounted, func() {
						sidebar.RowAction(row, "Open", icons.AppWindow()).Hidden(hide).OnClick(func() { hits = append(hits, "Open") })
					})
					ui.Show(createMounted, func() {
						sidebar.RowAction(row, "Create", icons.Plus()).Hidden(createHidden).Disabled(disabled).OnClick(func() { hits = append(hits, "Create") })
					})
				}
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(280)).Children(func() {
						ui.Button("Before")
						if tree {
							sidebar.Sidebar(nil, []sidebar.SidebarNode{{ID: "group", Label: "Group"}}, sidebar.Options{Trailing: actions}).Style(s.Height(100))
						} else {
							row := ui.Row().Style(s.Width(s.Fill), s.Height(36)).Focusable().Label("Group")
							row.Children(func() { actions("", row) })
						}
						ui.Button("After")
					})
				}, testkit.WithSize(300, 220))
				if rtl {
					h.SetDirection(ui.RightToLeft)
				}
				tab := func(mod ui.Modifiers, want string) {
					t.Helper()
					h.Key(mod, ui.KeyTab)
					if !h.Focused(want) {
						t.Fatalf("Tab with modifiers %v did not reach %s", mod, want)
					}
				}
				tab(0, "Before")
				tab(0, "Group")
				tab(0, "Open")
				h.Key(0, ui.KeyEnter)
				tab(0, "Create")
				h.Key(0, ui.KeyEnter)
				tab(0, "After")
				tab(ui.Shift, "Create")
				tab(ui.Shift, "Open")
				tab(ui.Shift, "Group")
				if len(hits) != 2 || hits[0] != "Open" || hits[1] != "Create" {
					t.Fatalf("activation order %v", hits)
				}
				for _, change := range []struct {
					signal *ui.Signal[bool]
					value  bool
				}{{disabled, true}, {createHidden, true}, {createMounted, false}} {
					tab(0, "Open")
					tab(0, "Create")
					tab(0, "After")
					change.signal.Set(change.value)
					h.Frame()
					tab(ui.Shift, "Open")
					tab(ui.Shift, "Group")
					change.signal.Set(!change.value)
					h.Frame()
				}
				hide.Set(true)
				tab(0, "Create")
				tab(ui.Shift, "Group")
				disabled.Set(true)
				tab(0, "After")
				tab(ui.Shift, "Group")
				hide.Set(false)
				tab(0, "Open")
				tab(0, "After")
				tab(ui.Shift, "Open")
				tab(ui.Shift, "Group")
				tab(ui.Shift, "Before")
				disabled.Set(false)
				mounted.Set(false)
				h.Frame()
				tab(0, "Group")
				tab(0, "Create")
				mounted.Set(true)
				h.Frame()
				tab(ui.Shift, "Open")
				tab(ui.Shift, "Group")
				tab(0, "Open")
				tab(0, "Create")
				tab(0, "After")
				// Returning via Shift+Tab remains possible, but a direct
				// pointer press on the concealed slot still hits the row.
				b := h.MustFind("Create")
				h.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
				if len(hits) != 2 || !h.Focused("Group") {
					t.Fatalf("concealed action intercepted the press: %v", hits)
				}
			})
		}
	}
}
