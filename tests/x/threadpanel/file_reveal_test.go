package threadpanel_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func makeRevealLines(count int) string {
	var b strings.Builder
	for i := 1; i <= count; i++ {
		if i == 75 {
			b.WriteString("// 你好 target line 75\n")
		} else {
			fmt.Fprintf(&b, "line %03d content value\n", i)
		}
	}
	return b.String()
}

func assertNeutralColor(t *testing.T, col s.Color) {
	t.Helper()
	if col.A == 0 {
		t.Fatalf("expected visible highlight alpha > 0, got %+v", col)
	}
	lo := min(col.R, min(col.G, col.B))
	hi := max(col.R, max(col.G, col.B))
	if hi-lo > 12 {
		t.Fatalf("expected neutral gray highlight, got chromatic color %+v", col)
	}
}

func TestFilesPanelAndFileViewRevealLocationColumnRangeAndFocus(t *testing.T) {
	content := makeRevealLines(120)
	// Line 75 is "// 你好 target line 75":
	// 1-based rune columns: 1='/', 2='/', 3=' ', 4='你'(byte 3), 5='好'(byte 6), 6=' '(byte 9).
	wantPos := editor.Pos{Line: 74, Col: 9}

	for _, entry := range []string{"files_panel", "file_view"} {
		t.Run(entry, func(t *testing.T) {
			loc := &threadpanel.FileLocation{Line: 75, Column: 6, EndLine: 77}
			var externalBtn ui.Element

			var codeState *editor.State
			var triggerReveal func(doc *threadpanel.FileDocument)
			var tt *ui.Tester

			if entry == "files_panel" {
				state := &threadpanel.FilesState{}
				t.Cleanup(state.Reset)
				codeState = &state.Code
				dataSig := ui.NewSignal(&threadpanel.FilesData{
					Tree: sampleFilesTree(),
					Document: &threadpanel.FileDocument{
						Path:     "src/main.go",
						Revision: "r1",
						Content:  content,
					},
				})
				triggerReveal = func(doc *threadpanel.FileDocument) {
					dataSig.Set(&threadpanel.FilesData{
						Tree:     sampleFilesTree(),
						Document: doc,
					})
				}
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
				tt = panelTester(t, func() {
					ui.Current().SetTheme(app.Theme)
					ui.Column().Style(s.Size(s.Fill)).Children(func() {
						externalBtn = button.Button("External", button.Options{}).Key("ext-btn")
						threadpanel.FilesPanel(state, dataSig, threadpanel.FilesOptions{Width: 760}).Key("files-panel")
					})
				}, 760, 540)
			} else {
				state := &threadpanel.FileViewState{}
				t.Cleanup(state.Reset)
				codeState = &state.Code
				docSig := ui.NewSignal(&threadpanel.FileDocument{
					Path:     "src/main.go",
					Revision: "r1",
					Content:  content,
				})
				triggerReveal = func(doc *threadpanel.FileDocument) {
					docSig.Set(doc)
				}
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
				tt = panelTester(t, func() {
					ui.Current().SetTheme(app.Theme)
					ui.Column().Style(s.Size(s.Fill)).Children(func() {
						externalBtn = button.Button("External", button.Options{}).Key("ext-btn")
						threadpanel.FileView(state, docSig, threadpanel.FileViewOptions{}).Key("file-view")
					})
				}, 760, 540)
			}

			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			// Focus external button before reveal; reveal must not steal focus.
			externalBtn.Focus(ui.FocusOptions{})
			tt.Frame()
			if !externalBtn.Focused() {
				t.Fatal("expected external button to hold focus before reveal")
			}

			triggerReveal(&threadpanel.FileDocument{
				Path:     "src/main.go",
				Revision: "r1",
				Content:  content,
				Reveal:   loc,
			})
			tt.Frame()
			tt.Frame()

			if got := codeState.CursorPos(); got != wantPos {
				t.Fatalf("CursorPos() = %+v, want %+v", got, wantPos)
			}
			firstVis, lastVis := codeState.VisibleLines()
			if firstVis > 74 || lastVis < 74 {
				t.Fatalf("target line 74 not in visible range [%d, %d]", firstVis, lastVis)
			}
			if codeState.ScrollY() <= 0 {
				t.Fatalf("expected positive ScrollY after jumping to line 75, got %v", codeState.ScrollY())
			}
			if !externalBtn.Focused() {
				t.Fatal("reveal stole focus from external control")
			}
			if len(codeState.LineBackgrounds) != 1 {
				t.Fatalf("len(LineBackgrounds) = %d, want 1", len(codeState.LineBackgrounds))
			}
			bg := codeState.LineBackgrounds[0]
			if bg.First != 74 || bg.Last != 76 {
				t.Fatalf("LineBackground range = [%d, %d], want [74, 76]", bg.First, bg.Last)
			}
			assertNeutralColor(t, bg.Color)
			peakAlpha := bg.Color.A

			// Hold phase (~260ms): alpha stays at peak.
			tt.Advance(200 * time.Millisecond)
			tt.Frame()
			if len(codeState.LineBackgrounds) != 1 || codeState.LineBackgrounds[0].Color.A != peakAlpha {
				t.Fatalf("expected steady hold at 200ms (alpha=%d), got %+v", peakAlpha, codeState.LineBackgrounds)
			}

			// Fade phase (~600ms): alpha strictly decreased.
			tt.Advance(400 * time.Millisecond)
			tt.Frame()
			if len(codeState.LineBackgrounds) != 1 {
				t.Fatalf("expected active fading highlight at 600ms, got %+v", codeState.LineBackgrounds)
			}
			midAlpha := codeState.LineBackgrounds[0].Color.A
			if midAlpha == 0 || midAlpha >= peakAlpha {
				t.Fatalf("expected faded alpha in (0, %d) at 600ms, got %d", peakAlpha, midAlpha)
			}

			// Past ~0.9s total: highlight cleared completely with no permanent animation.
			tt.Advance(400 * time.Millisecond)
			tt.Frame()
			if len(codeState.LineBackgrounds) != 0 {
				t.Fatalf("expected LineBackgrounds cleared after ~0.9s, got %+v", codeState.LineBackgrounds)
			}
			tt.Advance(2 * time.Second)
			tt.Frame()
			if len(codeState.LineBackgrounds) != 0 {
				t.Fatalf("expected LineBackgrounds to remain empty, got %+v", codeState.LineBackgrounds)
			}

			// Column 0 defaults to line start; EndLine > lineCount clamps safely to last line.
			locTail := &threadpanel.FileLocation{Line: 119, Column: 0, EndLine: 250}
			triggerReveal(&threadpanel.FileDocument{
				Path:     "src/main.go",
				Revision: "r1",
				Content:  content,
				Reveal:   locTail,
			})
			tt.Frame()
			tt.Frame()
			if got := codeState.CursorPos(); got != (editor.Pos{Line: 118, Col: 0}) {
				t.Fatalf("tail reveal CursorPos() = %+v, want {Line:118 Col:0}", got)
			}
			if len(codeState.LineBackgrounds) != 1 {
				t.Fatalf("expected 1 tail highlight, got %+v", codeState.LineBackgrounds)
			}
			if bg := codeState.LineBackgrounds[0]; bg.First != 118 || bg.Last != codeState.Buffer.LineCount()-1 {
				t.Fatalf("clamped range = [%d, %d], want [118, %d]", bg.First, bg.Last, codeState.Buffer.LineCount()-1)
			}
		})
	}
}

func TestRevealReducedMotionAndMidFadeConvergence(t *testing.T) {
	content := makeRevealLines(100)

	for _, entry := range []string{"files_panel", "file_view"} {
		t.Run(entry+"/static_reduced", func(t *testing.T) {
			loc := &threadpanel.FileLocation{Line: 60}
			var codeState *editor.State
			var tt *ui.Tester
			if entry == "files_panel" {
				state := &threadpanel.FilesState{}
				t.Cleanup(state.Reset)
				codeState = &state.Code
				dataSig := ui.NewSignal(&threadpanel.FilesData{
					Document: &threadpanel.FileDocument{Path: "a.go", Revision: "r1", Content: content, Reveal: loc},
				})
				tt = panelTester(t, func() {
					threadpanel.FilesPanel(state, dataSig, threadpanel.FilesOptions{Width: 700})
				}, 700, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			} else {
				state := &threadpanel.FileViewState{}
				t.Cleanup(state.Reset)
				codeState = &state.Code
				docSig := ui.NewSignal(&threadpanel.FileDocument{Path: "a.go", Revision: "r1", Content: content, Reveal: loc})
				tt = panelTester(t, func() {
					threadpanel.FileView(state, docSig, threadpanel.FileViewOptions{})
				}, 700, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			}
			tt.Frame()
			tt.Frame()

			if got := codeState.CursorPos(); got.Line != 59 {
				t.Fatalf("reduced motion must still jump to line 60, got %+v", got)
			}
			if len(codeState.LineBackgrounds) != 1 {
				t.Fatalf("expected static reduced-motion hint initially, got %+v", codeState.LineBackgrounds)
			}
			staticAlpha := codeState.LineBackgrounds[0].Color.A
			tt.Advance(200 * time.Millisecond)
			tt.Frame()
			if len(codeState.LineBackgrounds) != 1 || codeState.LineBackgrounds[0].Color.A != staticAlpha {
				t.Fatalf("expected static hint without intermediate fade, got %+v", codeState.LineBackgrounds)
			}
			tt.Advance(350 * time.Millisecond)
			tt.Frame()
			if len(codeState.LineBackgrounds) != 0 {
				t.Fatalf("expected static reduced-motion hint removed after hold, got %+v", codeState.LineBackgrounds)
			}
		})

		t.Run(entry+"/mid_fade_enable_reduced", func(t *testing.T) {
			policySig := ui.NewSignal(motion.Policy{ReduceMotion: false})
			loc := &threadpanel.FileLocation{Line: 55}
			var codeState *editor.State
			var tt *ui.Tester
			if entry == "files_panel" {
				state := &threadpanel.FilesState{}
				t.Cleanup(state.Reset)
				codeState = &state.Code
				dataSig := ui.NewSignal(&threadpanel.FilesData{
					Document: &threadpanel.FileDocument{Path: "a.go", Revision: "r1", Content: content, Reveal: loc},
				})
				tt = panelTester(t, func() {
					motion.Adopt(policySig)
					threadpanel.FilesPanel(state, dataSig, threadpanel.FilesOptions{Width: 700})
				}, 700, 480)
			} else {
				state := &threadpanel.FileViewState{}
				t.Cleanup(state.Reset)
				codeState = &state.Code
				docSig := ui.NewSignal(&threadpanel.FileDocument{Path: "a.go", Revision: "r1", Content: content, Reveal: loc})
				tt = panelTester(t, func() {
					motion.Adopt(policySig)
					threadpanel.FileView(state, docSig, threadpanel.FileViewOptions{})
				}, 700, 480)
			}
			tt.Frame()
			tt.Frame()
			if len(codeState.LineBackgrounds) != 1 {
				t.Fatalf("expected highlight active before toggling ReduceMotion")
			}
			policySig.Set(motion.Policy{ReduceMotion: true})
			tt.Frame()
			if len(codeState.LineBackgrounds) != 0 {
				t.Fatalf("expected mid-fade highlight to converge immediately on ReduceMotion, got %+v", codeState.LineBackgrounds)
			}
		})
	}
}

func TestRevealNoReplayOnSamePointerRefreshAndRemount(t *testing.T) {
	content := makeRevealLines(120)

	for _, entry := range []string{"files_panel", "file_view_retained", "file_view_plain"} {
		t.Run(entry, func(t *testing.T) {
			loc1 := &threadpanel.FileLocation{Line: 80}
			show := ui.NewSignal(true)
			var codeState *editor.State
			var setDoc func(*threadpanel.FileDocument)
			var tt *ui.Tester

			if entry == "files_panel" {
				state := &threadpanel.FilesState{}
				t.Cleanup(state.Reset)
				codeState = &state.Code
				dataSig := ui.NewSignal(&threadpanel.FilesData{
					Document: &threadpanel.FileDocument{Path: "a.go", Revision: "r1", Content: content, Reveal: loc1},
				})
				setDoc = func(doc *threadpanel.FileDocument) {
					dataSig.Set(&threadpanel.FilesData{Document: doc})
				}
				tt = panelTester(t, func() {
					ui.Show(show.Get, func() {
						threadpanel.FilesPanel(state, dataSig, threadpanel.FilesOptions{Width: 700})
					})
				}, 700, 480)
			} else {
				state := &threadpanel.FileViewState{}
				t.Cleanup(state.Reset)
				codeState = &state.Code
				retain := entry == "file_view_retained"
				docSig := ui.NewSignal(&threadpanel.FileDocument{Path: "a.go", Revision: "r1", Content: content, Reveal: loc1})
				setDoc = docSig.Set
				tt = panelTester(t, func() {
					ui.Show(show.Get, func() {
						threadpanel.FileView(state, docSig, threadpanel.FileViewOptions{RetainOnUnmount: retain})
					})
				}, 700, 480)
			}

			tt.Frame()
			tt.Frame()
			if codeState.CursorPos().Line != 79 {
				t.Fatalf("expected initial jump to line 80, got %+v", codeState.CursorPos())
			}

			// Let highlight finish, then manually scroll back to top and move caret to line 1.
			tt.Advance(1 * time.Second)
			tt.Frame()
			codeState.GoTo(editor.Pos{Line: 0, Col: 0})
			codeState.SetScrollY(0)
			tt.Frame()
			if codeState.ScrollY() != 0 || codeState.CursorPos().Line != 0 {
				t.Fatalf("manual scroll setup failed: scrollY=%v pos=%+v", codeState.ScrollY(), codeState.CursorPos())
			}

			// Ordinary document refresh keeps the SAME pointer: must NOT replay jump or highlight.
			setDoc(&threadpanel.FileDocument{Path: "a.go", Revision: "r1", Content: content, Reveal: loc1})
			tt.Frame()
			tt.Frame()
			if codeState.ScrollY() != 0 || codeState.CursorPos().Line != 0 {
				t.Fatalf("same Reveal pointer interrupted manual scroll: scrollY=%v pos=%+v", codeState.ScrollY(), codeState.CursorPos())
			}
			if len(codeState.LineBackgrounds) != 0 {
				t.Fatalf("same Reveal pointer replayed highlight: %+v", codeState.LineBackgrounds)
			}

			// Unmount and remount with SAME pointer: must NOT replay highlight or jump.
			show.Set(false)
			tt.Frame()
			show.Set(true)
			tt.Frame()
			tt.Frame()
			if len(codeState.LineBackgrounds) != 0 {
				t.Fatalf("remount with same Reveal pointer replayed highlight: %+v", codeState.LineBackgrounds)
			}
			if codeState.CursorPos().Line != 0 {
				t.Fatalf("remount with same Reveal pointer re-jumped caret: %+v", codeState.CursorPos())
			}

			// Explicit repeat click on the SAME line with a NEW pointer MUST jump and highlight again.
			loc2 := &threadpanel.FileLocation{Line: 80}
			setDoc(&threadpanel.FileDocument{Path: "a.go", Revision: "r1", Content: content, Reveal: loc2})
			tt.Frame()
			tt.Frame()
			if codeState.CursorPos().Line != 79 || codeState.ScrollY() <= 0 {
				t.Fatalf("new Reveal pointer on same line did not re-jump: pos=%+v scrollY=%v", codeState.CursorPos(), codeState.ScrollY())
			}
			if len(codeState.LineBackgrounds) != 1 || codeState.LineBackgrounds[0].First != 79 {
				t.Fatalf("new Reveal pointer did not trigger highlight: %+v", codeState.LineBackgrounds)
			}
			// An unrelated new revision can replace the buffer during the hold.
			setDoc(&threadpanel.FileDocument{Path: "a.go", Revision: "r2", Content: "replacement", Reveal: loc2})
			tt.Frame()
			if len(codeState.LineBackgrounds) != 0 {
				t.Fatal("old highlight survived buffer replacement")
			}
		})
	}
}

func TestRevealLoadingGuardErrorsOutOfBoundsRapidSwitchAndPathChange(t *testing.T) {
	content := makeRevealLines(100)
	shortContent := "one\ntwo\nthree\n"

	for _, entry := range []string{"files_panel", "file_view"} {
		t.Run(entry, func(t *testing.T) {
			var codeState *editor.State
			var setDoc func(*threadpanel.FileDocument)
			var tt *ui.Tester

			if entry == "files_panel" {
				state := &threadpanel.FilesState{}
				t.Cleanup(state.Reset)
				codeState = &state.Code
				dataSig := ui.NewSignal(&threadpanel.FilesData{
					Document: &threadpanel.FileDocument{Path: "a.go", Revision: "r1", Content: shortContent},
				})
				setDoc = func(doc *threadpanel.FileDocument) {
					dataSig.Set(&threadpanel.FilesData{Document: doc})
				}
				tt = panelTester(t, func() {
					threadpanel.FilesPanel(state, dataSig, threadpanel.FilesOptions{Width: 700})
				}, 700, 480)
			} else {
				state := &threadpanel.FileViewState{}
				t.Cleanup(state.Reset)
				codeState = &state.Code
				docSig := ui.NewSignal(&threadpanel.FileDocument{Path: "a.go", Revision: "r1", Content: shortContent})
				setDoc = docSig.Set
				tt = panelTester(t, func() {
					threadpanel.FileView(state, docSig, threadpanel.FileViewOptions{})
				}, 700, 480)
			}
			tt.Frame()
			tt.Frame()

			// 1. Loading a new file with Reveal waits for loaded content without jumping old file.
			locTarget := &threadpanel.FileLocation{Line: 70}
			setDoc(&threadpanel.FileDocument{Path: "b.go", Loading: true, Reveal: locTarget})
			tt.Frame()
			if len(codeState.LineBackgrounds) != 0 {
				t.Fatalf("unexpected highlight while loading: %+v", codeState.LineBackgrounds)
			}

			// Loading finishes on b.go with the same Reveal pointer -> jumps now.
			setDoc(&threadpanel.FileDocument{Path: "b.go", Revision: "r1", Content: content, Reveal: locTarget})
			tt.Frame()
			tt.Frame()
			if codeState.CursorPos().Line != 69 {
				t.Fatalf("expected jump after loading finished, got %+v", codeState.CursorPos())
			}
			if len(codeState.LineBackgrounds) != 1 || codeState.LineBackgrounds[0].First != 69 {
				t.Fatalf("expected highlight after loading finished, got %+v", codeState.LineBackgrounds)
			}

			// 2. Rapid target switching never stacks LineBackgrounds.
			setDoc(&threadpanel.FileDocument{Path: "b.go", Revision: "r1", Content: content, Reveal: &threadpanel.FileLocation{Line: 20}})
			tt.Frame()
			tt.Advance(100 * time.Millisecond)
			tt.Frame()
			setDoc(&threadpanel.FileDocument{Path: "b.go", Revision: "r1", Content: content, Reveal: &threadpanel.FileLocation{Line: 88, EndLine: 90}})
			tt.Frame()
			tt.Frame()
			if codeState.CursorPos().Line != 87 {
				t.Fatalf("rapid switch did not land on line 88, got %+v", codeState.CursorPos())
			}
			if len(codeState.LineBackgrounds) != 1 || codeState.LineBackgrounds[0].First != 87 || codeState.LineBackgrounds[0].Last != 89 {
				t.Fatalf("rapid switch stacked or mis-targeted backgrounds: %+v", codeState.LineBackgrounds)
			}

			// 3. Switching path immediately clears active highlight so it never leaks to the next file.
			setDoc(&threadpanel.FileDocument{Path: "c.go", Revision: "r1", Content: shortContent})
			tt.Frame()
			tt.Frame()
			if len(codeState.LineBackgrounds) != 0 {
				t.Fatalf("highlight leaked across path switch: %+v", codeState.LineBackgrounds)
			}

			// 4. Out-of-bounds lines (0, -2, 999) never move caret or highlight.
			codeState.GoTo(editor.Pos{Line: 1, Col: 0})
			tt.Frame()
			for _, bad := range []threadpanel.FileLocation{{Line: 0}, {Line: -2}, {Line: 999}} {
				loc := bad
				setDoc(&threadpanel.FileDocument{Path: "c.go", Revision: "r1", Content: shortContent, Reveal: &loc})
				tt.Frame()
				if codeState.CursorPos().Line != 1 {
					t.Fatalf("out-of-bounds %+v moved caret to %+v", loc, codeState.CursorPos())
				}
				if len(codeState.LineBackgrounds) != 0 {
					t.Fatalf("out-of-bounds %+v applied highlight %+v", loc, codeState.LineBackgrounds)
				}
			}

			// 5. Loading cancelled before ready (Reveal cleared to nil) never jumps.
			setDoc(&threadpanel.FileDocument{Path: "d.go", Loading: true, Reveal: &threadpanel.FileLocation{Line: 50}})
			tt.Frame()
			setDoc(&threadpanel.FileDocument{Path: "d.go", Revision: "r1", Content: content, Reveal: nil})
			tt.Frame()
			tt.Frame()
			if codeState.CursorPos().Line != 0 || len(codeState.LineBackgrounds) != 0 {
				t.Fatalf("cancelled loading reveal jumped or highlighted: pos=%+v bgs=%+v", codeState.CursorPos(), codeState.LineBackgrounds)
			}

			// 6. Error, TooLarge, Binary, and source-less Image never locate or highlight.
			for _, badDoc := range []*threadpanel.FileDocument{
				{Path: "e.go", Error: "disk error", Content: content, Reveal: &threadpanel.FileLocation{Line: 10}},
				{Path: "big.go", TooLarge: true, Content: content, Reveal: &threadpanel.FileLocation{Line: 10}},
				{Path: "blob.bin", Binary: true, Content: content, Reveal: &threadpanel.FileLocation{Line: 10}},
				{Path: "photo.png", Image: icons.Image(), Reveal: &threadpanel.FileLocation{Line: 1}},
			} {
				setDoc(badDoc)
				tt.Frame()
				if len(codeState.LineBackgrounds) != 0 {
					t.Fatalf("non-text/error doc %s left highlight: %+v", badDoc.Path, codeState.LineBackgrounds)
				}
			}
		})
	}
}

func TestRevealMarkdownAndHTMLPreviewWithoutPollutingPrefs(t *testing.T) {
	mdContent := makeRevealLines(80)
	htmlContent := "<html>\n<body>\n" + makeRevealLines(60) + "</body>\n</html>\n"

	for _, entry := range []string{"files_panel", "file_view"} {
		t.Run(entry+"/markdown", func(t *testing.T) {
			prefs := threadpanel.FilesPrefs{}
			prefsChanges := 0
			var mdState *markdowneditor.State
			var setDoc func(*threadpanel.FileDocument)
			var tt *ui.Tester

			if entry == "files_panel" {
				state := &threadpanel.FilesState{}
				t.Cleanup(state.Reset)
				mdState = &state.Markdown
				dataSig := ui.NewSignal(&threadpanel.FilesData{
					Document: &threadpanel.FileDocument{Path: "docs/a.md", Revision: "r1", Content: mdContent},
				})
				setDoc = func(doc *threadpanel.FileDocument) {
					dataSig.Set(&threadpanel.FilesData{Document: doc})
				}
				tt = panelTester(t, func() {
					threadpanel.FilesPanel(state, dataSig, threadpanel.FilesOptions{
						Width:         760,
						Prefs:         &prefs,
						OnPrefsChange: func(threadpanel.FilesPrefs) { prefsChanges++ },
					})
				}, 760, 520)
			} else {
				state := &threadpanel.FileViewState{}
				t.Cleanup(state.Reset)
				mdState = &state.Markdown
				docSig := ui.NewSignal(&threadpanel.FileDocument{Path: "docs/a.md", Revision: "r1", Content: mdContent})
				setDoc = docSig.Set
				tt = panelTester(t, func() {
					threadpanel.FileView(state, docSig, threadpanel.FileViewOptions{
						Prefs:         &prefs,
						OnPrefsChange: func(threadpanel.FilesPrefs) { prefsChanges++ },
					})
				}, 760, 520)
			}

			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()
			if mdState.Mode() != markdowneditor.ModeRich {
				t.Fatalf("expected Markdown to start in ModeRich, got %v", mdState.Mode())
			}

			// Out-of-bounds reveal must NOT switch Markdown out of ModeRich.
			setDoc(&threadpanel.FileDocument{Path: "docs/a.md", Revision: "r1", Content: mdContent, Reveal: &threadpanel.FileLocation{Line: 999}})
			tt.Frame()
			if mdState.Mode() != markdowneditor.ModeRich {
				t.Fatalf("out-of-bounds reveal switched Markdown mode to %v", mdState.Mode())
			}

			// Valid reveal switches Markdown to ModeSource, positions caret, and highlights.
			loc := &threadpanel.FileLocation{Line: 50, Column: 3, EndLine: 52}
			setDoc(&threadpanel.FileDocument{Path: "docs/a.md", Revision: "r1", Content: mdContent, Reveal: loc})
			tt.Frame()
			tt.Frame()
			if mdState.Mode() != markdowneditor.ModeSource {
				t.Fatalf("expected Reveal to switch Markdown to ModeSource, got %v", mdState.Mode())
			}
			src := mdState.SourceState()
			if got := src.CursorPos(); got != (editor.Pos{Line: 49, Col: 2}) {
				t.Fatalf("Markdown SourceState CursorPos() = %+v, want {Line:49 Col:2}", got)
			}
			if len(src.LineBackgrounds) != 1 || src.LineBackgrounds[0].First != 49 || src.LineBackgrounds[0].Last != 51 {
				t.Fatalf("Markdown highlight = %+v, want [49, 51]", src.LineBackgrounds)
			}
			if prefsChanges != 0 || prefs.DisablePreview {
				t.Fatalf("Markdown reveal mutated prefs: changes=%d DisablePreview=%v", prefsChanges, prefs.DisablePreview)
			}

			// User manually switches back to ModeRich -> clears highlight, and same Reveal pointer does NOT bounce back.
			mdState.SetMode(markdowneditor.ModeRich)
			tt.Frame()
			if len(src.LineBackgrounds) != 0 {
				t.Fatalf("switching Markdown back to ModeRich left highlight: %+v", src.LineBackgrounds)
			}
			setDoc(&threadpanel.FileDocument{Path: "docs/a.md", Revision: "r1", Content: mdContent, Reveal: loc})
			tt.Frame()
			if mdState.Mode() != markdowneditor.ModeRich {
				t.Fatalf("same Reveal pointer overrode manual switch back to ModeRich")
			}

			// Trigger another reveal (back into transient ModeSource), then open a different Markdown file without Reveal:
			// mode must restore to ModeRich so subsequent files are not polluted.
			setDoc(&threadpanel.FileDocument{Path: "docs/a.md", Revision: "r1", Content: mdContent, Reveal: &threadpanel.FileLocation{Line: 30}})
			tt.Frame()
			tt.Frame()
			if mdState.Mode() != markdowneditor.ModeSource {
				t.Fatalf("expected ModeSource after second reveal")
			}
			setDoc(&threadpanel.FileDocument{Path: "docs/b.md", Revision: "r1", Content: "# Other\n\nBody.\n"})
			tt.Frame()
			tt.Frame()
			if mdState.Mode() != markdowneditor.ModeRich {
				t.Fatalf("transient Markdown reveal polluted subsequent Markdown file mode: got %v, want ModeRich", mdState.Mode())
			}
		})

		t.Run(entry+"/html_preview", func(t *testing.T) {
			prefs := threadpanel.FilesPrefs{}
			prefsChanges := 0
			previewRendered := 0
			renderPreview := func() {
				previewRendered++
				ui.Text("HTML Preview Marker").Key("html-preview-marker")
			}

			var codeState *editor.State
			var setDoc func(*threadpanel.FileDocument)
			var tt *ui.Tester

			if entry == "files_panel" {
				state := &threadpanel.FilesState{}
				t.Cleanup(state.Reset)
				codeState = &state.Code
				dataSig := ui.NewSignal(&threadpanel.FilesData{
					Document: &threadpanel.FileDocument{
						Path:          "web/index.html",
						Revision:      "r1",
						Content:       htmlContent,
						RenderPreview: renderPreview,
					},
				})
				setDoc = func(doc *threadpanel.FileDocument) {
					dataSig.Set(&threadpanel.FilesData{Document: doc})
				}
				tt = panelTester(t, func() {
					threadpanel.FilesPanel(state, dataSig, threadpanel.FilesOptions{
						Width:         760,
						Prefs:         &prefs,
						OnPrefsChange: func(threadpanel.FilesPrefs) { prefsChanges++ },
					})
				}, 760, 520)
			} else {
				state := &threadpanel.FileViewState{}
				t.Cleanup(state.Reset)
				codeState = &state.Code
				docSig := ui.NewSignal(&threadpanel.FileDocument{
					Path:     "web/index.html",
					Revision: "r1",
					Content:  htmlContent,
				})
				setDoc = docSig.Set
				tt = panelTester(t, func() {
					threadpanel.FileView(state, docSig, threadpanel.FileViewOptions{
						Prefs:         &prefs,
						OnPrefsChange: func(threadpanel.FilesPrefs) { prefsChanges++ },
						RenderHTML:    func(threadpanel.FileDocument) { renderPreview() },
					})
				}, 760, 520)
			}

			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()
			if _, ok := tt.Find("HTML Preview Marker"); !ok {
				t.Fatal("expected HTML preview to render initially")
			}

			// Out-of-bounds reveal keeps HTML in preview mode.
			setDoc(&threadpanel.FileDocument{
				Path:          "web/index.html",
				Revision:      "r1",
				Content:       htmlContent,
				RenderPreview: renderPreview,
				Reveal:        &threadpanel.FileLocation{Line: 999},
			})
			tt.Frame()
			if _, ok := tt.Find("HTML Preview Marker"); !ok {
				t.Fatal("out-of-bounds reveal left HTML preview mode")
			}

			// Valid reveal transiently switches to source code editor without mutating FilesPrefs.
			loc := &threadpanel.FileLocation{Line: 40}
			setDoc(&threadpanel.FileDocument{
				Path:          "web/index.html",
				Revision:      "r1",
				Content:       htmlContent,
				RenderPreview: renderPreview,
				Reveal:        loc,
			})
			tt.Frame()
			tt.Frame()
			if _, ok := tt.Find("HTML Preview Marker"); ok {
				t.Fatal("expected HTML reveal to switch from preview to source")
			}
			if codeState.CursorPos().Line != 39 {
				t.Fatalf("HTML reveal CursorPos = %+v, want line 39", codeState.CursorPos())
			}
			if len(codeState.LineBackgrounds) != 1 || codeState.LineBackgrounds[0].First != 39 {
				t.Fatalf("HTML reveal highlight = %+v, want line 39", codeState.LineBackgrounds)
			}
			if prefs.DisablePreview || prefsChanges != 0 {
				t.Fatalf("HTML reveal mutated persistent preview preference: DisablePreview=%v changes=%d", prefs.DisablePreview, prefsChanges)
			}

			// Switching to another HTML file without Reveal opens in Preview again.
			setDoc(&threadpanel.FileDocument{
				Path:          "web/other.html",
				Revision:      "r1",
				Content:       htmlContent,
				RenderPreview: renderPreview,
			})
			tt.Frame()
			tt.Frame()
			if _, ok := tt.Find("HTML Preview Marker"); !ok {
				t.Fatal("subsequent HTML file did not open in preview mode")
			}
			if len(codeState.LineBackgrounds) != 0 {
				t.Fatalf("HTML highlight leaked to next file: %+v", codeState.LineBackgrounds)
			}
			if prefs.DisablePreview || prefsChanges != 0 {
				t.Fatalf("prefs polluted after HTML reveal: DisablePreview=%v changes=%d", prefs.DisablePreview, prefsChanges)
			}
		})
	}
}

func TestRevealPreservesDraftUndoAndClearsOnEditAndUnmount(t *testing.T) {
	content := makeRevealLines(60)

	for _, entry := range []string{"files_panel", "file_view"} {
		t.Run(entry, func(t *testing.T) {
			show := ui.NewSignal(true)
			var codeState *editor.State
			var setDoc func(*threadpanel.FileDocument)
			var resetState func()
			var tt *ui.Tester

			if entry == "files_panel" {
				state := &threadpanel.FilesState{}
				t.Cleanup(state.Reset)
				resetState = state.Reset
				codeState = &state.Code
				dataSig := ui.NewSignal(&threadpanel.FilesData{
					Document: &threadpanel.FileDocument{Path: "a.go", Revision: "r1", Content: content},
				})
				setDoc = func(doc *threadpanel.FileDocument) {
					dataSig.Set(&threadpanel.FilesData{Document: doc})
				}
				tt = panelTester(t, func() {
					ui.Show(show.Get, func() {
						threadpanel.FilesPanel(state, dataSig, threadpanel.FilesOptions{Width: 700})
					})
				}, 700, 480)
			} else {
				state := &threadpanel.FileViewState{}
				t.Cleanup(state.Reset)
				resetState = state.Reset
				codeState = &state.Code
				docSig := ui.NewSignal(&threadpanel.FileDocument{Path: "a.go", Revision: "r1", Content: content})
				setDoc = docSig.Set
				tt = panelTester(t, func() {
					ui.Show(show.Get, func() {
						threadpanel.FileView(state, docSig, threadpanel.FileViewOptions{RetainOnUnmount: true})
					})
				}, 700, 480)
			}

			tt.Frame()
			tt.Frame()

			// Make an unsaved edit with undo history.
			codeState.GoTo(editor.Pos{Line: 0, Col: 0})
			codeState.Insert("// local draft\n")
			tt.Frame()
			if !codeState.Buffer.Modified() || !codeState.Buffer.CanUndo() {
				t.Fatal("expected dirty buffer with undo history before reveal")
			}

			// Reveal on same file must NOT reset draft or undo stack.
			setDoc(&threadpanel.FileDocument{
				Path:     "a.go",
				Revision: "r1",
				Content:  content,
				Reveal:   &threadpanel.FileLocation{Line: 45},
			})
			tt.Frame()
			tt.Frame()
			if !strings.HasPrefix(codeState.Buffer.String(), "// local draft\n") {
				t.Fatal("reveal clobbered unsaved local draft")
			}
			if !codeState.Buffer.CanUndo() {
				t.Fatal("reveal cleared undo history")
			}
			if codeState.CursorPos().Line != 44 {
				t.Fatalf("reveal did not move caret to line 45, got %+v", codeState.CursorPos())
			}
			if len(codeState.LineBackgrounds) != 1 {
				t.Fatalf("expected highlight active before edit, got %+v", codeState.LineBackgrounds)
			}

			// Editing the buffer while highlight is active immediately clears highlight.
			codeState.Insert("x")
			tt.Frame()
			if len(codeState.LineBackgrounds) != 0 {
				t.Fatalf("editing buffer did not clear reveal highlight: %+v", codeState.LineBackgrounds)
			}

			// Start another highlight, then unmount: highlight must clear and timer must not fire after unmount.
			setDoc(&threadpanel.FileDocument{
				Path:     "a.go",
				Revision: "r1",
				Content:  content,
				Reveal:   &threadpanel.FileLocation{Line: 30},
			})
			tt.Frame()
			if len(codeState.LineBackgrounds) != 1 {
				t.Fatalf("expected highlight active before unmount")
			}
			show.Set(false)
			tt.Frame()
			if len(codeState.LineBackgrounds) != 0 {
				t.Fatalf("unmount did not clear LineBackgrounds: %+v", codeState.LineBackgrounds)
			}
			tt.Advance(1 * time.Second)
			tt.Frame()
			resetState()
		})
	}
}

func TestRevealWaitsForRichComposition(t *testing.T) {
	for _, entry := range []string{"files_panel", "file_view"} {
		for _, commit := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/commit=%t", entry, commit), func(t *testing.T) {
				const path = "docs/review.md"
				doc := threadpanel.FileDocument{Path: path, Revision: "1", Content: "# Title\n\nSecond\n\nThird\n"}
				var md *markdowneditor.State
				var tt *ui.Tester
				var update func(*threadpanel.FileDocument)
				var dirty func() bool
				if entry == "files_panel" {
					var st threadpanel.FilesState
					t.Cleanup(st.Reset)
					md = &st.Markdown
					dirty = func() bool { return st.HasUnsavedChanges(path) }
					data := ui.NewSignal(&threadpanel.FilesData{Document: &doc})
					update = func(next *threadpanel.FileDocument) { data.Set(&threadpanel.FilesData{Document: next}) }
					tt = panelTester(t, func() {
						threadpanel.FilesPanel(&st, data, threadpanel.FilesOptions{
							Width: 760, Prefs: &threadpanel.FilesPrefs{TreeClosed: true},
						})
					}, 760, 600)
				} else {
					var st threadpanel.FileViewState
					t.Cleanup(st.Reset)
					md = &st.Markdown
					dirty = st.HasUnsavedChanges
					data := ui.NewSignal(&doc)
					update = data.Set
					tt = panelTester(t, func() { threadpanel.FileView(&st, data, threadpanel.FileViewOptions{}) }, 760, 600)
				}
				tt.Frame()
				clickEditorBody(t, tt, path)
				tt.Compose("wen", 3)
				tt.Frame()
				if !md.Composing() {
					t.Fatal("no rich composition")
				}
				for _, line := range []int{1, 3} {
					next := doc
					next.Reveal = &threadpanel.FileLocation{Line: line}
					update(&next)
					tt.Frame()
					if md.Mode() != markdowneditor.ModeRich || !md.Composing() {
						t.Fatal("reveal interrupted the rich composition")
					}
				}
				if commit {
					tt.Type("文")
				} else {
					tt.Compose("", 0)
				}
				for range 3 {
					tt.Frame()
				}
				source := md.SourceState()
				if md.Mode() != markdowneditor.ModeSource || source.CursorPos().Line != 2 || len(source.LineBackgrounds) != 1 {
					t.Fatalf("last reveal missing after composition: %v %+v", md.Mode(), source.CursorPos())
				}
				if text := md.Markdown(); strings.Contains(text, "wen") || strings.Contains(text, "文") != commit || dirty() != commit {
					t.Fatalf("incorrect draft after composition: %q", text)
				}
			})
		}
	}
}

func TestRevealFollowsAppearanceDuringHold(t *testing.T) {
	for _, palette := range []codeblock.CodeColorMode{codeblock.CodeColorAuto, codeblock.CodeColorLight, codeblock.CodeColorDark} {
		for _, reduced := range []bool{false, true} {
			t.Run(fmt.Sprintf("palette=%s/reduced=%t", palette, reduced), func(t *testing.T) {
				var st threadpanel.FilesState
				t.Cleanup(st.Reset)
				data := ui.NewSignal(&threadpanel.FilesData{Document: &threadpanel.FileDocument{
					Path: "live.go", Content: makeRevealLines(40), Reveal: &threadpanel.FileLocation{Line: 18},
				}})
				app := ui.NewSignal(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
				tt := panelTester(t, func() {
					theme.WithAppearance(app, func() {
						threadpanel.FilesPanel(&st, data, threadpanel.FilesOptions{Width: 720, ColorMode: palette})
					}).Style(s.Width(s.Fill), s.Height(s.Fill))
				}, 720, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduced}})
				tt.Frame()
				for _, mode := range []theme.AppearanceMode{theme.AppearanceBlack, theme.AppearanceLight, theme.AppearanceDark} {
					app.Set(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
					for range 2 {
						tt.Frame()
					}
					if len(st.Code.LineBackgrounds) != 1 || st.Code.CursorPos().Line != 17 {
						t.Fatal("theme change cancelled the jump")
					}
					ink := st.Code.LineBackgrounds[0].Color
					assertNeutralColor(t, ink)
					if (ink.G > 128) != (theme.RelativeLuminance(st.Code.Theme.Background) < 0.25) {
						t.Errorf("stale highlight on %s: %+v", mode, ink)
					}
				}
			})
		}
	}
}

func TestRevealNeutralAcrossLightDarkAndOLEDThemes(t *testing.T) {
	content := makeRevealLines(40)
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			state := &threadpanel.FilesState{}
			t.Cleanup(state.Reset)
			dataSig := ui.NewSignal(&threadpanel.FilesData{
				Document: &threadpanel.FileDocument{
					Path:     "theme.go",
					Revision: "r1",
					Content:  content,
					Reveal:   &threadpanel.FileLocation{Line: 25},
				},
			})
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tt := panelTester(t, func() {
				ui.Current().SetTheme(app.Theme)
				threadpanel.FilesPanel(state, dataSig, threadpanel.FilesOptions{Width: 680})
			}, 680, 440)
			tt.Frame()
			tt.Frame()
			if len(state.Code.LineBackgrounds) != 1 {
				t.Fatalf("mode %s: expected 1 LineBackground, got %+v", mode, state.Code.LineBackgrounds)
			}
			assertNeutralColor(t, state.Code.LineBackgrounds[0].Color)
			// The native editor paints the caret line on top of line backgrounds.
			// An opaque caret tint can hide the highlight while its state is valid.
			field, ok := tt.AccessByRole(ui.RoleTextField, "theme.go")
			if !ok {
				t.Fatal("missing source editor")
			}
			x := int(field.Bounds.X+field.Bounds.W) - 32
			y := int(field.Bounds.Y) + int(state.Code.LineTop(24)-state.Code.ScrollY()) + 10
			first := tt.Image().RGBAAt(x, y)
			tt.Advance(time.Second)
			tt.Frame()
			rest := tt.Image().RGBAAt(x, y)
			if delta := int(first.G) - int(rest.G); delta > -8 && delta < 8 {
				t.Errorf("highlight hidden under active line in %s: %v vs %v", mode, first, rest)
			}
		})
	}
}

func TestRevealPreviewToggleReturnExplicitSourceNarrowTreeAndCancel(t *testing.T) {
	htmlContent := "<html>\n<body>\n" + makeRevealLines(50) + "</body>\n</html>\n"
	svgContent := "<svg>\n" + makeRevealLines(30) + "</svg>\n"

	for _, entry := range []string{"files_panel", "file_view"} {
		t.Run(entry+"/toggle_back_to_preview", func(t *testing.T) {
			prefs := threadpanel.FilesPrefs{}
			prefsChanges := 0
			renderPreview := func() {
				ui.Text("Live HTML Preview").Key("live-html-preview")
			}

			var codeState *editor.State
			var setDoc func(*threadpanel.FileDocument)
			var tt *ui.Tester

			if entry == "files_panel" {
				state := &threadpanel.FilesState{}
				t.Cleanup(state.Reset)
				codeState = &state.Code
				dataSig := ui.NewSignal(&threadpanel.FilesData{
					Document: &threadpanel.FileDocument{
						Path:          "app/page.html",
						Revision:      "r1",
						Content:       htmlContent,
						RenderPreview: renderPreview,
					},
				})
				setDoc = func(doc *threadpanel.FileDocument) {
					dataSig.Set(&threadpanel.FilesData{Document: doc})
				}
				tt = panelTester(t, func() {
					threadpanel.FilesPanel(state, dataSig, threadpanel.FilesOptions{
						Width:         760,
						Prefs:         &prefs,
						OnPrefsChange: func(threadpanel.FilesPrefs) { prefsChanges++ },
					})
				}, 760, 520)
			} else {
				state := &threadpanel.FileViewState{}
				t.Cleanup(state.Reset)
				codeState = &state.Code
				docSig := ui.NewSignal(&threadpanel.FileDocument{
					Path:     "app/page.html",
					Revision: "r1",
					Content:  htmlContent,
				})
				setDoc = docSig.Set
				tt = panelTester(t, func() {
					threadpanel.FileView(state, docSig, threadpanel.FileViewOptions{
						Prefs:         &prefs,
						OnPrefsChange: func(threadpanel.FilesPrefs) { prefsChanges++ },
						RenderHTML:    func(threadpanel.FileDocument) { renderPreview() },
					})
				}, 760, 520)
			}
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			loc1 := &threadpanel.FileLocation{Line: 30}
			setDoc(&threadpanel.FileDocument{
				Path:          "app/page.html",
				Revision:      "r1",
				Content:       htmlContent,
				RenderPreview: renderPreview,
				Reveal:        loc1,
			})
			tt.Frame()
			tt.Frame()
			if _, ok := tt.Find("Live HTML Preview"); ok {
				t.Fatal("expected forced source mode on HTML reveal")
			}
			if len(codeState.LineBackgrounds) != 1 {
				t.Fatalf("expected active highlight on HTML source, got %+v", codeState.LineBackgrounds)
			}

			// Click Preview toggle to return to preview without mutating FilesPrefs.
			var clicked bool
			if entry == "files_panel" {
				if el, ok := tt.AccessByRole(ui.RoleRadio, "Preview"); ok {
					tt.ClickAt(el.Bounds.Center())
					clicked = true
				}
			} else {
				if el, ok := tt.AccessByRole(ui.RoleButton, "Preview"); ok {
					tt.ClickAt(el.Bounds.Center())
					clicked = true
				}
			}
			if !clicked {
				t.Fatal("could not find Preview toggle button")
			}
			tt.Frame()
			tt.Frame()
			if _, ok := tt.Find("Live HTML Preview"); !ok {
				t.Fatal("clicking Preview toggle did not return to HTML preview")
			}
			if len(codeState.LineBackgrounds) != 0 {
				t.Fatalf("returning to preview left active highlight: %+v", codeState.LineBackgrounds)
			}
			if prefs.DisablePreview || prefsChanges != 0 {
				t.Fatalf("returning to preview mutated prefs: DisablePreview=%v changes=%d", prefs.DisablePreview, prefsChanges)
			}

			// Same loc1 pointer refresh must stay in Preview.
			setDoc(&threadpanel.FileDocument{
				Path:          "app/page.html",
				Revision:      "r1",
				Content:       htmlContent,
				RenderPreview: renderPreview,
				Reveal:        loc1,
			})
			tt.Frame()
			if _, ok := tt.Find("Live HTML Preview"); !ok {
				t.Fatal("same Reveal pointer bounced HTML back out of preview")
			}

			// New loc2 pointer on SVG image with source jumps into source without mutating prefs.
			setDoc(&threadpanel.FileDocument{
				Path:     "assets/icon.svg",
				Revision: "r1",
				Content:  svgContent,
				Image:    icons.Image(),
				Reveal:   &threadpanel.FileLocation{Line: 20},
			})
			tt.Frame()
			tt.Frame()
			if codeState.CursorPos().Line != 19 {
				t.Fatalf("SVG reveal CursorPos = %+v, want line 19", codeState.CursorPos())
			}
			if prefs.DisablePreview || prefsChanges != 0 {
				t.Fatalf("SVG reveal mutated prefs: DisablePreview=%v changes=%d", prefs.DisablePreview, prefsChanges)
			}

			// Explicit Reveal: nil clears running highlight cleanly.
			setDoc(&threadpanel.FileDocument{
				Path:     "assets/icon.svg",
				Revision: "r1",
				Content:  svgContent,
				Image:    icons.Image(),
				Reveal:   nil,
			})
			tt.Frame()
			if len(codeState.LineBackgrounds) != 0 {
				t.Fatalf("clearing Reveal to nil did not clear highlight: %+v", codeState.LineBackgrounds)
			}
			for _, reason := range []string{"shared preference", "removed source"} {
				prefs.DisablePreview = true
				doc := threadpanel.FileDocument{
					Path: "app/page.html", Revision: "r1", Content: htmlContent,
					RenderPreview: renderPreview, Reveal: &threadpanel.FileLocation{Line: 15},
				}
				setDoc(&doc)
				for range 2 {
					tt.Frame()
				}
				if len(codeState.LineBackgrounds) != 1 {
					t.Fatalf("%s: no initial highlight", reason)
				}
				next := doc
				if reason == "removed source" {
					next.Content, next.Revision = "", "r2"
				} else {
					prefs.DisablePreview = false
				}
				setDoc(&next)
				for range 2 {
					tt.Frame()
				}
				if _, ok := tt.Find("Live HTML Preview"); !ok {
					t.Fatalf("%s: expected HTML preview", reason)
				}
				if len(codeState.LineBackgrounds) != 0 {
					t.Errorf("%s: hidden source retained highlight", reason)
				}
			}
		})
	}

	t.Run("files_panel/user_explicit_markdown_source_preserved", func(t *testing.T) {
		state := &threadpanel.FilesState{}
		t.Cleanup(state.Reset)
		state.Markdown.SetMode(markdowneditor.ModeSource)
		md := makeRevealLines(40)
		dataSig := ui.NewSignal(&threadpanel.FilesData{
			Document: &threadpanel.FileDocument{
				Path:     "docs/first.md",
				Revision: "r1",
				Content:  md,
				Reveal:   &threadpanel.FileLocation{Line: 25},
			},
		})
		tt := panelTester(t, func() {
			threadpanel.FilesPanel(state, dataSig, threadpanel.FilesOptions{Width: 720})
		}, 720, 480)
		tt.Frame()
		tt.Frame()
		if state.Markdown.Mode() != markdowneditor.ModeSource {
			t.Fatalf("expected ModeSource, got %v", state.Markdown.Mode())
		}
		// Switching to another Markdown file keeps the user's explicit ModeSource.
		dataSig.Set(&threadpanel.FilesData{
			Document: &threadpanel.FileDocument{
				Path:     "docs/second.md",
				Revision: "r1",
				Content:  "# Second\n",
			},
		})
		tt.Frame()
		tt.Frame()
		if state.Markdown.Mode() != markdowneditor.ModeSource {
			t.Fatalf("user explicit ModeSource was unexpectedly reset to %v", state.Markdown.Mode())
		}
	})

	t.Run("files_panel/narrow_inline_tree_closes_on_new_reveal", func(t *testing.T) {
		state := &threadpanel.FilesState{}
		t.Cleanup(state.Reset)
		content := makeRevealLines(80)
		dataSig := ui.NewSignal(&threadpanel.FilesData{
			Tree: sampleFilesTree(),
			Document: &threadpanel.FileDocument{
				Path:     "src/main.go",
				Revision: "r1",
				Content:  content,
			},
		})
		tt := panelTester(t, func() {
			threadpanel.FilesPanel(state, dataSig, threadpanel.FilesOptions{Width: 360})
		}, 360, 480)
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		// Open inline narrow tree.
		toggleBtn, ok := tt.AccessByRole(ui.RoleButton, "Show or hide file tree")
		if !ok {
			t.Fatal("could not find Show or hide file tree button")
		}
		tt.ClickAt(toggleBtn.Bounds.Center())
		tt.Frame()
		tt.Frame()

		// New Reveal closes narrow tree and locates target line.
		loc := &threadpanel.FileLocation{Line: 55}
		dataSig.Set(&threadpanel.FilesData{
			Tree: sampleFilesTree(),
			Document: &threadpanel.FileDocument{
				Path:     "src/main.go",
				Revision: "r1",
				Content:  content,
				Reveal:   loc,
			},
		})
		tt.Frame()
		tt.Frame()
		if state.Code.CursorPos().Line != 54 {
			t.Fatalf("narrow reveal CursorPos = %+v, want line 54", state.Code.CursorPos())
		}
		if len(state.Code.LineBackgrounds) != 1 || state.Code.LineBackgrounds[0].First != 54 {
			t.Fatalf("narrow reveal highlight = %+v, want line 54", state.Code.LineBackgrounds)
		}

		// Re-opening narrow tree clears highlight and ordinary refresh with same pointer keeps narrow tree open.
		toggleBtn, ok = tt.AccessByRole(ui.RoleButton, "Show or hide file tree")
		if !ok {
			t.Fatal("could not find Show or hide file tree button after reveal")
		}
		tt.ClickAt(toggleBtn.Bounds.Center())
		tt.Frame()
		tt.Frame()
		if len(state.Code.LineBackgrounds) != 0 {
			t.Fatalf("opening narrow tree did not clear highlight: %+v", state.Code.LineBackgrounds)
		}
		dataSig.Set(&threadpanel.FilesData{
			Tree: sampleFilesTree(),
			Document: &threadpanel.FileDocument{
				Path:     "src/main.go",
				Revision: "r1",
				Content:  content,
				Reveal:   loc,
			},
		})
		tt.Frame()
		if _, ok := tt.AccessNamed("Search files"); !ok {
			t.Fatal("same Reveal pointer closed narrow inline tree unexpectedly")
		}
	})
}
