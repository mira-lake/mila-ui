package threadpanel_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestThreadPanelsPreserveInputsScrollContainersAndIMEAcrossUpdates(t *testing.T) {
	t.Run("OverviewSearchInputs", func(t *testing.T) {
		var state threadpanel.OverviewState
		mode := ui.NewSignal(theme.AppearanceLight)
		makeData := func(extra string) *threadpanel.OverviewData {
			return &threadpanel.OverviewData{
				Collaborators: []threadpanel.OverviewCollaborator{
					{ID: "c1", Title: "Planner " + extra, Relation: session.CollabRelationSubagent, Tone: session.Running},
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
