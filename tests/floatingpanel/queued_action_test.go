package floatingpanel_test

import (
	"errors"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestHeldTextPanelSaveWithConcurrentStateChange(t *testing.T) {
	for _, event := range []string{"available", "edit", "correct invalid text", "busy", "hidden", "disabled", "anchor offscreen"} {
		t.Run(event, func(t *testing.T) {
			var state floatingpanel.State
			var anchor floatingpanel.Anchor
			source := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Invalid"}
			state.OpenDraft(&anchor, source)
			delivered := ui.NewSignal(false)
			var changes []floatingpanel.Change
			closes := 0

			tt := testkit.New(t, func() {
				origin := anchor.Bind(ui.Button("Anchor").Style(s.Dynamic(func() s.Attr {
					if delivered.Get() && event == "anchor offscreen" {
						return s.Pose(s.Transform{X: 700})
					}
					return s.Attr{}
				})))
				_ = origin
				route := ui.Column().
					Style(s.Width(400), s.Height(160)).
					Hidden(func() bool { return delivered.Get() && event == "hidden" }).
					Disabled(func() bool { return delivered.Get() && event == "disabled" })
				route.Children(func() {
					floatingpanel.TextPanel(&state, constSource(source), floatingpanel.TextPanelOptions{
						PanelOptions: floatingpanel.PanelOptions{
							Title:   prop.Str("Edit"),
							OnClose: func() { closes++ },
						},
						Label:            prop.Str("Name"),
						Busy:             func() bool { return delivered.Get() && event == "busy" },
						ConfirmUnchanged: true,
						OnConfirm: func(ch floatingpanel.Change) error {
							changes = append(changes, ch)
							if event == "correct invalid text" && ch.Value == source.Value {
								return errors.New("Invalid text")
							}
							return nil
						},
					})
				})
			}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
			tt.SetLocale("en")

			release := pressAction(t, tt, "Save")
			state.SelectDraft()
			tt.Frame()
			if !tt.Focused("Name") {
				t.Fatal("editor lost focus before the release")
			}
			delivered.Set(true)
			if event == "edit" || event == "correct invalid text" {
				tt.Type("Corrected")
			} else if event == "hidden" || event == "anchor offscreen" {
				tt.Frame()
				tt.Frame()
			}
			release()
			tt.Frame()

			switch event {
			case "busy":
				if !state.IsOpen() || closes != 0 || len(changes) != 0 {
					t.Fatalf("busy: open=%v closes=%d changes=%+v", state.IsOpen(), closes, changes)
				}
				if err := tt.Click("Cancel"); err != nil {
					t.Fatal(err)
				}
				if state.IsOpen() || closes != 1 || !tt.Focused("Anchor") {
					t.Fatal("Cancel while busy did not close once and return focus")
				}
			case "hidden", "disabled", "anchor offscreen":
				if state.IsOpen() || closes != 1 || len(changes) != 0 || state.Draft() != source.Value {
					t.Fatalf("unavailable (%s): open=%v closes=%d changes=%+v draft=%q", event, state.IsOpen(), closes, changes, state.Draft())
				}
			default:
				want := source.Value
				if event != "available" {
					want = "Corrected"
				}
				change := floatingpanel.Change{ID: source.ID, Revision: source.Revision, Value: want}
				if len(changes) != 1 || changes[0] != change || state.Draft() != want || state.IsOpen() || closes != 1 {
					t.Fatalf("Save (%s): changes=%+v draft=%q open=%v closes=%d, want %q", event, changes, state.Draft(), state.IsOpen(), closes, want)
				}
			}
		})
	}
}
