package threadpanel_test

import (
	"image/color"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestFileViewAndFilesPanelPreviewIdentityAndLightboxReset(t *testing.T) {
	img1 := solidTestBitmap(32, 32, color.RGBA{R: 220, G: 40, B: 40, A: 255})
	img2 := solidTestBitmap(32, 32, color.RGBA{R: 40, G: 40, B: 220, A: 255})

	t.Run("FileViewImageAndHTML", func(t *testing.T) {
		var state threadpanel.FileViewState
		rootSig := ui.NewSignal("/ws-a")
		docSig := ui.NewSignal(&threadpanel.FileDocument{
			Path:         "logo.png",
			Revision:     "r1",
			Image:        img1,
			ImageCaption: "cap-1",
		})
		var htmlRenders []string
		tt := panelTester(t, func() {
			threadpanel.FileView(&state, docSig, threadpanel.FileViewOptions{
				RootPath: rootSig.Get,
				RenderHTML: func(d threadpanel.FileDocument) {
					htmlRenders = append(htmlRenders, rootSig.Peek()+":"+d.Revision+":"+d.Content)
					ui.Text("html:" + d.Content)
				},
			})
		}, 600, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		openLightbox := func() {
			t.Helper()
			state.ImageViewer.Open(imageviewer.Item{
				Origin: imageviewer.Origin{Source: "threadpanel-file-view", Item: "logo.png"},
				Image:  docSig.Peek().Image,
				Title:  "logo.png",
			})
			tt.Frame()
			if !state.ImageViewer.IsOpen() {
				t.Fatal("expected lightbox open")
			}
		}

		// Same path & revision, new image source -> closes lightbox and updates preview.
		openLightbox()
		docSig.Set(&threadpanel.FileDocument{Path: "logo.png", Revision: "r1", Image: img2, ImageCaption: "cap-1"})
		tt.Frame()
		if state.ImageViewer.IsOpen() {
			t.Fatal("swapping image source did not close open lightbox")
		}

		// Cross-workspace root switch with identical path/rev/image -> closes lightbox.
		openLightbox()
		rootSig.Set("/ws-b")
		tt.Frame()
		if state.ImageViewer.IsOpen() {
			t.Fatal("root switch did not close open lightbox")
		}

		// Same path, new revision -> closes lightbox.
		openLightbox()
		docSig.Set(&threadpanel.FileDocument{Path: "logo.png", Revision: "r2", Image: img2, ImageCaption: "cap-1"})
		tt.Frame()
		if state.ImageViewer.IsOpen() {
			t.Fatal("revision bump did not close open lightbox")
		}

		// HTML preview swaps by revision, root, and immutable document source.
		docSig.Set(&threadpanel.FileDocument{Path: "index.html", Revision: "h1", Content: "v1"})
		tt.Frame()
		docSig.Set(&threadpanel.FileDocument{Path: "index.html", Revision: "h2", Content: "v2"})
		tt.Frame()
		rootSig.Set("/ws-c")
		tt.Frame()
		docSig.Set(&threadpanel.FileDocument{Path: "index.html", Revision: "h2", Content: "v3"})
		tt.Frame()
		if !tt.HasText("html:v3") || len(htmlRenders) < 4 {
			t.Fatalf("HTML preview missed updates: renders=%v hasV3=%v", htmlRenders, tt.HasText("html:v3"))
		}
	})

	t.Run("FilesPanelImageAndHTML", func(t *testing.T) {
		var state threadpanel.FilesState
		dataSig := ui.NewSignal(&threadpanel.FilesData{
			RootPath: "/ws-a",
			Document: &threadpanel.FileDocument{Path: "logo.png", Revision: "r1", Image: img1},
		})
		tt := panelTester(t, func() {
			threadpanel.FilesPanel(&state, dataSig, threadpanel.FilesOptions{
				Width: 640,
				Prefs: &threadpanel.FilesPrefs{TreeClosed: true},
			})
		}, 640, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		state.ImageViewer.Open(imageviewer.Item{
			Origin: imageviewer.Origin{Source: "threadpanel-files", Item: "logo.png"},
			Image:  img1,
			Title:  "logo.png",
		})
		tt.Frame()
		if !state.ImageViewer.IsOpen() {
			t.Fatal("expected FilesPanel lightbox open")
		}
		dataSig.Set(&threadpanel.FilesData{
			RootPath: "/ws-a",
			Document: &threadpanel.FileDocument{Path: "logo.png", Revision: "r1", Image: img2},
		})
		tt.Frame()
		if state.ImageViewer.IsOpen() {
			t.Fatal("FilesPanel image source swap did not close open lightbox")
		}

		// HTML RenderPreview swap with identical path & revision must render the new closure.
		dataSig.Set(&threadpanel.FilesData{
			RootPath: "/ws-a",
			Document: &threadpanel.FileDocument{
				Path:          "preview.html",
				Revision:      "h1",
				RenderPreview: func() { ui.Text("preview-v1") },
			},
		})
		tt.Frame()
		if !tt.HasText("preview-v1") {
			t.Fatal("missing initial HTML RenderPreview")
		}
		dataSig.Set(&threadpanel.FilesData{
			RootPath: "/ws-a",
			Document: &threadpanel.FileDocument{
				Path:          "preview.html",
				Revision:      "h1",
				RenderPreview: func() { ui.Text("preview-v2") },
			},
		})
		tt.Frame()
		if !tt.HasText("preview-v2") || tt.HasText("preview-v1") {
			t.Fatalf("FilesPanel HTML RenderPreview stayed stale: texts=%v", tt.Texts())
		}

		// Cross-root switch with identical path & revision must re-render.
		dataSig.Set(&threadpanel.FilesData{
			RootPath: "/ws-b",
			Document: &threadpanel.FileDocument{
				Path:          "preview.html",
				Revision:      "h1",
				RenderPreview: func() { ui.Text("preview-root-b") },
			},
		})
		tt.Frame()
		if !tt.HasText("preview-root-b") {
			t.Fatalf("FilesPanel cross-root HTML preview stayed stale: texts=%v", tt.Texts())
		}
	})
}

func TestFilesPanelRootSwitchPreservesViewerResizeTracking(t *testing.T) {
	var state threadpanel.FilesState
	data := ui.NewSignal(&threadpanel.FilesData{
		RootPath: "/repo-a",
		Document: &threadpanel.FileDocument{Path: "main.go", Revision: "1", Content: "package a\n"},
	})
	tt := panelTester(t, func() {
		threadpanel.FilesPanel(&state, data, threadpanel.FilesOptions{
			Prefs: &threadpanel.FilesPrefs{TreeClosed: true},
		})
	}, 720, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Switch root while panel stays mounted (bodyMode unchanged).
	data.Set(&threadpanel.FilesData{
		RootPath: "/repo-b",
		Document: &threadpanel.FileDocument{Path: "main.go", Revision: "1", Content: "package b\n"},
	})
	tt.Frame()
	tt.Frame()

	before, ok := tt.AccessByRole(ui.RoleTextField, "main.go")
	if !ok {
		t.Fatal("missing editor after root switch")
	}

	tt.Resize(720, 700)
	tt.Frame()
	tt.Frame()

	after, ok := tt.AccessByRole(ui.RoleTextField, "main.go")
	if !ok {
		t.Fatal("missing editor after resize")
	}
	if after.Bounds.H <= before.Bounds.H+150 {
		t.Fatalf("viewer resize tracking died after root switch: beforeH=%.1f afterH=%.1f", before.Bounds.H, after.Bounds.H)
	}
}

func TestFileViewExplicitSaveClearsDirtyAndRefreshKeepsFocus(t *testing.T) {
	var state threadpanel.FileViewState
	var saves []string
	docSig := ui.NewSignal(&threadpanel.FileDocument{
		Path:     "main.go",
		Revision: "r1",
		Content:  "package main\n",
	})
	tt := panelTester(t, func() {
		threadpanel.FileView(&state, docSig, threadpanel.FileViewOptions{
			OnSave: func(path, content string) {
				// Host intentionally does not echo a new snapshot immediately.
				saves = append(saves, path+":"+content)
			},
		})
	}, 640, 400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	field, ok := tt.AccessByRole(ui.RoleTextField, "main.go")
	if !ok {
		t.Fatal("missing FileView code editor")
	}
	tt.ClickAt(field.Bounds.Center())
	tt.Type("// edit\n")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Save"); !ok {
		t.Fatal("expected Save button when code buffer is dirty")
	}
	if _, ok := tt.Find("Unsaved changes"); !ok {
		t.Fatal("expected dirty dot when code buffer is dirty")
	}

	// Explicit save via button must clear dirty dot and Save button without a new host snapshot.
	if err := tt.Click("Save"); err != nil {
		t.Fatalf("click Save: %v", err)
	}
	tt.Frame()
	if len(saves) != 1 {
		t.Fatalf("saves=%d, want 1", len(saves))
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Save"); ok {
		t.Fatal("Save button remained visible after explicit save")
	}
	if _, ok := tt.Find("Unsaved changes"); ok {
		t.Fatal("dirty dot remained visible after explicit save")
	}

	// Dirty draft + newer host revision + plain Refresh must keep editor focused.
	tt.ClickAt(field.Bounds.Center())
	tt.Type("// draft\n")
	tt.Frame()
	if !state.Code.Focused() {
		t.Fatal("expected editor focused before host revision update")
	}
	docSig.Set(&threadpanel.FileDocument{
		Path:     "main.go",
		Revision: "r2",
		Content:  "package remote\n",
	})
	tt.Frame()
	if !state.Code.Focused() {
		t.Fatal("host revision update blurred focused dirty editor")
	}
	state.Refresh()
	tt.Frame()
	if !state.Code.Focused() {
		t.Fatal("plain Refresh blurred focused dirty editor")
	}
	if !strings.Contains(state.Code.Buffer.String(), "// draft") {
		t.Fatalf("dirty draft was lost: %q", state.Code.Buffer.String())
	}
}

func TestFilesPanelRevealActiveInitiallyHiddenAndClosedLastDoc(t *testing.T) {
	makeTree := func() []*filetree.FileNode {
		return []*filetree.FileNode{
			{
				ID:        "src",
				Path:      "src",
				Name:      "src",
				Directory: true,
				Loaded:    true,
				Children: []*filetree.FileNode{
					{ID: "src/app.go", Path: "src/app.go", Name: "app.go"},
				},
			},
		}
	}

	t.Run("InitiallyHiddenPanel", func(t *testing.T) {
		var state threadpanel.FilesState
		hidden := ui.NewSignal(true)
		data := ui.NewSignal(&threadpanel.FilesData{
			Tree:      makeTree(),
			OpenFiles: []string{"src/app.go"},
			Document:  &threadpanel.FileDocument{Path: "src/app.go", Revision: "1", Content: "package src\n"},
		})
		tt := panelTester(t, func() {
			ui.Column().Style(s.Size(s.Fill)).Hidden(hidden).Children(func() {
				threadpanel.FilesPanel(&state, data, threadpanel.FilesOptions{
					Width: 720,
				})
			})
		}, 760, 500, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		// RevealActive while initially hidden (sawInView never true) must be ignored.
		state.RevealActive(true)
		tt.Frame()
		if len(state.Tree.Nodes) > 0 && state.Tree.Nodes[0].Expanded {
			t.Fatal("RevealActive bypassed hidden check when panel started hidden")
		}

		// Showing panel later must not replay stale reveal.
		hidden.Set(false)
		tt.Frame()
		tt.Frame()
		if len(state.Tree.Nodes) > 0 && state.Tree.Nodes[0].Expanded {
			t.Fatal("stale RevealActive replayed when initially-hidden panel became visible")
		}

		// RevealActive while actually visible expands the parent directory.
		state.RevealActive(true)
		tt.Frame()
		if len(state.Tree.Nodes) == 0 || !state.Tree.Nodes[0].Expanded {
			t.Fatal("RevealActive did not expand parent dir once panel became visible")
		}
	})

	t.Run("ClosedLastDocumentDoesNotFallbackToSelectedPath", func(t *testing.T) {
		var state threadpanel.FilesState
		data := ui.NewSignal(&threadpanel.FilesData{
			Tree:      makeTree(),
			OpenFiles: []string{"src/app.go"},
			Document:  &threadpanel.FileDocument{Path: "src/app.go", Revision: "1", Content: "package src\n"},
		})
		tt := panelTester(t, func() {
			threadpanel.FilesPanel(&state, data, threadpanel.FilesOptions{Width: 720})
		}, 760, 500, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		// Close the last document.
		data.Set(&threadpanel.FilesData{Tree: makeTree(), OpenFiles: nil, Document: nil})
		tt.Frame()
		tt.Frame()

		state.RevealActive(true)
		tt.Frame()
		if len(state.Tree.Nodes) > 0 && state.Tree.Nodes[0].Expanded {
			t.Fatal("RevealActive fell back to stale SelectedPath after closing last document")
		}
	})

	t.Run("LatestToggleStateBeforeFlush", func(t *testing.T) {
		var state threadpanel.FilesState
		prefs := threadpanel.FilesPrefs{TreeClosed: false}
		data := ui.NewSignal(&threadpanel.FilesData{
			Tree:      makeTree(),
			OpenFiles: []string{"src/app.go"},
			Document:  &threadpanel.FileDocument{Path: "src/app.go", Revision: "1", Content: "package src\n"},
		})
		tt := panelTester(t, func() {
			threadpanel.FilesPanel(&state, data, threadpanel.FilesOptions{
				Width: 720,
				Prefs: &prefs,
			})
		}, 760, 500, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		// Close tree in prefs and call RevealActive immediately before flush.
		prefs.TreeClosed = true
		state.RevealActive(true)
		tt.Frame()
		if len(state.Tree.Nodes) > 0 && state.Tree.Nodes[0].Expanded {
			t.Fatal("RevealActive ignored latest TreeClosed toggle before flush")
		}
	})
}

func TestThreadPanelsPreserveInputsScrollContainersAndIMEAcrossUpdates(t *testing.T) {
	t.Run("OverviewSearchInputs", func(t *testing.T) {
		var state threadpanel.OverviewState
		mode := ui.NewSignal(theme.AppearanceLight)
		makeData := func(extra string) *threadpanel.OverviewData {
			return &threadpanel.OverviewData{
				Collaborators: []threadpanel.OverviewCollaborator{
					{ID: "c1", Title: "Planner " + extra, Relation: threadpanel.CollabRelationSubagent, Tone: session.Running},
				},
				Artifacts: []threadpanel.Artifact{
					{ID: "a1", Title: "Design " + extra, Kind: threadpanel.ArtifactKindDoc},
				},
			}
		}
		data := ui.NewSignal(makeData("v1"))
		tt := panelTester(t, func() {
			theme.Adopt(mode)
			threadpanel.Overview(&state, data, threadpanel.OverviewOptions{})
		}, 420, 620, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		// Hover Collaboration card header to reveal search trigger, then open search input.
		collabHdr, ok := tt.Find("Collaboration")
		if !ok {
			t.Fatal("missing Collaboration header")
		}
		tt.MoveTo(collabHdr.Center())
		tt.Frame()
		if err := tt.Click("Search collaboration"); err != nil {
			t.Fatalf("open collaboration search: %v; access=%v", err, formatAccess(tt))
		}
		tt.Frame()
		searchField, ok := tt.AccessByRole(ui.RoleTextField, "Search collaboration")
		if !ok {
			t.Fatal("missing collaboration search field")
		}
		tt.ClickAt(searchField.Bounds.Center())
		tt.Compose("pla", 3)
		tt.Frame()
		clientBefore := tt.TextInputState().Client
		if clientBefore == nil {
			t.Fatal("missing active text input client on Overview search input")
		}

		// Trigger data, theme, and locale updates while composing.
		data.Set(makeData("v2"))
		tt.Frame()
		mode.Set(theme.AppearanceDark)
		tt.Frame()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		if tt.TextInputState().Client != clientBefore {
			t.Fatal("Overview collaboration SearchInput remounted across data/theme/locale updates")
		}
		tt.Type("Planner")
		tt.Frame()
		if !strings.Contains(state.CollaborationQuery, "Planner") {
			t.Fatalf("Overview search IME commit lost: query=%q", state.CollaborationQuery)
		}
	})

	t.Run("ChangesScrollAndAnnotationIME", func(t *testing.T) {
		var state threadpanel.ChangesState
		mode := ui.NewSignal(theme.AppearanceLight)
		makeData := func(extraFile bool) *threadpanel.ChangesData {
			files := []threadpanel.ChangeFile{
				{
					Path:     "internal/core/engine.go",
					Revision: "rev-1",
					Added:    2,
					Deleted:  1,
					OldText:  "package core\n\nfunc Run() int {\n\treturn 1\n}\n",
					NewText:  "package core\n\nfunc Run() int {\n\treturn 2\n}\n",
					Language: "go",
				},
			}
			if extraFile {
				files = append(files, threadpanel.ChangeFile{
					Path:     "internal/core/extra.go",
					Revision: "rev-extra",
					Added:    1,
					OldText:  "package core\n",
					NewText:  "package core\nvar x = 1\n",
					Language: "go",
				})
			}
			return &threadpanel.ChangesData{
				Scope: threadpanel.ChangeScopeUncommitted,
				Files: files,
			}
		}
		var panelRoot ui.Element
		data := ui.NewSignal(makeData(false))
		state.SetExpanded("internal/core/engine.go", true)
		tt := panelTester(t, func() {
			theme.Adopt(mode)
			panelRoot = threadpanel.ChangesPanel(&state, data, threadpanel.ChangesOptions{
				Width:     860,
				OnAddNote: func(threadpanel.ChangeReviewNote) {},
			})
		}, 860, 620, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		// Open inline draft annotation input on line 4.
		var lineY, textX float32
		for _, a := range tt.AccessAll() {
			if a.Name == "\treturn 1" && a.Bounds.H > 0 {
				textX, lineY = a.Bounds.X, a.Bounds.Y+a.Bounds.H/2
				break
			}
		}
		if lineY == 0 {
			t.Fatal("missing diff line to open annotation")
		}
		tt.MoveTo(ui.Point{X: textX + 40, Y: lineY})
		tt.Frame()
		tt.ClickAt(ui.Point{X: max(float32(4), textX-12), Y: lineY})
		tt.Frame()
		if err := tt.Click("Add note"); err != nil {
			t.Fatalf("open annotation draft: %v", err)
		}
		tt.Frame()

		noteField, ok := tt.AccessByRole(ui.RoleTextField, "Add note")
		if !ok {
			t.Fatal("missing inline annotation input")
		}
		tt.ClickAt(noteField.Bounds.Center())
		tt.Compose("zhu", 3)
		tt.Frame()
		rootBefore := panelRoot
		clientBefore := tt.TextInputState().Client
		streamScrollBefore := state.Scroll
		if clientBefore == nil || streamScrollBefore == nil {
			t.Fatal("missing annotation client or stream scroll state")
		}

		// Trigger data and theme updates while composing: annotation TextArea & IME preedit survive.
		data.Set(makeData(true))
		tt.Frame()
		if tt.TextInputState().Client != clientBefore {
			t.Fatal("ChangesPanel annotation input remounted on data update")
		}
		mode.Set(theme.AppearanceDark)
		tt.Frame()
		if tt.TextInputState().Client != clientBefore {
			t.Fatal("ChangesPanel annotation input remounted on theme update")
		}
		tt.Type("批注")
		tt.Frame()
		afterCommit, ok := tt.AccessByRole(ui.RoleTextField, "Add note")
		if !ok || !strings.Contains(afterCommit.Value, "批注") {
			t.Fatalf("annotation IME commit lost across data/theme updates; ok=%v value=%q", ok, afterCommit.Value)
		}

		// Locale update preserves ChangesPanel root, scroll container, and draft text.
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if panelRoot != rootBefore {
			t.Fatal("ChangesPanel root remounted on locale update")
		}
		if state.Scroll != streamScrollBefore {
			t.Fatal("ChangesPanel stream scroll state was replaced on locale update")
		}
		afterLocale, ok := tt.AccessByRole(ui.RoleTextField, "添加批注")
		if !ok || !strings.Contains(afterLocale.Value, "批注") {
			t.Fatalf("annotation draft text lost on locale update; ok=%v value=%q", ok, afterLocale.Value)
		}
	})

	t.Run("ArtifactsScrollStability", func(t *testing.T) {
		var state threadpanel.ArtifactsState
		mode := ui.NewSignal(theme.AppearanceLight)
		makeData := func(suffix string) *threadpanel.ArtifactsData {
			items := make([]threadpanel.Artifact, 0, 12)
			for i := range 12 {
				id := "art-" + string(rune('a'+i))
				items = append(items, threadpanel.Artifact{
					ID:    id,
					Title: "Artifact " + id + " " + suffix,
					Kind:  threadpanel.ArtifactKindDoc,
					Revisions: []threadpanel.ArtifactRevision{
						{ID: "r1", Path: id + ".md", Content: "# " + id + "\n\n" + strings.Repeat("body line\n", 20)},
					},
				})
			}
			return &threadpanel.ArtifactsData{Items: items}
		}
		data := ui.NewSignal(makeData("v1"))
		state.SelectedID = "art-a"
		tt := panelTester(t, func() {
			theme.Adopt(mode)
			threadpanel.ArtifactsPanel(&state, data, threadpanel.ArtifactsOptions{Width: 760})
		}, 760, 320, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		if state.ListScroll == nil || state.PreviewScroll == nil {
			t.Fatal("missing ArtifactsPanel scroll states")
		}
		listScrollBefore := state.ListScroll
		previewScrollBefore := state.PreviewScroll
		state.ListScroll.ScrollTo(0, 60)
		state.PreviewScroll.ScrollTo(0, 80)
		tt.Frame()

		data.Set(makeData("v2"))
		tt.Frame()
		mode.Set(theme.AppearanceDark)
		tt.Frame()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		if state.ListScroll != listScrollBefore || state.PreviewScroll != previewScrollBefore {
			t.Fatal("ArtifactsPanel scroll states replaced across updates")
		}
		if ui.Untrack(state.ListScroll.Y) == 0 || ui.Untrack(state.PreviewScroll.Y) == 0 {
			t.Fatalf("ArtifactsPanel scroll offsets reset: listY=%.1f previewY=%.1f", ui.Untrack(state.ListScroll.Y), ui.Untrack(state.PreviewScroll.Y))
		}
	})
}

func TestFilesPanelImagePreviewRefreshesOnWidthOnlyResize(t *testing.T) {
	var state threadpanel.FilesState
	bmp := solidTestBitmap(800, 400, color.RGBA{R: 60, G: 140, B: 220, A: 255})
	data := ui.NewSignal(&threadpanel.FilesData{
		RootPath: "/ws",
		Document: &threadpanel.FileDocument{
			Path:  "banner.png",
			Kind:  threadpanel.FileKindImage,
			Image: bmp,
		},
	})
	tt := panelTester(t, func() {
		threadpanel.FilesPanel(&state, data, threadpanel.FilesOptions{
			Prefs: &threadpanel.FilesPrefs{TreeClosed: true},
		})
	}, 360, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	findThumb := func() ui.AccessInfo {
		t.Helper()
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleButton && strings.Contains(a.Name, "banner.png") && a.Bounds.Y > 80 {
				return a
			}
		}
		t.Fatalf("missing image thumbnail button; access=%v", formatAccess(tt))
		return ui.AccessInfo{}
	}
	thumbBefore := findThumb()

	// Width-only resize (height unchanged at 520) must refresh the thumbnail frame width.
	tt.Resize(760, 520)
	tt.Frame()
	tt.Frame()

	thumbAfter := findThumb()
	if thumbAfter.Bounds.W <= thumbBefore.Bounds.W+100 {
		t.Fatalf("image thumbnail width did not refresh on width-only resize: before=%.1f after=%.1f", thumbBefore.Bounds.W, thumbAfter.Bounds.W)
	}
}

func TestArtifactViewRevisionLookupDeduplicated(t *testing.T) {
	var state threadpanel.ArtifactViewState
	revs := []threadpanel.ArtifactRevision{
		{ID: "r1", Path: "docs/v1.md", Content: "first body", Summary: "first summary", SizeLabel: "1 KB"},
		{ID: "r2", Path: "docs/v2.md", Content: "second body", Summary: "second summary", SizeLabel: "2 KB"},
		{ID: "r3", Path: "docs/v3.md", Content: "third body", Summary: "third summary", SizeLabel: "3 KB"},
	}
	revSig := ui.NewSignal(revs[0])
	revReads := 0
	art := ui.NewSignal(&threadpanel.Artifact{
		ID:        "spec",
		Title:     "Architecture Spec",
		Kind:      threadpanel.ArtifactKindPage,
		Revisions: revs,
	})
	_ = icons.FileText()
	tt := panelTester(t, func() {
		threadpanel.ArtifactView(&state, art, threadpanel.ArtifactViewOptions{
			Revision: func() threadpanel.ArtifactRevision {
				revReads++
				return revSig.Get()
			},
		})
	}, 640, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	revReads = 0
	revSig.Set(revs[1])
	tt.Frame()
	if revReads != 1 {
		t.Fatalf("o.Revision read %d times on revision switch, want 1", revReads)
	}
	if !tt.HasText("docs/v2.md") || !tt.HasText("second summary") || !tt.HasText("2 KB") {
		t.Fatalf("ArtifactView fields did not update to r2: texts=%v", tt.Texts())
	}
}
