package sessioncanvas_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
	"github.com/mira-lake/mila-ui/x/todo"
)

func TestEnvFooterAndPlanCard(t *testing.T) {
	hidden := ui.NewSignal(false)
	planOpen := ui.NewSignal(true)
	items := []todo.Item{
		{ID: "1", Title: "Audit controls", Status: todo.Completed},
		{ID: "2", Title: "Extract shared widgets", Status: todo.InProgress},
	}

	tt := panelTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(12)).Children(func() {
			sessioncanvas.CompanionPlanCard(planOpen, items, sessioncanvas.CompanionPlanCardOptions{}).Key("plan")
			ui.Show(hidden.Get, func() {
				sessioncanvas.EnvRestoreButton(sessioncanvas.EnvRestoreOptions{
					Label:     prop.Str("Show environment bar"),
					OnRestore: func() { hidden.Set(false) },
				}).Key("restore")
			}, func() {
				sessioncanvas.EnvFooter(sessioncanvas.EnvFooterOptions{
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
		})
	}, 640, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	if !tt.HasText("1 / 2") || !tt.HasText("Audit controls") || !tt.HasText("node-a") {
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
}

func TestEnvFooterLongNodeKeepsHideButtonInBounds(t *testing.T) {
	hidden := false
	var bar ui.Element
	tt := panelTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			bar = sessioncanvas.EnvFooter(sessioncanvas.EnvFooterOptions{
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

func TestSessionActionsCancelOnFocusLoss(t *testing.T) {
	for _, label := range []string{"Hide", "Restore", "Worker", "Open panel"} {
		t.Run(label, func(t *testing.T) {
			clicks := 0
			run := func() { clicks++ }
			tt := panelTester(t, func() {
				ui.Column().Children(func() {
					sessioncanvas.EnvFooter(sessioncanvas.EnvFooterOptions{Node: prop.Str("local"), HideLabel: prop.Str("Hide"), OnHide: run})
					sessioncanvas.EnvRestoreButton(sessioncanvas.EnvRestoreOptions{Label: prop.Str("Restore"), OnRestore: run})
					sessioncanvas.CompanionCollabCard(ui.NewSignal(true), []sessioncanvas.WorkerItem{{ID: "w", Title: "Worker", OnClick: run}}, sessioncanvas.CompanionCollabCardOptions{OnOpenPanel: run, Labels: sessioncanvas.CompanionCollabCardLabels{OpenPanel: prop.Str("Open panel")}})
					ui.Button("Next")
				})
			}, 480, 500, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Frame()
			b, ok := tt.AccessByRole(ui.RoleButton, label)
			if !ok {
				t.Fatalf("missing %s button", label)
			}
			tt.Press(b.Bounds.Center(), 0)
			tt.Key(0, ui.KeyTab)
			if tt.Focused(label) {
				t.Fatal("Tab did not move focus")
			}
			tt.Release(b.Bounds.Center())
			if clicks != 0 {
				t.Fatal("action fired after focus moved")
			}
		})
	}
}
