package togglegroupexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	togglegroupexamples "github.com/mira-lake/mila-ui/examples/togglegroup"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func newFormat(bold, italic, underline bool) togglegroupexamples.FormatState {
	return togglegroupexamples.FormatState{
		Bold:          ui.NewSignal(bold),
		Italic:        ui.NewSignal(italic),
		Underline:     ui.NewSignal(underline),
		Strikethrough: ui.NewSignal(false),
	}
}

func newSearch() togglegroupexamples.SearchState {
	return togglegroupexamples.SearchState{
		MatchCase: ui.NewSignal(true),
		WholeWord: ui.NewSignal(true),
		Regex:     ui.NewSignal(false),
	}
}

func newToggleGroupModel() *togglegroupexamples.Model {
	return &togglegroupexamples.Model{
		FormatState: newFormat(true, true, false),
		SearchState: newSearch(),
		Formats: [3]togglegroupexamples.FormatState{
			newFormat(false, false, false),
			newFormat(true, true, false),
			newFormat(false, true, true),
		},
		ToolbarFormat: newFormat(true, false, false),
		ToolbarSearch: newSearch(),
	}
}

func TestToggleGroupExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	t.Run("ToggleGroup01", func(t *testing.T) {
		m := newToggleGroupModel()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				togglegroupexamples.ToggleGroup01(m)
			})
		}, 480, 160)
		defer tt.Close()

		if err := tt.Click("Underline"); err != nil {
			t.Fatalf("click Underline: %v", err)
		}
		if !m.Underline.Peek() || !m.Bold.Peek() || !m.Italic.Peek() {
			t.Fatal("ToggleGroup01 did not preserve independent toggles")
		}
	})

	t.Run("ToggleGroup02", func(t *testing.T) {
		m := newToggleGroupModel()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				togglegroupexamples.ToggleGroup02(m)
			})
		}, 480, 160)
		defer tt.Close()

		if err := tt.Click("Regex"); err != nil {
			t.Fatalf("click Regex: %v", err)
		}
		if !m.Regex.Peek() {
			t.Fatal("ToggleGroup02 Regex did not toggle on")
		}
	})

	t.Run("ToggleGroup03", func(t *testing.T) {
		m := newToggleGroupModel()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(560), style.Gap(theme.SpaceControl), style.Padding(theme.SpaceGroup)).Children(func() {
				togglegroupexamples.ToggleGroup03(m)
			})
		}, 620, 360)
		defer tt.Close()

		if err := tt.Click("Bold"); err != nil {
			t.Fatalf("click Bold: %v", err)
		}
		if err := tt.Click("Regex"); err != nil {
			t.Fatalf("click Regex: %v", err)
		}
		if !m.Formats[0].Bold.Peek() || !m.ToolbarSearch.Regex.Peek() || m.Regex.Peek() {
			t.Fatal("ToggleGroup03 did not keep group states independent")
		}
	})
}
