package gallery

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/annotation"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestAnnotationFormsOwnersAndVersionChange(t *testing.T) {
	s := New()
	defer s.Close()
	for i, id := range annotationIDs {
		entry, ok := lookupCatalogKeyForTest(id)
		if !ok || entry.Code != fmt.Sprintf("Annotation-%02d", i+1) || entry.NavigationModule != "文本批注" {
			t.Fatalf("missing identity %s", id)
		}
		form := s.Annotations.owner(i, false, false, "en")
		preview := s.Annotations.owner(i, true, false, "en")
		module := s.Annotations.owner(i, false, true, "en")
		if form == preview || form == module || preview == module {
			t.Fatal("annotation owners shared")
		}
		form.Notes.SetMessage("Current opinion")
		if module.Notes.Message() != "" || preview.Notes.Message() != "" {
			t.Fatal("feedback escaped its owner")
		}
		for _, dark := range []bool{false, true} {
			tt := newGalleryTester(t, func() { c := ui.Current(); c.SetTheme(theme.Theme(dark)); renderAnnotation(module, false) }, 820, 1000)
			tt.SetLocale("en")
			if i == 5 && tt.HasExactText(galleryText("en", "annotationNextVersion")) {
				t.Fatal("embedded reader exposed a version switch without reset controls")
			}
			count := 0
			if i >= 2 {
				count = 2
			}
			if len(module.Notes.Notes()) != count {
				t.Fatal("fixture lost its notes")
			}
			name := id + "-light"
			if dark {
				name = id + "-dark"
			}
			shot(t, tt, name)
			tt.Close()
		}
		if i == 5 {
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + codeForKeyForTest(id))
			tt := newGalleryTester(t, s.View, 1440, 1600)
			tt.SetLocale("en")
			mustClick(t, tt, "Submit feedback")
			receipt := galleryText("en", "annotationCollected", map[string]any{"count": 2})
			if form.SubmittedCount.Get() != 2 || !tt.HasExactText(receipt) {
				t.Fatalf("version form did not show %q", receipt)
			}
			if err := tt.Click("Show a new document version"); err != nil {
				t.Fatal(err)
			}
			if action, ok := tt.AccessNamed("Submit feedback"); !ok || !action.Disabled {
				t.Fatal("version form left stale feedback submission enabled")
			}
			if _, err := form.Notes.Feedback(form.Document.Get()); err != annotation.ErrDocumentChanged || len(form.Notes.Notes()) != 2 {
				t.Fatal("new document adopted old notes")
			}
			if err := tt.Click("Reset this example"); err != nil {
				t.Fatal(err)
			}
			if form.Document.Get().Revision() != "v1" || form.SubmittedCount.Get() != -1 || tt.HasExactText(receipt) {
				t.Fatal("reset did not restore the original version form")
			}
		}
	}
}

func TestAnnotationCompiledExamplesAndIdle(t *testing.T) {
	s := New()
	defer s.Close()
	for i, code := range annotationCodes {
		detail := s.annotationSections(i)
		want := compiledExample(code)
		if detail.BuildCode != nil || detail.resolveCode() != want {
			t.Fatalf("%s expected static compiled example, dynamic=%v", code, detail.BuildCode != nil)
		}
		if !strings.Contains(want, "annotation.Reader(") || !strings.Contains(want, "OnSubmit: submitFeedback") {
			t.Fatalf("%s missing Reader/Review submission contract:\n%s", code, want)
		}
		wantEmbedded := "Embedded: false"
		if i == 1 {
			wantEmbedded = "Embedded: true"
		}
		if !strings.Contains(want, wantEmbedded) {
			t.Fatalf("%s missing %q:\n%s", code, wantEmbedded, want)
		}
	}
	var family annotationFamily
	d := family.owner(2, false, false, "en")
	builds := 0
	tt := newGalleryTester(t, func() { builds++; renderAnnotation(d, false) }, 820, 1000)
	count := builds
	tt.Advance(time.Second)
	if builds != count || tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("annotation idle view kept rebuilding")
	}
}

func TestAnnotation05OverlapDoesNotSplitWords(t *testing.T) {
	for _, tc := range []struct {
		locale, wantQuote string
	}{
		{"zh-Hans", "逐步获得新的报告功能。"},
		{"en", "gradually receive the new reports."},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			var family annotationFamily
			d := family.owner(4, false, false, tc.locale)
			notes := d.Notes.Notes()
			if len(notes) != 2 {
				t.Fatalf("expected 2 overlapping notes, got %d", len(notes))
			}
			if notes[1].Quote != tc.wantQuote {
				t.Fatalf("Annotation-05 second quote = %q, want %q", notes[1].Quote, tc.wantQuote)
			}
		})
	}
}

func TestAnnotation06VersionSwitchNearDocumentHeading(t *testing.T) {
	for _, tc := range []struct {
		name   string
		locale string
		mode   theme.AppearanceMode
	}{
		{"en-light", "en", theme.AppearanceLight},
		{"en-dark", "en", theme.AppearanceDark},
		{"en-black", "en", theme.AppearanceBlack},
		{"zh-black", "zh-Hans", theme.AppearanceBlack},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.Annotations.owner(5, false, false, tc.locale)
			s.ComponentsOnly = true
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode}))
			s.RestoreBrowserLocation("#components/Annotation-06")
			tt := newGalleryTester(t, s.View, 1440, 900)
			tt.SetLocale(tc.locale)
			tt.Frame()

			if !tt.HasExactText(galleryText(tc.locale, "annotationVersionUsage")) {
				t.Fatal("missing version comparison heading")
			}
			nextLabel := galleryText(tc.locale, "annotationNextVersion")
			resetLabel := galleryText(tc.locale, "annotationReset")
			titleText := galleryText(tc.locale, "annotationDemoTitle")

			nextBtn, okNext := tt.AccessByRole(ui.RoleButton, nextLabel)
			if !okNext || nextBtn.Bounds.Empty() {
				t.Fatalf("missing version switch button %q", nextLabel)
			}
			if nextBtn.Offscreen || nextBtn.Bounds.Y < 0 || nextBtn.Bounds.Y+nextBtn.Bounds.H > 900 {
				t.Fatalf("version switch button not visible in initial 1440x900 viewport: %+v", nextBtn)
			}
			titleRect, okTitle := tt.Find(titleText)
			if !okTitle {
				t.Fatalf("missing document heading %q", titleText)
			}
			if nextBtn.Bounds.Y+nextBtn.Bounds.H > titleRect.Y || titleRect.Y-(nextBtn.Bounds.Y+nextBtn.Bounds.H) > 64 {
				t.Fatalf("version switch button %+v not adjacent above document heading %+v", nextBtn.Bounds, titleRect)
			}
			resetBtn, okReset := tt.AccessByRole(ui.RoleButton, resetLabel)
			if !okReset {
				t.Fatalf("missing reset button %q in settings", resetLabel)
			}
			if !resetBtn.Offscreen && resetBtn.Bounds.Y <= titleRect.Y+titleRect.H {
				t.Fatalf("reset button should stay below document in settings: reset=%+v title=%+v", resetBtn.Bounds, titleRect)
			}

			tt.ClickAt(nextBtn.Bounds.Center())
			if !tt.HasText(galleryText(tc.locale, "annotationNextOpening")) {
				t.Fatal("clicking version switch did not update visible document text in place")
			}

			// Resize to verify Reset remains in Settings and restores v1.
			tt.Resize(1440, 1600)
			tt.Frame()
			resetBtn, okReset = tt.AccessByRole(ui.RoleButton, resetLabel)
			if !okReset || resetBtn.Bounds.Empty() || resetBtn.Bounds.Y <= titleRect.Y+titleRect.H {
				t.Fatalf("reset button missing below document at 1440x1600: %+v", resetBtn)
			}
			tt.ClickAt(resetBtn.Bounds.Center())
			if !tt.HasText(galleryText(tc.locale, "annotationDemoOpening")) {
				t.Fatal("reset button in settings did not restore original document version")
			}
		})
	}
}

func TestAnnotationSubmissionHistory(t *testing.T) {
	for _, tc := range []struct{ locale, submit, remove, overall, summary string }{
		{"en", "Submit feedback", "Remove annotation", "Overall feedback", "Annotations in last submission: %d."},
		{"zh-Hans", "提交意见", "移除批注", "整体意见", "上次提交含 %d 条批注。"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			d := s.Annotations.owner(2, false, false, tc.locale)
			s.RestoreBrowserLocation("#components/Annotation-03")
			tt := newGalleryTester(t, s.View, 1440, 1400)
			tt.SetLocale(tc.locale)

			check := func(notes, submitted int) {
				t.Helper()
				if got := len(d.Notes.Notes()); got != notes {
					t.Fatalf("current notes = %d, want %d", got, notes)
				}
				status, ok := tt.AccessByRole(ui.RoleStatus, "")
				if submitted < 0 {
					if ok || d.SubmittedCount.Peek() != -1 {
						t.Fatalf("unexpected submission after reset: %+v", status)
					}
					return
				}
				want := galleryText(tc.locale, "annotationCollected", map[string]any{"count": submitted})
				if !ok || status.Offscreen || status.Name != want || !strings.HasPrefix(status.Name, fmt.Sprintf(tc.summary, submitted)) {
					t.Fatalf("last submission should report %d annotations, got %+v", submitted, status)
				}
			}
			removeLast := func() {
				t.Helper()
				for _, node := range slices.Backward(tt.AccessAll()) {
					if node.Role == ui.RoleButton && node.Name == tc.remove && !node.Offscreen {
						tt.ClickAt(node.Bounds.Center())
						return
					}
				}
				t.Fatal("missing remove action")
			}
			check(2, -1)
			mustClick(t, tt, tc.submit)
			check(2, 2)
			removeLast()
			check(1, 2)
			mustClick(t, tt, tc.submit)
			check(1, 1)
			removeLast()
			check(0, 1)
			if submit, ok := tt.AccessByRole(ui.RoleButton, tc.submit); !ok || !submit.Disabled {
				t.Fatal("empty review should not submit")
			}
			clickNodeCenter(t, tt, ui.RoleTextField, tc.overall)
			tt.Type("OK")
			check(0, 1)
			mustClick(t, tt, tc.submit)
			check(0, 0)
			if d.Notes.Message() != "OK" {
				t.Fatal("submission cleared overall feedback")
			}
			if tc.locale == "en" {
				tt.SetLocale("zh-Hans")
				if _, ok := tt.AccessByRole(ui.RoleStatus, galleryText("zh-Hans", "annotationCollected", map[string]any{"count": 0})); !ok {
					t.Fatal("language change lost the overall-only receipt")
				}
				tt.SetLocale(tc.locale)
			}
			mustClick(t, tt, galleryText(tc.locale, "annotationReset"))
			check(2, -1)
		})
	}
}

func TestAnnotation03SubmissionReceiptVisibleNearSubmitOnDesktop(t *testing.T) {
	for _, tc := range []struct{ locale, submit, remove string }{
		{"en", "Submit feedback", "Remove annotation"},
		{"zh-Hans", "提交意见", "移除批注"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Annotation-03")
			tt := newGalleryTester(t, s.View, 1440, 900, reducedMotionTesterOptions)
			tt.SetLocale(tc.locale)
			tt.Frame()

			// Remove the second note so one note remains, matching the desktop viewport flow.
			for _, node := range slices.Backward(tt.AccessAll()) {
				if node.Role == ui.RoleButton && node.Name == tc.remove && !node.Offscreen {
					tt.ClickAt(node.Bounds.Center())
					break
				}
			}
			submitBtn := validationTarget(t, tt, ui.RoleButton, tc.submit)
			tt.ClickAt(submitBtn.Bounds.Center())

			want := galleryText(tc.locale, "annotationCollected", map[string]any{"count": 1})
			status, ok := tt.AccessByRole(ui.RoleStatus, want)
			if !ok || status.Offscreen || status.Bounds.Y+status.Bounds.H > 900 {
				t.Fatalf("%s: submission receipt should be visible on the first 900px screen near Submit (%+v), got ok=%t status=%+v",
					tc.locale, submitBtn.Bounds, ok, status)
			}
			if status.Bounds.Y < submitBtn.Bounds.Y || status.Bounds.Y-(submitBtn.Bounds.Y+submitBtn.Bounds.H) > 48 {
				t.Fatalf("%s: submission receipt (%+v) is not placed near Submit button (%+v)", tc.locale, status.Bounds, submitBtn.Bounds)
			}
		})
	}
}

func TestAnnotationNon03OmitsReservedSubmissionReceiptSpace(t *testing.T) {
	measureGap := func(code string) (gap float32) {
		t.Helper()
		s := New()
		t.Cleanup(s.Close)
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/" + code)
		tt := newGalleryTester(t, s.View, 1440, 1400, reducedMotionTesterOptions)
		tt.SetLocale("en")
		tt.Frame()

		submit := validationTarget(t, tt, ui.RoleButton, "Submit feedback")
		reset := validationTarget(t, tt, ui.RoleButton, "Reset this example")
		return reset.Bounds.Y - (submit.Bounds.Y + submit.Bounds.H)
	}

	gap03 := measureGap("Annotation-03")
	for _, code := range []string{"Annotation-01", "Annotation-04"} {
		gapOther := measureGap(code)
		if gap03-gapOther < 16 {
			t.Fatalf("%s should not reserve submission-receipt vertical space before submission: gapOther=%.1f gap03=%.1f", code, gapOther, gap03)
		}
	}
}
