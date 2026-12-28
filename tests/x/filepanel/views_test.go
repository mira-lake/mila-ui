package filepanel_test

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestStandaloneFileViews(t *testing.T) {
	t.Run("FileView markdown edit save and missing", func(t *testing.T) {
		var st filepanel.ViewState
		defer st.Reset()
		doc := &filepanel.Document{
			Path:     "docs/guide.md",
			Revision: "rev-1",
			Content:  "# Guide\n\nBody text.\n",
		}
		docSig := ui.NewSignal(doc)
		var savedPath, savedBody string
		saveCalls := 0
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
			filepanel.View(&st, docSig, filepanel.ViewOptions{
				RootPath:    prop.Str("/repo"),
				MissingPath: prop.Str("docs/guide.md"),
				OnSave: func(req filepanel.SaveRequest, complete func(string, error)) {
					path, body := req.Path, req.Content
					defer complete("", nil)

					saveCalls++
					savedPath = path
					savedBody = body
				},
			}).Key("fv")
		}, 760, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		if !tt.HasText("guide.md") || !tt.HasText("docs") {
			t.Fatalf("expected file identity in unified header, texts=%v", tt.Texts())
		}
		if err := tt.Click("File view options"); err != nil {
			t.Fatalf("open View options menu: %v", err)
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
			t.Fatalf("click Save on Markdown View: %v", err)
		}
		tt.Frame()
		if saveCalls != 1 || savedPath != "docs/guide.md" || !strings.Contains(savedBody, "Updated ") {
			t.Fatalf("OnSave = (%d, %q, %q), want 1 call on docs/guide.md containing Updated", saveCalls, savedPath, savedBody)
		}
		if st.Markdown.Dirty() {
			t.Fatal("expected Markdown draft clean after OnSave")
		}

		docSig.Set(nil)
		tt.Frame()
		if !tt.HasText("File not found") {
			t.Fatal("nil doc should show File not found state")
		}
	})

	t.Run("FileView stale markdown draft does not auto-save over newer revision", func(t *testing.T) {
		var st filepanel.ViewState
		prefs := filepanel.Prefs{AutoSave: true}
		defer st.Reset()

		doc := &filepanel.Document{
			Path:     "docs/spec.md",
			Revision: "rev-1",
			Content:  "initial text\n",
		}
		docSig := ui.NewSignal(doc)
		saveCalls := 0
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
			filepanel.View(&st, docSig, filepanel.ViewOptions{
				Prefs: &prefs,
				OnSave: func(req filepanel.SaveRequest, complete func(string, error)) {
					saveCalls++
					complete("", nil)
				},
			}).Key("fv-stale")
		}, 760, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		// Focus the Markdown editor body and type to exercise the real OnChange -> AutoSave path.
		clickEditorBody(t, tt, doc.Path)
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
		docSig.Set(&filepanel.Document{
			Path:     "docs/spec.md",
			Revision: "rev-2",
			Content:  "server newer text\n",
		})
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
		var st filepanel.ViewState
		defer st.Reset()
		doc := &filepanel.Document{
			Path:     "public/index.html",
			Revision: "h1",
			Content:  "<h1>Hello</h1>\n",
		}
		changeCalls := 0
		var savedBody string
		saveCalls := 0
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
			filepanel.View(&st, ui.NewSignal(doc), filepanel.ViewOptions{
				OnChange: func(_, _ string) { changeCalls++ },
				OnSave: func(req filepanel.SaveRequest, complete func(string, error)) {
					body := req.Content
					defer complete("", nil)

					saveCalls++
					savedBody = body
				},
			}).Key("fv-html")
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
		checkEditDescriptions(t, tt, "Undo", "Redo", "Save")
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
		var imgSt filepanel.ViewState
		defer imgSt.Reset()
		imgDoc := &filepanel.Document{
			Path:     "assets/missing.png",
			Revision: "i1",
		}
		imgTT := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
			filepanel.View(&imgSt, ui.NewSignal(imgDoc), filepanel.ViewOptions{}).Key("fv-img")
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
			doc      *filepanel.Document
			wantText string
		}{
			{
				name: "loading",
				doc:  &filepanel.Document{Path: "pkg/a.go", Loading: true, Content: "ignored"},
			},
			{
				name:     "error",
				doc:      &filepanel.Document{Path: "pkg/a.go", Error: "permission denied", Content: "ignored"},
				wantText: "permission denied",
			},
			{
				name:     "too-large",
				doc:      &filepanel.Document{Path: "pkg/big.log", TooLarge: true, SizeLabel: "18 MB", Content: "ignored"},
				wantText: "18 MB",
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				var st filepanel.ViewState
				prefs := filepanel.Prefs{AutoSave: true}
				defer st.Reset()
				saveCalls := 0
				tt := panelTester(t, func() {
					theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
					filepanel.View(&st, ui.NewSignal(tc.doc), filepanel.ViewOptions{
						Prefs: &prefs,
						OnSave: func(req filepanel.SaveRequest, complete func(string, error)) {
							saveCalls++
							complete("", nil)
						},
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
		var mdSt filepanel.ViewState
		defer mdSt.Reset()
		mdDoc := &filepanel.Document{Path: "docs/note.md", Revision: "r1", Content: "hello\n"}
		mdTT := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
			filepanel.View(&mdSt, ui.NewSignal(mdDoc), filepanel.ViewOptions{}).Key("fv-nowriter-md")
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

		var codeSt filepanel.ViewState
		defer codeSt.Reset()
		codeDoc := &filepanel.Document{Path: "cmd/main.go", Revision: "r1", Content: "package main\n"}
		codeTT := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
			filepanel.View(&codeSt, ui.NewSignal(codeDoc), filepanel.ViewOptions{}).Key("fv-nowriter-code")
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
		var st filepanel.ViewState
		prefs := filepanel.Prefs{AutoSave: true}
		defer st.Reset()
		doc := &filepanel.Document{
			Path:     "cmd/main.go",
			Revision: "r1",
			Content:  "package main\n",
		}
		saveCalls := 0
		var savedPath, savedBody string
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
			filepanel.View(&st, ui.NewSignal(doc), filepanel.ViewOptions{
				Prefs: &prefs,
				OnSave: func(req filepanel.SaveRequest, complete func(string, error)) {
					path, body := req.Path, req.Content
					defer complete("", nil)

					saveCalls++
					savedPath = path
					savedBody = body
				},
			}).Key("fv-code-auto")
		}, 760, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		if _, ok := tt.AccessByRole(ui.RoleMenuButton, "File view options"); !ok {
			t.Fatal("expected File view options menu trigger on standard code View header")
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

	t.Run("Embedded Markdown hides status bar in Panel and View", func(t *testing.T) {
		doc := &filepanel.Document{
			Path:     "README.md",
			Revision: "r1",
			Content:  "# Title\n\nHello world.\n",
		}

		var fvState filepanel.ViewState
		defer fvState.Reset()
		fvTT := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			filepanel.View(&fvState, ui.NewSignal(doc), filepanel.ViewOptions{}).Key("fv-md-no-status")
		}, 720, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		fvTT.SetLocale("en")
		fvTT.Frame()
		fvTT.Frame()
		if !fvTT.HasText("Rich") || !fvTT.HasText("Undo") {
			t.Fatalf("View embedded Markdown editor did not mount; texts=%v", fvTT.Texts())
		}
		if fvTT.HasText("words") || fvTT.HasText("chars") {
			t.Fatalf("View embedded Markdown must hide status bar; texts=%v", fvTT.Texts())
		}

		var fpState filepanel.State
		defer fpState.Reset()
		fpTT := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(theme.TokensOf().Peek().Surface.Canvas)).Children(func() {
				filepanel.Panel(&fpState, ui.NewSignal(&filepanel.Data{
					OpenFiles: []string{"README.md"},
					Document:  doc,
				}), filepanel.Options{Width: 420}).Key("fp-md-no-status")
			})
		}, 420, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		fpTT.SetLocale("en")
		fpTT.Frame()
		fpTT.Frame()
		if !fpTT.HasText("Rich") || !fpTT.HasText("Undo") {
			t.Fatalf("Panel embedded Markdown editor did not mount; texts=%v", fpTT.Texts())
		}
		if fpTT.HasText("words") || fpTT.HasText("chars") {
			t.Fatalf("Panel embedded Markdown must hide status bar; texts=%v", fpTT.Texts())
		}
		img := fpTT.Image()
		// Reference empty canvas color well above the bottom status-bar strip (y=360)
		// so a solid unexpected bottom bar cannot act as its own reference.
		midX := img.Bounds().Dx() / 2
		canvas := img.RGBAAt(midX, 360)
		for y := img.Bounds().Dy() - 32; y < img.Bounds().Dy(); y++ {
			if img.RGBAAt(midX, y) != canvas {
				t.Fatalf("Panel embedded Markdown rendered unexpected bottom status chrome at y=%d", y)
			}
		}
	})
}
