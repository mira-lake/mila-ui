package gallery

import (
	"testing"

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
		form.Before = "changed draft"
		if preview.Before == form.Before || module.Before == form.Before {
			t.Fatal("draft escaped original owner")
		}
		tt := ui.NewTester(func(c *ui.Context) { ui.Column(c).Width(300).Children(func() { renderTextDiff(c, preview, false) }) }, 360, 460)
		tt.Frame()
		shot(t, tt, id)
	}
}

func TestTextDiffRecompareErrorAndCopyTargets(t *testing.T) {
	d := newTextDiffDemo(0, "en")
	tt := ui.NewTester(func(c *ui.Context) { renderTextDiff(c, d, false) }, 760, 500)
	tt.SetLocale("en")
	d.Before = "nonempty original\r\n\t  "
	d.After = "replacement\r\n"
	d.compare()
	tt.Frame()
	if err := tt.Click(galleryText("en", "textDiffCopyOriginal")); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != d.Before {
		t.Fatalf("exact original copy: %q", tt.Clipboard())
	}
	// A distinct copy owner keeps its own label and targets the current snapshot.
	if err := tt.Click(galleryText("en", "textDiffCopyReplacement")); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != d.After {
		t.Fatalf("exact replacement copy: %q", tt.Clipboard())
	}
	d.Before = "\xff"
	d.compare()
	tt.Frame()
	if d.Comparison != nil || d.Error == "" {
		t.Fatal("error retained an unrelated visible comparison")
	}
	d.Before = ""
	d.After = ""
	d.compare()
	tt.Frame()
	if d.Error != "" || d.Comparison.Original() != "" {
		t.Fatal("empty recovery failed")
	}
}
