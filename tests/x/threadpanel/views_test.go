package threadpanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/threadpanel"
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
		threadpanel.PanelHeader(active, tabs, threadpanel.PanelHeaderOptions{
			OnSelect:   active.Set,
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
	if !tt.HasExactText("Overview") || !tt.HasExactText("Files") || !tt.HasExactText("Git") {
		t.Fatalf("expected all labels visible when width allows, texts=%v", tt.Texts())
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
	if ovAfter.Bounds != ovBtn.Bounds || filesAfter.Bounds != filesBtn.Bounds {
		t.Fatalf("selection shifted fixed tab bounds: overview %v->%v files %v->%v",
			ovBtn.Bounds, ovAfter.Bounds, filesBtn.Bounds, filesAfter.Bounds)
	}

	if err := tt.Click("Collapse tool panel"); err != nil {
		t.Fatalf("click collapse button: %v", err)
	}
	if !collapsed {
		t.Fatal("OnCollapse did not fire")
	}
}

func TestStandaloneArtifactView(t *testing.T) {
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
		artSig := ui.NewSignal(art)
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
			threadpanel.ArtifactView(&st, artSig, threadpanel.ArtifactViewOptions{}).Key("av")
		}, 900, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		if !tt.HasText("Design Spec") || !tt.HasText("v2") || !tt.HasText("/out/spec-v2.md") {
			t.Fatalf("missing ArtifactView header elements, texts=%v", tt.Texts())
		}
		artSig.Set(nil)
		tt.Frame()
		if !tt.HasText("Artifact not found") {
			t.Fatal("nil artifact should show Artifact not found state")
		}
	})
}
