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
	for _, mode := range []string{"ancestor hidden", "window hidden", "window inactive", "unmounted", "disabled", "close"} {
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
			switch mode {
			case "window hidden":
				tt.SetWindowHidden(true)
			case "window inactive":
				tt.SetWindowActive(false)
			default:
				tt.Frame()
				tt.Frame()
			}
			if state.Recording() {
				t.Fatal("capture survived the visibility change")
			}
			blocked = false
			switch mode {
			case "window hidden":
				tt.SetWindowHidden(false)
			case "window inactive":
				tt.Advance(time.Second)
				if tt.FramePending() {
					t.Fatal("inactive capture kept scheduling frames")
				}
				tt.SetWindowActive(true)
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

func TestRecorderConflictDiscardedOnHiddenRouteAndBannerLifecycle(t *testing.T) {
	for _, mode := range []string{"inline-hidden", "standalone-banner-hidden", "standalone-banner-unmount", "detached-banner-hidden", "detached-banner-unmount", "detached-banner-initially-hidden"} {
		t.Run(mode, func(t *testing.T) {
			initial := shortcut.NewChord(ui.Ctrl, ui.KeyK)
			bound := initial
			candidate := shortcut.NewChord(ui.Ctrl, ui.KeyP)
			var state shortcut.RecorderState
			hideRoute := mode == "detached-banner-initially-hidden"
			mountBanner := true

			if mode == "detached-banner-hidden" || mode == "detached-banner-unmount" || hideRoute {
				// Populate a real conflict in state via a separate window, then mount only
				// ConflictBanner in its own window with no Recorder present.
				seedTT := ui.NewTester(func(c *ui.Context) {
					c.Key("seed-recorder")
					shortcut.Recorder(c, &bound, &state, shortcut.RecorderOptions{
						Label:              "Palette",
						Platform:           shortcut.PlatformStandard,
						HideConflictBanner: true,
						Bindings:           []shortcut.Binding{{ID: "preview", Label: "Preview", Chord: candidate}},
					})
				}, 480, 160)
				seedTT.SetLocale("en")
				state.Start()
				seedTT.Frame()
				seedTT.Key(candidate.Modifiers, candidate.Key)
				if !state.HasConflict() {
					t.Fatal("seed conflict did not enter pending state")
				}

				tt := ui.NewTester(func(c *ui.Context) {
					ui.Column(c).Hidden(hideRoute).Children(func() {
						if mountBanner {
							c.Key("banner")
							shortcut.ConflictBanner(c, &bound, &state, shortcut.RecorderOptions{
								Label:    "Palette",
								Platform: shortcut.PlatformStandard,
							})
						}
					})
				}, 480, 200)
				tt.SetLocale("en")
				if !hideRoute && (!state.HasConflict() || !tt.HasText("Use anyway")) {
					t.Fatalf("%s: detached ConflictBanner did not render conflict", mode)
				}
				if mode == "detached-banner-unmount" {
					mountBanner = false
				} else {
					hideRoute = true
				}
				tt.Frame()
				tt.Frame()
				if state.HasConflict() || tt.FramePending() {
					t.Fatalf("%s: detached conflict survived hide/unmount: conflict=%t pending=%t", mode, state.HasConflict(), tt.FramePending())
				}
				hideRoute, mountBanner = false, true
				tt.Frame()
				if state.HasConflict() || tt.HasText("Use anyway") || !bound.Equal(initial) {
					t.Fatalf("%s: detached conflict returned on restore", mode)
				}
				return
			}

			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Gap(8).Children(func() {
					if mode == "inline-hidden" {
						ui.Column(c).Hidden(hideRoute).Children(func() {
							c.Key("recorder")
							shortcut.Recorder(c, &bound, &state, shortcut.RecorderOptions{
								Label:    "Palette",
								Platform: shortcut.PlatformStandard,
								Bindings: []shortcut.Binding{{ID: "preview", Label: "Preview", Chord: candidate}},
							})
						})
						return
					}
					c.Key("recorder")
					shortcut.Recorder(c, &bound, &state, shortcut.RecorderOptions{
						Label:              "Palette",
						Platform:           shortcut.PlatformStandard,
						HideConflictBanner: true,
						Bindings:           []shortcut.Binding{{ID: "preview", Label: "Preview", Chord: candidate}},
					})
					ui.Column(c).Hidden(hideRoute).Children(func() {
						if mountBanner {
							c.Key("banner")
							shortcut.ConflictBanner(c, &bound, &state, shortcut.RecorderOptions{
								Label:    "Palette",
								Platform: shortcut.PlatformStandard,
							})
						}
					})
				})
			}, 480, 260)
			tt.SetLocale("en")

			state.Start()
			tt.Frame()
			tt.Key(candidate.Modifiers, candidate.Key)
			if !state.HasConflict() || !tt.HasText("Use anyway") {
				t.Fatalf("conflict did not enter pending state: hasConflict=%t", state.HasConflict())
			}

			if mode == "standalone-banner-unmount" {
				mountBanner = false
			} else {
				hideRoute = true
			}
			tt.Frame()
			tt.Frame()
			if state.HasConflict() {
				t.Fatalf("%s: pending conflict survived route hide/unmount", mode)
			}
			if tt.FramePending() {
				t.Fatalf("%s: hidden/unmounted conflict left frame pending", mode)
			}

			// Restoring visibility must not resurrect the discarded conflict.
			hideRoute = false
			mountBanner = true
			tt.Frame()
			if state.HasConflict() || tt.HasText("Use anyway") || !bound.Equal(initial) {
				t.Fatalf("%s: conflict returned on restore: hasConflict=%t bound=%v", mode, state.HasConflict(), bound)
			}
		})
	}

	// Normal resolution on a visible standalone ConflictBanner still works and returns trigger focus.
	t.Run("standalone-banner-normal-resolution-keeps-focus", func(t *testing.T) {
		initial := shortcut.NewChord(ui.Ctrl, ui.KeyK)
		bound := initial
		candidate := shortcut.NewChord(ui.Ctrl, ui.KeyP)
		var state shortcut.RecorderState
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Gap(8).Children(func() {
				c.Key("recorder")
				shortcut.Recorder(c, &bound, &state, shortcut.RecorderOptions{
					Label:              "Palette",
					Platform:           shortcut.PlatformStandard,
					HideConflictBanner: true,
					Bindings:           []shortcut.Binding{{ID: "preview", Label: "Preview", Chord: candidate}},
				})
				c.Key("banner")
				shortcut.ConflictBanner(c, &bound, &state, shortcut.RecorderOptions{
					Label:    "Palette",
					Platform: shortcut.PlatformStandard,
				})
			})
		}, 480, 260)
		tt.SetLocale("en")
		state.Start()
		tt.Frame()
		tt.Key(candidate.Modifiers, candidate.Key)
		if !state.HasConflict() {
			t.Fatal("missing conflict")
		}
		if err := tt.Click("Use anyway"); err != nil {
			t.Fatal(err)
		}
		if state.HasConflict() || !bound.Equal(candidate) || !tt.Focused("Palette: Control + P") {
			t.Fatalf("Use anyway failed: conflict=%t bound=%v focused=%t", state.HasConflict(), bound, tt.Focused("Palette: Control + P"))
		}
	})
}

func TestConflictFooterRequiresLiveRecordingOwner(t *testing.T) {
	for _, retire := range []string{"unmount", "late disable", "hidden", "footer binding"} {
		t.Run(retire, func(t *testing.T) {
			original := shortcut.NewChord(ui.Ctrl, ui.KeyK)
			bound, alternate := original, original
			candidate := shortcut.NewChord(ui.Ctrl, ui.KeyP)
			var state shortcut.RecorderState
			defer state.Close()
			var retired bool
			changes := 0
			opts := shortcut.RecorderOptions{
				HideConflictBanner: true,
				Bindings:           []shortcut.Binding{{ID: "print", Chord: candidate}},
				OnChange:           func(shortcut.ChangeDetail) { changes++ },
			}
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Width(600).Children(func() {
					if !(retired && retire == "unmount") {
						shortcut.Recorder(c.Key("source"), &bound, &state, opts).
							Disabled(retired && retire == "late disable").
							Hidden(retired && retire == "hidden")
					}
					value := &bound
					if retired && retire == "footer binding" {
						value = &alternate
					}
					shortcut.ConflictBanner(c.Key("footer"), value, &state, opts)
				})
			}, 640, 280)
			tt.SetLocale("en")
			state.Start()
			tt.Frame()
			tt.Key(candidate.Modifiers, candidate.Key)
			use, ok := tt.AccessByRole(ui.RoleButton, "Use anyway")
			if !ok {
				t.Fatal("missing confirmation")
			}
			x, y := use.Bounds.X+8, use.Bounds.Y+8
			tt.Press(x, y)
			retired = true
			if retire == "hidden" || retire == "late disable" {
				tt.Frame()
				tt.Frame()
				if state.HasConflict() {
					t.Fatal("unavailable recorder retained its confirmation")
				}
			}
			tt.Release(x, y)
			retired = false
			tt.Frame()
			if state.HasConflict() || tt.HasText("Use anyway") || changes != 0 || bound != original || alternate != original {
				t.Fatalf("retired confirmation: pending=%t bound=%v alternate=%v changes=%d", state.HasConflict(), bound, alternate, changes)
			}
		})
	}
}

func TestConflictFooterTracksRecorderLookup(t *testing.T) {
	for _, layout := range []string{"footer before recorder", "independent footer window"} {
		t.Run(layout, func(t *testing.T) {
			initial := shortcut.NewChord(ui.Ctrl, ui.KeyK)
			bound, candidate := initial, shortcut.NewChord(ui.Ctrl, ui.KeyP)
			current := &shortcut.Conflict{ID: "print", Label: "Print"}
			var state shortcut.RecorderState
			defer state.Close()
			var changes []shortcut.ChangeDetail
			source := func(c *ui.Context) {
				shortcut.Recorder(c.Key("recorder"), &bound, &state, shortcut.RecorderOptions{
					BindingID: "open", HideConflictBanner: true,
					ConflictFunc: func(shortcut.Chord, string, string) *shortcut.Conflict { return current },
				})
			}
			footer := func(c *ui.Context) {
				shortcut.ConflictBanner(c.Key("footer"), &bound, &state, shortcut.RecorderOptions{
					BindingID: "open", OnChange: func(d shortcut.ChangeDetail) { changes = append(changes, d) },
				})
			}
			src := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Width(600).Children(func() {
					if layout == "footer before recorder" {
						footer(c)
					}
					source(c)
				})
			}, 640, 280)
			src.SetLocale("en")
			record := func() {
				state.Start()
				src.Frame()
				src.Key(candidate.Modifiers, candidate.Key)
			}
			record()
			display := src
			if layout == "independent footer window" {
				display = ui.NewTester(footer, 640, 280)
				display.SetLocale("en")
			}
			if !display.HasText("Already used by Print") {
				t.Fatal("original conflict was not shown")
			}
			preview := shortcut.Conflict{ID: "preview", Label: "Preview"}
			current = &preview
			display.Frame()
			if !display.HasText("Already used by Preview") || display.HasText("Already used by Print") {
				t.Fatalf("replacement conflict: %q", display.Texts())
			}
			current = nil
			display.Frame()
			if state.HasConflict() || display.HasText("Use anyway") || bound != initial || len(changes) != 0 {
				t.Fatalf("removed conflict: pending=%t texts=%q value=%v changes=%+v", state.HasConflict(), display.Texts(), bound, changes)
			}
			current = &preview
			record()
			display.Frame()
			if err := display.Click("Use anyway"); err != nil {
				t.Fatal(err)
			}
			if bound != candidate || len(changes) != 1 || changes[0].Conflict == nil || *changes[0].Conflict != preview {
				t.Fatalf("footer confirmation: value=%v changes=%+v", bound, changes)
			}
		})
	}
}

func TestUnavailableRecorderRejectsStart(t *testing.T) {
	for _, mode := range []string{"hidden on mount", "disabled after build", "inactive window"} {
		t.Run(mode, func(t *testing.T) {
			var state shortcut.RecorderState
			var value shortcut.Chord
			available := false
			state.Start()
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Hidden(!available && mode == "hidden on mount").Children(func() {
					shortcut.Recorder(c, &value, &state, shortcut.RecorderOptions{}).
						Disabled(!available && mode == "disabled after build")
				})
			}, 480, 160)
			if mode == "inactive window" {
				tt.SetWindowActive(false)
				state.Start()
			}
			tt.Frame()
			tt.Key(ui.Ctrl, ui.KeyK)
			if state.Recording() || !value.IsZero() {
				t.Fatalf("unavailable recorder: recording=%v value=%v", state.Recording(), value)
			}
			available = true
			tt.SetWindowActive(true)
			tt.Frame()
			state.Start()
			tt.Frame()
			tt.Key(ui.Ctrl, ui.KeyK)
			if state.Recording() || value != shortcut.NewChord(ui.Ctrl, ui.KeyK) {
				t.Fatalf("fresh capture: recording=%v value=%v", state.Recording(), value)
			}
		})
	}
}

func TestRecorderPulseRestsWhenLateDisabled(t *testing.T) {
	var state shortcut.RecorderState
	var bound shortcut.Chord
	disabled := false
	tt := ui.NewTester(func(c *ui.Context) {
		shortcut.Recorder(c, &bound, &state, shortcut.RecorderOptions{}).Disabled(disabled)
	}, 480, 160)
	state.Start()
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("expected armed pulse")
	}
	disabled = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("disabled recorder scheduled a pulse")
	}
}

func TestRecorderPulseRestsWhenDotClipped(t *testing.T) {
	var state shortcut.RecorderState
	var bound shortcut.Chord
	width := float32(320)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Width(width).Height(100).Clip().Children(func() {
			shortcut.Recorder(c, &bound, &state, shortcut.RecorderOptions{}).Width(320)
		})
	}, 480, 160)
	state.Start()
	tt.Frame()
	width = 1
	tt.Frame()
	if !state.Recording() || tt.FramePending() {
		t.Fatalf("clipped dot: recording=%t pending=%t", state.Recording(), tt.FramePending())
	}
}

func TestRecorderDuplicateMountIsolatesHostValueAndCallback(t *testing.T) {
	initial := shortcut.NewChord(ui.Ctrl, ui.KeyK)
	bound := initial
	var state shortcut.RecorderState
	primaryChanges := 0
	secondChanges := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Gap(8).Children(func() {
			c.Key("first-mount")
			shortcut.Recorder(c, &bound, &state, shortcut.RecorderOptions{
				Label: "Primary", Platform: shortcut.PlatformStandard, Clearable: true, ReduceMotion: true,
				OnChange: func(shortcut.ChangeDetail) { primaryChanges++ },
			})
			c.Key("second-mount")
			shortcut.Recorder(c, &bound, &state, shortcut.RecorderOptions{
				Label: "Duplicate", Platform: shortcut.PlatformStandard, Clearable: true, ReduceMotion: true,
				OnChange: func(shortcut.ChangeDetail) { secondChanges++ },
			})
		})
	}, 480, 240)
	tt.SetLocale("en")
	tt.Frame()

	// Locate the duplicate mount explicitly (never skip silently), confirm it is
	// disabled, and verify clicking/pressing a chord does not mutate *Chord or OnChange.
	dupBtn, ok := tt.AccessByRole(ui.RoleButton, "Duplicate: Control + K")
	if !ok {
		t.Fatal("missing duplicate recorder trigger")
	}
	if !dupBtn.Disabled {
		t.Fatal("expected duplicate mount trigger to be disabled")
	}
	tt.ClickAt(dupBtn.Bounds.X+dupBtn.Bounds.W/2, dupBtn.Bounds.Y+dupBtn.Bounds.H/2)
	tt.Key(ui.Ctrl, ui.KeyP)
	tt.Frame()
	if !bound.Equal(initial) || primaryChanges != 0 || secondChanges != 0 {
		t.Fatalf("duplicate mount mutated host binding: bound=%v primary=%d second=%d", bound, primaryChanges, secondChanges)
	}

	// Operate the primary recorder and confirm primary commits once while duplicate
	// still fires zero callbacks.
	primBtn, ok := tt.AccessByRole(ui.RoleButton, "Primary: Control + K")
	if !ok {
		t.Fatal("missing primary recorder trigger")
	}
	if primBtn.Disabled {
		t.Fatal("expected primary mount trigger to stay enabled")
	}
	tt.ClickAt(primBtn.Bounds.X+primBtn.Bounds.W/2, primBtn.Bounds.Y+primBtn.Bounds.H/2)
	tt.Key(ui.Ctrl, ui.KeyP)
	tt.Frame()
	want := shortcut.NewChord(ui.Ctrl, ui.KeyP)
	if !bound.Equal(want) || primaryChanges != 1 || secondChanges != 0 {
		t.Fatalf("primary commit after duplicate attempt: bound=%v (want %v) primary=%d second=%d", bound, want, primaryChanges, secondChanges)
	}
}
