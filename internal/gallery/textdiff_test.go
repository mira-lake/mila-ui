package gallery

import (
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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

func TestTextDiffUsageFollowsComparedSnapshot(t *testing.T) {
	d := newTextDiffDemo(0, "en")
	initial := textDiffUsage(d)
	d.Before.Set("edited original\r\n")
	d.After.Set("edited replacement\t")
	if got := textDiffUsage(d); got != initial {
		t.Fatal("uncompared draft changed the snapshot source")
	}
	for _, mode := range []struct{ id, source string }{{"original", "OriginalOnly"}, {"replacement", "ReplacementOnly"}, {"combined", "Combined"}} {
		d.Display.Set(mode.id)
		if got := textDiffUsage(d); !strings.Contains(got, "Display: textdiff."+mode.source) {
			t.Fatalf("source did not follow display %s: %s", mode.id, got)
		}
	}
	d.compare()
	updated := textDiffUsage(d)
	if updated == initial || !strings.Contains(updated, strconv.Quote(d.Before.Get())) || !strings.Contains(updated, strconv.Quote(d.After.Get())) {
		t.Fatal("source did not follow the new comparison verbatim")
	}
	if n := testing.AllocsPerRun(100, func() { textDiffUsage(d) }); n != 0 {
		t.Fatalf("unchanged source allocated %g times", n)
	}
	d.Before.Set("\xff")
	d.compare()
	if got := textDiffUsage(d); got != "// Show the comparison error; no valid snapshot is available." {
		t.Fatalf("invalid comparison retained stale source: %s", got)
	}
	d.Before.Set("")
	d.After.Set("")
	d.compare()
	if got := textDiffUsage(d); !strings.Contains(got, `textdiff.Compare("", "", textdiff.Words)`) {
		t.Fatalf("source did not recover from error: %s", got)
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
	for _, code := range []string{"TextDiff-03", "TextDiff-04"} {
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
		locale, orig, revised string
	}{
		{"zh-Hans", "原文", "新文"},
		{"en", "Original", "Revised"},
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
			revLabel, okRev := tt.Find(tc.revised)
			if !okOrig || !okRev {
				t.Fatalf("missing visible labels (%q=%v, %q=%v) in TextDiff-05 settings", tc.orig, okOrig, tc.revised, okRev)
			}
			if origLabel.Y >= revLabel.Y {
				t.Fatalf("expected original label above revised label: orig=%+v revised=%+v", origLabel, revLabel)
			}
			if _, ok := tt.AccessByRole(ui.RoleTextField, tc.orig); !ok {
				t.Fatalf("missing text field labeled %q", tc.orig)
			}
			if _, ok := tt.AccessByRole(ui.RoleTextField, tc.revised); !ok {
				t.Fatalf("missing text field labeled %q", tc.revised)
			}
		})
	}
}
