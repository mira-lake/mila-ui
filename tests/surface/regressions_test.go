package surface_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestOnDismissSynchronousReopenKeepsOverlaysOpenAndInteractive(t *testing.T) {
	t.Run("dialog-escape-backdrop-and-close-button", func(t *testing.T) {
		open := ui.NewSignal(true)
		reopen := true
		dismisses := 0
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
				ui.Button("Trigger")
				surface.Dialog(open, surface.DialogOptions{
					Title: prop.Str("Confirm"),
					OnDismiss: func() {
						dismisses++
						if reopen {
							open.Set(true)
						}
					},
				}, func() {
					ui.Button("Inside").AutoFocus()
				}, nil, nil)
			})
		}, testkit.WithSize(640, 480))
		tt.SetLocale("en")
		tt.Frame()

		// 1. Escape with OnDismiss re-opening synchronously must keep dialog open and interactive.
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if !open.Peek() || dismisses != 1 || !tt.HasText("Inside") {
			t.Fatalf("Escape reopen lost dialog: open=%v dismisses=%d visible=%v", open.Peek(), dismisses, tt.HasText("Inside"))
		}
		if !tt.Focused("Inside") {
			t.Fatal("dialog lost focus after synchronous OnDismiss reopen")
		}

		// 2. Backdrop press with OnDismiss re-opening must also keep dialog open.
		dlg := tt.MustAccessByRole(ui.RoleDialog, "Confirm")
		tt.ClickOutside(dlg.Bounds)
		tt.Frame()
		if !open.Peek() || dismisses != 2 || !tt.HasText("Inside") {
			t.Fatalf("backdrop reopen lost dialog: open=%v dismisses=%d visible=%v", open.Peek(), dismisses, tt.HasText("Inside"))
		}

		// 3. Built-in close button (×) fires OnDismiss and respects synchronous reopen.
		closeBtn := tt.MustAccessByRole(ui.RoleButton, "Close dialog")
		tt.ClickAt(closeBtn.Bounds.Center())
		tt.Frame()
		if !open.Peek() || dismisses != 3 || !tt.HasText("Inside") {
			t.Fatalf("close button reopen lost dialog: open=%v dismisses=%d visible=%v", open.Peek(), dismisses, tt.HasText("Inside"))
		}

		// 4. Subsequent normal close works cleanly (and returns focus when opened from trigger).
		reopen = false
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if open.Peek() || dismisses != 4 || tt.HasText("Inside") {
			t.Fatalf("subsequent Escape failed to close dialog: open=%v dismisses=%d visible=%v", open.Peek(), dismisses, tt.HasText("Inside"))
		}
	})

	t.Run("alert-dialog-and-surface", func(t *testing.T) {
		openAlert := ui.NewSignal(true)
		reopenAlert := true
		alertDismisses := 0
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
				ui.Button("Host")
				surface.AlertDialog(openAlert, surface.DialogOptions{
					Title: prop.Str("Delete item"),
					OnDismiss: func() {
						alertDismisses++
						if reopenAlert {
							openAlert.Set(true)
						}
					},
				}, func() {
					ui.Button("Cancel").AutoFocus()
				}, nil, nil)
			})
		}, testkit.WithSize(640, 480))
		tt.Frame()

		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if !openAlert.Peek() || alertDismisses != 1 || !tt.HasText("Cancel") {
			t.Fatalf("AlertDialog reopen failed: open=%v dismisses=%d visible=%v", openAlert.Peek(), alertDismisses, tt.HasText("Cancel"))
		}
		reopenAlert = false
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if openAlert.Peek() || alertDismisses != 2 || tt.HasText("Cancel") {
			t.Fatalf("AlertDialog subsequent close failed: open=%v dismisses=%d", openAlert.Peek(), alertDismisses)
		}

		openSurf := ui.NewSignal(true)
		reopenSurf := true
		surfDismisses := 0
		tt2 := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
				ui.Button("Host")
				surface.Surface(openSurf, surface.Options{
					Label: prop.Str("Inspector"),
					OnDismiss: func() {
						surfDismisses++
						if reopenSurf {
							openSurf.Set(true)
						}
					},
				}, nil, func() {
					ui.Button("SurfInside").AutoFocus()
				}, nil, nil)
			})
		}, testkit.WithSize(640, 480))
		tt2.Frame()

		tt2.Key(0, ui.KeyEscape)
		tt2.Frame()
		if !openSurf.Peek() || surfDismisses != 1 || !tt2.HasText("SurfInside") {
			t.Fatalf("Surface Escape reopen failed: open=%v dismisses=%d", openSurf.Peek(), surfDismisses)
		}
		surfDlg := tt2.MustAccessByRole(ui.RoleDialog, "Inspector")
		tt2.ClickOutside(surfDlg.Bounds)
		tt2.Frame()
		if !openSurf.Peek() || surfDismisses != 2 || !tt2.HasText("SurfInside") {
			t.Fatalf("Surface backdrop reopen failed: open=%v dismisses=%d", openSurf.Peek(), surfDismisses)
		}
		reopenSurf = false
		tt2.Key(0, ui.KeyEscape)
		tt2.Frame()
		if openSurf.Peek() || surfDismisses != 3 || tt2.HasText("SurfInside") {
			t.Fatalf("Surface subsequent close failed: open=%v dismisses=%d", openSurf.Peek(), surfDismisses)
		}
	})

	t.Run("popover-escape-and-outside-click", func(t *testing.T) {
		open := ui.NewSignal(false)
		reopen := true
		dismisses := 0
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
				trigger := ui.Button("OpenPop").OnClick(func() { open.Set(true) })
				surface.PopoverWith(trigger, open, surface.PopoverOptions{
					Label: prop.Str("Pop"),
					OnDismiss: func() {
						dismisses++
						if reopen {
							open.Set(true)
						}
					},
				}, func() {
					ui.Button("PopInside").AutoFocus()
				})
			})
		}, testkit.WithSize(520, 320))

		tt.MustClick("OpenPop")
		tt.Frame()
		if !tt.HasText("PopInside") {
			t.Fatal("popover did not open")
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if !open.Peek() || dismisses != 1 || !tt.HasText("PopInside") {
			t.Fatalf("Popover Escape reopen failed: open=%v dismisses=%d visible=%v", open.Peek(), dismisses, tt.HasText("PopInside"))
		}
		pop := tt.MustAccessByRole(ui.RolePopup, "Pop")
		tt.ClickOutside(pop.Bounds)
		tt.Frame()
		if !open.Peek() || dismisses != 2 || !tt.HasText("PopInside") {
			t.Fatalf("Popover outside-click reopen failed: open=%v dismisses=%d visible=%v", open.Peek(), dismisses, tt.HasText("PopInside"))
		}
		// Focus popover again and verify normal Escape closes and returns focus to trigger.
		tt.MustClick("PopInside")
		reopen = false
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if open.Peek() || dismisses != 3 || tt.HasText("PopInside") {
			t.Fatalf("Popover subsequent close failed: open=%v dismisses=%d", open.Peek(), dismisses)
		}
		// Fresh open -> Escape returns focus to trigger.
		tt.MustClick("OpenPop")
		tt.Frame()
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if open.Peek() || !tt.Focused("OpenPop") {
			t.Fatalf("Popover Escape did not return focus to OpenPop: open=%v focused=%v", open.Peek(), tt.Focused("OpenPop"))
		}
	})

	for _, reduced := range []bool{false, true} {
		name := "drawer-animated"
		if reduced {
			name = "drawer-reduced"
		}
		t.Run(name, func(t *testing.T) {
			open := ui.NewSignal(false)
			reopen := true
			dismisses := 0
			insideClicks := 0

			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
					ui.Button("OpenDrawer").OnClick(func() { open.Set(true) })
					theme.WithReducedMotion(ui.NewSignal(reduced), func() {
						surface.Drawer(open, surface.DrawerOptions{
							Title: prop.Str("Details"),
							OnDismiss: func() {
								dismisses++
								if reopen {
									open.Set(true)
								}
							},
						}, func() {
							ui.Button("DrawerAction").AutoFocus().OnClick(func() { insideClicks++ })
						}, nil, nil)
					})
				})
			}, testkit.WithSize(900, 600))

			tt.MustClick("OpenDrawer")
			tt.Advance(400 * time.Millisecond)
			if !tt.HasText("DrawerAction") {
				t.Fatal("Drawer did not open")
			}

			// 1. Escape with OnDismiss synchronously re-opening must NOT slide panel out or leave invisible modal.
			tt.Key(0, ui.KeyEscape)
			tt.Advance(400 * time.Millisecond)
			if !open.Peek() || dismisses != 1 || !tt.HasText("DrawerAction") {
				t.Fatalf("Drawer Escape reopen failed: open=%v dismisses=%d visible=%v", open.Peek(), dismisses, tt.HasText("DrawerAction"))
			}
			// Panel must still be on screen and clickable (not slid off-screen at x=900!).
			btnBox := tt.MustFind("DrawerAction")
			if btnBox.X >= 900 || btnBox.X+btnBox.W <= 0 {
				t.Fatalf("Drawer slid offscreen after OnDismiss reopen: bounds=%+v", btnBox)
			}
			tt.MustClick("DrawerAction")
			if insideClicks != 1 {
				t.Fatalf("Drawer content not interactive after OnDismiss reopen: clicks=%d", insideClicks)
			}

			// 2. Backdrop click with OnDismiss synchronously re-opening keeps panel open & interactive.
			drawer := tt.MustAccessByRole(ui.RoleDialog, "Details")
			tt.ClickOutside(drawer.Bounds)
			tt.Advance(400 * time.Millisecond)
			if !open.Peek() || dismisses != 2 || !tt.HasText("DrawerAction") {
				t.Fatalf("Drawer backdrop reopen failed: open=%v dismisses=%d visible=%v", open.Peek(), dismisses, tt.HasText("DrawerAction"))
			}
			btnBox = tt.MustFind("DrawerAction")
			if btnBox.X >= 900 {
				t.Fatalf("Drawer slid offscreen after backdrop reopen: bounds=%+v", btnBox)
			}

			// 3. Normal close settles cleanly and returns focus to trigger.
			reopen = false
			tt.Key(0, ui.KeyEscape)
			tt.Advance(600 * time.Millisecond)
			if open.Peek() || dismisses != 3 || tt.HasText("DrawerAction") || !tt.Focused("OpenDrawer") {
				t.Fatalf("Drawer subsequent close failed: open=%v dismisses=%d visible=%v focused=%v", open.Peek(), dismisses, tt.HasText("DrawerAction"), tt.Focused("OpenDrawer"))
			}
		})
	}
}

func TestDialogAndDrawerCloseButtonFiresOnDismissAndExternalSetDoesNot(t *testing.T) {
	t.Run("dialog", func(t *testing.T) {
		open := ui.NewSignal(true)
		dismisses := 0
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
				surface.Dialog(open, surface.DialogOptions{
					Title:     prop.Str("Edit"),
					OnDismiss: func() { dismisses++ },
				}, func() {
					ui.Text("Body")
				}, nil, nil)
			})
		}, testkit.WithSize(640, 480))
		tt.SetLocale("en")
		tt.Frame()

		// 1. Built-in × button fires OnDismiss once.
		closeBtn := tt.MustAccessByRole(ui.RoleButton, "Close dialog")
		tt.ClickAt(closeBtn.Bounds.Center())
		tt.Frame()
		if open.Peek() || dismisses != 1 {
			t.Fatalf("× button: open=%v dismisses=%d, want false/1", open.Peek(), dismisses)
		}

		// 2. Escape fires OnDismiss once.
		open.Set(true)
		tt.Frame()
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if open.Peek() || dismisses != 2 {
			t.Fatalf("Escape: open=%v dismisses=%d, want false/2", open.Peek(), dismisses)
		}

		// 3. Scrim click fires OnDismiss once.
		open.Set(true)
		tt.Frame()
		editDlg := tt.MustAccessByRole(ui.RoleDialog, "Edit")
		tt.ClickOutside(editDlg.Bounds)
		tt.Frame()
		if open.Peek() || dismisses != 3 {
			t.Fatalf("scrim: open=%v dismisses=%d, want false/3", open.Peek(), dismisses)
		}

		// 4. External programmatic open.Set(false) does NOT fire OnDismiss.
		open.Set(true)
		tt.Frame()
		open.Set(false)
		tt.Frame()
		if open.Peek() || dismisses != 3 {
			t.Fatalf("external Set(false): open=%v dismisses=%d, want false/3", open.Peek(), dismisses)
		}
	})

	t.Run("drawer", func(t *testing.T) {
		open := ui.NewSignal(true)
		dismisses := 0
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
				theme.WithReducedMotion(ui.NewSignal(true), func() {
					surface.Drawer(open, surface.DrawerOptions{
						Title:     prop.Str("Inspector"),
						OnDismiss: func() { dismisses++ },
					}, func() {
						ui.Text("DrawerBody")
					}, nil, nil)
				})
			})
		}, testkit.WithSize(900, 600))
		tt.SetLocale("en")
		tt.Frame()

		// 1. Built-in × button fires OnDismiss once.
		closeBtn := tt.MustAccessByRole(ui.RoleButton, "Close panel")
		tt.ClickAt(closeBtn.Bounds.Center())
		tt.Frame()
		if open.Peek() || dismisses != 1 {
			t.Fatalf("Drawer × button: open=%v dismisses=%d, want false/1", open.Peek(), dismisses)
		}

		// 2. Escape fires OnDismiss once.
		open.Set(true)
		tt.Frame()
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if open.Peek() || dismisses != 2 {
			t.Fatalf("Drawer Escape: open=%v dismisses=%d, want false/2", open.Peek(), dismisses)
		}

		// 3. Scrim click fires OnDismiss once.
		open.Set(true)
		tt.Frame()
		inspDrawer := tt.MustAccessByRole(ui.RoleDialog, "Inspector")
		tt.ClickOutside(inspDrawer.Bounds)
		tt.Frame()
		if open.Peek() || dismisses != 3 {
			t.Fatalf("Drawer scrim: open=%v dismisses=%d, want false/3", open.Peek(), dismisses)
		}

		// 4. External open.Set(false) does NOT fire OnDismiss.
		open.Set(true)
		tt.Frame()
		open.Set(false)
		tt.Frame()
		if open.Peek() || dismisses != 3 {
			t.Fatalf("Drawer external Set(false): open=%v dismisses=%d, want false/3", open.Peek(), dismisses)
		}
	})
}

func TestPopoverLeafTextAndLinkAnchorsPersistAndRespectAncestorDisable(t *testing.T) {
	t.Run("text-and-link-open-frame1-and-later", func(t *testing.T) {
		openText := ui.NewSignal(true)
		openLink := ui.NewSignal(false)
		ancestorDis := ui.NewSignal(false)

		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20), s.Gap(16)).Disabled(ancestorDis).Children(func() {
				txtAnchor := ui.Text("HelpLabel").Focusable()
				surface.Popover(txtAnchor, openText, func() {
					ui.Button("TextPopAction").AutoFocus()
				})
				linkAnchor := ui.Link("DocLink", "").OnClick(func() { openLink.Set(true) })
				surface.PopoverWith(linkAnchor, openLink, surface.PopoverOptions{Label: prop.Str("DocPop")}, func() {
					ui.Button("LinkPopAction").AutoFocus()
				})
			})
		}, testkit.WithSize(600, 400))

		// Frame 1 open on leaf ui.Text must persist across multiple frames.
		for range 5 {
			tt.Frame()
		}
		if !openText.Peek() || !tt.HasText("TextPopAction") {
			t.Fatalf("leaf ui.Text anchor popover collapsed across frames: open=%v visible=%v", openText.Peek(), tt.HasText("TextPopAction"))
		}

		// Outside click closes text popover cleanly.
		textPop := tt.MustAccessByRole(ui.RolePopup, "")
		tt.ClickOutside(textPop.Bounds)
		tt.Frame()
		if openText.Peek() || tt.HasText("TextPopAction") {
			t.Fatalf("outside click did not close leaf ui.Text popover: open=%v visible=%v", openText.Peek(), tt.HasText("TextPopAction"))
		}

		// Open later on leaf ui.Link anchor, persist across frames, dismiss with Escape and return focus.
		tt.MustClick("DocLink")
		for range 4 {
			tt.Frame()
		}
		if !openLink.Peek() || !tt.HasText("LinkPopAction") {
			t.Fatalf("leaf ui.Link anchor popover collapsed across frames: open=%v visible=%v", openLink.Peek(), tt.HasText("LinkPopAction"))
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if openLink.Peek() || tt.HasText("LinkPopAction") || !tt.Focused("DocLink") {
			t.Fatalf("Escape did not dismiss leaf ui.Link popover and restore focus: open=%v focused=%v", openLink.Peek(), tt.Focused("DocLink"))
		}

		// Reopen, then ancestor disable hides popover without clearing host open; re-enable restores it.
		tt.MustClick("DocLink")
		tt.Frame()
		ancestorDis.Set(true)
		tt.Frame()
		tt.Frame()
		if !openLink.Peek() || tt.HasText("LinkPopAction") {
			t.Fatalf("ancestor disable failed on leaf anchor popover: open=%v visible=%v", openLink.Peek(), tt.HasText("LinkPopAction"))
		}
		ancestorDis.Set(false)
		tt.Frame()
		tt.Frame()
		if !openLink.Peek() || !tt.HasText("LinkPopAction") {
			t.Fatalf("ancestor re-enable did not restore leaf anchor popover: open=%v visible=%v", openLink.Peek(), tt.HasText("LinkPopAction"))
		}
	})

	t.Run("anchor-reader-container-to-leaf-switch", func(t *testing.T) {
		open := ui.NewSignal(true)
		anchorSig := ui.NewSignal(ui.Element{}).OwnedWrite()
		var btnEl, textEl, linkEl ui.Element

		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20), s.Gap(12)).Children(func() {
				btnEl = ui.Button("ContainerAnchor")
				textEl = ui.Text("LeafTextAnchor")
				linkEl = ui.Link("LeafLinkAnchor", "")
				anchorSig.Set(btnEl)
				surface.PopoverWith(ui.Element{}, open, surface.PopoverOptions{
					AnchorReader: anchorSig,
					Label:        prop.Str("SwitchingPop"),
				}, func() {
					ui.Text("SwitchedContent")
				})
			})
		}, testkit.WithSize(600, 400))

		for _, next := range []ui.Element{btnEl, textEl, linkEl, btnEl} {
			anchorSig.Set(next)
			for range 4 {
				tt.Frame()
			}
			if !open.Peek() || !tt.HasText("SwitchedContent") {
				t.Fatalf("popover collapsed after AnchorReader switch: open=%v visible=%v", open.Peek(), tt.HasText("SwitchedContent"))
			}
		}
	})
}

func TestEscapeAfterHostDisabledBeforePaintPreservesOpen(t *testing.T) {
	t.Run("dialog", func(t *testing.T) {
		open := ui.NewSignal(true)
		hostDis := ui.NewSignal(false)
		dismisses := 0
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Disabled(hostDis).Children(func() {
				surface.Dialog(open, surface.DialogOptions{
					Title:     prop.Str("Locked"),
					OnDismiss: func() { dismisses++ },
				}, func() {
					ui.Button("InsideBtn").AutoFocus()
				}, nil, nil)
			})
		}, testkit.WithSize(640, 480))
		tt.Frame()

		// Disable host synchronously and immediately send Escape with NO intermediate frame.
		hostDis.Set(true)
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if !open.Peek() || dismisses != 0 || tt.HasText("InsideBtn") {
			t.Fatalf("pre-frame disabled Escape mutated Dialog open: open=%v dismisses=%d visible=%v", open.Peek(), dismisses, tt.HasText("InsideBtn"))
		}

		// Re-enable restores open modal with focusable content.
		hostDis.Set(false)
		tt.Frame()
		tt.Frame()
		if !open.Peek() || !tt.HasText("InsideBtn") || !tt.Focused("InsideBtn") {
			t.Fatalf("re-enabled Dialog did not restore focusable content: open=%v visible=%v focused=%v", open.Peek(), tt.HasText("InsideBtn"), tt.Focused("InsideBtn"))
		}
	})

	for _, reduced := range []bool{true, false} {
		name := "drawer-animated"
		if reduced {
			name = "drawer-reduced"
		}
		t.Run(name, func(t *testing.T) {
			open := ui.NewSignal(true)
			hostDis := ui.NewSignal(false)
			dismisses := 0
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Disabled(hostDis).Children(func() {
					theme.WithReducedMotion(ui.NewSignal(reduced), func() {
						surface.Drawer(open, surface.DrawerOptions{
							Title:     prop.Str("LockedDrawer"),
							OnDismiss: func() { dismisses++ },
						}, func() {
							ui.Button("DrawerBtn").AutoFocus()
						}, nil, nil)
					})
				})
			}, testkit.WithSize(900, 600))
			if !reduced {
				// Leave Drawer mid-flight during entry animation before disabling!
				tt.Advance(60 * time.Millisecond)
			} else {
				tt.Frame()
			}

			hostDis.Set(true)
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if !open.Peek() || dismisses != 0 || tt.HasText("DrawerBtn") {
				t.Fatalf("pre-frame disabled Escape mutated Drawer open: open=%v dismisses=%d visible=%v", open.Peek(), dismisses, tt.HasText("DrawerBtn"))
			}

			hostDis.Set(false)
			tt.Advance(400 * time.Millisecond)
			if !open.Peek() || !tt.HasText("DrawerBtn") || !tt.Focused("DrawerBtn") {
				t.Fatalf("re-enabled Drawer did not restore focusable content: open=%v visible=%v focused=%v", open.Peek(), tt.HasText("DrawerBtn"), tt.Focused("DrawerBtn"))
			}
		})
	}

	t.Run("popover", func(t *testing.T) {
		open := ui.NewSignal(true)
		hostDis := ui.NewSignal(false)
		dismisses := 0
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Disabled(hostDis).Children(func() {
				anchor := ui.Button("Anchor")
				surface.PopoverWith(anchor, open, surface.PopoverOptions{
					Label:     prop.Str("LockedPop"),
					OnDismiss: func() { dismisses++ },
				}, func() {
					ui.Button("PopBtn").AutoFocus()
				})
			})
		}, testkit.WithSize(520, 320))
		tt.Frame()

		hostDis.Set(true)
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if !open.Peek() || dismisses != 0 || tt.HasText("PopBtn") {
			t.Fatalf("pre-frame disabled Escape mutated Popover open: open=%v dismisses=%d visible=%v", open.Peek(), dismisses, tt.HasText("PopBtn"))
		}

		hostDis.Set(false)
		tt.Frame()
		tt.Frame()
		if !open.Peek() || !tt.HasText("PopBtn") {
			t.Fatalf("re-enabled Popover did not restore: open=%v visible=%v", open.Peek(), tt.HasText("PopBtn"))
		}
	})
}

func TestPanelHeaderButtonsBlockPreFrameAncestorDisableRelease(t *testing.T) {
	for _, keepFocus := range []bool{false, true} {
		name := "normal"
		if keepFocus {
			name = "keep-focus"
		}
		t.Run(name, func(t *testing.T) {
			parentDis := ui.NewSignal(false)
			expands := 0
			closes := 0
			var other ui.Element

			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(8)).Children(func() {
					other = ui.Button("Other")
					wrap := ui.Column().Disabled(parentDis)
					if keepFocus {
						wrap.KeepFocus()
					}
					wrap.Children(func() {
						surface.PanelHeader(surface.PanelHeaderOptions{
							Title:    prop.Str("Long panel title"),
							OnExpand: func() { expands++ },
							OnClose:  func() { closes++ },
						})
					})
				})
			}, testkit.WithSize(420, 180))
			tt.SetLocale("en")
			tt.Frame()

			if keepFocus {
				other.Focus()
			}
			expandBtn := tt.MustAccessByRole(ui.RoleButton, "Expand panel")
			closeBtn := tt.MustAccessByRole(ui.RoleButton, "Close panel")
			expandPt := expandBtn.Bounds.Center()
			closePt := closeBtn.Bounds.Center()

			// 1. Press -> disable ancestor (no frame!) -> release: must NOT fire OnExpand or OnClose.
			tt.Press(expandPt, 0)
			parentDis.Set(true)
			tt.Release(expandPt)
			if expands != 0 {
				t.Fatalf("ancestor-disabled release fired OnExpand (%d)", expands)
			}

			parentDis.Set(false)
			tt.Frame()
			tt.Press(closePt, 0)
			parentDis.Set(true)
			tt.Release(closePt)
			if closes != 0 {
				t.Fatalf("ancestor-disabled release fired OnClose (%d)", closes)
			}

			// 2. Re-enable -> normal clicks succeed.
			parentDis.Set(false)
			tt.Frame()
			tt.MustClick("Expand panel")
			tt.MustClick("Close panel")
			if expands != 1 || closes != 1 {
				t.Fatalf("re-enabled PanelHeader clicks failed: expands=%d closes=%d", expands, closes)
			}

			// 3. Legitimate programmatic focus shift mid-press while enabled still fires OnExpand.
			tt.Press(expandPt, 0)
			other.Focus()
			tt.Release(expandPt)
			if expands != 2 {
				t.Fatalf("legitimate focus shift blocked OnExpand: expands=%d", expands)
			}
		})
	}
}

func TestPanelHeaderRequiresMatchingPrimaryPress(t *testing.T) {
	actions := 0
	h := testkit.New(t, func() {
		surface.PanelHeader(surface.PanelHeaderOptions{
			Title: prop.Str("Details"), OnExpand: func() { actions++ }, OnClose: func() { actions++ },
		})
	}, testkit.WithSize(420, 180))
	h.SetLocale("en")
	a, b := h.MustFind("Expand panel").Center(), h.MustFind("Close panel").Center()
	for _, button := range []int{1, 2} {
		for _, start := range []ui.Point{a, b} {
			h.PressButton(start, 0, 1)
			h.PressButton(b, button, 1)
			h.ReleaseButton(b, 0)
			h.ReleaseButton(b, button)
			if actions != 0 {
				t.Fatalf("button %d at %v fired %d actions", button, start, actions)
			}
		}
	}
	h.ClickAt(b)
	if actions != 1 {
		t.Fatalf("primary click: %d actions", actions)
	}
}

func TestDialogAncestorDisabledAtDismissal(t *testing.T) {
	for _, action := range []string{"close", "escape"} {
		t.Run(action, func(t *testing.T) {
			open, disabled := ui.NewSignal(true), ui.NewSignal(false)
			dismisses := 0
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill)).Disabled(disabled).Children(func() {
					surface.Dialog(open, surface.DialogOptions{
						Title: prop.Str("Details"), OnDismiss: func() { dismisses++ },
					}, func() { ui.Button("Inside").AutoFocus() }, nil, nil)
				})
			}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			closeAt := h.MustFind("Close dialog").Center()
			if action == "close" {
				h.Press(closeAt, 0)
			}
			disabled.Set(true)
			if action == "close" {
				h.Release(closeAt)
			} else {
				h.Key(0, ui.KeyEscape)
			}
			h.Frame()
			if !open.Peek() || dismisses != 0 || h.HasText("Inside") {
				t.Fatalf("disabled: open=%v dismisses=%d visible=%v", open.Peek(), dismisses, h.HasText("Inside"))
			}
			disabled.Set(false)
			h.Frame()
			h.Frame()
			if !h.Focused("Inside") {
				t.Fatal("dialog did not resume")
			}
			if action == "close" {
				h.MustClick("Close dialog")
			} else {
				h.Key(0, ui.KeyEscape)
			}
			if open.Peek() || dismisses != 1 {
				t.Fatalf("enabled: open=%v dismisses=%d", open.Peek(), dismisses)
			}
		})
	}
}

func TestDialogChecksOwnerBeforeChildHandlesEscape(t *testing.T) {
	open, disabled := ui.NewSignal(true), ui.NewSignal(false)
	dismisses := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill)).Disabled(disabled).Children(func() {
			surface.Dialog(open, surface.DialogOptions{
				Title: prop.Str("Details"), OnDismiss: func() { dismisses++ },
			}, func() {
				ui.Button("Inside").AutoFocus().OnKey(func(k ui.KeyEvent) bool {
					if k.Key == ui.KeyEscape {
						disabled.Set(false)
					}
					return false
				})
			}, nil, nil)
		})
	}, testkit.WithSize(640, 480))
	disabled.Set(true)
	h.Key(0, ui.KeyEscape)
	if !open.Peek() || dismisses != 0 {
		t.Fatalf("disabled at capture: open=%v dismisses=%d", open.Peek(), dismisses)
	}
	disabled.Set(false)
	h.Frame()
	h.Frame()
	h.Key(0, ui.KeyEscape)
	if open.Peek() || dismisses != 1 {
		t.Fatalf("enabled: open=%v dismisses=%d", open.Peek(), dismisses)
	}
}
