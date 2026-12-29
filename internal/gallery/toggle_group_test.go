package gallery

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestToggleGroupGalleryFormsCodeAndIsolation(t *testing.T) {
	for i, id := range toggleGroupIDs {
		e := catalogEntry(fmt.Sprintf("ToggleGroup-%02d", i+1))
		if e.key != id || e.Legacy || e.sections == nil || navigationGroup(e) != "选择与日期" || e.NavigationModule != "切换按钮组" {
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

		s := New()
		d := &s.ToggleGroup.Forms[i]
		want := compiledExample(toggleGroupCodes[i])
		detail := s.toggleGroupSections(i)
		if detail.BuildCode != nil || detail.resolveCode() != want {
			t.Fatalf("%s expected static compiled example, dynamic=%v", toggleGroupCodes[i], detail.BuildCode != nil)
		}
		d.Underline.Set(true)
		d.Regex.Set(true)
		d.Disabled.Set(true)
		d.BlockLast.Set(true)
		d.Reduced.Set(true)
		d.Reversed.Set(true)
		if got := s.toggleGroupSections(i).resolveCode(); got != want {
			t.Fatalf("%s compiled snippet changed after settings toggle", toggleGroupCodes[i])
		}
		s.locale = "en"
		if got := s.toggleGroupSections(i).resolveCode(); got != want {
			t.Fatalf("%s compiled snippet changed under English locale", toggleGroupCodes[i])
		}
		s.Close()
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
	family := new(toggleGroupFamily).ensure()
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
	for i := range toggleGroupIDs {
		fmt.Fprintf(&views, "if show == %t {\nui.Column().Children(func() {\n%s\n})\n}\n", i == 2, compiledExample(toggleGroupCodes[i]))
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
	code := compiledExample("ToggleGroup-03")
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

func sampleTextInk(img *image.RGBA, rect ui.Rect, bg style.Color) (ink style.Color, ratio float64, inkPixels int) {
	b := img.Bounds()
	minX := max(b.Min.X, int(rect.X))
	maxX := min(b.Max.X, int(math.Ceil(float64(rect.X+rect.W))))
	minY := max(b.Min.Y, int(rect.Y))
	maxY := min(b.Max.Y, int(math.Ceil(float64(rect.Y+rect.H))))
	bgRGBA := color.RGBA{R: bg.R, G: bg.G, B: bg.B, A: 255}
	ink = bg
	ratio = 1.0
	for y := minY; y < maxY; y++ {
		for x := minX; x < maxX; x++ {
			c := img.RGBAAt(x, y)
			if c == bgRGBA {
				continue
			}
			inkPixels++
			sc := style.RGB(c.R, c.G, c.B)
			if cr := theme.ContrastRatio(sc, bg); cr > ratio {
				ratio = cr
				ink = sc
			}
		}
	}
	return ink, ratio, inkPixels
}

func sampleRowBackdrop(t *testing.T, img *image.RGBA, snippet, loc ui.Rect) style.Color {
	t.Helper()
	if loc.X <= snippet.X+snippet.W+4 {
		t.Fatalf("unexpected row geometry for backdrop sample: snippet=%+v loc=%+v", snippet, loc)
	}
	midX := int((snippet.X + snippet.W + loc.X) / 2)
	midY := int(snippet.Y + snippet.H/2)
	c := img.RGBAAt(midX, midY)
	return style.RGB(c.R, c.G, c.B)
}

func colorsNear(a, b style.Color, tol int) bool {
	diff := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return diff(a.R, b.R) <= tol && diff(a.G, b.G) <= tol && diff(a.B, b.B) <= tol
}

func TestToggleGroupSearchUnmatchedSnippetContrastAbovePath(t *testing.T) {
	modes := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"oled", theme.AppearanceBlack},
	}
	for _, tc := range modes {
		t.Run(tc.name, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.selectAppearance(tc.mode)
			s.RestoreBrowserLocation("#components/ToggleGroup-02")
			tt := newGalleryTester(t, s.View, 1280, 960)
			tt.SetLocale("en")
			tt.Frame()

			findRect := func(text string) ui.Rect {
				t.Helper()
				r, ok := tt.Find(text)
				if !ok || r.W <= 0 || r.H <= 0 {
					t.Fatalf("%s: missing text rect %q: ok=%v rect=%+v", tc.name, text, ok, r)
				}
				return r
			}
			matchedSnippet := findRect(`tag := "v1.0"`)
			matchedLoc := findRect("release.go:14")
			unmatchedSnippet := findRect(`Tag := "V1.0"`)
			unmatchedLoc := findRect("Legacy.go:29")

			img := tt.Image()
			matchedBg := sampleRowBackdrop(t, img, matchedSnippet, matchedLoc)
			unmatchedBg := sampleRowBackdrop(t, img, unmatchedSnippet, unmatchedLoc)
			if matchedBg == unmatchedBg {
				t.Fatalf("%s: matched and unmatched rows share backdrop %+v", tc.name, matchedBg)
			}

			tok := theme.TokensFor(s.Appearance.Theme)
			assertInk := func(label string, img *image.RGBA, rect ui.Rect, bg, wantInk style.Color) (style.Color, float64) {
				t.Helper()
				wantRatio := theme.ContrastRatio(wantInk, bg)
				if wantRatio < theme.ContrastNormalText {
					t.Fatalf("%s %s: token %v on actual row backdrop %v has contrast %.2f < %.1f",
						tc.name, label, theme.FormatHex(wantInk), theme.FormatHex(bg), wantRatio, theme.ContrastNormalText)
				}
				gotInk, gotRatio, inkPixels := sampleTextInk(img, rect, bg)
				if inkPixels == 0 {
					t.Fatalf("%s %s: no painted text ink found in %+v against %v",
						tc.name, label, rect, theme.FormatHex(bg))
				}
				if gotRatio < theme.ContrastNormalText {
					t.Fatalf("%s %s: rendered peak ink %v on %v has contrast %.2f < %.1f (want token %v = %.2f)",
						tc.name, label, theme.FormatHex(gotInk), theme.FormatHex(bg), gotRatio, theme.ContrastNormalText, theme.FormatHex(wantInk), wantRatio)
				}
				if !colorsNear(gotInk, wantInk, 2) {
					t.Fatalf("%s %s: rendered peak ink %v does not match expected token %v on %v (got %.2f, want %.2f)",
						tc.name, label, theme.FormatHex(gotInk), theme.FormatHex(wantInk), theme.FormatHex(bg), gotRatio, wantRatio)
				}
				return gotInk, gotRatio
			}

			_, matchedSnippetCR := assertInk("matched-snippet", img, matchedSnippet, matchedBg, tok.Text.Primary)
			_, matchedLocCR := assertInk("matched-loc", img, matchedLoc, matchedBg, tok.Text.Tertiary)
			_, unmatchedSnippetCR := assertInk("unmatched-snippet", img, unmatchedSnippet, unmatchedBg, tok.Text.Tertiary)
			_, unmatchedLocCR := assertInk("unmatched-loc", img, unmatchedLoc, unmatchedBg, tok.Text.Muted)

			t.Logf("%s: matched(bg=%s snippet=%.2f loc=%.2f) unmatched(bg=%s snippet=%.2f loc=%.2f)",
				tc.name, theme.FormatHex(matchedBg), matchedSnippetCR, matchedLocCR,
				theme.FormatHex(unmatchedBg), unmatchedSnippetCR, unmatchedLocCR)

			if unmatchedSnippetCR <= unmatchedLocCR+0.5 {
				t.Fatalf("%s: unmatched snippet contrast (%.2f) not clearly above path (%.2f)",
					tc.name, unmatchedSnippetCR, unmatchedLocCR)
			}
			if matchedSnippetCR <= matchedLocCR+2.0 {
				t.Fatalf("%s: matched snippet contrast (%.2f) not clearly above matched path (%.2f)",
					tc.name, matchedSnippetCR, matchedLocCR)
			}
			if matchedSnippetCR <= unmatchedSnippetCR+2.0 {
				t.Fatalf("%s: matched snippet contrast (%.2f) not clearly stronger than unmatched snippet (%.2f)",
					tc.name, matchedSnippetCR, unmatchedSnippetCR)
			}

			// Turning off Match Case promotes Legacy.go:29 to matched colors while bundle.go:53 stays unmatched.
			mustClick(t, tt, toggleGroupCopy("en", "MatchCase"))
			if !tt.HasText("2 / 4") {
				t.Fatalf("%s: disabling Match Case did not update readout to 2 / 4", tc.name)
			}
			imgAfter := tt.Image()
			promotedSnippet := findRect(`Tag := "V1.0"`)
			promotedLoc := findRect("Legacy.go:29")
			stillSnippetAfter := findRect(`pkg := "app_v1.0_x64"`)
			stillLocAfter := findRect("bundle.go:53")
			promotedBg := sampleRowBackdrop(t, imgAfter, promotedSnippet, promotedLoc)
			stillBg := sampleRowBackdrop(t, imgAfter, stillSnippetAfter, stillLocAfter)
			if promotedBg != matchedBg {
				t.Fatalf("%s: promoted row backdrop = %v, want matched backdrop %v",
					tc.name, theme.FormatHex(promotedBg), theme.FormatHex(matchedBg))
			}
			if stillBg != unmatchedBg {
				t.Fatalf("%s: still-unmatched row backdrop = %v, want %v",
					tc.name, theme.FormatHex(stillBg), theme.FormatHex(unmatchedBg))
			}
			_, promotedSnippetCR := assertInk("promoted-snippet", imgAfter, promotedSnippet, promotedBg, tok.Text.Primary)
			_, promotedLocCR := assertInk("promoted-loc", imgAfter, promotedLoc, promotedBg, tok.Text.Tertiary)
			_, stillSnippetCR := assertInk("still-unmatched-snippet", imgAfter, stillSnippetAfter, stillBg, tok.Text.Tertiary)
			_, stillLocCR := assertInk("still-unmatched-loc", imgAfter, stillLocAfter, stillBg, tok.Text.Muted)
			if promotedSnippetCR <= stillSnippetCR+2.0 {
				t.Fatalf("%s: promoted snippet (%.2f) not clearly stronger than still-unmatched snippet (%.2f)",
					tc.name, promotedSnippetCR, stillSnippetCR)
			}
			if stillSnippetCR <= stillLocCR+0.5 {
				t.Fatalf("%s: still-unmatched snippet (%.2f) not clearly above path (%.2f)",
					tc.name, stillSnippetCR, stillLocCR)
			}
			t.Logf("%s after toggle: promoted(snippet=%.2f loc=%.2f) still-unmatched(snippet=%.2f loc=%.2f)",
				tc.name, promotedSnippetCR, promotedLocCR, stillSnippetCR, stillLocCR)
		})
	}
}
