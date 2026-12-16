package floatingpanelexamples_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	floatingpanelexamples "github.com/mira-lake/mila-ui/examples/floatingpanel"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type syncWindow struct {
	ch chan func()
}

func (w syncWindow) Update(fn func()) {
	w.ch <- fn
}

func TestFloatingPanelExamplesSmoke(t *testing.T) {
	t.Run("FloatingPanel-01", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		win := syncWindow{ch: make(chan func(), 1)}
		src := ui.NewSignal(floatingpanel.Source{ID: "session-1", Revision: 1, Value: "Release notes"})
		model := &floatingpanelexamples.Model{
			Source: src,
			AIBusy: ui.NewSignal(false),
			SuggestTitle: func(deliver func(string)) {
				deliver("atlas-release-notes")
			},
			ConfirmRename: func(ch floatingpanel.Change) error {
				if strings.TrimSpace(ch.Value) == "" {
					return errors.New("title required")
				}
				cur := src.Peek()
				cur.Revision++
				cur.Value = ch.Value
				src.Set(cur)
				return nil
			},
		}
		defer model.Close()
		row := &floatingpanelexamples.Row{}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				floatingpanelexamples.FloatingPanel01(model, row, win)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Rename"); err != nil {
			t.Fatalf("click Rename: %v", err)
		}
		if !model.Rename.IsOpen() {
			t.Fatal("FloatingPanel-01 did not open")
		}
		if err := tt.Click("+ atlas-"); err != nil {
			t.Fatalf("click prefix helper: %v", err)
		}
		if got := model.Rename.Draft(); got != "atlas-Release notes" {
			t.Fatalf("draft = %q, want atlas-Release notes", got)
		}
		if err := tt.Click("AI rename"); err != nil {
			t.Fatalf("click AI rename: %v", err)
		}
		(<-win.ch)()
		tt.Frame()
		if got := model.Rename.Draft(); got != "atlas-release-notes" {
			t.Fatalf("AI draft = %q, want atlas-release-notes", got)
		}
		tt.Key(0, ui.KeyEnter)
		if model.Rename.IsOpen() || src.Peek().Value != "atlas-release-notes" {
			t.Fatalf("confirm failed: open=%v value=%q", model.Rename.IsOpen(), src.Peek().Value)
		}
	})

	t.Run("FloatingPanel-02", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var saved string
		model := &floatingpanelexamples.Model{
			Source: ui.NewSignal(floatingpanel.Source{ID: "note-1", Revision: 1, Value: ""}),
			AppendNote: func(ch floatingpanel.Change) error {
				if strings.TrimSpace(ch.Value) == "" {
					return errors.New("note required")
				}
				saved = ch.Value
				return nil
			},
		}
		defer model.Close()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				floatingpanelexamples.FloatingPanel02(model)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Add note"); err != nil {
			t.Fatalf("click Add note: %v", err)
		}
		if err := tt.Click("Add checklist item"); err != nil {
			t.Fatalf("click Add checklist item: %v", err)
		}
		tt.Type("Verify examples")
		tt.Key(ui.Cmd, ui.KeyEnter)
		if model.Note.IsOpen() || saved != "- [ ] Verify examples" {
			t.Fatalf("note submit failed: open=%v saved=%q", model.Note.IsOpen(), saved)
		}
	})

	t.Run("FloatingPanel-03", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		applied := false
		model := &floatingpanelexamples.Model{
			DraftName:    ui.NewSignal(""),
			DraftPrefix:  ui.NewSignal(""),
			DraftSummary: ui.NewSignal(""),
		}
		model.ResetDraft = func() {
			model.DraftName.Set("Atlas")
			model.DraftPrefix.Set("atlas-")
			model.DraftSummary.Set("Design system workbench")
		}
		model.Apply = func() {
			applied = true
			model.Form.Dismiss()
		}
		defer model.Close()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				floatingpanelexamples.FloatingPanel03(model)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Edit project"); err != nil {
			t.Fatalf("click Edit project: %v", err)
		}
		if !model.Form.IsOpen() || model.DraftName.Peek() != "Atlas" {
			t.Fatalf("FloatingPanel-03 did not open with reset draft: open=%v name=%q", model.Form.IsOpen(), model.DraftName.Peek())
		}
		if err := tt.Click("Apply"); err != nil {
			t.Fatalf("click Apply: %v", err)
		}
		if !applied || model.Form.IsOpen() {
			t.Fatalf("Apply failed: applied=%v open=%v", applied, model.Form.IsOpen())
		}
	})
}
