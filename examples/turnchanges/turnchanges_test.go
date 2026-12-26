package turnchangesexamples_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	turnchangesexamples "github.com/mira-lake/mila-ui/examples/turnchanges"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/turnchanges"
)

func TestTurnChanges01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	model := turnchangesexamples.NewModel(
		"package turnchanges\n\nfunc rowHeight() float32 { return 30 }\n",
		"package turnchanges\n\nfunc rowHeight() float32 { return 34 }\n",
	)
	var openedDiff, openedFile string
	openedAll := 0

	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Width(720), style.Padding(theme.SpaceGroup)).Children(func() {
			turnchangesexamples.TurnChanges01(
				model,
				func(f turnchanges.FileChange) { openedDiff = f.Path },
				func(f turnchanges.FileChange) { openedFile = f.Path },
				func() { openedAll++ },
			)
		})
	}, 960, 640)
	defer tt.Close()
	tt.SetLocale("en")

	if err := tt.Click("4 changed files"); err != nil {
		t.Fatalf("expand card: %v", err)
	}
	tt.Advance(400 * time.Millisecond)
	if !model.Summary.Expanded {
		t.Fatal("summary card did not expand")
	}
	if err := tt.Click("View all diffs"); err != nil {
		t.Fatalf("click View all diffs: %v", err)
	}
	if openedAll != 1 || openedDiff != "" || openedFile != "" {
		t.Fatalf("callbacks: all=%d diff=%q file=%q", openedAll, openedDiff, openedFile)
	}
}
