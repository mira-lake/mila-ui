package threadpanel_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func BenchmarkThreadPanelSnapshots(b *testing.B) {
	for _, n := range []int{100, 10000} {
		b.Run(fmt.Sprintf("Collapsed/%d", n), func(b *testing.B) {
			d := threadpanel.CollaborationData{Now: sampleCollabNow()}
			for i := range n {
				d.Members = append(d.Members, threadpanel.CollabMember{ID: fmt.Sprint(i), Relation: session.CollabRelationChildSession, Completed: true})
			}
			sig := ui.NewSignal(&d)
			var state threadpanel.CollaborationState
			prefs := threadpanel.CollaborationPrefs{Filter: threadpanel.CollabFilterAll}
			tt := panelTester(b, func() { threadpanel.CollaborationPanel(&state, sig, threadpanel.CollaborationOptions{Prefs: &prefs}) }, 420, 640)
			tt.Frame()
			tt.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				next := d
				next.Now = d.Now.Add(time.Duration(i+1) * time.Second)
				sig.Set(&next)
				tt.Frame()
			}
		})
	}
	b.Run("Width", func(b *testing.B) {
		var d threadpanel.CollaborationData
		for i := range 1000 {
			d.Members = append(d.Members, threadpanel.CollabMember{ID: fmt.Sprint(i), Relation: session.CollabRelationSibling})
		}
		var state threadpanel.CollaborationState
		tt := panelTester(b, func() {
			threadpanel.CollaborationPanel(&state, ui.NewSignal(&d), threadpanel.CollaborationOptions{FitViewport: true})
		}, 420, 420)
		tt.Frame()
		tt.Frame()
		b.ReportAllocs()
		b.ResetTimer()
		for i := range b.N {
			tt.Resize(440+float32(i%2)*20, 420)
			tt.Frame()
			tt.Frame()
		}
	})
	for _, kind := range []string{"Selection", "Clock", "Narrow"} {
		b.Run("Artifacts/"+kind, func(b *testing.B) {
			d := threadpanel.ArtifactsData{Now: sampleCollabNow()}
			for i := range 1000 {
				id := fmt.Sprint(i)
				d.Items = append(d.Items, threadpanel.Artifact{ID: id, Title: id, Revisions: []threadpanel.ArtifactRevision{{Path: id, UpdatedAt: d.Now}}, SiblingIDs: []string{"2"}})
			}
			state := threadpanel.ArtifactsState{SelectedID: "999", DetailOpen: true}
			sig := ui.NewSignal(&d)
			w := float32(760)
			if kind == "Narrow" {
				w = 420
			}
			tt := panelTester(b, func() { threadpanel.ArtifactsPanel(&state, sig, threadpanel.ArtifactsOptions{Width: w}) }, w, 640)
			tt.Frame()
			tt.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				if kind == "Selection" {
					state.SelectedID = fmt.Sprint(i % 2)
					state.Refresh()
				} else {
					next := d
					next.Now = d.Now.Add(time.Duration(i+1) * time.Second)
					sig.Set(&next)
				}
				tt.Frame()
			}
		})
	}
	for _, idx := range []int{0, 9999} {
		b.Run(fmt.Sprintf("History/%d", idx), func(b *testing.B) {
			d := threadpanel.GitData{Now: sampleCollabNow()}
			for i := range 10000 {
				d.Commits = append(d.Commits, threadpanel.GitCommit{SHA: fmt.Sprintf("%040d", i)})
			}
			sig := ui.NewSignal(&d)
			state := threadpanel.GitState{SelectedSHA: d.Commits[idx].SHA, DetailOpen: true}
			tt := panelTester(b, func() { threadpanel.GitPanel(&state, sig, threadpanel.GitOptions{Width: 420}) }, 420, 640)
			tt.Frame()
			tt.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				next := d
				next.Now = d.Now.Add(time.Duration(i+1) * time.Second)
				sig.Set(&next)
				tt.Frame()
			}
		})
	}
	for _, n := range []int{10, 1000} {
		for _, kind := range []string{"Stage", "Preview", "Menu"} {
			b.Run(fmt.Sprintf("%s/%d", kind, n), func(b *testing.B) {
				d := sampleGitData()
				state := threadpanel.GitState{PickFilesOpen: true}
				for i := range n {
					path := fmt.Sprintf("f%d.go", i)
					switch kind {
					case "Stage":
						d.CommitFiles = append(d.CommitFiles, threadpanel.GitFileSelection{Path: path})
					case "Preview":
						state.SelectedSHA = d.Commits[0].SHA
						state.DetailOpen = true
						d.Commits[0].Files = append(d.Commits[0].Files, threadpanel.GitCommitFile{Path: path, NewText: "added"})
					case "Menu":
						d.MenuActions = append(d.MenuActions, threadpanel.GitMenuAction{ID: path, Label: path})
					}
				}
				sig := ui.NewSignal(&d)
				tt := panelTester(b, func() {
					threadpanel.GitPanel(&state, sig, threadpanel.GitOptions{Width: 420, OnOpenCommitFile: func(string, string) {}, OnToggleCommitFile: func(string, bool) {}})
				}, 420, 840)
				tt.SetLocale("en")
				tt.Frame()
				tt.Frame()
				b.ReportAllocs()
				b.ResetTimer()
				for i := range b.N {
					switch kind {
					case "Stage":
						next := d
						next.CommitFiles = slices.Clone(d.CommitFiles)
						next.CommitFiles[0].Staged = i%2 == 0
						sig.Set(&next)
					case "Preview":
						r, ok := tt.Find("f0.go")
						if !ok {
							b.Fatal("file missing")
						}
						tt.MoveTo(r.Center())
						tt.Frame()
						label := "Quick preview diff: f0.go"
						if i%2 == 1 {
							label = "Hide diff preview: f0.go"
						}
						if err := tt.Click(label); err != nil {
							b.Fatal(err)
						}
					case "Menu":
						next := d
						next.Now = d.Now.Add(time.Duration(i+1) * time.Second)
						sig.Set(&next)
					}
					tt.Frame()
				}
			})
		}
	}
}
