package gallery

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestToggleGroupGalleryFormsCodeAndIsolation(t *testing.T) {
	for i, id := range toggleGroupIDs {
		e := catalogEntry(615 + i)
		if e.ID != id || e.Legacy || e.sections == nil || navigationGroup(e) != "基础控件" || e.NavigationModule != "切换按钮组" {
			t.Fatalf("incomplete registration: %+v", e)
		}
		for _, locale := range []string{"zh-Hans", "en"} {
			if got, want := catalogText(locale, e, "purpose"), toggleGroupCopy(locale, fmt.Sprintf("Purpose%d", i)); got != want {
				t.Fatalf("locale %s purpose = %q, want %q", locale, got, want)
			}
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + e.Code)
			tt := ui.NewTester(s.View, 1280, 960)
			tt.SetLocale(locale)
			if !tt.HasText(e.Code) || !tt.HasText(toggleGroupCopy(locale, "Usage")) || !tt.HasText(toggleGroupCopy(locale, fmt.Sprintf("Purpose%d", i))) {
				t.Fatalf("missing form %s in locale %s", e.Code, locale)
			}
			s.Close()
		}

		var d toggleGroupDemo
		initToggleGroupDemo(&d)
		source := toggleGroupCode(i, &d, "zh-Hans")
		d.Underline = true
		d.Regex = true
		if source != toggleGroupCode(i, &d, "zh-Hans") {
			t.Fatal("runtime toggle state rebuilt static usage snippet")
		}
		d.Disabled = true
		d.BlockLast = true
		d.Reduced = true
		d.Reversed = true
		source = toggleGroupCode(i, &d, "zh-Hans")
		if !strings.Contains(source, "Disabled: true, ReduceMotion: true") {
			t.Fatalf("settings not represented in usage snippet: %s", source)
		}
		if i == 1 {
			opts := toggleGroupSearchItems(&d, "zh-Hans")
			if strings.Index(source, fmt.Sprintf("ID: %q", opts[0].ID)) > strings.Index(source, fmt.Sprintf("ID: %q", opts[2].ID)) {
				t.Fatal("reversed search item order stale in usage snippet")
			}
		} else {
			opts := toggleGroupFormatItems(&d, "zh-Hans")
			if strings.Index(source, fmt.Sprintf("ID: %q", opts[0].ID)) > strings.Index(source, fmt.Sprintf("ID: %q", opts[3].ID)) {
				t.Fatal("reversed format item order stale in usage snippet")
			}
		}
	}

	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ToggleGroup-01")
	tt := ui.NewTester(s.View, 1280, 960)

	// Toggle Underline ON so Bold, Italic, and Underline are simultaneously active without mutating previews or sibling forms.
	mustClick(t, tt, toggleGroupCopy("zh-Hans", "Underline"))
	f0 := &s.ToggleGroup.Forms[0]
	if !f0.Bold || !f0.Italic || !f0.Underline || s.ToggleGroup.Previews[0].Underline || s.ToggleGroup.Forms[2].Underline {
		t.Fatalf("toggle state crossed form/preview boundary: form0=%+v preview0=%+v", f0, s.ToggleGroup.Previews[0])
	}

	// Reordering preserves caller-owned boolean states by ID.
	mustClick(t, tt, toggleGroupCopy("zh-Hans", "Reverse"))
	if !f0.Bold || !f0.Italic || !f0.Underline {
		t.Fatal("reordering ToggleGroup-01 mutated active format states")
	}

	// Turn Bold, Italic, and Underline all off to verify all-off state readout.
	mustClick(t, tt, toggleGroupCopy("zh-Hans", "Bold"))
	mustClick(t, tt, toggleGroupCopy("zh-Hans", "Italic"))
	mustClick(t, tt, toggleGroupCopy("zh-Hans", "Underline"))
	if f0.Bold || f0.Italic || f0.Underline || f0.Strikethrough || !tt.HasText(toggleGroupCopy("zh-Hans", "NoneActive")) {
		t.Fatal("all-off state failed on ToggleGroup-01")
	}

	// Verify ToggleGroup-02 live search specimen updates match count as flags toggle.
	s.RestoreBrowserLocation("#components/ToggleGroup-02")
	tt.Frame()
	if !tt.HasText("1 / 4") {
		t.Fatal("expected initial 1 / 4 match readout on ToggleGroup-02")
	}
	mustClick(t, tt, toggleGroupCopy("zh-Hans", "Regex"))
	if !s.ToggleGroup.Forms[1].Regex || !tt.HasText("2 / 4") {
		t.Fatal("toggling Regex on ToggleGroup-02 did not update live match specimen to 2 / 4")
	}

	// Verify ToggleGroup-03 groups maintain independent boolean models instead of coupling all 5 strips.
	f2 := &s.ToggleGroup.Forms[2]
	if f2.LargeFormat.Bold || !f2.LargeFormat.Italic || !f2.LargeFormat.Underline || !f2.MediumFormat.Bold {
		t.Fatalf("unexpected initial independent group states on ToggleGroup-03: medium=%+v large=%+v", f2.MediumFormat, f2.LargeFormat)
	}
}

func TestCopiedToggleGroupSamplesUsePublicPackages(t *testing.T) {
	var views strings.Builder
	for i := range toggleGroupIDs {
		fmt.Fprintf(&views, "c.Key(%d)\nui.Column(c).Children(func() {\n%s\n})\n", i, toggleGroupCode(i, &toggleGroupDemo{Reduced: true}, "en"))
	}
	source := `package input_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
)

func TestCopiedToggleGroupSamples(t *testing.T) {
	model := struct {
		Bold, Italic, Underline, Strikethrough bool
		MatchCase, WholeWord, Regex            bool
	}{Bold: true, Italic: true, MatchCase: true}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(560).Children(func() {
` + views.String() + `
		})
	}, 640, 600)
	tt.Frame()
}
`
	testCopiedUsage(t, source, "TestCopiedToggleGroupSamples")
}
