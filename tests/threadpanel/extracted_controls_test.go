package threadpanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func TestSessionEnvFooterPlanCardAndFeedbackBar(t *testing.T) {
	hidden := false
	planOpen := true
	feedback := "Saved internal/app.go"
	items := []checklist.TodoItem{
		{ID: "1", Title: "Audit controls", Status: checklist.TodoCompleted},
		{ID: "2", Title: "Extract shared widgets", Status: checklist.TodoInProgress},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(12).Gap(12).Children(func() {
			c.Key("plan")
			threadpanel.CompanionPlanCard(c, &planOpen, items, threadpanel.CompanionPlanCardOptions{
				ReduceMotion: true,
			})
			if hidden {
				c.Key("restore")
				threadpanel.SessionEnvRestoreButton(c, threadpanel.SessionEnvRestoreOptions{
					Label:        "Show environment bar",
					ReduceMotion: true,
					OnRestore:    func() { hidden = false },
				})
			} else {
				c.Key("env-footer")
				threadpanel.SessionEnvFooter(c, threadpanel.SessionEnvFooterOptions{
					Label:        "Bottom environment bar",
					Node:         "usw1",
					NodeIcon:     icons.Server(),
					Project:      "studio-app",
					ProjectIcon:  icons.FolderGit2(),
					Branch:       "main",
					HideLabel:    "Hide environment bar",
					ReduceMotion: true,
					OnHide:       func() { hidden = true },
				})
			}
			c.Key("feedback")
			threadpanel.PanelFeedbackBar(c, feedback, threadpanel.PanelFeedbackBarOptions{
				DismissLabel: "Dismiss notice",
				ReduceMotion: true,
				OnDismiss:    func() { feedback = "" },
			})
		})
	}, 640, 480)

	if !tt.HasText("1 / 2") || !tt.HasText("Audit controls") || !tt.HasText("usw1") || !tt.HasText("Saved internal/app.go") {
		t.Fatalf("missing rendered content: %v", tt.Texts())
	}

	if err := tt.Click("Hide environment bar"); err != nil {
		t.Fatalf("click hide env bar: %v", err)
	}
	if !hidden {
		t.Fatal("expected hidden=true after hide click")
	}
	if err := tt.Click("Show environment bar"); err != nil {
		t.Fatalf("click restore env bar: %v", err)
	}
	if hidden {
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
	var barBounds ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(12).Children(func() {
			c.Key("env")
			bar := threadpanel.SessionEnvFooter(c, threadpanel.SessionEnvFooterOptions{
				Node:         "very-long-worker-node-name-for-narrow-footer-truncation-check",
				Project:      "studio-app",
				Branch:       "feature/very-long-branch-name",
				HideLabel:    "Hide bar",
				ReduceMotion: true,
				OnHide:       func() { hidden = true },
			})
			barBounds = bar.LayoutBounds()
		})
	}, 280, 100)
	tt.Frame()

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
