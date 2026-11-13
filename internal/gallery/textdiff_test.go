package gallery

import (
	"strconv"
	"strings"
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

func TestTextDiffUsageFollowsComparedSnapshot(t *testing.T) {
	d := newTextDiffDemo(0, "en")
	initial := textDiffUsage(d)
	d.Before, d.After = "edited original\r\n", "edited replacement\t"
	if got := textDiffUsage(d); got != initial {
		t.Fatal("uncompared draft changed the snapshot source")
	}
	for _, mode := range []struct{ id, source string }{{"original", "OriginalOnly"}, {"replacement", "ReplacementOnly"}, {"combined", "Combined"}} {
		d.Display = mode.id
		if got := textDiffUsage(d); !strings.Contains(got, "Display: textdiff."+mode.source) {
			t.Fatalf("source did not follow display %s: %s", mode.id, got)
		}
	}
	d.compare()
	updated := textDiffUsage(d)
	if updated == initial || !strings.Contains(updated, strconv.Quote(d.Before)) || !strings.Contains(updated, strconv.Quote(d.After)) {
		t.Fatal("source did not follow the new comparison verbatim")
	}
	if n := testing.AllocsPerRun(100, func() { textDiffUsage(d) }); n != 0 {
		t.Fatalf("unchanged source allocated %g times", n)
	}
	d.Before = "\xff"
	d.compare()
	if got := textDiffUsage(d); got != "// Show the comparison error; no valid snapshot is available." {
		t.Fatalf("invalid comparison retained stale source: %s", got)
	}
	d.Before, d.After = "", ""
	d.compare()
	if got := textDiffUsage(d); !strings.Contains(got, `textdiff.Compare("", "", textdiff.Words)`) {
		t.Fatalf("source did not recover from error: %s", got)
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
