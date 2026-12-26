package threadpanel_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestPanelFeedbackBarDismiss(t *testing.T) {
	feedback := "Saved internal/app.go"

	tt := panelTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(12)).Children(func() {
			threadpanel.PanelFeedbackBar(feedback, threadpanel.PanelFeedbackBarOptions{
				DismissLabel: prop.Str("Dismiss notice"),
				OnDismiss:    func() { feedback = "" },
			}).Key("feedback")
		})
	}, 640, 240, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	if !tt.HasText("Saved internal/app.go") {
		t.Fatalf("missing rendered content: %v", tt.Texts())
	}
	if err := tt.Click("Dismiss notice"); err != nil {
		t.Fatalf("click dismiss feedback: %v", err)
	}
	if feedback != "" {
		t.Fatalf("expected empty feedback after dismiss, got %q", feedback)
	}
}
