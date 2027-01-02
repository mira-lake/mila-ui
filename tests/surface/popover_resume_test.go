package surface_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func TestPopoverResume(t *testing.T) {
	for _, cause := range []string{"resize", "scroll"} {
		for _, action := range []string{"click", "focus", "stay", "anchor", "toggle", "escape", "shortcut", "passive", "nested", "nested-stay", "overlay", "veto", "reopen", "left-before"} {
			t.Run(cause+"/"+action, func(t *testing.T) {
				checkPopoverResume(t, cause, action)
			})
		}
	}
}

func checkPopoverResume(t *testing.T, cause, action string) {
	open, extra := ui.NewSignal(false), ui.NewSignal(false)
	draft, host := ui.NewSignal(""), ui.NewSignal("")
	var c *ui.Context
	var other *ui.TextInputElement
	var scroller, anchor ui.Element
	var sent []string
	dismiss, builds, shortcuts := 0, 0, 0
	h := testkit.New(t, func() {
		c = ui.Current()
		size := c.Size()
		ui.Shortcut(ui.Ctrl, ui.KeyK, func() { open.Set(true) })
		ui.Row().Style(s.Size(s.Fill, s.Fill), s.Align(s.Center)).Children(func() {
			scroller = ui.ScrollView().Style(s.Width(200), s.Height(s.Fill))
			scroller.Children(func() {
				height := func() float32 { return size.Get().Height }
				ui.Column().Style(s.Height(height), s.NoShrink(true), s.Justify(s.Center)).Children(func() {
					anchor = ui.Button("Details").Style(s.Height(216)).OnClick(func() { open.Set(!open.Peek()) })
					surface.PopoverWith(anchor, open, surface.PopoverOptions{
						OnDismiss: func() {
							dismiss++
							if action == "veto" {
								open.Set(true)
							}
						},
					}, func() {
						builds++
						ui.Shortcut(ui.Ctrl, ui.KeyS, func() { shortcuts++ })
						ed := ui.TextInput(draft)
						ed.OnSubmit(func() { sent = append(sent, "draft") }).Label("Draft")
						if action != "passive" {
							ed.AutoFocus()
						}
						if action == "nested" || action == "nested-stay" {
							menu := ui.NewSignal(false)
							button := ui.Button("Choose").OnClick(func() { menu.Set(true) })
							ui.PopoverBase(button, menu, func(panel ui.Element) { ui.Button("Choice").AutoFocus() })
						}
					})
				})
				ui.Box().Style(s.Height(600), s.NoShrink(true))
			})
			other = ui.TextInput(host)
			other.OnSubmit(func() { sent = append(sent, "host") }).Label("Host").Style(s.Width(160))
			ui.PopoverBase(ui.Button("More"), extra, func(panel ui.Element) {
				ui.TextInput(host).OnSubmit(func() { sent = append(sent, "extra") }).Label("Extra").AutoFocus()
			})
		})
	}, testkit.WithSize(520, 540), testkit.WithReduceMotion(true))
	if action == "shortcut" || action == "passive" {
		h.MustClick("Host")
		h.Key(ui.Ctrl, ui.KeyK)
	} else {
		h.MustClick("Details")
	}
	h.SettleFrames(3)
	if action != "passive" {
		h.Type("abc")
		if !h.Focused("Draft") || draft.Peek() != "abc" {
			t.Fatal("draft setup")
		}
	}
	if action == "nested" || action == "nested-stay" {
		h.MustClick("Choose")
		h.SettleFrames(2)
		if !h.Focused("Choice") {
			t.Fatal("nested focus")
		}
	}
	if action == "left-before" {
		other.Focus()
	}
	if cause == "scroll" {
		scroller.ScrollTo(0, 560)
	} else {
		h.Resize(520, 240)
	}
	h.SettleFrames(4)
	h.Key(ui.Ctrl, ui.KeyS)
	if h.HasText("Draft") || h.Focused("Draft") || !open.Peek() || dismiss != 0 || shortcuts != 0 {
		t.Fatalf("suspension: focused=%v open=%v dismissed=%d shortcuts=%d", h.Focused("Draft"), open.Peek(), dismiss, shortcuts)
	}
	switch action {
	case "click", "veto", "nested":
		h.MustClick("Host")
	case "focus", "reopen":
		other.Focus()
		if action == "reopen" {
			open.Set(false)
			h.Frame()
			open.Set(true)
		}
	case "overlay":
		extra.Set(true)
		h.SettleFrames(3)
	case "anchor":
		other.Focus()
		anchor.Focus(ui.FocusOptions{PreventScroll: true})
	case "toggle":
		if cause == "resize" {
			h.MustClick("Details")
		} else {
			// The scrolled-out trigger still accepts keyboard activation.
			h.Key(0, ui.KeyEnter)
		}
	case "escape":
		h.Key(0, ui.KeyEscape)
	}
	wantFocus := "Details"
	switch action {
	case "click", "focus", "shortcut", "passive", "veto", "nested", "reopen", "left-before":
		wantFocus = "Host"
	case "overlay":
		wantFocus = "Extra"
	}
	if wantFocus != "Details" {
		h.Type("x")
	}
	focused := h.Focused(wantFocus)
	if action == "nested-stay" {
		// The inner layer held focus when both layers closed.
		focused = !c.Root().FocusWithin() && !c.FocusInOverlay()
		wantFocus = "none"
	}
	if !focused || dismiss != 0 || open.Peek() != (action != "toggle") || (wantFocus == "Host" || wantFocus == "Extra") && host.Peek() != "x" {
		t.Fatalf("before restore: want focus=%q open=%v dismissed=%d host=%q", wantFocus, open.Peek(), dismiss, host.Peek())
	}
	if cause == "scroll" {
		scroller.ScrollTo(0, 0)
	} else {
		h.Resize(520, 540)
	}
	h.SettleFrames(4)
	wantOpen, wantDismiss, submit := true, 0, "draft"
	switch action {
	case "click", "focus", "shortcut", "nested":
		wantOpen, wantDismiss, submit = false, 1, "host"
	case "overlay":
		wantOpen, wantDismiss, submit = false, 1, "extra"
	case "veto":
		wantDismiss = 1
	case "passive":
		submit = "host"
	case "toggle":
		wantOpen = false
		submit = ""
	}
	if submit == "draft" {
		wantFocus = "Draft"
		h.Type("z")
		if draft.Peek() != "abcz" {
			t.Errorf("resumed draft=%q", draft.Peek())
		}
	}
	wantBuilds := 1
	if wantOpen {
		wantBuilds++
	}
	if !h.Focused(wantFocus) || open.Peek() != wantOpen || dismiss != wantDismiss || h.HasText("Draft") != wantOpen || builds != wantBuilds {
		t.Errorf("restore: want focus=%q actual focus matches=%v open=%v dismissed=%d builds=%d", wantFocus, h.Focused(wantFocus), open.Peek(), dismiss, builds)
	}
	h.Key(0, ui.KeyEnter)
	if submit == "" {
		if len(sent) != 0 || !open.Peek() {
			t.Errorf("trigger Enter: sent=%v open=%v", sent, open.Peek())
		}
	} else if len(sent) != 1 || sent[0] != submit {
		t.Errorf("Enter sent=%v want %s", sent, submit)
	}
}

func TestPopoverRebindFromFocusedContent(t *testing.T) {
	open := ui.NewSignal(false)
	anchor := ui.NewSignal(ui.Element{}).OwnedWrite()
	dismiss, builds := 0, 0
	h := testkit.New(t, func() {
		first := ui.Button("First").OnClick(func() { open.Set(true) })
		second := ui.Button("Second")
		anchor.Set(first)
		surface.PopoverWith(ui.Element{}, open, surface.PopoverOptions{
			AnchorReader: anchor, OnDismiss: func() { dismiss++ },
		}, func() {
			builds++
			ui.Button("Next").AutoFocus().OnClick(func() { anchor.Set(second) })
		})
	})
	h.SettleFrames(3)
	h.MustClick("First")
	h.SettleFrames(3)
	if !h.Focused("Next") {
		t.Fatal("missing initial focus")
	}
	h.MustClick("Next")
	h.SettleFrames(5)
	if !open.Peek() || dismiss != 0 || builds != 2 || !h.Focused("Next") {
		t.Fatalf("open=%v dismiss=%d builds=%d firstFocused=%t", open.Peek(), dismiss, builds, h.Focused("First"))
	}
}

func TestPopoverRebindFocusReturn(t *testing.T) {
	for _, mode := range []string{"shortcut", "child", "resume", "tab back", "host transfer", "host return"} {
		t.Run(mode, func(t *testing.T) {
			open, hidden := ui.NewSignal(false), ui.NewSignal(mode != "shortcut" && mode != "child")
			anchor := ui.NewSignal(ui.Element{}).OwnedWrite()
			var first, host ui.Element
			dismiss := 0
			h := testkit.New(t, func() {
				host = ui.TextInput(ui.NewSignal("")).Label("Host")
				ui.Shortcut(ui.Ctrl, ui.KeyK, func() { open.Set(true) })
				first = ui.Button("First").OnClick(func() { open.Set(true) })
				if mode == "child" {
					first = ui.Column().Children(func() { ui.Button("Child").OnClick(func() { open.Set(true) }) })
				}
				second := ui.Button("Second").Hidden(hidden)
				ui.Button("After")
				anchor.Set(first)
				surface.PopoverWith(ui.Element{}, open, surface.PopoverOptions{
					AnchorReader: anchor, OnDismiss: func() { dismiss++ },
				}, func() {
					ui.Button("Next").AutoFocus().OnClick(func() { anchor.Set(second) })
				})
			})
			h.SettleFrames(3)
			switch mode {
			case "shortcut", "host transfer", "resume":
				h.MustFocus("Host")
				h.Key(ui.Ctrl, ui.KeyK)
			case "child":
				h.MustClick("Child")
			default:
				h.MustClick("First")
			}
			h.SettleFrames(3)
			if !h.Focused("Next") {
				t.Fatal("initial focus")
			}
			h.MustClick("Next")
			h.SettleFrames(4)
			if mode == "resume" {
				if h.Focused("Host") || h.HasText("Next") || !open.Peek() {
					t.Fatal("rebind returned focus to the opener while suspended")
				}
				hidden.Set(false)
				h.SettleFrames(4)
			}
			if !hidden.Peek() {
				if !open.Peek() || dismiss != 0 || !h.Focused("Next") {
					t.Fatalf("open=%t dismiss=%d", open.Peek(), dismiss)
				}
				return
			}
			if mode == "tab back" {
				first.Focus()
				h.Frame()
				h.Key(0, ui.KeyTab)
				h.Key(ui.Shift, ui.KeyTab)
			} else {
				host.Focus()
				h.Frame()
				first.Focus()
				h.Frame()
			}
			if !h.Focused("First") || !open.Peek() {
				t.Fatal("focus not on first during suspension")
			}
			hidden.Set(false)
			h.SettleFrames(4)
			if open.Peek() || dismiss != 1 || !h.Focused("First") {
				t.Fatalf("open=%t dismiss=%d first=%t", open.Peek(), dismiss, h.Focused("First"))
			}
		})
	}
}

func TestPopoverAnchorRemountPreservesOpen(t *testing.T) {
	t.Run("same_batch_remount", func(t *testing.T) {
		open := ui.NewSignal(false)
		ver := ui.NewSignal(0)
		anchor := ui.NewSignal(ui.Element{}).OwnedWrite()
		dismiss := 0
		h := testkit.New(t, func() {
			ui.Shortcut(ui.Ctrl, ui.KeyK, func() { open.Set(true) })
			ui.Column().Children(func() {
				ui.TextInput(ui.NewSignal("")).Label("Host")
				ui.DynamicOn(ver.Get, func(int) {
					anchor.Set(ui.Button("Anchor"))
				})
				surface.PopoverWith(ui.Element{}, open, surface.PopoverOptions{
					AnchorReader: anchor,
					OnDismiss:    func() { dismiss++ },
				}, func() {
					ui.Button("InsidePop").AutoFocus()
				})
			})
		})
		h.SettleFrames(3)
		h.MustFocus("Host")
		h.Key(ui.Ctrl, ui.KeyK)
		h.SettleFrames(3)
		if !open.Peek() || !h.Focused("InsidePop") {
			t.Fatalf("setup failed: open=%v inside=%v", open.Peek(), h.Focused("InsidePop"))
		}

		ver.Set(1)
		h.SettleFrames(5)
		if !open.Peek() || dismiss != 0 || !h.Focused("InsidePop") || h.Focused("Host") {
			t.Fatalf("same_batch_remount: open=%v dismiss=%d inside=%v host=%v", open.Peek(), dismiss, h.Focused("InsidePop"), h.Focused("Host"))
		}
	})

	t.Run("clear_then_remount", func(t *testing.T) {
		open := ui.NewSignal(false)
		showAnchor := ui.NewSignal(true)
		anchor := ui.NewSignal(ui.Element{}).OwnedWrite()
		dismiss := 0
		h := testkit.New(t, func() {
			ui.Shortcut(ui.Ctrl, ui.KeyK, func() { open.Set(true) })
			ui.Column().Children(func() {
				ui.TextInput(ui.NewSignal("")).Label("Host")
				ui.Show(showAnchor.Get, func() {
					anchor.Set(ui.Button("Anchor"))
					ui.OnCleanup(func() { anchor.Set(ui.Element{}) })
				})
				surface.PopoverWith(ui.Element{}, open, surface.PopoverOptions{
					AnchorReader: anchor,
					OnDismiss:    func() { dismiss++ },
				}, func() {
					ui.Button("InsidePop").AutoFocus()
				})
			})
		})
		h.SettleFrames(3)
		h.MustFocus("Host")
		h.Key(ui.Ctrl, ui.KeyK)
		h.SettleFrames(3)
		if !open.Peek() || !h.Focused("InsidePop") {
			t.Fatalf("setup failed: open=%v inside=%v", open.Peek(), h.Focused("InsidePop"))
		}

		showAnchor.Set(false)
		h.SettleFrames(3)
		if !open.Peek() || dismiss != 0 || h.Focused("Host") || h.HasText("InsidePop") {
			t.Fatalf("while suspended: open=%v dismiss=%d host=%v visible=%v", open.Peek(), dismiss, h.Focused("Host"), h.HasText("InsidePop"))
		}

		showAnchor.Set(true)
		h.SettleFrames(5)
		if !open.Peek() || dismiss != 0 || !h.Focused("InsidePop") || h.Focused("Host") {
			t.Fatalf("clear_then_remount: open=%v dismiss=%d inside=%v host=%v", open.Peek(), dismiss, h.Focused("InsidePop"), h.Focused("Host"))
		}
	})

	t.Run("keep_focus_trigger_remount", func(t *testing.T) {
		open := ui.NewSignal(false)
		ver := ui.NewSignal(0)
		showAnchor := ui.NewSignal(true)
		anchor := ui.NewSignal(ui.Element{}).OwnedWrite()
		dismiss := 0
		h := testkit.New(t, func() {
			ui.Column().Children(func() {
				ui.TextInput(ui.NewSignal("")).Label("Editor")
				ui.Show(showAnchor.Get, func() {
					ui.DynamicOn(ver.Get, func(int) {
						trigger := ui.Button("Trigger").KeepFocus().OnClick(func() { open.Set(true) })
						anchor.Set(trigger)
					})
					ui.OnCleanup(func() { anchor.Set(ui.Element{}) })
				})
				surface.PopoverWith(ui.Element{}, open, surface.PopoverOptions{
					AnchorReader: anchor,
					OnDismiss:    func() { dismiss++ },
				}, func() {
					ui.Button("InsidePop").AutoFocus()
				})
			})
		})
		h.SettleFrames(3)
		h.MustFocus("Editor")
		h.MustClick("Trigger")
		h.SettleFrames(3)
		if !open.Peek() || !h.Focused("InsidePop") {
			t.Fatalf("setup failed: open=%v inside=%v", open.Peek(), h.Focused("InsidePop"))
		}

		// Same-batch remount of KeepFocus trigger.
		ver.Set(1)
		h.SettleFrames(5)
		if !open.Peek() || dismiss != 0 || !h.Focused("InsidePop") || h.Focused("Editor") {
			t.Fatalf("same-batch keep_focus remount: open=%v dismiss=%d inside=%v editor=%v", open.Peek(), dismiss, h.Focused("InsidePop"), h.Focused("Editor"))
		}

		// Cross-frame clear-then-remount of KeepFocus trigger.
		showAnchor.Set(false)
		h.SettleFrames(3)
		showAnchor.Set(true)
		h.SettleFrames(5)
		if !open.Peek() || dismiss != 0 || !h.Focused("InsidePop") || h.Focused("Editor") {
			t.Fatalf("cross-frame keep_focus remount: open=%v dismiss=%d inside=%v editor=%v", open.Peek(), dismiss, h.Focused("InsidePop"), h.Focused("Editor"))
		}
	})

	t.Run("clear_then_external_focus_dismisses", func(t *testing.T) {
		open := ui.NewSignal(false)
		showAnchor := ui.NewSignal(true)
		anchor := ui.NewSignal(ui.Element{}).OwnedWrite()
		var host ui.Element
		dismiss := 0
		h := testkit.New(t, func() {
			ui.Shortcut(ui.Ctrl, ui.KeyK, func() { open.Set(true) })
			ui.Column().Children(func() {
				host = ui.TextInput(ui.NewSignal("")).Label("Host")
				ui.Show(showAnchor.Get, func() {
					anchor.Set(ui.Button("Anchor"))
					ui.OnCleanup(func() { anchor.Set(ui.Element{}) })
				})
				surface.PopoverWith(ui.Element{}, open, surface.PopoverOptions{
					AnchorReader: anchor,
					OnDismiss:    func() { dismiss++ },
				}, func() {
					ui.Button("InsidePop").AutoFocus()
				})
			})
		})
		h.SettleFrames(3)
		h.MustFocus("Host")
		h.Key(ui.Ctrl, ui.KeyK)
		h.SettleFrames(3)
		if !open.Peek() || !h.Focused("InsidePop") {
			t.Fatalf("setup failed: open=%v inside=%v", open.Peek(), h.Focused("InsidePop"))
		}

		showAnchor.Set(false)
		h.SettleFrames(3)
		// User actively focuses an external element while the anchor is absent.
		host.Focus()
		h.Frame()
		if !h.Focused("Host") || !open.Peek() || dismiss != 0 {
			t.Fatalf("before remount: host=%v open=%v dismiss=%d", h.Focused("Host"), open.Peek(), dismiss)
		}

		showAnchor.Set(true)
		h.SettleFrames(5)
		if open.Peek() || dismiss != 1 || !h.Focused("Host") || h.HasText("InsidePop") {
			t.Fatalf("external focus during suspension must dismiss: open=%v dismiss=%d host=%v visible=%v", open.Peek(), dismiss, h.Focused("Host"), h.HasText("InsidePop"))
		}
	})
}

func TestPopoverAnchorRemountAndSuspendFocusReturn(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		motionName := "normal_motion"
		if reduced {
			motionName = "reduced_motion"
		}
		t.Run(motionName, func(t *testing.T) {
			t.Run("keep_focus_remount_then_escape", func(t *testing.T) {
				open := ui.NewSignal(false)
				ver := ui.NewSignal(0)
				anchor := ui.NewSignal(ui.Element{}).OwnedWrite()
				var c *ui.Context
				dismiss := 0
				h := testkit.New(t, func() {
					c = ui.Current()
					ui.Column().Children(func() {
						ui.TextInput(ui.NewSignal("")).Label("Editor")
						ui.DynamicOn(ver.Get, func(int) {
							anchor.Set(ui.Button("Trigger").KeepFocus().OnClick(func() { open.Set(true) }))
						})
						surface.PopoverWith(ui.Element{}, open, surface.PopoverOptions{
							AnchorReader: anchor,
							OnDismiss:    func() { dismiss++ },
						}, func() {
							ui.Button("InsidePop").AutoFocus()
						})
					})
				}, testkit.WithReduceMotion(reduced))
				h.SettleFrames(3)
				h.MustFocus("Editor")
				h.MustClick("Trigger")
				h.SettleFrames(3)
				if !h.Focused("InsidePop") {
					t.Fatal("initial focus not inside popover")
				}

				ver.Set(1)
				h.SettleFrames(5)
				if !open.Peek() || dismiss != 0 || !h.Focused("InsidePop") {
					t.Fatalf("remount failed: open=%v dismiss=%d inside=%v", open.Peek(), dismiss, h.Focused("InsidePop"))
				}

				h.Key(0, ui.KeyEscape)
				h.SettleFrames(4)
				if open.Peek() || dismiss != 1 || !h.Focused("Editor") || h.Focused("Trigger") || c.FocusInOverlay() {
					t.Fatalf("escape after remount lost opener focus: open=%v dismiss=%d editor=%v trigger=%v overlay=%v",
						open.Peek(), dismiss, h.Focused("Editor"), h.Focused("Trigger"), c.FocusInOverlay())
				}
			})

			t.Run("suspend_then_host_close", func(t *testing.T) {
				open := ui.NewSignal(false)
				showAnchor := ui.NewSignal(true)
				anchor := ui.NewSignal(ui.Element{}).OwnedWrite()
				var c *ui.Context
				dismiss := 0
				h := testkit.New(t, func() {
					c = ui.Current()
					ui.Column().Children(func() {
						ui.TextInput(ui.NewSignal("")).Label("Editor")
						ui.Show(showAnchor.Get, func() {
							anchor.Set(ui.Button("Trigger").KeepFocus().OnClick(func() { open.Set(true) }))
							ui.OnCleanup(func() { anchor.Set(ui.Element{}) })
						})
						surface.PopoverWith(ui.Element{}, open, surface.PopoverOptions{
							AnchorReader: anchor,
							OnDismiss:    func() { dismiss++ },
						}, func() {
							ui.Button("InsidePop").AutoFocus()
						})
					})
				}, testkit.WithReduceMotion(reduced))
				h.SettleFrames(3)
				h.MustFocus("Editor")
				h.MustClick("Trigger")
				h.SettleFrames(3)
				if !h.Focused("InsidePop") {
					t.Fatal("initial focus not inside popover")
				}

				showAnchor.Set(false)
				h.SettleFrames(5)
				if !open.Peek() || dismiss != 0 || h.Focused("Editor") || c.FocusInOverlay() {
					t.Fatalf("while suspended: open=%v dismiss=%d editor=%v overlay=%v",
						open.Peek(), dismiss, h.Focused("Editor"), c.FocusInOverlay())
				}

				open.Set(false)
				h.SettleFrames(4)
				if open.Peek() || dismiss != 0 || !h.Focused("Editor") || c.FocusInOverlay() {
					t.Fatalf("host close during suspension lost opener focus: open=%v dismiss=%d editor=%v overlay=%v",
						open.Peek(), dismiss, h.Focused("Editor"), c.FocusInOverlay())
				}
			})

			t.Run("suspend_then_owner_unmount", func(t *testing.T) {
				open := ui.NewSignal(false)
				showAnchor := ui.NewSignal(true)
				mountPop := ui.NewSignal(true)
				anchor := ui.NewSignal(ui.Element{}).OwnedWrite()
				var c *ui.Context
				dismiss := 0
				h := testkit.New(t, func() {
					c = ui.Current()
					ui.Shortcut(ui.Ctrl, ui.KeyK, func() { open.Set(true) })
					ui.Column().Children(func() {
						ui.TextInput(ui.NewSignal("")).Label("Host")
						ui.Show(showAnchor.Get, func() {
							anchor.Set(ui.Button("Anchor"))
							ui.OnCleanup(func() { anchor.Set(ui.Element{}) })
						})
						ui.Show(mountPop.Get, func() {
							surface.PopoverWith(ui.Element{}, open, surface.PopoverOptions{
								AnchorReader: anchor,
								OnDismiss:    func() { dismiss++ },
							}, func() {
								ui.Button("InsidePop").AutoFocus()
							})
						})
					})
				}, testkit.WithReduceMotion(reduced))
				h.SettleFrames(3)
				h.MustFocus("Host")
				h.Key(ui.Ctrl, ui.KeyK)
				h.SettleFrames(3)
				if !h.Focused("InsidePop") {
					t.Fatal("initial focus not inside popover")
				}

				showAnchor.Set(false)
				h.SettleFrames(5)
				mountPop.Set(false)
				h.SettleFrames(4)
				if dismiss != 0 || !h.Focused("Host") || c.FocusInOverlay() {
					t.Fatalf("owner unmount during suspension lost opener focus: dismiss=%d host=%v overlay=%v",
						dismiss, h.Focused("Host"), c.FocusInOverlay())
				}
			})

			t.Run("suspend_external_focus_then_host_close", func(t *testing.T) {
				open := ui.NewSignal(false)
				showAnchor := ui.NewSignal(true)
				anchor := ui.NewSignal(ui.Element{}).OwnedWrite()
				var other ui.Element
				dismiss := 0
				h := testkit.New(t, func() {
					ui.Column().Children(func() {
						ui.TextInput(ui.NewSignal("")).Label("Editor")
						other = ui.TextInput(ui.NewSignal("")).Label("Other")
						ui.Show(showAnchor.Get, func() {
							anchor.Set(ui.Button("Trigger").KeepFocus().OnClick(func() { open.Set(true) }))
							ui.OnCleanup(func() { anchor.Set(ui.Element{}) })
						})
						surface.PopoverWith(ui.Element{}, open, surface.PopoverOptions{
							AnchorReader: anchor,
							OnDismiss:    func() { dismiss++ },
						}, func() {
							ui.Button("InsidePop").AutoFocus()
						})
					})
				}, testkit.WithReduceMotion(reduced))
				h.SettleFrames(3)
				h.MustFocus("Editor")
				h.MustClick("Trigger")
				h.SettleFrames(3)
				showAnchor.Set(false)
				h.SettleFrames(3)
				other.Focus()
				h.Frame()

				open.Set(false)
				h.SettleFrames(4)
				if dismiss != 0 || !h.Focused("Other") || h.Focused("Editor") {
					t.Fatalf("host close stole external focus: dismiss=%d other=%v editor=%v",
						dismiss, h.Focused("Other"), h.Focused("Editor"))
				}
			})

			t.Run("remount_escape_ondismiss_moves_focus", func(t *testing.T) {
				open := ui.NewSignal(false)
				ver := ui.NewSignal(0)
				anchor := ui.NewSignal(ui.Element{}).OwnedWrite()
				var other ui.Element
				dismiss := 0
				h := testkit.New(t, func() {
					ui.Column().Children(func() {
						ui.TextInput(ui.NewSignal("")).Label("Editor")
						other = ui.TextInput(ui.NewSignal("")).Label("Other")
						ui.DynamicOn(ver.Get, func(int) {
							anchor.Set(ui.Button("Trigger").KeepFocus().OnClick(func() { open.Set(true) }))
						})
						surface.PopoverWith(ui.Element{}, open, surface.PopoverOptions{
							AnchorReader: anchor,
							OnDismiss: func() {
								dismiss++
								other.Focus()
							},
						}, func() {
							ui.Button("InsidePop").AutoFocus()
						})
					})
				}, testkit.WithReduceMotion(reduced))
				h.SettleFrames(3)
				h.MustFocus("Editor")
				h.MustClick("Trigger")
				h.SettleFrames(3)
				ver.Set(1)
				h.SettleFrames(5)

				h.Key(0, ui.KeyEscape)
				h.SettleFrames(4)
				if open.Peek() || dismiss != 1 || !h.Focused("Other") || h.Focused("Editor") {
					t.Fatalf("OnDismiss explicit focus was overwritten: open=%v dismiss=%d other=%v editor=%v",
						open.Peek(), dismiss, h.Focused("Other"), h.Focused("Editor"))
				}
			})

			for _, order := range []string{"close_then_clear", "clear_then_close"} {
				t.Run("same_batch_"+order, func(t *testing.T) {
					open := ui.NewSignal(false)
					showAnchor := ui.NewSignal(true)
					anchor := ui.NewSignal(ui.Element{}).OwnedWrite()
					dismiss := 0
					h := testkit.New(t, func() {
						ui.Shortcut(ui.Ctrl, ui.KeyK, func() { open.Set(true) })
						ui.Column().Children(func() {
							ui.TextInput(ui.NewSignal("")).Label("Host")
							ui.Show(showAnchor.Get, func() {
								anchor.Set(ui.Button("Anchor"))
								ui.OnCleanup(func() { anchor.Set(ui.Element{}) })
							})
							surface.PopoverWith(ui.Element{}, open, surface.PopoverOptions{
								AnchorReader: anchor,
								OnDismiss:    func() { dismiss++ },
							}, func() {
								ui.Button("Done").AutoFocus().OnClick(func() {
									if order == "close_then_clear" {
										open.Set(false)
										showAnchor.Set(false)
									} else {
										showAnchor.Set(false)
										open.Set(false)
									}
								})
							})
						})
					}, testkit.WithReduceMotion(reduced))
					h.SettleFrames(3)
					h.MustFocus("Host")
					h.Key(ui.Ctrl, ui.KeyK)
					h.SettleFrames(3)
					if !h.Focused("Done") {
						t.Fatal("initial focus not on Done")
					}

					h.MustClick("Done")
					h.SettleFrames(4)
					if open.Peek() || dismiss != 0 || !h.Focused("Host") {
						t.Fatalf("same-batch %s lost opener focus: open=%v dismiss=%d host=%v",
							order, open.Peek(), dismiss, h.Focused("Host"))
					}
				})
			}
		})
	}
}

func TestPopoverLateFirstAnchorFocusReturn(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		motionName := "normal_motion"
		if reduced {
			motionName = "reduced_motion"
		}
		t.Run(motionName, func(t *testing.T) {
			for _, swap := range []bool{false, true} {
				suffix := "direct_escape"
				if swap {
					suffix = "swap_then_escape"
				}

				t.Run("preopen_nil_anchor_then_editor_"+suffix, func(t *testing.T) {
					open := ui.NewSignal(true)
					anchor := ui.NewSignal(ui.Element{}).OwnedWrite()
					var c *ui.Context
					var editor, trigger, second ui.Element
					dismiss := 0
					h := testkit.New(t, func() {
						c = ui.Current()
						ui.Column().Children(func() {
							editor = ui.TextInput(ui.NewSignal("")).Label("Editor")
							trigger = ui.Button("Trigger").KeepFocus()
							second = ui.Button("Second")
							surface.PopoverWith(ui.Element{}, open, surface.PopoverOptions{
								AnchorReader: anchor,
								OnDismiss:    func() { dismiss++ },
							}, func() {
								ui.Button("InsidePop").AutoFocus()
							})
						})
					}, testkit.WithReduceMotion(reduced))
					h.SettleFrames(4)
					if h.HasText("InsidePop") || c.FocusInOverlay() {
						t.Fatalf("popover presented before first anchor: visible=%v overlay=%v", h.HasText("InsidePop"), c.FocusInOverlay())
					}

					editor.Focus()
					h.Frame()
					if !h.Focused("Editor") {
						t.Fatal("editor failed to take focus before first anchor")
					}

					anchor.Set(trigger)
					h.SettleFrames(5)
					if !open.Peek() || dismiss != 0 || !h.Focused("InsidePop") {
						t.Fatalf("late first anchor failed to open: open=%v dismiss=%d inside=%v", open.Peek(), dismiss, h.Focused("InsidePop"))
					}

					if swap {
						anchor.Set(second)
						h.SettleFrames(5)
						if !open.Peek() || dismiss != 0 || !h.Focused("InsidePop") {
							t.Fatalf("swap to second failed: open=%v dismiss=%d inside=%v", open.Peek(), dismiss, h.Focused("InsidePop"))
						}
					}

					h.Key(0, ui.KeyEscape)
					h.SettleFrames(5)
					if open.Peek() || dismiss != 1 || !h.Focused("Editor") || c.FocusInOverlay() {
						t.Fatalf("escape lost late opener Editor: open=%v dismiss=%d editor=%v overlay=%v",
							open.Peek(), dismiss, h.Focused("Editor"), c.FocusInOverlay())
					}
				})

				t.Run("open_nil_anchor_then_move_to_other_"+suffix, func(t *testing.T) {
					open := ui.NewSignal(false)
					anchor := ui.NewSignal(ui.Element{}).OwnedWrite()
					var c *ui.Context
					var other, trigger, second ui.Element
					dismiss := 0
					h := testkit.New(t, func() {
						c = ui.Current()
						ui.Column().Children(func() {
							ui.TextInput(ui.NewSignal("")).Label("Editor")
							other = ui.TextInput(ui.NewSignal("")).Label("Other")
							trigger = ui.Button("Trigger").KeepFocus().OnClick(func() { open.Set(true) })
							second = ui.Button("Second")
							surface.PopoverWith(ui.Element{}, open, surface.PopoverOptions{
								AnchorReader: anchor,
								OnDismiss:    func() { dismiss++ },
							}, func() {
								ui.Button("InsidePop").AutoFocus()
							})
						})
					}, testkit.WithReduceMotion(reduced))
					h.SettleFrames(3)
					h.MustFocus("Editor")
					h.MustClick("Trigger")
					h.SettleFrames(4)
					if !open.Peek() || h.HasText("InsidePop") || !h.Focused("Editor") {
						t.Fatalf("setup with nil anchor: open=%v visible=%v editor=%v", open.Peek(), h.HasText("InsidePop"), h.Focused("Editor"))
					}

					other.Focus()
					h.Frame()
					if !h.Focused("Other") {
						t.Fatal("other failed to take focus before first anchor")
					}

					anchor.Set(trigger)
					h.SettleFrames(5)
					if !open.Peek() || dismiss != 0 || !h.Focused("InsidePop") {
						t.Fatalf("late first anchor failed to open: open=%v dismiss=%d inside=%v", open.Peek(), dismiss, h.Focused("InsidePop"))
					}

					if swap {
						anchor.Set(second)
						h.SettleFrames(5)
						if !open.Peek() || dismiss != 0 || !h.Focused("InsidePop") {
							t.Fatalf("swap to second failed: open=%v dismiss=%d inside=%v", open.Peek(), dismiss, h.Focused("InsidePop"))
						}
					}

					h.Key(0, ui.KeyEscape)
					h.SettleFrames(5)
					if open.Peek() || dismiss != 1 || !h.Focused("Other") || h.Focused("Editor") || c.FocusInOverlay() {
						t.Fatalf("escape returned wrong focus: open=%v dismiss=%d other=%v editor=%v overlay=%v",
							open.Peek(), dismiss, h.Focused("Other"), h.Focused("Editor"), c.FocusInOverlay())
					}
				})
			}

			t.Run("immediate_keep_focus_swap_to_second_then_escape", func(t *testing.T) {
				open := ui.NewSignal(false)
				anchor := ui.NewSignal(ui.Element{}).OwnedWrite()
				var c *ui.Context
				var second ui.Element
				dismiss := 0
				h := testkit.New(t, func() {
					c = ui.Current()
					ui.Column().Children(func() {
						ui.TextInput(ui.NewSignal("")).Label("Editor")
						trigger := ui.Button("Trigger").KeepFocus().OnClick(func() { open.Set(true) })
						second = ui.Button("Second")
						anchor.Set(trigger)
						surface.PopoverWith(ui.Element{}, open, surface.PopoverOptions{
							AnchorReader: anchor,
							OnDismiss:    func() { dismiss++ },
						}, func() {
							ui.Button("InsidePop").AutoFocus()
						})
					})
				}, testkit.WithReduceMotion(reduced))
				h.SettleFrames(3)
				h.MustFocus("Editor")
				h.MustClick("Trigger")
				h.SettleFrames(3)
				if !h.Focused("InsidePop") {
					t.Fatal("initial focus not inside popover")
				}

				anchor.Set(second)
				h.SettleFrames(5)
				if !open.Peek() || dismiss != 0 || !h.Focused("InsidePop") {
					t.Fatalf("swap to second failed: open=%v dismiss=%d inside=%v", open.Peek(), dismiss, h.Focused("InsidePop"))
				}

				h.Key(0, ui.KeyEscape)
				h.SettleFrames(5)
				if open.Peek() || dismiss != 1 || !h.Focused("Editor") || c.FocusInOverlay() {
					t.Fatalf("escape after swap lost Editor: open=%v dismiss=%d editor=%v overlay=%v",
						open.Peek(), dismiss, h.Focused("Editor"), c.FocusInOverlay())
				}
			})
		})
	}
}
