package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDividerHistoryTargets(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Divider-04")
			tt := newGalleryTester(t, s.View, 1440, 900, reducedMotionTesterOptions)
			tt.SetLocale(locale)
			label := func(key string) string { return dividerCopy(locale, key) }
			show, hide, earlier := label("ShowEarlier"), label("HideEarlier"), label("Earlier")
			checkAlignments := func(layout string) {
				t.Helper()
				for _, align := range []string{"Start", "Center", "End"} {
					mustClick(t, tt, label(align))
					setting := validationTarget(t, tt, ui.RoleRadio, label(align))
					trigger := validationTarget(t, tt, ui.RoleButton, show).Bounds
					latest := validationTarget(t, tt, ui.RoleText, label("Latest"))
					unread := validationTarget(t, tt, ui.RoleText, label("Unread"))
					check := func(name string, open bool) {
						t.Helper()
						button := validationTarget(t, tt, ui.RoleButton, name)
						if button.Bounds != trigger || !button.Focused || button.Expanded != open {
							t.Fatalf("%s/%s: %q moved from %v to %v, focused=%t expanded=%t", layout, align, name, trigger, button.Bounds, button.Focused, button.Expanded)
						}
						row, visible := tt.AccessNamed(earlier)
						if visible != open || tt.HasExactText(earlier) != open || (open && row.Bounds.Y+row.Bounds.H > trigger.Y) || trigger.Y+trigger.H > latest.Bounds.Y {
							t.Fatalf("incorrect history visibility or order: open=%t earlier=%v trigger=%v latest=%v", open, row.Bounds, trigger, latest.Bounds)
						}
						checkValidationTargets(t, tt, latest, unread, setting)
					}
					for _, x := range []float32{trigger.X + 2, trigger.X + trigger.W - 2} {
						point := ui.Point{X: x, Y: trigger.Center().Y}
						tt.ClickAt(point)
						check(hide, true)
						tt.ClickAt(point)
						check(show, false)
					}
					tt.Key(0, ui.KeyEnter)
					check(hide, true)
					tt.Key(0, ui.KeySpace)
					check(show, false)
				}
			}
			checkAlignments("initial")
			before := validationTarget(t, tt, ui.RoleButton, show).Bounds
			s.setTypographyOptions(func(o *theme.TypographyOptions) { o.BaseSize = theme.BaseSizeMax })
			tt.Frame()
			if after := validationTarget(t, tt, ui.RoleButton, show).Bounds; after.Y <= before.Y {
				t.Fatalf("larger type did not increase the collapsed history height: %v -> %v", before, after)
			}
			checkAlignments("larger type")
			tt.Resize(900, 900)
			tt.Frame()
			checkAlignments("narrower window")
		})
	}
}

func TestDividerHistoryModuleTargets(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Divider-04")
	tt := newGalleryTester(t, s.View, 1440, 900, reducedMotionTesterOptions)
	tt.SetLocale("en")
	mustClick(t, tt, "View all 6")
	mustClick(t, tt, "Jump to 04 · Divider with Controls")
	tt.Frame()
	trigger := validationTarget(t, tt, ui.RoleButton, "Show earlier activity")
	next := validationTarget(t, tt, ui.RoleText, "Divider-05")
	unread := validationTarget(t, tt, ui.RoleText, dividerCopy("en", "Unread"))
	earlier := dividerCopy("en", "Earlier")
	point := ui.Point{X: trigger.Bounds.X + trigger.Bounds.W - 2, Y: trigger.Bounds.Center().Y}
	tt.ClickAt(point)
	opened := validationTarget(t, tt, ui.RoleButton, "Hide earlier activity")
	validationTarget(t, tt, ui.RoleText, earlier)
	if opened.Bounds != trigger.Bounds || !opened.Expanded || !opened.Focused || s.Dividers.Forms[3].Expanded.Peek() {
		t.Errorf("module disclosure at %v opened at %v, expanded=%t focused=%t detail=%t", trigger.Bounds, opened.Bounds, opened.Expanded, opened.Focused, s.Dividers.Forms[3].Expanded.Peek())
	}
	checkValidationTargets(t, tt, unread, next)
	tt.ClickAt(point)
	if _, found := tt.AccessNamed(earlier); found || tt.HasExactText(earlier) || !tt.Focused(trigger.Name) {
		t.Fatal("second click at the original edge did not hide the module history and keep focus")
	}
	checkValidationTargets(t, tt, trigger, unread, next)
}

func TestDividerHistoryWrap(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	width := ui.NewSignal(float32(640))
	stage := s.dividerSections(3).Stages[0]
	tt := newGalleryTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: theme.BaseSizeMax}}))
		ui.Column().Style(style.Width(width)).Children(func() { stage.Preview(width.Peek()) })
	}, 960, 720, reducedMotionTesterOptions)
	tt.SetLocale("en")
	initial := validationTarget(t, tt, ui.RoleButton, "Show earlier activity").Bounds
	for _, w := range []float32{640, 260, 640} {
		width.Set(w)
		tt.Frame()
		trigger := validationTarget(t, tt, ui.RoleButton, "Show earlier activity")
		if (w == 260 && trigger.Bounds.Y <= initial.Y) || (w == 640 && trigger.Bounds != initial) {
			t.Fatalf("width %g: collapsed trigger %v, initial %v", w, trigger.Bounds, initial)
		}
		tt.ClickAt(trigger.Bounds.Center())
		earlier := validationTarget(t, tt, ui.RoleText, dividerCopy("en", "Earlier"))
		expanded := validationTarget(t, tt, ui.RoleButton, "Hide earlier activity")
		wrapped := earlier.Bounds.H > theme.BaseSizeMax*theme.LineHeightBody*1.5
		if wrapped != (w == 260) || expanded.Bounds != trigger.Bounds || earlier.Bounds.Y+earlier.Bounds.H > expanded.Bounds.Y {
			t.Fatalf("width %g: earlier %v, trigger %v -> %v", w, earlier.Bounds, trigger.Bounds, expanded.Bounds)
		}
		tt.ClickAt(trigger.Bounds.Center())
		checkValidationTargets(t, tt, trigger)
	}
}

func TestButtonFeedbackTargets(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Button-01")
			tt := newGalleryTester(t, s.View, 1440, 1300, reducedMotionTesterOptions)
			tt.SetLocale(locale)
			if locale == "zh-Hans" {
				s.setTypographyOptions(func(o *theme.TypographyOptions) { o.BaseSize = theme.BaseSizeMax })
				tt.Frame()
			}
			if status, ok := tt.AccessByRole(ui.RoleStatus, ""); ok {
				t.Fatalf("unexpected initial status: %q", status.Name)
			}
			save := galleryText(locale, "renderButtonFaces01")
			sizes := validationTarget(t, tt, ui.RoleHeading, galleryText(locale, "buttonSections03"))
			compact := validationTarget(t, tt, ui.RoleButton, galleryText(locale, "renderButtonSizes01"))
			disabled := validationTarget(t, tt, ui.RoleButton, galleryText(locale, "buttonSections07"))
			mustClick(t, tt, save)
			checkValidationTargets(t, tt, sizes, compact)
			tt.ClickAt(compact.Bounds.Center())
			if !tt.Focused(compact.Name) || !validationTarget(t, tt, disabled.Role, disabled.Name).Disabled {
				t.Fatal("expected Compact to receive focus and Save unavailable to remain disabled")
			}
			checkValidationTargets(t, tt, sizes, compact, disabled)
			checkReceipts := func(lang string) {
				t.Helper()
				receipt := func(message, action string) string {
					return galleryText(lang, message, map[string]any{"action": galleryText(lang, action)})
				}
				validationTarget(t, tt, ui.RoleStatus, receipt("renderButtonFaces05", "renderButtonFaces01"))
				validationTarget(t, tt, ui.RoleStatus, receipt("renderButtonSizes04", "renderButtonSizes01"))
			}
			checkReceipts(locale)
			other := "zh-Hans"
			if locale == other {
				other = "en"
			}
			tt.SetLocale(other)
			checkReceipts(other)
		})
	}
}

func TestButtonFeedbackWrap(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	stages := s.buttonDetail("button").Stages
	var sizes, disabled ui.Element
	tt := newGalleryTester(t, func() {
		ui.Column().Children(func() {
			stages[1].Preview(640)
			sizes = ui.Column().Style(style.Width(112)).Children(stages[1].Feedback)
			disabled = ui.Column().Children(stages[2].Feedback)
		})
	}, 960, 720, reducedMotionTesterOptions)
	tt.SetLocale("en")
	line := sizes.Bounds().H
	if line <= 0 || disabled.Bounds().H != 0 {
		t.Fatalf("empty feedback heights: sizes %g, disabled %g", line, disabled.Bounds().H)
	}
	mustClick(t, tt, "Comfortable")
	receipt := validationTarget(t, tt, ui.RoleStatus, "Pressed “Comfortable”.")
	if receipt.Bounds.H <= line || receipt.Bounds.H > sizes.Bounds().H || receipt.Bounds.W > sizes.Bounds().W {
		t.Fatalf("wrapped receipt %v does not fit feedback area %v", receipt.Bounds, sizes.Bounds())
	}
}

func TestButtonIconAndTextFeedbackTargets(t *testing.T) {
	t.Run("Button-02", func(t *testing.T) {
		for _, locale := range []string{"en", "zh-Hans"} {
			t.Run(locale, func(t *testing.T) {
				s := New()
				t.Cleanup(s.Close)
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/Button-02")
				tt := newGalleryTester(t, s.View, 1440, 1200, reducedMotionTesterOptions)
				tt.SetLocale(locale)
				if locale == "zh-Hans" {
					s.setTypographyOptions(func(o *theme.TypographyOptions) { o.BaseSize = theme.BaseSizeMax })
					tt.Frame()
				}
				if status, ok := tt.AccessByRole(ui.RoleStatus, ""); ok {
					t.Fatalf("unexpected initial status: %q", status.Name)
				}
				addBtn := validationTarget(t, tt, ui.RoleButton, galleryText(locale, "buttonSections10"))
				trailingHeading := validationTarget(t, tt, ui.RoleHeading, galleryText(locale, "buttonSections12"))
				continueBtn := validationTarget(t, tt, ui.RoleButton, galleryText(locale, "buttonSections14"))
				guideExpand := validationTarget(t, tt, ui.RoleButton, galleryText(locale, "codeAction", map[string]any{
					"action":  galleryText(locale, "documentAgentGuideExpand"),
					"example": "Button-02 · " + galleryText(locale, "documentAgentGuideTitle"),
				}))

				// Click near the right edge of the hit area, not only the center.
				tt.ClickAt(ui.Point{X: addBtn.Bounds.X + addBtn.Bounds.W - 4, Y: addBtn.Bounds.Center().Y})
				checkValidationTargets(t, tt, addBtn, trailingHeading, continueBtn, guideExpand)
				validationTarget(t, tt, ui.RoleStatus, galleryText(locale, "buttonSections11"))

				tt.ClickAt(ui.Point{X: continueBtn.Bounds.X + 4, Y: continueBtn.Bounds.Center().Y})
				checkValidationTargets(t, tt, addBtn, trailingHeading, continueBtn, guideExpand)
				validationTarget(t, tt, ui.RoleStatus, galleryText(locale, "buttonSections15"))

				other := "zh-Hans"
				if locale == other {
					other = "en"
				}
				tt.SetLocale(other)
				validationTarget(t, tt, ui.RoleStatus, galleryText(other, "buttonSections11"))
				validationTarget(t, tt, ui.RoleStatus, galleryText(other, "buttonSections15"))
			})
		}
	})

	t.Run("Button-03", func(t *testing.T) {
		for _, locale := range []string{"en", "zh-Hans"} {
			t.Run(locale, func(t *testing.T) {
				s := New()
				t.Cleanup(s.Close)
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/Button-03")
				tt := newGalleryTester(t, s.View, 1440, 900, reducedMotionTesterOptions)
				tt.SetLocale(locale)
				removeBtn := validationTarget(t, tt, ui.RoleButton, galleryText(locale, "buttonSections22"))
				guideExpand := validationTarget(t, tt, ui.RoleButton, galleryText(locale, "codeAction", map[string]any{
					"action":  galleryText(locale, "documentAgentGuideExpand"),
					"example": "Button-03 · " + galleryText(locale, "documentAgentGuideTitle"),
				}))
				initialMaxY := s.documentState().Scroll.MaxY()
				tt.ClickAt(ui.Point{X: removeBtn.Bounds.X + removeBtn.Bounds.W - 4, Y: removeBtn.Bounds.Center().Y})
				checkValidationTargets(t, tt, removeBtn, guideExpand)
				if got := s.documentState().Scroll.MaxY(); got != initialMaxY {
					t.Fatalf("first feedback changed scroll height: %g -> %g", initialMaxY, got)
				}
				want := galleryText(locale, "buttonSections24", map[string]any{"action": galleryText(locale, "buttonSections22")})
				validationTarget(t, tt, ui.RoleStatus, want)
			})
		}
	})

	t.Run("ConsistentReceiptWording", func(t *testing.T) {
		for _, locale := range []string{"en", "zh-Hans"} {
			sample := galleryText(locale, "buttonSections10")
			faces := galleryText(locale, "renderButtonFaces05", map[string]any{"action": sample})
			sizes := galleryText(locale, "renderButtonSizes04", map[string]any{"action": sample})
			iconText := galleryText(locale, "buttonSections11")
			iconOnly := galleryText(locale, "buttonSections24", map[string]any{"action": sample})
			if faces != iconText || sizes != iconText || iconOnly != iconText {
				t.Fatalf("%s button receipts diverged: faces=%q sizes=%q iconText=%q iconOnly=%q", locale, faces, sizes, iconText, iconOnly)
			}
		}
	})
}

func TestNotificationFeedbackTargets(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Notification-03")
			tt := newGalleryTester(t, s.View, 1440, 900, reducedMotionTesterOptions)
			tt.SetLocale(locale)
			guide := func(action string) string {
				return galleryText(locale, "codeAction", map[string]any{
					"action":  galleryText(locale, "documentAgentGuide"+action),
					"example": "Notification-03 · " + galleryText(locale, "documentAgentGuideTitle"),
				})
			}
			expand := validationTarget(t, tt, ui.RoleButton, guide("Expand"))
			show, action, receipt := noticeCopy(locale, "OpenAction"), noticeCopy(locale, "ViewFile"), noticeCopy(locale, "ActionFeedback")
			mustClick(t, tt, show)
			tt.Advance(10 * time.Second)
			if tt.HasExactText(receipt) || !tt.Focused(show) || galleryPending(tt) {
				t.Fatal("expected an idle persistent notice without feedback or focus change")
			}
			mustClick(t, tt, action)
			validationTarget(t, tt, ui.RoleText, receipt)
			checkValidationTargets(t, tt, expand)
			tt.ClickAt(expand.Bounds.Center())
			collapse := validationTarget(t, tt, ui.RoleButton, guide("Collapse"))
			if !collapse.Expanded || !collapse.Focused || tt.HasExactText(action) {
				t.Fatal("expected the guide to open at its original target after the notice closed")
			}
		})
	}
}

func TestCodeEditorStageSettings(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	for index, code := range codeEditorCodes {
		stage := s.codeEditorDetail(index).Stages[0]
		want := code != "CodeEditor-10" && code != "CodeEditor-11"
		if (stage.Settings != nil) != want {
			t.Errorf("%s has settings = %t, want %t", code, stage.Settings != nil, want)
		}
	}
}

func TestCodeEditorMountedSettings(t *testing.T) {
	for _, code := range []string{"CodeEditor-09", "CodeEditor-10", "CodeEditor-11", "CodeEditor-12"} {
		t.Run(code, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + code)
			tt := newGalleryTester(t, s.View, 1440, 1200, reducedMotionTesterOptions)
			tt.SetLocale("en")
			validationTarget(t, tt, ui.RoleText, code)
			validationTarget(t, tt, ui.RoleText, galleryText("en", "documentAgentGuideTitle"))
			title := galleryText("en", "documentExample01")
			wrap, readOnly := codeBlockCopy("en", "Wrap"), editorCopy("en", "ReadOnly")
			if code == "CodeEditor-10" || code == "CodeEditor-11" {
				if _, found := tt.AccessByRole(ui.RoleText, title); found || tt.HasExactText(title) {
					t.Fatal("unexpected empty settings section")
				}
				return
			}
			validationTarget(t, tt, ui.RoleText, title)
			if code == "CodeEditor-09" {
				validationTarget(t, tt, ui.RoleCheckBox, wrap)
				validationTarget(t, tt, ui.RoleCheckBox, readOnly)
				validationTarget(t, tt, ui.RolePopUpButton, codeBlockCopy("en", "Theme"))
				return
			}
			validationTarget(t, tt, ui.RolePopUpButton, editorCopy("en", "Outcome"))
			for _, label := range []string{wrap, readOnly} {
				if _, found := tt.AccessByRole(ui.RoleCheckBox, label); found {
					t.Errorf("unexpected %q in save settings", label)
				}
			}
		})
	}
}
