package enveditorexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	enveditorexamples "github.com/mira-lake/mila-ui/examples/enveditor"
	"github.com/mira-lake/mila-ui/ui/enveditor"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestEnvEditor01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	model := &enveditorexamples.Model{
		Values: ui.NewSignalFunc([]enveditor.Variable{
			{ID: "app", Key: "APP_URL", Value: "https://app.example.com"},
			{ID: "region", Key: "REGION", Value: "eu-west"},
			{ID: "level", Key: "LOG_LEVEL", Value: "info"},
		}, nil),
	}
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
			enveditorexamples.EnvEditor01(model)
		})
	}, 760, 480)
	defer tt.Close()
	tt.SetLocale("en")

	if !tt.HasText("Environment variables") {
		t.Fatal("missing editor heading")
	}
	if err := tt.Click("Add variable"); err != nil {
		t.Fatalf("click Add variable: %v", err)
	}
	tt.Type("NEW_KEY")
	vars := model.Values.Peek()
	if len(vars) != 4 || vars[3].Key != "NEW_KEY" {
		t.Fatalf("variables = %+v, want 4 entries ending with NEW_KEY", vars)
	}
}
