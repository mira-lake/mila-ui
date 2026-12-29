package codeblock_test

import (
	"errors"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/prop"
	themeui "github.com/mira-lake/mila-ui/ui/theme"
)

func TestCodeBlockOriginalBytesAndSelectionMapping(t *testing.T) {
	for _, source := range []string{"", "a\nb\n", "\t中文  \r\nnext\nlast\r\n", "a\r\nb\r\nc", "a\rb\r\r\nc", "literal \\n and \\t  "} {
		t.Run(fmt.Sprintf("%q", source), func(t *testing.T) {
			var st codeblock.State
			st.SetSource(source)
			st.Select(0, len(source))
			if st.Source() != source || st.SelectedSource() != source {
				t.Fatalf("original bytes changed: %q / %q", st.Source(), st.SelectedSource())
			}
			for offset := 0; offset <= len(source); offset++ {
				// A CRLF is one atomic displayed newline.
				if offset > 0 && offset < len(source) && source[offset-1] == '\r' && source[offset] == '\n' {
					continue
				}
				if got := st.RawOffset(st.ViewOffset(offset)); got != offset {
					t.Fatalf("byte mapping %d became %d", offset, got)
				}
			}
		})
	}
	var st codeblock.State
	st.SetSource("first\r\n中文\nlast")
	st.Select(7, 13)
	if st.SelectedSource() != "中文" {
		t.Fatalf("Unicode selection moved: %q", st.SelectedSource())
	}
	st.Editor().SetSelections(editor.Selection{Anchor: 0, Head: 6}, editor.Selection{Anchor: 17, Head: 14})
	if got := st.SelectedSource(); got != "first\r\n\nast" {
		t.Fatalf("disjoint original selections changed: %q", got)
	}
}

func clickCodeBody(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleTextField, label)
	if !ok {
		t.Fatalf("missing native code field %q", label)
	}
	pt := ui.Point{X: a.Bounds.X + 60, Y: a.Bounds.Y + 12}
	tt.PressButton(pt, 0, 1)
	tt.ReleaseButton(pt, 0)
}

func findBarPanel(tt *ui.Tester) (ui.AccessInfo, bool) {
	if p, ok := tt.AccessByRole(ui.RoleGroup, "Find in code"); ok {
		return p, true
	}
	if p, ok := tt.AccessByRole(ui.RoleGroup, "查找代码"); ok {
		return p, true
	}
	if p, ok := tt.AccessByRole(ui.RoleGroup, "Find"); ok {
		return p, true
	}
	return tt.AccessByRole(ui.RoleGroup, "查找")
}

func hasAccessButton(tt *ui.Tester, label string) bool {
	_, ok := tt.AccessByRole(ui.RoleButton, label)
	return ok
}

func TestCodeBlockReadonlyAndOriginalClipboard(t *testing.T) {
	var st codeblock.State
	initial := "\tpackage sample  \r\n\n// 中文\r\n"
	sourceSig := ui.NewSignal(initial)
	tt := testkit.New(t, func() {
		codeblock.CodeBlock(&st, sourceSig, codeblock.Options{Title: prop.Str("sample.go"), Language: prop.Str("go"), Copy: true})
	}, testkit.WithSize(480, 300))
	clickCodeBody(t, tt.Tester, "sample.go")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("overwrite")
	tt.Key(0, ui.KeyBackspace)
	tt.Key(ui.Ctrl, ui.KeyX)
	if st.Source() != initial || st.Editor().Buffer.String() != strings.ReplaceAll(initial, "\r\n", "\n") {
		t.Fatal("read-only code accepted an edit")
	}
	st.Select(0, len(initial))
	tt.Frame()
	if err := tt.Click("复制原文"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != initial || st.SelectedSource() != initial || !hasAccessButton(tt.Tester, "已复制原文") {
		t.Fatal("copy changed bytes, selection or its feedback")
	}
	sourceSig.Set(initial + "// new snapshot\n")
	tt.Frame()
	if hasAccessButton(tt.Tester, "已复制原文") {
		t.Fatal("new source inherited old copy confirmation")
	}
	if err := tt.Click("复制原文"); err != nil {
		t.Fatal(err)
	}
	// Collapse the selection then blur the focused read-only editor so its
	// caret-blink timer does not mask the copy receipt timer settlement check.
	tt.Key(0, ui.KeyEscape)
	codeField, ok := tt.AccessByRole(ui.RoleTextField, "sample.go")
	if !ok {
		t.Fatal("missing sample.go code field")
	}
	tt.ClickAt(ui.Point{X: codeField.Bounds.X + codeField.Bounds.W - 4, Y: codeField.Bounds.Y + codeField.Bounds.H + 20})
	tt.Advance(3 * time.Second)
	if hasAccessButton(tt.Tester, "已复制原文") || tt.MotionPending() {
		t.Fatalf("copy feedback did not settle: anim=%t req=%t timers=%d", tt.Animating(), tt.FrameRequested(), tt.Timers())
	}
}

func TestCodeBlockPresentationKeepsNativeReadingState(t *testing.T) {
	var st codeblock.State
	source := strings.Repeat("// A long original line stays readable without editing it.\n", 300)
	hiddenHeader := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.DynamicOn(hiddenHeader.Get, func(hide bool) {
			codeblock.CodeBlock(&st, source, codeblock.Options{
				Title:       prop.Str("sample.go"),
				Language:    prop.Str("go"),
				Copy:        true,
				Collapsible: true,
				HideHeader:  hide,
				Height:      160,
			})
		})
	}, testkit.WithSize(480, 400))
	st.Select(10, 30)
	tt.Frame()
	st.Editor().SetScrollY(1000)
	tt.Frame()
	selected, buffer := st.SelectedSource(), st.Editor().Buffer
	if err := tt.Click("收起代码"); err != nil {
		t.Fatal(err)
	}
	if !st.Collapsed() || st.SelectedSource() != selected {
		t.Fatal("collapse discarded native selection")
	}
	if _, ok := tt.AccessByRole(ui.RoleTextField, "sample.go"); ok {
		t.Fatal("collapsed code remains exposed")
	}
	saveCodeBlockRender(t, tt.Tester, "collapsed")
	if err := tt.Click("复制原文"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != source {
		t.Fatal("collapsed copy used an excerpt")
	}
	if err := tt.Click("展开代码"); err != nil {
		t.Fatal(err)
	}
	st.SetWrap(true)
	st.SetLineNumbers(true)
	tt.SetMode(themeui.AppearanceDark)
	tt.Frame()
	hiddenHeader.Set(true)
	tt.Frame()
	if st.SelectedSource() != selected || st.Editor().Buffer != buffer || st.Editor().ScrollY() <= 0 {
		t.Fatalf("presentation changed selection=%q expected=%q sameBuffer=%t scroll=%v", st.SelectedSource(), selected, st.Editor().Buffer == buffer, st.Editor().ScrollY())
	}
	saveCodeBlockRender(t, tt.Tester, "reading-state-dark-wrap")
}

func TestCodeBlockSnapshotsKeepPositionWithoutDocumentUndo(t *testing.T) {
	var st codeblock.State
	source := ui.NewSignal(strings.Repeat("// original\r\n", 200))
	tt := testkit.New(t, func() {
		codeblock.CodeBlock(&st, source, codeblock.Options{Height: 160})
	}, testkit.WithSize(400, 250))
	st.Select(3, 22)
	tt.Frame()
	st.Editor().SetScrollY(800)
	tt.Frame()
	selected := st.SelectedSource()
	cur := source.Peek()
	for i := range 100 {
		cur += fmt.Sprintf("// appended %d\r\n", i)
		st.SetSource(cur)
	}
	source.Set(cur)
	tt.Frame()
	if st.SelectedSource() != selected || st.Editor().ScrollY() <= 0 || st.Editor().Buffer.CanUndo() {
		t.Fatalf("snapshot selection=%q expected=%q scroll=%v undo=%t", st.SelectedSource(), selected, st.Editor().ScrollY(), st.Editor().Buffer.CanUndo())
	}
	source.Set("")
	tt.Frame()
	if st.Source() != "" || st.SelectedSource() != "" || st.Editor().Buffer.Len() != 0 {
		t.Fatal("successful empty snapshot kept old code")
	}
}

func TestCodeBlockFollowsOutputUntilReading(t *testing.T) {
	for _, ending := range []string{"\r\n", "\r"} {
		t.Run(fmt.Sprintf("%q", ending), func(t *testing.T) {
			var st codeblock.State
			st.SetWrap(true)
			source := ui.NewSignal("")
			tt := testkit.New(t, func() {
				codeblock.CodeBlock(&st, source, codeblock.Options{
					Title: prop.Str("Output"), Compact: true, Controls: true, Copy: true, MaxHeight: 140, FollowOutput: prop.True,
				})
			}, testkit.WithSize(360, 320))
			tt.SetLocale("en")
			nearEnd := func() bool {
				ed := st.Editor()
				return ed.LineTop(ed.Buffer.LineCount())-ed.ViewportHeight()-ed.ScrollY() <= 1
			}
			for i := range 35 {
				source.Set(source.Peek() + fmt.Sprintf("line %02d\r\n", i))
				tt.Frame()
			}
			if !nearEnd() || st.Editor().ScrollY() < 100 {
				t.Fatalf("output stopped following at %v", st.Editor().ScrollY())
			}
			st.Editor().SetScrollY(80)
			tt.Frame()
			source.Set(source.Peek() + "new output\n")
			tt.Frame()
			if st.Editor().ScrollY() != 80 {
				t.Fatalf("reading position moved to %v", st.Editor().ScrollY())
			}
			cur := source.Peek()
			start := strings.Index(cur, "line 05")
			st.Select(start, start+7)
			tt.Frame()
			scroll := st.Editor().ScrollY()
			source.Set("earlier line" + ending + cur + "last receipt line\n")
			tt.Frame()
			if got := st.SelectedSource(); got != "line 05" || st.Editor().ScrollY() <= scroll {
				t.Fatalf("completion displaced selected line: %q, scroll %v -> %v", got, scroll, st.Editor().ScrollY())
			}
			if err := tt.Click("Latest output · Output"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			source.Set(source.Peek() + "last\n")
			tt.Frame()
			if !nearEnd() || st.SelectedSource() != "" || st.Source() != source.Peek() {
				t.Fatalf("reader failed to resume at %v", st.Editor().ScrollY())
			}
			// A selection at the bottom still pauses the next append.
			cur = source.Peek()
			start = strings.Index(cur, "last")
			st.Select(start, start+4)
			tt.Frame()
			source.Set(cur + strings.Repeat("more\n", 20))
			tt.Frame()
			if nearEnd() || st.SelectedSource() != "last" {
				t.Fatal("selection failed to suspend follow")
			}
		})
	}
}

func TestCodeBlockLanguageAndSharedTheme(t *testing.T) {
	var st codeblock.State
	language := ui.NewSignal("go")
	tt := testkit.New(t, func() {
		codeblock.CodeBlock(&st, "package sample\n", codeblock.Options{Language: language.Get})
	}, testkit.WithSize(320, 220))
	buffer := st.Editor().Buffer
	st.Select(0, 7)
	firstTheme := st.Editor().Theme
	tt.Frame()
	if st.Editor().Theme != firstTheme {
		t.Fatal("unchanged theme was reconstructed")
	}
	language.Set("unknown-language")
	tt.Frame()
	if st.Editor().Buffer.Language() != nil || st.SelectedSource() != "package" {
		t.Fatal("unknown language guessed a lexer or changed selection")
	}
	language.Set("tsx")
	tt.SetMode(themeui.AppearanceDark)
	tt.Frame()
	if st.Editor().Buffer != buffer || st.Editor().Buffer.Language() != editor.LanguageNamed("typescript") || st.Editor().Theme.Background != themeui.TokensFor(themeui.Theme(true)).Surface.Inset || st.Editor().Theme == firstTheme {
		t.Fatal("language/theme change replaced code or failed to update palette")
	}
}

func TestCodeBlockNarrowToolbarAndNativeFind(t *testing.T) {
	for _, width := range []float32{240, 280, 390, 720} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			var st codeblock.State
			title := "a-very-long-original-file-name-that-does-not-fit.tsx"
			tt := testkit.New(t, func() {
				codeblock.CodeBlock(&st, "const a = 1;\nreturn a;\nreturn a + 1;\n", codeblock.Options{
					Title: prop.Str(title), Language: prop.Str("typescript"), Height: 220, Copy: true, Collapsible: true, Controls: true,
				})
			}, testkit.WithSize(width, 320))
			for _, label := range []string{"查找代码", "自动换行", "显示行号", "复制原文", "收起代码"} {
				a, ok := tt.AccessByRole(ui.RoleButton, label)
				if !ok || a.Bounds.W != 24 || a.Bounds.H != 24 || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > width {
					t.Fatalf("unreachable toolbar action %q: %+v", label, a)
				}
			}
			if err := tt.Click("查找代码"); err != nil {
				t.Fatal(err)
			}
			query, ok := tt.Find("查找内容")
			if !ok || query.W < 20 || query.H != 28 || query.X < 0 || query.X+query.W > width {
				t.Fatalf("native find field exceeds code width: %+v", query)
			}
			saveCodeBlockRender(t, tt.Tester, fmt.Sprintf("find-%g", width))
			tt.Type("return")
			if count, _ := st.Editor().FindMatches(); count != 2 {
				t.Fatalf("native query did not find both matches: %d", count)
			}
			saveCodeBlockRender(t, tt.Tester, fmt.Sprintf("find-results-%g", width))
			if err := tt.Click("下一个匹配"); err != nil {
				t.Fatal(err)
			}
			if st.SelectedSource() != "return" {
				t.Fatal("native match navigation did not select original text")
			}
			tt.Key(0, ui.KeyEscape)
			if _, open := tt.Find("查找内容"); open {
				t.Fatal("Escape did not close native find")
			}
			if err := tt.Click("查找代码"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("查找代码"); err != nil {
				t.Fatal(err)
			}
			if _, open := tt.Find("查找内容"); open {
				t.Fatal("second toolbar click did not close native find")
			}
		})
	}
}

func BenchmarkCodeBlockReading(b *testing.B) {
	for _, lines := range []int{100, 10000} {
		b.Run(fmt.Sprint(lines), func(b *testing.B) {
			var st codeblock.State
			source := strings.Repeat("const value = 42; // original code\n", lines)
			tt := testkit.New(b, func() {
				codeblock.CodeBlock(&st, source, codeblock.Options{Language: prop.Str("typescript"), Height: 260, Copy: true})
			}, testkit.WithSize(600, 340))
			tt.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
			}
		})
	}
}

func saveCodeBlockRender(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if dir := os.Getenv("MILA_CODE_BLOCK_EVIDENCE"); dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(f, tt.Image())
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestCodeBlockPaletteContrast(t *testing.T) {
	for _, dark := range []bool{false, true} {
		edTheme := codeblock.CodeTheme(themeui.Theme(dark))
		for kind, tokStyle := range edTheme.Tokens {
			if tokStyle.Color.A == 255 && codeBlockTestContrast(tokStyle.Color, edTheme.Background) < 4.5 {
				t.Errorf("dark=%t token=%d contrast=%v", dark, kind, codeBlockTestContrast(tokStyle.Color, edTheme.Background))
			}
		}
	}
}

func codeBlockTestContrast(a, b s.Color) float64 {
	x, y := themeui.RelativeLuminance(a), themeui.RelativeLuminance(b)
	return (max(x, y) + .05) / (min(x, y) + .05)
}

func TestCodeBlockExplicitRevealAfterSnapshot(t *testing.T) {
	var st codeblock.State
	source := ui.NewSignal(strings.Repeat("// original\n", 500))
	tt := testkit.New(t, func() {
		codeblock.CodeBlock(&st, source, codeblock.Options{Height: 160})
	}, testkit.WithSize(400, 250))
	st.Select(0, 10)
	tt.Frame()
	next := source.Peek() + "// appended\n"
	st.SetSource(next)
	source.Set(next)
	st.ScrollTo(450)
	tt.Frame()
	if st.Editor().ScrollY() < 1000 {
		t.Fatal("snapshot restoration overrode explicit reveal")
	}
	next = source.Peek() + "// another\n"
	st.SetSource(next)
	source.Set(next)
	st.Select(0, 5)
	tt.Frame()
	if st.Editor().ScrollY() > 100 {
		t.Fatal("snapshot restoration overrode explicit selection")
	}
}

func TestCodeBlockFindUsesNativeQueryPolicy(t *testing.T) {
	var st codeblock.State
	source := "const a = 1;\nreturn a;\n"
	tt := testkit.New(t, func() {
		codeblock.CodeBlock(&st, source, codeblock.Options{Controls: true, Height: 180})
	}, testkit.WithSize(400, 260))
	st.Select(0, len(source))
	tt.Frame()
	if err := tt.Click("查找代码"); err != nil {
		t.Fatal(err)
	}
	if count, _ := st.Editor().FindMatches(); count != 0 {
		t.Fatal("multiline selection was copied into a single-line find query")
	}
	tt.Type("return")
	if count, _ := st.Editor().FindMatches(); count != 1 {
		t.Fatal("native find query did not take focus")
	}
}

func TestCodeBlockCollapsedCopyUsesCurrentSnapshot(t *testing.T) {
	var st codeblock.State
	st.SetCollapsed(true)
	source := ui.NewSignal("old\r\n")
	tt := testkit.New(t, func() {
		codeblock.CodeBlock(&st, source, codeblock.Options{Title: prop.Str("source"), Copy: true, Collapsible: true})
	}, testkit.WithSize(420, 240))
	for _, snapshot := range []string{"old\r\n", "\t中文  \r\n9007199254740993\n", ""} {
		source.Set(snapshot)
		tt.Frame()
		if hasAccessButton(tt.Tester, "已复制原文") {
			t.Fatal("replacement inherited a previous copy confirmation")
		}
		st.Select(0, min(1, len(snapshot)))
		selected := st.SelectedSource()
		tt.SetClipboard("previous")
		tt.FailClipboard(errors.New("write refused"))
		if err := tt.Click("复制原文"); err != nil {
			t.Fatal(err)
		}
		if tt.Clipboard() != "previous" || hasAccessButton(tt.Tester, "已复制原文") || !hasAccessButton(tt.Tester, "复制失败") {
			t.Fatalf("refused collapsed copy: clipboard %q, texts %q", tt.Clipboard(), tt.Texts())
		}
		tt.FailClipboard(nil)
		if err := tt.Click("复制失败"); err != nil {
			t.Fatal(err)
		}
		if st.SelectedSource() != selected || !st.Collapsed() {
			t.Fatal("copy or retry changed the collapsed selection")
		}
		if tt.Clipboard() != snapshot || !hasAccessButton(tt.Tester, "已复制原文") {
			t.Fatalf("collapsed copy did not export the current full source: %q", tt.Clipboard())
		}
		if _, ok := tt.AccessByRole(ui.RoleTextField, "source"); ok {
			t.Fatal("collapsed copy exposed the native body")
		}
	}
	tt.Advance(3 * time.Second)
	if hasAccessButton(tt.Tester, "已复制原文") || tt.MotionPending() {
		t.Fatal("collapsed empty-source copy feedback did not settle")
	}
}

func TestCompactBlockSizesShortAndLongContent(t *testing.T) {
	var st codeblock.State
	source := ui.NewSignal("ok")
	tt := testkit.New(t, func() {
		codeblock.CodeBlock(&st, source, codeblock.Options{Compact: true, Controls: true, Title: prop.Str("Result"), MaxHeight: 140})
	}, testkit.WithSize(360, 360))
	body, ok := tt.AccessByRole(ui.RoleTextField, "Result")
	if !ok || body.Bounds.H < 19 || body.Bounds.H > 40 {
		t.Fatalf("single-line compact viewport: %v", body.Bounds)
	}
	atRest := body.Bounds.H
	if err := tt.Click("查找代码 · Result"); err != nil {
		t.Fatal(err)
	}
	panel, found := tt.Find("下一个匹配")
	body, ok = tt.AccessByRole(ui.RoleTextField, "Result")
	if !ok || !found || panel.Y+panel.H > body.Bounds.Y+body.Bounds.H {
		t.Fatalf("find controls clipped in a single-line reader: %v in %v", panel, body.Bounds)
	}
	tt.Type("ok")
	if n, _ := st.Editor().FindMatches(); n != 1 {
		t.Fatalf("short result has %d matches", n)
	}
	tt.Key(0, ui.KeyEscape)
	body, _ = tt.AccessByRole(ui.RoleTextField, "Result")
	if body.Bounds.H != atRest {
		t.Fatal("short result kept the find panel space after dismissal")
	}
	source.Set(strings.Repeat("result\n", 100))
	tt.Frame()
	body, ok = tt.AccessByRole(ui.RoleTextField, "Result")
	if !ok || body.Bounds.H != 140 {
		t.Fatalf("long compact viewport: %v", body.Bounds)
	}
}

func TestCompactBlockChoicesKeepReadingFocus(t *testing.T) {
	var st codeblock.State
	tt := testkit.New(t, func() {
		codeblock.CodeBlock(&st, "sample", codeblock.Options{Compact: true, Controls: true, Title: prop.Str("Result")})
	}, testkit.WithSize(360, 160))
	body, ok := tt.AccessByRole(ui.RoleTextField, "Result")
	if !ok {
		t.Fatal("missing reader")
	}
	tt.ClickAt(ui.Point{X: body.Bounds.X + body.Bounds.W/2, Y: body.Bounds.Y + body.Bounds.H/2})
	readerFocused := func() bool {
		body, _ := tt.AccessByRole(ui.RoleTextField, "Result")
		return body.Focused
	}
	if !readerFocused() {
		t.Fatal("expected the reader to have focus")
	}
	for _, label := range []string{"自动换行 · Result", "显示行号 · Result"} {
		choice, ok := tt.AccessByRole(ui.RoleCheckBox, label)
		if !ok || choice.Checked || !choice.Focusable {
			t.Fatalf("%s: expected an unchecked, focusable checkbox, got %+v", label, choice)
		}
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		choice, _ = tt.AccessByRole(ui.RoleCheckBox, label)
		if !choice.Checked || !readerFocused() {
			t.Fatalf("%s: checked=%t, reader focused=%t", label, choice.Checked, readerFocused())
		}
	}
	if !st.Wrap() || !st.LineNumbers() {
		t.Fatalf("wrap=%t, line numbers=%t", st.Wrap(), st.LineNumbers())
	}
}

func TestEmbeddedBlockSizesContentAndKeepsStandardButtonRoles(t *testing.T) {
	var st codeblock.State
	source := "go test ./tests/export"
	tt := testkit.New(t, func() {
		codeblock.CodeBlock(&st, source, codeblock.Options{Embedded: true, Controls: true, Copy: true, Title: prop.Str("Input"), Language: prop.Str("sh"), MaxHeight: 160})
	}, testkit.WithSize(360, 360))
	body, ok := tt.AccessByRole(ui.RoleTextField, "Input")
	if !ok || body.Bounds.H < 19 || body.Bounds.H > 40 {
		t.Fatalf("single-line embedded viewport: %v", body.Bounds)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "显示行号"); !ok {
		t.Fatal("embedded block should retain standard button role for line numbers")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "自动换行"); !ok {
		t.Fatal("embedded block should retain standard button role for wrap")
	}
	if err := tt.Click("查找代码"); err != nil {
		t.Fatal(err)
	}
	panel, found := tt.Find("下一个匹配")
	body, ok = tt.AccessByRole(ui.RoleTextField, "Input")
	if !ok || !found || panel.Y+panel.H > body.Bounds.Y+body.Bounds.H {
		t.Fatalf("find controls clipped in embedded reader: %v in %v", panel, body.Bounds)
	}
}

func TestEmbeddedCodeBlockDiffHunkAndOLEDAdaptiveBorder(t *testing.T) {
	var st codeblock.State
	diff := "@@ -1,2 +1,2 @@\n-old\n+new\n"
	oled := ui.DarkTheme()
	oled.Background = s.RGB(0, 0, 0)
	oled.Surface = s.RGB(0, 0, 0)
	oled.Border = s.RGB(120, 120, 120)
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(oled)
		ui.Column().Style(s.Size(s.Fill), s.Background(oled.Background), s.Padding(12)).Children(func() {
			codeblock.CodeBlock(&st, diff, codeblock.Options{
				Embedded: true, Controls: true, Copy: true, Title: prop.Str("patch.diff"), Language: prop.Str("diff"), MaxHeight: 160,
			})
		})
	}, testkit.WithSize(400, 220), testkit.WithoutTheme())
	// Managed diff theme should tint @@ hunk headers (TokenKeyword) cool blue rather than red.
	hunkColor := st.Editor().Theme.Tokens[editor.TokenKeyword].Color
	if hunkColor.B <= hunkColor.R {
		t.Fatalf("diff @@ hunk color should be cool blue, got %v", hunkColor)
	}
	// Unfocused read-only CodeBlock suppresses stray MatchingBracket outline (alpha 0, non-zero sentinel).
	if st.Editor().Theme.MatchingBracket.A != 0 || st.Editor().Theme.MatchingBracket == (s.Color{}) {
		t.Fatalf("unfocused read-only MatchingBracket should be transparent sentinel, got %v", st.Editor().Theme.MatchingBracket)
	}
	// Pointer identity stays stable across unchanged frames.
	firstSyntax := st.Editor().Theme
	tt.Frame()
	if st.Editor().Theme != firstSyntax {
		t.Fatal("derived diff/unfocused syntax theme was rebuilt on unchanged frame")
	}
	// Embedded block on pure-black OLED canvas must paint a visible outer hairline.
	img := tt.Image()
	bg := img.RGBAAt(2, 2)
	if img.RGBAAt(200, 12) == bg {
		t.Fatal("embedded CodeBlock lost its adaptive hairline border on pure-black OLED background")
	}
}

func TestCodeBlockHeaderTooltipOnlyWhenTruncated(t *testing.T) {
	title := ui.NewSignal("main.go")
	lang := ui.NewSignal("Go")
	width := ui.NewSignal(float32(560))
	st := &codeblock.State{}
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20), s.Dynamic(func() s.Attr { return s.Width(width.Get()) })).Children(func() {
			codeblock.CodeBlock(st, "package main\nfunc main() {}\n", codeblock.Options{
				Title:    title.Get,
				Language: lang.Get,
			})
		})
	}, testkit.WithSize(640, 240))
	tt.SetLocale("en")
	tt.Frame()

	hoverTip := func(target string) (ui.AccessInfo, bool) {
		r, ok := tt.Find(target)
		if !ok {
			t.Fatalf("missing CodeBlock header text %q", target)
		}
		tt.MoveTo(r.Center())
		tt.Advance(time.Second)
		return tt.AccessByRole(ui.RoleTooltip, "")
	}

	if tip, ok := hoverTip("main.go"); ok {
		t.Fatalf("untruncated CodeBlock title showed tooltip: %+v", tip)
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	if tip, ok := hoverTip("Go"); ok {
		t.Fatalf("untruncated CodeBlock language showed tooltip: %+v", tip)
	}

	tt.MoveTo(ui.Point{X: 2, Y: 2})
	longTitle := "internal/gallery/very-long-code-block-title-example.go"
	longLang := "ExtremelyLongCustomLanguageName"
	title.Set(longTitle)
	lang.Set(longLang)
	width.Set(240)
	tt.Frame()

	if tip, ok := hoverTip(longTitle); !ok || tip.Name != longTitle {
		t.Fatalf("truncated CodeBlock title missing tooltip: ok=%t tip=%+v", ok, tip)
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	if tip, ok := hoverTip(longLang); !ok || tip.Name != longLang {
		t.Fatalf("truncated CodeBlock language missing tooltip: ok=%t tip=%+v", ok, tip)
	}
}

func TestCodeBlockHiddenTitleTooltipLeavesEscapeToDialog(t *testing.T) {
	const longTitle = "internal/services/compact-collapsible-very-long-code-block-title.go"
	title := ui.NewSignal(longTitle)
	open := ui.NewSignal(true)
	var state codeblock.State
	tt := testkit.New(t, func() {
		ui.Dialog(open, func(panel ui.Element) {
			panel.Style(s.Width(200)).Children(func() {
				ui.Button("Before")
				codeblock.CodeBlock(&state, "package main", codeblock.Options{
					Title: title.Get, Compact: true, Collapsible: true,
				})
			})
		})
	}, testkit.WithSize(680, 360))
	tt.SetLocale("en")
	tt.Frame()
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	if err := tt.Focus("Before"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	checkTip := func(want string) {
		t.Helper()
		tt.Frame()
		tt.Frame()
		if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok != (want != "") || tip.Name != want {
			t.Fatalf("keyboard tooltip=%q visible=%t want %q", tip.Name, ok, want)
		}
	}
	checkTip(longTitle)
	title.Set("another/" + longTitle)
	checkTip(title.Peek())
	title.Set("a.go")
	checkTip("")
	if !tt.Focused("a.go") {
		t.Fatal("title lost focus")
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("hidden tooltip consumed first Escape above dialog")
	}
}

func TestCodeBlockCompactCollapsibleHeaderShowsTruncatedTooltip(t *testing.T) {
	longTitle := "internal/services/compact-collapsible-very-long-code-block-title.go"
	width := ui.NewSignal(float32(180))
	st := &codeblock.State{}
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20), s.Dynamic(func() s.Attr { return s.Width(width.Get()) })).Children(func() {
			codeblock.CodeBlock(st, "package main\nfunc main() {}\n", codeblock.Options{
				Title:       prop.Str(longTitle),
				Compact:     true,
				Collapsible: true,
			})
		})
	}, testkit.WithSize(680, 240))
	tt.SetLocale("en")
	tt.Frame()

	btn, ok := tt.AccessByRole(ui.RoleDisclosure, longTitle)
	if !ok {
		t.Fatalf("missing compact collapsible disclosure button for %q", longTitle)
	}
	tt.MoveTo(btn.Bounds.Center())
	tt.Advance(time.Second)
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok || tip.Name != longTitle {
		t.Fatalf("truncated compact collapsible title missing tooltip: ok=%t tip=%+v", ok, tip)
	}

	tt.ClickAt(btn.Bounds.Center())
	if !st.Collapsed() {
		t.Fatal("click on truncated title did not collapse")
	}
	tt.ClickAt(btn.Bounds.Center())
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.MoveTo(btn.Bounds.Center())
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("missing tooltip before widening")
	}
	// Widening without moving pointer hides the tooltip once the title fits.
	width.Set(600)
	tt.Frame()
	tt.Frame()
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatalf("compact collapsible tooltip stayed visible after widening: %+v", tip)
	}

	// Clicking the disclosure button still toggles collapsed state cleanly.
	tt.ClickAt(btn.Bounds.Center())
	tt.Frame()
	if !st.Collapsed() {
		t.Fatal("compact collapsible disclosure button failed to toggle collapse")
	}
}

func TestCodeBlockHeaderFocusTransfer(t *testing.T) {
	var st codeblock.State
	h := testkit.New(t, func() {
		codeblock.CodeBlock(&st, strings.Repeat("line\n", 100), codeblock.Options{
			Label: prop.Str("Output"), Controls: true, Collapsible: true,
			FollowOutput: prop.True, Height: 160,
		})
	}, testkit.WithSize(540, 340))
	h.SetLocale("en")
	h.MustFocus("Output")
	h.MustClick("Collapse code")
	if !h.Focused("Expand code") {
		t.Error("collapse lost editor focus")
	}
	h.MustClick("Expand code")
	st.Editor().SetScrollY(30)
	h.SettleFrames(3)
	h.MustFocus("Latest output")
	h.Key(0, ui.KeyEnter)
	h.Frame()
	if !h.Focused("Output") {
		t.Error("jump lost toolbar focus")
	}
}

func TestCodeBlockCollapseFocus(t *testing.T) {
	for _, target := range []string{"find bar", "find button", "latest", "compact latest"} {
		t.Run(target, func(t *testing.T) {
			var st codeblock.State
			h := testkit.New(t, func() {
				codeblock.CodeBlock(&st, strings.Repeat("line\n", 100), codeblock.Options{
					Label: prop.Str("Output"), Controls: true, Collapsible: true, FollowOutput: prop.True, Height: 240, Compact: target == "compact latest",
				})
			}, testkit.WithSize(640, 400))
			h.SetLocale("en")
			switch target {
			case "find bar":
				h.MustClick("Find in code")
				h.Frame()
				if _, ok := findBarPanel(h.Tester); !ok {
					t.Fatal("missing find bar")
				}
			case "find button":
				h.MustFocus("Find in code")
			default:
				st.Editor().SetScrollY(30)
				h.SettleFrames(3)
			}
			h.MustClick("Collapse code")
			if strings.HasSuffix(target, "latest") {
				h.MustFocus("Latest output")
				h.Key(0, ui.KeyEnter)
				h.Frame()
			}
			if !st.Collapsed() || !h.Focused("Expand code") {
				t.Error("collapsed header lost focus")
			}
		})
	}
}
