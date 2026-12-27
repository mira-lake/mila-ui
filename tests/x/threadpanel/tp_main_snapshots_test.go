package threadpanel_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestArtifactViewAnonymousRevision(t *testing.T) {
	a := threadpanel.Artifact{Title: strings.Repeat("Wide", 80), Revisions: []threadpanel.ArtifactRevision{{Summary: "First"}, {Summary: "Second", Path: "second.png"}}}
	rev := a.Revisions[1]
	var state threadpanel.ArtifactViewState
	tt := panelTester(t, func() {
		threadpanel.ArtifactView(&state, ui.NewSignal(&a), threadpanel.ArtifactViewOptions{Revision: func() threadpanel.ArtifactRevision { return rev }})
	}, 420, 460)
	for _, locale := range []string{"en", "ar"} {
		tt.SetLocale(locale)
		if locale == "ar" {
			tt.SetDirection(ui.RightToLeft)
		}
		tt.Frame()
		for _, label := range []string{"v2", "second.png"} {
			if r, ok := tt.Find(label); !ok || r.X < 0 || r.W <= 0 || r.X+r.W > 420 {
				t.Errorf("%s %s bounds %v, found %t", locale, label, r, ok)
			}
		}
	}
	for _, revs := range [][]threadpanel.ArtifactRevision{{rev, rev}, nil} {
		a.Revisions = revs
		if revs == nil {
			rev = threadpanel.ArtifactRevision{}
		}
		state.Refresh()
		tt.Frame()
		if tt.HasExactText("v1") || tt.HasExactText("v2") {
			t.Errorf("unknown revision has badge %v", tt.Texts())
		}
	}
}

func TestArtifactSourceReplacement(t *testing.T) {
	d := sampleArtifactsData()
	state := threadpanel.ArtifactsState{SelectedID: "doc-1"}
	tt := newArtifactsTester(t, &state, &d, &threadpanel.ArtifactsOptions{Width: 760}, theme.AppearanceLight, 760, 800, "en")
	old := state.ProvenanceOpen
	state.ProvenanceOpen = new(bool)
	state.Refresh()
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find("Show in conversation"); ok {
		t.Error("replacement ignored")
	}
	clickNamed(t, tt, "Source")
	if !*old || !*state.ProvenanceOpen {
		t.Error("source toggle wrote stale state")
	}
	state.ProvenanceOpen = nil
	state.Refresh()
	tt.Frame()
	if state.ProvenanceOpen == nil || !*state.ProvenanceOpen {
		t.Error("wide default lost")
	}
}

func TestArtifactPickerDuringBodyChange(t *testing.T) {
	d := sampleArtifactsData()
	state := threadpanel.ArtifactsState{SelectedID: "doc-1"}
	tt := newArtifactsTester(t, &state, &d, &threadpanel.ArtifactsOptions{Width: 760}, theme.AppearanceLight, 760, 800, "en")
	clickNamed(t, tt, "Version")
	if !tt.HasExactText("v1") {
		t.Fatal("picker did not open")
	}
	d.Items[1].Revisions = slices.Clone(d.Items[1].Revisions)
	d.Items[1].Revisions[0].Content = "# Replacement"
	d.Items[1].Revisions[1].Content = "# Active"
	state.Refresh()
	tt.Frame()
	clickNamed(t, tt, "v1")
	if !tt.HasText("Replacement") {
		t.Fatal(tt.Texts())
	}
}

func TestArtifactScrollAcrossEmptySelection(t *testing.T) {
	d := threadpanel.ArtifactsData{}
	for _, id := range []string{"one", "two"} {
		d.Items = append(d.Items, threadpanel.Artifact{ID: id, Title: id, Kind: threadpanel.ArtifactKindDoc, Revisions: []threadpanel.ArtifactRevision{{Content: strings.Repeat(id+"\n\n", 80)}}})
	}
	state := threadpanel.ArtifactsState{SelectedID: "one"}
	tt := newArtifactsTester(t, &state, &d, &threadpanel.ArtifactsOptions{Width: 760}, theme.AppearanceLight, 760, 420, "en")
	for _, next := range []string{"one", "two"} {
		state.PreviewScroll.ScrollTo(0, 80)
		tt.Frame()
		if ui.Untrack(state.PreviewScroll.Y) == 0 {
			t.Fatal("not scrolled")
		}
		for _, id := range []string{"", next} {
			state.SelectedID = id
			state.Refresh()
			tt.Frame()
			tt.Frame()
		}
		if y := ui.Untrack(state.PreviewScroll.Y); next == "two" && y != 0 {
			t.Errorf("new selection inherited offset %v", y)
		}
	}
}

func TestGitUnresolvableCommits(t *testing.T) {
	for _, sha := range []string{"", "repeat"} {
		d := sampleGitData()
		d.Commits = append(d.Commits, threadpanel.GitCommit{SHA: sha, ShortSHA: "short", Subject: "Unresolved"})
		if sha != "" {
			d.Commits[1].SHA = sha
		}
		state := threadpanel.GitState{SelectedSHA: d.Commits[0].SHA}
		calls := 0
		tt := newGitPanelTester(t, theme.AppearanceDark, "en", 420, 820, func() {
			threadpanel.GitPanel(&state, ui.NewSignal(&d), threadpanel.GitOptions{Width: 420, OnSelectCommit: func(string) { calls++ }})
		})
		clickNamed(t, tt, "Unresolved")
		if calls != 0 || state.DetailOpen || state.SelectedSHA != d.Commits[0].SHA {
			t.Errorf("row %q changed selection to %q, calls %d", sha, state.SelectedSHA, calls)
		}
	}
}

func TestGitLiteralPaths(t *testing.T) {
	d := sampleGitData()
	d.Commits[0].Files[0].Path = "dir/a\\b.go"
	d.CommitFiles = []threadpanel.GitFileSelection{{Path: "dir/c\\d.go"}}
	state := threadpanel.GitState{SelectedSHA: d.Commits[0].SHA, PickFilesOpen: true}
	tt := newGitPanelTester(t, theme.AppearanceLight, "en", 920, 840, func() { threadpanel.GitPanel(&state, ui.NewSignal(&d), threadpanel.GitOptions{Width: 920}) })
	for _, name := range []string{"a\\b.go", "c\\d.go"} {
		if !tt.HasExactText(name) {
			t.Errorf("missing literal %q", name)
		}
	}
}

func TestGitSecondaryDetails(t *testing.T) {
	d := threadpanel.GitData{Now: sampleGitData().Now, SecondaryAction: &threadpanel.GitPrimaryAction{Label: "Push", Disabled: true, DisabledReason: "Offline"}}
	var state threadpanel.GitState
	tt := newGitPanelTester(t, theme.AppearanceLight, "en", 420, 520, func() { threadpanel.GitPanel(&state, ui.NewSignal(&d), threadpanel.GitOptions{Width: 420}) })
	if !tt.HasText("Offline") {
		t.Error("missing secondary reason")
	}
	d.SecondaryAction = &threadpanel.GitPrimaryAction{Label: "Push", Running: true, RunningSince: d.Now.Add(-75 * time.Second)}
	state.Refresh()
	tt.Frame()
	if !tt.HasExactText("01:15") || tt.HasText("Offline") {
		t.Error(tt.Texts())
	}
	d.SecondaryAction.Running = false
	state.Refresh()
	tt.Frame()
	if tt.HasExactText("01:15") {
		t.Fatal("stale duration")
	}
}

func TestGitPreviewRemoved(t *testing.T) {
	d := sampleGitData()
	d.Commits[0].Files[0].NewText = "first"
	state := threadpanel.GitState{SelectedSHA: d.Commits[0].SHA}
	sig := ui.NewSignal(&d)
	tt := newGitPanelTester(t, theme.AppearanceDark, "en", 760, 700, func() {
		threadpanel.GitPanel(&state, sig, threadpanel.GitOptions{Width: 760, OnOpenCommitFile: func(string, string) {}})
	})
	row, ok := tt.AccessByRole(ui.RoleButton, "git.go")
	if !ok {
		t.Fatal("file missing")
	}
	tt.MoveTo(row.Bounds.Center())
	clickNamed(t, tt, "Quick preview diff: ui/threadpanel/git.go")
	sig.Set(nil)
	tt.Frame()
	tt.Frame()
	sig.Set(&d)
	tt.Frame()
	if _, ok := tt.Find("Hide diff preview: ui/threadpanel/git.go"); ok {
		t.Error("removed preview reopened")
	}
}

func TestGitLiveMeasurements(t *testing.T) {
	d := sampleGitData()
	measure := func(initial float32, zoom float32) float32 {
		app := func(size float32) *theme.Appearance {
			return theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: size}})
		}
		sig := ui.NewSignal(app(initial))
		state := threadpanel.GitState{SelectedSHA: d.Commits[0].SHA, DetailOpen: true}
		tt := panelTester(t, func() {
			theme.AdoptAppearance(sig)
			threadpanel.GitPanel(&state, ui.NewSignal(&d), threadpanel.GitOptions{Width: 420})
		}, 540, 800)
		tt.SetLocale("en")
		tt.SetZoom(zoom)
		tt.Frame()
		sig.Set(app(14.25))
		tt.Frame()
		tt.Frame()
		r, ok := tt.Find("Dev A")
		if !ok {
			t.Fatal(tt.Texts())
		}
		return r.X
	}
	for _, z := range []float32{1, 1.25} {
		if got, want := measure(14, z), measure(14.25, z); got != want {
			t.Errorf("live %v cold %v", got, want)
		}
	}
}

func TestArtifactAnonymousListIdentity(t *testing.T) {
	d := threadpanel.ArtifactsData{Items: []threadpanel.Artifact{
		{Title: "First", Revisions: []threadpanel.ArtifactRevision{{Path: "first.png"}}},
		{Title: "Second", Revisions: []threadpanel.ArtifactRevision{{Path: "second.png"}}},
		{ID: "selected", Title: "Selected"},
	}}
	state := threadpanel.ArtifactsState{SelectedID: "selected"}
	calls := 0
	tt := newArtifactsTester(t, &state, &d, &threadpanel.ArtifactsOptions{Width: 420, OnSelect: func(string) { calls++ }, OnOpenInWorkspace: func(string, string) { calls++ }}, theme.AppearanceLight, 420, 600, "en")
	for _, name := range []string{"First", "Second"} {
		r, ok := tt.Find(name)
		if !ok {
			t.Fatalf("missing anonymous row %s", name)
		}
		tt.MoveTo(r.Center())
		tt.Frame()
		tt.ClickAt(r.Center())
		tt.Frame()
		if calls != 0 || state.SelectedID != "selected" || state.DetailOpen {
			t.Fatalf("anonymous row %s became a selection", name)
		}
	}
}

func TestGitUnchangedChoiceDuringStaging(t *testing.T) {
	d := sampleGitData()
	d.CommitFiles = []threadpanel.GitFileSelection{{Path: "a"}, {Path: "b"}}
	state := threadpanel.GitState{PickFilesOpen: true}
	var staged string
	tt := newGitPanelTester(t, theme.AppearanceLight, "en", 420, 800, func() {
		threadpanel.GitPanel(&state, ui.NewSignal(&d), threadpanel.GitOptions{Width: 420, OnToggleCommitFile: func(path string, _ bool) { staged = path }})
	})
	row, ok := tt.AccessByRole(ui.RoleCheckBox, "a")
	if !ok {
		t.Fatal("missing checkbox")
	}
	p := row.Bounds.Center()
	tt.Press(p, 0)
	d.CommitFiles[1].Staged = true
	state.Refresh()
	tt.Frame()
	tt.Release(p)
	tt.Frame()
	if staged != "a" {
		t.Errorf("unchanged choice lost press, got %q", staged)
	}
}

func TestCollaborationResetSectionMap(t *testing.T) {
	checkCollaborationFit(t, false)
}
