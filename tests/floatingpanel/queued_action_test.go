package floatingpanel_test

import (
	"errors"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
)

func TestQueuedTextPanelSave(t *testing.T) {
	for _, event := range []string{"available", "edit", "correct invalid text", "busy", "hidden", "disabled", "anchor offscreen"} {
		t.Run(event, func(t *testing.T) {
			var state floatingpanel.State
			var anchor ui.Handle
			source := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Invalid"}
			state.OpenDraft(&anchor, source)
			var tt *ui.Tester
			var onRelease, painted, delivered bool
			var changes []floatingpanel.Change
			closes := 0
			tt = ui.NewTester(func(c *ui.Context) {
				origin := ui.Button(c, "Anchor").Bind(&anchor)
				if delivered && event == "anchor offscreen" {
					origin.Translate(700, 0)
				}
				route := ui.Column(c).Size(400, 160)
				route.Children(func() {
					floatingpanel.TextPanel(c, &state, source, floatingpanel.TextPanelOptions{
						PanelOptions: floatingpanel.PanelOptions{
							Title: "Edit", ReduceMotion: true, OnClose: func() { closes++ },
						},
						Label: "Name", Busy: delivered && event == "busy", ConfirmUnchanged: true,
						OnConfirm: func(ch floatingpanel.Change) error {
							if !delivered {
								t.Fatal("Save ran before the event following release")
							}
							changes = append(changes, ch)
							if event == "correct invalid text" && ch.Value == source.Value {
								return errors.New("Invalid text")
							}
							return nil
						},
					})
				})
				route.Hidden(delivered && event == "hidden").Disabled(delivered && event == "disabled")
				ui.Box(c).Size(1, 1).Draw(func(*ui.Painter, ui.Rect) { painted = true })
				if onRelease {
					onRelease = false
					// Tester runs the completion after the release frame has painted,
					// before the next build delivers the queued Save.
					c.WriteClipboardThen("", func(error) {
						if !painted {
							t.Fatal("release did not paint before the next event")
						}
						delivered = true
						if event == "edit" || event == "correct invalid text" {
							tt.Type("Corrected")
						}
					})
				}
			}, 640, 400)
			tt.SetLocale("en")
			release := pressAction(t, tt, "Save")
			state.SelectDraft()
			tt.Frame()
			if !tt.Focused("Name") {
				t.Fatal("editor lost focus before the release")
			}
			onRelease, painted = true, false
			release()
			if !delivered {
				t.Fatal("missing event after release")
			}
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
					t.Fatalf("unavailable: open=%v closes=%d changes=%+v draft=%q", state.IsOpen(), closes, changes, state.Draft())
				}
			default:
				want := source.Value
				if event != "available" {
					want = "Corrected"
				}
				change := floatingpanel.Change{ID: source.ID, Revision: source.Revision, Value: want}
				if len(changes) != 1 || changes[0] != change || state.Draft() != want || state.IsOpen() || closes != 1 {
					t.Fatalf("Save: changes=%+v draft=%q open=%v closes=%d, want %q", changes, state.Draft(), state.IsOpen(), closes, want)
				}
			}
		})
	}
}
