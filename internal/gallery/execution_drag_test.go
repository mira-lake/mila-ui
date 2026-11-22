package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestComposerAndModelSelectorReasoningSliderDrag(t *testing.T) {
	for _, form := range []struct {
		code         string
		height       int
		originalSize bool
		trigger      string
		label        string
		effort       func(*State) string
	}{
		{
			code: "Composer-05", height: 1900, trigger: "GPT-6.2 Sol · xhigh · Auto Review",
			label: "Reasoning effort", effort: func(s *State) string { return s.Composers.ToolbarForm.Effort },
		},
		{
			code: "Composer-08", height: 900, originalSize: true, trigger: "GPT-6.2 Sol · xhigh · Auto Review",
			label: "Reasoning effort", effort: func(s *State) string { return s.Composers.ConversationForm.toolbar.Effort },
		},
		{
			code: "ModelSelector-01", height: 1200,
			label: "Reasoning effort", effort: func(s *State) string { return s.ModelSelectors.SessionForm.Effort },
		},
		{
			code: "ModelSelector-02", height: 1200,
			label: "Codex Ultra Reasoning Bar", effort: func(s *State) string { return s.ModelSelectors.CodexForm.Effort },
		},
	} {
		t.Run(form.code, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + form.code)
			tt := ui.NewTester(s.View, 1280, form.height)
			tt.SetLocale("en")
			tt.Frame()
			if form.originalSize {
				clickOriginalSize(t, tt, "Original-size preview")
			}
			if form.trigger != "" {
				if err := tt.Click(form.trigger); err != nil {
					t.Fatalf("open execution picker: %v", err)
				}
			}

			track, ok := tt.AccessByRole(ui.RoleSlider, form.label)
			if !ok || track.Offscreen || track.Max != 5 {
				t.Fatalf("expected a visible six-stop reasoning slider: %+v", track)
			}
			r := track.Bounds
			// Match the track's painted 16-DIP inset on either side.
			stopX := func(i float64) float32 { return r.X + 16 + (r.W-32)*float32(i/track.Max) }
			tt.Press(stopX(track.Now), r.Y+r.H/2)
			tt.Frame()
			for i, want := range []string{"high", "medium", "low"} {
				tt.Move(stopX(float64(2-i)), r.Y-8)
				tt.Frame()
				if got := form.effort(s); got != want {
					t.Fatalf("dragging across stops: effort = %q, want %q", got, want)
				}
			}
			tt.Release(stopX(0), r.Y-8)
			tt.Move(stopX(track.Max), r.Y+r.H/2)
			if got := form.effort(s); got != "low" {
				t.Fatalf("after releasing: effort = %q, want low", got)
			}
		})
	}
}
