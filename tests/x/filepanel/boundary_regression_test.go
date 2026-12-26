package filepanel_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestFilesPanelNonFiniteDimensions(t *testing.T) {
	nan := float32(math.NaN())
	var filesState filepanel.State
	defer filesState.Reset()
	filesPrefs := filepanel.Prefs{TreeWidth: nan}
	filesData := filepanel.Data{
		RootPath:  "/workspace/app",
		OpenFiles: []string{"main.go"},
		Document: &filepanel.Document{
			Path:     "main.go",
			Revision: "r1",
			Content:  "package main\n",
		},
	}
	ftt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		filepanel.Panel(&filesState, ui.NewSignal(&filesData), filepanel.Options{
			Prefs: &filesPrefs,
			Width: nan,
		})
	}, 720, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	ftt.SetLocale("en")
	ftt.Frame()
	if !ftt.HasText("main.go") {
		t.Fatalf("Panel failed to render with NaN prefs/width, texts=%v", ftt.Texts())
	}
}

func TestFilesPanelRefServerAndSessionChangesInvalidateTreeSignature(t *testing.T) {
	for _, tc := range []struct {
		name      string
		mutateRef func(*filetree.FileRef)
		wantSrv   string
		wantSess  string
	}{
		{
			name:      "ServerOnly",
			mutateRef: func(r *filetree.FileRef) { r.Server = "srv-b" },
			wantSrv:   "srv-b",
			wantSess:  "sess-a",
		},
		{
			name:      "SessionOnly",
			mutateRef: func(r *filetree.FileRef) { r.Session = "sess-b" },
			wantSrv:   "srv-a",
			wantSess:  "sess-b",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state filepanel.State
			defer state.Reset()

			baseRef := filetree.FileRef{
				Source:  "src-1",
				Server:  "srv-a",
				Session: "sess-a",
				Root:    "/workspace/app",
				Window:  "win-1",
				Path:    "mod",
			}
			data := filepanel.Data{
				RootPath: "/workspace/app",
				Tree: []*filetree.FileNode{
					{
						ID:        "dir-mod",
						Name:      "mod",
						Path:      "mod",
						Directory: true,
						Loaded:    false,
						Ref:       baseRef,
					},
				},
			}
			var reads []filetree.FileTreeRead
			tt := panelTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
				filepanel.Panel(&state, ui.NewSignal(&data), filepanel.Options{
					Width:     760,
					OnReadDir: func(read filetree.FileTreeRead) { reads = append(reads, read) },
				})
			}, 760, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()

			nextRef := baseRef
			tc.mutateRef(&nextRef)
			data.Tree = []*filetree.FileNode{
				{
					ID:        "dir-mod",
					Name:      "mod",
					Path:      "mod",
					Directory: true,
					Loaded:    false,
					Ref:       nextRef,
				},
			}
			state.Refresh()
			tt.Frame()

			if len(state.Tree.Nodes) != 1 {
				t.Fatalf("len(Tree.Nodes) = %d, want 1", len(state.Tree.Nodes))
			}
			if got := state.Tree.Nodes[0].Ref; got.Server != tc.wantSrv || got.Session != tc.wantSess {
				t.Fatalf("projected node Ref = %+v, want Server=%q Session=%q", got, tc.wantSrv, tc.wantSess)
			}
			if err := tt.Click("mod"); err != nil {
				t.Fatalf("click mod: %v", err)
			}
			tt.Frame()
			if len(reads) != 1 || reads[0].Item.Ref.Server != tc.wantSrv || reads[0].Item.Ref.Session != tc.wantSess {
				t.Fatalf("OnReadDir Ref = %+v, want Server=%q Session=%q", reads, tc.wantSrv, tc.wantSess)
			}
		})
	}
}
