package gallery

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTextDiffCatalogOwnersAndForms(t *testing.T) {
	s := New()
	for i, id := range textDiffIDs {
		e, ok := LookupCatalogID(id)
		if !ok || e.Code == "" || e.NavigationModule != "正文差异" {
			t.Fatalf("missing form %s", id)
		}
		form := s.TextDiffs.owner(i, false, false, "zh-Hans")
		preview := s.TextDiffs.owner(i, true, false, "zh-Hans")
		module := s.TextDiffs.owner(i, false, true, "zh-Hans")
		if form == preview || form == module || preview == module {
			t.Fatal("shared editing owner")
		}
		form.Before.Set("changed draft")
		if preview.Before.Get() == form.Before.Get() || module.Before.Get() == form.Before.Get() {
			t.Fatal("draft escaped original owner")
		}
		tt := newGalleryTester(t, func() { ui.Column().Style(style.Width(300)).Children(func() { renderTextDiff(preview, false) }) }, 360, 460)
		tt.Frame()
		shot(t, tt, id)
		tt.Close()
	}
}

func TestTextDiffUsesCompiledExampleAcrossEdits(t *testing.T) {
	s := New()
	defer s.Close()
	for i, code := range textDiffCodes {
		if detail := s.textDiffSections(i); detail.BuildCode != nil || detail.resolveCode() != compiledExample(code) {
			t.Fatalf("%s expected static compiled example", code)
		}
	}
	d := s.TextDiffs.owner(0, false, false, "en")
	want := compiledExample("TextDiff-01")
	initial := d.Comparison.Get()
	d.Before.Set("edited original\r\n")
	d.After.Set("edited replacement\t")
	if d.Comparison.Get() != initial {
		t.Fatal("uncompared draft changed the snapshot")
	}
	for _, mode := range []string{"original", "replacement", "combined"} {
		d.Display.Set(mode)
		if detail := s.textDiffSections(0); detail.BuildCode != nil || detail.resolveCode() != want {
			t.Fatalf("TextDiff-01 compiled example drifted on display %s", mode)
		}
	}
	d.compare()
	if got := d.Comparison.Get(); got == initial || got.Original() != d.Before.Get() || got.Replacement() != d.After.Get() {
		t.Fatal("recompare did not capture the new inputs verbatim")
	}
	d.Before.Set("\xff")
	d.compare()
	if d.Comparison.Get() != nil || d.Error.Get() == "" {
		t.Fatal("invalid comparison retained stale snapshot")
	}
	d.Before.Set("")
	d.After.Set("")
	d.compare()
	if d.Error.Get() != "" || d.Comparison.Get() == nil || d.Comparison.Get().Original() != "" {
		t.Fatal("comparison did not recover from error")
	}
	if detail := s.textDiffSections(0); detail.BuildCode != nil || detail.resolveCode() != want {
		t.Fatal("TextDiff-01 compiled example drifted after recovery")
	}
}

func TestTextDiffRecompareErrorAndCopyTargets(t *testing.T) {
	d := newTextDiffDemo(0, "en")
	tt := newGalleryTester(t, func() { renderTextDiff(d, false) }, 760, 500)
	tt.SetLocale("en")
	d.Before.Set("nonempty original\r\n\t  ")
	d.After.Set("replacement\r\n")
	d.compare()
	tt.Frame()
	if err := tt.Click(galleryText("en", "textDiffCopyOriginal")); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != d.Before.Get() {
		t.Fatalf("exact original copy: %q", tt.Clipboard())
	}
	// A distinct copy owner keeps its own label and targets the current snapshot.
	if err := tt.Click(galleryText("en", "textDiffCopyReplacement")); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != d.After.Get() {
		t.Fatalf("exact replacement copy: %q", tt.Clipboard())
	}
	d.Before.Set("\xff")
	d.compare()
	tt.Frame()
	if d.Comparison.Get() != nil || d.Error.Get() == "" {
		t.Fatal("error retained an unrelated visible comparison")
	}
	d.Before.Set("")
	d.After.Set("")
	d.compare()
	tt.Frame()
	if d.Error.Get() != "" || d.Comparison.Get().Original() != "" {
		t.Fatal("empty recovery failed")
	}
}

func TestTextDiffToolbarSingleRowAtStandardWidth(t *testing.T) {
	for _, code := range []string{"TextDiff-01", "TextDiff-03", "TextDiff-04"} {
		for _, locale := range []string{"en", "zh-Hans"} {
			t.Run(code+"/"+locale, func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/" + code)
				tt := newGalleryTester(t, s.View, 1440, 960)
				tt.SetLocale(locale)
				tt.Frame()
				sel, ok1 := tt.AccessByRole(ui.RolePopUpButton, galleryText(locale, "textDiffDisplay"))
				orig, ok2 := tt.AccessByRole(ui.RoleButton, galleryText(locale, "textDiffCopyOriginal"))
				repl, ok3 := tt.AccessByRole(ui.RoleButton, galleryText(locale, "textDiffCopyReplacement"))
				if !ok1 || !ok2 || !ok3 {
					t.Fatalf("toolbar controls missing: sel=%v orig=%v repl=%v", ok1, ok2, ok3)
				}
				yCenter := func(r ui.Rect) float32 { return r.Y + r.H/2 }
				if d1, d2 := yCenter(orig.Bounds)-yCenter(sel.Bounds), yCenter(repl.Bounds)-yCenter(sel.Bounds); d1 < -4 || d1 > 4 || d2 < -4 || d2 > 4 {
					t.Fatalf("toolbar wrapped onto multiple rows: sel=%+v orig=%+v repl=%+v", sel.Bounds, orig.Bounds, repl.Bounds)
				}
				shot(t, tt, strings.ToLower(code)+"-"+locale)
			})
		}
	}
}

func TestTextDiffSettingsVisibleInputLabels(t *testing.T) {
	for _, tc := range []struct {
		locale, orig, replacement string
	}{
		{"zh-Hans", "原文", "新文"},
		{"en", "Original", "Replacement"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/TextDiff-05")
			tt := newGalleryTester(t, s.View, 1440, 1200)
			tt.SetLocale(tc.locale)
			tt.Frame()
			origLabel, okOrig := tt.Find(tc.orig)
			replLabel, okRepl := tt.Find(tc.replacement)
			if !okOrig || !okRepl {
				t.Fatalf("missing visible labels (%q=%v, %q=%v) in TextDiff-05 settings", tc.orig, okOrig, tc.replacement, okRepl)
			}
			if origLabel.Y >= replLabel.Y {
				t.Fatalf("expected original label above replacement label: orig=%+v replacement=%+v", origLabel, replLabel)
			}
			if _, ok := tt.AccessByRole(ui.RoleTextField, tc.orig); !ok {
				t.Fatalf("missing text field labeled %q", tc.orig)
			}
			if _, ok := tt.AccessByRole(ui.RoleTextField, tc.replacement); !ok {
				t.Fatalf("missing text field labeled %q", tc.replacement)
			}
		})
	}
}

func TestTextDiffDisplayPickerFitsLongestOption(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/TextDiff-01")
	var measured float32
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		tok := theme.TokensOf()
		ui.Effect(func() {
			measured = c.ShapeText(galleryText("en", "textDiffReplacement"), style.Of(style.Font(c.Theme().Font), style.FontSize(tok.Get().Typography.Body)), 0).Width
		})
		s.View()
	}, 1440, 960)
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click(galleryText("en", "textDiffDisplay")); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click(galleryText("en", "textDiffReplacement")); err != nil {
		t.Fatal(err)
	}
	sel, ok := tt.AccessByRole(ui.RolePopUpButton, galleryText("en", "textDiffDisplay"))
	if !ok {
		t.Fatal("display selector missing")
	}
	if sel.Value != galleryText("en", "textDiffReplacement") {
		t.Fatalf("display value = %q, want %q", sel.Value, galleryText("en", "textDiffReplacement"))
	}
	// selectValueTrigger reserves 12 DIP horizontal padding on both sides.
	available := sel.Bounds.W - 24
	if available < measured {
		t.Fatalf("display trigger text width %.2f < shaped width %.2f for %q (trigger bounds=%+v)", available, measured, sel.Value, sel.Bounds)
	}
}

func TestTextDiffLargeSampleHasReadableOpenings(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			d := newTextDiffDemo(5, locale)
			snap := d.Comparison.Peek()
			if snap == nil || !snap.Coarse() {
				t.Fatalf("TextDiff-06 expected coarse comparison, got %+v", snap)
			}
			wantOrigPrefix := galleryText(locale, "textDiffOriginal") + "\n"
			wantReplPrefix := galleryText(locale, "textDiffReplacement") + "\n"
			var combined strings.Builder
			for _, segment := range snap.Segments() {
				combined.WriteString(segment.Text)
			}
			if !strings.Contains(combined.String(), "\n"+wantReplPrefix) {
				t.Fatal("the replacement heading needs its own line in the combined view")
			}
			if !strings.HasPrefix(snap.Original(), wantOrigPrefix) {
				t.Fatalf("TextDiff-06 original prefix = %q, want prefix %q", snap.Original()[:min(32, len(snap.Original()))], wantOrigPrefix)
			}
			if !strings.HasPrefix(snap.Replacement(), wantReplPrefix) {
				t.Fatalf("TextDiff-06 replacement prefix = %q, want prefix %q", snap.Replacement()[:min(32, len(snap.Replacement()))], wantReplPrefix)
			}
			if !strings.Contains(snap.Original(), galleryText(locale, "textDiffLargeBefore")) || !strings.Contains(snap.Replacement(), galleryText(locale, "textDiffLargeAfter")) {
				t.Fatal("TextDiff-06 lost its repeated stress content")
			}
		})
	}
}
