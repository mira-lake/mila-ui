package imageviewer_test

import (
	"runtime"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func TestImageViewerToolbarHeldEnterDoesNotReverseAfterHandoff(t *testing.T) {
	var state imageviewer.State
	bmp := solidBitmap(2400, 1200)
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Item: "wide"},
		Image:  bmp,
		Title:  "Wide",
	})

	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	if !state.IsFitted() {
		t.Fatal("expected viewer to start fitted")
	}

	// Held Enter on Actual size hands focus to Fit to window; inherited repeats
	// must not flip the viewport back to fitted mode.
	h.MustFocus("Actual size")
	h.KeyPress(0, ui.KeyEnter)
	if state.IsFitted() || !h.Focused("Fit to window") {
		t.Fatalf("Actual size press did not switch and hand focus to Fit: fitted=%v focFit=%v", state.IsFitted(), h.Focused("Fit to window"))
	}
	for i := 1; i <= 2; i++ {
		h.KeyRepeat(0, ui.KeyEnter)
		h.Frame()
		if state.IsFitted() || state.EffectiveScale() != 1 {
			t.Fatalf("repeat #%d on Fit to window reversed Actual size: fitted=%v scale=%g", i, state.IsFitted(), state.EffectiveScale())
		}
	}
	h.KeyRelease(0, ui.KeyEnter)
	h.Frame()
	// A fresh Enter press on Fit to window still returns to fitted mode.
	h.Key(0, ui.KeyEnter)
	h.Frame()
	if !state.IsFitted() {
		t.Fatalf("fresh Enter on Fit to window did not fit: scale=%g", state.EffectiveScale())
	}

	// Held Enter on Zoom in continues zooming until max scale (8x), then hands
	// focus to Zoom out; inherited repeats must not zoom back down.
	h.MustFocus("Zoom in")
	h.KeyPress(0, ui.KeyEnter)
	for i := 0; i < 16 && state.EffectiveScale() < 8; i++ {
		h.KeyRepeat(0, ui.KeyEnter)
		h.Frame()
	}
	if state.EffectiveScale() != 8 {
		t.Fatalf("held Enter on Zoom in did not reach max scale 8x: got %g", state.EffectiveScale())
	}
	if !h.Focused("Zoom out") {
		t.Fatal("reaching max scale did not hand focus to Zoom out")
	}
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	h.Frame()
	if state.EffectiveScale() != 8 {
		t.Fatalf("inherited repeat on Zoom out zoomed back down from 8x to %g", state.EffectiveScale())
	}
	// A fresh Enter press on Zoom out zooms down normally.
	h.Key(0, ui.KeyEnter)
	h.Frame()
	if !(state.EffectiveScale() < 8) {
		t.Fatalf("fresh Enter on Zoom out did not zoom out from %g", state.EffectiveScale())
	}
}

func TestImageViewerActionsReflowPreservesFocusAndShortcuts(t *testing.T) {
	for _, mode := range []string{"narrow-and-widen", "host-blur", "unfocused", "inactive", "hidden"} {
		t.Run(mode, func(t *testing.T) {
			var state imageviewer.State
			var c *ui.Context
			bmp := solidBitmap(1600, 900)
			state.Open(imageviewer.Item{
				Origin: imageviewer.Origin{Item: "diagram"},
				Image:  bmp,
				Title:  "Diagram",
			})

			h := testkit.New(t, func() {
				c = ui.Current()
				imageviewer.Viewer(&state, imageviewer.Options{
					Actions: func() {
						button.Button(prop.Str("Download original"), button.Options{
							Style: button.Style{Variant: button.Quiet, Size: button.Small},
						})
					},
				})
			}, testkit.WithSize(900, 600), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(2)

			switch mode {
			case "unfocused":
				c.Blur()
				h.Frame()
				h.Resize(360, 600)
				h.SettleFrames(3)
				if ui.Untrack(c.FocusInOverlay) || ui.Untrack(c.Root().FocusWithin) {
					t.Fatal("reflow stole focus when viewer actions were unfocused")
				}
				return
			case "inactive":
				h.MustFocus("Download original")
				h.Frame()
				h.SetWindowActive(false)
				h.Resize(360, 600)
				h.SettleFrames(3)
				if h.Focused("Close image viewer") {
					t.Fatal("reflow moved focus while window was inactive")
				}
				return
			case "hidden":
				h.MustFocus("Download original")
				h.Frame()
				h.SetWindowHidden(true)
				h.Resize(360, 600)
				h.SettleFrames(3)
				if h.Focused("Close image viewer") {
					t.Fatal("reflow moved focus while window was hidden")
				}
				return
			case "host-blur":
				h.MustFocus("Download original")
				h.Frame()
				h.Resize(360, 600)
				ui.Flush()
				c.Blur()
				h.SettleFrames(3)
				if ui.Untrack(c.FocusInOverlay) || ui.Untrack(c.Root().FocusWithin) {
					t.Fatal("reflow handoff overrode host Blur")
				}
				return
			}

			// Normal inline -> stacked reflow with Download original focused.
			closeBefore := h.MustAccessByRole(ui.RoleButton, "Close image viewer").Bounds
			dlBefore := h.MustAccessByRole(ui.RoleButton, "Download original").Bounds
			if dlBefore.Y > closeBefore.Y+closeBefore.H {
				t.Fatalf("expected inline actions before resize: dl=%+v close=%+v", dlBefore, closeBefore)
			}
			h.MustFocus("Download original")
			h.Frame()
			h.Resize(360, 600)
			h.SettleFrames(3)
			closeAfter := h.MustAccessByRole(ui.RoleButton, "Close image viewer").Bounds
			dlAfter := h.MustAccessByRole(ui.RoleButton, "Download original").Bounds
			if dlAfter.Y < closeAfter.Y+closeAfter.H {
				t.Fatalf("expected stacked actions after narrow resize: dl=%+v close=%+v", dlAfter, closeAfter)
			}

			if !h.Focused("Close image viewer") && !h.Focused("Download original") {
				t.Fatal("inline->stacked actions reflow dropped focus out of viewer")
			}
			// Verify zoom shortcut continues working when focus fell back to close button.
			if h.Focused("Close image viewer") {
				before := state.EffectiveScale()
				h.Key(0, ui.KeyEqual)
				h.Frame()
				if !(state.EffectiveScale() > before) {
					t.Fatalf("zoom shortcut failed after inline->stacked reflow: scale %g -> %g", before, state.EffectiveScale())
				}
			}

			// Now focus Download original in stacked mode and widen back to inline.
			h.MustFocus("Download original")
			h.Frame()
			h.Resize(900, 600)
			h.SettleFrames(3)
			closeWide := h.MustAccessByRole(ui.RoleButton, "Close image viewer").Bounds
			dlWide := h.MustAccessByRole(ui.RoleButton, "Download original").Bounds
			if dlWide.Y > closeWide.Y+closeWide.H {
				t.Fatalf("expected inline actions after widening: dl=%+v close=%+v", dlWide, closeWide)
			}
			if !h.Focused("Close image viewer") && !h.Focused("Download original") {
				t.Fatal("stacked->inline actions reflow dropped focus out of viewer")
			}
		})
	}
}

func TestImageViewerCustomTriggerHeldEscapeIsolatedFromDialog(t *testing.T) {
	bmp := solidBitmap(120, 80)
	for _, persistent := range []bool{true, false} {
		name := "recreated-button"
		if persistent {
			name = "persistent-button"
		}
		t.Run(name, func(t *testing.T) {
			dialogOpen, remountGen := ui.NewSignal(true), ui.NewSignal(0)
			var state imageviewer.State
			var trig imageviewer.Trigger
			var parentRepeats, shortcutRepeats int
			openItem := func() {
				state.Open(imageviewer.Item{Origin: imageviewer.Origin{Item: "custom"}, Image: bmp, Title: "Custom", Trigger: &trig})
			}
			h := testkit.New(t, func() {
				ui.Shortcut(0, ui.KeyEscape, func() {
					if ui.Current().ShortcutRepeated() {
						shortcutRepeats++
					}
				})
				ui.Column().Children(func() {
					surface.Dialog(dialogOpen, surface.DialogOptions{Title: prop.Str("Inspector")}, func() {
						ui.Column().OnKey(func(k ui.KeyEvent) bool {
							if k.Key == ui.KeyEscape && k.Repeat {
								parentRepeats++
							}
							return false
						}).Children(func() {
							if persistent {
								btn := button.Button(prop.Str("Open photo"), button.Options{}).OnClick(openItem).AutoFocus()
								ui.DynamicOn(remountGen.Get, func(int) { trig.Bind(btn) })
							} else {
								ui.DynamicOn(remountGen.Get, func(int) {
									trig.Bind(button.Button(prop.Str("Open photo"), button.Options{}).OnClick(openItem).AutoFocus())
								})
							}
						})
						imageviewer.Viewer(&state, imageviewer.Options{})
					}, nil, nil)
				})
			}, testkit.WithSize(720, 520), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(2)

			for i := 1; i <= 5; i++ {
				remountGen.Set(i)
				h.Frame()
				if !trig.Valid() {
					t.Fatalf("remount %d lost trigger validity", i)
				}
			}
			if !h.Focused("Open photo") {
				t.Fatal("expected focus on custom trigger button")
			}
			h.Key(0, ui.KeyEnter)
			h.SettleFrames(2)
			if !state.IsOpen() {
				t.Fatal("Enter on custom trigger did not open viewer")
			}
			h.KeyPress(0, ui.KeyEscape)
			h.Advance(250 * time.Millisecond)
			h.KeyRepeat(0, ui.KeyEscape)
			h.KeyRepeat(0, ui.KeyEscape)
			h.KeyRelease(0, ui.KeyEscape)
			h.Frame()
			if state.IsOpen() || !dialogOpen.Peek() || !h.Focused("Open photo") {
				t.Fatalf("after held Escape: open=%v dialog=%v foc=%v", state.IsOpen(), dialogOpen.Peek(), h.Focused("Open photo"))
			}
			if parentRepeats != 0 || shortcutRepeats != 0 {
				t.Fatalf("dismissal Escape repeats leaked: parent=%d shortcut=%d", parentRepeats, shortcutRepeats)
			}
			h.Key(0, ui.KeyEscape)
			h.Frame()
			if dialogOpen.Peek() {
				t.Fatal("fresh Escape press did not close outer surface.Dialog")
			}
		})
	}
}

func TestImageViewerFlightCleanupStopsAnimationsOnUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	var state imageviewer.State
	bmp := solidBitmap(600, 400)
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Item: "anim"},
		Image:  bmp,
		Title:  "Animated",
	})

	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			ui.Show(mounted.Get, func() {
				imageviewer.Viewer(&state, imageviewer.Options{})
			})
		})
	}, testkit.WithSize(720, 520), testkit.WithReduceMotion(false))
	h.SetLocale("en")
	h.Frame()
	h.Advance(16 * time.Millisecond)

	// Unmount mid-flight and confirm zero animations or frame requests remain.
	mounted.Set(false)
	h.Frame()
	h.Frame()
	if h.Animating() || h.FrameRequested() {
		t.Fatalf("unmounting Viewer mid-flight left active animations or frame requests: anim=%v req=%v", h.Animating(), h.FrameRequested())
	}
}

func TestImageViewerEscapeIsolationAcrossRebindAndSourceSwitch(t *testing.T) {
	bmpA := solidBitmap(120, 80)
	bmpB := solidBitmap(140, 90)

	for _, mode := range []string{
		"dynamic-thumb-trigger-swap",
		"thumb-open-unmounted-target",
		"thumb-open-disabled-target",
		"custom-trigger-open-unmounted-target",
		"custom-trigger-rebound-while-open",
	} {
		t.Run(mode, func(t *testing.T) {
			dialogOpen := ui.NewSignal(true)
			var state imageviewer.State
			var trigA, trigB, trigAlt imageviewer.Trigger
			itemSig := ui.NewSignal(imageviewer.Item{
				Origin:  imageviewer.Origin{Item: "a"},
				Image:   bmpA,
				Title:   "Alpha",
				Trigger: &trigA,
			})
			rebindAlt := ui.NewSignal(false)

			h := testkit.New(t, func() {
				surface.Dialog(dialogOpen, surface.DialogOptions{Title: prop.Str("Inspector")}, func() {
					switch mode {
					case "dynamic-thumb-trigger-swap", "thumb-open-unmounted-target", "thumb-open-disabled-target":
						imageviewer.Thumbnail(&state, itemSig.Get, imageviewer.ThumbnailOptions{
							Width:  80,
							Height: 60,
							Label:  prop.Str("Preview"),
						}).AutoFocus()
						if mode == "thumb-open-disabled-target" {
							disabledBtn := button.Button(prop.Str("Target B"), button.Options{}).Disabled(true)
							trigB.Bind(disabledBtn)
						}
					default:
						btn := button.Button(prop.Str("Preview"), button.Options{}).OnClick(func() {
							state.Open(imageviewer.Item{Origin: imageviewer.Origin{Item: "a"}, Image: bmpA, Title: "Alpha", Trigger: &trigA})
						}).AutoFocus()
						other := button.Button(prop.Str("Other"), button.Options{})
						ui.DynamicOn(rebindAlt.Get, func(alt bool) {
							if alt {
								trigA.Bind(other)
							} else {
								trigA.Bind(btn)
							}
						})
					}
					imageviewer.Viewer(&state, imageviewer.Options{})
				}, nil, nil)
			}, testkit.WithSize(720, 520), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(2)

			if !h.Focused("Preview") {
				t.Fatal("expected initial focus on Preview")
			}
			h.Key(0, ui.KeyEnter)
			h.SettleFrames(2)
			if !state.IsOpen() {
				t.Fatal("Enter did not open viewer")
			}

			switch mode {
			case "dynamic-thumb-trigger-swap":
				itemSig.Set(imageviewer.Item{
					Origin:  imageviewer.Origin{Item: "b"},
					Image:   bmpB,
					Title:   "Beta",
					Trigger: &trigAlt,
				})
			case "thumb-open-unmounted-target", "thumb-open-disabled-target", "custom-trigger-open-unmounted-target":
				state.Open(imageviewer.Item{
					Origin:  imageviewer.Origin{Item: "b"},
					Image:   bmpB,
					Title:   "Beta",
					Trigger: &trigB,
				})
			case "custom-trigger-rebound-while-open":
				rebindAlt.Set(true)
				h.Frame()
				state.Open(imageviewer.Item{
					Origin:  imageviewer.Origin{Item: "b"},
					Image:   bmpB,
					Title:   "Beta",
					Trigger: &trigB,
				})
			}
			h.SettleFrames(2)

			h.KeyPress(0, ui.KeyEscape)
			h.Advance(250 * time.Millisecond)
			if state.IsOpen() || !dialogOpen.Peek() || !h.Focused("Preview") {
				t.Fatalf("after Escape press: open=%v dialog=%v focused=%v", state.IsOpen(), dialogOpen.Peek(), h.Focused("Preview"))
			}
			h.KeyRepeat(0, ui.KeyEscape)
			h.KeyRelease(0, ui.KeyEscape)
			h.Frame()

			if !dialogOpen.Peek() {
				t.Fatalf("%s: held Escape repeat leaked and closed outer surface.Dialog", mode)
			}
			if !h.Focused("Preview") {
				t.Fatalf("%s: focus did not remain on Preview", mode)
			}

			// Fresh Escape after release closes the outer dialog.
			h.Key(0, ui.KeyEscape)
			h.Frame()
			if dialogOpen.Peek() {
				t.Fatalf("%s: fresh Escape did not close outer surface.Dialog", mode)
			}
		})
	}
}

func TestImageViewerTriggerSameElementCrossOwnerRebindKeepsEscapeListener(t *testing.T) {
	dialogOpen := ui.NewSignal(true)
	innerBind := ui.NewSignal(true)
	var state imageviewer.State
	var trig imageviewer.Trigger
	bmp := solidBitmap(120, 80)

	h := testkit.New(t, func() {
		surface.Dialog(dialogOpen, surface.DialogOptions{Title: prop.Str("Inspector")}, func() {
			btn := button.Button(prop.Str("Open photo"), button.Options{}).OnClick(func() {
				state.Open(imageviewer.Item{
					Origin:  imageviewer.Origin{Item: "same-el"},
					Image:   bmp,
					Title:   "Photo",
					Trigger: &trig,
				})
			}).AutoFocus()
			// Parent scope binds btn first.
			trig.Bind(btn)
			// Inner dynamic scope rebinds the same btn, then unmounts.
			ui.DynamicOn(innerBind.Get, func(on bool) {
				if on {
					trig.Bind(btn)
				}
			})
			imageviewer.Viewer(&state, imageviewer.Options{})
		}, nil, nil)
	}, testkit.WithSize(720, 520), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	// Unmount inner branch; parent binding must keep trig valid AND keep its Escape listener alive.
	innerBind.Set(false)
	h.Frame()
	if !trig.Valid() {
		t.Fatal("trigger lost validity after inner branch unmounted")
	}

	h.Key(0, ui.KeyEnter)
	h.SettleFrames(2)
	if !state.IsOpen() {
		t.Fatal("Enter did not open viewer")
	}

	h.KeyPress(0, ui.KeyEscape)
	h.Advance(250 * time.Millisecond)
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	h.Frame()

	if state.IsOpen() || !dialogOpen.Peek() || !h.Focused("Open photo") {
		t.Fatalf("after held Escape: open=%v dialog=%v focused=%v", state.IsOpen(), dialogOpen.Peek(), h.Focused("Open photo"))
	}

	h.Key(0, ui.KeyEscape)
	h.Frame()
	if dialogOpen.Peek() {
		t.Fatal("fresh Escape did not close outer surface.Dialog")
	}
}

func TestImageViewerTriggerRemountDoesNotGrowKeyHandlerStack(t *testing.T) {
	remountGen := ui.NewSignal(0)
	var trig imageviewer.Trigger
	var depths []int

	h := testkit.New(t, func() {
		btn := button.Button(prop.Str("Probe"), button.Options{}).AutoFocus()
		btn.OnKey(func(ui.KeyEvent) bool {
			var pcs [64]uintptr
			depths = append(depths, runtime.Callers(1, pcs[:]))
			return false
		})
		ui.DynamicOn(remountGen.Get, func(int) {
			trig.Bind(btn)
		})
	}, testkit.WithSize(400, 240), testkit.WithReduceMotion(true))
	h.Frame()

	h.Key(0, ui.KeyEscape)
	for i := 1; i <= 100; i++ {
		remountGen.Set(i)
		h.Frame()
	}
	h.Key(0, ui.KeyEscape)

	if len(depths) != 2 {
		t.Fatalf("expected 2 key depth samples, got %d", len(depths))
	}
	if depths[1] != depths[0] {
		t.Fatalf("OnKey stack depth grew across 100 remounts: %d -> %d", depths[0], depths[1])
	}
}

func TestImageViewerHeldEscapeSurvivesTriggerRebindReleaseReopenAndUnmount(t *testing.T) {
	bmpA := solidBitmap(120, 80)
	bmpB := solidBitmap(140, 90)

	t.Run("rebind-or-release-during-held-escape", func(t *testing.T) {
		for _, action := range []string{"rebind", "release"} {
			t.Run(action, func(t *testing.T) {
				dialogOpen := ui.NewSignal(true)
				rebindAlt := ui.NewSignal(false)
				var state imageviewer.State
				var trigA imageviewer.Trigger

				h := testkit.New(t, func() {
					surface.Dialog(dialogOpen, surface.DialogOptions{Title: prop.Str("Inspector")}, func() {
						btn := button.Button(prop.Str("Preview"), button.Options{}).OnClick(func() {
							state.Open(imageviewer.Item{Origin: imageviewer.Origin{Item: "a"}, Image: bmpA, Title: "Alpha", Trigger: &trigA})
						}).AutoFocus()
						other := button.Button(prop.Str("Other"), button.Options{})
						ui.DynamicOn(rebindAlt.Get, func(alt bool) {
							if alt {
								trigA.Bind(other)
							} else {
								trigA.Bind(btn)
							}
						})
						imageviewer.Viewer(&state, imageviewer.Options{})
					}, nil, nil)
				}, testkit.WithSize(720, 520), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.SettleFrames(2)

				h.Key(0, ui.KeyEnter)
				h.SettleFrames(2)
				if !state.IsOpen() {
					t.Fatal("Enter did not open viewer")
				}

				h.KeyPress(0, ui.KeyEscape)
				h.Advance(250 * time.Millisecond)
				if state.IsOpen() || !dialogOpen.Peek() || !h.Focused("Preview") {
					t.Fatalf("after Escape press: open=%v dialog=%v focused=%v", state.IsOpen(), dialogOpen.Peek(), h.Focused("Preview"))
				}

				if action == "rebind" {
					rebindAlt.Set(true)
				} else {
					trigA.Release()
				}
				h.Frame()

				h.KeyRepeat(0, ui.KeyEscape)
				h.KeyRelease(0, ui.KeyEscape)
				h.Frame()
				if !dialogOpen.Peek() {
					t.Fatalf("%s during held Escape allowed KeyRepeat to close outer surface.Dialog", action)
				}

				h.Key(0, ui.KeyEscape)
				h.Frame()
				if dialogOpen.Peek() {
					t.Fatalf("%s: fresh Escape after release did not close outer surface.Dialog", action)
				}
			})
		}
	})

	t.Run("reopen-during-hold-then-second-held-escape", func(t *testing.T) {
		dialogOpen := ui.NewSignal(true)
		rebindAlt := ui.NewSignal(false)
		var state imageviewer.State
		var trigA, trigB imageviewer.Trigger

		h := testkit.New(t, func() {
			surface.Dialog(dialogOpen, surface.DialogOptions{Title: prop.Str("Inspector")}, func() {
				btn := button.Button(prop.Str("Preview"), button.Options{}).OnClick(func() {
					state.Open(imageviewer.Item{Origin: imageviewer.Origin{Item: "a"}, Image: bmpA, Title: "Alpha", Trigger: &trigA})
				}).AutoFocus()
				other := button.Button(prop.Str("Other"), button.Options{})
				ui.DynamicOn(rebindAlt.Get, func(alt bool) {
					if alt {
						trigA.Bind(other)
					} else {
						trigA.Bind(btn)
					}
				})
				imageviewer.Viewer(&state, imageviewer.Options{})
			}, nil, nil)
		}, testkit.WithSize(720, 520), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(2)

		h.Key(0, ui.KeyEnter)
		h.SettleFrames(2)
		rebindAlt.Set(true)
		h.Frame()
		state.Open(imageviewer.Item{Origin: imageviewer.Origin{Item: "b"}, Image: bmpB, Title: "Beta", Trigger: &trigB})
		h.SettleFrames(2)

		// First Escape closes viewer; reopen while Escape is still held.
		h.KeyPress(0, ui.KeyEscape)
		h.Advance(250 * time.Millisecond)
		if state.IsOpen() || !dialogOpen.Peek() || !h.Focused("Preview") {
			t.Fatalf("first Escape: open=%v dialog=%v focused=%v", state.IsOpen(), dialogOpen.Peek(), h.Focused("Preview"))
		}
		state.Open(imageviewer.Item{Origin: imageviewer.Origin{Item: "b"}, Image: bmpB, Title: "Beta", Trigger: &trigB})
		h.SettleFrames(2)
		h.KeyRepeat(0, ui.KeyEscape)
		h.KeyRelease(0, ui.KeyEscape)
		h.Frame()
		if !state.IsOpen() || !dialogOpen.Peek() {
			t.Fatalf("reopened viewer did not stay open through held repeat and release: open=%v dialog=%v", state.IsOpen(), dialogOpen.Peek())
		}

		// Second fresh Escape closes reopened viewer and must isolate repeats.
		h.KeyPress(0, ui.KeyEscape)
		h.Advance(250 * time.Millisecond)
		if state.IsOpen() || !dialogOpen.Peek() || !h.Focused("Preview") {
			t.Fatalf("second Escape press: open=%v dialog=%v focused=%v", state.IsOpen(), dialogOpen.Peek(), h.Focused("Preview"))
		}
		h.KeyRepeat(0, ui.KeyEscape)
		h.KeyRelease(0, ui.KeyEscape)
		h.Frame()
		if !dialogOpen.Peek() {
			t.Fatal("second held Escape repeat leaked and closed outer surface.Dialog")
		}

		h.Key(0, ui.KeyEscape)
		h.Frame()
		if dialogOpen.Peek() {
			t.Fatal("fresh Escape after second release did not close outer surface.Dialog")
		}
	})

	t.Run("same-click-open-rebind-open-before-paint", func(t *testing.T) {
		dialogOpen := ui.NewSignal(true)
		rebindAlt := ui.NewSignal(false)
		var state imageviewer.State
		var trigA, trigB imageviewer.Trigger

		h := testkit.New(t, func() {
			surface.Dialog(dialogOpen, surface.DialogOptions{Title: prop.Str("Inspector")}, func() {
				btn := button.Button(prop.Str("Preview"), button.Options{}).OnClick(func() {
					state.Open(imageviewer.Item{Origin: imageviewer.Origin{Item: "a"}, Image: bmpA, Title: "Alpha", Trigger: &trigA})
					rebindAlt.Set(true)
					state.Open(imageviewer.Item{
						Origin:  imageviewer.Origin{Item: "b"},
						Image:   bmpB,
						Title:   "Beta",
						Trigger: &trigB,
					})
				}).AutoFocus()
				other := button.Button(prop.Str("Other"), button.Options{})
				ui.DynamicOn(rebindAlt.Get, func(alt bool) {
					if alt {
						trigA.Bind(other)
					} else {
						trigA.Bind(btn)
					}
				})
				imageviewer.Viewer(&state, imageviewer.Options{})
			}, nil, nil)
		}, testkit.WithSize(720, 520), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(2)

		h.Key(0, ui.KeyEnter)
		h.SettleFrames(2)
		if !state.IsOpen() {
			t.Fatal("Enter did not open viewer")
		}

		h.KeyPress(0, ui.KeyEscape)
		h.Advance(250 * time.Millisecond)
		h.KeyRepeat(0, ui.KeyEscape)
		h.KeyRelease(0, ui.KeyEscape)
		h.Frame()
		if state.IsOpen() || !dialogOpen.Peek() {
			t.Fatalf("same-click open/rebind/open leaked held Escape: open=%v dialog=%v", state.IsOpen(), dialogOpen.Peek())
		}

		h.Key(0, ui.KeyEscape)
		h.Frame()
		if dialogOpen.Peek() {
			t.Fatal("fresh Escape after release did not close outer surface.Dialog")
		}
	})

	t.Run("unmount-preview-before-or-after-escape", func(t *testing.T) {
		for _, timing := range []string{"before-escape", "after-escape-before-repeat"} {
			t.Run(timing, func(t *testing.T) {
				dialogOpen := ui.NewSignal(true)
				showPreview := ui.NewSignal(true)
				rebindAlt := ui.NewSignal(false)
				var state imageviewer.State
				var trigA, trigB imageviewer.Trigger

				h := testkit.New(t, func() {
					surface.Dialog(dialogOpen, surface.DialogOptions{Title: prop.Str("Inspector")}, func() {
						other := button.Button(prop.Str("Other"), button.Options{})
						ui.Show(showPreview.Get, func() {
							btn := button.Button(prop.Str("Preview"), button.Options{}).OnClick(func() {
								state.Open(imageviewer.Item{
									Origin:  imageviewer.Origin{Item: "a"},
									Image:   bmpA,
									Title:   "Alpha",
									Trigger: &trigA,
								})
							}).AutoFocus()
							ui.DynamicOn(rebindAlt.Get, func(alt bool) {
								if alt {
									trigA.Bind(other)
								} else {
									trigA.Bind(btn)
								}
							})
						})
						imageviewer.Viewer(&state, imageviewer.Options{})
					}, nil, nil)
				}, testkit.WithSize(720, 520), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.SettleFrames(2)

				h.Key(0, ui.KeyEnter)
				h.SettleFrames(2)
				rebindAlt.Set(true)
				h.Frame()
				state.Open(imageviewer.Item{
					Origin:  imageviewer.Origin{Item: "b"},
					Image:   bmpB,
					Title:   "Beta",
					Trigger: &trigB,
				})
				h.SettleFrames(2)

				if timing == "before-escape" {
					showPreview.Set(false)
					h.Frame()
				}

				h.KeyPress(0, ui.KeyEscape)
				h.Advance(250 * time.Millisecond)
				if state.IsOpen() || !dialogOpen.Peek() {
					t.Fatalf("%s: after Escape press open=%v dialog=%v", timing, state.IsOpen(), dialogOpen.Peek())
				}

				if timing == "after-escape-before-repeat" {
					showPreview.Set(false)
					h.Frame()
				}

				h.KeyRepeat(0, ui.KeyEscape)
				h.KeyRelease(0, ui.KeyEscape)
				h.SettleFrames(2)
				if !dialogOpen.Peek() {
					t.Fatalf("%s: held Escape repeat after Preview unmount closed outer surface.Dialog", timing)
				}
				if h.FrameRequested() {
					t.Fatalf("%s: lingering frame request after Escape release", timing)
				}

				h.Key(0, ui.KeyEscape)
				h.Frame()
				if dialogOpen.Peek() {
					t.Fatalf("%s: fresh Escape after release did not close outer surface.Dialog", timing)
				}
			})
		}
	})
}

func TestImageViewerTriggerRepeatedSameOwnerBindStaysConstant(t *testing.T) {
	dialogOpen := ui.NewSignal(true)
	innerBind := ui.NewSignal(true)
	var state imageviewer.State
	var trig imageviewer.Trigger
	var keyCalls int
	bmp := solidBitmap(120, 80)

	h := testkit.New(t, func() {
		surface.Dialog(dialogOpen, surface.DialogOptions{Title: prop.Str("Inspector")}, func() {
			btn := button.Button(prop.Str("Open photo"), button.Options{}).OnClick(func() {
				state.Open(imageviewer.Item{
					Origin:  imageviewer.Origin{Item: "repeat-bind"},
					Image:   bmp,
					Title:   "Photo",
					Trigger: &trig,
				})
			}).AutoFocus()
			btn.OnKey(func(k ui.KeyEvent) bool {
				if k.Key == ui.KeyA {
					keyCalls++
				}
				return false
			})
			for range 100 {
				trig.Bind(btn)
			}
			ui.DynamicOn(innerBind.Get, func(on bool) {
				if on {
					trig.Bind(btn)
				}
			})
			imageviewer.Viewer(&state, imageviewer.Options{})
		}, nil, nil)
	}, testkit.WithSize(720, 520), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	innerBind.Set(false)
	h.Frame()
	if !trig.Valid() {
		t.Fatal("trigger lost validity after inner branch unmounted")
	}

	h.Key(0, ui.KeyA)
	if keyCalls != 1 {
		t.Fatalf("expected 1 host key dispatch, got %d", keyCalls)
	}

	h.Key(0, ui.KeyEnter)
	h.SettleFrames(2)
	h.KeyPress(0, ui.KeyEscape)
	h.Advance(250 * time.Millisecond)
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	h.Frame()
	if state.IsOpen() || !dialogOpen.Peek() || !h.Focused("Open photo") {
		t.Fatalf("after held Escape: open=%v dialog=%v focused=%v", state.IsOpen(), dialogOpen.Peek(), h.Focused("Open photo"))
	}

	h.Key(0, ui.KeyEscape)
	h.Frame()
	if dialogOpen.Peek() {
		t.Fatal("fresh Escape did not close outer surface.Dialog")
	}
}

func TestImageViewerParentOnKeyAndReentrantOpenOnFocusReturn(t *testing.T) {
	bmpA, bmpB := solidBitmap(120, 80), solidBitmap(140, 90)
	for _, action := range []string{"unchanged", "rebind", "release", "unmounted-target", "same-click-unmounted", "same-click-rebind-unmounted"} {
		t.Run("parent-onkey-"+action, func(t *testing.T) {
			outerOpen, rebindAlt := ui.NewSignal(true), ui.NewSignal(false)
			var state imageviewer.State
			var trig, trigB imageviewer.Trigger
			h := testkit.New(t, func() {
				ui.Show(outerOpen.Get, func() {
					ui.Column().OnKey(func(k ui.KeyEvent) bool {
						if k.Key == ui.KeyEscape && k.Mods == 0 {
							outerOpen.Set(false)
							return true
						}
						return false
					}).Children(func() {
						btn := button.Button(prop.Str("Preview"), button.Options{}).OnClick(func() {
							state.Open(imageviewer.Item{Origin: imageviewer.Origin{Item: "a"}, Image: bmpA, Trigger: &trig})
							if action == "same-click-rebind-unmounted" {
								rebindAlt.Set(true)
							}
							if action == "same-click-unmounted" || action == "same-click-rebind-unmounted" {
								state.Open(imageviewer.Item{Origin: imageviewer.Origin{Item: "b"}, Image: bmpB, Trigger: &trigB})
							}
						}).AutoFocus()
						other := button.Button(prop.Str("Other"), button.Options{})
						ui.DynamicOn(rebindAlt.Get, func(alt bool) {
							if alt {
								trig.Bind(other)
							} else {
								trig.Bind(btn)
							}
						})
						imageviewer.Viewer(&state, imageviewer.Options{})
					})
				})
			}, testkit.WithSize(720, 520), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(2)
			h.Key(0, ui.KeyEnter)
			h.SettleFrames(2)
			if action == "unmounted-target" {
				state.Open(imageviewer.Item{Origin: imageviewer.Origin{Item: "b"}, Image: bmpB, Trigger: &trigB})
				h.SettleFrames(2)
			}
			h.KeyPress(0, ui.KeyEscape)
			h.Advance(250 * time.Millisecond)
			if state.IsOpen() || !outerOpen.Peek() || !h.Focused("Preview") {
				t.Fatalf("after Escape press: open=%v outer=%v foc=%v", state.IsOpen(), outerOpen.Peek(), h.Focused("Preview"))
			}
			switch action {
			case "rebind":
				rebindAlt.Set(true)
			case "release":
				trig.Release()
			}
			h.Frame()
			h.KeyRepeat(0, ui.KeyEscape)
			h.KeyRelease(0, ui.KeyEscape)
			h.Frame()
			if !outerOpen.Peek() {
				t.Fatalf("%s: Escape repeat bubbled to parent OnKey and closed outer container", action)
			}
			h.Key(0, ui.KeyEscape)
			h.Frame()
			if outerOpen.Peek() {
				t.Fatalf("%s: fresh Escape did not reach parent OnKey", action)
			}
		})
	}
	for _, dismissFirst := range []bool{false, true} {
		name := "reentrant-open"
		if dismissFirst {
			name = "reentrant-dismiss-then-open"
		}
		t.Run(name, func(t *testing.T) {
			var state imageviewer.State
			var trig imageviewer.Trigger
			reopened := false
			h := testkit.New(t, func() {
				btn := button.Button(prop.Str("Preview"), button.Options{}).OnClick(func() {
					state.Open(imageviewer.Item{Origin: imageviewer.Origin{Item: "a"}, Image: bmpA, Title: "Alpha", Trigger: &trig})
				}).OnFocus(func(on bool) {
					if on && !reopened && state.IsOpen() {
						reopened = true
						if dismissFirst {
							state.Dismiss()
						}
						state.Open(imageviewer.Item{Origin: imageviewer.Origin{Item: "b"}, Image: bmpB, Title: "Beta"})
					}
				}).AutoFocus()
				trig.Bind(btn)
				imageviewer.Viewer(&state, imageviewer.Options{})
			}, testkit.WithSize(720, 520), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(2)
			h.Key(0, ui.KeyEnter)
			h.SettleFrames(2)
			h.KeyPress(0, ui.KeyEscape)
			h.SettleFrames(3)
			if !reopened || !state.IsOpen() || state.Current().Title != "Beta" {
				t.Fatalf("reentrant open failed: reopened=%v open=%v title=%q", reopened, state.IsOpen(), state.Current().Title)
			}
			h.KeyRepeat(0, ui.KeyEscape)
			h.KeyRelease(0, ui.KeyEscape)
			h.Frame()
			if !state.IsOpen() || state.Current().Title != "Beta" {
				t.Fatal("held Escape repeat closed reentrant Beta")
			}
			h.Key(0, ui.KeyEscape)
			h.Frame()
			if state.IsOpen() {
				t.Fatal("second fresh Escape did not close reentrant Beta")
			}
		})
	}
}
