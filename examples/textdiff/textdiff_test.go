package textdiffexamples_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	textdiffexamples "github.com/mira-lake/mila-ui/examples/textdiff"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTextDiff01Through05Smoke(t *testing.T) {
	cases := []struct {
		name  string
		mount func(*textdiffexamples.Model)
	}{
		{"TextDiff-01", textdiffexamples.TextDiff01},
		{"TextDiff-02", textdiffexamples.TextDiff02},
		{"TextDiff-03", textdiffexamples.TextDiff03},
		{"TextDiff-04", textdiffexamples.TextDiff04},
		{"TextDiff-05", textdiffexamples.TextDiff05},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ui.TakeTurn(t)
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			model := &textdiffexamples.Model{}
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
					tc.mount(model)
				})
			}, 960, 640)
			defer tt.Close()
			if model.Comparison == nil {
				t.Fatalf("%s: comparison was not computed", tc.name)
			}
			if len(tt.Texts()) == 0 {
				t.Fatalf("%s: missing rendered text diff output", tc.name)
			}
		})
	}
}

func TestTextDiff06BoundedLargeComparison(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	model := &textdiffexamples.Model{}
	original := strings.Repeat("The release note summarizes workspace rollout steps.\n", 1100)
	replacement := strings.Repeat("The updated release note summarizes phased rollout steps.\n", 1100)
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
			textdiffexamples.TextDiff06(model, original, replacement)
		})
	}, 960, 640)
	defer tt.Close()
	if model.Comparison == nil {
		t.Fatal("TextDiff-06 comparison was not computed")
	}
	if model.Comparison.Original() != original || model.Comparison.Replacement() != replacement {
		t.Fatal("TextDiff-06 altered original or replacement snapshot bytes")
	}
}
