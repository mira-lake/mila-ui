package gallery

import (
	"fmt"
	"strings"
	"testing"
	"time"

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

	// Verify ToggleGroup-03 starts with distinct models for its size examples.
	f2 := &s.ToggleGroup.Forms[2]
	if f2.LargeFormat.Bold || !f2.LargeFormat.Italic || !f2.LargeFormat.Underline || !f2.MediumFormat.Bold {
		t.Fatalf("unexpected initial independent group states on ToggleGroup-03: medium=%+v large=%+v", f2.MediumFormat, f2.LargeFormat)
	}
}

func TestToggleGroupGalleryPaintTailAndRemount(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ToggleGroup-03")
	var builds, paints int
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Box(c).Fill().Draw(func(*ui.Painter, ui.Rect) { paints++ }).Children(func() {
			s.View(c)
		})
	}, 1280, 960)

	form := &s.ToggleGroup.Forms[2]
	label := toggleGroupCopy("zh-Hans", "Underline")
	mustClick(t, tt, label)
	if !form.Underline || form.MediumFormat.Underline || !form.LargeFormat.Underline || form.ToolbarFormat.Underline ||
		s.ToggleGroup.Previews[2].Underline {
		t.Fatal("activating the small strip changed another size, toolbar, or preview model")
	}
	if !tt.FramePending() {
		t.Fatal("interaction did not start a real Gallery paint tail")
	}
	afterInputBuilds, afterInputPaints := builds, paints
	for frame := 0; frame < 10 && tt.FramePending(); frame++ {
		tt.Advance(time.Second / 60)
	}
	if tt.FramePending() || builds != afterInputBuilds || paints != afterInputPaints {
		t.Fatalf("Gallery tail pending=%v, View builds=%d, unrelated paints=%d",
			tt.FramePending(), builds-afterInputBuilds, paints-afterInputPaints)
	}

	mustClick(t, tt, label)
	if form.Underline || !tt.FramePending() {
		t.Fatal("second click did not begin the split before navigation")
	}
	tt.Move(1, 1)
	s.RestoreBrowserLocation("#components/ToggleGroup-02")
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("leaving the detail page kept animation frames pending")
	}
	s.RestoreBrowserLocation("#components/ToggleGroup-03")
	tt.Frame()
	item, ok := tt.AccessByRole(ui.RoleToggleButton, label)
	if !ok || item.Checked || tt.FramePending() || !form.LargeFormat.Underline {
		t.Fatalf("remount lost the adopted values or replayed animation: item=%+v pending=%v", item, tt.FramePending())
	}
}

func BenchmarkToggleGroupGallery(b *testing.B) {
	for _, phase := range []string{"rebuild", "paint-tail"} {
		b.Run(phase, func(b *testing.B) {
			s := New()
			b.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/ToggleGroup-03")
			tt := ui.NewTester(s.View, 1280, 960)
			label := toggleGroupCopy("zh-Hans", "Underline")
			b.ReportAllocs()
			for b.Loop() {
				if phase == "rebuild" {
					tt.Frame()
					continue
				}
				if !tt.FramePending() {
					b.StopTimer()
					if err := tt.Click(label); err != nil {
						b.Fatal(err)
					}
					if !tt.FramePending() {
						b.Fatal("click did not start a paint tail")
					}
					b.StartTimer()
				}
				tt.Advance(time.Second / 60)
			}
		})
	}
}

func TestCopiedToggleGroupSamplesUsePublicPackages(t *testing.T) {
	var views strings.Builder
	for i := range toggleGroupIDs {
		fmt.Fprintf(&views, "if showSizes == %t {\nc.Key(%d)\nui.Column(c).Children(func() {\n%s\n})\n}\n",
			i == 2, i, toggleGroupCode(i, &toggleGroupDemo{Reduced: true}, "en"))
	}
	source := `package input_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
)

func TestCopiedToggleGroupSamples(t *testing.T) {
	type formatState struct {
		Bold, Italic, Underline, Strikethrough bool
	}
	model := struct {
		formatState
		MatchCase, WholeWord, Regex bool
		Formats                     [3]formatState
        ToolbarFormat               formatState
        ToolbarSearch               struct { MatchCase, WholeWord, Regex bool }
	}{formatState: formatState{Bold: true, Italic: true}, MatchCase: true}
	showSizes := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(560).Children(func() {
` + views.String() + `
		})
	}, 640, 600)
	showSizes = true
	tt.Frame()
	if err := tt.Click("Bold"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Regex"); err != nil || !model.ToolbarSearch.Regex || model.Regex {
		t.Fatalf("toolbar search did not update its own model: %v", err)
	}
	if !model.Formats[0].Bold || model.Formats[1].Bold || model.Formats[2].Bold || !model.Bold {
		t.Fatal("copied size example did not keep independent formatting state")
	}
}
`
	testCopiedUsage(t, source, "TestCopiedToggleGroupSamples")
}

func TestSizeComparisonUsageIncludesIndependentToolbar(t *testing.T) {
	d := newToggleGroupFamily()
	code := toggleGroupCode(2, &d.Forms[2], "en")
	for _, want := range []string{"model.Formats[i]", "model.ToolbarFormat", "model.ToolbarSearch"} {
		if !strings.Contains(code, want) {
			t.Errorf("copied comparison omits %s", want)
		}
	}
}
