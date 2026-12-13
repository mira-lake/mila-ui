package gallery

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestToggleGroupGalleryFormsCodeAndIsolation(t *testing.T) {
	for i, id := range toggleGroupIDs {
		e := catalogEntry(615 + i)
		if e.ID != id || e.Legacy || e.sections == nil || navigationGroup(e) != "选择与日期" || e.NavigationModule != "切换按钮组" {
			t.Fatalf("incomplete registration: %+v", e)
		}
		for _, locale := range []string{"zh-Hans", "en"} {
			if got, want := catalogText(locale, e, "purpose"), toggleGroupCopy(locale, fmt.Sprintf("Purpose%d", i)); got != want {
				t.Fatalf("locale %s purpose = %q, want %q", locale, got, want)
			}
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + e.Code)
			tt := newGalleryTester(t, s.View, 1280, 960)
			tt.SetLocale(locale)
			if !tt.HasText(e.Code) || !tt.HasText(toggleGroupCopy(locale, "Usage")) || tt.HasText(toggleGroupCopy(locale, fmt.Sprintf("Purpose%d", i))) {
				t.Fatalf("unexpected form %s layout in locale %s", e.Code, locale)
			}
			tt.Close()
			s.Close()
		}

		var d toggleGroupDemo
		initToggleGroupDemo(&d)
		source := toggleGroupCode(i, &d, "zh-Hans")
		d.Underline.Set(true)
		d.Regex.Set(true)
		if source != toggleGroupCode(i, &d, "zh-Hans") {
			t.Fatal("runtime toggle state rebuilt static usage snippet")
		}
		d.Disabled.Set(true)
		d.BlockLast.Set(true)
		d.Reduced.Set(true)
		d.Reversed.Set(true)
		source = toggleGroupCode(i, &d, "zh-Hans")
		if !strings.Contains(source, "theme.WithReducedMotion(ui.NewSignal(true), func() {") || !strings.Contains(source, ").Disabled(true)") {
			t.Fatalf("settings not represented in usage snippet: %s", source)
		}
		first, last := `ID: "strike"`, `ID: "bold"`
		if i == 1 {
			first, last = `ID: "regex"`, `ID: "case"`
		}
		if start, end := strings.Index(source, first), strings.Index(source, last); start < 0 || end <= start {
			t.Fatalf("reversed snippet for %s must contain %s before %s", id, first, last)
		}
	}

	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ToggleGroup-01")
	tt := newGalleryTester(t, s.View, 1280, 960)

	// Toggle Underline ON so Bold, Italic, and Underline are simultaneously active without mutating previews or sibling forms.
	mustClick(t, tt, toggleGroupCopy("zh-Hans", "Underline"))
	f0 := &s.ToggleGroup.Forms[0]
	if !f0.Bold.Peek() || !f0.Italic.Peek() || !f0.Underline.Peek() || s.ToggleGroup.Previews[0].Underline.Peek() || s.ToggleGroup.Forms[2].Underline.Peek() {
		t.Fatalf("toggle state crossed form/preview boundary: form0=%+v preview0=%+v", f0, s.ToggleGroup.Previews[0])
	}

	// Reordering preserves caller-owned boolean states by ID.
	mustClick(t, tt, toggleGroupCopy("zh-Hans", "Reverse"))
	if !f0.Bold.Peek() || !f0.Italic.Peek() || !f0.Underline.Peek() {
		t.Fatal("reordering ToggleGroup-01 mutated active format states")
	}

	// Turn Bold, Italic, and Underline all off to verify all-off state readout.
	mustClick(t, tt, toggleGroupCopy("zh-Hans", "Bold"))
	mustClick(t, tt, toggleGroupCopy("zh-Hans", "Italic"))
	mustClick(t, tt, toggleGroupCopy("zh-Hans", "Underline"))
	if f0.Bold.Peek() || f0.Italic.Peek() || f0.Underline.Peek() || f0.Strikethrough.Peek() || !tt.HasText(toggleGroupCopy("zh-Hans", "NoneActive")) {
		t.Fatal("all-off state failed on ToggleGroup-01")
	}

	// Verify ToggleGroup-02 live search specimen updates match count as flags toggle.
	s.RestoreBrowserLocation("#components/ToggleGroup-02")
	tt.Frame()
	if !tt.HasText("1 / 4") {
		t.Fatal("expected initial 1 / 4 match readout on ToggleGroup-02")
	}
	mustClick(t, tt, toggleGroupCopy("zh-Hans", "Regex"))
	if !s.ToggleGroup.Forms[1].Regex.Peek() || !tt.HasText("2 / 4") {
		t.Fatal("toggling Regex on ToggleGroup-02 did not update live match specimen to 2 / 4")
	}

	// Verify ToggleGroup-03 starts with distinct models for its size examples.
	f2 := &s.ToggleGroup.Forms[2]
	if f2.LargeFormat.Bold.Peek() || !f2.LargeFormat.Italic.Peek() || !f2.LargeFormat.Underline.Peek() || !f2.MediumFormat.Bold.Peek() {
		t.Fatalf("unexpected initial independent group states on ToggleGroup-03: medium=%+v large=%+v", f2.MediumFormat, f2.LargeFormat)
	}
}

func TestToggleGroupGalleryPaintTailAndRemount(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ToggleGroup-03")
	var builds, paints int
	tt := newGalleryTester(t, func() {
		builds++
		ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			// A changing child repaints its ancestors. Count a separate static sibling.
			ui.Box().Style(style.Position(style.Absolute), style.Insets(0)).IgnoreInput(true).
				Draw(func(*ui.Painter, ui.Rect) { paints++ })
			s.View()
		})
	}, 1280, 960)

	form := &s.ToggleGroup.Forms[2]
	label := toggleGroupCopy("zh-Hans", "Underline")
	mustClick(t, tt, label)
	if !form.Underline.Peek() || form.MediumFormat.Underline.Peek() || !form.LargeFormat.Underline.Peek() || form.ToolbarFormat.Underline.Peek() ||
		s.ToggleGroup.Previews[2].Underline.Peek() {
		t.Fatal("activating the small strip changed another size, toolbar, or preview model")
	}
	if !choiceMotionPending(tt) {
		t.Fatal("interaction did not start a real Gallery paint tail")
	}
	if paints == 0 {
		t.Fatal("the static sibling never painted")
	}
	afterInputBuilds, afterInputPaints := builds, paints
	before := tt.Stats()
	for frame := 0; frame < 10 && choiceMotionPending(tt); frame++ {
		tt.Advance(time.Second / 60)
	}
	if after := tt.Stats(); after.Made != before.Made || after.Arranged != before.Arranged || after.Measured != before.Measured || after.Painted == before.Painted || after.Reused == before.Reused {
		t.Fatalf("paint tail should only repaint: before=%+v after=%+v", before, after)
	}
	if choiceMotionPending(tt) || builds != afterInputBuilds || paints != afterInputPaints {
		t.Fatalf("Gallery tail pending=%v, View builds=%d, unrelated paints=%d",
			choiceMotionPending(tt), builds-afterInputBuilds, paints-afterInputPaints)
	}

	mustClick(t, tt, label)
	if form.Underline.Peek() || !choiceMotionPending(tt) {
		t.Fatal("second click did not begin the split before navigation")
	}
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	checkRest := func() {
		t.Helper()
		if tt.Animating() || tt.Timers() != 0 {
			t.Fatalf("navigation retained motion: animating=%t timers=%d", tt.Animating(), tt.Timers())
		}
		// Mounting can post visibility updates. They must not lay out or paint a frame.
		frames := tt.Stats().Frames
		tt.Frame()
		if tt.Stats().Frames != frames || choiceMotionPending(tt) {
			t.Fatalf("navigation replayed motion: frames=%d pending=%t", tt.Stats().Frames-frames, choiceMotionPending(tt))
		}
	}
	s.RestoreBrowserLocation("#components/ToggleGroup-02")
	tt.Frame()
	checkRest()
	s.RestoreBrowserLocation("#components/ToggleGroup-03")
	tt.Frame()
	checkRest()
	item, ok := tt.AccessByRole(ui.RoleToggleButton, label)
	if !ok || item.Checked || choiceMotionPending(tt) || !form.LargeFormat.Underline.Peek() {
		t.Fatalf("remount lost the adopted values or replayed animation: item=%+v pending=%v", item, choiceMotionPending(tt))
	}
}

func BenchmarkToggleGroupGallery(b *testing.B) {
	for _, phase := range []string{"idle", "rebuild", "paint-tail"} {
		b.Run(phase, func(b *testing.B) {
			s := New()
			b.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/ToggleGroup-03")
			tt := newGalleryTester(b, s.View, 1280, 960)
			tt.Frame()
			label := toggleGroupCopy("zh-Hans", "Underline")
			b.ReportAllocs()
			for b.Loop() {
				if phase != "paint-tail" {
					if phase == "rebuild" {
						reversed := s.ToggleGroup.Forms[2].Reversed
						reversed.Set(!reversed.Peek())
					}
					tt.Frame()
					continue
				}
				if !choiceMotionPending(tt) {
					b.StopTimer()
					if err := tt.Click(label); err != nil {
						b.Fatal(err)
					}
					if !choiceMotionPending(tt) {
						b.Fatal("click did not start a paint tail")
					}
					b.StartTimer()
				}
				tt.Advance(time.Second / 60)
			}
		})
	}
}

func TestToggleGroupDisablesOriginalItemDuringPress(t *testing.T) {
	family := newToggleGroupFamily()
	d := &family.Forms[1]
	tt := newGalleryTester(t, func() { renderToggleGroup(1, d) }, 580, 400)
	label := toggleGroupCopy("zh-Hans", "Regex")
	card, ok := tt.AccessByRole(ui.RoleToggleButton, label)
	if !ok || card.Checked || card.Disabled {
		t.Fatalf("expected an editable item: %+v", card)
	}
	p := card.Bounds.Center()
	tt.Press(p, 0)
	d.BlockLast.Set(true)
	tt.Release(p)
	d.Reversed.Set(true)
	d.Disabled.Set(true)
	tt.Frame()
	d.Disabled.Set(false)
	tt.Frame()
	card, ok = tt.AccessByRole(ui.RoleToggleButton, label)
	if !ok || !card.Disabled || card.Checked || d.Regex.Peek() || !tt.HasText("1 / 4") {
		t.Fatalf("disabled item lost its identity: %+v", card)
	}
	mustClick(t, tt, toggleGroupCopy("zh-Hans", "MatchCase"))
	if d.MatchCase.Peek() || !tt.HasText("2 / 4") {
		t.Fatal("group disable leaked to an available item")
	}
	d.BlockLast.Set(false)
	tt.Frame()
	mustClick(t, tt, label)
	if !d.Regex.Peek() || !tt.HasText("3 / 4") || family.Previews[1].Regex.Peek() {
		t.Fatal("re-enabled item did not edit its own search example")
	}
}

func TestCopiedToggleGroupSamplesUsePublicPackages(t *testing.T) {
	var views strings.Builder
	family := newToggleGroupFamily()
	for i := range toggleGroupIDs {
		d := &family.Forms[i]
		d.Reduced.Set(true)
		fmt.Fprintf(&views, "if show == %t {\nui.Column().Children(func() {\n%s\n})\n}\n", i == 2, toggleGroupCode(i, d, "en"))
	}
	source := `package input_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
)

func TestCopiedToggleGroupSamples(t *testing.T) {
	type formatState struct {
		Bold, Italic, Underline, Strikethrough *ui.Signal[bool]
	}
	type searchState struct { MatchCase, WholeWord, Regex *ui.Signal[bool] }
	format := func() formatState {
		return formatState{ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)}
	}
	search := func() searchState {
		return searchState{ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)}
	}
	model := struct {
		formatState
		searchState
		Formats [3]formatState
		ToolbarFormat formatState
		ToolbarSearch searchState
	}{format(), search(), [3]formatState{format(), format(), format()}, format(), search()}
	model.Bold.Set(true)
	model.Italic.Set(true)
	showSizes := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(560)).Children(func() {
			ui.DynamicOn(showSizes.Get, func(show bool) {
` + views.String() + `
			})
		})
	}, 640, 600)
	defer tt.Close()
	showSizes.Set(true)
	tt.Frame()
	if err := tt.Click("Bold"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Regex"); err != nil || !model.ToolbarSearch.Regex.Peek() || model.Regex.Peek() {
		t.Fatalf("toolbar search did not update its own model: %v", err)
	}
	if !model.Formats[0].Bold.Peek() || model.Formats[1].Bold.Peek() || model.Formats[2].Bold.Peek() || !model.Bold.Peek() {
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

func TestToggleGroupRouteReplacesFocusedStrip(t *testing.T) {
	for _, width := range []float32{800, 1280} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/ToggleGroup-03")
			tt := newGalleryTester(t, s.View, width, 960)
			label := toggleGroupCopy("zh-Hans", "Underline")
			mustClick(t, tt, label)
			tt.MoveTo(ui.Point{X: 1, Y: 1})
			for _, code := range []string{"ToggleGroup-02", "ToggleGroup-03"} {
				previous := s.Browser.detailBody
				s.RestoreBrowserLocation("#components/" + code)
				tt.Frame()
				if previous.Valid() || !tt.HasText(code) {
					t.Fatalf("%s did not replace the previous document", code)
				}
				tt.Frame()
				before := tt.Stats()
				requested := tt.FrameRequested()
				item, ok := tt.AccessByRole(ui.RoleToggleButton, label)
				if ok != (code == "ToggleGroup-03") || ok && !item.Checked {
					t.Fatalf("%s: found=%t checked=%t", code, ok, item.Checked)
				}
				if choiceMotionPending(tt) {
					t.Errorf("%s: focus=%t, requested=%t -> %t, moving=%t timers=%d, stats=%+v -> %+v", code, item.Focused, requested, tt.FrameRequested(), tt.Animating(), tt.Timers(), before, tt.Stats())
				}
			}
		})
	}
}
