package threadpanel_test

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func mountedOverview(t testing.TB, state *threadpanel.OverviewState, data *ui.Signal[*threadpanel.OverviewData], opts threadpanel.OverviewOptions) *ui.Tester {
	t.Helper()
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{}))
		threadpanel.Overview(state, data, opts)
	}, 420, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	return tt
}

func TestOverviewLiveSelection(t *testing.T) {
	for _, id := range []string{"automations", "forks", "commits"} {
		t.Run(id, func(t *testing.T) {
			var state threadpanel.OverviewState
			d := &threadpanel.OverviewData{Automations: []threadpanel.OverviewAutomation{{ID: "a", Title: "automations"}}, Forks: []threadpanel.OverviewFork{{ID: "a", Title: "forks"}}, Commits: []threadpanel.GitCommit{{SHA: "a", Subject: "commits"}}}
			calls := 0
			tt := mountedOverview(t, &state, ui.NewSignal(d), threadpanel.OverviewOptions{OnSelectCommit: func(string) { calls++ }})
			state.Selected = nil
			row, ok := tt.Find(id)
			if !ok {
				t.Fatal(tt.Texts())
			}
			tt.ClickAt(row.Center())
			if state.Selected[id] != "a" || id == "commits" && calls != 1 {
				t.Fatalf("selection %v, calls %d", state.Selected, calls)
			}
		})
	}
}

func TestOverviewLiveOpen(t *testing.T) {
	var state threadpanel.OverviewState
	tt := mountedOverview(t, &state, ui.NewSignal(&threadpanel.OverviewData{Artifacts: []threadpanel.Artifact{{ID: "a", Title: "Spec"}}}), threadpanel.OverviewOptions{})
	old := state.Open["artifacts"]
	next := false
	state.Open = map[string]*bool{"artifacts": &next}
	state.Refresh()
	tt.Frame()
	if tt.HasText("Spec") {
		t.Error("replacement flag did not collapse artifacts")
	}
	if err := tt.Click("Artifacts"); err != nil {
		t.Fatal(err)
	}
	if !next || !*old || !tt.HasText("Spec") {
		t.Fatalf("open=%v detached=%v", next, *old)
	}
}

func TestOverviewLiveRevisions(t *testing.T) {
	var state threadpanel.OverviewState
	d := &threadpanel.OverviewData{Artifacts: sampleOverviewData().Artifacts[:1]}
	data := ui.NewSignal(d)
	tt := mountedOverview(t, &state, data, threadpanel.OverviewOptions{})
	state.OpenArtifactDetails("specification")
	tt.Frame()
	if !tt.HasText("review-spec-v2.md") {
		t.Fatal(tt.Texts())
	}
	art := d.Artifacts[0]
	art.Revisions = nil
	data.Set(&threadpanel.OverviewData{Artifacts: []threadpanel.Artifact{art}})
	tt.Frame()
	if state.ArtifactDetailsOpen(art.ID) {
		t.Error("missing revisions kept details open")
	}
	if tt.HasText("review-spec-v2.md") {
		t.Error("details still visible on the frame that removed the last revision")
	}
	data.Set(d)
	tt.Frame()
	if tt.HasText("review-spec-v2.md") {
		t.Error("details reopened")
	}
}

func TestOverviewArtifactProjectionAllocations(t *testing.T) {
	// Keep the visible list small so the measurement isolates the cost of
	// rebuilding the full artifact index and row buffer.
	state := threadpanel.OverviewState{ArtifactSearch: true, ArtifactQuery: "match"}
	data := &threadpanel.OverviewData{Artifacts: make([]threadpanel.Artifact, 1024)}
	for i := range data.Artifacts {
		id := fmt.Sprint(i)
		data.Artifacts[i] = threadpanel.Artifact{ID: id, Title: id}
	}
	data.Artifacts[0].Title = "First match"
	data.Artifacts[1].Title = "Second match"
	tt := mountedOverview(t, &state, ui.NewSignal(data), threadpanel.OverviewOptions{})
	if !tt.HasText("First match") || !tt.HasText("Second match") {
		t.Fatal("missing filtered artifacts")
	}
	for _, change := range []string{"selection", "expansion"} {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		for i := range 10 {
			if change == "selection" {
				state.ArtifactSelected = data.Artifacts[i%2].ID
			} else {
				state.Expanded["artifacts"] = !state.Expanded["artifacts"]
			}
			state.Refresh()
			tt.Frame()
		}
		runtime.ReadMemStats(&after)
		bytes := (after.TotalAlloc - before.TotalAlloc) / 10
		t.Logf("%s allocated %d bytes per refresh", change, bytes)
		if bytes > 64<<10 {
			t.Errorf("%s allocated %d bytes per refresh with unchanged artifacts", change, bytes)
		}
	}
}

func TestOverviewLiveVersionPicker(t *testing.T) {
	var state threadpanel.OverviewState
	tt := mountedOverview(t, &state, ui.NewSignal(&threadpanel.OverviewData{Artifacts: sampleOverviewData().Artifacts[:1]}), threadpanel.OverviewOptions{})
	state.OpenArtifactDetails("specification")
	tt.Frame()
	combo, ok := tt.AccessByRole(ui.RoleButton, "Toggle options")
	if !ok {
		t.Fatal(formatAccess(tt))
	}
	tt.ClickAt(combo.Bounds.Center())
	state.ArtifactVersions = nil
	if err := tt.Click("v1"); err != nil {
		t.Fatal(err)
	}
	if state.ArtifactVersions["specification"] != "1" {
		t.Fatal(state.ArtifactVersions)
	}
}

func TestOverviewLiveSearch(t *testing.T) {
	state := threadpanel.OverviewState{ArtifactQuery: "missing", CollaborationSearch: true, CollaborationQuery: "needle"}
	d := &threadpanel.OverviewData{Artifacts: []threadpanel.Artifact{{ID: "a", Title: "Spec"}}, Collaborators: []threadpanel.OverviewCollaborator{{ID: "p", Title: "Parent"}}}
	data := ui.NewSignal(d)
	tt := mountedOverview(t, &state, data, threadpanel.OverviewOptions{})
	if !tt.HasText("Spec") {
		t.Error("hidden query filtered artifacts")
	}
	next := *d
	next.Collaborators = append(next.Collaborators, threadpanel.OverviewCollaborator{ID: "c", ParentID: "p", Title: "NeedleChild"})
	data.Set(&next)
	tt.Frame()
	if !tt.HasText("NeedleChild") {
		t.Fatal(tt.Texts())
	}
	*state.CollaborationFilterOpen["p"] = false
	state.Refresh()
	tt.Frame()
	if tt.HasText("NeedleChild") {
		t.Error("lost manual collapse")
	}
}

func TestOverviewLiveSearchFit(t *testing.T) {
	open := true
	state := threadpanel.OverviewState{ArtifactSearch: true, Open: map[string]*bool{"artifacts": &open}}
	d := &threadpanel.OverviewData{Commits: sampleOverviewData().Commits}
	for i := range 40 {
		id := fmt.Sprintf("item%02d", i)
		d.Artifacts = append(d.Artifacts, threadpanel.Artifact{ID: id, Title: id})
	}
	tt := mountedOverview(t, &state, ui.NewSignal(d), threadpanel.OverviewOptions{FitViewport: true})
	if *state.Open["commits"] {
		t.Fatal("expected commits to be folded")
	}
	if err := tt.Focus("Search artifacts"); err != nil {
		t.Fatal(err)
	}
	tt.Type("item09")
	tt.Frame()
	if !*state.Open["commits"] || tt.HasText("item08") {
		t.Fatalf("query %q, commits %v", state.ArtifactQuery, *state.Open["commits"])
	}
}

func TestOverviewLiveFiles(t *testing.T) {
	var state threadpanel.OverviewState
	var paths []string
	files := []threadpanel.GitCommitFile{{Path: "docs/start.md", Added: 1}, {Path: "docs", Deleted: 12}, {Path: "docs", Added: 2}, {Added: 4}}
	tt := mountedOverview(t, &state, ui.NewSignal(&threadpanel.OverviewData{CommittedFiles: files}), threadpanel.OverviewOptions{OnSelectFile: func(p string) { paths = append(paths, p) }})
	if tt.HasText("+7") {
		t.Error("totals included empty or duplicate files")
	}
	for i, label := range []string{"docs · 1", "docs · +0 −12"} {
		row, ok := tt.AccessByRole(ui.RoleTreeItem, label)
		if !ok {
			t.Fatal(formatAccess(tt))
		}
		tt.ClickAt(row.Bounds.Center())
		if len(paths) != i {
			t.Fatalf("click %q, callbacks %v", label, paths)
		}
	}
}

func TestOverviewLiveNotify(t *testing.T) {
	var state threadpanel.OverviewState
	state.EnsureInitialized(threadpanel.OverviewData{})
	state.EnsureInitialized(threadpanel.OverviewData{ParentOptions: []threadpanel.OverviewSelectOption{{ID: "p"}}, NotifyOptions: []threadpanel.OverviewSelectOption{{ID: "daily"}}})
	if state.Notify != "daily" {
		t.Fatal(state.Notify)
	}
}

func TestOverviewLiveMetadata(t *testing.T) {
	var state threadpanel.OverviewState
	label := ui.NewSignal("Key")
	tt := mountedOverview(t, &state, ui.NewSignal(&threadpanel.OverviewData{Metadata: []descriptions.DescriptionItem{{ID: "key", Label: label.Get, Value: prop.Str("First")}, {ID: "wrap", Label: prop.Str("Wrap"), Value: prop.Str(strings.Repeat("long value ", 16))}}}), threadpanel.OverviewOptions{})
	row, ok := tt.AccessByRole(ui.RoleListItem, "Wrap")
	if !ok || row.Bounds.H < 40 {
		t.Error("host wrapping ignored", row.Bounds)
	}
	before, _ := tt.Find("First")
	label.Set("Additional attribute")
	tt.Frame()
	after, _ := tt.Find("First")
	if after.X <= before.X {
		t.Error("label column stayed fixed", before, after)
	}
}

func TestOverviewLivePickerResize(t *testing.T) {
	var state threadpanel.OverviewState
	tt := mountedOverview(t, &state, ui.NewSignal(&threadpanel.OverviewData{BaseOptions: sampleOverviewData().BaseOptions}), threadpanel.OverviewOptions{})
	combo, ok := tt.AccessByRole(ui.RoleComboBox, "Comparison base")
	if !ok {
		t.Fatal(formatAccess(tt))
	}
	tt.ClickAt(combo.Bounds.Center())
	tt.Type("ori")
	tt.Resize(421, 800)
	tt.Frame()
	tt.Frame()
	tt.Type("gin")
	if state.BaseQuery != "origin" {
		t.Fatalf("query %q, text %v", state.BaseQuery, tt.Texts())
	}
}

func TestOverviewLiveReveal(t *testing.T) {
	var state threadpanel.OverviewState
	d := &threadpanel.OverviewData{Collaborators: []threadpanel.OverviewCollaborator{{ID: "a", Title: "Current"}}}
	data := ui.NewSignal(d)
	tt := mountedOverview(t, &state, data, threadpanel.OverviewOptions{})
	state.RevealCollaborator(d.Collaborators, "late")
	tt.Frame()
	if err := tt.Focus("Current"); err != nil {
		t.Fatal(err)
	}
	next := *d
	next.Collaborators = append(next.Collaborators, threadpanel.OverviewCollaborator{ID: "late", Title: "Late"})
	data.Set(&next)
	tt.Frame()
	if tt.Focused("Late") || state.CollaborationSelected == "late" {
		t.Error("stale reveal took focus")
	}
}

func TestOverviewLiveHeight(t *testing.T) {
	var state threadpanel.OverviewState
	h := ui.NewSignal(float32(300))
	d := &threadpanel.OverviewData{Commits: sampleOverviewData().Commits}
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{}))
		ui.Column().Style(s.Height(h), s.Width(s.Fill)).Children(func() { threadpanel.Overview(&state, ui.NewSignal(d), threadpanel.OverviewOptions{FitViewport: true}) })
	}, 420, 900)
	tt.Frame()
	tt.Frame()
	initial, _, _ := state.OverviewAutoLimits()
	h.Set(0)
	tt.Frame()
	tt.Frame()
	state.Refresh()
	tt.Frame()
	h.Set(300)
	tt.Frame()
	tt.Frame()
	if got, _, _ := state.OverviewAutoLimits(); got != initial {
		t.Fatalf("limit %d -> %d", initial, got)
	}
}

func BenchmarkOverviewLive(b *testing.B) {
	for _, kind := range []string{"duration", "clock", "files", "height", "search"} {
		b.Run(kind, func(b *testing.B) {
			var state threadpanel.OverviewState
			d := &threadpanel.OverviewData{Now: time.Unix(1000000, 0)}
			for i := range 1000 {
				id := fmt.Sprint(i)
				if kind == "duration" {
					d.Commits = append(d.Commits, threadpanel.GitCommit{SHA: id, Subject: id, Timestamp: d.Now.Add(-time.Hour)})
					art := threadpanel.Artifact{ID: id, Title: id}
					for j := range 10 {
						art.Revisions = append(art.Revisions, threadpanel.ArtifactRevision{ID: fmt.Sprint(j)})
					}
					d.Artifacts = append(d.Artifacts, art)
				} else if kind == "files" {
					d.CommittedFiles = append(d.CommittedFiles, threadpanel.GitCommitFile{Path: id})
				} else {
					d.Collaborators = append(d.Collaborators, threadpanel.OverviewCollaborator{ID: id, Title: id, ParentID: "root"})
				}
			}
			d.Collaborators = append(d.Collaborators, threadpanel.OverviewCollaborator{ID: "root", Title: "Root"})
			state.CollaborationSearch = kind == "search"
			state.CollaborationQuery = "missing"
			data := ui.NewSignal(d)
			tt := mountedOverview(b, &state, data, threadpanel.OverviewOptions{FitViewport: true})
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				next := *d
				switch kind {
				case "duration":
					next.Collaborators = []threadpanel.OverviewCollaborator{{ID: "root", Title: "Root", Duration: fmt.Sprint(i)}}
				case "clock":
					next.Now = d.Now.Add(time.Duration(i) * time.Second)
				case "height":
					tt.Resize(420, 800+float32(i%2))
				case "search":
					state.CollaborationQuery = fmt.Sprintf("missing%d", i)
					state.Refresh()
				case "files":
					next.CommittedFiles = append([]threadpanel.GitCommitFile(nil), d.CommittedFiles...)
					next.CommittedFiles[0].OldText = fmt.Sprint(i)
				}
				data.Set(&next)
				tt.Frame()
			}
		})
	}
}

func TestOverviewLiveFileBody(t *testing.T) {
	var state threadpanel.OverviewState
	data := ui.NewSignal(&threadpanel.OverviewData{CommittedFiles: []threadpanel.GitCommitFile{{Path: "test.go", OldText: "old"}}})
	tt := mountedOverview(t, &state, data, threadpanel.OverviewOptions{})
	before := tt.Stats().Made
	data.Set(&threadpanel.OverviewData{CommittedFiles: []threadpanel.GitCommitFile{{Path: "test.go", OldText: "new"}}})
	tt.Frame()
	if made := tt.Stats().Made - before; made != 0 {
		t.Fatalf("body-only change recreated %d elements", made)
	}
}

func TestOverviewLiveDisclosure(t *testing.T) {
	for _, key := range []bool{true, false} {
		var state threadpanel.OverviewState
		items := sampleOverviewData().Collaborators
		tt := mountedOverview(t, &state, ui.NewSignal(&threadpanel.OverviewData{Collaborators: items}), threadpanel.OverviewOptions{})
		old := state.CollaborationOpen["keyboard"]
		state.CollaborationOpen = nil
		row, ok := tt.AccessByRole(ui.RoleTreeItem, items[2].Title)
		if !ok {
			t.Fatal(formatAccess(tt))
		}
		if key {
			if err := tt.Focus(row.Name); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyRight)
		} else {
			tt.ClickAt(ui.Point{X: row.Bounds.X + 23, Y: row.Bounds.Y + 14})
		}
		if *old || state.CollaborationOpen["keyboard"] == nil || !*state.CollaborationOpen["keyboard"] {
			t.Errorf("keyboard %t, detached %t, new %v", key, *old, state.CollaborationOpen)
		}
	}
}

func TestOverviewLiveAnonymousRow(t *testing.T) {
	state := threadpanel.OverviewState{ArtifactSelected: "anon:0"}
	data := ui.NewSignal(&threadpanel.OverviewData{Artifacts: []threadpanel.Artifact{{ID: "anon:0", Title: "Named"}}})
	tt := mountedOverview(t, &state, data, threadpanel.OverviewOptions{})
	data.Set(&threadpanel.OverviewData{Artifacts: []threadpanel.Artifact{{Title: "Temporary"}}})
	tt.Frame()
	for _, row := range tt.AccessAll() {
		if row.Selected && row.Name == "Temporary" {
			t.Fatal("anonymous row inherited selection")
		}
	}
}

func TestOverviewLiveArtifactPress(t *testing.T) {
	for _, label := range []string{"Review specification", "Artifact details: Review specification"} {
		t.Run(label, func(t *testing.T) {
			var state threadpanel.OverviewState
			opened := ""
			data := ui.NewSignal(&threadpanel.OverviewData{Artifacts: sampleOverviewData().Artifacts[:1]})
			tt := mountedOverview(t, &state, data, threadpanel.OverviewOptions{OnOpenArtifact: func(_, version string) { opened = version }})
			trigger, ok := tt.AccessByRole(ui.RoleButton, label)
			if !ok {
				t.Fatal(formatAccess(tt))
			}
			point := trigger.Bounds.Center()
			tt.Press(point, 0)
			state.ArtifactVersions["specification"] = "1"
			state.Refresh()
			tt.Frame()
			tt.Release(point)
			if opened != "" || state.ArtifactDetailsOpen("specification") {
				t.Fatalf("version changed while pressed, opened %q or popover", opened)
			}
		})
	}
}

func TestOverviewLiveVersionMapReplacement(t *testing.T) {
	var state threadpanel.OverviewState
	initial := threadpanel.OverviewData{Artifacts: sampleOverviewData().Artifacts[:1]}
	data := ui.NewSignal(&initial)
	tt := mountedOverview(t, &state, data, threadpanel.OverviewOptions{})
	state.ArtifactVersions = map[string]string{"specification": "1"}
	next := initial
	next.Now = initial.Now.Add(time.Second)
	data.Set(&next)
	tt.Frame()
	if !tt.HasExactText("v1") {
		t.Fatal("stale version after replacement", tt.Texts())
	}
}

func TestOverviewRejectedChoicesCanBeRetried(t *testing.T) {
	for _, name := range []string{"Parent", "Notify parent", "Comparison base"} {
		t.Run(name, func(t *testing.T) {
			var state threadpanel.OverviewState
			choices := []threadpanel.OverviewSelectOption{{ID: "a", Label: "Accepted"}, {ID: "b", Label: "Rejected"}}
			data := &threadpanel.OverviewData{ParentOptions: choices, NotifyOptions: choices, BaseOptions: choices}
			calls := 0
			reject := func(string) {
				calls++
				reset := "a"
				if calls == 2 {
					reset = ""
				}
				state.Parent, state.Notify, state.Base = reset, reset, reset
				state.Refresh()
			}
			tt := mountedOverview(t, &state, ui.NewSignal(data), threadpanel.OverviewOptions{OnParentChange: reject, OnNotifyChange: reject, OnBaseChange: reject})
			for attempt := range 2 {
				role := ui.RoleComboBox
				if name == "Notify parent" {
					role = ui.RolePopUpButton
				}
				trigger, ok := tt.AccessByRole(role, name)
				if !ok {
					t.Fatal("missing picker")
				}
				tt.ClickAt(trigger.Bounds.Center())
				tt.Frame()
				if err := tt.Click("Rejected"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				if strings.Count(strings.Join(tt.Texts(), "|"), "Accepted") != 3 {
					t.Fatalf("attempt %d lost default: %v", attempt, tt.Texts())
				}
			}
			if calls != 2 {
				t.Fatalf("callbacks=%d", calls)
			}
		})
	}
}

func TestArtifactsRejectedVersionCanBeRetried(t *testing.T) {
	data := sampleArtifactsData()
	state := &threadpanel.ArtifactsState{SelectedID: "doc-1", SelectedVersions: map[string]string{"doc-1": "2"}}
	calls := 0
	opts := threadpanel.ArtifactsOptions{Width: 760, OnSelectVersion: func(id, rev string) { calls++; state.SelectedVersions[id] = "2"; state.Refresh() }}
	tt := newArtifactsTester(t, state, &data, &opts, theme.AppearanceDark, 760, 680, "en")
	for range 2 {
		if err := tt.Click("Version"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if err := tt.Click("v1"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	if calls != 2 {
		t.Fatalf("callbacks=%d", calls)
	}
}
