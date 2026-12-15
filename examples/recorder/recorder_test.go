package recorderexamples_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	recorderexamples "github.com/mira-lake/mila-ui/examples/recorder"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRecorderExamplesSmoke(t *testing.T) {
	for _, tc := range []struct {
		name    string
		inPlace bool
		mount   func(*recorderexamples.Model, func(), func(), func(), func())
	}{
		{"Recorder-01", false, func(m *recorderexamples.Model, start, finish, cancel, _ func()) {
			recorderexamples.Recorder01(m, start, finish, cancel)
		}},
		{"Recorder-02", false, func(m *recorderexamples.Model, start, finish, cancel, _ func()) {
			recorderexamples.Recorder02(m, start, finish, cancel)
		}},
		{"Recorder-03", true, recorderexamples.Recorder03},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ui.TakeTurn(t)
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			model := recorderexamples.NewModel()
			start := func() { model.Phase.Set(recorder.Recording) }
			finish := func() { model.Phase.Set(recorder.Processing) }
			cancel := func() { model.Phase.Set(recorder.Idle) }
			sent := 0

			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(560), style.Padding(theme.SpaceGroup)).Children(func() {
					tc.mount(model, start, finish, cancel, func() { sent++ })
				})
			}, 960, 640)
			defer tt.Close()
			tt.SetLocale("en")

			if err := tt.Click("Start recording"); err != nil {
				t.Fatalf("%s click Start recording: %v", tc.name, err)
			}
			tt.Advance(time.Second)
			if model.Phase.Peek() != recorder.Recording {
				t.Fatalf("%s phase = %v, want Recording", tc.name, model.Phase.Peek())
			}
			if err := tt.Click("Finish recording"); err != nil {
				t.Fatalf("%s click Finish recording: %v", tc.name, err)
			}
			tt.Advance(time.Second)
			if model.Phase.Peek() != recorder.Processing {
				t.Fatalf("%s phase = %v, want Processing", tc.name, model.Phase.Peek())
			}
			if tc.inPlace {
				tt.Key(0, ui.KeyEscape)
			} else if err := tt.Click("Cancel recording"); err != nil {
				t.Fatalf("%s click Cancel recording: %v", tc.name, err)
			}
			tt.Advance(time.Second)
			if model.Phase.Peek() != recorder.Idle {
				t.Fatalf("%s cancel phase = %v, want Idle", tc.name, model.Phase.Peek())
			}
		})
	}
}
