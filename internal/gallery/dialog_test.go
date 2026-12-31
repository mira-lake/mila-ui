package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDialogFormsAndLayout(t *testing.T) {
	for index := range dialogIDs {
		e, ok := LookupCatalogCode(fmt.Sprintf("Dialog-%02d", index+1))
		if !ok || e.key != dialogIDs[index] || e.NavigationModule != "对话框" {
			t.Fatal("missing dialog identity")
		}
		for _, lang := range []string{"zh-Hans", "en"} {
			for _, dark := range []bool{false, true} {
				for _, width := range []int{390, 1280} {
					d := &dialogDemo{}
					tt := newGalleryTester(t, func() {
						c := ui.Current()
						c.SetTheme(theme.Theme(dark))
						ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20)).Children(func() { renderDialog(index, d, false) })
					}, float32(width), 680)
					tt.SetLocale(lang)
					mustClick(t, tt, dialogCopy(lang, "Open"))
					role := ui.RoleDialog
					if index == 4 {
						role = ui.RoleAlertDialog
					}
					panel, ok := tt.AccessByRole(role, dialogCopy(lang, fmt.Sprintf("Heading%d", index)))
					if !ok || panel.Bounds.X < 11 || panel.Bounds.Y < 11 || panel.Bounds.X+panel.Bounds.W > float32(width)-11 || panel.Bounds.Y+panel.Bounds.H > 669 {
						t.Fatalf("form %d %s %d unbounded: %+v", index, lang, width, panel)
					}
					shot(t, tt, fmt.Sprintf("Dialog-%02d-%s-%d-dark-%t", index+1, lang, width, dark))
					if index == 2 {
						if !tt.Focused(dialogCopy(lang, "Field")) {
							t.Fatal("form input not focused")
						}
						tt.Key(0, ui.KeyEnter)
						if !d.Open.Peek() || !tt.HasText(dialogCopy(lang, "Required")) {
							t.Fatal("blank submission not validated")
						}
						tt.Type("你好 · example")
						d.Busy.Set(true)
						tt.Frame()
						tt.Key(0, ui.KeyEnter)
						if !d.Open.Peek() || d.Confirmed.Peek() {
							t.Fatal("busy form submitted")
						}
						d.Busy.Set(false)
						tt.Frame()
						tt.Key(0, ui.KeyEnter)
						if d.Open.Peek() || !d.Confirmed.Peek() || d.Value.Peek() != "你好 · example" {
							t.Fatal("form failed to submit original value")
						}
					} else {
						tt.Key(0, ui.KeyEscape)
						if d.Open.Peek() || d.Confirmed.Peek() {
							t.Fatal("dismissal confirmed an action")
						}
					}
				}
			}
		}
	}
}

func TestDialogNestedAndIndependentInstances(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Dialog-06")
	tt := newGalleryTester(t, s.View, 1280, 900)
	mustClick(t, tt, dialogCopy("zh-Hans", "Open"))
	mustClick(t, tt, dialogCopy("zh-Hans", "OpenChild"))
	tt.Key(0, ui.KeyEscape)
	d := &s.Dialogs.Forms[5]
	if !d.Open.Peek() || d.Child.Peek() || !tt.Focused(dialogCopy("zh-Hans", "OpenChild")) {
		t.Fatalf("child dismissal: parent=%t child=%t focused=%t", d.Open.Peek(), d.Child.Peek(), tt.Focused(dialogCopy("zh-Hans", "OpenChild")))
	}
	tt.Key(0, ui.KeyEscape)
	if d.Open.Peek() || !tt.Focused(dialogCopy("zh-Hans", "Open")) {
		t.Fatal("parent dismissal lost trigger")
	}
	mustClick(t, tt, dialogCopy("zh-Hans", "Open"))
	mustClick(t, tt, dialogCopy("zh-Hans", "OpenChild"))
	childDlg, ok := tt.AccessByRole(ui.RoleDialog, dialogCopy("zh-Hans", "ChildTitle"))
	if !ok {
		t.Fatal("missing child dialog")
	}
	tt.ClickAt(ui.Point{X: max(float32(2), childDlg.Bounds.X-24), Y: max(float32(2), childDlg.Bounds.Y-24)})
	if !d.Open.Peek() || d.Child.Peek() || !tt.Focused(dialogCopy("zh-Hans", "OpenChild")) {
		t.Fatal("child backdrop did not dismiss only the child and restore its trigger")
	}
	tt.Key(0, ui.KeyEscape)
	s.RestoreBrowserLocation("#components/module/dialog")
	tt.Frame()
	mustClick(t, tt, dialogCopy("zh-Hans", "Open"))
	s.Dialogs.Forms[0].init()
	s.Dialogs.Previews[0].init()
	if !s.Dialogs.Modules[0].Open.Peek() || s.Dialogs.Forms[0].Open.Peek() || s.Dialogs.Previews[0].Open.Peek() {
		t.Fatal("module shares another instance")
	}
	tt.Key(0, ui.KeyEscape)
	s.RestoreBrowserLocation("#components/Dialog-01")
	tt.Frame()
	mustClick(t, tt, dialogCopy("zh-Hans", "Footerless"))
	mustClick(t, tt, dialogCopy("zh-Hans", "Open"))
	if _, ok := tt.Find(dialogCopy("zh-Hans", "Continue")); ok {
		t.Fatal("footerless dialog kept actions")
	}
	if detail := s.dialogSections(0); detail.BuildCode != nil || detail.resolveCode() != compiledExample("Dialog-01") {
		t.Fatalf("Dialog-01 drifted from static compiled example: dynamic=%v", detail.BuildCode != nil)
	}
}

func TestCopiedDialogUsage(t *testing.T) {
	s := New()
	defer s.Close()
	for index := range dialogIDs {
		codeID := fmt.Sprintf("Dialog-%02d", index+1)
		want := compiledExample(codeID)
		d := &s.Dialogs.Forms[index]
		d.init()
		for _, language := range []string{"zh-Hans", "en"} {
			s.locale = language
			d.Width.Set("360")
			d.Footerless.Set(index == 0)
			d.Busy.Set(index == 2)
			detail := s.dialogSections(index)
			if detail.BuildCode != nil || detail.resolveCode() != want {
				t.Fatalf("%s (%s): expected static compiled example, dynamic=%v", codeID, language, detail.BuildCode != nil)
			}
		}
		if _, err := parser.ParseFile(token.NewFileSet(), codeID+".go", "package example\nfunc view() {\n"+want+"\n}\n", 0); err != nil {
			t.Fatalf("%s compiled snippet failed syntax check: %v", codeID, err)
		}
	}
}

func TestDialogNestedClosePaths(t *testing.T) {
	for _, closeBy := range []string{"cancel", "submit", "escape", "header", "backdrop", "host"} {
		t.Run(closeBy, func(t *testing.T) {
			d := &dialogDemo{}
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				c.SetTheme(theme.Theme(false))
				renderDialog(5, d, false)
			}, 820, 680)
			mustClick(t, tt, dialogCopy("zh-Hans", "Open"))
			mustClick(t, tt, dialogCopy("zh-Hans", "OpenChild"))
			if closeBy == "host" {
				// Hosts may intentionally discard the parent while the child is open.
				d.Open.Set(false)
				tt.Frame()
			} else {
				mustClick(t, tt, dialogCopy("zh-Hans", "Back"))
				if !d.Open.Peek() || d.Child.Peek() || !tt.Focused(dialogCopy("zh-Hans", "OpenChild")) {
					t.Fatal("child did not return focus")
				}
				switch closeBy {
				case "cancel":
					mustClick(t, tt, dialogCopy("zh-Hans", "Cancel"))
				case "submit":
					mustClick(t, tt, dialogCopy("zh-Hans", "Continue"))
				case "escape":
					tt.Key(0, ui.KeyEscape)
				case "header":
					mustClick(t, tt, "关闭对话框")
				case "backdrop":
					dlg, ok := tt.AccessByRole(ui.RoleDialog, "")
					if !ok {
						t.Fatal("missing open parent dialog")
					}
					tt.ClickAt(ui.Point{X: max(float32(2), dlg.Bounds.X-24), Y: max(float32(2), dlg.Bounds.Y-24)})
				}
			}
			if d.Open.Peek() || d.Child.Peek() || d.Confirmed.Peek() != (closeBy == "submit") {
				t.Fatal("close changed intent or retained child")
			}
			mustClick(t, tt, dialogCopy("zh-Hans", "Open"))
			if d.Child.Peek() {
				t.Fatal("reopening parent resurrected child")
			}
			if _, ok := tt.AccessByRole(ui.RoleDialog, dialogCopy("zh-Hans", "ChildTitle")); ok {
				t.Fatal("child remains mounted")
			}
			mustClick(t, tt, dialogCopy("zh-Hans", "OpenChild"))
			tt.Key(0, ui.KeyEscape)
			if !d.Open.Peek() || !tt.Focused(dialogCopy("zh-Hans", "OpenChild")) {
				t.Fatal("second child cycle lost focus")
			}
		})
	}
}

func TestDialogSettingsUpdateSourceAndPreview(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Dialog-01")
	tt := newGalleryTester(t, s.View, 1280, 900)
	mustClick(t, tt, "360")
	mustClick(t, tt, dialogCopy("zh-Hans", "Footerless"))
	if detail := s.dialogSections(0); detail.BuildCode != nil || detail.resolveCode() != compiledExample("Dialog-01") {
		t.Fatal("Dialog-01 drifted from compiled canonical example")
	}
	mustClick(t, tt, dialogCopy("zh-Hans", "Open"))
	panel, ok := tt.AccessByRole(ui.RoleDialog, dialogCopy("zh-Hans", "Heading0"))
	if !ok || panel.Bounds.W != 360 {
		t.Fatalf("width not applied: %+v", panel)
	}
	tt.Key(0, ui.KeyEscape)
	s.RestoreBrowserLocation("#components/Dialog-03")
	tt.Frame()
	mustClick(t, tt, "640")
	mustClick(t, tt, dialogCopy("zh-Hans", "Busy"))
	if detail := s.dialogSections(2); detail.BuildCode != nil || detail.resolveCode() != compiledExample("Dialog-03") {
		t.Fatal("Dialog-03 drifted from compiled canonical example")
	}
	mustClick(t, tt, dialogCopy("zh-Hans", "Open"))
	panel, _ = tt.AccessByRole(ui.RoleDialog, dialogCopy("zh-Hans", "Heading2"))
	submit, ok := tt.AccessByRole(ui.RoleButton, dialogCopy("zh-Hans", "Submitting"))
	if panel.Bounds.W != 640 || !ok || !submit.Busy || !submit.Disabled {
		t.Fatal("form preview ignored settings")
	}
}

func TestDialogNestedEscapeFocusRing(t *testing.T) {
	hasFocusRing := func(t *testing.T, tt *ui.Tester, label string) (focused, ring bool) {
		t.Helper()
		b, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok {
			t.Fatalf("missing button %q", label)
		}
		img := tt.Image()
		bg := img.RGBAAt(int(b.Bounds.X)-10, int(b.Bounds.Y)-10)
		p3 := img.RGBAAt(int(b.Bounds.X+b.Bounds.W/2), int(b.Bounds.Y)-3)
		p4 := img.RGBAAt(int(b.Bounds.X+b.Bounds.W/2), int(b.Bounds.Y)-4)
		return b.Focused, p3 != bg || p4 != bg
	}

	newNested := func(t *testing.T) (*State, *ui.Tester) {
		t.Helper()
		s := New()
		t.Cleanup(s.Close)
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Dialog-06")
		tt := newGalleryTester(t, s.View, 1280, 900)
		tt.SetLocale("en")
		tt.Frame()
		return s, tt
	}

	t.Run("keyboard_nested_escape_keeps_native_focus_ring", func(t *testing.T) {
		s, tt := newNested(t)
		openLabel := dialogCopy("en", "Open")
		childLabel := dialogCopy("en", "OpenChild")
		for range 40 {
			if tt.Focused(openLabel) {
				break
			}
			tt.Key(0, ui.KeyTab)
		}
		if !tt.Focused(openLabel) {
			t.Fatal("could not Tab to Open button")
		}
		tt.Key(0, ui.KeyEnter)
		tt.Key(0, ui.KeyEnter)
		tt.Key(0, ui.KeyEscape)
		if focused, ring := hasFocusRing(t, tt, childLabel); !focused || !ring {
			t.Fatalf("keyboard child Escape lost focus ring: focused=%v ring=%v", focused, ring)
		}
		tt.Key(0, ui.KeyEscape)
		if focused, ring := hasFocusRing(t, tt, openLabel); !focused || !ring {
			t.Fatalf("keyboard outer Escape lost focus ring: focused=%v ring=%v", focused, ring)
		}
		if d := &s.Dialogs.Forms[5]; d.Open.Peek() || d.Child.Peek() {
			t.Fatalf("dialogs stayed open after Escape: open=%v child=%v", d.Open.Peek(), d.Child.Peek())
		}
	})

	t.Run("pointer_opened_escape_shows_focus_ring_fallback_and_clears_cleanly", func(t *testing.T) {
		s, tt := newNested(t)
		openLabel := dialogCopy("en", "Open")
		childLabel := dialogCopy("en", "OpenChild")
		d := &s.Dialogs.Forms[5]

		// Pointer-opened single dialog dismissed by Escape.
		mustClick(t, tt, openLabel)
		tt.Key(0, ui.KeyEscape)
		if d.Open.Peek() {
			t.Fatal("Escape did not dismiss outer dialog")
		}
		if focused, ring := hasFocusRing(t, tt, openLabel); !focused || !ring {
			t.Fatalf("pointer-opened Escape did not paint focus ring on outer trigger: focused=%v ring=%v", focused, ring)
		}
		tt.Advance(time.Second)
		if galleryPending(tt) {
			t.Fatal("focus ring fallback kept scheduling work at rest")
		}
		if focused, ring := hasFocusRing(t, tt, openLabel); !focused || !ring {
			t.Fatalf("focus ring disappeared after animations settled: focused=%v ring=%v", focused, ring)
		}

		// Blur clears the fallback ring immediately.
		triggerBtn, ok := tt.AccessByRole(ui.RoleButton, openLabel)
		if !ok {
			t.Fatalf("missing trigger button %q", openLabel)
		}
		tt.ClickAt(ui.Point{X: max(float32(2), triggerBtn.Bounds.X-20), Y: max(float32(2), triggerBtn.Bounds.Y-20)})
		if focused, ring := hasFocusRing(t, tt, openLabel); focused || ring {
			t.Fatalf("blur did not clear focus ring fallback: focused=%v ring=%v", focused, ring)
		}

		// Pointer-opened nested dialogs dismissed by Escape -> Escape show focus ring at both levels.
		mustClick(t, tt, openLabel)
		mustClick(t, tt, childLabel)
		tt.Key(0, ui.KeyEscape)
		if !d.Open.Peek() || d.Child.Peek() {
			t.Fatalf("first Escape did not close only child dialog: open=%v child=%v", d.Open.Peek(), d.Child.Peek())
		}
		if focused, ring := hasFocusRing(t, tt, childLabel); !focused || !ring {
			t.Fatalf("pointer-opened child Escape did not paint focus ring on nested trigger: focused=%v ring=%v", focused, ring)
		}
		tt.Key(0, ui.KeyEscape)
		if d.Open.Peek() || d.Child.Peek() {
			t.Fatalf("second Escape did not close outer dialog: open=%v child=%v", d.Open.Peek(), d.Child.Peek())
		}
		if focused, ring := hasFocusRing(t, tt, openLabel); !focused || !ring {
			t.Fatalf("pointer-opened outer Escape did not paint focus ring on outer trigger: focused=%v ring=%v", focused, ring)
		}
		// Pressing Enter reopens immediately from the returned trigger.
		tt.Key(0, ui.KeyEnter)
		if !d.Open.Peek() {
			t.Fatal("Enter after Escape focus return did not reopen parent dialog")
		}
		tt.Key(0, ui.KeyEscape)
	})

	for _, keyboard := range []bool{false, true} {
		name := "invalid_submit_then_backdrop"
		if keyboard {
			name = "panel_click_then_escape"
		}
		t.Run(name, func(t *testing.T) {
			s, tt := newNested(t)
			s.RestoreBrowserLocation("#components/Dialog-03")
			tt.Frame()
			open := dialogCopy("en", "Open")
			mustClick(t, tt, open)
			if keyboard {
				panel, ok := tt.AccessByRole(ui.RoleDialog, dialogCopy("en", "Heading2"))
				if !ok {
					t.Fatal("missing form dialog")
				}
				tt.ClickAt(ui.Point{X: panel.Bounds.X + 10, Y: panel.Bounds.Y + 18})
				if tt.Focused(dialogCopy("en", "Field")) || !s.Dialogs.Forms[2].Open.Peek() {
					t.Fatal("panel click did not clear focus inside the open dialog")
				}
				tt.Key(0, ui.KeyEscape)
			} else {
				tt.Key(0, ui.KeyEnter)
				if !tt.HasText(dialogCopy("en", "Required")) {
					t.Fatal("empty submission did not show the validation message")
				}
				panel, ok := tt.AccessByRole(ui.RoleDialog, dialogCopy("en", "Heading2"))
				if !ok {
					t.Fatal("missing form dialog")
				}
				tt.ClickAt(ui.Point{X: max(float32(2), panel.Bounds.X-24), Y: max(float32(2), panel.Bounds.Y-24)})
			}
			if focused, ring := hasFocusRing(t, tt, open); !focused || ring != keyboard {
				t.Fatalf("keyboard dismissal=%v focused=%v ring=%v", keyboard, focused, ring)
			}
		})
	}

	t.Run("pointer_only_open_and_close_never_shows_focus_ring", func(t *testing.T) {
		_, tt := newNested(t)
		openLabel := dialogCopy("en", "Open")
		cancelLabel := dialogCopy("en", "Cancel")

		mustClick(t, tt, openLabel)
		mustClick(t, tt, cancelLabel)
		if focused, ring := hasFocusRing(t, tt, openLabel); !focused || ring {
			t.Fatalf("pointer Cancel unexpectedly showed focus ring: focused=%v ring=%v", focused, ring)
		}

		mustClick(t, tt, openLabel)
		dlg, ok := tt.AccessByRole(ui.RoleDialog, "")
		if !ok {
			t.Fatal("missing open dialog")
		}
		tt.ClickAt(ui.Point{X: max(float32(2), dlg.Bounds.X-24), Y: max(float32(2), dlg.Bounds.Y-24)})
		if focused, ring := hasFocusRing(t, tt, openLabel); !focused || ring {
			t.Fatalf("pointer backdrop dismissal unexpectedly showed focus ring: focused=%v ring=%v", focused, ring)
		}
	})
}

func TestDialogScrollableClausesAndConcreteConfirmation(t *testing.T) {
	for _, lang := range []string{"en", "zh-Hans"} {
		t.Run("scrollable/"+lang, func(t *testing.T) {
			d := &dialogDemo{}
			tt := newGalleryTester(t, func() {
				ui.Current().SetTheme(theme.Theme(false))
				renderDialog(3, d, false)
			}, 960, 680)
			tt.SetLocale(lang)
			mustClick(t, tt, dialogCopy(lang, "Open"))

			panel, ok := tt.AccessByRole(ui.RoleDialog, dialogCopy(lang, "Heading3"))
			if !ok {
				t.Fatal("missing scrollable dialog")
			}
			firstHeading := fmt.Sprintf("01 · %s", galleryText(lang, dialogScrollClauses[0].titleKey))
			secondHeading := fmt.Sprintf("02 · %s", galleryText(lang, dialogScrollClauses[1].titleKey))
			thirdHeading := fmt.Sprintf("03 · %s", galleryText(lang, dialogScrollClauses[2].titleKey))
			h1, ok1 := tt.Find(firstHeading)
			h2, ok2 := tt.Find(secondHeading)
			h3, ok3 := tt.Find(thirdHeading)
			if !ok1 || !ok2 || !ok3 {
				t.Fatalf("missing distinct clause headings: ok=%v,%v,%v", ok1, ok2, ok3)
			}
			if tt.HasText(fmt.Sprintf("01 · %s", dialogCopy(lang, "Section"))) {
				t.Fatal("scrollable dialog still renders repeated placeholder section heading")
			}
			span12 := h2.Y - h1.Y
			span23 := h3.Y - h2.Y
			if span23 <= span12+24 {
				t.Fatalf("expected varied clause heights between short and multi-paragraph clauses: span12=%g span23=%g", span12, span23)
			}

			continueBefore, ok := tt.AccessByRole(ui.RoleButton, dialogCopy(lang, "Continue"))
			if !ok {
				t.Fatal("missing footer continue button")
			}
			tt.Wheel(ui.Point{X: panel.Bounds.X + panel.Bounds.W/2, Y: panel.Bounds.Y + panel.Bounds.H/2}, 0, 260, false, 0)
			tt.Frame()
			if d.Scroll.Y() <= 0 {
				t.Fatalf("expected scrollable dialog body to scroll, got Y=%g", d.Scroll.Y())
			}
			continueAfter, ok := tt.AccessByRole(ui.RoleButton, dialogCopy(lang, "Continue"))
			if !ok || continueAfter.Bounds != continueBefore.Bounds {
				t.Fatalf("footer shifted during body scroll: before=%+v after=%+v", continueBefore.Bounds, continueAfter.Bounds)
			}
		})

		t.Run("confirmation/"+lang, func(t *testing.T) {
			d := &dialogDemo{}
			tt := newGalleryTester(t, func() {
				ui.Current().SetTheme(theme.Theme(true))
				renderDialog(4, d, false)
			}, 960, 680)
			tt.SetLocale(lang)
			mustClick(t, tt, dialogCopy(lang, "Open"))

			wantTitle := dialogCopy(lang, "Heading4")
			wantConfirm := dialogCopy(lang, "Confirm")
			alert, ok := tt.AccessByRole(ui.RoleAlertDialog, wantTitle)
			if !ok {
				t.Fatalf("missing concrete confirmation alert dialog %q", wantTitle)
			}
			if !tt.HasExactText(dialogDiscardTargetPath) || !tt.HasExactText("+18") || !tt.HasExactText("−6") {
				t.Fatalf("confirmation dialog missing concrete target path %q", dialogDiscardTargetPath)
			}
			if !tt.Focused(dialogCopy(lang, "KeepEditing")) {
				t.Fatal("confirmation dialog should keep initial focus on Cancel")
			}
			// Backdrop press must leave AlertDialog open.
			tt.ClickAt(ui.Point{X: max(float32(2), alert.Bounds.X-24), Y: max(float32(2), alert.Bounds.Y-24)})
			if !d.Open.Peek() || d.Confirmed.Peek() {
				t.Fatalf("backdrop press unexpectedly closed or confirmed alert dialog: open=%v confirmed=%v", d.Open.Peek(), d.Confirmed.Peek())
			}
			mustClick(t, tt, wantConfirm)
			if d.Open.Peek() || !d.Confirmed.Peek() || !tt.HasExactText(dialogCopy(lang, "DiscardReceipt")) {
				t.Fatalf("explicit discard action failed: open=%v confirmed=%v", d.Open.Peek(), d.Confirmed.Peek())
			}
		})
	}
}

func TestDialog05ReopenAndEscapeClearsPreviousDiscardReceipt(t *testing.T) {
	for _, lang := range []string{"en", "zh-Hans"} {
		t.Run(lang, func(t *testing.T) {
			d := &dialogDemo{}
			tt := newGalleryTester(t, func() {
				ui.Current().SetTheme(theme.Theme(true))
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
					renderDialog(4, d, false)
				})
			}, 960, 680)
			tt.SetLocale(lang)

			openBefore, ok := tt.AccessByRole(ui.RoleButton, dialogCopy(lang, "Open"))
			if !ok {
				t.Fatal("missing Open button")
			}

			mustClick(t, tt, dialogCopy(lang, "Open"))
			if !tt.Focused(dialogCopy(lang, "KeepEditing")) {
				t.Fatal("initial focus did not land on safe KeepEditing button")
			}
			mustClick(t, tt, dialogCopy(lang, "Confirm"))
			if !d.Confirmed.Peek() || !tt.HasExactText(dialogCopy(lang, "DiscardReceipt")) {
				t.Fatal("first confirmation did not show discard receipt")
			}

			openAfterConfirm, ok := tt.AccessByRole(ui.RoleButton, dialogCopy(lang, "Open"))
			if !ok || openAfterConfirm.Bounds.Y != openBefore.Bounds.Y {
				t.Fatalf("Open button shifted vertically when receipt appeared: %.1f -> %.1f", openBefore.Bounds.Y, openAfterConfirm.Bounds.Y)
			}

			// Reopening and pressing Escape cancels the new cycle and must not keep the prior Discard receipt.
			mustClick(t, tt, dialogCopy(lang, "Open"))
			tt.Key(0, ui.KeyEscape)
			if d.Open.Peek() || d.Confirmed.Peek() || tt.HasExactText(dialogCopy(lang, "DiscardReceipt")) {
				t.Fatalf("reopen + Escape left stale discard receipt: open=%v confirmed=%v", d.Open.Peek(), d.Confirmed.Peek())
			}
		})
	}
}

func TestDialog03EmptySubmitCancelReopenKeepsValidation(t *testing.T) {
	for _, lang := range []string{"en", "zh-Hans"} {
		t.Run(lang, func(t *testing.T) {
			d := &dialogDemo{}
			tt := newGalleryTester(t, func() {
				ui.Current().SetTheme(theme.Theme(false))
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20)).Children(func() {
					renderDialog(2, d, false)
				})
			}, 960, 680)
			tt.SetLocale(lang)

			if _, ok := tt.AccessByRole(ui.RoleStatus, ""); ok {
				t.Fatal("Dialog-03 should not mount receipt status node before confirmation")
			}

			mustClick(t, tt, dialogCopy(lang, "Open"))
			tt.Key(0, ui.KeyEnter)
			if !d.Open.Peek() || !d.Attempted.Peek() || !tt.HasText(dialogCopy(lang, "Required")) {
				t.Fatalf("empty submit did not show validation error: open=%v attempted=%v", d.Open.Peek(), d.Attempted.Peek())
			}

			mustClick(t, tt, dialogCopy(lang, "Cancel"))
			if d.Open.Peek() || d.Confirmed.Peek() {
				t.Fatalf("cancel did not close Dialog-03 cleanly: open=%v confirmed=%v", d.Open.Peek(), d.Confirmed.Peek())
			}

			mustClick(t, tt, dialogCopy(lang, "Open"))
			if !d.Open.Peek() || !d.Attempted.Peek() || !tt.HasText(dialogCopy(lang, "Required")) {
				t.Fatalf("reopening Dialog-03 after empty submit and cancel lost validation error: open=%v attempted=%v", d.Open.Peek(), d.Attempted.Peek())
			}
			mustClick(t, tt, dialogCopy(lang, "Submit"))
			tt.Type("Name")
			if d.Value.Peek() != "Name" {
				t.Fatal("retry after empty submission did not reach field")
			}

		})
	}
}

func TestDialog03DraftAndReceipt(t *testing.T) {
	d := &dialogDemo{}
	tt := newGalleryTester(t, func() {
		ui.Current().SetTheme(theme.Theme(true))
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			renderDialog(2, d, false)
		})
	}, 960, 680)
	tt.SetLocale("zh-Hans")
	open := dialogCopy("zh-Hans", "Open")
	cancel := dialogCopy("zh-Hans", "Cancel")
	before, ok := tt.AccessByRole(ui.RoleButton, open)
	if !ok {
		t.Fatal("missing form trigger")
	}
	check := func(lang, submitted, draft string) {
		t.Helper()
		trigger, ok := tt.AccessByRole(ui.RoleButton, dialogCopy(lang, "Open"))
		if !ok || trigger.Bounds.Y != before.Bounds.Y {
			t.Errorf("trigger moved from %v to %v", before.Bounds, trigger.Bounds)
		}
		if submitted != "" {
			want := galleryText(lang, "dialogFormReceipt", map[string]any{"value": submitted})
			if _, ok := tt.AccessByRole(ui.RoleStatus, want); !ok {
				t.Errorf("missing receipt %q", want)
			}
		} else if d.Confirmed.Peek() {
			t.Error("dismissal submitted the draft")
		}
		hint := dialogCopy(lang, "FormHint")
		if draft != submitted {
			hint = galleryText(lang, "dialogFormDraft", map[string]any{"value": draft})
			if draft == "" {
				hint = dialogCopy(lang, "FormEmpty")
			}
		}
		if !tt.HasExactText(hint) || d.Value.Peek() != draft {
			t.Errorf("want hint %q and draft %q, got draft %q", hint, draft, d.Value.Peek())
		}
	}

	mustClick(t, tt, open)
	tt.Type("两人")
	tt.Key(0, ui.KeyEscape)
	check("zh-Hans", "", "两人")
	mustClick(t, tt, open)
	tt.Key(0, ui.KeyEnter)
	check("zh-Hans", "两人", "两人")
	mustClick(t, tt, open)
	d.Value.Set("三人")
	tt.Frame()
	mustClick(t, tt, cancel)
	check("zh-Hans", "两人", "三人")
	tt.SetLocale("en")
	check("en", "两人", "三人")
	tt.SetLocale("zh-Hans")
	mustClick(t, tt, open)
	d.Value.Set("两人")
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	check("zh-Hans", "两人", "两人")
	mustClick(t, tt, open)
	d.Value.Set("")
	tt.Frame()
	if tt.HasExactText(dialogCopy("zh-Hans", "Required")) {
		t.Error("successful submission left the next edit in an attempted state")
	}
	tt.Key(0, ui.KeyEnter)
	mustClick(t, tt, cancel)
	check("zh-Hans", "两人", "")
	mustClick(t, tt, open)
	d.Value.Set(" 三人 ")
	tt.Frame()
	mustClick(t, tt, dialogCopy("zh-Hans", "Submit"))
	check("zh-Hans", " 三人 ", " 三人 ")
}

func TestDialog03ValidationGeometry(t *testing.T) {
	for _, lang := range []string{"en", "zh-Hans"} {
		t.Run(lang, func(t *testing.T) {
			d := &dialogDemo{}
			d.init()
			d.Width.Set("360")
			tt := newGalleryTester(t, func() { renderDialog(2, d, false) }, 960, 680)
			tt.SetLocale(lang)
			tt.SetZoom(1.25)
			mustClick(t, tt, dialogCopy(lang, "Open"))
			field := dialogCopy(lang, "Field")
			submit := dialogCopy(lang, "Submit")
			before, ok := tt.AccessByRole(ui.RoleTextField, field)
			action, found := tt.AccessByRole(ui.RoleButton, submit)
			if !ok || !found || before.Description != dialogCopy(lang, "FieldHelp") {
				t.Fatal("missing field, help or submit action")
			}
			tt.Type("   ")
			tt.Key(0, ui.KeyEnter)
			after, ok := tt.AccessByRole(ui.RoleTextField, field)
			retry, found := tt.AccessByRole(ui.RoleButton, submit)
			if !ok || !found || !after.Invalid || after.Description != dialogCopy(lang, "Required") {
				t.Fatalf("blank submission did not replace help with the error: %q", after.Description)
			}
			if after.Bounds != before.Bounds || retry.Bounds != action.Bounds {
				t.Fatalf("validation moved field %v -> %v or action %v -> %v", before.Bounds, after.Bounds, action.Bounds, retry.Bounds)
			}
			tt.Type("OK")
			d.Busy.Set(true)
			tt.Frame()
			busy, ok := tt.AccessByRole(ui.RoleButton, dialogCopy(lang, "Submitting"))
			if !ok || !busy.Busy || !busy.Disabled || busy.Bounds != action.Bounds {
				t.Fatalf("busy action should stay disabled in place: %v -> %v", action.Bounds, busy.Bounds)
			}
			tt.Key(0, ui.KeyEnter)
			if d.Confirmed.Peek() || !d.Open.Peek() {
				t.Fatal("busy form submitted")
			}
			d.Busy.Set(false)
			tt.Frame()
			if !tt.Focused(field) {
				t.Fatal("leaving busy state did not restore field focus")
			}
		})
	}
}

func TestDialog03LongReceiptAndCompactPreview(t *testing.T) {
	var family dialogFamily
	form, compact := &family.Forms[2], &family.Previews[2]
	showCompact := ui.NewSignal(false)
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(320), style.Height(300), style.Justify(style.Center), style.Align(style.Center)).Children(func() {
			ui.DynamicOn(showCompact.Get, func(small bool) {
				if small {
					renderDialog(2, compact, true)
				} else {
					renderDialog(2, form, false)
				}
			})
		})
	}, 960, 680)
	tt.SetLocale("en")
	open := dialogCopy("en", "Open")
	before, ok := tt.AccessByRole(ui.RoleButton, open)
	if !ok {
		t.Fatal("missing form trigger")
	}
	mustClick(t, tt, open)
	value := strings.Repeat("例abc", 100)
	tt.Type(value)
	tt.Key(0, ui.KeyEnter)
	mustClick(t, tt, open)
	tt.Type("!")
	tt.Key(0, ui.KeyEscape)
	check := func() {
		t.Helper()
		for key, content := range map[string]string{"dialogFormReceipt": value, "dialogFormDraft": value + "!"} {
			msg, ok := tt.AccessNamed(galleryText("en", key, map[string]any{"value": content}))
			b := msg.UnclippedBounds
			if !ok || b.X < 0 || b.X+b.W > 320 || b.H <= 0 || b.H > 30 {
				t.Errorf("%s missing or out of bounds: %v", key, b)
			}
		}
		trigger, ok := tt.AccessByRole(ui.RoleButton, open)
		if !ok || trigger.Bounds != before.Bounds {
			t.Errorf("long values moved trigger from %v to %v", before.Bounds, trigger.Bounds)
		}
	}
	check()
	showCompact.Set(true)
	tt.Frame()
	mustClick(t, tt, open)
	tt.Type("other")
	tt.Key(0, ui.KeyEnter)
	if _, ok := tt.AccessByRole(ui.RoleStatus, ""); ok || compact.Value.Peek() != "other" {
		t.Fatal("compact preview shared the form value or displayed a receipt")
	}
	showCompact.Set(false)
	tt.Frame()
	check()
}
