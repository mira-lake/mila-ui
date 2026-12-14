package threadpanel_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func TestSessionEnvFooterPlanCardAndFeedbackBar(t *testing.T) {
	hidden := ui.NewSignal(false)
	planOpen := ui.NewSignal(true)
	feedback := "Saved internal/app.go"
	items := []checklist.TodoItem{
		{ID: "1", Title: "Audit controls", Status: checklist.TodoCompleted},
		{ID: "2", Title: "Extract shared widgets", Status: checklist.TodoInProgress},
	}

	tt := panelTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(12)).Children(func() {
			threadpanel.CompanionPlanCard(planOpen, items, threadpanel.CompanionPlanCardOptions{}).Key("plan")
			ui.Show(hidden.Get, func() {
				threadpanel.SessionEnvRestoreButton(threadpanel.SessionEnvRestoreOptions{
					Label:     prop.Str("Show environment bar"),
					OnRestore: func() { hidden.Set(false) },
				}).Key("restore")
			}, func() {
				threadpanel.SessionEnvFooter(threadpanel.SessionEnvFooterOptions{
					Label:       prop.Str("Bottom environment bar"),
					Node:        prop.Str("node-a"),
					NodeIcon:    icons.Server,
					Project:     prop.Str("studio-app"),
					ProjectIcon: icons.FolderGit2,
					Branch:      prop.Str("main"),
					HideLabel:   prop.Str("Hide environment bar"),
					OnHide:      func() { hidden.Set(true) },
				}).Key("env-footer")
			})
			threadpanel.PanelFeedbackBar(feedback, threadpanel.PanelFeedbackBarOptions{
				DismissLabel: prop.Str("Dismiss notice"),
				OnDismiss:    func() { feedback = "" },
			}).Key("feedback")
		})
	}, 640, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	if !tt.HasText("1 / 2") || !tt.HasText("Audit controls") || !tt.HasText("node-a") || !tt.HasText("Saved internal/app.go") {
		t.Fatalf("missing rendered content: %v", tt.Texts())
	}

	if err := tt.Click("Hide environment bar"); err != nil {
		t.Fatalf("click hide env bar: %v", err)
	}
	if !hidden.Peek() {
		t.Fatal("expected hidden=true after hide click")
	}
	if err := tt.Click("Show environment bar"); err != nil {
		t.Fatalf("click restore env bar: %v", err)
	}
	if hidden.Peek() {
		t.Fatal("expected hidden=false after restore click")
	}

	if err := tt.Click("Dismiss notice"); err != nil {
		t.Fatalf("click dismiss feedback: %v", err)
	}
	if feedback != "" {
		t.Fatalf("expected empty feedback after dismiss, got %q", feedback)
	}
}

func TestSessionEnvFooterLongNodeKeepsHideButtonInBounds(t *testing.T) {
	hidden := false
	var bar ui.Element
	tt := panelTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			bar = threadpanel.SessionEnvFooter(threadpanel.SessionEnvFooterOptions{
				Node:      prop.Str("very-long-worker-node-name-for-narrow-footer-truncation-check"),
				Project:   prop.Str("studio-app"),
				Branch:    prop.Str("feature/very-long-branch-name"),
				HideLabel: prop.Str("Hide bar"),
				OnHide:    func() { hidden = true },
			}).Key("env")
		})
	}, 280, 100, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()

	barBounds := bar.LayoutBounds()
	hideBtn, ok := tt.AccessByRole(ui.RoleButton, "Hide bar")
	if !ok {
		t.Fatal("missing Hide bar button")
	}
	if hideBtn.Bounds.X+hideBtn.Bounds.W > barBounds.X+barBounds.W+1 {
		t.Fatalf("hide button pushed outside footer bounds: btn=%+v bar=%+v", hideBtn.Bounds, barBounds)
	}
	if err := tt.Click("Hide bar"); err != nil {
		t.Fatalf("click Hide bar: %v", err)
	}
	if !hidden {
		t.Fatal("expected OnHide to fire")
	}
}
