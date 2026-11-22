package shortcut_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

func TestRecorderCancelButtonKeepsTriggerFocus(t *testing.T) {
	bound := shortcut.NewChord(ui.Ctrl, ui.KeyK)
	var state shortcut.RecorderState
	tt := ui.NewTester(func(c *ui.Context) {
		shortcut.Recorder(c, &bound, &state, shortcut.RecorderOptions{
			Label: "Palette", Platform: shortcut.PlatformStandard, ReduceMotion: true,
		})
	}, 480, 160)
	tt.SetLocale("en")
	state.Start()
	tt.Frame()
	if err := tt.Click("Cancel recording"); err != nil {
		t.Fatal(err)
	}
	if state.Recording() || !tt.Focused("Palette: Control + K") {
		t.Fatalf("cancel button left recording=%v, trigger focused=%v", state.Recording(), tt.Focused("Palette: Control + K"))
	}
}

func TestRecorderConflictEscapeFromClearButton(t *testing.T) {
	initial := shortcut.NewChord(ui.Ctrl, ui.KeyK)
	bound := initial
	conflicting := shortcut.NewChord(ui.Ctrl, ui.KeyP)
	var state shortcut.RecorderState
	escapeHits := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.OnWindowShortcut(0, ui.KeyEscape, func() { escapeHits++ })
		shortcut.Recorder(c, &bound, &state, shortcut.RecorderOptions{
			Label: "Palette", Platform: shortcut.PlatformStandard, Clearable: true,
			Bindings: []shortcut.Binding{{ID: "preview", Label: "Preview", Chord: conflicting}},
		})
	}, 480, 240)
	tt.SetLocale("en")
	state.Start()
	tt.Frame()
	tt.Key(conflicting.Modifiers, conflicting.Key)
	if !state.HasConflict() {
		t.Fatal("missing conflict")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Clear shortcut") {
		t.Fatal("Tab did not move focus to the clear button")
	}
	tt.Key(0, ui.KeyEscape)
	if state.HasConflict() || escapeHits != 0 || !bound.Equal(initial) || !tt.Focused("Palette: Control + K") {
		t.Fatalf("Escape from clear button left conflict=%v, host hits=%d, bound=%v, trigger focused=%v",
			state.HasConflict(), escapeHits, bound, tt.Focused("Palette: Control + K"))
	}
}

func TestRecorderCaptureDoesNotResumeAfterVisibilityChanges(t *testing.T) {
	for _, mode := range []string{"ancestor hidden", "window hidden", "unmounted", "disabled", "close"} {
		t.Run(mode, func(t *testing.T) {
			bound := shortcut.NewChord(ui.Ctrl, ui.KeyK)
			var state shortcut.RecorderState
			blocked := false
			changes := 0
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Gap(8).Children(func() {
					ui.Column(c).Hidden(blocked && mode == "ancestor hidden").Children(func() {
						if !blocked || mode != "unmounted" {
							c.Key("recorder")
							shortcut.Recorder(c, &bound, &state, shortcut.RecorderOptions{
								Label: "Palette", Platform: shortcut.PlatformStandard,
								Disabled: blocked && mode == "disabled",
								OnChange: func(shortcut.ChangeDetail) { changes++ },
							})
						}
					})
					button.Button(c, "Other", button.Options{})
				})
			}, 480, 240)
			tt.SetLocale("en")
			state.Start()
			tt.Frame()
			if !state.Recording() {
				t.Fatal("recorder did not arm")
			}
			blocked = true
			if mode == "close" {
				state.Close()
				state.Close()
			}
			if mode == "window hidden" {
				tt.SetWindowHidden(true)
			} else {
				tt.Frame()
				tt.Frame()
			}
			if state.Recording() {
				t.Fatal("capture survived the visibility change")
			}
			blocked = false
			if mode == "window hidden" {
				tt.SetWindowHidden(false)
			}
			if err := tt.Click("Other"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tt.Key(ui.Ctrl, ui.KeyP)
			if state.Recording() || changes != 0 || !tt.Focused("Other") || !bound.Equal(shortcut.NewChord(ui.Ctrl, ui.KeyK)) {
				t.Fatalf("capture leaked after restore: recording=%v, changes=%d, bound=%v, other focused=%v",
					state.Recording(), changes, bound, tt.Focused("Other"))
			}
		})
	}
}

func TestRecorderPulsePaintsWithoutRebuildingAndStopsOnHide(t *testing.T) {
	bound := shortcut.NewChord(ui.Ctrl, ui.KeyK)
	var state shortcut.RecorderState
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		shortcut.Recorder(c, &bound, &state, shortcut.RecorderOptions{})
	}, 480, 160)
	state.Start()
	tt.Frame()
	before := builds
	pixels := slices.Clone(tt.Image().Pix)
	tt.Advance(250 * time.Millisecond)
	if builds != before || slices.Equal(pixels, tt.Image().Pix) {
		t.Fatal("armed pulse must repaint without rebuilding")
	}

	tt.SetWindowHidden(true)
	tt.Advance(time.Second)
	before = builds
	tt.Advance(time.Second)
	if state.Recording() || builds != before || tt.FramePending() {
		t.Fatal("hidden recorder kept capture or scheduled frames")
	}
}

func TestRecorderAncestorDisableCancelsBeforeChildBuild(t *testing.T) {
	var bound shortcut.Chord
	var state shortcut.RecorderState
	disabled := false
	recordingDuringBuild := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Disabled(disabled).Children(func() {
			shortcut.Recorder(c, &bound, &state, shortcut.RecorderOptions{})
			recordingDuringBuild = state.Recording()
		})
	}, 480, 160)
	state.Start()
	tt.Frame()
	if !state.Recording() {
		t.Fatal("recorder did not arm")
	}
	disabled = true
	tt.Frame()
	if recordingDuringBuild || state.Recording() {
		t.Fatal("disabled ancestor retained capture")
	}
}

func TestDisabledStandaloneConflictBannerDiscardsCandidate(t *testing.T) {
	bound := shortcut.NewChord(ui.Ctrl, ui.KeyK)
	candidate := shortcut.NewChord(ui.Ctrl, ui.KeyP)
	var state shortcut.RecorderState
	disabled := false
	tt := ui.NewTester(func(c *ui.Context) {
		shortcut.Recorder(c, &bound, &state, shortcut.RecorderOptions{
			HideConflictBanner: true,
			Bindings:           []shortcut.Binding{{ID: "preview", Chord: candidate}},
		})
		shortcut.ConflictBanner(c, &bound, &state, shortcut.RecorderOptions{Disabled: disabled})
	}, 480, 240)
	tt.SetLocale("en")
	state.Start()
	tt.Frame()
	tt.Key(candidate.Modifiers, candidate.Key)
	if !state.HasConflict() {
		t.Fatal("missing conflict")
	}
	// The footer can have independent options from its recorder.
	disabled = true
	tt.Frame()
	if state.HasConflict() || tt.HasText("Use anyway") || bound == candidate {
		t.Fatal("disabled conflict footer retained a confirmable candidate")
	}
}

func TestRecorderReservedNoticeFollowsOptions(t *testing.T) {
	for _, scenario := range []struct {
		name   string
		key    ui.Key
		mods   ui.Modifiers
		notice shortcut.RecorderNotice
	}{
		{"suppress", ui.KeyF11, 0, shortcut.NoticeReservedBrowser},
		{"switch platform", ui.KeyF4, ui.Alt, shortcut.NoticeReservedSystem},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			var bound shortcut.Chord
			var state shortcut.RecorderState
			o := shortcut.RecorderOptions{Platform: shortcut.PlatformStandard}
			tt := ui.NewTester(func(c *ui.Context) {
				shortcut.Recorder(c, &bound, &state, o)
			}, 480, 160)
			state.Start()
			tt.Frame()
			tt.Key(scenario.mods, scenario.key)
			if state.Notice() != scenario.notice {
				t.Fatalf("initial warning = %v, want %v", state.Notice(), scenario.notice)
			}
			if scenario.name == "suppress" {
				o.SuppressReservedWarning = true
			} else {
				o.Platform = shortcut.PlatformMac
			}
			tt.Frame()
			if state.Notice() != shortcut.NoticeNone {
				t.Fatalf("warning persisted after updating options: %v", state.Notice())
			}
		})
	}
}
