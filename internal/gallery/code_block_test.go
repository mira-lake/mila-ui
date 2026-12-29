package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCodeBlockGalleryCatalogBoundsAndNativeRenders(t *testing.T) {
	for index, id := range codeBlockIDs {
		code := fmt.Sprintf("CodeBlock-%02d", index+1)
		entry, ok := LookupCatalogCode(code)
		if !ok || entry.key != id || entry.NavigationGroup != "阅读与开发" || entry.NavigationModule != "代码展示" {
			t.Fatalf("wrong code block registration: %+v", entry)
		}
		for _, width := range []int{390, 1440} {
			for _, dark := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%d/%t", code, width, dark), func(t *testing.T) {
					s := New()
					defer s.Close()
					s.ComponentsOnly, s.Dark = true, dark
					s.RestoreBrowserLocation("#components/" + code)
					tt := newGalleryTester(t, s.View, float32(width), 1000)
					if !tt.HasText(code) {
						t.Fatal("missing component identity")
					}
					_, options := s.CodeBlocks.Forms[index].presentation(index)
					body, ok := tt.AccessByRole(ui.RoleTextField, prop.ReadText(options.Title))
					if !ok || !body.ReadOnly || body.Bounds.W < 100 || body.Bounds.X < 0 || body.Bounds.X+body.Bounds.W > float32(width)+1 {
						t.Fatalf("unreachable native reader: %+v", body)
					}
					if dir := os.Getenv("MILA_CODE_BLOCK_EVIDENCE"); dir != "" {
						if err := os.MkdirAll(dir, 0755); err != nil {
							t.Fatal(err)
						}
						f, err := os.Create(filepath.Join(dir, fmt.Sprintf("%s-%d-dark-%t.png", code, width, dark)))
						if err != nil {
							t.Fatal(err)
						}
						err = png.Encode(f, tt.Image())
						f.Close()
						if err != nil {
							t.Fatal(err)
						}
					}
				})
			}
		}
	}
}

func TestCodeBlockGalleryOriginalCopyAndIndependentLanguages(t *testing.T) {
	family := codeBlockFamily{}
	d := family.form(3, false)
	tt := newGalleryTester(t, func() { renderCodeBlock(3, d) }, 500, 350)
	r := d.reader(3)
	r.Select(0, len(d.Source))
	tt.Frame()
	tt.Click("收起代码")
	tt.Click("复制原文")
	if tt.Clipboard() != d.Source || !strings.Contains(tt.Clipboard(), "9007199254740993") || r.SelectedSource() != d.Source {
		t.Fatal("collapse or full copy changed original CRLF, selection or JSON number")
	}
	if family.form(3, true).reader(3).Collapsed() {
		t.Fatal("detail changed module preview state")
	}
	d = family.form(4, false)
	tt = newGalleryTester(t, func() { renderCodeBlock(4, d) }, 500, 350)
	goReader := d.reader(4)
	goReader.Select(0, 7)
	goReader.SetWrap(true)
	d.Language.Set("typescript")
	tt.Frame()
	tsReader := d.reader(4)
	if tsReader == goReader || tsReader.Wrap() {
		t.Fatal("different original objects share reading state")
	}
	d.Language.Set("go")
	tt.Frame()
	if d.reader(4) != goReader || goReader.SelectedSource() != "package" || !goReader.Wrap() {
		t.Fatal("language return lost original reading state")
	}
}

func TestCodeBlockGalleryDisablesFindWhileCollapsed(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/CodeBlock-06")
	tt := newGalleryTester(t, s.View, 1280, 900)
	reader := s.CodeBlocks.Forms[5].reader(5)
	if err := tt.Click("收起代码"); err != nil {
		t.Fatal(err)
	}
	action, ok := tt.AccessByRole(ui.RoleButton, "查找代码")
	if !reader.Collapsed() || !ok || !action.Disabled {
		t.Fatal("collapsed code must expose Find as disabled")
	}
	if err := tt.Click("复制原文"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != reader.Source() {
		t.Fatal("collapsed code did not copy the original source")
	}
	if err := tt.Click("展开代码"); err != nil {
		t.Fatal(err)
	}
	if _, open := tt.Find("查找内容"); open {
		t.Fatal("expansion unexpectedly exposed an open find panel")
	}
	if err := tt.Click("查找代码"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("查找内容") {
		t.Fatal("Find did not focus the query after expansion")
	}
}

func TestCodeBlockGalleryUpdatesUsageAndHiddenReadingState(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	for _, d := range s.CodeBlocks.Forms {
		if d != nil {
			t.Fatal("unvisited family was constructed")
		}
	}
	s.RestoreBrowserLocation("#components/CodeBlock-08")
	tt := newGalleryTester(t, s.View, 1440, 1000)
	d := s.CodeBlocks.Forms[7]
	r := d.reader(7)
	r.Select(0, 7)
	tt.Frame()
	wantCode := compiledExample("CodeBlock-08")
	if detail := s.codeBlockSections(7); detail.BuildCode != nil || detail.resolveCode() != wantCode {
		t.Fatal("CodeBlock-08 expected static compiled example")
	}
	if err := tt.Click("追加一段"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(r.Source(), "value := 40") || r.SelectedSource() != "package" {
		t.Fatal("append lost original selection")
	}
	r.SetWrap(true)
	r.SetLineNumbers(true)
	tt.Frame()
	if !r.Wrap() || !r.LineNumbers() {
		t.Fatal("reader did not apply wrap and line number settings")
	}
	if detail := s.codeBlockSections(7); detail.BuildCode != nil || detail.resolveCode() != wantCode {
		t.Fatal("CodeBlock-08 compiled example drifted across settings")
	}
	s.RestoreBrowserLocation("#components/FileTree-02")
	tt.Frame()
	s.RestoreBrowserLocation("#components/CodeBlock-08")
	tt.Frame()
	if d != s.CodeBlocks.Forms[7] || r.SelectedSource() != "package" || d.Step.Get() != 1 {
		t.Fatal("navigation discarded original reader")
	}
	if s.CodeBlocks.Forms[8] != nil {
		t.Fatal("visiting another form constructed large content")
	}
}

func TestCodeBlockGalleryLargeNativeEnd(t *testing.T) {
	d := newCodeBlockDemo(8)
	tt := newGalleryTester(t, func() { renderCodeBlock(8, d) }, 620, 420)
	a, ok := tt.AccessByRole(ui.RoleTextField, "large.ts")
	if !ok {
		t.Fatal("missing native large reader")
	}
	tt.Press(ui.Point{X: a.Bounds.X + 80, Y: a.Bounds.Y + 20}, 0)
	tt.Release(ui.Point{X: a.Bounds.X + 80, Y: a.Bounds.Y + 20})
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Key(ui.Shift, ui.KeyHome)
	if !strings.Contains(d.reader(8).SelectedSource(), "item10000") {
		t.Fatal("native End did not reach final original line")
	}
	// Full copy still includes the document after reaching its last viewport.
	tt.Click("复制原文")
	tt.Key(0, ui.KeyTab)
	if strings.Count(d.reader(8).Source(), "\n") != 9999 {
		t.Fatal("large fixture was truncated")
	}
	if !strings.Contains(tt.Clipboard(), "item10000") {
		t.Fatal("full copy used viewport-only content")
	}
}

func TestCodeBlockGalleryLanguageSamples(t *testing.T) {
	for language := range codeBlockSamples {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/%t", language, dark), func(t *testing.T) {
				d := newCodeBlockDemo(4)
				d.Language.Set(language)
				tt := newGalleryTester(t, func() { c := ui.Current(); c.SetTheme(theme.Theme(dark)); renderCodeBlock(4, d) }, 620, 400)
				if err := tt.Click("复制原文"); err != nil {
					t.Fatal(err)
				}
				if tt.Clipboard() != codeBlockSamples[language] {
					t.Fatal("language sample changed original bytes")
				}
				if dir := os.Getenv("MILA_CODE_BLOCK_EVIDENCE"); dir != "" {
					f, err := os.Create(filepath.Join(dir, fmt.Sprintf("language-%s-dark-%t.png", language, dark)))
					if err != nil {
						t.Fatal(err)
					}
					err = png.Encode(f, tt.Image())
					f.Close()
					if err != nil {
						t.Fatal(err)
					}
				}
			})
		}
	}
}

func TestCodeBlockGalleryThemeSelectionUsesNativeSelect(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/CodeBlock-10")
	tt := newGalleryTester(t, s.View, 1440, 1100)
	d := s.CodeBlocks.Forms[9]
	reader := d.reader(9)
	reader.Select(0, 7)
	tt.Frame()
	if err := tt.Click("VS Code Classic"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Catppuccin"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("跟随应用"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("暗色代码"); err != nil {
		t.Fatal(err)
	}
	if d.Style.Get() != "catppuccin" || d.ColorMode.Get() != "dark" || reader.SelectedSource() != "package" {
		t.Fatal("native selection changed reading state or wrong palette")
	}
	if detail := s.codeBlockSections(9); detail.BuildCode != nil || detail.resolveCode() != compiledExample("CodeBlock-10") {
		t.Fatal("CodeBlock-10 expected static compiled example")
	}
	tt.Click("复制原文")
	if tt.Clipboard() != reader.Source() {
		t.Fatal("theme selection changed full original copy")
	}
}

func TestCodeBlockGallerySharedStylePickersAndUsage(t *testing.T) {
	styles := codeblock.CodeStyles()
	constants := []string{"Mila", "Classic", "Catppuccin", "GitHub", "TokyoNight", "Dracula"}
	if len(codeBlockStyles) != len(styles) || len(styles) != len(constants) {
		t.Fatal("Gallery style options and public styles differ in length")
	}
	for i, style := range styles {
		if codeBlockStyles[i].ID != string(style) {
			t.Fatalf("Gallery style %d = %s, want %s", i, codeBlockStyles[i].ID, style)
		}
	}
	for _, form := range []struct {
		code           string
		expectCompiled bool
		demo           func(*State) (*ui.Signal[string], func() documentDetail)
	}{
		{"CodeBlock-10", true, func(s *State) (*ui.Signal[string], func() documentDetail) {
			return s.CodeBlocks.Forms[9].Style, func() documentDetail { return s.codeBlockSections(9) }
		}},
		{"CodeEditor-09", true, func(s *State) (*ui.Signal[string], func() documentDetail) {
			return s.CodeEditors.Forms[7].Style, func() documentDetail { return s.codeEditorDetail(7) }
		}},
		{"DiffViewer-12", true, func(s *State) (*ui.Signal[string], func() documentDetail) {
			return s.DiffViewers.Forms[11].Style, func() documentDetail { return s.diffViewerSections(11) }
		}},
		{"MarkdownReader-09", false, func(s *State) (*ui.Signal[string], func() documentDetail) {
			return s.MarkdownReaders.Forms[8].Style, func() documentDetail { return s.markdownReaderSections(8) }
		}},
	} {
		t.Run(form.code, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + form.code)
			tt := newGalleryTester(t, s.View, 1440, 1100)
			if !tt.HasText(form.code) {
				t.Fatal("style form was not mounted")
			}
			selected, detailFn := form.demo(s)
			for i, option := range codeBlockStyles {
				if selected.Get() != option.ID {
					for _, current := range codeBlockStyles {
						if current.ID == selected.Get() {
							if err := tt.Click(current.Label); err != nil {
								t.Fatal(err)
							}
							break
						}
					}
					if err := tt.Click(option.Label); err != nil {
						t.Fatal(err)
					}
				}
				if selected.Get() != option.ID {
					t.Fatalf("picker selected %q, want %q", selected.Get(), option.ID)
				}
				detail := detailFn()
				snippet := detail.resolveCode()
				if form.expectCompiled || detail.BuildCode == nil {
					if detail.BuildCode != nil || snippet != compiledExample(form.code) {
						t.Fatalf("%s expected static compiled example after selecting %s", form.code, option.Label)
					}
				} else {
					want := "codeblock.CodeStyle" + constants[i]
					if !strings.Contains(snippet, want) {
						t.Fatalf("%s usage omitted %s", option.Label, want)
					}
				}
				source := "package usage\nfunc view() {\n" + snippet + "\n}"
				if _, err := parser.ParseFile(token.NewFileSet(), "usage.go", source, 0); err != nil {
					t.Errorf("%s usage is invalid Go syntax: %v", option.Label, err)
				}
			}
		})
	}
}

func TestCodeBlockGalleryComparisonKeepsIndependentReadersAndUsage(t *testing.T) {
	s := New()
	defer s.Close()
	d := s.CodeBlocks.form(10, false)
	tt := newGalleryTester(t, func() { renderCodeBlock(10, d) }, 620, 1000)
	first := d.comparisonReader("mila")
	second := d.comparisonReader("classic")
	first.Select(0, 7)
	tt.Frame()
	wantCode := compiledExample("CodeBlock-11")
	if !strings.Contains(wantCode, "[3]codeblock.State") {
		t.Fatal("CodeBlock-11 compiled example missing [3]codeblock.State")
	}
	tt.Click("收起代码")
	if !first.Collapsed() || second.Collapsed() {
		t.Fatal("one panel changed another reading object")
	}
	if detail := s.codeBlockSections(10); detail.BuildCode != nil || detail.resolveCode() != wantCode {
		t.Fatal("CodeBlock-11 expected static compiled example")
	}
	d.ColorMode.Set("dark")
	d.Language.Set("python")
	tt.Frame()
	d.Language.Set("go")
	tt.Frame()
	if first != d.comparisonReader("mila") || first.SelectedSource() != "package" || !first.Collapsed() {
		t.Fatal("language or mode switch discarded original panel state")
	}
	if second.Source() != first.Source() || second.Source() != codeBlockSamples["go"] {
		t.Fatal("comparison used different source snapshots")
	}
}

func TestCodeBlockLargeJumpUpperThirdAndMidLineButton(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/CodeBlock-09")
	tt := newGalleryTester(t, s.View, 1440, 1000)
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click(codeBlockCopy("en", "MidLine")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	r := s.CodeBlocks.Forms[8].reader(8)
	viewH := r.Editor().ViewportHeight()
	lineY := r.Editor().LineTop(4999) - r.Editor().ScrollY()
	if viewH <= 0 || lineY < viewH*0.20 || lineY > viewH*0.45 {
		t.Fatalf("Jump to line 5,000 landed at y=%v (viewH=%v), want upper third", lineY, viewH)
	}
	if len(r.Editor().LineBackgrounds) != 1 || r.Editor().LineBackgrounds[0].First != 4999 {
		t.Fatalf("Jump to line 5,000 did not trigger locate pulse: %+v", r.Editor().LineBackgrounds)
	}
	shot(t, tt, "codeblock-09-pulse")
}

func TestCodeBlockGalleryCollapseAnchorsTopEdge(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/CodeBlock-04")
	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.SetLocale("en")
	tt.Frame()

	collapseBefore, ok := tt.AccessByRole(ui.RoleButton, "Collapse code")
	if !ok {
		t.Fatal("missing collapse button")
	}
	copyBefore, ok := tt.AccessByRole(ui.RoleButton, "Copy original source")
	if !ok {
		t.Fatal("missing copy button")
	}

	if err := tt.Click("Collapse code"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	d := s.CodeBlocks.Forms[3]
	if !d.reader(3).Collapsed() {
		t.Fatal("CodeBlock-04 did not collapse")
	}
	expandAfter, ok := tt.AccessByRole(ui.RoleButton, "Expand code")
	if !ok {
		t.Fatal("missing expand button after collapse")
	}
	copyAfter, ok := tt.AccessByRole(ui.RoleButton, "Copy original source")
	if !ok {
		t.Fatal("missing copy button after collapse")
	}
	if math.Abs(float64(expandAfter.Bounds.Y-collapseBefore.Bounds.Y)) > 0.5 ||
		math.Abs(float64(copyAfter.Bounds.Y-copyBefore.Bounds.Y)) > 0.5 {
		t.Fatalf("collapse shifted header Y: toggle %.1f->%.1f, copy %.1f->%.1f",
			collapseBefore.Bounds.Y, expandAfter.Bounds.Y, copyBefore.Bounds.Y, copyAfter.Bounds.Y)
	}

	// Clicking the pre-collapse Copy position still hits Copy while collapsed.
	pt := ui.Point{X: copyBefore.Bounds.X + copyBefore.Bounds.W/2, Y: copyBefore.Bounds.Y + copyBefore.Bounds.H/2}
	tt.Press(pt, 0)
	tt.Release(pt)
	tt.Frame()
	if tt.Clipboard() != d.Source {
		t.Fatalf("clicking original copy coordinates missed: clipboard len=%d want %d", len(tt.Clipboard()), len(d.Source))
	}
}

func TestCodeBlockGalleryUnknownLanguageDisablesPickerBesideToggle(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/CodeBlock-05")
	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.SetLocale("en")
	tt.Frame()

	langLabel := codeBlockCopy("en", "Language")
	unknownLabel := codeBlockCopy("en", "Unknown")
	pickerBefore, ok := tt.AccessByRole(ui.RolePopUpButton, langLabel)
	if !ok || pickerBefore.Disabled {
		t.Fatalf("expected enabled language picker, got ok=%t disabled=%t", ok, pickerBefore.Disabled)
	}
	toggle, ok := tt.AccessByRole(ui.RoleCheckBox, unknownLabel)
	if !ok {
		t.Fatal("missing unknown language checkbox")
	}
	pickerCenterY := pickerBefore.Bounds.Y + pickerBefore.Bounds.H/2
	toggleCenterY := toggle.Bounds.Y + toggle.Bounds.H/2
	if math.Abs(float64(toggleCenterY-pickerCenterY)) > 8 || toggle.Bounds.X < pickerBefore.Bounds.X+pickerBefore.Bounds.W {
		t.Fatalf("unknown toggle not placed beside language picker: picker=%+v toggle=%+v", pickerBefore.Bounds, toggle.Bounds)
	}

	if err := tt.Click(unknownLabel); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	d := s.CodeBlocks.Forms[4]
	pickerAfter, ok := tt.AccessByRole(ui.RolePopUpButton, langLabel)
	if !d.Unknown.Get() || !ok || !pickerAfter.Disabled {
		t.Fatalf("language picker should be disabled while simulating unknown language: unknown=%t ok=%t disabled=%t",
			d.Unknown.Get(), ok, pickerAfter.Disabled)
	}
	if !tt.HasText(codeBlockCopy("en", "PlainFallback")) {
		t.Fatal("missing plain-text fallback explanation")
	}
	// Clicking the disabled picker must not open its popup or change the retained language.
	pt := ui.Point{X: pickerAfter.Bounds.X + pickerAfter.Bounds.W/2, Y: pickerAfter.Bounds.Y + pickerAfter.Bounds.H/2}
	tt.Press(pt, 0)
	tt.Release(pt)
	tt.Frame()
	if tt.HasText("typescript") || d.Language.Get() != "go" {
		t.Fatalf("disabled language picker opened or mutated language: %q", d.Language.Get())
	}

	if err := tt.Click(unknownLabel); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	pickerRestored, ok := tt.AccessByRole(ui.RolePopUpButton, langLabel)
	if !ok || pickerRestored.Disabled || d.Language.Get() != "go" {
		t.Fatalf("unchecking unknown did not re-enable language picker cleanly: ok=%t disabled=%t lang=%q",
			ok, pickerRestored.Disabled, d.Language.Get())
	}
}

func TestCodeBlockGalleryUpdatesKeepAppendActionStationary(t *testing.T) {
	for _, base := range []float32{14, 16} {
		t.Run(fmt.Sprint(base), func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, Typography: theme.TypographyOptions{BaseSize: base}}))
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/CodeBlock-08")
			tt := newGalleryTester(t, s.View, 1440, 900)
			tt.SetLocale("en")
			tt.Frame()

			appendLabel := codeBlockCopy("en", "Append")
			resetLabel := codeBlockCopy("en", "Reset")
			appendBefore, ok := tt.AccessByRole(ui.RoleButton, appendLabel)
			if !ok {
				t.Fatal("missing append button")
			}
			copyBefore, ok := tt.AccessByRole(ui.RoleButton, "Copy original source")
			if !ok {
				t.Fatal("missing copy button")
			}

			reader := s.CodeBlocks.Forms[7].reader(7)
			want := codeBlockUpdateStart
			for step := 1; step <= len(codeBlockUpdateParts); step++ {
				if err := tt.Click(appendLabel); err != nil {
					t.Fatalf("step %d click failed: %v", step, err)
				}
				tt.Frame()
				want += codeBlockUpdateParts[step-1]
				if reader.Source() != want {
					t.Fatalf("step %d has wrong source: %q", step, reader.Source())
				}
				appendNow, ok := tt.AccessByRole(ui.RoleButton, appendLabel)
				if !ok {
					t.Fatalf("step %d missing append button", step)
				}
				copyNow, ok := tt.AccessByRole(ui.RoleButton, "Copy original source")
				if !ok {
					t.Fatalf("step %d missing copy button", step)
				}
				if math.Abs(float64(appendNow.Bounds.Y-appendBefore.Bounds.Y)) > 0.5 ||
					math.Abs(float64(copyNow.Bounds.Y-copyBefore.Bounds.Y)) > 0.5 {
					t.Fatalf("step %d shifted geometry: append Y %.1f->%.1f, copy Y %.1f->%.1f",
						step, appendBefore.Bounds.Y, appendNow.Bounds.Y, copyBefore.Bounds.Y, copyNow.Bounds.Y)
				}
			}

			if err := tt.Click(resetLabel); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if reader.Source() != codeBlockUpdateStart {
				t.Fatal("reset did not restore the initial source")
			}
			appendReset, ok := tt.AccessByRole(ui.RoleButton, appendLabel)
			if !ok || math.Abs(float64(appendReset.Bounds.Y-appendBefore.Bounds.Y)) > 0.5 {
				t.Fatalf("reset shifted append button Y: %.1f->%.1f", appendBefore.Bounds.Y, appendReset.Bounds.Y)
			}
		})
	}
}

func TestCodeBlockGalleryThemeComparisonTwoColumnsOnDesktopAndStacksNarrow(t *testing.T) {
	t.Run("desktop-two-columns", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/CodeBlock-11")
		tt := newGalleryTester(t, s.View, 1440, 900)

		mila, ok1 := tt.Find("Mila")
		classic, ok2 := tt.Find("VS Code Classic")
		catppuccin, ok3 := tt.Find("Catppuccin")
		if !ok1 || !ok2 || !ok3 {
			t.Fatalf("missing comparison labels: mila=%t classic=%t catppuccin=%t", ok1, ok2, ok3)
		}
		if math.Abs(float64(classic.Y-mila.Y)) > 1 || classic.X <= mila.X+200 {
			t.Fatalf("desktop comparison should align Mila and VS Code Classic side by side on first frame: mila=%+v classic=%+v", mila, classic)
		}
		if math.Abs(float64(catppuccin.X-mila.X)) > 1 || catppuccin.Y <= mila.Y+200 {
			t.Fatalf("Catppuccin should start the second row aligned with column 1: mila=%+v catppuccin=%+v", mila, catppuccin)
		}
	})

	t.Run("narrow-stacks", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/CodeBlock-11")
		tt := newGalleryTester(t, s.View, 390, 1000)
		tt.SetLocale("en")
		tt.Frame()

		mila, ok1 := tt.Find("Mila")
		classic, ok2 := tt.Find("VS Code Classic")
		if !ok1 || !ok2 {
			t.Fatalf("missing narrow comparison labels: mila=%t classic=%t", ok1, ok2)
		}
		if math.Abs(float64(classic.X-mila.X)) > 1 || classic.Y <= mila.Y+200 {
			t.Fatalf("narrow comparison should stack vertically: mila=%+v classic=%+v", mila, classic)
		}
	})
}

func TestCodeBlockGalleryLanguageSettingsStayInPlace(t *testing.T) {
	for _, base := range []float32{theme.BaseSizeMin, 14, theme.BaseSizeMax} {
		t.Run(fmt.Sprint(base), func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: base}}))
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/CodeBlock-05")
			tt := newGalleryTester(t, s.View, 1440, 900)
			tt.SetLocale("en")
			tt.Frame()

			d := s.CodeBlocks.Forms[4]
			type targets struct{ picker, unknown, wrap, numbers, copyButton ui.AccessInfo }
			capture := func() targets {
				t.Helper()
				return targets{
					picker:     validationTarget(t, tt, ui.RolePopUpButton, codeBlockCopy("en", "Language")),
					unknown:    validationTarget(t, tt, ui.RoleCheckBox, codeBlockCopy("en", "Unknown")),
					wrap:       validationTarget(t, tt, ui.RoleCheckBox, codeBlockCopy("en", "Wrap")),
					numbers:    validationTarget(t, tt, ui.RoleCheckBox, codeBlockCopy("en", "Numbers")),
					copyButton: validationTarget(t, tt, ui.RoleButton, "Copy original source"),
				}
			}
			check := func(at targets) {
				t.Helper()
				checkValidationTargets(t, tt, at.picker, at.unknown, at.wrap, at.numbers, at.copyButton)
			}
			wide := capture()
			picker, unknown := wide.picker, wide.unknown
			goBody := validationTarget(t, tt, ui.RoleTextField, codeBlockFilename("go"))
			choose := func(at targets, language string) {
				t.Helper()
				tt.ClickAt(at.picker.Bounds.Center())
				settleGallery(t, tt, 60)
				clickNodeCenter(t, tt, ui.RoleListItem, language)
				settleGallery(t, tt, 60)
				if d.Language.Peek() != language || !tt.Focused(at.picker.Name) {
					t.Fatalf("select %s: got %s, picker focused=%t", language, d.Language.Peek(), tt.Focused(at.picker.Name))
				}
				check(at)
			}
			choose(wide, "python")
			python := d.reader(4)
			if body := validationTarget(t, tt, ui.RoleTextField, codeBlockFilename("python")); body.Bounds.H >= goBody.Bounds.H {
				t.Fatalf("short sample lost natural height: %v vs %v", body.Bounds, goBody.Bounds)
			}
			for _, on := range []bool{true, false} {
				tt.ClickAt(unknown.Bounds.Center())
				tt.Frame()
				field := validationTarget(t, tt, picker.Role, picker.Name)
				if !tt.Focused(unknown.Name) || d.Unknown.Peek() != on || field.Disabled != on || field.Value != "python" ||
					(python.Editor().Buffer.Language() == nil) != on || tt.HasText(codeBlockCopy("en", "PlainFallback")) != on {
					t.Fatalf("unknown=%t at %v: got %t, language=%q disabled=%t, toggle now at %v", on, unknown.Bounds, d.Unknown.Peek(), field.Value, field.Disabled, validationTarget(t, tt, unknown.Role, unknown.Name).Bounds)
				}
				check(wide)
			}
			enableReadingOptions := func(at targets) {
				t.Helper()
				tt.ClickAt(at.wrap.Bounds.Center())
				check(at)
				tt.ClickAt(at.numbers.Bounds.Center())
				check(at)
				if !d.reader(4).Wrap() || !d.reader(4).LineNumbers() {
					t.Fatal("wrap and line numbers should be on")
				}
			}
			enableReadingOptions(wide)
			choose(wide, "typescript")
			if d.reader(4).Wrap() || d.reader(4).LineNumbers() {
				t.Fatal("preferences escaped the Python reader")
			}
			tt.Resize(905, 900)
			tt.Frame()
			narrow := capture()
			ed := d.reader(4).Editor()
			unwrapped := ed.LineTop(ed.Buffer.LineCount())
			enableReadingOptions(narrow)
			if base == theme.BaseSizeMax {
				wrapped := ed.LineTop(ed.Buffer.LineCount())
				if wrapped <= unwrapped || wrapped <= ed.ViewportHeight() {
					t.Fatalf("expected wrapped overflow: height %g -> %g, viewport %g", unwrapped, wrapped, ed.ViewportHeight())
				}
				body := validationTarget(t, tt, ui.RoleTextField, codeBlockFilename("typescript"))
				before := ed.ScrollY()
				tt.Wheel(body.Bounds.Center(), 0, 1, true, 0)
				if ed.ScrollY() <= before {
					t.Fatal("wrapped sample did not scroll")
				}
				check(narrow)
			}
			choose(narrow, "python")
			if d.reader(4) != python || !python.Wrap() || !python.LineNumbers() {
				t.Fatal("lost Python reader preferences")
			}
			if !tt.Checked(narrow.wrap.Name) || !tt.Checked(narrow.numbers.Name) {
				t.Fatal("settings do not reflect the retained Python preferences")
			}
			tt.Key(0, ui.KeyEnter)
			tt.Key(0, ui.KeyEnd)
			settleGallery(t, tt, 60)
			if option := validationTarget(t, tt, ui.RoleListItem, codeBlockCopy("en", "Plain")); !option.Focused {
				t.Fatal("End did not focus plain text")
			}
			tt.Key(0, ui.KeyEnter)
			settleGallery(t, tt, 60)
			if d.Language.Peek() != "plain" || !tt.Focused(picker.Name) {
				t.Fatal("plain text was not selected or focus did not return to the picker")
			}
			check(narrow)
			tt.Resize(1440, 900)
			tt.Frame()
			check(wide)
			if d.reader(4).Editor().Buffer.Language() != nil {
				t.Fatal("plain text has a language")
			}
			tt.ClickAt(wide.copyButton.Bounds.Center())
			tt.Frame()
			if got := tt.Clipboard(); got != codeBlockSamples["plain"] || !tt.HasExactText("Original source copied") {
				t.Fatalf("plain copy = %q, receipt=%t", got, tt.HasExactText("Original source copied"))
			}
		})
	}
}

func TestCodeBlock10VisibleFieldLabelsAndColorMode(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/CodeBlock-10")
			tt := newGalleryTester(t, s.View, 1440, 900, reducedMotionTesterOptions)
			tt.SetLocale(locale)
			tt.Frame()

			for _, key := range []string{"Language", "Theme", "ColorMode"} {
				label := codeBlockCopy(locale, key)
				if !tt.HasExactText(label) {
					t.Fatalf("%s: missing visible caption text %q", locale, label)
				}
				caption, found := tt.Find(label)
				if !found || caption.H <= 0 || caption.W <= 0 {
					t.Fatalf("%s: missing visible field label %q", locale, label)
				}
				trigger, ok := tt.AccessByRole(ui.RolePopUpButton, label)
				if !ok {
					t.Fatalf("%s: missing picker %q", locale, label)
				}
				if caption.Y+caption.H > trigger.Bounds.Y+1 || trigger.Bounds.Y-(caption.Y+caption.H) > 20 {
					t.Fatalf("%s: label %q (%+v) is not directly above picker (%+v)", locale, label, caption, trigger.Bounds)
				}
			}

			// Verify independent code appearance selection remains functional.
			modeLabel := codeBlockCopy(locale, "ColorMode")
			modePicker := validationTarget(t, tt, ui.RolePopUpButton, modeLabel)
			tt.ClickAt(modePicker.Bounds.Center())
			lightItem := validationTarget(t, tt, ui.RoleListItem, codeBlockCopy(locale, "ModeLight"))
			tt.ClickAt(lightItem.Bounds.Center())
			if got := s.CodeBlocks.Forms[9].ColorMode.Peek(); got != "light" {
				t.Fatalf("%s: expected ColorMode=light, got %q", locale, got)
			}
		})
	}
}

func renderCodeBlock(index int, d *codeBlockDemo) {
	renderCodeBlockWithStyle(index, d, codeblock.CodeStyleAuto)
}
