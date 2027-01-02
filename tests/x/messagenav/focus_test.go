package messagenav_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/x/messagenav"
)

func TestNavigatorPinnedEscapeInsideExternalEditorStaysOpenAndKeepsFocus(t *testing.T) {
	var state messagenav.NavigatorState
	prefs := ui.NewSignal(messagenav.NavigatorPrefs{Pinned: true})
	editorText := ui.NewSignal("editing note")
	hostEscapes := 0
	entries := []messagenav.Entry{
		{ID: "t1", Round: 1, Label: "First turn"},
		{ID: "t2", Round: 2, Label: "Second turn"},
	}

	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEscape, func() { hostEscapes++ })
		ui.Row().Style(s.Size(s.Fill), s.Padding(16), s.Gap(24)).Children(func() {
			messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{
				Options: messagenav.Options{Label: prop.Str("Turns")},
				Prefs:   prefs,
			})
			ui.TextInput(editorText).Label("External Editor").Style(s.MarginStart(420), s.Width(220), s.Height(32))
		})
	}, testkit.WithSize(800, 560), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	state.SetOpen(true)
	h.SettleFrames(3)
	if !state.Open() {
		t.Fatal("pinned navigator did not open")
	}

	h.MustClick("External Editor")
	if !h.Focused("External Editor") || !state.Open() {
		t.Fatalf("external editor setup failed: focused=%v open=%v", h.Focused("External Editor"), state.Open())
	}

	h.Key(0, ui.KeyEscape)
	h.SettleFrames(3)

	if !state.Open() {
		t.Fatal("Escape inside External Editor closed pinned Navigator")
	}
	if !h.Focused("External Editor") {
		t.Fatalf("Escape inside External Editor stole focus (trigger focused=%v)", h.Focused("Open turn directory"))
	}
	if hostEscapes != 1 {
		t.Fatalf("pinned Navigator swallowed external Escape: hostEscapes=%d, want 1", hostEscapes)
	}
}

func TestNavigatorPinnedEscapeInsidePanelClosesAndRestoresFocus(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "t1", Round: 1, Label: "First turn"},
		{ID: "t2", Round: 2, Label: "Second turn"},
	}

	t.Run("normal-trigger", func(t *testing.T) {
		for _, target := range []string{"Search conversation", "Return to latest"} {
			t.Run(target, func(t *testing.T) {
				var state messagenav.NavigatorState
				prefs := ui.NewSignal(messagenav.NavigatorPrefs{Pinned: true})
				h := testkit.New(t, func() {
					messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{
						Options:  messagenav.Options{Label: prop.Str("Turns")},
						Prefs:    prefs,
						OnLatest: func() {},
					})
				}, testkit.WithSize(640, 560), testkit.WithReduceMotion(true))
				h.SetLocale("en")

				h.MustClick("Open turn directory")
				if target != "Search conversation" {
					h.MustFocus(target)
				}
				h.Key(0, ui.KeyEscape)
				h.SettleFrames(3)

				if state.Open() {
					t.Fatalf("Escape from %q did not close pinned panel", target)
				}
				if !h.Focused("Open turn directory") {
					t.Fatalf("Escape from %q did not restore focus to anchor", target)
				}
			})
		}
	})

	t.Run("keepfocus-toolbar-returns-to-opener", func(t *testing.T) {
		var state messagenav.NavigatorState
		prefs := ui.NewSignal(messagenav.NavigatorPrefs{Pinned: true})
		editorText := ui.NewSignal("draft")
		h := testkit.New(t, func() {
			ui.Row().Style(s.Size(s.Fill), s.Padding(16), s.Gap(24)).Children(func() {
				ui.Box().KeepFocus().Children(func() {
					messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{
						Options: messagenav.Options{Label: prop.Str("Turns")},
						Prefs:   prefs,
					})
				})
				ui.TextInput(editorText).Label("External Editor").Style(s.MarginStart(420), s.Width(220), s.Height(32))
			})
		}, testkit.WithSize(800, 560), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustClick("External Editor")
		if !h.Focused("External Editor") {
			t.Fatal("editor did not receive focus")
		}
		h.MustClick("Open turn directory")
		if !state.Open() || !h.Focused("Search conversation") {
			t.Fatalf("panel did not open with search focus: open=%v searchFocused=%v", state.Open(), h.Focused("Search conversation"))
		}

		h.Key(0, ui.KeyEscape)
		h.SettleFrames(3)

		if state.Open() {
			t.Fatal("Escape inside pinned panel did not close")
		}
		if !h.Focused("External Editor") {
			t.Fatalf("closing pinned panel did not return focus to prior KeepFocus opener (trigger focused=%v)", h.Focused("Open turn directory"))
		}
	})
}

func TestNavigatorUnpinnedEscapeNormalExternalAndIME(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "t1", Round: 1, Label: "First turn"},
		{ID: "t2", Round: 2, Label: "中文文档"},
	}

	t.Run("normal", func(t *testing.T) {
		var state messagenav.NavigatorState
		h := testkit.New(t, func() {
			messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{
				Options: messagenav.Options{Label: prop.Str("Turns")},
			})
		}, testkit.WithSize(640, 560), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustClick("Open turn directory")
		h.Key(0, ui.KeyEscape)
		h.SettleFrames(3)

		if state.Open() || !h.Focused("Open turn directory") {
			t.Fatalf("unpinned Escape: open=%v triggerFocused=%v", state.Open(), h.Focused("Open turn directory"))
		}
	})

	t.Run("external-focus-preserved", func(t *testing.T) {
		var state messagenav.NavigatorState
		editorText := ui.NewSignal("draft")
		var editor ui.Element
		h := testkit.New(t, func() {
			ui.Row().Style(s.Size(s.Fill), s.Padding(16), s.Gap(24)).Children(func() {
				messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{
					Options: messagenav.Options{Label: prop.Str("Turns")},
				})
				editor = ui.TextInput(editorText).Label("External Editor")
				editor.Style(s.MarginStart(420), s.Width(220), s.Height(32))
			})
		}, testkit.WithSize(800, 560), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustClick("Open turn directory")
		editor.Focus()
		h.Frame()
		if !state.Open() || !h.Focused("External Editor") {
			t.Fatalf("setup failed: open=%v editorFocused=%v", state.Open(), h.Focused("External Editor"))
		}

		h.Key(0, ui.KeyEscape)
		h.SettleFrames(3)

		if state.Open() {
			t.Fatal("unpinned Escape did not close directory")
		}
		if !h.Focused("External Editor") {
			t.Fatalf("unpinned Escape stole focus from External Editor (trigger focused=%v)", h.Focused("Open turn directory"))
		}
	})

	t.Run("active-dialog-preserved", func(t *testing.T) {
		var state messagenav.NavigatorState
		dlgOpen := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
				messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{
					Options: messagenav.Options{Label: prop.Str("Turns")},
				})
				surface.Dialog(dlgOpen, surface.DialogOptions{Title: prop.Str("Confirm")}, func() {
					ui.Button("Dialog Confirm").AutoFocus()
				}, nil, nil)
			})
		}, testkit.WithSize(640, 560), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustClick("Open turn directory")
		dlgOpen.Set(true)
		h.SettleFrames(3)
		if !h.Focused("Dialog Confirm") {
			t.Fatal("dialog did not receive focus")
		}

		state.SetOpen(false)
		h.SettleFrames(3)
		if state.Open() || !h.Focused("Dialog Confirm") {
			t.Fatalf("closing navigator stole dialog focus: open=%v dialogFocused=%v", state.Open(), h.Focused("Dialog Confirm"))
		}
	})

	t.Run("ime-composition", func(t *testing.T) {
		var state messagenav.NavigatorState
		h := testkit.New(t, func() {
			messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{
				Options: messagenav.Options{Label: prop.Str("Turns")},
			})
		}, testkit.WithSize(640, 560), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustClick("Open turn directory")
		h.Compose("文", 1)
		h.Key(0, ui.KeyEscape)
		if !state.Open() || !h.Focused("Search conversation") {
			t.Fatalf("IME Escape closed directory: open=%v searchFocused=%v", state.Open(), h.Focused("Search conversation"))
		}
		h.Type("文")
		h.Frame()
		h.Key(0, ui.KeyEscape)
		h.SettleFrames(3)
		if state.Open() || !h.Focused("Open turn directory") {
			t.Fatalf("post-IME Escape failed: open=%v triggerFocused=%v", state.Open(), h.Focused("Open turn directory"))
		}
	})

	t.Run("live-pin-toggle", func(t *testing.T) {
		var state messagenav.NavigatorState
		prefs := ui.NewSignal(messagenav.NavigatorPrefs{Pinned: false})
		editorText := ui.NewSignal("draft")
		var editor ui.Element
		hostEscapes := 0
		h := testkit.New(t, func() {
			ui.Shortcut(0, ui.KeyEscape, func() { hostEscapes++ })
			ui.Row().Style(s.Size(s.Fill), s.Padding(16), s.Gap(24)).Children(func() {
				messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{
					Options: messagenav.Options{Label: prop.Str("Turns")},
					Prefs:   prefs,
				})
				editor = ui.TextInput(editorText).Label("External Editor")
				editor.Style(s.MarginStart(420), s.Width(220), s.Height(32))
			})
		}, testkit.WithSize(800, 560), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		// Open unpinned, toggle to pinned while mounted, move focus to editor, press Escape -> stays open.
		h.MustClick("Open turn directory")
		h.MustClick("Pin directory")
		if !prefs.Peek().Pinned {
			t.Fatal("pin toggle did not activate")
		}
		h.MustClick("External Editor")
		h.Key(0, ui.KeyEscape)
		h.SettleFrames(3)
		if !state.Open() || !h.Focused("External Editor") || hostEscapes != 1 {
			t.Fatalf("after live pin: open=%v editorFocused=%v hostEscapes=%d", state.Open(), h.Focused("External Editor"), hostEscapes)
		}

		// Toggle back to unpinned while mounted, focus editor programmatically, press Escape -> closes without stealing focus.
		h.MustClick("Pin directory")
		if prefs.Peek().Pinned {
			t.Fatal("pin toggle did not deactivate")
		}
		editor.Focus()
		h.Frame()
		h.Key(0, ui.KeyEscape)
		h.SettleFrames(3)
		if state.Open() || !h.Focused("External Editor") {
			t.Fatalf("after live unpin: open=%v editorFocused=%v", state.Open(), h.Focused("External Editor"))
		}
	})
}

func TestDirectoryOnDismissFocusHandoff(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "t1", Round: 1, Label: "First turn"},
		{ID: "t2", Round: 2, Label: "Second turn"},
	}
	for _, from := range []string{"search", "list"} {
		t.Run(from, func(t *testing.T) {
			var state messagenav.State
			var target ui.Element
			dismissed := 0
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
					messagenav.Directory(&state, entries, messagenav.DirectoryOptions{
						Search: true,
						Options: messagenav.Options{
							Label:  prop.Str("Contents"),
							Height: 240,
						},
						OnDismiss: func() {
							dismissed++
							target.Focus()
						},
					})
					target = ui.Button("Target button")
				})
			}, testkit.WithSize(480, 420), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			if from == "search" {
				h.MustClick("Search conversation")
			} else {
				h.MustClick("First turn")
			}
			h.Key(0, ui.KeyEscape)
			h.SettleFrames(3)

			if dismissed != 1 || !h.Focused("Target button") {
				t.Fatalf("OnDismiss from %s: dismissed=%d targetFocused=%v", from, dismissed, h.Focused("Target button"))
			}
		})
	}
}

func TestNavigatorHeldEscapeInsideDialogKeepsDialogOpenAndReturnsToEditor(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "t1", Round: 1, Label: "First turn"},
		{ID: "t2", Round: 2, Label: "Second turn"},
	}
	for _, pinned := range []bool{false, true} {
		pinName := "unpinned"
		if pinned {
			pinName = "pinned"
		}
		for _, reduced := range []bool{true, false} {
			modeName := "normal-motion"
			if reduced {
				modeName = "reduced-motion"
			}
			t.Run(pinName+"/"+modeName, func(t *testing.T) {
				var state messagenav.NavigatorState
				prefs := ui.NewSignal(messagenav.NavigatorPrefs{Pinned: pinned})
				dlgOpen := ui.NewSignal(true)
				editorText := ui.NewSignal("draft inside dialog")

				h := testkit.New(t, func() {
					surface.Dialog(dlgOpen, surface.DialogOptions{Title: prop.Str("Editor dialog")}, func() {
						ui.Column().Style(s.Width(420), s.Gap(12)).Children(func() {
							ui.TextInput(editorText).Label("Dialog Editor").Style(s.Width(360), s.Height(32))
							ui.Row().KeepFocus().Children(func() {
								messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{
									Options: messagenav.Options{Label: prop.Str("Turns")},
									Prefs:   prefs,
								})
							})
						})
					}, nil, nil)
				}, testkit.WithSize(800, 620), testkit.WithReduceMotion(reduced))
				h.SetLocale("en")

				h.MustClick("Dialog Editor")
				if !h.Focused("Dialog Editor") {
					t.Fatal("Dialog Editor did not receive focus")
				}
				h.MustClick("Open turn directory")
				if !state.Open() || !h.Focused("Search conversation") {
					t.Fatalf("directory did not open with search focus: open=%v searchFocused=%v", state.Open(), h.Focused("Search conversation"))
				}

				h.KeyPress(0, ui.KeyEscape)
				h.KeyRepeat(0, ui.KeyEscape)
				h.KeyRelease(0, ui.KeyEscape)
				h.SettleFrames(16)

				if state.Open() {
					t.Fatal("held Escape did not close directory")
				}
				if !dlgOpen.Peek() {
					t.Fatal("held Escape repeat closed enclosing Dialog")
				}
				if !h.Focused("Dialog Editor") {
					t.Fatalf("held Escape did not return focus to Dialog Editor (trigger focused=%v)", h.Focused("Open turn directory"))
				}

				// Fresh Escape after release must still close the outer Dialog.
				h.Key(0, ui.KeyEscape)
				h.SettleFrames(8)
				if dlgOpen.Peek() {
					t.Fatal("fresh Escape after release did not close Dialog")
				}
			})
		}
	}
}

func TestNavigatorHeldEscapeOnRootEditorDoesNotFireHostShortcut(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "t1", Round: 1, Label: "First turn"},
		{ID: "t2", Round: 2, Label: "Second turn"},
	}
	for _, pinned := range []bool{false, true} {
		pinName := "unpinned"
		if pinned {
			pinName = "pinned"
		}
		for _, reduced := range []bool{true, false} {
			modeName := "normal-motion"
			if reduced {
				modeName = "reduced-motion"
			}
			t.Run(pinName+"/"+modeName, func(t *testing.T) {
				var state messagenav.NavigatorState
				prefs := ui.NewSignal(messagenav.NavigatorPrefs{Pinned: pinned})
				editorText := ui.NewSignal("root editor")
				hostEscapes := 0

				h := testkit.New(t, func() {
					ui.Shortcut(0, ui.KeyEscape, func() { hostEscapes++ })
					ui.Row().Style(s.Size(s.Fill), s.Padding(16), s.Gap(24)).Children(func() {
						messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{
							Options: messagenav.Options{Label: prop.Str("Turns")},
							Prefs:   prefs,
						})
						ui.TextInput(editorText).Label("Root Editor").Style(s.MarginStart(420), s.Width(220), s.Height(32))
					})
				}, testkit.WithSize(800, 560), testkit.WithReduceMotion(reduced))
				h.SetLocale("en")

				h.MustClick("Root Editor")
				if !h.Focused("Root Editor") {
					t.Fatal("Root Editor did not receive focus")
				}
				state.SetOpen(true)
				h.SettleFrames(4)
				if !state.Open() || !h.Focused("Search conversation") {
					t.Fatalf("programmatic open setup failed: open=%v searchFocused=%v", state.Open(), h.Focused("Search conversation"))
				}

				h.KeyPress(0, ui.KeyEscape)
				h.KeyRepeat(0, ui.KeyEscape)
				h.KeyRelease(0, ui.KeyEscape)
				h.SettleFrames(16)

				if state.Open() {
					t.Fatal("held Escape did not close directory")
				}
				if hostEscapes != 0 {
					t.Fatalf("held Escape repeat fired host shortcut %d times", hostEscapes)
				}
				if !h.Focused("Root Editor") {
					t.Fatalf("held Escape did not restore Root Editor focus (trigger focused=%v)", h.Focused("Open turn directory"))
				}

				// Fresh Escape after release must still reach the host shortcut.
				h.Key(0, ui.KeyEscape)
				if hostEscapes != 1 {
					t.Fatalf("fresh Escape after release fired host shortcut %d times, want 1", hostEscapes)
				}
			})
		}
	}
}

func TestNavigatorPinnedEscapeFromTriggerClosesDirectoryOnly(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "t1", Round: 1, Label: "First turn"},
		{ID: "t2", Round: 2, Label: "Second turn"},
	}

	t.Run("inside-dialog", func(t *testing.T) {
		for _, reduced := range []bool{true, false} {
			modeName := "normal-motion"
			if reduced {
				modeName = "reduced-motion"
			}
			t.Run(modeName, func(t *testing.T) {
				var state messagenav.NavigatorState
				prefs := ui.NewSignal(messagenav.NavigatorPrefs{Pinned: true})
				dlgOpen := ui.NewSignal(true)
				editorText := ui.NewSignal("draft inside dialog")

				h := testkit.New(t, func() {
					surface.Dialog(dlgOpen, surface.DialogOptions{Title: prop.Str("Editor dialog")}, func() {
						ui.Column().Style(s.Width(420), s.Gap(12)).Children(func() {
							ui.TextInput(editorText).Label("Dialog Editor").Style(s.Width(360), s.Height(32))
							ui.Row().KeepFocus().Children(func() {
								messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{
									Options: messagenav.Options{Label: prop.Str("Turns")},
									Prefs:   prefs,
								})
							})
						})
					}, nil, nil)
				}, testkit.WithSize(800, 620), testkit.WithReduceMotion(reduced))
				h.SetLocale("en")

				h.MustClick("Dialog Editor")
				h.MustClick("Open turn directory")
				if !state.Open() || !h.Focused("Search conversation") {
					t.Fatalf("setup failed: open=%v searchFocused=%v", state.Open(), h.Focused("Search conversation"))
				}

				for i := 0; i < 20 && !h.Focused("Open turn directory"); i++ {
					h.Key(0, ui.KeyTab)
				}
				if !h.Focused("Open turn directory") || !state.Open() {
					t.Fatalf("Tab to trigger failed: triggerFocused=%v open=%v", h.Focused("Open turn directory"), state.Open())
				}

				h.Key(0, ui.KeyEscape)
				h.SettleFrames(16)

				if state.Open() {
					t.Fatal("Escape from trigger did not close pinned directory")
				}
				if !dlgOpen.Peek() {
					t.Fatal("Escape from trigger closed enclosing Dialog along with pinned directory")
				}

				h.Key(0, ui.KeyEscape)
				h.SettleFrames(8)
				if dlgOpen.Peek() {
					t.Fatal("fresh Escape after closing directory did not close Dialog")
				}
			})
		}
	})

	t.Run("root-window", func(t *testing.T) {
		var state messagenav.NavigatorState
		prefs := ui.NewSignal(messagenav.NavigatorPrefs{Pinned: true})
		hostEscapes := 0

		h := testkit.New(t, func() {
			ui.Shortcut(0, ui.KeyEscape, func() { hostEscapes++ })
			ui.Row().Style(s.Size(s.Fill), s.Padding(16), s.Gap(24)).Children(func() {
				messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{
					Options: messagenav.Options{Label: prop.Str("Turns")},
					Prefs:   prefs,
				})
				ui.Button("Outside")
			})
		}, testkit.WithSize(800, 560), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustClick("Open turn directory")
		for i := 0; i < 20 && !h.Focused("Open turn directory"); i++ {
			h.Key(0, ui.KeyTab)
		}
		if !h.Focused("Open turn directory") || !state.Open() {
			t.Fatalf("Tab to trigger failed: triggerFocused=%v open=%v", h.Focused("Open turn directory"), state.Open())
		}

		h.Key(0, ui.KeyEscape)
		h.SettleFrames(4)

		if state.Open() || hostEscapes != 0 {
			t.Fatalf("pinned Escape from trigger: open=%v hostEscapes=%d", state.Open(), hostEscapes)
		}

		h.Key(0, ui.KeyEscape)
		if hostEscapes != 1 {
			t.Fatalf("fresh Escape after close did not reach host: hostEscapes=%d", hostEscapes)
		}
	})
}

func TestNavigatorReopenWhileEscapeHeldIgnoresRepeat(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "t1", Round: 1, Label: "First turn"},
		{ID: "t2", Round: 2, Label: "Second turn"},
	}
	for _, pinned := range []bool{false, true} {
		pinName := "unpinned"
		if pinned {
			pinName = "pinned"
		}
		t.Run(pinName, func(t *testing.T) {
			var state messagenav.NavigatorState
			prefs := ui.NewSignal(messagenav.NavigatorPrefs{Pinned: pinned})
			editorText := ui.NewSignal("root editor")
			hostEscapes := 0

			h := testkit.New(t, func() {
				ui.Shortcut(0, ui.KeyEscape, func() { hostEscapes++ })
				ui.Row().Style(s.Size(s.Fill), s.Padding(16), s.Gap(24)).Children(func() {
					messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{
						Options: messagenav.Options{Label: prop.Str("Turns")},
						Prefs:   prefs,
					})
					ui.TextInput(editorText).Label("Root Editor").Style(s.MarginStart(420), s.Width(220), s.Height(32))
				})
			}, testkit.WithSize(800, 560), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			h.MustClick("Root Editor")
			state.SetOpen(true)
			h.SettleFrames(4)
			if !state.Open() || !h.Focused("Search conversation") {
				t.Fatalf("initial open failed: open=%v searchFocused=%v", state.Open(), h.Focused("Search conversation"))
			}

			// First press closes directory while keeping Escape held.
			h.KeyPress(0, ui.KeyEscape)
			h.SettleFrames(4)
			if state.Open() || !h.Focused("Root Editor") {
				t.Fatalf("first press did not close and return focus: open=%v editorFocused=%v", state.Open(), h.Focused("Root Editor"))
			}

			// Reopen while Escape is still held; repeat must not close the reopened directory.
			state.SetOpen(true)
			h.SettleFrames(4)
			if !state.Open() || !h.Focused("Search conversation") {
				t.Fatalf("reopen failed: open=%v searchFocused=%v", state.Open(), h.Focused("Search conversation"))
			}
			h.KeyRepeat(0, ui.KeyEscape)
			h.SettleFrames(4)
			if !state.Open() || hostEscapes != 0 {
				t.Fatalf("held Escape repeat closed reopened directory or hit host: open=%v hostEscapes=%d", state.Open(), hostEscapes)
			}

			// Release clears guard; a fresh Escape closes normally.
			h.KeyRelease(0, ui.KeyEscape)
			h.SettleFrames(4)
			h.Key(0, ui.KeyEscape)
			h.SettleFrames(4)
			if state.Open() || hostEscapes != 0 {
				t.Fatalf("fresh Escape after release failed: open=%v hostEscapes=%d", state.Open(), hostEscapes)
			}
		})
	}
}
