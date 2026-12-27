package filepanel_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

// headerPathShownText reads the visible Row 2 text child immediately following
// the header path button's full-path accessible label in Tester.Texts(), never
// matching Row 1 file tabs.
func headerPathShownText(t *testing.T, tt *ui.Tester, fullPath string) string {
	t.Helper()
	texts := tt.Texts()
	idx := slices.Index(texts, fullPath)
	if idx < 0 || idx+1 >= len(texts) {
		t.Fatalf("missing Row 2 header path button %q and adjacent visible text; texts=%v", fullPath, texts)
	}
	next := texts[idx+1]
	// icons.DrawFileType renders a short monogram ("Go", "TS", etc.) right before
	// the visible path text when the file type uses a text badge.
	if !strings.ContainsAny(next, `/\.…`) && idx+2 < len(texts) {
		return texts[idx+2]
	}
	return next
}

func TestFilesPanelHeaderRelativePathAndTruncation(t *testing.T) {
	modes := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"black", theme.AppearanceBlack},
	}
	for _, mc := range modes {
		for _, locale := range []string{"en", "zh-Hans"} {
			t.Run(mc.name+"-"+locale, func(t *testing.T) {
				copyPath, copiedHint := "Copy path", "Copied"
				copyMenu := "Copy"
				copyRel := "Relative Path"
				openInTab := "Open in Tab"
				if locale == "zh-Hans" {
					copyPath, copiedHint = "复制路径", "已复制"
					copyMenu = "复制"
					copyRel = "相对路径"
					openInTab = "标签页打开"
				}

				const (
					posixRoot = "/home/developer/workspaces/atlas-monorepo/worktrees/inspector-reading"
					alphaRel  = "packages/alpha/internal/review/view.go"
					betaRel   = "packages/beta/internal/review/view.go"
					longName  = "packages/workspace/inspector/very_long_session_reading_controller_handler.tsx"
				)
				state := &filepanel.State{}
				defer state.Reset()
				prefs := &filepanel.Prefs{}
				var copied []string
				var openedInTab []string

				data := filepanel.Data{
					RootPath:  posixRoot,
					Tree:      sampleFilesTree(),
					OpenFiles: []string{alphaRel, betaRel, longName},
					Document: &filepanel.Document{
						Path:     alphaRel,
						Revision: "r1",
						Content:  "package review\n\nfunc Alpha() {}\n",
					},
				}
				opts := filepanel.Options{
					Prefs:       prefs,
					OnCopyPath:  func(v string) { copied = append(copied, v) },
					OnOpenInTab: func(p string) { openedInTab = append(openedInTab, p) },
				}

				tt := newFilesTester(t, state, &data, &opts, mc.mode, 340, 560, locale)

				alphaFull := posixRoot + "/" + alphaRel
				// Row 2 visibly compacts the deep relative path with ellipsis while keeping view.go intact.
				shownAlpha := headerPathShownText(t, tt, alphaFull)
				if !strings.Contains(shownAlpha, "…") || len(shownAlpha) >= len(alphaRel) || strings.Contains(shownAlpha, posixRoot) || !strings.HasSuffix(shownAlpha, "view.go") {
					t.Fatalf("narrow 340 Row 2 path = %q, want compacted relative path with ellipsis preserving view.go (rel=%q)", shownAlpha, alphaRel)
				}

				// Accessible name & tooltip retain the true full path.
				pathBtn, ok := tt.AccessByRole(ui.RoleButton, alphaFull)
				if !ok {
					t.Fatalf("header path button lost full accessible name %q; access=%v", alphaFull, formatAccess(tt))
				}
				if want := alphaFull + " — " + copyPath; pathBtn.Description != want {
					t.Errorf("path description = %q, want %q", pathBtn.Description, want)
				}

				// Left-click copies the real absolute path.
				tt.ClickAt(pathBtn.Bounds.Center())
				tt.Frame()
				if info, ok := tt.AccessByRole(ui.RoleButton, alphaFull); !ok || info.Description != copiedHint+": "+alphaFull {
					t.Errorf("copied path description = %q, want one receipt and full path", info.Description)
				}
				if got := tt.Clipboard(); got != alphaFull {
					t.Fatalf("left-click clipboard = %q, want %q", got, alphaFull)
				}
				if len(copied) != 1 || copied[0] != alphaFull {
					t.Fatalf("OnCopyPath = %v, want [%q]", copied, alphaFull)
				}

				// Right-click -> Copy -> Relative Path copies true relative path.
				if err := tt.RightClick(alphaFull); err != nil {
					t.Fatalf("right-click header path: %v", err)
				}
				tt.Frame()
				if err := tt.Click(copyMenu); err != nil {
					t.Fatalf("open %q submenu: %v", copyMenu, err)
				}
				tt.Frame()
				if err := tt.Click(copyRel); err != nil {
					t.Fatalf("click %q: %v", copyRel, err)
				}
				tt.Frame()
				if got := tt.Clipboard(); got != alphaRel {
					t.Fatalf("right-click relative path = %q, want %q", got, alphaRel)
				}

				// Right-click -> Open in Tab forwards exact document path.
				if err := tt.RightClick(alphaFull); err != nil {
					t.Fatalf("right-click header path for open in tab: %v", err)
				}
				tt.Frame()
				if err := tt.Click(openInTab); err != nil {
					t.Fatalf("click %q: %v", openInTab, err)
				}
				tt.Frame()
				if len(openedInTab) != 1 || openedInTab[0] != alphaRel {
					t.Fatalf("OnOpenInTab = %v, want [%q]", openedInTab, alphaRel)
				}

				// Same filename in a different directory (betaRel): wide 760 shows exact full relative path.
				data.Document = &filepanel.Document{
					Path:     betaRel,
					Revision: "r1",
					Content:  "package review\n\nfunc Beta() {}\n",
				}
				state.Refresh()
				tt.Resize(760, 560)
				tt.Frame()
				tt.Frame()
				betaFull := posixRoot + "/" + betaRel
				if shownBeta := headerPathShownText(t, tt, betaFull); shownBeta != betaRel {
					t.Fatalf("wide 760 Row 2 path = %q, want exact relative path %q", shownBeta, betaRel)
				}
				betaBtn, ok := tt.AccessByRole(ui.RoleButton, betaFull)
				if !ok || !strings.Contains(betaBtn.Description, betaFull) {
					t.Fatalf("same-filename directory switch lost beta full path: ok=%v desc=%q", ok, betaBtn.Description)
				}
				// Right-side docked tree remains open (not collapsed).
				if prefs.TreeClosed {
					t.Fatal("path header update must not collapse the right-side file tree")
				}

				// Edit active file (create unsaved draft), then resize narrow <-> wide and click-copy:
				// draft must stay intact and tree stays open.
				state.Code.Buffer.Set("package review\n\nfunc BetaDraft() {}\n")
				tt.Frame()
				tt.Resize(340, 560)
				tt.Frame()
				tt.Frame()
				betaBtn, _ = tt.AccessByRole(ui.RoleButton, betaFull)
				tt.ClickAt(betaBtn.Bounds.Center())
				tt.Frame()
				if got := tt.Clipboard(); got != betaFull {
					t.Fatalf("beta left-click clipboard = %q, want %q", got, betaFull)
				}
				if !state.HasUnsavedChanges(betaRel) || !strings.Contains(state.Code.Buffer.String(), "BetaDraft") {
					t.Fatal("header path interaction altered or discarded unsaved draft")
				}
				if prefs.TreeClosed {
					t.Fatal("header path interaction collapsed right-side file tree")
				}

				// Ultra-long filename at narrow 340 DIP compacts with ellipsis while preserving .tsx extension.
				data.Document = &filepanel.Document{
					Path:     longName,
					Revision: "r1",
					Content:  "export const x = 1;\n",
				}
				state.Refresh()
				tt.Frame()
				tt.Frame()
				longFull := posixRoot + "/" + longName
				shownLong := headerPathShownText(t, tt, longFull)
				if !strings.Contains(shownLong, "…") || len(shownLong) >= len(longName) || strings.Contains(shownLong, posixRoot) || !strings.HasSuffix(shownLong, ".tsx") {
					t.Fatalf("narrow 340 ultra-long Row 2 path = %q, want compacted text preserving .tsx", shownLong)
				}
			})
		}
	}
}

func TestFilesPanelHeaderPathPOSIXAndWindowsHotUpdates(t *testing.T) {
	t.Run("posix-absolute-doc-and-root-swap", func(t *testing.T) {
		state := &filepanel.State{}
		defer state.Reset()
		const (
			rootA = "/workspace/team/alpha"
			rootB = "/workspace/team/beta"
			rel   = "services/payments/handlers/view.go"
		)
		var opened []string
		data := filepanel.Data{
			RootPath: rootA,
			Tree:     sampleFilesTree(),
			Document: &filepanel.Document{
				Path:     rootA + "/" + rel,
				Revision: "r1",
				Content:  "package handlers\n",
			},
		}
		opts := filepanel.Options{
			OnOpenInTab: func(p string) { opened = append(opened, p) },
		}
		tt := newFilesTester(t, state, &data, &opts, theme.AppearanceDark, 340, 520, "en")

		fullA := rootA + "/" + rel
		shownA := headerPathShownText(t, tt, fullA)
		if !strings.Contains(shownA, "…") || len(shownA) >= len(rel) || strings.Contains(shownA, rootA) || !strings.HasSuffix(shownA, "view.go") {
			t.Fatalf("narrow 340 absolute POSIX doc Row 2 path = %q, want compacted relative path preserving view.go", shownA)
		}

		// Hot-swap RootPath + Document.Path -> full path and relative copy update immediately.
		data.RootPath = rootB
		data.Document = &filepanel.Document{
			Path:     rel,
			Revision: "r2",
			Content:  "package handlers\n",
		}
		state.Refresh()
		tt.Frame()
		fullB := rootB + "/" + rel
		if err := tt.Click(fullB); err != nil {
			t.Fatalf("click hot-updated full path %q: %v", fullB, err)
		}
		tt.Frame()
		if got := tt.Clipboard(); got != fullB {
			t.Fatalf("hot-updated clipboard = %q, want %q", got, fullB)
		}
		if err := tt.RightClick(fullB); err != nil {
			t.Fatalf("right-click hot-updated path: %v", err)
		}
		tt.Frame()
		if err := tt.Click("Open in Tab"); err != nil {
			t.Fatalf("open in tab after hot update: %v", err)
		}
		tt.Frame()
		if len(opened) != 1 || opened[0] != rel {
			t.Fatalf("OnOpenInTab after hot update = %v, want [%q]", opened, rel)
		}
	})

	t.Run("windows-style-paths-preserve-separator-and-full-copy", func(t *testing.T) {
		state := &filepanel.State{}
		defer state.Reset()
		const (
			winRoot = `C:\Users\dev\workspaces\atlas-project`
			winRel  = `packages\service\internal\review\view.go`
			winFull = `C:\Users\dev\workspaces\atlas-project\packages\service\internal\review\view.go`
		)
		var copied, opened []string
		data := filepanel.Data{
			RootPath: winRoot,
			Tree:     sampleFilesTree(),
			Document: &filepanel.Document{
				Path:     winFull,
				Revision: "r1",
				Content:  "package review\n",
			},
		}
		opts := filepanel.Options{
			OnCopyPath:  func(v string) { copied = append(copied, v) },
			OnOpenInTab: func(p string) { opened = append(opened, p) },
		}
		tt := newFilesTester(t, state, &data, &opts, theme.AppearanceLight, 340, 520, "en")

		shownWin := headerPathShownText(t, tt, winFull)
		if !strings.Contains(shownWin, "…") || len(shownWin) >= len(winRel) || strings.Contains(shownWin, `C:\Users`) || !strings.HasSuffix(shownWin, `\view.go`) {
			t.Fatalf("narrow 340 Windows Row 2 path = %q, want compacted backslash path preserving \\view.go", shownWin)
		}
		if err := tt.Click(winFull); err != nil {
			t.Fatalf("click Windows header path: %v", err)
		}
		tt.Frame()
		if got := tt.Clipboard(); got != winFull {
			t.Fatalf("Windows click clipboard = %q, want %q", got, winFull)
		}
		if err := tt.RightClick(winFull); err != nil {
			t.Fatalf("right-click Windows path: %v", err)
		}
		tt.Frame()
		if err := tt.Click("Copy"); err != nil {
			t.Fatalf("open Windows Copy submenu: %v", err)
		}
		tt.Frame()
		if err := tt.Click("Relative Path"); err != nil {
			t.Fatalf("click Windows Relative Path: %v", err)
		}
		tt.Frame()
		if got := tt.Clipboard(); got != winRel {
			t.Fatalf("Windows relative path copy = %q, want %q", got, winRel)
		}
		if err := tt.RightClick(winFull); err != nil {
			t.Fatalf("right-click Windows path for Open in Tab: %v", err)
		}
		tt.Frame()
		if err := tt.Click("Open in Tab"); err != nil {
			t.Fatalf("click Windows Open in Tab: %v", err)
		}
		tt.Frame()
		if len(opened) != 1 || opened[0] != winFull {
			t.Fatalf("Windows OnOpenInTab = %v, want [%q]", opened, winFull)
		}
		if len(copied) != 2 || copied[0] != winFull || copied[1] != winRel {
			t.Fatalf("Windows OnCopyPath = %v, want [%q %q]", copied, winFull, winRel)
		}
	})
}
