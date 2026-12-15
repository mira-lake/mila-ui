package annotationexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	annotationexamples "github.com/mira-lake/mila-ui/examples/annotation"
	"github.com/mira-lake/mila-ui/ui/annotation"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestAnnotationExamplesSmoke(t *testing.T) {
	t.Run("TextAnnotation-01..05", func(t *testing.T) {
		for _, tc := range []struct {
			name    string
			setup   func(*testing.T) *annotationexamples.Model
			mount   func(*annotationexamples.Model, func(annotation.Feedback))
			expectN int
		}{
			{
				name: "TextAnnotation-01",
				setup: func(t *testing.T) *annotationexamples.Model {
					m, err := annotationexamples.NewModel()
					if err != nil {
						t.Fatal(err)
					}
					return m
				},
				mount: annotationexamples.TextAnnotation01,
			},
			{
				name: "TextAnnotation-02",
				setup: func(t *testing.T) *annotationexamples.Model {
					m, err := annotationexamples.NewModel()
					if err != nil {
						t.Fatal(err)
					}
					_ = m.Notes.Select(m.Document, annotation.Range{
						Start: annotation.Position{Paragraph: "opening", Offset: 0},
						End:   annotation.Position{Paragraph: "opening", Offset: 9},
					})
					return m
				},
				mount: annotationexamples.TextAnnotation02,
			},
			{
				name: "TextAnnotation-03",
				setup: func(t *testing.T) *annotationexamples.Model {
					m, err := annotationexamples.NewModel()
					if err != nil {
						t.Fatal(err)
					}
					_, _ = m.Notes.Add(annotation.Range{
						Start: annotation.Position{Paragraph: "opening", Offset: 0},
						End:   annotation.Position{Paragraph: "opening", Offset: 14},
					}, "Clarify rollout timing.")
					return m
				},
				mount:   annotationexamples.TextAnnotation03,
				expectN: 1,
			},
			{
				name: "TextAnnotation-04",
				setup: func(t *testing.T) *annotationexamples.Model {
					m, err := annotationexamples.NewRichModel()
					if err != nil {
						t.Fatal(err)
					}
					return m
				},
				mount:   annotationexamples.TextAnnotation04,
				expectN: 1,
			},
			{
				name: "TextAnnotation-05",
				setup: func(t *testing.T) *annotationexamples.Model {
					m, err := annotationexamples.NewModel()
					if err != nil {
						t.Fatal(err)
					}
					_, _ = m.Notes.Add(annotation.Range{
						Start: annotation.Position{Paragraph: "opening", Offset: 0},
						End:   annotation.Position{Paragraph: "opening", Offset: 30},
					}, "First range note.")
					_, _ = m.Notes.Add(annotation.Range{
						Start: annotation.Position{Paragraph: "opening", Offset: 15},
						End:   annotation.Position{Paragraph: "opening", Offset: 40},
					}, "Overlapping range note.")
					return m
				},
				mount:   annotationexamples.TextAnnotation05,
				expectN: 2,
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				ui.TakeTurn(t)
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
				model := tc.setup(t)
				submitted := 0
				tt := ui.NewTester(func() {
					theme.AdoptAppearance(app)
					ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
						tc.mount(model, func(fb annotation.Feedback) {
							submitted = len(fb.Notes)
						})
					})
				}, 960, 640)
				defer tt.Close()
				tt.SetLocale("en")
				tt.Frame()

				if tc.expectN > 0 {
					if err := tt.Click("Submit feedback"); err != nil {
						t.Fatalf("%s: click Submit feedback: %v", tc.name, err)
					}
					if submitted != tc.expectN {
						t.Fatalf("%s: submitted %d notes, want %d", tc.name, submitted, tc.expectN)
					}
				}
			})
		}
	})

	t.Run("TextAnnotation-06", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model, err := annotationexamples.NewModel()
		if err != nil {
			t.Fatal(err)
		}
		_, _ = model.Notes.Add(annotation.Range{
			Start: annotation.Position{Paragraph: "opening", Offset: 0},
			End:   annotation.Position{Paragraph: "opening", Offset: 9},
		}, "Review v1 note.")
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				annotationexamples.TextAnnotation06(model, func(annotation.Feedback) {})
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if err := tt.Click("Load next revision"); err != nil {
			t.Fatalf("click Load next revision: %v", err)
		}
		if action, ok := tt.AccessNamed("Submit feedback"); !ok || !action.Disabled {
			t.Fatalf("stale Submit feedback should be disabled after revision change: ok=%v acc=%+v", ok, action)
		}
	})
}
