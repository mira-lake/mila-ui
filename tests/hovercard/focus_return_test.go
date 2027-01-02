package hovercard_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func motionModes() []struct {
	name    string
	reduced bool
} {
	return []struct {
		name    string
		reduced bool
	}{
		{name: "normal_motion", reduced: false},
		{name: "reduced_motion", reduced: true},
	}
}

func TestInteractiveEscapeRespectsHostFocusInOnOpenChange(t *testing.T) {
	for _, mm := range motionModes() {
		t.Run(mm.name, func(t *testing.T) {
			var scope hovercard.Scope
			var dest ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() {
					anchor := ui.Button("Anchor")
					hovercard.HoverCard(anchor, hovercard.Options{
						Scope:       &scope,
						Interactive: true,
						Placement:   hovercard.EndStart,
						OpenDelay:   -1,
						OnOpenChange: func(open bool) {
							if !open {
								dest.Focus()
							}
						},
					}, func() {
						ui.Button("Inspect")
					})
					dest = ui.Button("Destination")
				})
			}, testkit.WithSize(680, 320), testkit.WithReduceMotion(mm.reduced))

			h.Key(0, ui.KeyTab)
			h.SettleFrames(2)
			if !scope.Open() {
				t.Fatal("setup: interactive hover card did not open on Tab")
			}
			h.Key(0, ui.KeyTab)
			h.SettleFrames(2)
			if !h.Focused("Inspect") {
				t.Fatal("setup: focus did not enter interactive panel")
			}

			h.Key(0, ui.KeyEscape)
			h.Advance(time.Second)
			if scope.Open() {
				t.Fatal("card stayed open after Escape")
			}
			if !dest.Focused() || h.Focused("Anchor") {
				t.Fatalf("OnOpenChange(false) host focus was overridden: destFocused=%v anchorFocused=%v",
					dest.Focused(), h.Focused("Anchor"))
			}
			if h.FrameRequested() {
				t.Fatal("closed card kept requesting frames")
			}
		})
	}
}

func TestInteractiveHoverKeepFocusAnchorRestoresEditorFocus(t *testing.T) {
	for _, mm := range motionModes() {
		for _, closeMode := range []string{"escape", "scope_dismiss"} {
			t.Run(mm.name+"/"+closeMode, func(t *testing.T) {
				var scope hovercard.Scope
				editorVal := ui.NewSignal("hello")
				var editor ui.Element
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(20)).Children(func() {
						editor = ui.TextInput(editorVal).Label("Editor").Style(s.Width(260))
						ui.Row().KeepFocus().Style(s.Gap(12)).Children(func() {
							anchor := ui.Button("Toolbar Info").KeepFocus()
							hovercard.HoverCard(anchor, hovercard.Options{
								Scope:       &scope,
								Interactive: true,
								Placement:   hovercard.BottomStart,
								OpenDelay:   -1,
								Label:       prop.Str("Info Card"),
							}, func() {
								ui.Button("Card Action")
							})
						})
					})
				}, testkit.WithSize(680, 360), testkit.WithReduceMotion(mm.reduced))

				editor.Focus()
				h.SettleFrames(2)
				if !editor.Focused() {
					t.Fatal("setup: editor did not receive focus")
				}

				moveToHoverTrigger(t, h, "Toolbar Info")
				h.Advance(300 * time.Millisecond)
				if !scope.Open() {
					t.Fatal("setup: interactive hover card did not open on hover")
				}
				if !editor.Focused() {
					t.Fatal("setup: hovering KeepFocus anchor should preserve editor focus")
				}

				btn := h.MustFind("Card Action")
				h.ClickAt(btn.Center())
				h.SettleFrames(2)
				if !h.Focused("Card Action") {
					t.Fatal("setup: focus did not move into interactive panel")
				}

				h.MoveTo(ui.Point{X: 650, Y: 330})
				h.Frame()

				if closeMode == "escape" {
					h.Key(0, ui.KeyEscape)
				} else {
					scope.Dismiss()
				}
				h.Advance(time.Second)

				if scope.Open() {
					t.Fatalf("%s did not close card", closeMode)
				}
				if !editor.Focused() || h.Focused("Toolbar Info") {
					t.Fatalf("focus did not return to editor: editorFocused=%v anchorFocused=%v",
						editor.Focused(), h.Focused("Toolbar Info"))
				}
				if h.FrameRequested() {
					t.Fatal("closed card kept requesting frames")
				}
			})
		}
	}
}

func TestInteractiveNonFocusableBoxAnchorRestoresEditorFocus(t *testing.T) {
	for _, mm := range motionModes() {
		for _, closeMode := range []string{"escape", "scope_dismiss"} {
			t.Run(mm.name+"/"+closeMode, func(t *testing.T) {
				var scope hovercard.Scope
				editorVal := ui.NewSignal("draft")
				var editor, boxAnchor ui.Element
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(20)).Children(func() {
						editor = ui.TextInput(editorVal).Label("Editor").Style(s.Width(260))
						boxAnchor = ui.Box().Style(s.Width(140), s.Height(28)).Label("Status Badge").Children(func() {
							ui.Text("Badge")
						})
						hovercard.HoverCard(boxAnchor, hovercard.Options{
							Scope:       &scope,
							Interactive: true,
							Placement:   hovercard.BottomStart,
							OpenDelay:   -1,
							Label:       prop.Str("Badge Details"),
						}, func() {
							ui.Button("Inspect Badge")
						})
					})
				}, testkit.WithSize(680, 360), testkit.WithReduceMotion(mm.reduced))

				editor.Focus()
				h.SettleFrames(2)
				if !editor.Focused() {
					t.Fatal("setup: editor did not receive focus")
				}

				badgeRect := h.MustFind("Status Badge")
				h.MoveTo(badgeRect.Center())
				h.Advance(300 * time.Millisecond)
				if !scope.Open() {
					t.Fatal("setup: interactive hover card did not open on non-focusable box hover")
				}

				btn := h.MustFind("Inspect Badge")
				h.ClickAt(btn.Center())
				h.SettleFrames(2)
				if !h.Focused("Inspect Badge") {
					t.Fatal("setup: focus did not move into interactive panel")
				}

				h.MoveTo(ui.Point{X: 650, Y: 330})
				h.Frame()

				if closeMode == "escape" {
					h.Key(0, ui.KeyEscape)
				} else {
					scope.Dismiss()
				}
				h.Advance(time.Second)

				if scope.Open() {
					t.Fatalf("%s did not close card", closeMode)
				}
				if !editor.Focused() || boxAnchor.Focused() {
					t.Fatalf("focus did not return to editor or landed on non-focusable box: editorFocused=%v boxFocused=%v",
						editor.Focused(), boxAnchor.Focused())
				}
				if h.FrameRequested() {
					t.Fatal("closed card kept requesting frames")
				}
			})
		}
	}
}

func TestInteractiveOutsideKeepFocusClickClosesAndRestoresFocus(t *testing.T) {
	for _, mm := range motionModes() {
		t.Run(mm.name+"/focusable_anchor", func(t *testing.T) {
			var scope hovercard.Scope
			var events []bool
			h := testkit.New(t, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					anchor := ui.Button("Reference").Style(s.Position(s.Absolute), s.Left(24), s.Top(24))
					hovercard.HoverCard(anchor, hovercard.Options{
						Scope:       &scope,
						Interactive: true,
						Placement:   hovercard.BottomStart,
						OnOpenChange: func(open bool) {
							events = append(events, open)
						},
					}, func() {
						ui.Button("Card Button")
					})
					ui.Button("Auxiliary").Style(s.Position(s.Absolute), s.Left(420), s.Top(240)).KeepFocus()
				})
			}, testkit.WithSize(600, 340), testkit.WithReduceMotion(mm.reduced))

			h.Key(0, ui.KeyTab)
			h.Advance(300 * time.Millisecond)
			if !scope.Open() || !h.Focused("Reference") {
				t.Fatal("setup: keyboard focus did not open interactive card")
			}

			h.Key(0, ui.KeyTab)
			h.SettleFrames(2)
			if !h.Focused("Card Button") {
				t.Fatal("setup: Tab did not move focus into interactive card")
			}

			h.MustClick("Auxiliary")
			h.Advance(time.Second)

			if scope.Open() || h.HasText("Card Button") {
				t.Fatalf("outside KeepFocus click failed to keep card closed: open=%v events=%v", scope.Open(), events)
			}
			if !h.Focused("Reference") || h.Focused("Auxiliary") {
				t.Fatalf("focus did not return to anchor: anchorFocused=%v auxFocused=%v",
					h.Focused("Reference"), h.Focused("Auxiliary"))
			}
			if len(events) != 2 || !events[0] || events[1] {
				t.Fatalf("unexpected open/close sequence: %v", events)
			}
			if h.FrameRequested() {
				t.Fatal("closed card kept requesting frames")
			}
		})

		t.Run(mm.name+"/editor_keepfocus_anchor", func(t *testing.T) {
			var scope hovercard.Scope
			editorVal := ui.NewSignal("notes")
			var editor ui.Element
			h := testkit.New(t, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					editor = ui.TextInput(editorVal).Label("Editor").
						Style(s.Position(s.Absolute), s.Left(24), s.Top(24), s.Width(220))
					anchor := ui.Button("Info").KeepFocus().
						Style(s.Position(s.Absolute), s.Left(24), s.Top(80))
					hovercard.HoverCard(anchor, hovercard.Options{
						Scope:       &scope,
						Interactive: true,
						Placement:   hovercard.BottomStart,
						OpenDelay:   -1,
					}, func() {
						ui.Button("Card Button")
					})
					ui.Button("Auxiliary").KeepFocus().
						Style(s.Position(s.Absolute), s.Left(420), s.Top(240))
				})
			}, testkit.WithSize(600, 340), testkit.WithReduceMotion(mm.reduced))

			editor.Focus()
			h.SettleFrames(2)
			moveToHoverTrigger(t, h, "Info")
			h.Advance(300 * time.Millisecond)
			if !scope.Open() {
				t.Fatal("setup: interactive card did not open on hover")
			}

			btn := h.MustFind("Card Button")
			h.ClickAt(btn.Center())
			h.SettleFrames(2)
			if !h.Focused("Card Button") {
				t.Fatal("setup: focus did not enter interactive card")
			}

			h.MustClick("Auxiliary")
			h.Advance(time.Second)

			if scope.Open() || h.HasText("Card Button") {
				t.Fatalf("outside KeepFocus click failed to keep card closed: open=%v", scope.Open())
			}
			if !editor.Focused() || h.Focused("Info") || h.Focused("Auxiliary") {
				t.Fatalf("focus did not return to editor: editorFocused=%v infoFocused=%v auxFocused=%v",
					editor.Focused(), h.Focused("Info"), h.Focused("Auxiliary"))
			}
			if h.FrameRequested() {
				t.Fatal("closed card kept requesting frames")
			}
		})
	}
}

func TestInteractiveKeyboardTabEscapeReturnsToAnchorWithoutReopen(t *testing.T) {
	for _, mm := range motionModes() {
		t.Run(mm.name, func(t *testing.T) {
			var scope hovercard.Scope
			var events []bool
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() {
					anchor := ui.Button("Trigger")
					hovercard.HoverCard(anchor, hovercard.Options{
						Scope:       &scope,
						Interactive: true,
						Placement:   hovercard.EndStart,
						OnOpenChange: func(open bool) {
							events = append(events, open)
						},
					}, func() {
						ui.Button("Inside Action")
					})
					ui.Button("After")
				})
			}, testkit.WithSize(680, 320), testkit.WithReduceMotion(mm.reduced))

			h.Key(0, ui.KeyTab)
			h.Advance(300 * time.Millisecond)
			if !scope.Open() || !h.Focused("Trigger") {
				t.Fatal("setup: Tab did not focus trigger and open card")
			}

			h.Key(0, ui.KeyTab)
			h.SettleFrames(2)
			if !h.Focused("Inside Action") {
				t.Fatal("setup: Tab did not move focus inside interactive card")
			}

			h.Key(0, ui.KeyEscape)
			h.Advance(time.Second)

			if scope.Open() || h.HasText("Inside Action") {
				t.Fatalf("Escape left card open or reopened it: open=%v events=%v", scope.Open(), events)
			}
			if !h.Focused("Trigger") {
				t.Fatal("Escape did not return focus to trigger")
			}
			if len(events) != 2 || !events[0] || events[1] {
				t.Fatalf("unexpected open/close sequence: %v", events)
			}
			if h.FrameRequested() {
				t.Fatal("closed card kept requesting frames")
			}
		})
	}
}

func TestInteractiveEscapeOpeningDialogPreservesDialogFocus(t *testing.T) {
	for _, mm := range motionModes() {
		for _, dialogBefore := range []bool{false, true} {
			order := "dialog_after"
			if dialogBefore {
				order = "dialog_before"
			}
			t.Run(mm.name+"/"+order, func(t *testing.T) {
				var scope hovercard.Scope
				var ctx *ui.Context
				dlgOpen := ui.NewSignal(false)
				mountDialog := func() {
					surface.Dialog(dlgOpen, surface.DialogOptions{
						Title: prop.Str("Confirm Action"),
					}, func() {
						ui.Text("Dialog Body")
					}, func() {
						ui.Button("Confirm").OnClick(func() { dlgOpen.Set(false) })
					}, nil)
				}
				h := testkit.New(t, func() {
					ctx = ui.Current()
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() {
						if dialogBefore {
							mountDialog()
						}
						anchor := ui.Button("Trigger")
						hovercard.HoverCard(anchor, hovercard.Options{
							Scope:       &scope,
							Interactive: true,
							Placement:   hovercard.EndStart,
							OnOpenChange: func(open bool) {
								if !open {
									dlgOpen.Set(true)
								}
							},
						}, func() {
							ui.Button("Inside Action")
						})
						if !dialogBefore {
							mountDialog()
						}
					})
				}, testkit.WithSize(680, 360), testkit.WithReduceMotion(mm.reduced))

				h.Key(0, ui.KeyTab)
				h.Advance(300 * time.Millisecond)
				h.Key(0, ui.KeyTab)
				h.SettleFrames(2)
				if !h.Focused("Inside Action") {
					t.Fatal("setup: focus did not enter interactive panel")
				}

				h.Key(0, ui.KeyEscape)
				h.Advance(time.Second)

				if scope.Open() {
					t.Fatal("hover card stayed open after Escape")
				}
				if !dlgOpen.Peek() || !h.HasText("Dialog Body") {
					t.Fatal("Dialog did not open from OnOpenChange(false)")
				}
				if !ctx.FocusInOverlay() || h.Focused("Trigger") {
					t.Fatalf("Dialog did not keep focus: focusInOverlay=%v triggerFocused=%v",
						ctx.FocusInOverlay(), h.Focused("Trigger"))
				}
				if h.FrameRequested() {
					t.Fatal("settled dialog kept requesting frames")
				}
			})
		}
	}
}

func TestInteractiveNestedPickerDismissRestoresEditorFocus(t *testing.T) {
	for _, mm := range motionModes() {
		for _, closeMode := range []string{"scope_dismiss", "outside_keepfocus"} {
			t.Run(mm.name+"/"+closeMode, func(t *testing.T) {
				var scope hovercard.Scope
				editorVal := ui.NewSignal("hello")
				query := ui.NewSignal("")
				selected := ui.NewSignal("")
				var editor ui.Element
				var saved string
				h := testkit.New(t, func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
						ui.Column().Style(s.Position(s.Absolute), s.Left(24), s.Top(24), s.Gap(20)).Children(func() {
							editor = ui.TextInput(editorVal).Label("Editor").Style(s.Width(260))
							anchor := ui.Button("Filters").KeepFocus()
							hovercard.HoverCard(anchor, hovercard.Options{
								Scope:       &scope,
								Interactive: true,
								Placement:   hovercard.BottomStart,
								OpenDelay:   -1,
								OnOpenChange: func(open bool) {
									if !open {
										saved = query.Peek()
									}
								},
							}, func() {
								picker.Select(selected, []picker.SelectOption{{ID: "a", Label: "Alpha"}}, picker.SelectOptions{
									Label:             prop.Str("Model"),
									PopupSearch:       true,
									Query:             query,
									SearchPlaceholder: prop.Str("Find"),
								})
							})
						})
						ui.Button("Auxiliary").KeepFocus().Style(s.Position(s.Absolute), s.Left(560), s.Top(340))
					})
				}, testkit.WithSize(720, 420), testkit.WithReduceMotion(mm.reduced))

				editor.Focus()
				h.SettleFrames(2)
				moveToHoverTrigger(t, h, "Filters")
				h.Advance(300 * time.Millisecond)
				if !scope.Open() {
					t.Fatal("setup: interactive card did not open on hover")
				}

				h.ClickAt(h.MustAccessByRole(ui.RolePopUpButton, "Model").Bounds.Center())
				h.SettleFrames(2)
				h.Type("Al")
				if !h.Focused("Find") || query.Peek() != "Al" {
					t.Fatalf("setup: nested picker search not focused/updated: focused=%v query=%q",
						h.Focused("Find"), query.Peek())
				}

				if closeMode == "scope_dismiss" {
					h.MoveTo(ui.Point{X: 690, Y: 390})
					scope.Dismiss()
				} else {
					h.MustClick("Auxiliary")
				}
				h.Advance(time.Second)

				if scope.Open() {
					t.Fatalf("%s left card open", closeMode)
				}
				if closeMode == "scope_dismiss" && saved != "Al" {
					t.Fatalf("dismiss lost query snapshot: saved=%q", saved)
				}
				if !editor.Focused() || h.Focused("Filters") || h.Focused("Auxiliary") {
					t.Fatalf("focus did not return to editor after nested picker %s: editorFocused=%v anchorFocused=%v auxFocused=%v",
						closeMode, editor.Focused(), h.Focused("Filters"), h.Focused("Auxiliary"))
				}
				if h.FrameRequested() {
					t.Fatal("closed card kept requesting frames")
				}
			})
		}
	}
}

func TestInteractiveKeyboardTabReopensAfterEditorRestore(t *testing.T) {
	for _, mm := range motionModes() {
		t.Run(mm.name, func(t *testing.T) {
			var scope hovercard.Scope
			editorVal := ui.NewSignal("draft")
			var editor ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(20)).Children(func() {
					editor = ui.TextInput(editorVal).Label("Editor").Style(s.Width(260))
					anchor := ui.Button("Details")
					hovercard.HoverCard(anchor, hovercard.Options{
						Scope:       &scope,
						Interactive: true,
						Placement:   hovercard.BottomStart,
						OpenDelay:   -1,
					}, func() {
						ui.Button("Inspect")
					})
				})
			}, testkit.WithSize(680, 360), testkit.WithReduceMotion(mm.reduced))

			editor.Focus()
			h.SettleFrames(2)
			moveToHoverTrigger(t, h, "Details")
			h.Advance(300 * time.Millisecond)
			btn := h.MustFind("Inspect")
			h.ClickAt(btn.Center())
			h.MoveTo(ui.Point{X: 650, Y: 330})
			h.Key(0, ui.KeyEscape)
			h.Advance(time.Second)

			if scope.Open() || !editor.Focused() {
				t.Fatalf("setup: Escape did not restore editor focus: open=%v editorFocused=%v",
					scope.Open(), editor.Focused())
			}

			// Tab from editor to anchor must still open the keyboard preview cleanly.
			h.Key(0, ui.KeyTab)
			h.Advance(300 * time.Millisecond)
			if !h.Focused("Details") || !scope.Open() {
				t.Fatalf("Tab onto anchor after editor restore failed to reopen: anchorFocused=%v open=%v",
					h.Focused("Details"), scope.Open())
			}
		})
	}
}

func TestInteractiveUnfocusedHoverOutsideClickFocusHandling(t *testing.T) {
	for _, mm := range motionModes() {
		t.Run(mm.name+"/outside_keepfocus_returns_to_anchor", func(t *testing.T) {
			var scope hovercard.Scope
			var events []bool
			h := testkit.New(t, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					anchor := ui.Button("Reference").Style(s.Position(s.Absolute), s.Left(24), s.Top(24))
					hovercard.HoverCard(anchor, hovercard.Options{
						Scope:       &scope,
						Interactive: true,
						Placement:   hovercard.BottomStart,
						OpenDelay:   -1,
						OnOpenChange: func(open bool) {
							events = append(events, open)
						},
					}, func() {
						ui.Button("Card Button")
					})
					ui.Button("Auxiliary").Style(s.Position(s.Absolute), s.Left(420), s.Top(240)).KeepFocus()
				})
			}, testkit.WithSize(600, 340), testkit.WithReduceMotion(mm.reduced))

			// No initial focus: open purely via pointer hover, focus panel button, then click outside KeepFocus button.
			moveToHoverTrigger(t, h, "Reference")
			h.Advance(300 * time.Millisecond)
			if !scope.Open() {
				t.Fatal("setup: interactive card did not open on hover")
			}

			btn := h.MustFind("Card Button")
			h.ClickAt(btn.Center())
			h.SettleFrames(2)
			if !h.Focused("Card Button") {
				t.Fatal("setup: focus did not enter interactive card")
			}

			h.MustClick("Auxiliary")
			h.Advance(time.Second)

			if scope.Open() || h.HasText("Card Button") {
				t.Fatalf("outside KeepFocus click failed to close card: open=%v events=%v", scope.Open(), events)
			}
			if !h.Focused("Reference") || h.Focused("Auxiliary") {
				t.Fatalf("focus did not return to anchor: anchorFocused=%v auxFocused=%v",
					h.Focused("Reference"), h.Focused("Auxiliary"))
			}
			if len(events) != 2 || !events[0] || events[1] {
				t.Fatalf("unexpected open/close sequence: %v", events)
			}
			if h.FrameRequested() {
				t.Fatal("closed card kept requesting frames")
			}
		})

		t.Run(mm.name+"/outside_ordinary_button_keeps_focus", func(t *testing.T) {
			var scope hovercard.Scope
			h := testkit.New(t, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					anchor := ui.Button("Reference").Style(s.Position(s.Absolute), s.Left(24), s.Top(24))
					hovercard.HoverCard(anchor, hovercard.Options{
						Scope:       &scope,
						Interactive: true,
						Placement:   hovercard.BottomStart,
						OpenDelay:   -1,
					}, func() {
						ui.Button("Card Button")
					})
					ui.Button("Outside").Style(s.Position(s.Absolute), s.Left(420), s.Top(240))
				})
			}, testkit.WithSize(600, 340), testkit.WithReduceMotion(mm.reduced))

			moveToHoverTrigger(t, h, "Reference")
			h.Advance(300 * time.Millisecond)
			if !scope.Open() {
				t.Fatal("setup: interactive card did not open on hover")
			}

			btn := h.MustFind("Card Button")
			h.ClickAt(btn.Center())
			h.SettleFrames(2)
			if !h.Focused("Card Button") {
				t.Fatal("setup: focus did not enter interactive card")
			}

			h.MustClick("Outside")
			h.Advance(time.Second)

			if scope.Open() || h.HasText("Card Button") {
				t.Fatalf("outside click failed to close card: open=%v", scope.Open())
			}
			if !h.Focused("Outside") || h.Focused("Reference") {
				t.Fatalf("ordinary outside button did not retain focus: outsideFocused=%v anchorFocused=%v",
					h.Focused("Outside"), h.Focused("Reference"))
			}
			if h.FrameRequested() {
				t.Fatal("closed card kept requesting frames")
			}
		})
	}
}

func TestInteractiveNestedCardBlurFocusMovePreservedOnOuterDismiss(t *testing.T) {
	for _, mm := range motionModes() {
		t.Run(mm.name, func(t *testing.T) {
			var outer, inner hovercard.Scope
			editorVal := ui.NewSignal("notes")
			var editor, dest ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() {
					editor = ui.TextInput(editorVal).Label("Editor").Style(s.Width(240))
					outerAnchor := ui.Button("Outer Anchor").KeepFocus()
					hovercard.HoverCard(outerAnchor, hovercard.Options{
						Scope:       &outer,
						Interactive: true,
						OpenDelay:   -1,
						Placement:   hovercard.EndStart,
					}, func() {
						innerAnchor := ui.Button("Inner Anchor")
						hovercard.HoverCard(innerAnchor, hovercard.Options{
							Scope:       &inner,
							Interactive: true,
							OpenDelay:   -1,
							Placement:   hovercard.EndStart,
						}, func() {
							ui.Button("Inner Action").OnFocus(func(on bool) {
								if !on {
									dest.Focus()
								}
							})
						})
					})
					dest = ui.Button("Destination")
				})
			}, testkit.WithSize(840, 420), testkit.WithReduceMotion(mm.reduced))

			editor.Focus()
			h.SettleFrames(2)
			if !editor.Focused() {
				t.Fatal("setup: editor did not receive focus")
			}

			moveToHoverTrigger(t, h, "Outer Anchor")
			h.Advance(100 * time.Millisecond)
			if !outer.Open() {
				t.Fatal("setup: outer card did not open")
			}

			innerRect := h.MustFind("Inner Anchor")
			h.MoveTo(innerRect.Center())
			h.Advance(100 * time.Millisecond)
			if !inner.Open() {
				t.Fatal("setup: inner card did not open")
			}

			actionRect := h.MustFind("Inner Action")
			h.ClickAt(actionRect.Center())
			h.SettleFrames(2)
			if !h.Focused("Inner Action") {
				t.Fatal("setup: inner action button did not receive focus")
			}

			h.MoveTo(ui.Point{X: 810, Y: 390})
			h.Frame()

			outer.Dismiss()
			h.Advance(time.Second)

			if outer.Open() {
				t.Fatal("outer card stayed open after Dismiss")
			}
			if !dest.Focused() || editor.Focused() {
				t.Fatalf("blur handler host focus was overridden: destFocused=%v editorFocused=%v",
					dest.Focused(), editor.Focused())
			}
			if h.FrameRequested() {
				t.Fatal("closed card kept requesting frames")
			}
		})
	}
}
