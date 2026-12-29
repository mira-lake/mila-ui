package compare_test

import (
	"image"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/compare"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func beforePixelWidth(img *image.RGBA, beforeCol color.RGBA, y int) int {
	n := 0
	for x := 0; x < img.Bounds().Dx(); x++ {
		if colorNear(img.RGBAAt(x, y), beforeCol, 6) {
			n++
		}
	}
	return n
}

func TestCompareHandleOnlyHiddenPaneExitFocusAndTransfer(t *testing.T) {
	pos := ui.NewSignal(0.5)
	beforeLeftClicks, beforeRightClicks := 0, 0
	afterLeftClicks, afterRightClicks := 0, 0
	checkVal := ui.NewSignal(false)

	h := testkit.New(t, func() {
		compare.Compare(pos, compare.Options{
			Label:        prop.Str("Split"),
			Interaction:  compare.HandleOnly,
			DisableFlick: true,
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill)).Children(func() {
				button.Button("Before Left", button.Options{}).OnClick(func() { beforeLeftClicks++ }).
					Style(s.Position(s.Absolute), s.Left(20), s.Top(20), s.Size(120, 36))
				button.Button("Before Right", button.Options{}).OnClick(func() { beforeRightClicks++ }).
					Style(s.Position(s.Absolute), s.Left(260), s.Top(20), s.Size(120, 36))
				checkbox.Checkbox(checkVal, checkbox.Options{Label: prop.Str("Before Check")}).
					Style(s.Position(s.Absolute), s.Left(260), s.Top(70), s.Size(120, 32))
			})
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill)).Children(func() {
				button.Button("After Left", button.Options{}).OnClick(func() { afterLeftClicks++ }).
					Style(s.Position(s.Absolute), s.Left(20), s.Top(120), s.Size(120, 36))
				button.Button("After Right", button.Options{}).OnClick(func() { afterRightClicks++ }).
					Style(s.Position(s.Absolute), s.Left(260), s.Top(120), s.Size(120, 36))
			})
		}).Style(s.Size(400, 200))
	}, testkit.WithSize(400, 200), testkit.WithReduceMotion(true))

	// Fully occlude Before side (pos=0.0) while Before Left holds focus: focus must transfer to rail.
	h.MustFocus("Before Left")
	if !h.Focused("Before Left") {
		t.Fatal("Before Left could not take focus at 0.5")
	}
	pos.Set(0.0)
	h.Frame()
	if h.Focused("Before Left") {
		t.Fatal("Before Left retained focus after Before layer became invisible")
	}
	if !h.Focused("Split") {
		t.Fatal("focus did not transfer to divider rail when Before layer became invisible")
	}
	// The rail is private, so check what FocusVisible paints on the edge tab.
	if h.CountColorIn(ui.Rect{W: 24, Y: 60, H: 80}, h.Tokens().Peek().Focus.Ring, 8) == 0 {
		t.Fatal("focus transfer did not paint the keyboard focus ring")
	}
	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeySpace)
	for _, mods := range []ui.Modifiers{0, ui.Shift} {
		for range 5 {
			h.Key(mods, ui.KeyTab)
			if h.Focused("Before Right") || h.Focused("Before Left") || h.Focused("Before Check") {
				t.Fatal("hidden pane took Tab focus")
			}
		}
	}
	if beforeLeftClicks != 0 || beforeRightClicks != 0 || afterLeftClicks != 0 || afterRightClicks != 0 || checkVal.Peek() {
		t.Fatalf("unexpected activations after transfer: bl=%d br=%d al=%d ar=%d check=%v",
			beforeLeftClicks, beforeRightClicks, afterLeftClicks, afterRightClicks, checkVal.Peek())
	}
}

func TestCompareHandleOnlyHiddenPaneRTLAndEdgeHide(t *testing.T) {
	pos := ui.NewSignal(0.25)
	beforeRightClicks := 0
	afterLeftClicks := 0

	h := testkit.New(t, func() {
		compare.Compare(pos, compare.Options{
			Label:        prop.Str("RTL Split"),
			Interaction:  compare.HandleOnly,
			Edge:         compare.EdgeHide,
			DisableFlick: true,
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill)).Children(func() {
				button.Button("Before Left", button.Options{}).
					Style(s.Position(s.Absolute), s.Left(10), s.Top(20), s.Size(80, 36))
				button.Button("Before Right", button.Options{}).OnClick(func() { beforeRightClicks++ }).
					Style(s.Position(s.Absolute), s.Left(310), s.Top(20), s.Size(80, 36))
			})
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill)).Children(func() {
				button.Button("After Left", button.Options{}).OnClick(func() { afterLeftClicks++ }).
					Style(s.Position(s.Absolute), s.Left(10), s.Top(90), s.Size(80, 36))
				button.Button("After Right", button.Options{}).
					Style(s.Position(s.Absolute), s.Left(310), s.Top(90), s.Size(80, 36))
			})
		}).Style(s.Size(400, 180))
	}, testkit.WithSize(400, 180), testkit.WithReduceMotion(true))
	h.SetDirection(ui.RightToLeft)
	h.Frame()

	h.MustFocus("Before Right")
	h.Key(0, ui.KeyEnter)
	if beforeRightClicks != 1 {
		t.Fatalf("visible RTL Before Right clicks=%d, want 1", beforeRightClicks)
	}

	// Move to exact edge 0 where Before is invisible and EdgeHide hides the rail.
	pos.Set(0)
	h.Frame()
	if h.Focused("Before Right") || h.Focused("RTL Split") {
		t.Fatalf("focus stayed on occluded control or hidden rail: beforeRight=%v rail=%v",
			h.Focused("Before Right"), h.Focused("RTL Split"))
	}
	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeySpace)
	if beforeRightClicks != 1 || afterLeftClicks != 0 {
		t.Fatalf("occluded RTL activation after EdgeHide: beforeRight=%d afterLeft=%d", beforeRightClicks, afterLeftClicks)
	}
}

func TestWipeMidSweepAllowsVisibleActions(t *testing.T) {
	active := ui.NewSignal(compare.Before)
	beforeClicks, afterClicks := 0, 0

	h := testkit.New(t, func() {
		compare.Wipe(active.Get, compare.WipeOptions{
			Duration: 300 * time.Millisecond,
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill)).Children(func() {
				ui.Button("Before Action").OnClick(func() { beforeClicks++ }).
					Style(s.Position(s.Absolute), s.Left(2), s.Top(20), s.Size(120, 36))
			})
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill)).Children(func() {
				ui.Button("After Action").OnClick(func() { afterClicks++ }).
					Style(s.Position(s.Absolute), s.Left(278), s.Top(20), s.Size(120, 36))
			})
		}).Style(s.Size(400, 160))
	}, testkit.WithSize(400, 160))

	h.MustFocus("Before Action")
	h.Key(0, ui.KeyEnter)
	if beforeClicks != 1 {
		t.Fatalf("initial Before Action Enter clicks = %d, want 1", beforeClicks)
	}

	active.Set(compare.After)
	h.Frame()
	h.Advance(60 * time.Millisecond)
	h.ClickAt(pt(10, 40))
	h.ClickAt(pt(390, 40))
	if beforeClicks != 2 || afterClicks != 1 {
		t.Fatalf("visible sweep clicks before=%d after=%d", beforeClicks, afterClicks)
	}
	h.SettleMotion(2 * time.Second)
	h.MustFocus("After Action")
	h.Key(0, ui.KeyEnter)
	if afterClicks != 2 {
		t.Fatalf("after clicks=%d", afterClicks)
	}
}

func TestCompareLongCornerLabelTruncatedAndBounded(t *testing.T) {
	pos := ui.NewSignal(0.5)
	longASCII := strings.Repeat("segment/", 2250) // 18,000 bytes
	longUnicode := strings.Repeat("甲乙丙丁é\u0301😀", 400)
	beforeText := ui.NewSignal(longASCII)
	afterText := ui.NewSignal(longUnicode)

	h := testkit.New(t, func() {
		compare.Compare(pos, compare.Options{
			Label:       prop.Str("Long labels"),
			BeforeLabel: beforeText.Get,
			AfterLabel:  afterText.Get,
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(20, 100, 200)))
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(200, 100, 20)))
		}).Style(s.Size(400, 160))
	}, testkit.WithSize(400, 160), testkit.WithReduceMotion(true))

	// Displayed pill text must be bounded and never retain the raw 18,000-byte string.
	for _, txt := range h.Texts() {
		if len(txt) > 512 {
			t.Fatalf("corner badge handed unbounded text of %d bytes to text layout", len(txt))
		}
	}
}

func TestWipeDisableReenableFrameContinuity(t *testing.T) {
	beforeCol := color.RGBA{20, 100, 200, 255}
	afterCol := color.RGBA{200, 120, 30, 255}

	t.Run("mid-flight-disable-then-reenable-same-target-no-flashback", func(t *testing.T) {
		active := ui.NewSignal(compare.Before)
		disabled := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Box().Style(s.Size(400, 160)).Disabled(disabled).DimDisabled(false).Children(func() {
				compare.Wipe(active.Get, compare.WipeOptions{
					Duration: 260 * time.Millisecond,
				}, func() {
					ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(beforeCol.R, beforeCol.G, beforeCol.B)))
				}, func() {
					ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(afterCol.R, afterCol.G, afterCol.B)))
				}).Style(s.Size(s.Fill, s.Fill))
			})
		}, testkit.WithSize(400, 160))

		// Start Before -> After sweep and stop mid-flight.
		active.Set(compare.After)
		h.Frame()
		h.Advance(80 * time.Millisecond)
		midW := beforePixelWidth(h.Image(), beforeCol, 80)
		if midW <= 50 || midW >= 350 {
			t.Fatalf("expected mid-flight Before width between 50 and 350, got %d", midW)
		}

		// Disable mid-flight: must settle cleanly to After (Before width == 0).
		disabled.Set(true)
		h.SettleFrames(2)
		if w := beforePixelWidth(h.Image(), beforeCol, 80); w != 0 {
			t.Fatalf("disabled Wipe did not settle to After: Before width=%d", w)
		}

		// Re-enable without changing target: Before must NEVER flash back on any subsequent frame.
		disabled.Set(false)
		for frame := range 6 {
			h.Frame()
			if w := beforePixelWidth(h.Image(), beforeCol, 80); w != 0 {
				t.Fatalf("re-enabled Wipe flashed Before back on frame %d: Before width=%d, want 0", frame, w)
			}
		}
	})

	t.Run("same-frame-reenable-and-switch-no-full-target-flash", func(t *testing.T) {
		active := ui.NewSignal(compare.Before)
		disabled := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Box().Style(s.Size(400, 160)).Disabled(disabled).DimDisabled(false).Children(func() {
				compare.Wipe(active.Get, compare.WipeOptions{
					Duration: 260 * time.Millisecond,
				}, func() {
					ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(beforeCol.R, beforeCol.G, beforeCol.B)))
				}, func() {
					ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(afterCol.R, afterCol.G, afterCol.B)))
				}).Style(s.Size(s.Fill, s.Fill))
			})
		}, testkit.WithSize(400, 160))

		// Switch to After while disabled -> settles at 0.
		active.Set(compare.After)
		h.Frame()
		if w := beforePixelWidth(h.Image(), beforeCol, 80); w != 0 {
			t.Fatalf("disabled After Before width=%d, want 0", w)
		}

		// Re-enable and switch to Before on the same frame: widths must progress monotonically
		// without flashing full 400 on frame 1 and jumping back.
		disabled.Set(false)
		active.Set(compare.Before)
		prev := 0
		for frame := range 8 {
			h.Frame()
			w := beforePixelWidth(h.Image(), beforeCol, 80)
			if frame == 0 && w >= 380 {
				t.Fatalf("same-frame re-enable+switch flashed full target on frame 0: Before width=%d", w)
			}
			if w < prev {
				t.Fatalf("non-monotonic Before width on frame %d: prev=%d now=%d", frame, prev, w)
			}
			prev = w
		}
		h.SettleMotion(2 * time.Second)
		if w := beforePixelWidth(h.Image(), beforeCol, 80); w != 400 {
			t.Fatalf("settled Before width=%d, want 400", w)
		}
	})
}

func TestCompareUnmountAndSwapMidDragRestoresOrigin(t *testing.T) {
	for _, name := range []string{"swap", "swap-exit"} {
		t.Run(name, func(t *testing.T) {
			changes := 0
			sigA := ui.NewSignal(0.5)
			sigB := ui.NewSignal(0.2)
			useB := ui.NewSignal(false)
			commits := 0

			h := testkit.New(t, func() {
				ui.DynamicOn(useB.Get, func(b bool) {
					sig := sigA
					if b {
						sig = sigB
					}
					root := compare.Compare(sig, compare.Options{
						OnChange:     func() { changes++ },
						DisableFlick: true,
						OnCommit:     func() { commits++ },
					}, nil, nil).Style(s.Size(400, 160))
					if name == "swap-exit" {
						root.Style(s.Exit(s.Opacity(0)), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: time.Second}, Opacity: true}))
					}
				})
			}, testkit.WithSize(400, 160))

			h.Press(pt(200, 80), 0)
			h.MoveTo(pt(300, 80))
			if math.Abs(sigA.Peek()-0.75) > 0.02 {
				t.Fatalf("preview on sigA = %.3f, want ~0.75", sigA.Peek())
			}
			useB.Set(true)
			h.Frame()
			h.Release(pt(300, 80))
			h.Frame()

			if changes != 1 {
				t.Errorf("swap OnChange count=%d, want only preview", changes)
			}
			if math.Abs(sigA.Peek()-0.5) > 0.001 {
				t.Fatalf("swapped-out sigA retained uncommitted preview: got %.3f, want 0.5", sigA.Peek())
			}
			if math.Abs(sigB.Peek()-0.2) > 0.001 || commits != 0 {
				t.Fatalf("sigB=%.3f commits=%d, want 0.2 and 0", sigB.Peek(), commits)
			}
		})
	}
	t.Run("unmount-preserves-concurrent-host-write", func(t *testing.T) {
		sig := ui.NewSignal(0.5)
		mounted := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Show(mounted, func() {
				compare.Compare(sig, compare.Options{DisableFlick: true}, nil, nil).Style(s.Size(400, 160))
			})
		}, testkit.WithSize(400, 160), testkit.WithReduceMotion(true))

		h.Press(pt(200, 80), 0)
		h.MoveTo(pt(300, 80))
		sig.Set(0.3)
		mounted.Set(false)
		h.Frame()
		if math.Abs(sig.Peek()-0.3) > 0.001 {
			t.Fatalf("unmount rollback clobbered host write: got %.3f, want 0.3", sig.Peek())
		}
	})
}

func TestCompareCancelRollbackNotifiesOnChangeConsistently(t *testing.T) {
	for _, mode := range []string{"hidden", "disabled", "tab-blur", "window-blur"} {
		t.Run(mode, func(t *testing.T) {
			pos := ui.NewSignal(0.5)
			hidden := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			changes, commits := 0, 0
			lastSeen := pos.Peek()

			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(400, 220)).Children(func() {
					ui.Box().Style(s.Size(400, 160)).Hidden(hidden).Disabled(disabled).Children(func() {
						compare.Compare(pos, compare.Options{
							Label:        prop.Str("Cancel sync"),
							DisableFlick: true,
							OnChange: func() {
								changes++
								lastSeen = pos.Peek()
							},
							OnCommit: func() { commits++ },
						}, nil, nil).Style(s.Size(s.Fill, s.Fill))
					})
					ui.Button("Outside").Style(s.Size(120, 40))
				})
			}, testkit.WithSize(400, 220), testkit.WithReduceMotion(true))

			h.Press(pt(200, 80), 0)
			h.MoveTo(pt(300, 80))
			if math.Abs(pos.Peek()-0.75) > 0.02 || changes != 1 {
				t.Fatalf("drag preview failed: pos=%.3f changes=%d", pos.Peek(), changes)
			}

			switch mode {
			case "hidden":
				hidden.Set(true)
				h.Frame()
			case "disabled":
				disabled.Set(true)
				h.SettleFrames(2)
			case "tab-blur":
				h.Key(0, ui.KeyTab)
				h.Frame()
			case "window-blur":
				h.SetWindowActive(false)
				h.Frame()
			}

			if math.Abs(pos.Peek()-0.5) > 0.001 {
				t.Fatalf("%s: pos=%.3f, want 0.5", mode, pos.Peek())
			}
			if commits != 0 {
				t.Fatalf("%s: commits=%d, want 0", mode, commits)
			}
			if changes < 2 || math.Abs(lastSeen-0.5) > 0.001 {
				t.Fatalf("%s: rollback did not notify OnChange: changes=%d lastSeen=%.3f", mode, changes, lastSeen)
			}
		})
	}
}

func TestCompareMidDragResizeAndRTLNoJump(t *testing.T) {
	t.Run("rtl-flip-mid-drag", func(t *testing.T) {
		pos := ui.NewSignal(0.5)
		h := testkit.New(t, func() {
			compare.Compare(pos, compare.Options{DisableFlick: true}, nil, nil).Style(s.Size(400, 160))
		}, testkit.WithSize(400, 160), testkit.WithReduceMotion(true))

		h.Press(pt(200, 80), 0)
		h.MoveTo(pt(320, 80))
		if math.Abs(pos.Peek()-0.8) > 0.01 {
			t.Fatalf("drag to 320 = %.3f, want 0.8", pos.Peek())
		}
		h.SetDirection(ui.RightToLeft)
		h.Frame()
		h.MoveTo(pt(321, 80))
		if math.Abs(pos.Peek()-0.8) > 0.02 {
			t.Fatalf("RTL flip + 1px move jumped position to %.4f, want near 0.8", pos.Peek())
		}
		h.Release(pt(321, 80))
	})

	t.Run("resize-mid-drag", func(t *testing.T) {
		pos := ui.NewSignal(0.5)
		w := ui.NewSignal[float32](400)
		h := testkit.New(t, func() {
			compare.Compare(pos, compare.Options{DisableFlick: true}, nil, nil).Style(s.Width(w), s.Height(160))
		}, testkit.WithSize(600, 160), testkit.WithReduceMotion(true))

		h.Press(pt(200, 80), 0)
		h.MoveTo(pt(320, 80))
		if math.Abs(pos.Peek()-0.8) > 0.01 {
			t.Fatalf("drag to 320 = %.3f, want 0.8", pos.Peek())
		}
		w.Set(600)
		h.Frame()
		h.MoveTo(pt(321, 80))
		if math.Abs(pos.Peek()-0.8) > 0.02 {
			t.Fatalf("resize 400->600 + 1px move jumped position to %.4f, want near 0.8", pos.Peek())
		}
		h.Release(pt(321, 80))
	})
}

func TestCompareHandleOnlyEdgeHideStaysInteractiveNearEdge(t *testing.T) {
	pos := ui.NewSignal(0.0006)
	h := testkit.New(t, func() {
		compare.Compare(pos, compare.Options{
			Label:       prop.Str("Fine edge"),
			Interaction: compare.HandleOnly,
			Edge:        compare.EdgeHide,
			Step:        0.0002,
		}, nil, nil).Style(s.Size(400, 160))
	}, testkit.WithSize(400, 160), testkit.WithReduceMotion(true))

	h.MustFocus("Fine edge")
	h.Key(0, ui.KeyLeft)
	if math.Abs(pos.Peek()-0.0004) > 1e-9 {
		t.Fatalf("after 1st Left pos=%.6f, want 0.0004", pos.Peek())
	}
	if _, ok := h.AccessByRole(ui.RoleSlider, "Fine edge"); !ok {
		t.Fatal("slider disappeared from accessibility tree at 0.0004 before reaching edge 0")
	}
	h.Key(0, ui.KeyRight)
	if math.Abs(pos.Peek()-0.0006) > 1e-9 {
		t.Fatalf("Right key failed from 0.0004: pos=%.6f, want 0.0006", pos.Peek())
	}

	// Stepping all the way to exact 0 hides the HandleOnly+EdgeHide rail.
	h.Key(0, ui.KeyHome)
	h.Frame()
	if pos.Peek() != 0 {
		t.Fatalf("Home pos=%v, want 0", pos.Peek())
	}
	if _, ok := h.AccessByRole(ui.RoleSlider, "Fine edge"); ok {
		t.Fatal("HandleOnly+EdgeHide rail remained exposed at exact endpoint 0")
	}

	// Ultra-fine near 1.0 (1 - 1e-10) must also stay interactive in float64.
	pos.Set(1.0 - 1e-10)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleSlider, "Fine edge"); !ok {
		t.Fatal("slider hid prematurely at 1 - 1e-10")
	}
}

func TestCompareJitterDoesNotDragAndVerticalDragOutDoesNotClick(t *testing.T) {
	t.Run("pointer-jitter-below-threshold", func(t *testing.T) {
		pos := ui.NewSignal(0.5)
		commits := 0
		h := testkit.New(t, func() {
			compare.Compare(pos, compare.Options{
				Interaction:  compare.HandleOnly,
				DisableFlick: true,
				OnCommit:     func() { commits++ },
			}, nil, nil).Style(s.Size(400, 160))
		}, testkit.WithSize(400, 160), testkit.WithReduceMotion(true))

		h.Press(pt(200, 80), 0)
		h.MoveTo(pt(201, 80))
		h.MoveTo(pt(200, 80))
		h.MoveTo(pt(201, 80))
		h.MoveTo(pt(200, 80))
		h.MoveTo(pt(201, 80))
		h.Release(pt(201, 80))
		if math.Abs(pos.Peek()-0.5) > 1e-6 || commits != 0 {
			t.Fatalf("1px pointer jitter committed drag: pos=%.4f commits=%d", pos.Peek(), commits)
		}
	})

	t.Run("vertical-drag-out-cancels-surface-click", func(t *testing.T) {
		pos := ui.NewSignal(0.5)
		commits := 0
		h := testkit.New(t, func() {
			compare.Compare(pos, compare.Options{
				Interaction:  compare.SurfaceDrag,
				DisableFlick: true,
				OnCommit:     func() { commits++ },
			}, nil, nil).Style(s.Size(400, 180))
		}, testkit.WithSize(400, 240), testkit.WithReduceMotion(true))

		h.Press(pt(50, 80), 0)
		h.MoveTo(pt(50, 210))
		h.Release(pt(50, 210))
		if math.Abs(pos.Peek()-0.5) > 1e-6 || commits != 0 {
			t.Fatalf("vertical drag out of component triggered click: pos=%.4f commits=%d", pos.Peek(), commits)
		}

		// Horizontal drag that later moves vertically outside still commits cleanly.
		h.Press(pt(200, 80), 0)
		h.MoveTo(pt(300, 80))
		h.MoveTo(pt(300, 210))
		h.Release(pt(300, 210))
		if math.Abs(pos.Peek()-0.75) > 0.02 || commits != 1 {
			t.Fatalf("horizontal drag leaving vertically failed to commit: pos=%.4f commits=%d", pos.Peek(), commits)
		}
	})
}

func TestCompareOnChangeRejectionSuppressesOnCommit(t *testing.T) {
	pos := ui.NewSignal(0.4)
	commits := 0
	h := testkit.New(t, func() {
		compare.Compare(pos, compare.Options{
			Label:        prop.Str("Guarded commit"),
			DisableFlick: true,
			OnChange: func() {
				pos.Set(0.4)
			},
			OnCommit: func() { commits++ },
		}, nil, nil).Style(s.Size(400, 160))
	}, testkit.WithSize(400, 160), testkit.WithReduceMotion(true))

	// Surface click rejected by OnChange.
	h.ClickAt(pt(320, 80))
	if pos.Peek() != 0.4 || commits != 0 {
		t.Fatalf("rejected click committed: pos=%.3f commits=%d", pos.Peek(), commits)
	}

	// Keyboard step rejected by OnChange.
	h.MustFocus("Guarded commit")
	h.Key(0, ui.KeyRight)
	if pos.Peek() != 0.4 || commits != 0 {
		t.Fatalf("rejected key step committed: pos=%.3f commits=%d", pos.Peek(), commits)
	}

	// Double-click reset rejected by OnChange.
	h.PressButton(pt(160, 80), 0, 1)
	h.Release(pt(160, 80))
	h.PressButton(pt(160, 80), 0, 2)
	h.Release(pt(160, 80))
	if pos.Peek() != 0.4 || commits != 0 {
		t.Fatalf("rejected double-click committed: pos=%.3f commits=%d", pos.Peek(), commits)
	}

	// Drag rejected by OnChange.
	h.Press(pt(160, 80), 0)
	h.MoveTo(pt(300, 80))
	h.Release(pt(300, 80))
	if pos.Peek() != 0.4 || commits != 0 {
		t.Fatalf("rejected drag committed: pos=%.3f commits=%d", pos.Peek(), commits)
	}
}

func TestCompareCancelPreservesRawNaNAndOutOfRange(t *testing.T) {
	for _, tc := range []struct {
		name string
		init float64
		nan  bool
	}{
		{"nan", math.NaN(), true},
		{"above-one", 2.5, false},
		{"below-zero", -0.5, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pos := ui.NewSignal(tc.init)
			commits := 0
			h := testkit.New(t, func() {
				compare.Compare(pos, compare.Options{
					DisableFlick: true,
					OnCommit:     func() { commits++ },
				}, nil, nil).Style(s.Size(400, 160))
			}, testkit.WithSize(400, 160), testkit.WithReduceMotion(true))

			h.Press(pt(200, 80), 0)
			h.MoveTo(pt(300, 80))
			h.ReleaseButton(pt(300, 80), 1) // cancel drag via secondary button
			h.Frame()

			if commits != 0 {
				t.Fatalf("canceled drag fired %d commits", commits)
			}
			if tc.nan {
				if !math.IsNaN(pos.Peek()) {
					t.Fatalf("canceled drag clobbered NaN to %v", pos.Peek())
				}
			} else if pos.Peek() != tc.init {
				t.Fatalf("canceled drag normalized %v to %v", tc.init, pos.Peek())
			}
		})
	}
}

func TestCompareDragReleaseUsesReleaseCoordinate(t *testing.T) {
	pos := ui.NewSignal(0.5)
	changes, commits := 0, 0
	h := testkit.New(t, func() {
		compare.Compare(pos, compare.Options{
			Interaction:  compare.HandleOnly,
			DisableFlick: true,
			OnChange:     func() { changes++ },
			OnCommit:     func() { commits++ },
		}, nil, nil).Style(s.Size(400, 160))
	}, testkit.WithSize(400, 160), testkit.WithReduceMotion(true))

	// Press at 200 (0.5), move to 240 (0.6), release at 280 (0.7) without intermediate move.
	h.Press(pt(200, 80), 0)
	h.MoveTo(pt(240, 80))
	h.Release(pt(280, 80))
	if math.Abs(pos.Peek()-0.7) > 0.01 || commits != 1 {
		t.Fatalf("release at distinct X: pos=%.4f commits=%d, want 0.7 and 1", pos.Peek(), commits)
	}

	// Press at 280 (0.7), move to 240 (0.6), release back at 280 (0.7): must restore 0.7 with no new commit.
	prevChanges := changes
	h.Press(pt(280, 80), 0)
	h.MoveTo(pt(240, 80))
	h.Release(pt(280, 80))
	if math.Abs(pos.Peek()-0.7) > 0.01 || commits != 1 || changes <= prevChanges+1 {
		t.Fatalf("release back at origin: pos=%.4f commits=%d changes=%d (prev=%d)", pos.Peek(), commits, changes, prevChanges)
	}
}

func TestCompareNearEdgeHandleDoesNotFallThrough(t *testing.T) {
	pos := ui.NewSignal(0.02)
	afterClicks := 0
	h := testkit.New(t, func() {
		compare.Compare(pos, compare.Options{
			Interaction:  compare.HandleOnly,
			Edge:         compare.EdgePeek,
			DisableFlick: true,
		}, nil, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill)).Children(func() {
				button.Button("After Full", button.Options{}).OnClick(func() { afterClicks++ }).
					Style(s.Position(s.Absolute), s.Insets(0))
			})
		}).Style(s.Size(400, 200))
	}, testkit.WithSize(400, 200), testkit.WithReduceMotion(true))

	// At pos=0.02 on 400x200, divider is at x=8 while clamped circular handle covers x=2..30, y=86..114.
	// Dragging from (28, 100) must grab the visible handle, not click through to After Full.
	h.Press(pt(28, 100), 0)
	h.MoveTo(pt(128, 100))
	h.Release(pt(128, 100))
	if afterClicks != 0 {
		t.Fatalf("click on visible near-edge handle fell through to After button: clicks=%d", afterClicks)
	}
	if pos.Peek() <= 0.2 {
		t.Fatalf("near-edge handle drag did not move divider: pos=%.3f", pos.Peek())
	}

	// Clicking the top corner (28, 20) outside the handle still activates After Full.
	pos.Set(0.02)
	h.Frame()
	h.ClickAt(pt(28, 20))
	if afterClicks != 1 {
		t.Fatalf("corner control click blocked by handle hit box: clicks=%d, want 1", afterClicks)
	}
}

func BenchmarkCompareLongCornerLabel(b *testing.B) {
	ui.TakeTurn(b)
	pos := ui.NewSignal(0.5)
	a := strings.Repeat("a", 18000)
	c := strings.Repeat("b", 18000)
	label := ui.NewSignal(a)
	h := testkit.New(b, func() {
		compare.Compare(pos, compare.Options{
			BeforeLabel: label.Get,
		}, nil, nil).Style(s.Size(400, 160))
	}, testkit.WithSize(400, 160), testkit.WithReduceMotion(true))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if i%2 == 0 {
			label.Set(c)
		} else {
			label.Set(a)
		}
		h.Frame()
	}
}

func BenchmarkCompareGlideSteadyFrame(b *testing.B) {
	ui.TakeTurn(b)
	pos := ui.NewSignal(0.2)
	h := testkit.New(b, func() {
		compare.Compare(pos, compare.Options{
			BeforeLabel: prop.Str("Before"),
			AfterLabel:  prop.Str("After"),
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(20, 100, 200)))
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(200, 100, 20)))
		}).Style(s.Size(400, 160))
	}, testkit.WithSize(400, 160))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if i%2 == 0 {
			pos.Set(0.75)
		} else {
			pos.Set(0.25)
		}
		h.Frame()
	}
}

func TestCompareHostIgnoreSurvivesReveal(t *testing.T) {
	pos := ui.NewSignal(1.0)
	clicks := 0
	h := testkit.New(t, func() {
		compare.Compare(pos, compare.Options{Interaction: compare.HandleOnly}, func() {
			button.Button("Host", button.Options{}).OnClick(func() { clicks++ }).Style(s.Position(s.Absolute), s.Left(260), s.Top(20), s.Size(100, 40)).IgnoreInput(true)
		}, nil).Style(s.Size(400, 160))
	}, testkit.WithSize(400, 160), testkit.WithReduceMotion(true))
	pos.Set(.5)
	h.Frame()
	pos.Set(1)
	h.Frame()
	h.ClickAt(pt(300, 40))
	if clicks != 0 {
		t.Fatal("host ignore lost")
	}
}

func TestCompareReleaseAfterLayoutChange(t *testing.T) {
	for _, change := range []string{"rtl", "resize", "return"} {
		t.Run(change, func(t *testing.T) {
			pos := ui.NewSignal(1.0 / 3)
			width := ui.NewSignal(float32(400))
			commits := 0
			h := testkit.New(t, func() {
				compare.Compare(pos, compare.Options{Interaction: compare.HandleOnly, DisableFlick: change == "return", OnCommit: func() { commits++ }}, nil, nil).Style(s.Width(width), s.Height(160))
			}, testkit.WithSize(600, 160))
			h.Press(pt(135, 80), 0)
			h.MoveTo(pt(245, 80))
			want := pos.Peek()
			if want < .55 {
				t.Fatal("no drag")
			}
			x := float32(245)
			switch change {
			case "rtl":
				h.SetDirection(ui.RightToLeft)
			case "resize":
				width.Set(560)
			case "return":
				x = 135
				want = 1.0 / 3
			}
			h.Frame()
			h.Release(pt(x, 80))
			if pos.Peek() != want || change == "return" && commits != 0 {
				t.Fatalf("position %.16f want %.16f commits=%d", pos.Peek(), want, commits)
			}
		})
	}
}

func TestViewportReentryFirstFrame(t *testing.T) {
	for _, component := range []string{"compare", "wipe"} {
		t.Run(component, func(t *testing.T) {
			scroll := ui.NewScrollState()
			hidden := ui.NewSignal(false)
			var action ui.Element
			h := testkit.New(t, func() {
				ui.ScrollView().Style(s.Size(400, 160)).TrackScroll(scroll).Scrollbars(false).Children(func() {
					ui.Box().Style(s.Height(320), s.NoShrink(true))
					ui.Box().Style(s.Size(400, 160), s.NoShrink(true)).Hidden(hidden).Children(func() {
						pane := func() {
							ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(20, 100, 200))).Children(func() {
								action = ui.Button("Action").Style(s.Size(100, 40))
							})
						}
						if component == "compare" {
							compare.Compare(ui.NewSignal(1.0), compare.Options{Interaction: compare.HandleOnly, Edge: compare.EdgeHide}, pane, nil).Style(s.Size(400, 160))
						} else {
							compare.Wipe(compare.Before, compare.WipeOptions{}, pane, nil).Style(s.Size(400, 160))
						}
					})
				})
			}, testkit.WithSize(400, 160), testkit.WithReduceMotion(true))
			h.Frame()
			if _, ok := h.AccessByRole(ui.RoleButton, "Action"); !ok {
				t.Error("offscreen action missing from accessibility tree")
			}
			h.Key(0, ui.KeyTab)
			if !action.Focused() || scroll.Y() == 0 {
				t.Errorf("Tab failed to reveal action: focused=%v scroll=%v", action.Focused(), scroll.Y())
			}
			scroll.ScrollTo(0, 0)
			h.SettleFrames(2)
			if !action.Focused() {
				t.Error("scrolling out took focus from action")
			}
			if _, ok := h.AccessByRole(ui.RoleButton, "Action"); !ok {
				t.Error("scrolling out removed action from accessibility tree")
			}
			checkPaint := func(stage string) {
				t.Helper()
				h.Frame()
				if got := h.Image().RGBAAt(200, 80); !colorNear(got, color.RGBA{20, 100, 200, 255}, 4) {
					t.Errorf("%s first frame pixel %v, want blue", stage, got)
				}
			}
			scroll.ScrollTo(0, scroll.MaxY())
			checkPaint("scroll in")
			h.Frame()
			hidden.Set(true)
			h.SettleFrames(2)
			hidden.Set(false)
			scroll.ScrollTo(0, 320)
			checkPaint("unhide")
		})
	}
}

func TestReleaseAfterPaneChange(t *testing.T) {
	for _, mode := range []string{"wipe", "handle only"} {
		t.Run(mode, func(t *testing.T) {
			active := ui.NewSignal(compare.Before)
			pos := ui.NewSignal(1.0)
			calls := 0
			before := func() {
				ui.Button("Run").Style(s.Position(s.Absolute), s.Left(20), s.Top(20), s.Size(100, 36)).OnClick(func() { calls++ })
			}
			h := testkit.New(t, func() {
				if mode == "wipe" {
					compare.Wipe(active.Get, compare.WipeOptions{}, before, func() {}).Style(s.Size(400, 160))
				} else {
					compare.Compare(pos, compare.Options{Interaction: compare.HandleOnly}, before, func() {}).Style(s.Size(400, 160))
				}
			}, testkit.WithSize(400, 160), testkit.WithReduceMotion(true))
			p := h.MustAccessByRole(ui.RoleButton, "Run").Bounds.Center()
			h.Press(p, 0)
			active.Set(compare.After)
			pos.Set(0)
			h.Frame()
			if mode == "handle only" {
				pos.Set(1)
				h.Frame()
			}
			h.Release(p)
			if calls != 0 {
				t.Fatal("pane switch did not cancel press")
			}
			active.Set(compare.Before)
			h.Frame()
			h.ClickAt(p)
			if calls != 1 {
				t.Fatal("fresh click did not reach visible pane")
			}
		})
	}
}
