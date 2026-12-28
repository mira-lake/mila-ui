package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestComposerAndModelSelectorReasoningSliderDrag(t *testing.T) {
	for _, form := range []struct {
		name           string
		code           string
		height         int
		originalSize   bool
		trigger        string
		switchProvider string
		switchModel    string
		label          string
		inset          float32
		wantMax        float64
		dragStops      []struct {
			idx  float64
			want string
		}
		effort func(*State) string
	}{
		{
			name: "Composer-04", code: "Composer-04", height: 1900, trigger: "GPT-6.2 Sol · Codex · xhigh · Auto Review",
			label: "Reasoning effort", inset: 16, wantMax: 5,
			dragStops: []struct {
				idx  float64
				want string
			}{{2, "high"}, {1, "medium"}, {0, "low"}},
			effort: func(s *State) string { return s.Composers.ToolbarForm.Effort },
		},
		{
			name: "Composer-07", code: "Composer-07", height: 900, originalSize: true, trigger: "GPT-6.2 Sol · Codex · xhigh · Auto Review",
			label: "Reasoning effort", inset: 16, wantMax: 5,
			dragStops: []struct {
				idx  float64
				want string
			}{{2, "high"}, {1, "medium"}, {0, "low"}},
			effort: func(s *State) string { return s.Composers.ConversationForm.toolbar.Effort },
		},
		{
			name: "ModelSelector-01-Codex", code: "ModelSelector-01", height: 1200,
			label: "Reasoning effort", inset: 16, wantMax: 5,
			dragStops: []struct {
				idx  float64
				want string
			}{{2, "high"}, {1, "medium"}, {0, "low"}},
			effort: func(s *State) string { return s.ModelSelectors.SessionForm.Effort },
		},
		{
			name: "ModelSelector-01-Basic", code: "ModelSelector-01", height: 1200,
			switchProvider: "Claude", switchModel: "Claude Opus 5.5",
			label: "Reasoning effort", inset: 10, wantMax: 5,
			dragStops: []struct {
				idx  float64
				want string
			}{{2, "high"}, {1, "medium"}, {0, "low"}},
			effort: func(s *State) string { return s.ModelSelectors.SessionForm.Effort },
		},
		{
			name: "ModelSelector-02", code: "ModelSelector-02", height: 1200,
			label: "Basic Reasoning Bar", inset: 10, wantMax: 3,
			dragStops: []struct {
				idx  float64
				want string
			}{{1, "medium"}, {0, "low"}},
			effort: func(s *State) string { return s.ModelSelectors.BasicForm.Effort.Peek() },
		},
		{
			name: "ModelSelector-03", code: "ModelSelector-03", height: 1200,
			label: "Codex Ultra Reasoning Bar", inset: 16, wantMax: 5,
			dragStops: []struct {
				idx  float64
				want string
			}{{2, "high"}, {1, "medium"}, {0, "low"}},
			effort: func(s *State) string { return s.ModelSelectors.CodexForm.Effort.Peek() },
		},
	} {
		t.Run(form.name, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + form.code)
			tt := newGalleryTester(t, s.View, 1280, float32(form.height))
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
			if form.switchProvider != "" {
				if err := tt.Click(form.switchProvider); err != nil {
					t.Fatalf("switch provider %q: %v", form.switchProvider, err)
				}
				tt.Frame()
			}
			if form.switchModel != "" {
				if err := tt.Click(form.switchModel); err != nil {
					t.Fatalf("switch model %q: %v", form.switchModel, err)
				}
				tt.Frame()
			}

			track, ok := tt.AccessByRole(ui.RoleSlider, form.label)
			if !ok || track.Offscreen || track.Max != form.wantMax {
				t.Fatalf("expected visible slider max=%.0f: %+v", form.wantMax, track)
			}
			r := track.Bounds
			stopX := func(i float64) float32 { return r.X + form.inset + (r.W-2*form.inset)*float32(i/track.Max) }
			tt.Press(ui.Point{X: stopX(track.Now), Y: r.Y + r.H/2}, 0)
			tt.Frame()
			for _, step := range form.dragStops {
				tt.MoveTo(ui.Point{X: stopX(step.idx), Y: r.Y - 8})
				tt.Frame()
				if got := form.effort(s); got != step.want {
					t.Fatalf("dragging across stops: effort = %q, want %q", got, step.want)
				}
			}
			tt.Release(ui.Point{X: stopX(0), Y: r.Y - 8})
			tt.MoveTo(ui.Point{X: stopX(track.Max), Y: r.Y + r.H/2})
			if got := form.effort(s); got != "low" {
				t.Fatalf("after releasing: effort = %q, want low", got)
			}
		})
	}
}
