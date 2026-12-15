package linkexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	linkexamples "github.com/mira-lake/mila-ui/examples/link"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestLinkExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	for _, tc := range []struct {
		name  string
		label string
		view  func()
	}{
		{"Link-01", "View project repository", linkexamples.Link01},
		{"Link-02", "project guide", linkexamples.Link02},
		{"Link-03", "View project repository", linkexamples.Link03},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(420), style.Padding(theme.SpaceGroup)).Children(tc.view)
			}, 480, 160)
			defer tt.Close()

			if err := tt.Click(tc.label); err != nil {
				t.Fatalf("click %q: %v", tc.label, err)
			}
			if got := tt.OpenedURLs(); len(got) != 1 || got[0] != "https://github.com/mira-lake/mila-ui" {
				t.Fatalf("opened URLs = %v", got)
			}
		})
	}
}
