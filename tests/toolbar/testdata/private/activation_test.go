package toolbar

import (
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

func TestBranchRowSkipsKeyMachineAndPrepare(t *testing.T) {
	ui.TakeTurn(t)
	var menu overflowMenu
	disabled := ui.NewSignal(false)
	pressed := ui.NewSignal(false)
	reads := 0
	var clicks int
	var branch ui.Element
	var keyPosted, releasePosted bool
	var tt *ui.Tester

	tt = ui.NewTester(func() {
		ui.Watch(pressed.Get, func(down, prev bool) {
			if prev && !down && tt != nil {
				releasePosted = tt.FrameRequested()
			}
		})
		ui.Row().Style(s.Padding(12), s.Gap(8)).Children(func() {
			ui.Button("Other").Style(s.Width(80), s.Height(34))
			row := ui.Box().Focusable().Style(s.Width(120), s.Height(34)).Label("Branch").OnClick(func() { clicks++ })
			branch = row
			row.OnKey(func(ui.KeyEvent) bool {
				if tt != nil && tt.FrameRequested() {
					keyPosted = true
				}
				return false
			})
			bindItemClick(ui.Current(), row, func() Item {
				reads++
				return Item{ID: "branch", Label: "Branch"}
			}, nil, func() bool { return !disabled.Peek() }, pressed, false, &rowPress{
				menu:     &menu,
				disabled: disabled,
				branch:   &ui.MenuParts{},
				target:   &menuTarget{},
			})
		})
	}, 320, 120)
	defer tt.Close()

	tt.Frame()
	if err := tt.Focus("Branch"); err != nil {
		t.Fatal(err)
	}

	reads = 0
	keyPosted = false
	tt.KeyPress(0, ui.KeySpace)
	tt.KeyRelease(0, ui.KeySpace)
	tt.KeyPress(0, ui.KeyEnter)
	tt.KeyRelease(0, ui.KeyEnter)
	if reads != 0 || keyPosted {
		t.Fatalf("branch row ran key state machine or posted work: reads=%d keyPosted=%v", reads, keyPosted)
	}

	branchInfo, ok := tt.AccessNamed("Branch")
	if !ok {
		t.Fatal("missing Branch node")
	}
	pt := branchInfo.Bounds.Center()

	// Valid pointer press and release should keep press tracking without scheduling prepare cleanup.
	releasePosted = false
	clicks = 0
	tt.Press(pt, 0)
	if !pressed.Peek() || menu.activePress != pressed {
		t.Fatalf("branch press not armed: pressed=%v active=%v", pressed.Peek(), menu.activePress == pressed)
	}
	tt.Release(pt)
	if pressed.Peek() || menu.activePress != nil {
		t.Fatalf("branch press not cleared on release: pressed=%v active=%v", pressed.Peek(), menu.activePress != nil)
	}
	if releasePosted {
		t.Fatal("valid branch release scheduled consumerless prepare cleanup")
	}
	if clicks != 1 {
		t.Fatalf("valid branch clicks=%d", clicks)
	}

	// Blur during pointer press cancels active press and suppresses release.
	tt.Press(pt, 0)
	if !pressed.Peek() || menu.activePress != pressed {
		t.Fatal("branch press before blur not armed")
	}
	if err := tt.Focus("Other"); err != nil {
		t.Fatal(err)
	}
	if pressed.Peek() || menu.activePress != nil {
		t.Fatalf("blur did not cancel branch press: pressed=%v active=%v", pressed.Peek(), menu.activePress != nil)
	}
	tt.Release(pt)
	if clicks != 1 {
		t.Fatalf("blur invalid release clicks=%d", clicks)
	}

	// Reinstall the probe after the native branch handler was restored.
	branch.OnClick(func() { clicks++ })
	tt.Press(pt, 0)
	if !pressed.Peek() || menu.activePress != pressed {
		t.Fatal("branch press before disable not armed")
	}
	disabled.Set(true)
	tt.Frame()
	if pressed.Peek() || menu.activePress != nil {
		t.Fatalf("disable did not cancel branch press: pressed=%v active=%v", pressed.Peek(), menu.activePress != nil)
	}
	tt.Release(pt)
	if clicks != 1 {
		t.Fatalf("disabled invalid release clicks=%d", clicks)
	}
}

func TestClicklessSpaceReleaseAllowsFollowUpActivations(t *testing.T) {
	for _, placement := range []string{"inline", "overflow"} {
		for _, toggle := range []bool{false, true} {
			for _, followUp := range []string{"enter", "pointer", "direct"} {
				name := fmt.Sprintf("%s/toggle=%t/%s", placement, toggle, followUp)
				t.Run(name, func(t *testing.T) {
					ui.TakeTurn(t)
					sigA := ui.NewSignal(false)
					sigB := ui.NewSignal(false)
					currentSig := ui.NewSignal(sigA)
					disabled := ui.NewSignal(false)
					pressed := ui.NewSignal(false)
					var menu overflowMenu
					var calls []string
					var elemInputs int
					var lblBounds ui.Rect

					tt := ui.NewTester(func() {
						c := ui.Current()
						ui.Untrack(c.KeysDown)
						ui.Row().Style(s.Padding(12), s.Gap(8)).Children(func() {
							lbl := ui.Text("DirectTrigger").Style(s.Width(100), s.Height(34))
							elem := ui.ButtonBase().Role(ui.RoleSwitch).Style(s.Width(100), s.Height(34)).Label("Sync")
							elem.LabelledBy(lbl)
							mount.ObserveInput(elem, func(ui.InputEvent) {
								elemInputs++
							})
							var rp *rowPress
							if placement == "overflow" {
								rp = &rowPress{menu: &menu, disabled: disabled}
							}
							bindItemClick(c, elem, func() Item {
								it := Item{
									ID:      "sync",
									Label:   "Sync",
									OnClick: func() { calls = append(calls, "click") },
								}
								if toggle {
									it.Checked = currentSig.Get()
								}
								return it
							}, func(id string) {
								calls = append(calls, id)
							}, func() bool {
								return !disabled.Peek()
							}, pressed, toggle, rp)
						})
					}, 320, 120)
					defer tt.Close()

					tt.Frame()
					var ok bool
					if lblBounds, ok = tt.Find("DirectTrigger"); !ok {
						t.Fatal("missing label bounds")
					}
					tt.Key(0, ui.KeyTab)
					if !tt.Focused("DirectTrigger") && !tt.Focused("Sync") {
						t.Fatal("failed to focus target control")
					}
					tt.KeyPress(0, ui.KeySpace)
					currentSig.Set(sigB)
					tt.SetFocused(false)
					tt.SetFocused(true)
					tt.KeyRelease(0, ui.KeySpace)
					if sigA.Peek() || sigB.Peek() || len(calls) != 0 {
						t.Fatalf("clickless Space release unexpectedly activated: sigA=%v sigB=%v calls=%v", sigA.Peek(), sigB.Peek(), calls)
					}

					elemInputs = 0
					switch followUp {
					case "enter":
						tt.Key(0, ui.KeyEnter)
					case "pointer":
						info, ok := tt.AccessByRole(ui.RoleSwitch, "DirectTrigger")
						if !ok {
							t.Fatal("missing Switch node")
						}
						tt.ClickAt(info.Bounds.Center())
					case "direct":
						// LabelledBy on a toggle/switch role invokes engine.activate directly,
						// exercising the same no-held-target click path as assistive activation.
						tt.ClickAt(lblBounds.Center())
						if elemInputs != 0 {
							t.Fatalf("direct activation unexpectedly delivered %d input events to target", elemInputs)
						}
					}

					if !slices.Equal(calls, []string{"click", "sync"}) {
						t.Fatalf("follow-up %s failed: calls=%v", followUp, calls)
					}
					if toggle && (!sigB.Peek() || sigA.Peek()) {
						t.Fatalf("follow-up %s wrote wrong signal: sigA=%v sigB=%v", followUp, sigA.Peek(), sigB.Peek())
					}
				})
			}
		}
	}
}

func TestDirectActivationOnUnownedSpaceUp(t *testing.T) {
	ui.TakeTurn(t)
	var menu overflowMenu
	var post func(func())
	var calls int
	tt := ui.NewTester(func() {
		c := ui.Current()
		post = c.Post
		ui.Row().Style(s.Padding(12), s.Gap(8)).Children(func() {
			label := ui.Text("Direct").Style(s.Width(100), s.Height(34))
			elem := ui.ButtonBase().Role(ui.RoleSwitch).Style(s.Width(100), s.Height(34)).LabelledBy(label)
			bindItemClick(c, elem, func() Item {
				return Item{ID: "sync", Label: "Sync", OnClick: func() { calls++ }}
			}, nil, func() bool { return true }, ui.NewSignal(false), false, &rowPress{
				menu: &menu, disabled: ui.NewSignal(false),
			})
		})
	}, 320, 120)
	defer tt.Close()
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.KeyPress(ui.Shift, ui.KeySpace)
	pt, ok := tt.Find("Direct")
	if !ok {
		t.Fatal("missing label")
	}
	// A label activates its switch directly, before any posted click restoration.
	post(func() { tt.ClickAt(pt.Center()) })
	tt.KeyRelease(ui.Shift, ui.KeySpace)
	if calls != 1 {
		t.Fatalf("direct calls=%d", calls)
	}
}
