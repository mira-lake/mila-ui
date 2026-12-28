package filepanel_test

import (
	"image/color"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestFileViewAndFilesPanelPreviewIdentityAndLightboxReset(t *testing.T) {
	img1 := solidTestBitmap(32, 32, color.RGBA{R: 220, G: 40, B: 40, A: 255})
	img2 := solidTestBitmap(32, 32, color.RGBA{R: 40, G: 40, B: 220, A: 255})

	t.Run("FileViewImageAndHTML", func(t *testing.T) {
		var state filepanel.ViewState
		rootSig := ui.NewSignal("/ws-a")
		docSig := ui.NewSignal(&filepanel.Document{
			Path:         "logo.png",
			Revision:     "r1",
			Image:        img1,
			ImageCaption: "cap-1",
		})
		var htmlRenders []string
		tt := panelTester(t, func() {
			filepanel.View(&state, docSig, filepanel.ViewOptions{
				RootPath: rootSig.Get,
				RenderHTML: func(d filepanel.Document) {
					htmlRenders = append(htmlRenders, rootSig.Peek()+":"+d.Revision+":"+d.Content)
					ui.Text("html:" + d.Content)
				},
			})
		}, 600, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()
		tt.Frame()

		openLightbox := func() imageviewer.Origin {
			t.Helper()
			tt.Frame()
			if err := tt.Click("Inspect image: logo.png"); err != nil {
				t.Fatalf("click View image thumbnail: %v; access=%v", err, formatAccess(tt))
			}
			tt.Frame()
			if !state.ImageViewer.IsOpen() {
				t.Fatal("clicking View image thumbnail did not open lightbox")
			}
			got := state.ImageViewer.Current().Origin
			want := imageviewer.Origin{Source: filepanel.DefaultViewSource, Item: "logo.png"}
			if got != want {
				t.Fatalf("View thumbnail emitted Origin = %+v, want %+v", got, want)
			}
			return got
		}

		// Same path & revision, new image source -> closes lightbox and updates preview.
		openLightbox()
		docSig.Set(&filepanel.Document{Path: "logo.png", Revision: "r1", Image: img2, ImageCaption: "cap-1"})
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
		docSig.Set(&filepanel.Document{Path: "logo.png", Revision: "r2", Image: img2, ImageCaption: "cap-1"})
		tt.Frame()
		if state.ImageViewer.IsOpen() {
			t.Fatal("revision bump did not close open lightbox")
		}

		// HTML preview swaps by revision, root, and immutable document source.
		docSig.Set(&filepanel.Document{Path: "index.html", Revision: "h1", Content: "v1"})
		tt.Frame()
		docSig.Set(&filepanel.Document{Path: "index.html", Revision: "h2", Content: "v2"})
		tt.Frame()
		rootSig.Set("/ws-c")
		tt.Frame()
		docSig.Set(&filepanel.Document{Path: "index.html", Revision: "h2", Content: "v3"})
		tt.Frame()
		if !tt.HasText("html:v3") || len(htmlRenders) < 4 {
			t.Fatalf("HTML preview missed updates: renders=%v hasV3=%v", htmlRenders, tt.HasText("html:v3"))
		}
	})

	t.Run("PanelImageTreeSourceAndHTML", func(t *testing.T) {
		var state filepanel.State
		var reads []filetree.FileTreeRead
		tree := []*filetree.FileNode{
			{ID: "dir-assets", Name: "assets", Path: "assets", Directory: true, Loaded: false},
			{ID: "file-logo", Name: "logo.png", Path: "logo.png"},
		}
		dataSig := ui.NewSignal(&filepanel.Data{
			RootPath: "/ws-a",
			Tree:     tree,
			Document: &filepanel.Document{Path: "logo.png", Revision: "r1", Image: img1},
		})
		tt := panelTester(t, func() {
			filepanel.Panel(&state, dataSig, filepanel.Options{
				Width: 760,
				Prefs: &filepanel.Prefs{},
				OnReadDir: func(req filetree.FileTreeRead) {
					reads = append(reads, req)
				},
			})
		}, 760, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		// Expanding a directory emits OnReadDir with Panel's real default FileRef.Source.
		if err := tt.Click("assets"); err != nil {
			t.Fatalf("click assets directory: %v", err)
		}
		tt.Frame()
		if len(reads) == 0 || reads[0].Item.Ref.Source != filepanel.DefaultSource || reads[0].Item.Ref.Root != "/ws-a" {
			t.Fatalf("Panel file tree emitted OnReadDir FileRef = %+v, want Source=%q Root=%q", reads, filepanel.DefaultSource, "/ws-a")
		}

		// Click the real rendered thumbnail to open the lightbox and verify its emitted Origin.
		tt.Frame()
		if err := tt.Click("Inspect image: logo.png"); err != nil {
			t.Fatalf("click Panel image thumbnail: %v; access=%v", err, formatAccess(tt))
		}
		tt.Frame()
		if !state.ImageViewer.IsOpen() {
			t.Fatal("clicking Panel image thumbnail did not open lightbox")
		}
		gotOrigin := state.ImageViewer.Current().Origin
		wantOrigin := imageviewer.Origin{Source: filepanel.DefaultSource, Item: "logo.png"}
		if gotOrigin != wantOrigin {
			t.Fatalf("Panel thumbnail emitted Origin = %+v, want %+v", gotOrigin, wantOrigin)
		}
		dataSig.Set(&filepanel.Data{
			RootPath: "/ws-a",
			Tree:     tree,
			Document: &filepanel.Document{Path: "logo.png", Revision: "r1", Image: img2},
		})
		tt.Frame()
		if state.ImageViewer.IsOpen() {
			t.Fatal("Panel image source swap did not close open lightbox")
		}

		// HTML RenderPreview swap with identical path & revision must render the new closure.
		dataSig.Set(&filepanel.Data{
			RootPath: "/ws-a",
			Document: &filepanel.Document{
				Path:          "preview.html",
				Revision:      "h1",
				RenderPreview: func() { ui.Text("preview-v1") },
			},
		})
		tt.Frame()
		if !tt.HasText("preview-v1") {
			t.Fatal("missing initial HTML RenderPreview")
		}
		dataSig.Set(&filepanel.Data{
			RootPath: "/ws-a",
			Document: &filepanel.Document{
				Path:          "preview.html",
				Revision:      "h1",
				RenderPreview: func() { ui.Text("preview-v2") },
			},
		})
		tt.Frame()
		if !tt.HasText("preview-v2") || tt.HasText("preview-v1") {
			t.Fatalf("Panel HTML RenderPreview stayed stale: texts=%v", tt.Texts())
		}

		// Cross-root switch with identical path & revision must re-render.
		dataSig.Set(&filepanel.Data{
			RootPath: "/ws-b",
			Document: &filepanel.Document{
				Path:          "preview.html",
				Revision:      "h1",
				RenderPreview: func() { ui.Text("preview-root-b") },
			},
		})
		tt.Frame()
		if !tt.HasText("preview-root-b") {
			t.Fatalf("Panel cross-root HTML preview stayed stale: texts=%v", tt.Texts())
		}
	})
}

func TestFilesPanelRootSwitchPreservesViewerResizeTracking(t *testing.T) {
	var state filepanel.State
	data := ui.NewSignal(&filepanel.Data{
		RootPath: "/repo-a",
		Document: &filepanel.Document{Path: "main.go", Revision: "1", Content: "package a\n"},
	})
	tt := panelTester(t, func() {
		filepanel.Panel(&state, data, filepanel.Options{
			Prefs: &filepanel.Prefs{TreeClosed: true},
		})
	}, 720, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Switch root while panel stays mounted (bodyMode unchanged).
	data.Set(&filepanel.Data{
		RootPath: "/repo-b",
		Document: &filepanel.Document{Path: "main.go", Revision: "1", Content: "package b\n"},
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
	var state filepanel.ViewState
	var saves []string
	docSig := ui.NewSignal(&filepanel.Document{
		Path:     "main.go",
		Revision: "r1",
		Content:  "package main\n",
	})
	tt := panelTester(t, func() {
		filepanel.View(&state, docSig, filepanel.ViewOptions{
			OnSave: func(req filepanel.SaveRequest, complete func(string, error)) {
				path, content := req.Path, req.Content
				defer complete("", nil)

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
		t.Fatal("missing View code editor")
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
	docSig.Set(&filepanel.Document{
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
		var state filepanel.State
		hidden := ui.NewSignal(true)
		data := ui.NewSignal(&filepanel.Data{
			Tree:      makeTree(),
			OpenFiles: []string{"src/app.go"},
			Document:  &filepanel.Document{Path: "src/app.go", Revision: "1", Content: "package src\n"},
		})
		tt := panelTester(t, func() {
			ui.Column().Style(s.Size(s.Fill)).Hidden(hidden).Children(func() {
				filepanel.Panel(&state, data, filepanel.Options{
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
		var state filepanel.State
		data := ui.NewSignal(&filepanel.Data{
			Tree:      makeTree(),
			OpenFiles: []string{"src/app.go"},
			Document:  &filepanel.Document{Path: "src/app.go", Revision: "1", Content: "package src\n"},
		})
		tt := panelTester(t, func() {
			filepanel.Panel(&state, data, filepanel.Options{Width: 720})
		}, 760, 500, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		// Close the last document.
		data.Set(&filepanel.Data{Tree: makeTree(), OpenFiles: nil, Document: nil})
		tt.Frame()
		tt.Frame()

		state.RevealActive(true)
		tt.Frame()
		if len(state.Tree.Nodes) > 0 && state.Tree.Nodes[0].Expanded {
			t.Fatal("RevealActive fell back to stale SelectedPath after closing last document")
		}
	})

	t.Run("LatestToggleStateBeforeFlush", func(t *testing.T) {
		var state filepanel.State
		prefs := filepanel.Prefs{TreeClosed: false}
		data := ui.NewSignal(&filepanel.Data{
			Tree:      makeTree(),
			OpenFiles: []string{"src/app.go"},
			Document:  &filepanel.Document{Path: "src/app.go", Revision: "1", Content: "package src\n"},
		})
		tt := panelTester(t, func() {
			filepanel.Panel(&state, data, filepanel.Options{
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

func TestFilesPanelImagePreviewRefreshesOnWidthOnlyResize(t *testing.T) {
	var state filepanel.State
	bmp := solidTestBitmap(800, 400, color.RGBA{R: 60, G: 140, B: 220, A: 255})
	data := ui.NewSignal(&filepanel.Data{
		RootPath: "/ws",
		Document: &filepanel.Document{
			Path:  "banner.png",
			Kind:  filepanel.KindImage,
			Image: bmp,
		},
	})
	tt := panelTester(t, func() {
		filepanel.Panel(&state, data, filepanel.Options{
			Prefs: &filepanel.Prefs{TreeClosed: true},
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
