package threadpanel_test

import (
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestCollaborationRowTabExitsLastAction(t *testing.T) {
	var state threadpanel.CollaborationState
	prefs := threadpanel.CollaborationPrefs{Filter: threadpanel.CollabFilterAll}
	data := sampleCollabData()
	dataSig := ui.NewSignal(&data)

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			threadpanel.CollaborationPanel(&state, dataSig, threadpanel.CollaborationOptions{
				Prefs:                &prefs,
				OnOpen:               func(string) {},
				OnOpenInTab:          func(string) {},
				OnToggleSubscription: func(string, bool) {},
				OnStop:               func(string) {},
			}).Style(s.Grow(1), s.MinHeight(0))
			button.Button("After panel", button.Options{})
		})
	}, 420, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	row, ok := tt.AccessByRole(ui.RoleTreeItem, "API contract worker")
	if !ok {
		t.Fatal("missing target row")
	}
	tt.ClickAt(ui.Point{X: row.Bounds.X + 48, Y: row.Bounds.Y + row.Bounds.H/2})
	tt.Frame()
	tt.Key(0, ui.KeyTab) // Open in tab
	tt.Key(0, ui.KeyTab) // Unsubscribe
	tt.Key(0, ui.KeyTab) // Hold to stop
	if !tt.Focused("Hold to stop: API contract worker") {
		t.Fatal("precondition failed: expected focus on last row action")
	}
	// Tab from the last action must leave the row rather than looping back to Open in tab.
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if tt.Focused("Open in tab: API contract worker") {
		t.Fatal("Tab from last row action looped back to first action instead of leaving the row")
	}
}

func TestFilesAndChangesPassThroughUnhandledShortcuts(t *testing.T) {
	t.Run("files-wide-escape-and-empty-close", func(t *testing.T) {
		state := &threadpanel.FilesState{}
		defer state.Reset()
		data := threadpanel.FilesData{
			Tree:     sampleFilesTree(),
			RootPath: "/workspace/atlas",
		}
		dataSig := ui.NewSignal(&data)
		var parentEsc, parentCmdW, parentCopy int

		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
			host := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
			host.OnKey(func(ev ui.KeyEvent) bool {
				switch {
				case ev.Mods == 0 && ev.Key == ui.KeyEscape:
					parentEsc++
					return true
				case (ev.Mods == ui.Cmd || ev.Mods == ui.Ctrl) && ev.Key == ui.KeyW:
					parentCmdW++
					return true
				case (ev.Mods == ui.Cmd|ui.Alt || ev.Mods == ui.Ctrl|ui.Alt) && ev.Key == ui.KeyC:
					parentCopy++
					return true
				}
				return false
			})
			host.Children(func() {
				threadpanel.FilesPanel(state, dataSig, threadpanel.FilesOptions{
					Width:        760,
					OnSelectFile: func(string) {},
					OnCloseFile:  func(string) {},
				})
			})
		}, 760, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		btn, ok := tt.AccessByRole(ui.RoleButton, "Show or hide file tree")
		if !ok {
			t.Fatal("missing tree toggle button")
		}
		tt.ClickAt(btn.Bounds.Center())
		tt.Frame()

		tt.Key(0, ui.KeyEscape)
		tt.Key(ui.Cmd, ui.KeyW)
		tt.Key(ui.Cmd|ui.Alt, ui.KeyC)
		tt.Frame()
		if parentEsc != 1 || parentCmdW != 1 || parentCopy != 1 {
			t.Fatalf("unhandled FilesPanel shortcuts did not bubble: esc=%d cmdW=%d copy=%d", parentEsc, parentCmdW, parentCopy)
		}
	})

	t.Run("changes-empty-quick-jump", func(t *testing.T) {
		state := &threadpanel.ChangesState{}
		data := threadpanel.ChangesData{Scope: threadpanel.ChangeScopeUncommitted}
		dataSig := ui.NewSignal(&data)
		var parentCmdP int

		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
			host := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
			host.OnKey(func(ev ui.KeyEvent) bool {
				if (ev.Mods == ui.Cmd || ev.Mods == ui.Ctrl) && ev.Key == ui.KeyP {
					parentCmdP++
					return true
				}
				return false
			})
			host.Children(func() {
				threadpanel.ChangesPanel(state, dataSig, threadpanel.ChangesOptions{Width: 760})
			})
		}, 760, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		btn, ok := tt.AccessByRole(ui.RoleButton, "Options")
		if !ok {
			for _, n := range tt.AccessAll() {
				if n.Role == ui.RoleButton && !n.Disabled {
					btn, ok = n, true
					break
				}
			}
		}
		if !ok {
			t.Fatal("missing focusable button in empty ChangesPanel")
		}
		tt.Focus(btn.Name)
		tt.Frame()

		tt.Key(ui.Cmd, ui.KeyP)
		tt.Frame()
		if parentCmdP != 1 {
			t.Fatalf("empty ChangesPanel swallowed Cmd+P: parentCmdP=%d", parentCmdP)
		}
	})

	t.Run("files-narrow-empty-tree-shortcuts-bubble", func(t *testing.T) {
		state := &threadpanel.FilesState{}
		defer state.Reset()
		data := threadpanel.FilesData{
			RootPath: "/workspace/atlas",
		}
		dataSig := ui.NewSignal(&data)
		var parentCmdP, parentCmdShiftY int

		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
			host := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
			host.OnKey(func(ev ui.KeyEvent) bool {
				switch {
				case (ev.Mods == ui.Cmd || ev.Mods == ui.Ctrl) && ev.Key == ui.KeyP:
					parentCmdP++
					return true
				case (ev.Mods == ui.Cmd|ui.Shift || ev.Mods == ui.Ctrl|ui.Shift) && ev.Key == ui.KeyY:
					parentCmdShiftY++
					return true
				}
				return false
			})
			host.Children(func() {
				threadpanel.FilesPanel(state, dataSig, threadpanel.FilesOptions{
					Width:        360,
					OnSelectFile: func(string) {},
				})
			})
		}, 360, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		var focusBtn ui.AccessInfo
		found := false
		for _, n := range tt.AccessAll() {
			if n.Role == ui.RoleButton && !n.Disabled && n.Name != "" {
				focusBtn, found = n, true
				break
			}
		}
		if !found {
			t.Fatalf("missing focusable button in empty narrow FilesPanel; access=%+v", tt.AccessAll())
		}
		if err := tt.Focus(focusBtn.Name); err != nil {
			t.Fatal(err)
		}
		tt.Frame()

		tt.Key(ui.Cmd, ui.KeyP)
		tt.Key(ui.Cmd|ui.Shift, ui.KeyY)
		tt.Frame()
		if parentCmdP != 1 || parentCmdShiftY != 1 {
			t.Fatalf("narrow empty FilesPanel swallowed shortcuts: cmdP=%d cmdShiftY=%d", parentCmdP, parentCmdShiftY)
		}

		// Loading a document later must show the document rather than an empty narrow tree overlay.
		next := data
		next.OpenFiles = []string{"README.md"}
		next.Document = &threadpanel.FileDocument{
			Path:     "README.md",
			Revision: "r1",
			Content:  "# Loaded doc\n\nVisible content\n",
		}
		dataSig.Set(&next)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, "Format"); !ok {
			t.Fatalf("narrow empty shortcuts left stale tree flag blocking loaded document; texts=%v", tt.Texts())
		}
		if tt.HasText("Filter files") {
			t.Fatalf("narrow empty shortcuts opened tree overlay over loaded document; texts=%v", tt.Texts())
		}
	})
}

func TestLaunchResetWhileActiveKeepsSessionVisible(t *testing.T) {
	var state threadpanel.LaunchState
	active := ui.NewSignal(false)
	ended := 0
	tt := panelTester(t, func() {
		threadpanel.LaunchCanvas(&state, threadpanel.LaunchCanvasOptions{
			Active:          active.Get,
			Title:           func() { ui.Text("Start") },
			SessionView:     func() { ui.Text("Session") },
			OnTransitionEnd: func() { ended++ },
		})
	}, 560, 360, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: false}})

	active.Set(true)
	tt.Advance(time.Second)
	if ended != 1 || tt.HasText("Start") || !tt.HasText("Session") {
		t.Fatalf("precondition failed: ended=%d hasStart=%v hasSession=%v", ended, tt.HasText("Start"), tt.HasText("Session"))
	}

	state.Reset()
	tt.Frame()
	tt.Advance(time.Second)
	if tt.HasText("Start") || !tt.HasText("Session") {
		t.Fatalf("Reset while Active=true froze launch surface over session: hasStart=%v hasSession=%v", tt.HasText("Start"), tt.HasText("Session"))
	}
}

func TestThreadPanelCustomPaintRespectsScopedTokens(t *testing.T) {
	t.Run("session-canvas-bottom-fade", func(t *testing.T) {
		base := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Tokens()
		custom := base
		custom.Surface.Canvas = s.Hex("#E020B0")
		tokensSig := ui.NewSignal(&custom)
		var state threadpanel.SessionCanvasState
		tt := panelTester(t, func() {
			theme.WithTokens(tokensSig, func() {
				threadpanel.SessionCanvas(&state, threadpanel.SessionCanvasOptions{
					Body: func() {
						ui.Column().Style(s.Width(s.Fill), s.Height(1600), s.Background(s.Hex("#101010")))
					},
					BottomDock: func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(36))
					},
				})
			}).Style(s.Size(s.Fill))
		}, 480, 360, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		img := tt.Image()
		found := false
		for y := 260; y < 325 && !found; y++ {
			for x := 60; x < 420; x += 20 {
				px := img.RGBAAt(x, y)
				if px.R > 160 && px.B > 110 && px.G < 80 {
					found = true
					break
				}
			}
		}
		if !found {
			t.Fatal("SessionCanvas bottom fade ignored scoped Surface.Canvas token")
		}
	})

	t.Run("collaboration-tree-guide", func(t *testing.T) {
		base := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Tokens()
		custom := base
		custom.Border.Separator = s.Hex("#E020B0")
		tokensSig := ui.NewSignal(&custom)
		var state threadpanel.CollaborationState
		prefs := threadpanel.CollaborationPrefs{Filter: threadpanel.CollabFilterAll}
		data := sampleCollabData()
		dataSig := ui.NewSignal(&data)
		tt := panelTester(t, func() {
			theme.WithTokens(tokensSig, func() {
				threadpanel.CollaborationPanel(&state, dataSig, threadpanel.CollaborationOptions{Prefs: &prefs})
			}).Style(s.Size(s.Fill))
		}, 420, 640, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		img := tt.Image()
		found := false
		for y := 80; y < 560 && !found; y++ {
			for x := 8; x < 64; x++ {
				px := img.RGBAAt(x, y)
				if px.R > 160 && px.B > 110 && px.G < 80 {
					found = true
					break
				}
			}
		}
		if !found {
			t.Fatal("CollaborationPanel tree guide ignored scoped Border.Separator token")
		}
	})

	t.Run("changes-viewed-disc", func(t *testing.T) {
		base := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Tokens()
		custom := base
		custom.Text.Primary = s.Hex("#E020B0")
		tokensSig := ui.NewSignal(&custom)
		data := threadpanel.ChangesData{
			Scope: threadpanel.ChangeScopeUncommitted,
			Files: []threadpanel.ChangeFile{{
				Path: "pkg/a.go", Revision: "r1", Added: 1, Deleted: 0,
				OldText: "a\n", NewText: "a\nb\n",
			}},
		}
		state := &threadpanel.ChangesState{}
		state.SetViewed("pkg/a.go", "r1", true)
		dataSig := ui.NewSignal(&data)
		tt := panelTester(t, func() {
			theme.WithTokens(tokensSig, func() {
				threadpanel.ChangesPanel(state, dataSig, threadpanel.ChangesOptions{Width: 640})
			}).Style(s.Size(s.Fill))
		}, 640, 320, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		hdr, ok := tt.Find("a.go")
		if !ok {
			t.Fatal("missing file header text")
		}
		img := tt.Image()
		found := false
		for y := max(0, int(hdr.Y)-8); y < min(320, int(hdr.Y+hdr.H)+8) && !found; y++ {
			for x := int(hdr.X + hdr.W); x < 638; x++ {
				px := img.RGBAAt(x, y)
				if px.R > 160 && px.B > 110 && px.G < 80 {
					found = true
					break
				}
			}
		}
		if !found {
			t.Fatal("ChangesPanel viewed disc ignored scoped Text.Primary token")
		}
	})
}

func TestPanelClickAndShortcutGuards(t *testing.T) {
	t.Run("overview-artifact-details-enter-while-hidden", func(t *testing.T) {
		var state threadpanel.OverviewState
		data := threadpanel.OverviewData{
			Artifacts: []threadpanel.Artifact{{
				ID:    "art-1",
				Kind:  threadpanel.ArtifactKindDoc,
				Title: "Spec",
				Revisions: []threadpanel.ArtifactRevision{{
					ID: "1", Path: "docs/spec.md", Content: "# Spec",
				}},
			}},
		}
		dataSig := ui.NewSignal(&data)
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			threadpanel.Overview(&state, dataSig, threadpanel.OverviewOptions{})
		}, 420, 640, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		btn, ok := tt.AccessByRole(ui.RoleButton, "Artifact details: Spec")
		if !ok {
			t.Fatal("missing artifact details trigger")
		}
		if err := tt.Focus(btn.Name); err != nil {
			t.Fatalf("focus artifact details trigger: %v", err)
		}
		tt.Frame()
		tt.SetWindowHidden(true)
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if tt.HasText("docs/spec.md") {
			t.Fatal("Overview artifact details Enter shortcut opened details while window was hidden")
		}
		tt.SetWindowHidden(false)
		tt.Frame()
		if tt.HasText("docs/spec.md") {
			t.Fatal("Overview artifact details Enter shortcut left details open after unhide")
		}
	})

	t.Run("overview-artifact-details-enter-opens-when-row-selected", func(t *testing.T) {
		state := threadpanel.OverviewState{ArtifactSelected: "art-1"}
		data := threadpanel.OverviewData{
			Artifacts: []threadpanel.Artifact{{
				ID:    "art-1",
				Kind:  threadpanel.ArtifactKindDoc,
				Title: "Spec",
				Revisions: []threadpanel.ArtifactRevision{{
					ID: "1", Path: "docs/spec.md", Content: "# Spec",
				}},
			}},
		}
		dataSig := ui.NewSignal(&data)
		disabled := ui.NewSignal(false)
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			ui.Box().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
				threadpanel.Overview(&state, dataSig, threadpanel.OverviewOptions{})
			})
		}, 420, 640, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		btn, ok := tt.AccessByRole(ui.RoleButton, "Artifact details: Spec")
		if !ok {
			t.Fatal("missing artifact details trigger")
		}
		if err := tt.Focus(btn.Name); err != nil {
			t.Fatalf("focus artifact details trigger: %v", err)
		}
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if !tt.HasText("docs/spec.md") {
			t.Fatal("Enter on focused Artifact details button with preselected row did not open popover")
		}

		// Close, disable ancestor, and ensure guarded Enter does not reopen.
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if tt.HasText("docs/spec.md") {
			t.Fatal("Escape did not close artifact details popover")
		}
		disabled.Set(true)
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if tt.HasText("docs/spec.md") {
			t.Fatal("Enter reopened artifact details popover while disabled")
		}
	})

	t.Run("git-preview-diff-enter-while-hidden", func(t *testing.T) {
		data := sampleGitData()
		if len(data.Commits) == 0 || len(data.Commits[0].Files) == 0 {
			t.Fatal("sampleGitData missing commit files")
		}
		data.Commits[0].Files[0].OldText = "old\n"
		data.Commits[0].Files[0].NewText = "new\n"
		state := threadpanel.GitState{SelectedSHA: data.Commits[0].SHA}
		sig := ui.NewSignal(&data)
		tt := newGitPanelTester(t, theme.AppearanceDark, "en", 760, 700, func() {
			threadpanel.GitPanel(&state, sig, threadpanel.GitOptions{Width: 760})
		})
		// Hover the commit file row to reveal trailing actions, then focus Preview diff.
		filePath := data.Commits[0].Files[0].Path
		base := filePath
		if idx := strings.LastIndex(base, "/"); idx >= 0 {
			base = base[idx+1:]
		}
		fileRect, ok := tt.Find(base)
		if !ok {
			t.Fatalf("missing commit file row %q", base)
		}
		tt.MoveTo(ui.Point{X: fileRect.X + 12, Y: fileRect.Y + fileRect.H/2})
		tt.Frame()
		var btn ui.AccessInfo
		found := false
		for _, n := range tt.AccessAll() {
			if n.Role == ui.RoleButton && strings.Contains(n.Name, filePath) && strings.Contains(strings.ToLower(n.Name), "preview") {
				btn, found = n, true
				break
			}
		}
		if !found {
			t.Fatalf("missing Preview diff button for %q", filePath)
		}
		if err := tt.Focus(btn.Name); err != nil {
			t.Fatalf("focus Preview diff button: %v", err)
		}
		tt.Frame()
		tt.SetWindowHidden(true)
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		tt.SetWindowHidden(false)
		tt.Frame()
		tt.MoveTo(ui.Point{X: fileRect.X + 12, Y: fileRect.Y + fileRect.H/2})
		tt.Frame()
		for _, n := range tt.AccessAll() {
			if n.Role == ui.RoleButton && strings.Contains(n.Name, filePath) && n.Expanded {
				t.Fatalf("GitPanel preview diff Enter shortcut toggled Expanded while window was hidden: %+v", n)
			}
		}
	})

	t.Run("files-preview-tab-double-click-when-hidden-or-disabled", func(t *testing.T) {
		state := &threadpanel.FilesState{PreviewTab: true, PreviewPath: "README.md"}
		defer state.Reset()
		data := threadpanel.FilesData{
			Tree:      sampleFilesTree(),
			RootPath:  "/workspace/atlas",
			OpenFiles: []string{"README.md"},
			Document:  &threadpanel.FileDocument{Path: "README.md", Revision: "r1", Content: "# Hi\n"},
		}
		dataSig := ui.NewSignal(&data)
		disabled := ui.NewSignal(false)
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
			ui.Box().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
				threadpanel.FilesPanel(state, dataSig, threadpanel.FilesOptions{Width: 760})
			})
		}, 760, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()
		if state.PreviewPath != "README.md" {
			t.Fatalf("precondition failed: PreviewPath=%q", state.PreviewPath)
		}
		tab, ok := tt.AccessByRole(ui.RoleTab, "README.md")
		if !ok {
			t.Fatal("missing README.md tab")
		}
		pt := tab.Bounds.Center()
		// 1) Hidden window must not pin preview tab on double-click.
		tt.SetWindowHidden(true)
		tt.ClickCount(pt, 1)
		tt.ClickCount(pt, 2)
		if state.PreviewPath != "README.md" {
			t.Fatalf("hidden preview tab was pinned on double-click: PreviewPath=%q", state.PreviewPath)
		}
		tt.SetWindowHidden(false)
		tt.Frame()
		// 2) Disabled panel must not pin preview tab on double-click.
		disabled.Set(true)
		tt.Frame()
		tt.ClickCount(pt, 1)
		tt.ClickCount(pt, 2)
		if state.PreviewPath != "README.md" {
			t.Fatalf("disabled preview tab was pinned on double-click: PreviewPath=%q", state.PreviewPath)
		}
		// 3) Re-enable and verify double-click still pins normally.
		disabled.Set(false)
		tt.Frame()
		tt.Frame()
		tab, _ = tt.AccessByRole(ui.RoleTab, "README.md")
		pt = tab.Bounds.Center()
		tt.ClickCount(pt, 1)
		tt.ClickCount(pt, 2)
		tt.Frame()
		if state.PreviewPath != "" {
			t.Fatalf("enabled preview tab did not pin on double-click: PreviewPath=%q bounds=%+v", state.PreviewPath, tab.Bounds)
		}
	})

	t.Run("companion-worker-secondary-hijack-veto", func(t *testing.T) {
		clicks := 0
		openSig := ui.NewSignal(true)
		workers := []threadpanel.WorkerItem{{
			ID:      "w1",
			Title:   "Worker beta",
			OnClick: func() { clicks++ },
		}}
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				button.Button("Alpha trigger", button.Options{})
				threadpanel.CompanionCollabCard(openSig, workers, threadpanel.CompanionCollabCardOptions{})
			})
		}, 340, 260, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		alpha, ok := tt.AccessByRole(ui.RoleButton, "Alpha trigger")
		if !ok {
			t.Fatal("missing Alpha trigger")
		}
		beta, ok := tt.AccessByRole(ui.RoleButton, "Worker beta")
		if !ok {
			t.Fatal("missing Worker beta button")
		}
		pa := alpha.Bounds.Center()
		pb := beta.Bounds.Center()
		tt.Press(pa, 0)
		tt.PressButton(pb, 1, 0)
		tt.Release(pb)
		tt.ReleaseButton(pb, 1)
		tt.Frame()
		if clicks != 0 {
			t.Fatalf("secondary-button hijack fired worker row click %d times", clicks)
		}
	})
}

func TestPanelNilReceiverNilPointerAndNonFiniteOptions(t *testing.T) {
	t.Run("session-canvas-nil-receiver", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("nil SessionCanvasState panicked: %v", r)
			}
		}()
		var nilState *threadpanel.SessionCanvasState
		nilState.FollowLatest()
		if r := nilState.ScrollBounds(); !r.Empty() {
			t.Fatalf("nil ScrollBounds = %+v, want empty", r)
		}
	})

	t.Run("artifacts-nil-provenance-after-refresh", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("nil ProvenanceOpen after Refresh panicked: %v", r)
			}
		}()
		state := &threadpanel.ArtifactsState{SelectedID: "doc-1"}
		defer state.Reset()
		data := sampleArtifactsData()
		dataSig := ui.NewSignal(&data)
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			threadpanel.ArtifactsPanel(state, dataSig, threadpanel.ArtifactsOptions{Width: 760})
		}, 760, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		state.ProvenanceOpen = nil
		next := data
		next.Items = append([]threadpanel.Artifact(nil), data.Items...)
		next.Items[1].Title = "Updated report"
		dataSig.Set(&next)
		state.Refresh()
		tt.Frame()
	})

	t.Run("companion-non-finite-options", func(t *testing.T) {
		inf := float32(math.Inf(1))
		nan := float32(math.NaN())
		m := threadpanel.ResolveCompanionMetrics(1200, nil, threadpanel.CompanionOptions{
			Width:        inf,
			RightInset:   inf,
			DockMinWidth: nan,
			OverlayWidth: inf,
		})
		if math.IsInf(float64(m.Width), 0) || math.IsNaN(float64(m.Width)) ||
			math.IsInf(float64(m.RightInset), 0) || math.IsNaN(float64(m.RightInset)) ||
			math.IsInf(float64(m.ReserveWidth), 0) || math.IsNaN(float64(m.ReserveWidth)) {
			t.Fatalf("ResolveCompanionMetrics leaked non-finite values: %+v", m)
		}
	})

	t.Run("session-canvas-non-finite-options", func(t *testing.T) {
		inf := float32(math.Inf(1))
		nan := float32(math.NaN())
		var state threadpanel.SessionCanvasState
		tt := panelTester(t, func() {
			threadpanel.SessionCanvas(&state, threadpanel.SessionCanvasOptions{
				MaxWidth:     inf,
				BodyPaddingX: nan,
				Body:         func() { ui.Text("Hello canvas") },
			})
		}, 640, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		r, ok := tt.Find("Hello canvas")
		if !ok || math.IsNaN(float64(r.X)) || math.IsInf(float64(r.X), 0) || r.W <= 0 {
			t.Fatalf("SessionCanvas broke under non-finite options: ok=%v rect=%+v", ok, r)
		}
	})
}

func TestFilesImageLightboxAndDiffViewSurviveResize(t *testing.T) {
	t.Run("files-image-lightbox-survives-resize", func(t *testing.T) {
		var state threadpanel.FilesState
		defer state.Reset()
		bmp := solidTestBitmap(400, 240, color.RGBA{R: 60, G: 140, B: 220, A: 255})
		data := ui.NewSignal(&threadpanel.FilesData{
			RootPath:  "/ws",
			OpenFiles: []string{"banner.png"},
			Document: &threadpanel.FileDocument{
				Path:  "banner.png",
				Kind:  threadpanel.FileKindImage,
				Image: bmp,
			},
		})
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			threadpanel.FilesPanel(&state, data, threadpanel.FilesOptions{})
		}, 760, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		// Click the image thumbnail (below the Row 1/Row 2 headers) to open the lightbox.
		var thumb ui.AccessInfo
		found := false
		for _, n := range tt.AccessAll() {
			if n.Bounds.Y > 90 && n.Bounds.W > 80 && n.Bounds.H > 80 {
				thumb, found = n, true
				break
			}
		}
		if !found {
			t.Fatalf("missing image thumbnail trigger; access=%+v", tt.AccessAll())
		}
		tt.ClickAt(thumb.Bounds.Center())
		tt.Frame()
		if !state.ImageViewer.IsOpen() {
			t.Fatal("precondition failed: image lightbox did not open")
		}
		var dialogBtn ui.AccessInfo
		foundBtn := false
		for _, n := range tt.AccessAll() {
			if n.Role == ui.RoleButton && (strings.Contains(strings.ToLower(n.Name), "zoom") || strings.Contains(strings.ToLower(n.Name), "close")) {
				dialogBtn, foundBtn = n, true
				break
			}
		}
		if !foundBtn {
			t.Fatalf("precondition failed: missing lightbox control button; access=%v", tt.Texts())
		}
		if err := tt.Focus(dialogBtn.Name); err != nil {
			t.Fatalf("focus lightbox button %q: %v", dialogBtn.Name, err)
		}
		tt.Frame()
		if !tt.Focused(dialogBtn.Name) {
			t.Fatalf("precondition failed: lightbox button %q not focused", dialogBtn.Name)
		}
		tt.Resize(700, 480)
		tt.Frame()
		tt.Frame()
		if !state.ImageViewer.IsOpen() {
			t.Fatal("resizing window closed open image lightbox")
		}
		if !tt.Focused(dialogBtn.Name) {
			t.Fatalf("resizing window remounted image lightbox and dropped focus from %q", dialogBtn.Name)
		}
	})

	t.Run("diff-view-follows-vertical-resize", func(t *testing.T) {
		var state threadpanel.DiffViewState
		var oldB, newB strings.Builder
		for i := range 80 {
			oldB.WriteString("line old " + string(rune('a'+(i%26))) + "\n")
			newB.WriteString("line new " + string(rune('a'+(i%26))) + "\n")
		}
		doc := &threadpanel.ChangeFile{
			Path:    "pkg/big.go",
			OldText: oldB.String(),
			NewText: newB.String(),
		}
		docSig := ui.NewSignal(doc)
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			threadpanel.DiffView(&state, docSig, threadpanel.DiffViewOptions{})
		}, 920, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		beforeH := state.Diff.ViewportHeight()
		if beforeH <= 0 {
			t.Fatalf("precondition failed: initial ViewportHeight=%.1f", beforeH)
		}
		tt.Resize(920, 620)
		tt.Frame()
		tt.Frame()
		afterH := state.Diff.ViewportHeight()
		if afterH < beforeH+150 {
			t.Fatalf("DiffView ViewportHeight did not follow taller window: before=%.1f after=%.1f", beforeH, afterH)
		}
	})
}

func TestPanelSecondaryRegressions(t *testing.T) {
	t.Run("companion-config-global-switch-syncs-refresh", func(t *testing.T) {
		var state threadpanel.CompanionState
		prefs := &threadpanel.CompanionPrefs{}
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			threadpanel.CompanionPane(&state, threadpanel.CompanionOptions{
				Prefs:           prefs,
				AvailableWidth:  func() float32 { return 640 },
				AvailableHeight: func() float32 { return 520 },
				Cards: []threadpanel.CompanionCard{{
					ID:     "collab",
					Title:  "Collaboration",
					Render: func() { ui.Text("Card body") },
				}},
			})
		}, 640, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		state.ConfigOpen = true
		state.Refresh()
		tt.Frame()
		sw, ok := tt.AccessByRole(ui.RoleSwitch, "Disable all companion cards")
		if !ok {
			for _, n := range tt.AccessAll() {
				if n.Role == ui.RoleSwitch {
					sw, ok = n, true
				}
			}
		}
		if !ok || sw.Checked {
			t.Fatalf("precondition failed: missing unchecked global switch: ok=%v checked=%v", ok, sw.Checked)
		}
		prefs.GlobalDisabled = true
		state.Refresh()
		tt.Frame()
		swAfter, ok := tt.AccessByRole(ui.RoleSwitch, sw.Name)
		if !ok || !swAfter.Checked {
			t.Fatalf("global disable switch did not sync after Refresh(): ok=%v checked=%v", ok, swAfter.Checked)
		}
	})

	t.Run("changes-options-direct-toggle-after-external-pref-edit", func(t *testing.T) {
		state := &threadpanel.ChangesState{}
		prefs := &threadpanel.ChangesPrefs{}
		data := threadpanel.ChangesData{
			Scope: threadpanel.ChangeScopeUncommitted,
			Files: []threadpanel.ChangeFile{{
				Path: "pkg/a.go", Revision: "r1", Added: 1, OldText: "a\n", NewText: "a\nb\n",
			}},
		}
		opts := threadpanel.ChangesOptions{Width: 760, Prefs: prefs}
		tt := newChangesTester(t, state, &data, &opts, 760, 760, theme.AppearanceDark, "en")

		if err := tt.Click("Panel options"); err != nil {
			t.Fatalf("open panel options menu: %v", err)
		}
		tt.Frame()
		itemRect, ok := tt.Find("Group by folder")
		if !ok {
			t.Fatalf("missing Group by folder item: texts=%v", tt.Texts())
		}
		// Simulate an external preference change while the menu stays open;
		// clicking Group by folder must toggle live prefs.ListMode rather than
		// writing back a stale cached flag from menu build time.
		prefs.ListMode = true
		tt.ClickAt(ui.Point{X: itemRect.X + itemRect.W/2, Y: itemRect.Y + itemRect.H/2})
		tt.Frame()
		if prefs.ListMode {
			t.Fatal("Group by folder overwrote prefs.ListMode with stale cached flag instead of toggling")
		}
	})

	t.Run("artifact-view-data-title-empty-and-windows-path", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			path string
			want string
		}{
			{"empty-path", "", "Metrics Snapshot"},
			{"windows-path", `dir\sub\report.json`, "report.json"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				var st threadpanel.ArtifactViewState
				defer st.Reset()
				art := &threadpanel.Artifact{
					ID:    "data-1",
					Kind:  threadpanel.ArtifactKindData,
					Title: "Metrics Snapshot",
					Revisions: []threadpanel.ArtifactRevision{{
						ID:       "1",
						Path:     tc.path,
						Language: "json",
						Content:  `{"ok":true}`,
					}},
				}
				artSig := ui.NewSignal(art)
				tt := panelTester(t, func() {
					theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
					threadpanel.ArtifactView(&st, artSig, threadpanel.ArtifactViewOptions{})
				}, 640, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.SetLocale("en")
				tt.Frame()
				if tc.path == "" && tt.HasExactText(".") {
					t.Fatal("ArtifactView rendered '.' for empty data path")
				}
				if !tt.HasExactText(tc.want) {
					t.Fatalf("ArtifactView missing expected codeblock title %q, texts=%v", tc.want, tt.Texts())
				}
			})
		}
	})

	t.Run("overview-git-timestamp-updates-on-timezone-change", func(t *testing.T) {
		utc := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
		nowUTC := utc.Add(5 * time.Minute)
		cst := time.FixedZone("CST", 8*3600)
		var state threadpanel.OverviewState
		data := threadpanel.OverviewData{
			Now: nowUTC,
			Commits: []threadpanel.GitCommit{{
				SHA:       "abcdef1234567",
				Subject:   "Initial commit",
				Timestamp: utc,
			}},
		}
		dataSig := ui.NewSignal(&data)
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			threadpanel.Overview(&state, dataSig, threadpanel.OverviewOptions{})
		}, 420, 640, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		findUpdatedDesc := func() string {
			for _, n := range tt.AccessAll() {
				if n.Role == ui.RoleButton && n.Name == "Updated" {
					return n.Description
				}
			}
			return ""
		}
		if desc := findUpdatedDesc(); !strings.Contains(desc, "+00:00") {
			t.Fatalf("precondition failed: expected UTC offset in timestamp description, got %q", desc)
		}

		next := data
		next.Now = nowUTC.In(cst)
		next.Commits = []threadpanel.GitCommit{{
			SHA:       "abcdef1234567",
			Subject:   "Initial commit",
			Timestamp: utc.In(cst),
		}}
		dataSig.Set(&next)
		tt.Frame()
		if desc := findUpdatedDesc(); !strings.Contains(desc, "+08:00") {
			t.Fatalf("same-instant timezone switch kept stale offset in Overview commit timestamp: %q", desc)
		}
	})

	t.Run("hovercard-toggle-disabled-without-remounting", func(t *testing.T) {
		makeWorkers := func(summary string) []threadpanel.WorkerItem {
			return []threadpanel.WorkerItem{{
				ID:      "w1",
				Title:   "Worker one",
				Tone:    session.Running,
				Summary: summary,
			}}
		}
		workersSig := ui.NewSignalFunc(makeWorkers(""), nil)
		openSig := ui.NewSignal(true)
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			threadpanel.CompanionCollabCard(openSig, workersSig.Get, threadpanel.CompanionCollabCardOptions{})
		}, 320, 260, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		btn, ok := tt.AccessByRole(ui.RoleButton, "Worker one")
		if !ok {
			t.Fatal("missing Worker one button")
		}
		// Toggle hover metadata off -> on -> off -> on and confirm no HoverCard remount churn.
		workersSig.Set(makeWorkers("First detail"))
		tt.Frame()
		workersSig.Set(makeWorkers(""))
		tt.Frame()
		before := tt.Stats()
		workersSig.Set(makeWorkers("Second detail"))
		tt.Frame()
		after := tt.Stats()
		if made := after.Made - before.Made; made > 0 {
			t.Fatalf("re-enabling hover metadata remounted HoverCard (created %d elements)", made)
		}
		tt.MoveTo(btn.Bounds.Center())
		tt.Advance(hovercard.SlowOpenDelay + 100*time.Millisecond)
		if !tt.HasText("Second detail") {
			t.Fatal("hovercard did not open after re-enabling metadata")
		}
		workersSig.Set(makeWorkers(""))
		tt.Frame()
		if tt.HasText("Second detail") {
			t.Fatal("clearing hover metadata did not disable/close hovercard")
		}

		// Same single-mount Disabled check on Overview collaborator row.
		var ovState threadpanel.OverviewState
		makeOv := func(summary string) threadpanel.OverviewData {
			return threadpanel.OverviewData{
				Collaborators: []threadpanel.OverviewCollaborator{{
					ID:      "c1",
					Title:   "Overview worker",
					Tone:    session.Running,
					Summary: summary,
				}},
			}
		}
		ov := makeOv("")
		ovSig := ui.NewSignal(&ov)
		ttOv := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			threadpanel.Overview(&ovState, ovSig, threadpanel.OverviewOptions{})
		}, 420, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		ttOv.SetLocale("en")
		ttOv.Frame()

		ov1 := makeOv("First ov detail")
		ovSig.Set(&ov1)
		ttOv.Frame()
		ov0 := makeOv("")
		ovSig.Set(&ov0)
		ttOv.Frame()
		beforeOv := ttOv.Stats()
		ov2 := makeOv("Second ov detail")
		ovSig.Set(&ov2)
		ttOv.Frame()
		afterOv := ttOv.Stats()
		if made := afterOv.Made - beforeOv.Made; made > 0 {
			t.Fatalf("Overview re-enabling hover metadata remounted HoverCard (created %d elements)", made)
		}
		rowOv, ok := ttOv.AccessByRole(ui.RoleTreeItem, "Overview worker")
		if !ok {
			t.Fatal("missing Overview worker row")
		}
		ttOv.MoveTo(rowOv.Bounds.Center())
		ttOv.Advance(hovercard.SlowOpenDelay + 100*time.Millisecond)
		if !ttOv.HasText("Second ov detail") {
			t.Fatal("Overview hovercard did not open after re-enabling metadata")
		}
		ovClear := makeOv("")
		ovSig.Set(&ovClear)
		ttOv.Frame()
		if ttOv.HasText("Second ov detail") {
			t.Fatal("clearing Overview hover metadata did not disable/close hovercard")
		}
	})
}
