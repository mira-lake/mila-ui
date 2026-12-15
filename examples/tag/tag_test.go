package tagexamples_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	tagexamples "github.com/mira-lake/mila-ui/examples/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func newModel() *tagexamples.Model {
	return &tagexamples.Model{
		Intercepted: ui.NewSignal(0),
		Shown:       ui.NewSignal(true),
		Checked:     ui.NewSignal(true),
		Tags: ui.NewSignalFunc([]tagexamples.EditableTag{
			{ID: "seed-1", Label: "MyGo"},
			{ID: "seed-2", Label: "Design Tokens"},
		}, nil),
		Selected: ui.NewSignalFunc([]string{"code-search", "terminal", "git-ops"}, nil),
	}
}

func TestTagExamplesSmokeAndInteractions(t *testing.T) {
	t.Run("StaticTags", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceGroup), style.Padding(theme.SpaceGroup)).Children(func() {
				tagexamples.Tag01()
				tagexamples.Tag03()
				tagexamples.Tag04()
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		for _, want := range []string{"Tag 1", "Link", "success", "processing", "error", "release/v0.8", "#7c3aed"} {
			if !tt.HasText(want) {
				t.Fatalf("missing static tag %q", want)
			}
		}
	})

	t.Run("Tag-02", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := newModel()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Row().Style(style.Gap(theme.SpaceTight), style.Padding(theme.SpaceGroup)).Children(func() {
				tagexamples.Tag02(model)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if err := tt.Click("Remove Prevent Default"); err != nil {
			t.Fatalf("click prevent default close: %v", err)
		}
		if model.Intercepted.Peek() != 1 || !tt.HasText("Prevent Default") {
			t.Fatalf("intercepted = %d, want 1", model.Intercepted.Peek())
		}
		if err := tt.Click("Remove Tag 2"); err != nil {
			t.Fatalf("click Tag 2 close: %v", err)
		}
		if model.Shown.Peek() {
			t.Fatal("Tag 2 did not close")
		}
	})

	t.Run("Tag-05", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := newModel()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Row().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				tagexamples.Tag05(model)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if err := tt.Click("MyGo"); err != nil {
			t.Fatalf("toggle checkable tag: %v", err)
		}
		if model.Checked.Peek() {
			t.Fatal("CheckableTag did not toggle off")
		}
	})

	t.Run("Tag-06", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := newModel()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Row().Style(style.Gap(theme.SpaceTight), style.Padding(theme.SpaceGroup)).Children(func() {
				tagexamples.Tag06(model)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if err := tt.Click("Remove MyGo"); err != nil {
			t.Fatalf("remove MyGo tag: %v", err)
		}
		if got := model.Tags.Peek(); len(got) != 1 || got[0].ID != "seed-2" {
			t.Fatalf("remaining tags = %+v, want [seed-2]", got)
		}
	})

	t.Run("Tag-07", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := newModel()
		var last []string
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				tagexamples.Tag07(model, func(next []string) { last = slices.Clone(next) })
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if err := tt.Click("Remove Terminal"); err != nil {
			t.Fatalf("remove Terminal capability: %v", err)
		}
		if !slices.Equal(last, []string{"code-search", "git-ops"}) {
			t.Fatalf("applied capabilities = %v, want [code-search git-ops]", last)
		}
	})
}
