package threadpanel_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func TestPanelHeaderExpandingTabsAndCollapse(t *testing.T) {
	active := ui.NewSignal("overview")
	collapsed := false
	tabs := []threadpanel.PanelTab{
		{ID: "overview", Label: "Overview", Icon: icons.Info()},
		{ID: "files", Label: "Files", Icon: icons.FolderOpen()},
		{ID: "git", Label: "Git", Icon: icons.GitBranch()},
	}
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.PanelHeader("", tabs, threadpanel.PanelHeaderOptions{
			ReduceMotion: true,
			ActiveFunc:   active.Get, OnSelect: active.Set,
			OnCollapse: func() { collapsed = true },
		}).Key("hdr")
	}, 420, 60, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	ovBtn, ok := tt.AccessByRole(ui.RoleButton, "Overview")
	if !ok || !ovBtn.Checked {
		t.Fatalf("expected Overview selected: ok=%v checked=%v", ok, ovBtn.Checked)
	}
	filesBtn, ok := tt.AccessByRole(ui.RoleButton, "Files")
	if !ok || filesBtn.Checked {
		t.Fatalf("expected Files unselected: ok=%v checked=%v", ok, filesBtn.Checked)
	}
	if ovBtn.Bounds.W <= filesBtn.Bounds.W {
		t.Fatalf("selected ExpandingIconButton should stay expanded wider than collapsed sibling: overview=%.1f files=%.1f", ovBtn.Bounds.W, filesBtn.Bounds.W)
	}

	if err := tt.Click("Files"); err != nil {
		t.Fatalf("click Files tab: %v", err)
	}
	tt.Frame()
	if active.Peek() != "files" {
		t.Fatalf("active=%q, want files", active.Peek())
	}
	ovAfter, _ := tt.AccessByRole(ui.RoleButton, "Overview")
	filesAfter, _ := tt.AccessByRole(ui.RoleButton, "Files")
	if filesAfter.Bounds.W <= ovAfter.Bounds.W {
		t.Fatalf("after switching to Files, Files should be wider than collapsed Overview: files=%.1f overview=%.1f", filesAfter.Bounds.W, ovAfter.Bounds.W)
	}

	if err := tt.Click("Collapse tool panel"); err != nil {
		t.Fatalf("click collapse button: %v", err)
	}
	if !collapsed {
		t.Fatal("OnCollapse did not fire")
	}
}

func TestStandaloneFileDiffAndArtifactViews(t *testing.T) {
	t.Run("FileView markdown edit save and missing", func(t *testing.T) {
		var st threadpanel.FileViewState
		defer st.Close()
		doc := &threadpanel.FileDocument{
			Path:     "docs/guide.md",
			Revision: "rev-1",
			Content:  "# Guide\n\nBody text.\n",
		}
		var savedPath, savedBody string
		saveCalls := 0
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
			threadpanel.FileView(&st, nil, threadpanel.FileViewOptions{Snapshot: func() (*threadpanel.FileDocument, threadpanel.FileViewOptions) {
				return doc, threadpanel.FileViewOptions{
					RootPath:     "/repo",
					MissingPath:  "docs/guide.md",
					ReduceMotion: true,
					OnSave: func(path, body string) {
						saveCalls++
						savedPath = path
						savedBody = body
					},
				}
			}}).Key("fv")
		}, 760, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		if !tt.HasText("guide.md") || !tt.HasText("docs") {
			t.Fatalf("expected file identity in unified header, texts=%v", tt.Texts())
		}
		if err := tt.Click("File view options"); err != nil {
			t.Fatalf("open FileView options menu: %v", err)
		}
		tt.Frame()
		if !tt.HasText("Auto save") || !tt.HasText("Word wrap") {
			t.Fatalf("missing shared editor preference entries, texts=%v", tt.Texts())
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()

		st.Markdown.Document().InsertText("Updated ")
		tt.Frame()
		if !st.Markdown.Dirty() {
			t.Fatal("expected Markdown draft to be dirty after edit")
		}
		if err := tt.Click("Save"); err != nil {
			t.Fatalf("click Save on Markdown FileView: %v", err)
		}
		tt.Frame()
		if saveCalls != 1 || savedPath != "docs/guide.md" || !strings.Contains(savedBody, "Updated ") {
			t.Fatalf("OnSave = (%d, %q, %q), want 1 call on docs/guide.md containing Updated", saveCalls, savedPath, savedBody)
		}
		if st.Markdown.Dirty() {
			t.Fatal("expected Markdown draft clean after OnSave")
		}

		doc = nil

		st.Refresh()
		tt.Frame()
		if !tt.HasText("File not found") {
			t.Fatal("nil doc should show File not found state")
		}
	})

	t.Run("FileView stale markdown draft does not auto-save over newer revision", func(t *testing.T) {
		var st threadpanel.FileViewState
		prefs := threadpanel.FilesPrefs{AutoSave: true}
		defer st.Close()

		doc := &threadpanel.FileDocument{
			Path:     "docs/spec.md",
			Revision: "rev-1",
			Content:  "initial text\n",
		}
		saveCalls := 0
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
			threadpanel.FileView(&st, nil, threadpanel.FileViewOptions{Snapshot: func() (*threadpanel.FileDocument, threadpanel.FileViewOptions) {
				return doc, threadpanel.FileViewOptions{
					Prefs:        &prefs,
					ReduceMotion: true,
					OnSave:       func(_, _ string) { saveCalls++ },
				}
			}}).Key("fv-stale")
		}, 760, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		// Focus the Markdown editor body and type to exercise the real OnChange -> AutoSave path.
		tt.ClickAt(ui.Point{X: 240, Y: 120})
		tt.Frame()

		// Positive control: AutoSave genuinely fires when revision stays unchanged.
		tt.Type("v1 ")
		tt.Frame()
		tt.Advance(1200 * time.Millisecond)
		tt.Frame()
		if saveCalls != 1 {
			t.Fatalf("positive control: expected Markdown AutoSave to fire once on matching revision, got %d", saveCalls)
		}

		// Now type again on rev-1 to arm debounce, then push rev-2 before debounce elapses.
		tt.Type("draft ")
		tt.Frame()
		doc = &threadpanel.FileDocument{
			Path:     "docs/spec.md",
			Revision: "rev-2",
			Content:  "server newer text\n",
		}
		st.Refresh()
		tt.Advance(400 * time.Millisecond)
		tt.Advance(1200 * time.Millisecond)
		tt.Frame()

		if saveCalls != 1 {
			t.Fatalf("stale draft auto-saved over newer revision: saveCalls=%d, want 1", saveCalls)
		}
		if !st.Markdown.Dirty() || !strings.Contains(st.Markdown.Markdown(), "draft ") {
			t.Fatalf("expected user draft preserved intact, dirty=%v md=%q", st.Markdown.Dirty(), st.Markdown.Markdown())
		}
	})

	t.Run("FileView HTML without RenderHTML falls back to source with content", func(t *testing.T) {
		var st threadpanel.FileViewState
		defer st.Close()
		doc := &threadpanel.FileDocument{
			Path:     "public/index.html",
			Revision: "h1",
			Content:  "<h1>Hello</h1>\n",
		}
		changeCalls := 0
		var savedBody string
		saveCalls := 0
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
			threadpanel.FileView(&st, nil, threadpanel.FileViewOptions{Snapshot: func() (*threadpanel.FileDocument, threadpanel.FileViewOptions) {
				return doc, threadpanel.FileViewOptions{
					ReduceMotion: true,
					OnChange:     func(_, _ string) { changeCalls++ },
					OnSave: func(_, body string) {
						saveCalls++
						savedBody = body
					},
				}
			}}).Key("fv-html")
		}, 760, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		if st.Code.Buffer == nil || st.Code.Buffer.String() != "<h1>Hello</h1>\n" {
			t.Fatalf("HTML fallback buffer = %v, want %q", st.Code.Buffer, "<h1>Hello</h1>\n")
		}
		if changeCalls != 0 {
			t.Fatalf("initial HTML fallback emitted spurious OnChange=%d", changeCalls)
		}
		st.Code.Buffer.Set("<!-- ok -->" + st.Code.Buffer.String())
		tt.Frame()
		if changeCalls != 1 {
			t.Fatalf("expected 1 OnChange after editing HTML source, got %d", changeCalls)
		}
		if err := tt.Click("Save"); err != nil {
			t.Fatalf("click Save on HTML fallback: %v", err)
		}
		tt.Frame()
		if saveCalls != 1 || savedBody != "<!-- ok --><h1>Hello</h1>\n" {
			t.Fatalf("HTML fallback save = (%d, %q)", saveCalls, savedBody)
		}

		// Image with nil Image and empty Content renders unavailable notice without allocating a buffer.
		var imgSt threadpanel.FileViewState
		defer imgSt.Close()
		imgDoc := &threadpanel.FileDocument{
			Path:     "assets/missing.png",
			Revision: "i1",
		}
		imgTT := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
			threadpanel.FileView(&imgSt, nil, threadpanel.FileViewOptions{Snapshot: func() (*threadpanel.FileDocument, threadpanel.FileViewOptions) {
				return imgDoc, threadpanel.FileViewOptions{ReduceMotion: true}
			}}).Key("fv-img")
		}, 760, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		imgTT.SetLocale("en")
		imgTT.Frame()
		if imgSt.Code.Buffer != nil {
			t.Fatal("undecoded empty image unexpectedly allocated Code.Buffer")
		}
	})

	t.Run("FileView guards Loading Error and TooLarge", func(t *testing.T) {
		cases := []struct {
			name     string
			doc      *threadpanel.FileDocument
			wantText string
		}{
			{
				name: "loading",
				doc:  &threadpanel.FileDocument{Path: "pkg/a.go", Loading: true, Content: "ignored"},
			},
			{
				name:     "error",
				doc:      &threadpanel.FileDocument{Path: "pkg/a.go", Error: "permission denied", Content: "ignored"},
				wantText: "permission denied",
			},
			{
				name:     "too-large",
				doc:      &threadpanel.FileDocument{Path: "pkg/big.log", TooLarge: true, SizeLabel: "18 MB", Content: "ignored"},
				wantText: "18 MB",
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				var st threadpanel.FileViewState
				prefs := threadpanel.FilesPrefs{AutoSave: true}
				defer st.Close()
				saveCalls := 0
				tt := panelTester(t, func() {
					theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
					threadpanel.FileView(&st, tc.doc, threadpanel.FileViewOptions{
						Prefs:        &prefs,
						ReduceMotion: true,
						OnSave:       func(_, _ string) { saveCalls++ },
					}).Key("fv-guard")
				}, 760, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.SetLocale("en")
				tt.Frame()
				tt.Advance(1200 * time.Millisecond)
				if st.Code.Buffer != nil {
					t.Fatalf("%s state unexpectedly allocated Code.Buffer", tc.name)
				}
				if saveCalls != 0 {
					t.Fatalf("%s state unexpectedly invoked OnSave %d times", tc.name, saveCalls)
				}
				if tc.wantText != "" && !tt.HasText(tc.wantText) {
					t.Fatalf("%s state missing expected text %q; texts=%v", tc.name, tc.wantText, tt.Texts())
				}
			})
		}
	})

	t.Run("FileView without OnSave keeps draft dirty on save shortcut", func(t *testing.T) {
		var mdSt threadpanel.FileViewState
		defer mdSt.Close()
		mdDoc := &threadpanel.FileDocument{Path: "docs/note.md", Revision: "r1", Content: "hello\n"}
		mdTT := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
			threadpanel.FileView(&mdSt, nil, threadpanel.FileViewOptions{Snapshot: func() (*threadpanel.FileDocument, threadpanel.FileViewOptions) {
				return mdDoc, threadpanel.FileViewOptions{ReduceMotion: true}
			}}).Key("fv-nowriter-md")
		}, 760, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		mdTT.SetLocale("en")
		mdTT.Frame()
		mdSt.Markdown.Document().InsertText("edit ")
		mdTT.Frame()
		mdTT.Key(ui.Cmd, ui.KeyS)
		mdTT.Frame()
		if !mdSt.Markdown.Dirty() {
			t.Fatal("Markdown draft cleared dirty flag despite nil OnSave")
		}
		if _, hasSave := mdTT.AccessByRole(ui.RoleButton, "Save"); hasSave {
			t.Fatal("Save button should not appear when OnSave is nil")
		}

		var codeSt threadpanel.FileViewState
		defer codeSt.Close()
		codeDoc := &threadpanel.FileDocument{Path: "cmd/main.go", Revision: "r1", Content: "package main\n"}
		codeTT := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
			threadpanel.FileView(&codeSt, nil, threadpanel.FileViewOptions{Snapshot: func() (*threadpanel.FileDocument, threadpanel.FileViewOptions) {
				return codeDoc, threadpanel.FileViewOptions{ReduceMotion: true}
			}}).Key("fv-nowriter-code")
		}, 760, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		codeTT.SetLocale("en")
		codeTT.Frame()
		codeSt.Code.Buffer.Set("// note\n" + codeSt.Code.Buffer.String())
		codeTT.Frame()
		codeTT.Key(ui.Cmd, ui.KeyS)
		codeTT.Frame()
		if !codeSt.Code.Buffer.Modified() {
			t.Fatal("Code buffer cleared Modified flag despite nil OnSave")
		}
		if _, hasSave := codeTT.AccessByRole(ui.RoleButton, "Save"); hasSave {
			t.Fatal("Code Save button should not appear when OnSave is nil")
		}
	})

	t.Run("FileView code AutoSave debounces rapid edits and exposes options menu", func(t *testing.T) {
		var st threadpanel.FileViewState
		prefs := threadpanel.FilesPrefs{AutoSave: true}
		defer st.Close()
		doc := &threadpanel.FileDocument{
			Path:     "cmd/main.go",
			Revision: "r1",
			Content:  "package main\n",
		}
		saveCalls := 0
		var savedPath, savedBody string
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
			threadpanel.FileView(&st, nil, threadpanel.FileViewOptions{Snapshot: func() (*threadpanel.FileDocument, threadpanel.FileViewOptions) {
				return doc, threadpanel.FileViewOptions{
					Prefs:        &prefs,
					ReduceMotion: true,
					OnSave: func(path, body string) {
						saveCalls++
						savedPath = path
						savedBody = body
					},
				}
			}}).Key("fv-code-auto")
		}, 760, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		if _, ok := tt.AccessByRole(ui.RoleMenuButton, "File view options"); !ok {
			t.Fatal("expected File view options menu trigger on standard code FileView header")
		}

		// Rapid edits within the debounce window should flush only once with the latest text.
		st.Code.Buffer.Set("package main\nfunc a() {}\n")
		tt.Frame()
		tt.Advance(400 * time.Millisecond)
		if saveCalls != 0 {
			t.Fatalf("auto-save fired early after 400ms: saveCalls=%d", saveCalls)
		}
		st.Code.Buffer.Set("package main\nfunc a() {}\nfunc b() {}\n")
		tt.Frame()
		tt.Advance(500 * time.Millisecond)
		if saveCalls != 0 {
			t.Fatalf("auto-save did not reset debounce on second edit: saveCalls=%d", saveCalls)
		}
		tt.Advance(450 * time.Millisecond)
		tt.Frame()

		wantBody := "package main\nfunc a() {}\nfunc b() {}\n"
		if saveCalls != 1 || savedPath != "cmd/main.go" || savedBody != wantBody {
			t.Fatalf("code AutoSave = (%d, %q, %q), want (1, %q, %q)", saveCalls, savedPath, savedBody, "cmd/main.go", wantBody)
		}
		if st.Code.Buffer.Modified() {
			t.Fatal("expected code buffer clean after debounced AutoSave")
		}
	})

	t.Run("DiffView split vs unified equal-length refresh and missing", func(t *testing.T) {
		var st threadpanel.DiffViewState
		file := &threadpanel.ChangeFile{
			Path:     "pkg/app.go",
			Revision: "",
			Added:    1,
			Deleted:  1,
			Language: "go",
			OldText:  "package pkg\nconst v = \"alpha\"\n",
			NewText:  "package pkg\nconst v = \"bravo\"\n",
		}
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			threadpanel.DiffView(&st, nil, threadpanel.DiffViewOptions{Snapshot: func() (*threadpanel.ChangeFile, threadpanel.DiffViewOptions) {
				return file, threadpanel.DiffViewOptions{
					ScopeKey:     "uncommitted",
					MissingPath:  "pkg/app.go",
					ReduceMotion: true,
				}
			}}).Key("dv")
		}, 900, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()
		if !tt.HasText("pkg/app.go") {
			t.Fatal("missing DiffView path header")
		}
		if st.Diff.Layout != editor.DiffSplit {
			t.Fatalf("wide DiffView Layout = %v, want DiffSplit", st.Diff.Layout)
		}

		// Resize below default SplitThreshold (760 DIP) -> switches to Unified.
		tt.Resize(640, 520)
		tt.Frame()
		tt.Frame()
		if st.Diff.Layout != editor.DiffUnified {
			t.Fatalf("narrow DiffView Layout = %v, want DiffUnified", st.Diff.Layout)
		}

		// Equal-length replacement with empty Revision must rebuild Diff.New buffer.
		file = &threadpanel.ChangeFile{
			Path:     "pkg/app.go",
			Revision: "",
			Added:    1,
			Deleted:  1,
			Language: "go",
			OldText:  "package pkg\nconst v = \"alpha\"\n",
			NewText:  "package pkg\nconst v = \"omega\"\n",
		}
		st.Refresh()
		tt.Frame()
		if st.Diff.New == nil || !strings.Contains(st.Diff.New.String(), "omega") {
			t.Fatalf("equal-length replacement with empty Revision left stale Diff.New = %q", st.Diff.New.String())
		}

		file = nil

		st.Refresh()
		tt.Frame()
		if !tt.HasText("No diff available for this file") {
			t.Fatal("nil file should show No diff available state")
		}
	})

	t.Run("DiffView ReduceMotion suppresses separator button animations", func(t *testing.T) {
		var oldLines, newLines []string
		for i := range 30 {
			line := fmt.Sprintf("const line%02d = %d", i, i)
			oldLines = append(oldLines, line)
			if i == 0 {
				newLines = append(newLines, "const line00 = 100")
			} else if i == 29 {
				newLines = append(newLines, "const line29 = 290")
			} else {
				newLines = append(newLines, line)
			}
		}
		file := &threadpanel.ChangeFile{
			Path:     "pkg/long.go",
			Added:    2,
			Deleted:  2,
			Language: "go",
			OldText:  strings.Join(oldLines, "\n") + "\n",
			NewText:  strings.Join(newLines, "\n") + "\n",
		}

		pressSeparator := func(reduceMotion bool) bool {
			var st threadpanel.DiffViewState
			tt := panelTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				threadpanel.DiffView(&st, nil, threadpanel.DiffViewOptions{Snapshot: func() (*threadpanel.ChangeFile, threadpanel.DiffViewOptions) {
					return file, threadpanel.DiffViewOptions{
						ScopeKey:     "rm",
						ReduceMotion: reduceMotion,
					}
				}}).Key("dv-rm")
			}, 900, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: false}})
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()
			node, ok := tt.AccessByRole(ui.RoleButton, "Expand down")
			if !ok {
				node, ok = tt.AccessByRole(ui.RoleButton, "Expand all")
			}
			if !ok {
				t.Fatalf("missing separator expand button (reduceMotion=%t)", reduceMotion)
			}
			cx, cy := node.Bounds.X+node.Bounds.W/2, node.Bounds.Y+node.Bounds.H/2
			tt.MoveTo(ui.Point{X: cx, Y: cy})
			tt.Press(ui.Point{X: cx, Y: cy}, 0)
			pending := tt.FrameRequested()
			tt.Release(ui.Point{X: cx, Y: cy})
			return pending
		}

		if !pressSeparator(false) {
			t.Fatal("expected separator button press to animate when ReduceMotion is false")
		}
		if pressSeparator(true) {
			t.Fatal("DiffViewOptions.ReduceMotion=true must suppress separator button press animation")
		}
	})

	t.Run("ArtifactView doc and missing", func(t *testing.T) {
		var st threadpanel.ArtifactViewState
		art := &threadpanel.Artifact{
			ID:    "spec",
			Title: "Design Spec",
			Kind:  threadpanel.ArtifactKindDoc,
			Revisions: []threadpanel.ArtifactRevision{
				{ID: "2", Path: "/out/spec-v2.md", Content: "# Spec\n\nDetails.\n"},
			},
		}
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
			threadpanel.ArtifactView(&st, nil, threadpanel.ArtifactViewOptions{Snapshot: func() (*threadpanel.Artifact, threadpanel.ArtifactViewOptions) {
				return art, threadpanel.ArtifactViewOptions{ReduceMotion: true}
			}}).Key("av")
		}, 900, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		if !tt.HasText("Design Spec") || !tt.HasText("v2") || !tt.HasText("/out/spec-v2.md") {
			t.Fatalf("missing ArtifactView header elements, texts=%v", tt.Texts())
		}
		art = nil
		st.Refresh()
		tt.Frame()
		if !tt.HasText("Artifact not found") {
			t.Fatal("nil artifact should show Artifact not found state")
		}
	})

	t.Run("Embedded Markdown hides status bar in FilesPanel and FileView", func(t *testing.T) {
		doc := &threadpanel.FileDocument{
			Path:     "README.md",
			Revision: "r1",
			Content:  "# Title\n\nHello world.\n",
		}

		var fvState threadpanel.FileViewState
		defer fvState.Close()
		fvTT := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			threadpanel.FileView(&fvState, nil, threadpanel.FileViewOptions{Snapshot: func() (*threadpanel.FileDocument, threadpanel.FileViewOptions) {
				return doc, threadpanel.FileViewOptions{ReduceMotion: true}
			}}).Key("fv-md-no-status")
		}, 720, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		fvTT.SetLocale("en")
		fvTT.Frame()
		fvTT.Frame()
		if !fvTT.HasText("Rich") || !fvTT.HasText("Undo") {
			t.Fatalf("FileView embedded Markdown editor did not mount; texts=%v", fvTT.Texts())
		}
		if fvTT.HasText("words") || fvTT.HasText("chars") {
			t.Fatalf("FileView embedded Markdown must hide status bar; texts=%v", fvTT.Texts())
		}

		var fpState threadpanel.FilesState
		defer fpState.Close()
		fpTT := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(theme.TokensOf().Peek().Surface.Canvas)).Children(func() {
				threadpanel.FilesPanel(&fpState, threadpanel.FilesData{
					OpenFiles: []string{"README.md"},
					Document:  doc,
				}, threadpanel.FilesOptions{Width: 420, ReduceMotion: true}).Key("fp-md-no-status")
			})
		}, 420, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		fpTT.SetLocale("en")
		fpTT.Frame()
		fpTT.Frame()
		if !fpTT.HasText("Rich") || !fpTT.HasText("Undo") {
			t.Fatalf("FilesPanel embedded Markdown editor did not mount; texts=%v", fpTT.Texts())
		}
		if fpTT.HasText("words") || fpTT.HasText("chars") {
			t.Fatalf("FilesPanel embedded Markdown must hide status bar; texts=%v", fpTT.Texts())
		}
		img := fpTT.Image()
		// Reference empty canvas color well above the bottom status-bar strip (y=360)
		// so a solid unexpected bottom bar cannot act as its own reference.
		midX := img.Bounds().Dx() / 2
		canvas := img.RGBAAt(midX, 360)
		for y := img.Bounds().Dy() - 32; y < img.Bounds().Dy(); y++ {
			if img.RGBAAt(midX, y) != canvas {
				t.Fatalf("FilesPanel embedded Markdown rendered unexpected bottom status chrome at y=%d", y)
			}
		}
	})
}
