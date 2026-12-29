package threadpanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestFeedbackDismissTracksMessage(t *testing.T) {
	msg := ui.NewSignal("Saved")
	tt := panelTester(t, func() {
		threadpanel.PanelFeedbackBar(msg, threadpanel.PanelFeedbackBarOptions{
			DismissLabel: prop.Str("Dismiss"),
			OnDismiss:    func() { msg.Set("") },
		})
	}, 420, 120, ui.TesterOptions{})
	btn, ok := tt.AccessNamed("Dismiss")
	if !ok {
		t.Fatal("missing dismiss button")
	}
	p := btn.Bounds.Center()
	tt.Press(p, 0)
	msg.Set("Failed")
	tt.Frame()
	tt.Release(p)
	if msg.Peek() != "Failed" {
		t.Fatal("dismissed replacement message")
	}
}

func TestGitActionRechecksValidationTarget(t *testing.T) {
	state := threadpanel.GitState{CommitMessage: "draft"}
	d := sampleGitData()
	data := ui.NewSignal(&d)
	validate := false
	tt := newGitPanelTester(t, theme.AppearanceLight, "en", 420, 720, func() {
		threadpanel.GitPanel(&state, data, threadpanel.GitOptions{
			ValidateCommitMessage: func(string) string {
				if validate {
					validate = false
					next := d
					next.Branch = "another"
					data.Set(&next)
				}
				return ""
			},
			OnPrimaryAction: func(string, string) { t.Error("submitted after branch changed") },
		})
	})
	validate = true
	if err := tt.Click("Commit"); err != nil {
		t.Fatal(err)
	}
	if validate {
		t.Fatal("validation did not run")
	}
}

func TestGitTimelineRespectsHostSelection(t *testing.T) {
	var state threadpanel.GitState
	d := sampleGitData()
	count := 0
	tt := newGitPanelTester(t, theme.AppearanceLight, "en", 340, 640, func() {
		threadpanel.GitPanel(&state, ui.NewSignal(&d), threadpanel.GitOptions{
			Width: 340,
			OnSelectCommit: func(string) {
				count++
				state.SelectedSHA = d.Commits[1].SHA
				state.DetailOpen = false
			},
		})
	})
	if err := tt.Click("Add Git inspector summary rows"); err != nil {
		t.Fatal(err)
	}
	if count != 1 || state.SelectedSHA != d.Commits[1].SHA || state.DetailOpen {
		t.Fatalf("callbacks=%d selection=%q detail=%v", count, state.SelectedSHA, state.DetailOpen)
	}
}
