package threadpanel_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func panelTester(t testing.TB, view func(), w, h float32, options ...ui.TesterOptions) *ui.Tester {
	t.Helper()
	opts := []testkit.Option{testkit.WithoutTheme(), testkit.WithSize(w, h)}
	if len(options) > 0 {
		opts = append(opts, testkit.WithPreferences(options[0].Preferences))
	}
	return testkit.New(t, view, opts...).Tester
}

func formatAccess(tt *ui.Tester) []string {
	var out []string
	for _, a := range tt.AccessAll() {
		out = append(out, fmt.Sprintf("(%v %q %v)", a.Role, a.Name, a.Bounds))
	}
	return out
}

func clickNamed(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatalf("click %q: %v; access=%+v", label, err, formatAccess(tt))
	}
	tt.Frame()
}

func countTextsEqual(tt *ui.Tester, target string) int {
	n := 0
	for _, s := range tt.Texts() {
		if s == target {
			n++
		}
	}
	return n
}

func TestOverviewNilDataMountsCleanly(t *testing.T) {
	var st threadpanel.OverviewState
	var el ui.Element
	tt := panelTester(t, func() {
		el = threadpanel.Overview(&st, nil, threadpanel.OverviewOptions{})
	}, 360, 240)
	tt.Frame()
	if !el.Valid() {
		t.Fatal("Overview(&st, nil, zero) returned invalid element")
	}
}

func TestPanelOwnedStateClose(t *testing.T) {
	(*threadpanel.ArtifactViewState)(nil).Reset()
	(*threadpanel.ArtifactsState)(nil).Reset()
	(*threadpanel.GitState)(nil).Reset()
	doc := sampleArtifactsData().Items[1]
	for _, tc := range []struct {
		name  string
		state interface{ Reset() }
		build func(any)
	}{
		{"document", &threadpanel.ArtifactViewState{}, func(v any) {
			threadpanel.ArtifactView(v.(*threadpanel.ArtifactViewState), ui.NewSignal(&doc), threadpanel.ArtifactViewOptions{})
		}},
		{"artifacts", &threadpanel.ArtifactsState{SelectedID: doc.ID}, func(v any) {
			threadpanel.ArtifactsPanel(v.(*threadpanel.ArtifactsState), ui.NewSignal(&threadpanel.ArtifactsData{Items: []threadpanel.Artifact{doc}}), threadpanel.ArtifactsOptions{Width: 850})
		}},
		{"actions", &threadpanel.GitState{}, func(v any) {
			gitData := sampleGitData()
			threadpanel.GitPanel(v.(*threadpanel.GitState), ui.NewSignal(&gitData), threadpanel.GitOptions{})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			show := ui.NewSignal(true)
			tt := panelTester(t, func() {
				ui.Show(show.Get, func() { tc.build(tc.state) })
			}, 850, 700, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			if tc.name == "actions" {
				tt.SetLocale("en")
			}
			for i := range 2 {
				tt.Frame()
				tt.Frame()
				switch st := tc.state.(type) {
				case *threadpanel.ArtifactViewState:
					if st.Markdown.View() == nil {
						t.Fatalf("missing reader on pass %d, text=%v", i, tt.HasText("Final Report"))
					}
				case *threadpanel.ArtifactsState:
					if !tt.HasText("Final Report") {
						t.Fatal("missing document preview")
					}
				case *threadpanel.GitState:
					if err := tt.Click("More Git actions"); err != nil {
						t.Fatal(err)
					}
					if !tt.HasText("Amend last commit") {
						t.Fatal("missing Git action")
					}
				}
				tc.state.Reset()
				tc.state.Reset()
				if st, ok := tc.state.(*threadpanel.ArtifactViewState); ok && st.Markdown.View() != nil {
					t.Fatal("reader remained attached")
				}
				if tt.HasText("Amend last commit") {
					t.Fatal("action menu remained open")
				}
				show.Set(false)
				tt.Frame()
				if tt.Timers() != 0 {
					t.Fatalf("retained %d timers", tt.Timers())
				}
				show.Set(true)
			}
		})
	}
}
