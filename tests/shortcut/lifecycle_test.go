package shortcut_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

func TestRecorderCancelButtonKeepsTriggerFocus(t *testing.T) {
	bound := ui.NewSignal(shortcut.NewChord(ui.Ctrl, ui.KeyK))
	var state shortcut.RecorderState
	h := testkit.New(t, func() {
		shortcut.Recorder(bound, &state, shortcut.RecorderOptions{
			Label: prop.Str("Palette"), Platform: shortcut.PlatformStandard,
		})
	}, testkit.WithSize(480, 160), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	state.Start()
	h.Frame()
	h.MustClick("Cancel recording")
	if state.Recording() || !h.Focused("Palette: Control + K") {
		t.Fatalf("cancel button left recording=%v, trigger focused=%v", state.Recording(), h.Focused("Palette: Control + K"))
	}
}

func TestRecorderConflictEscapeFromClearButton(t *testing.T) {
	initial := shortcut.NewChord(ui.Ctrl, ui.KeyK)
	bound := ui.NewSignal(initial)
	conflicting := shortcut.NewChord(ui.Ctrl, ui.KeyP)
	var state shortcut.RecorderState
	escapeHits := 0
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEscape, func() { escapeHits++ })
		shortcut.Recorder(bound, &state, shortcut.RecorderOptions{
			Label: prop.Str("Palette"), Platform: shortcut.PlatformStandard, Clearable: true,
			Bindings: func() []shortcut.Binding {
				return []shortcut.Binding{{ID: "preview", Label: "Preview", Chord: conflicting}}
			},
		})
	}, testkit.WithSize(480, 240), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	state.Start()
	h.Frame()
	h.Key(conflicting.Modifiers, conflicting.Key)
	if !state.HasConflict() {
		t.Fatal("missing conflict")
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("Clear shortcut") {
		t.Fatal("Tab did not move focus to the clear button")
	}
	h.Key(0, ui.KeyEscape)
	if state.HasConflict() || escapeHits != 0 || !bound.Peek().Equal(initial) || !h.Focused("Palette: Control + K") {
		t.Fatalf("Escape from clear button left conflict=%v, host hits=%d, bound=%v, trigger focused=%v",
			state.HasConflict(), escapeHits, bound.Peek(), h.Focused("Palette: Control + K"))
	}
}

func TestRecorderCaptureDoesNotResumeAfterVisibilityChanges(t *testing.T) {
	for _, mode := range []string{"ancestor hidden", "window hidden", "window inactive", "unmounted", "disabled", "close"} {
		t.Run(mode, func(t *testing.T) {
			bound := ui.NewSignal(shortcut.NewChord(ui.Ctrl, ui.KeyK))
			var state shortcut.RecorderState
			blocked := ui.NewSignal(false)
			changes := 0
			h := testkit.New(t, func() {
				ui.Column().Style(s.Gap(8)).Children(func() {
					ui.Column().Hidden(func() bool { return blocked.Get() && mode == "ancestor hidden" }).Children(func() {
						ui.Show(func() bool { return !blocked.Get() || mode != "unmounted" }, func() {
							shortcut.Recorder(bound, &state, shortcut.RecorderOptions{
								Label:    prop.Str("Palette"),
								Platform: shortcut.PlatformStandard,
								OnChange: func(shortcut.ChangeDetail) { changes++ },
							}).Key("recorder").
								Disabled(func() bool { return blocked.Get() && mode == "disabled" })
						})
					})
					button.Button("Other", button.Options{})
				})
			}, testkit.WithSize(480, 240))
			h.SetLocale("en")
			state.Start()
			h.Frame()
			if !state.Recording() {
				t.Fatal("recorder did not arm")
			}
			blocked.Set(true)
			if mode == "close" {
				state.Reset()
				state.Reset()
			}
			switch mode {
			case "window hidden":
				h.SetWindowHidden(true)
			case "window inactive":
				h.SetWindowActive(false)
			default:
				h.SettleFrames(2)
			}
			if state.Recording() {
				t.Fatal("capture survived the visibility change")
			}
			blocked.Set(false)
			switch mode {
			case "window hidden":
				h.SetWindowHidden(false)
			case "window inactive":
				h.Advance(time.Second)
				if h.Animating() || h.FrameRequested() || h.Timers() != 0 {
					t.Fatalf("inactive capture kept scheduling frames/timers: anim=%v req=%v timers=%d", h.Animating(), h.FrameRequested(), h.Timers())
				}
				h.SetWindowActive(true)
			}
			h.MustClick("Other")
			h.Frame()
			h.Key(ui.Ctrl, ui.KeyP)
			if state.Recording() || changes != 0 || !h.Focused("Other") || !bound.Peek().Equal(shortcut.NewChord(ui.Ctrl, ui.KeyK)) {
				t.Fatalf("capture leaked after restore: recording=%v, changes=%d, bound=%v, other focused=%v",
					state.Recording(), changes, bound.Peek(), h.Focused("Other"))
			}
		})
	}
}

func TestRecorderPulsePaintsWithoutRebuildingAndStopsOnHide(t *testing.T) {
	bound := ui.NewSignal(shortcut.NewChord(ui.Ctrl, ui.KeyK))
	var state shortcut.RecorderState
	h := testkit.New(t, func() {
		shortcut.Recorder(bound, &state, shortcut.RecorderOptions{})
	}, testkit.WithSize(480, 160))
	state.Start()
	h.Frame()
	if h.Timers() == 0 {
		t.Fatal("expected armed pulse timer")
	}
	pixels := slices.Clone(h.Image().Pix)
	h.AssertBudget("recorder pulse repaint", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		h.Advance(250 * time.Millisecond)
	})
	if slices.Equal(pixels, h.Image().Pix) {
		t.Fatal("armed pulse did not repaint dot pixels")
	}

	h.SetWindowHidden(true)
	h.Advance(time.Second)
	if state.Recording() || h.Animating() || h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("hidden recorder kept capture or scheduled frames/timers: rec=%v anim=%v req=%v timers=%d",
			state.Recording(), h.Animating(), h.FrameRequested(), h.Timers())
	}
}

func TestRecorderAncestorDisableCancelsCapture(t *testing.T) {
	bound := ui.NewSignal(shortcut.Chord{})
	var state shortcut.RecorderState
	disabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Disabled(disabled).Children(func() {
			shortcut.Recorder(bound, &state, shortcut.RecorderOptions{})
		})
	}, testkit.WithSize(480, 160))
	state.Start()
	h.Frame()
	if !state.Recording() {
		t.Fatal("recorder did not arm")
	}
	disabled.Set(true)
	h.Frame()
	if state.Recording() {
		t.Fatal("disabled ancestor retained capture")
	}
}

func TestDisabledStandaloneConflictBannerDiscardsCandidate(t *testing.T) {
	bound := ui.NewSignal(shortcut.NewChord(ui.Ctrl, ui.KeyK))
	candidate := shortcut.NewChord(ui.Ctrl, ui.KeyP)
	var state shortcut.RecorderState
	disabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		shortcut.Recorder(bound, &state, shortcut.RecorderOptions{
			HideConflictBanner: true,
			Bindings:           func() []shortcut.Binding { return []shortcut.Binding{{ID: "preview", Chord: candidate}} },
		})
		shortcut.ConflictBanner(bound, &state, shortcut.RecorderOptions{}).Disabled(disabled)
	}, testkit.WithSize(480, 240), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	state.Start()
	h.Frame()
	h.Key(candidate.Modifiers, candidate.Key)
	if !state.HasConflict() {
		t.Fatal("missing conflict")
	}
	disabled.Set(true)
	h.Frame()
	if state.HasConflict() || h.HasText("Use anyway") || bound.Peek() == candidate {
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
			bound := ui.NewSignal(shortcut.Chord{})
			var state shortcut.RecorderState
			plat := ui.NewSignal(shortcut.PlatformStandard)
			suppress := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.DynamicOn(func() [2]int {
					sFlag := 0
					if suppress.Get() {
						sFlag = 1
					}
					return [2]int{int(plat.Get()), sFlag}
				}, func([2]int) {
					shortcut.Recorder(bound, &state, shortcut.RecorderOptions{
						Platform:                plat.Peek(),
						SuppressReservedWarning: suppress.Peek(),
					})
				})
			}, testkit.WithSize(480, 160), testkit.WithReduceMotion(true))
			state.Start()
			h.Frame()
			h.Key(scenario.mods, scenario.key)
			if state.Notice() != scenario.notice {
				t.Fatalf("initial warning = %v, want %v", state.Notice(), scenario.notice)
			}
			if scenario.name == "suppress" {
				suppress.Set(true)
			} else {
				plat.Set(shortcut.PlatformMac)
			}
			h.Frame()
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
			bound := ui.NewSignal(initial)
			candidate := shortcut.NewChord(ui.Ctrl, ui.KeyP)
			var state shortcut.RecorderState
			hideRoute := ui.NewSignal(mode == "detached-banner-initially-hidden")
			mountBanner := ui.NewSignal(true)

			if mode == "detached-banner-hidden" || mode == "detached-banner-unmount" || mode == "detached-banner-initially-hidden" {
				seedH := testkit.New(t, func() {
					shortcut.Recorder(bound, &state, shortcut.RecorderOptions{
						Label:              prop.Str("Palette"),
						Platform:           shortcut.PlatformStandard,
						HideConflictBanner: true,
						Bindings: func() []shortcut.Binding {
							return []shortcut.Binding{{ID: "preview", Label: "Preview", Chord: candidate}}
						},
					}).Key("seed-recorder")
				}, testkit.WithSize(480, 160), testkit.WithReduceMotion(true))
				seedH.SetLocale("en")
				state.Start()
				seedH.Frame()
				seedH.Key(candidate.Modifiers, candidate.Key)
				if !state.HasConflict() {
					t.Fatal("seed conflict did not enter pending state")
				}

				h := testkit.New(t, func() {
					ui.Column().Hidden(hideRoute).Children(func() {
						ui.Show(mountBanner.Get, func() {
							shortcut.ConflictBanner(bound, &state, shortcut.RecorderOptions{
								Label:    prop.Str("Palette"),
								Platform: shortcut.PlatformStandard,
							}).Key("banner")
						})
					})
				}, testkit.WithSize(480, 200))
				h.SetLocale("en")
				if mode != "detached-banner-initially-hidden" && (!state.HasConflict() || !h.HasText("Use anyway")) {
					t.Fatalf("%s: detached ConflictBanner did not render conflict", mode)
				}
				if mode == "detached-banner-unmount" {
					mountBanner.Set(false)
				} else {
					hideRoute.Set(true)
				}
				h.SettleFrames(2)
				if state.HasConflict() || h.Animating() || h.FrameRequested() {
					t.Fatalf("%s: detached conflict survived hide/unmount: conflict=%t anim=%t req=%t", mode, state.HasConflict(), h.Animating(), h.FrameRequested())
				}
				hideRoute.Set(false)
				mountBanner.Set(true)
				h.Frame()
				if state.HasConflict() || h.HasText("Use anyway") || !bound.Peek().Equal(initial) {
					t.Fatalf("%s: detached conflict returned on restore", mode)
				}
				return
			}

			h := testkit.New(t, func() {
				ui.Column().Style(s.Gap(8)).Children(func() {
					if mode == "inline-hidden" {
						ui.Column().Hidden(hideRoute).Children(func() {
							shortcut.Recorder(bound, &state, shortcut.RecorderOptions{
								Label:    prop.Str("Palette"),
								Platform: shortcut.PlatformStandard,
								Bindings: func() []shortcut.Binding {
									return []shortcut.Binding{{ID: "preview", Label: "Preview", Chord: candidate}}
								},
							}).Key("recorder")
						})
						return
					}
					shortcut.Recorder(bound, &state, shortcut.RecorderOptions{
						Label:              prop.Str("Palette"),
						Platform:           shortcut.PlatformStandard,
						HideConflictBanner: true,
						Bindings: func() []shortcut.Binding {
							return []shortcut.Binding{{ID: "preview", Label: "Preview", Chord: candidate}}
						},
					}).Key("recorder")
					ui.Column().Hidden(hideRoute).Children(func() {
						ui.Show(mountBanner.Get, func() {
							shortcut.ConflictBanner(bound, &state, shortcut.RecorderOptions{
								Label:    prop.Str("Palette"),
								Platform: shortcut.PlatformStandard,
							}).Key("banner")
						})
					})
				})
			}, testkit.WithSize(480, 260), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			state.Start()
			h.Frame()
			h.Key(candidate.Modifiers, candidate.Key)
			if !state.HasConflict() || !h.HasText("Use anyway") {
				t.Fatalf("conflict did not enter pending state: hasConflict=%t", state.HasConflict())
			}

			if mode == "standalone-banner-unmount" {
				mountBanner.Set(false)
			} else {
				hideRoute.Set(true)
			}
			h.SettleFrames(2)
			if state.HasConflict() {
				t.Fatalf("%s: pending conflict survived route hide/unmount", mode)
			}
			if h.Animating() || h.FrameRequested() {
				t.Fatalf("%s: hidden/unmounted conflict left frame pending", mode)
			}

			hideRoute.Set(false)
			mountBanner.Set(true)
			h.Frame()
			if state.HasConflict() || h.HasText("Use anyway") || !bound.Peek().Equal(initial) {
				t.Fatalf("%s: conflict returned on restore: hasConflict=%t bound=%v", mode, state.HasConflict(), bound.Peek())
			}
		})
	}

	t.Run("standalone-banner-normal-resolution-keeps-focus", func(t *testing.T) {
		initial := shortcut.NewChord(ui.Ctrl, ui.KeyK)
		bound := ui.NewSignal(initial)
		candidate := shortcut.NewChord(ui.Ctrl, ui.KeyP)
		var state shortcut.RecorderState
		h := testkit.New(t, func() {
			ui.Column().Style(s.Gap(8)).Children(func() {
				shortcut.Recorder(bound, &state, shortcut.RecorderOptions{
					Label:              prop.Str("Palette"),
					Platform:           shortcut.PlatformStandard,
					HideConflictBanner: true,
					Bindings: func() []shortcut.Binding {
						return []shortcut.Binding{{ID: "preview", Label: "Preview", Chord: candidate}}
					},
				}).Key("recorder")
				shortcut.ConflictBanner(bound, &state, shortcut.RecorderOptions{
					Label:    prop.Str("Palette"),
					Platform: shortcut.PlatformStandard,
				}).Key("banner")
			})
		}, testkit.WithSize(480, 260), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		state.Start()
		h.Frame()
		h.Key(candidate.Modifiers, candidate.Key)
		if !state.HasConflict() {
			t.Fatal("missing conflict")
		}
		h.MustClick("Use anyway")
		if state.HasConflict() || !bound.Peek().Equal(candidate) || !h.Focused("Palette: Control + P") {
			t.Fatalf("Use anyway failed: conflict=%t bound=%v focused=%t", state.HasConflict(), bound.Peek(), h.Focused("Palette: Control + P"))
		}
	})
}

func TestConflictFooterRequiresLiveRecordingOwner(t *testing.T) {
	for _, retire := range []string{"unmount", "late disable", "hidden", "footer binding"} {
		t.Run(retire, func(t *testing.T) {
			original := shortcut.NewChord(ui.Ctrl, ui.KeyK)
			bound := ui.NewSignal(original)
			alternate := ui.NewSignal(original)
			candidate := shortcut.NewChord(ui.Ctrl, ui.KeyP)
			var state shortcut.RecorderState
			defer state.Reset()
			retired := ui.NewSignal(false)
			changes := 0
			opts := shortcut.RecorderOptions{
				BindingID:          prop.Str("open"),
				HideConflictBanner: true,
				Bindings:           func() []shortcut.Binding { return []shortcut.Binding{{ID: "print", Chord: candidate}} },
				OnChange:           func(shortcut.ChangeDetail) { changes++ },
			}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(600)).Children(func() {
					ui.Show(func() bool { return !(retired.Get() && retire == "unmount") }, func() {
						shortcut.Recorder(bound, &state, opts).Key("source").
							Disabled(func() bool { return retired.Get() && retire == "late disable" }).
							Hidden(func() bool { return retired.Get() && retire == "hidden" })
					})
					footerOpts := opts
					footerOpts.BindingID = func() string {
						if retired.Get() && retire == "footer binding" {
							return "other"
						}
						return "open"
					}
					shortcut.ConflictBanner(bound, &state, footerOpts).Key("footer")
				})
			}, testkit.WithSize(640, 280), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			state.Start()
			h.Frame()
			h.Key(candidate.Modifiers, candidate.Key)
			use := h.MustAccessByRole(ui.RoleButton, "Use anyway")
			p := pt(use.Bounds.X+8, use.Bounds.Y+8)
			h.Press(p, 0)
			retired.Set(true)
			if retire == "hidden" || retire == "late disable" {
				h.SettleFrames(2)
				if state.HasConflict() {
					t.Fatal("unavailable recorder retained its confirmation")
				}
			}
			h.Release(p)
			retired.Set(false)
			h.Frame()
			if state.HasConflict() || h.HasText("Use anyway") || changes != 0 || bound.Peek() != original || alternate.Peek() != original {
				t.Fatalf("retired confirmation: pending=%t bound=%v alternate=%v changes=%d", state.HasConflict(), bound.Peek(), alternate.Peek(), changes)
			}
		})
	}
}

func TestConflictFooterTracksRecorderLookup(t *testing.T) {
	for _, layout := range []string{"footer before recorder", "independent footer window"} {
		t.Run(layout, func(t *testing.T) {
			initial := shortcut.NewChord(ui.Ctrl, ui.KeyK)
			bound := ui.NewSignal(initial)
			candidate := shortcut.NewChord(ui.Ctrl, ui.KeyP)
			current := ui.NewSignal(&shortcut.Conflict{ID: "print", Label: "Print"})
			var state shortcut.RecorderState
			defer state.Reset()
			var changes []shortcut.ChangeDetail
			source := func() {
				shortcut.Recorder(bound, &state, shortcut.RecorderOptions{
					BindingID:          prop.Str("open"),
					HideConflictBanner: true,
					ConflictFunc:       func(shortcut.Chord, string, string) *shortcut.Conflict { return current.Get() },
				}).Key("recorder")
			}
			footer := func() {
				shortcut.ConflictBanner(bound, &state, shortcut.RecorderOptions{
					BindingID: prop.Str("open"),
					OnChange:  func(d shortcut.ChangeDetail) { changes = append(changes, d) },
				}).Key("footer")
			}
			src := testkit.New(t, func() {
				ui.Column().Style(s.Width(600)).Children(func() {
					if layout == "footer before recorder" {
						footer()
					}
					source()
				})
			}, testkit.WithSize(640, 280), testkit.WithReduceMotion(true))
			src.SetLocale("en")
			record := func() {
				state.Start()
				src.Frame()
				src.Key(candidate.Modifiers, candidate.Key)
			}
			record()
			display := src
			if layout == "independent footer window" {
				display = testkit.New(t, footer, testkit.WithSize(640, 280))
				display.SetLocale("en")
			}
			if !display.HasText("Already used by Print") {
				t.Fatal("original conflict was not shown")
			}
			preview := shortcut.Conflict{ID: "preview", Label: "Preview"}
			current.Set(&preview)
			display.Frame()
			if !display.HasText("Already used by Preview") || display.HasText("Already used by Print") {
				t.Fatalf("replacement conflict: %q", display.Texts())
			}
			current.Set(nil)
			display.Frame()
			if state.HasConflict() || display.HasText("Use anyway") || bound.Peek() != initial || len(changes) != 0 {
				t.Fatalf("removed conflict: pending=%t texts=%q value=%v changes=%+v", state.HasConflict(), display.Texts(), bound.Peek(), changes)
			}
			current.Set(&preview)
			record()
			display.Frame()
			display.MustClick("Use anyway")
			if bound.Peek() != candidate || len(changes) != 1 || changes[0].Conflict == nil || *changes[0].Conflict != preview {
				t.Fatalf("footer confirmation: value=%v changes=%+v", bound.Peek(), changes)
			}
		})
	}
}

func TestUnavailableRecorderRejectsStart(t *testing.T) {
	for _, mode := range []string{"hidden on mount", "disabled after build", "inactive window"} {
		t.Run(mode, func(t *testing.T) {
			var state shortcut.RecorderState
			value := ui.NewSignal(shortcut.Chord{})
			available := ui.NewSignal(false)
			state.Start()
			h := testkit.New(t, func() {
				ui.Column().Hidden(func() bool { return !available.Get() && mode == "hidden on mount" }).Children(func() {
					shortcut.Recorder(value, &state, shortcut.RecorderOptions{}).
						Disabled(func() bool { return !available.Get() && mode == "disabled after build" })
				})
			}, testkit.WithSize(480, 160), testkit.WithReduceMotion(true))
			if mode == "inactive window" {
				h.SetWindowActive(false)
				state.Start()
			}
			h.Frame()
			h.Key(ui.Ctrl, ui.KeyK)
			if state.Recording() || !value.Peek().IsZero() {
				t.Fatalf("unavailable recorder: recording=%v value=%v", state.Recording(), value.Peek())
			}
			available.Set(true)
			h.SetWindowActive(true)
			h.Frame()
			state.Start()
			h.Frame()
			h.Key(ui.Ctrl, ui.KeyK)
			if state.Recording() || value.Peek() != shortcut.NewChord(ui.Ctrl, ui.KeyK) {
				t.Fatalf("fresh capture: recording=%v value=%v", state.Recording(), value.Peek())
			}
		})
	}
}

func TestRecorderPulseRestsWhenLateDisabled(t *testing.T) {
	var state shortcut.RecorderState
	bound := ui.NewSignal(shortcut.Chord{})
	disabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		shortcut.Recorder(bound, &state, shortcut.RecorderOptions{}).Disabled(disabled)
	}, testkit.WithSize(480, 160))
	state.Start()
	h.Frame()
	if h.Timers() == 0 {
		t.Fatal("expected armed pulse timer")
	}
	disabled.Set(true)
	h.Frame()
	if h.Animating() || h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("disabled recorder scheduled a pulse: anim=%v req=%v timers=%d", h.Animating(), h.FrameRequested(), h.Timers())
	}
}

func TestRecorderPulseRestsWhenDotClipped(t *testing.T) {
	var state shortcut.RecorderState
	bound := ui.NewSignal(shortcut.Chord{})
	width := ui.NewSignal[float32](320)
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(width), s.Height(100), s.Overflow(s.Clip)).Children(func() {
			shortcut.Recorder(bound, &state, shortcut.RecorderOptions{}).Style(s.Width(320))
		})
	}, testkit.WithSize(480, 160))
	state.Start()
	h.Frame()
	width.Set(1)
	h.SettleFrames(2)
	if !state.Recording() || h.Animating() || h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("clipped dot: recording=%t anim=%t req=%t timers=%d", state.Recording(), h.Animating(), h.FrameRequested(), h.Timers())
	}
}

func TestRecorderDuplicateMountIsolatesHostValueAndCallback(t *testing.T) {
	initial := shortcut.NewChord(ui.Ctrl, ui.KeyK)
	bound := ui.NewSignal(initial)
	var state shortcut.RecorderState
	primaryChanges := 0
	secondChanges := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			shortcut.Recorder(bound, &state, shortcut.RecorderOptions{
				Label: prop.Str("Primary"), Platform: shortcut.PlatformStandard, Clearable: true,
				OnChange: func(shortcut.ChangeDetail) { primaryChanges++ },
			}).Key("first-mount")
			shortcut.Recorder(bound, &state, shortcut.RecorderOptions{
				Label: prop.Str("Duplicate"), Platform: shortcut.PlatformStandard, Clearable: true,
				OnChange: func(shortcut.ChangeDetail) { secondChanges++ },
			}).Key("second-mount")
		})
	}, testkit.WithSize(480, 240), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	dupBtn := h.MustAccessByRole(ui.RoleButton, "Duplicate: Control + K")
	if !dupBtn.Disabled {
		t.Fatal("expected duplicate mount trigger to be disabled")
	}
	h.ClickAt(dupBtn.Bounds.Center())
	h.Key(ui.Ctrl, ui.KeyP)
	h.Frame()
	if !bound.Peek().Equal(initial) || primaryChanges != 0 || secondChanges != 0 {
		t.Fatalf("duplicate mount mutated host binding: bound=%v primary=%d second=%d", bound.Peek(), primaryChanges, secondChanges)
	}

	primBtn := h.MustAccessByRole(ui.RoleButton, "Primary: Control + K")
	if primBtn.Disabled {
		t.Fatal("expected primary mount trigger to stay enabled")
	}
	h.ClickAt(primBtn.Bounds.Center())
	h.Key(ui.Ctrl, ui.KeyP)
	h.Frame()
	want := shortcut.NewChord(ui.Ctrl, ui.KeyP)
	if !bound.Peek().Equal(want) || primaryChanges != 1 || secondChanges != 0 {
		t.Fatalf("primary commit after duplicate attempt: bound=%v (want %v) primary=%d second=%d", bound.Peek(), want, primaryChanges, secondChanges)
	}
}

func TestPendingConflictClearedOnWindowDeactivationAndUnrelatedFocusLoss(t *testing.T) {
	for _, footer := range []bool{false, true} {
		name := "inline"
		if footer {
			name = "standalone"
		}
		t.Run(name, func(t *testing.T) {
			initial := shortcut.NewChord(ui.Ctrl, ui.KeyK)
			candidate := shortcut.NewChord(ui.Ctrl, ui.KeyP)
			bound := ui.NewSignal(initial)
			var state shortcut.RecorderState
			t.Cleanup(state.Reset)
			changes := 0

			opts := shortcut.RecorderOptions{
				BindingID:          prop.Str("open"),
				Label:              prop.Str("Open"),
				Platform:           shortcut.PlatformStandard,
				HideConflictBanner: footer,
				Bindings:           func() []shortcut.Binding { return []shortcut.Binding{{ID: "print", Label: "Print", Chord: candidate}} },
				OnChange:           func(shortcut.ChangeDetail) { changes++ },
			}

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(560), s.Gap(8)).Children(func() {
					shortcut.Recorder(bound, &state, opts).Key("rec")
					if footer {
						shortcut.ConflictBanner(bound, &state, opts).Key("footer")
					}
					ui.ButtonBase().Key("unrelated").
						Style(s.Size(140, 32)).
						Label("Unrelated Control")
				})
			}, testkit.WithSize(600, 280), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			recordPending := func() {
				state.Start()
				h.Frame()
				h.Key(candidate.Modifiers, candidate.Key)
				h.Frame()
				if !state.HasConflict() || !h.HasText("Use anyway") {
					t.Fatalf("expected pending conflict, hasConflict=%t texts=%q", state.HasConflict(), h.Texts())
				}
			}

			// 1. Window deactivation clears pending conflict and keeps it cleared on return.
			recordPending()
			h.SetWindowActive(false)
			h.Frame()
			if state.HasConflict() || h.HasText("Use anyway") || !bound.Peek().Equal(initial) || changes != 0 {
				t.Fatalf("window deactivation retained pending conflict: has=%t bound=%v changes=%d", state.HasConflict(), bound.Peek(), changes)
			}
			h.SetWindowActive(true)
			h.Frame()
			if state.HasConflict() || h.HasText("Use anyway") {
				t.Fatal("pending conflict returned after window reactivation")
			}

			// 2. Moving focus from recorder trigger to an unrelated control clears pending conflict.
			recordPending()
			h.MustClick("Unrelated Control")
			h.Frame()
			if state.HasConflict() || h.HasText("Use anyway") || !bound.Peek().Equal(initial) || changes != 0 {
				t.Fatalf("unrelated focus retained pending conflict: has=%t bound=%v changes=%d", state.HasConflict(), bound.Peek(), changes)
			}

			// 3. Moving focus into legitimate Keep current / Use anyway preserves pending,
			// and moving from the banner to an unrelated control clears it.
			recordPending()
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyTab)
			if !h.Focused("Use anyway") || !state.HasConflict() {
				t.Fatalf("focusing Use anyway did not preserve pending: focused=%t has=%t", h.Focused("Use anyway"), state.HasConflict())
			}
			h.MustClick("Unrelated Control")
			h.Frame()
			if state.HasConflict() || h.HasText("Use anyway") || !bound.Peek().Equal(initial) || changes != 0 {
				t.Fatalf("leaving banner to unrelated control retained pending: has=%t bound=%v changes=%d", state.HasConflict(), bound.Peek(), changes)
			}

			// 4. Legitimate confirmation via keyboard focus on Use anyway commits cleanly.
			recordPending()
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyTab)
			if !h.Focused("Use anyway") || !state.HasConflict() {
				t.Fatalf("expected Use anyway focused with pending intact: focused=%t has=%t", h.Focused("Use anyway"), state.HasConflict())
			}
			h.Key(0, ui.KeySpace)
			h.Frame()
			if state.HasConflict() || !bound.Peek().Equal(candidate) || changes != 1 {
				t.Fatalf("confirming focused banner failed: has=%t bound=%v changes=%d", state.HasConflict(), bound.Peek(), changes)
			}
		})
	}
}

func TestRecorderFocusRingAndPulseFollowDisabledInBothLayouts(t *testing.T) {
	for _, compact := range []bool{false, true} {
		name := "standard"
		if compact {
			name = "compact"
		}
		t.Run(name, func(t *testing.T) {
			bound := ui.NewSignal(shortcut.NewChord(ui.Ctrl, ui.KeyK))
			disabled := ui.NewSignal(false)
			var state shortcut.RecorderState
			h := testkit.New(t, func() {
				ui.Column().Style(s.Padding(12)).Disabled(disabled).Children(func() {
					shortcut.Recorder(bound, &state, shortcut.RecorderOptions{
						Label:    prop.Str("Palette"),
						Platform: shortcut.PlatformStandard,
						Compact:  compact,
					})
				})
			}, testkit.WithSize(480, 160))
			h.SetLocale("en")

			state.Start()
			h.Frame()
			if !state.Recording() || h.Timers() == 0 {
				t.Fatalf("expected active recording pulse: rec=%v timers=%d", state.Recording(), h.Timers())
			}

			disabled.Set(true)
			h.SettleFrames(2)
			if state.Recording() || h.Animating() || h.FrameRequested() || h.Timers() != 0 {
				t.Fatalf("ancestor disable left capture or pulse active: rec=%v anim=%v req=%v timers=%d",
					state.Recording(), h.Animating(), h.FrameRequested(), h.Timers())
			}

			disabled.Set(false)
			h.Frame()
			h.MustClick("Palette: Control + K")
			if !state.Recording() {
				t.Fatal("trigger click after re-enable did not arm recording")
			}
			h.Key(ui.Ctrl, ui.KeyP)
			h.Frame()
			want := shortcut.NewChord(ui.Ctrl, ui.KeyP)
			if state.Recording() || !bound.Peek().Equal(want) {
				t.Fatalf("chord capture after re-enable failed: rec=%v bound=%v want=%v",
					state.Recording(), bound.Peek(), want)
			}
		})
	}
}

func TestConflictBannerCrossWindowAndHostFocusPreservation(t *testing.T) {
	t.Run("cross-window-escape-does-not-swallow-next-escape-or-steal-focus", func(t *testing.T) {
		initial := shortcut.NewChord(ui.Ctrl, ui.KeyK)
		cand := shortcut.NewChord(ui.Ctrl, ui.KeyP)
		bound := ui.NewSignal(initial)
		var state shortcut.RecorderState
		defer state.Reset()
		escShortcuts := 0

		winA := testkit.New(t, func() {
			ui.Shortcut(0, ui.KeyEscape, func() { escShortcuts++ })
			ui.Column().Style(s.Width(520), s.Gap(8)).Children(func() {
				shortcut.Recorder(bound, &state, shortcut.RecorderOptions{
					BindingID:          prop.Str("open"),
					Label:              prop.Str("Open"),
					Platform:           shortcut.PlatformStandard,
					HideConflictBanner: true,
					Bindings:           func() []shortcut.Binding { return []shortcut.Binding{{ID: "print", Label: "Print", Chord: cand}} },
				})
				button.Button("Other", button.Options{})
			})
		}, testkit.WithSize(560, 200), testkit.WithReduceMotion(true))
		winA.SetLocale("en")

		winB := testkit.New(t, func() {
			shortcut.ConflictBanner(bound, &state, shortcut.RecorderOptions{
				BindingID: prop.Str("open"),
				Platform:  shortcut.PlatformStandard,
			})
		}, testkit.WithSize(560, 200), testkit.WithReduceMotion(true))
		winB.SetLocale("en")

		state.Start()
		winA.Frame()
		winA.Key(cand.Modifiers, cand.Key)
		winA.Frame()
		winB.Frame()
		if !state.HasConflict() || !winB.HasText("Already used by Print") {
			t.Fatalf("conflict not shown in peer window: pending=%v texts=%v", state.HasConflict(), winB.Texts())
		}

		// Switch active window to B and press Escape inside the peer banner.
		winA.SetWindowActive(false)
		winB.SetWindowActive(true)
		winA.Frame()
		winB.Frame()
		winB.MustFocus("Keep current")
		winB.Key(0, ui.KeyEscape)
		winB.Frame()
		if state.HasConflict() {
			t.Fatal("Escape in peer window did not cancel conflict")
		}

		// Focus Other while window A is inactive, then reactivate A; stale focusTrigger must not steal focus back to Recorder.
		winB.SetWindowActive(false)
		winA.MustClick("Other")
		winA.SetWindowActive(true)
		winA.Frame()
		if !winA.Focused("Other") {
			t.Fatalf("dangling focus trigger stole focus from Other: triggerFocused=%v", winA.Focused("Open: Control + K"))
		}

		// Focus Recorder trigger in A and press a fresh Escape; it must reach the window shortcut on the first press.
		winA.MustFocus("Open: Control + K")
		winA.Frame()
		winA.Key(0, ui.KeyEscape)
		winA.Frame()
		if escShortcuts != 1 {
			t.Fatalf("first fresh Escape after cross-window cancel was swallowed: shortcuts=%d, want 1", escShortcuts)
		}
	})

	for _, action := range []string{"Keep current", "Use anyway"} {
		t.Run("cross-window-"+action+"-does-not-steal-focus", func(t *testing.T) {
			initial := shortcut.NewChord(ui.Ctrl, ui.KeyK)
			cand := shortcut.NewChord(ui.Ctrl, ui.KeyP)
			bound := ui.NewSignal(initial)
			var state shortcut.RecorderState
			defer state.Reset()

			winA := testkit.New(t, func() {
				ui.Column().Style(s.Width(520), s.Gap(8)).Children(func() {
					shortcut.Recorder(bound, &state, shortcut.RecorderOptions{
						BindingID:          prop.Str("open"),
						Label:              prop.Str("Open"),
						Platform:           shortcut.PlatformStandard,
						HideConflictBanner: true,
						Bindings:           func() []shortcut.Binding { return []shortcut.Binding{{ID: "print", Label: "Print", Chord: cand}} },
					})
					button.Button("Other", button.Options{})
				})
			}, testkit.WithSize(560, 200), testkit.WithReduceMotion(true))
			winA.SetLocale("en")

			winB := testkit.New(t, func() {
				shortcut.ConflictBanner(bound, &state, shortcut.RecorderOptions{
					BindingID: prop.Str("open"),
					Platform:  shortcut.PlatformStandard,
				})
			}, testkit.WithSize(560, 200), testkit.WithReduceMotion(true))
			winB.SetLocale("en")

			state.Start()
			winA.Frame()
			winA.Key(cand.Modifiers, cand.Key)
			winA.Frame()
			winB.Frame()

			winA.SetWindowActive(false)
			winB.SetWindowActive(true)
			winA.Frame()
			winB.Frame()
			winB.MustClick(action)
			winB.Frame()
			if state.HasConflict() {
				t.Fatalf("%s in peer window did not settle conflict", action)
			}

			winB.SetWindowActive(false)
			winA.MustClick("Other")
			winA.SetWindowActive(true)
			winA.Frame()
			if !winA.Focused("Other") {
				t.Fatalf("after peer %s, activating window A stole focus away from Other", action)
			}
		})
	}

	t.Run("single-window-onchange-focus-not-overwritten", func(t *testing.T) {
		defaultChord := shortcut.NewChord(ui.Ctrl, ui.KeyD)
		initial := shortcut.NewChord(ui.Ctrl, ui.KeyK)
		cand := shortcut.NewChord(ui.Ctrl, ui.KeyP)
		bound := ui.NewSignal(initial)
		var state shortcut.RecorderState
		defer state.Reset()
		var otherBtn ui.Element

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(520), s.Gap(8)).Children(func() {
				shortcut.Recorder(bound, &state, shortcut.RecorderOptions{
					BindingID:  prop.Str("open"),
					Label:      prop.Str("Open"),
					Platform:   shortcut.PlatformStandard,
					Clearable:  true,
					HasReset:   prop.True,
					ResetValue: func() shortcut.Chord { return defaultChord },
					Bindings:   func() []shortcut.Binding { return []shortcut.Binding{{ID: "print", Label: "Print", Chord: cand}} },
					OnChange: func(shortcut.ChangeDetail) {
						otherBtn.Focus()
					},
				})
				otherBtn = button.Button("Other", button.Options{})
			})
		}, testkit.WithSize(560, 240), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustClick("Clear shortcut")
		h.Frame()
		if !h.Focused("Other") {
			t.Fatal("Clear shortcut overwrote OnChange focus on Other")
		}

		h.MustClick("Reset shortcut")
		h.Frame()
		if !h.Focused("Other") {
			t.Fatal("Reset shortcut overwrote OnChange focus on Other")
		}

		state.Start()
		h.Frame()
		h.Key(cand.Modifiers, cand.Key)
		h.Frame()
		h.MustClick("Use anyway")
		h.Frame()
		if !h.Focused("Other") {
			t.Fatal("Use anyway overwrote OnChange focus on Other")
		}
	})
}

func TestStandaloneRecorderKeyboardActivation(t *testing.T) {
	var st shortcut.RecorderState
	h := testkit.New(t, func() {
		shortcut.Recorder(ui.NewSignal(shortcut.NewChord(ui.Ctrl, ui.KeyK)), &st, shortcut.RecorderOptions{Label: prop.Str("Palette"), Platform: shortcut.PlatformStandard})
	})
	h.SetLocale("en")
	h.MustFocus("Palette: Control + K")
	h.Key(0, ui.KeyEnter)
	if !st.Recording() {
		t.Fatal("Enter did not start recording")
	}
}

func TestConflictAtViewportEdgeKeepsDecisionVisible(t *testing.T) {
	var state shortcut.RecorderState
	value := ui.NewSignal(shortcut.NewChord(ui.Ctrl, ui.KeyF))
	candidate := shortcut.NewChord(ui.Ctrl, ui.KeyB)
	h := testkit.New(t, func() {
		o := shortcut.RecorderOptions{Label: prop.Str("Find"), Platform: shortcut.PlatformStandard, HideConflictBanner: true, Bindings: func() []shortcut.Binding {
			return []shortcut.Binding{{ID: "sidebar", Label: "Sidebar", Chord: candidate}}
		}}
		ui.ScrollView().Style(s.Size(s.Fill)).Children(func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(246), s.NoShrink(true)).Children(func() {
				ui.Box().Style(s.Height(164), s.NoShrink(true))
				shortcut.Recorder(value, &state, o)
				ui.Show(state.HasConflict, func() { shortcut.ConflictBanner(value, &state, o) })
			})
		})
	}, testkit.WithSize(560, 200), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustClick("Find: Control + F")
	h.Key(ui.Ctrl, ui.KeyB)
	h.SettleFrames(5)
	if !state.HasConflict() {
		t.Fatal("pending conflict vanished below the list")
	}
	if b := h.MustAccessNamed("Keep current").Bounds; b.H == 0 {
		t.Fatalf("decision clipped by the outer viewport: %+v", b)
	}
}
