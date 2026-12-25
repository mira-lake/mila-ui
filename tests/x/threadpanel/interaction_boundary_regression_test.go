package threadpanel_test

import (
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

func TestThreadPanelCustomPaintRespectsScopedTokens(t *testing.T) {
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
}

func TestPanelNilReceiverNilPointerAndNonFiniteOptions(t *testing.T) {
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
}

func TestPanelSecondaryRegressions(t *testing.T) {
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
		// Single-mount Disabled check on Overview collaborator row.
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
