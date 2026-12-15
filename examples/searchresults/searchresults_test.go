package searchresultsexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	searchresultsexamples "github.com/mira-lake/mila-ui/examples/searchresults"
	"github.com/mira-lake/mila-ui/ui/searchresults"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSearchResults01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	opened := ""
	model := searchresultsexamples.NewWorkspace(func(hit searchresults.Result) {
		opened = hit.ID()
	})
	defer model.Results.Close()

	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			searchresultsexamples.SearchResults01(model, 840)
		})
	}, 860, 520)
	defer tt.Close()
	tt.SetLocale("en")

	if err := tt.Click("Search files"); err != nil {
		t.Fatalf("focus query: %v", err)
	}
	tt.Type("AnimateTo")
	tt.Key(0, ui.KeyEnter)
	if len(model.Results.Results()) != 1 {
		t.Fatalf("results len = %d, want 1", len(model.Results.Results()))
	}
	if model.Reader.SelectedText() != "AnimateTo" {
		t.Fatalf("preview selected = %q, want AnimateTo", model.Reader.SelectedText())
	}
	if err := tt.Click("Open source ↗"); err != nil {
		t.Fatalf("open source: %v", err)
	}
	if opened != "motion:0" {
		t.Fatalf("opened = %q, want motion:0", opened)
	}
}
