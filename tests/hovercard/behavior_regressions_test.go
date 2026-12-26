package hovercard_test

import (
	"runtime"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestNestedChildScopeDismissOutsideWindowDoesNotPanic(t *testing.T) {
	for _, interactive := range []bool{false, true} {
		name := "readonly"
		if interactive {
			name = "interactive"
		}
		t.Run(name, func(t *testing.T) {
			var outer, inner hovercard.Scope
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
					anchor := ui.Button("Outer Trigger")
					hovercard.HoverCard(anchor, hovercard.Options{
						ID:          "outer",
						Scope:       &outer,
						Interactive: interactive,
						OpenDelay:   -1,
					}, func() {
						childAnchor := ui.Button("Inner Trigger")
						hovercard.HoverCard(childAnchor, hovercard.Options{
							ID:          "inner",
							Label:       prop.Str("Inner Panel"),
							Scope:       &inner,
							Interactive: interactive,
							OpenDelay:   -1,
						}, func() {
							ui.Text("Inner Detail")
						})
					})
				})
			}, testkit.WithSize(680, 440), testkit.WithReduceMotion(true))

			moveToHoverTrigger(t, h, "Outer Trigger")
			if !outer.IsOpen() {
				t.Fatal("setup: outer did not open")
			}
			innerTrig, ok := h.Find("Inner Trigger")
			if !ok {
				t.Fatal("setup: missing Inner Trigger")
			}
			h.MoveTo(innerTrig.Center())
			if !inner.IsOpen() {
				t.Fatal("setup: inner did not open")
			}
			detail, ok := h.Find("Inner Detail")
			if !ok {
				t.Fatal("setup: missing Inner Detail")
			}
			h.MoveTo(detail.Center())
			h.Frame()

			// Dismiss child scope outside any window callback; must not panic.
			inner.Dismiss()
			h.Advance(hovercard.DefaultCloseDelay + 50*time.Millisecond)
			if inner.IsOpen() {
				t.Fatal("inner remained open after Scope.Dismiss")
			}
			if outer.IsOpen() {
				t.Fatal("outer did not close after child released hover hold")
			}
		})
	}
}

func TestNativeHoverLeavePreservesActiveExternalHovered(t *testing.T) {
	var scope hovercard.Scope
	extHover := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Size(s.Fill), s.Padding(24), s.Gap(24)).Children(func() {
			anchor := ui.Button("Row Action")
			hovercard.HoverCard(anchor, hovercard.Options{
				ID:        "row-card",
				Scope:     &scope,
				Hovered:   extHover.Get,
				OpenDelay: 200 * time.Millisecond,
			}, func() { ui.Text("Row Preview") })
			ui.Text("Rest Of Row")
		})
	}, testkit.WithSize(540, 300), testkit.WithReduceMotion(true))

	// Pointer enters anchor while external Hovered is active, then leaves anchor
	// to another area of the same composite row while external Hovered stays true.
	extHover.Set(true)
	moveToHoverTrigger(t, h, "Row Action")
	h.Advance(110 * time.Millisecond)
	rest := h.MustFind("Rest Of Row")
	h.MoveTo(rest.Center())
	h.Advance(150 * time.Millisecond)
	if !scope.IsOpen() {
		t.Fatal("native hover leave cancelled dwell while external Hovered remained true")
	}

	// Dismissing while external Hovered stays true must stay suppressed even if
	// native pointer hovers and leaves anchor again.
	scope.Dismiss()
	h.Frame()
	moveToHoverTrigger(t, h, "Row Action")
	h.MoveTo(rest.Center())
	h.Advance(300 * time.Millisecond)
	if scope.IsOpen() {
		t.Fatal("native hover leave cleared dismissal while external Hovered remained true")
	}

	// Leaving external Hovered clears dismissal, and re-entering opens normally.
	extHover.Set(false)
	h.Frame()
	extHover.Set(true)
	h.Advance(250 * time.Millisecond)
	if !scope.IsOpen() {
		t.Fatal("re-entering external Hovered after full leave did not open")
	}
}

func TestWindowResizeReflowDoesNotDismissOpenCard(t *testing.T) {
	for _, placement := range []hovercard.Placement{hovercard.Bottom, hovercard.EndStart} {
		t.Run(placementName(placement), func(t *testing.T) {
			var scope hovercard.Scope
			scroll := ui.NewScrollState()
			h := testkit.New(t, func() {
				ui.ScrollView().Style(s.Size(s.Fill)).TrackScroll(scroll).Children(func() {
					ui.Column().Style(
						s.Width(s.Percent(100)),
						s.Height(900),
						s.Padding(24),
						s.Align(s.Center),
					).Children(func() {
						anchor := ui.Button("Centered Trigger")
						hovercard.HoverCard(anchor, hovercard.Options{
							ID:        "centered",
							Scope:     &scope,
							Placement: placement,
							OpenDelay: -1,
						}, func() { ui.Text("Centered Preview") })
					})
				})
			}, testkit.WithSize(500, 360), testkit.WithReduceMotion(true))

			h.Key(0, ui.KeyTab)
			h.Frame()
			if !scope.IsOpen() {
				t.Fatal("setup: keyboard focus did not open card")
			}

			// Horizontal and vertical resizes that shift the centered anchor by >12 DIP
			// must keep the focused card open.
			for _, sz := range [][2]float32{{700, 360}, {700, 440}, {460, 300}} {
				h.Resize(sz[0], sz[1])
				h.Frame()
				h.Frame()
				if !scope.IsOpen() {
					t.Fatalf("resize to %vx%v dismissed focused card", sz[0], sz[1])
				}
			}

			// Genuine outer scroll after resize still dismisses when anchor moves >12 DIP.
			scroll.ScrollTo(0, 40)
			h.Frame()
			h.Frame()
			if scope.IsOpen() {
				t.Fatal("genuine scroll after resize did not dismiss card")
			}
		})
	}
}

func placementName(p hovercard.Placement) string {
	switch p {
	case hovercard.Bottom:
		return "Bottom"
	case hovercard.EndStart:
		return "EndStart"
	default:
		return "Other"
	}
}

func TestExternalHoveredRecoversAfterDisableOrOffscreen(t *testing.T) {
	t.Run("disable-dismiss-cycle-recovers", func(t *testing.T) {
		var scope hovercard.Scope
		extHover := ui.NewSignal(false)
		disabled := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
				anchor := ui.Button("Disable Target")
				hovercard.HoverCard(anchor, hovercard.Options{
					ID:        "dis",
					Scope:     &scope,
					Hovered:   extHover.Get,
					Disabled:  disabled.Get,
					OpenDelay: 80 * time.Millisecond,
				}, func() { ui.Text("Disable Preview") })
			})
		}, testkit.WithSize(480, 300), testkit.WithReduceMotion(true))
		h.MoveTo(ui.Point{X: 440, Y: 260})

		extHover.Set(true)
		h.Advance(100 * time.Millisecond)
		if !scope.IsOpen() {
			t.Fatal("setup: initial external hover did not open")
		}
		scope.Dismiss()
		h.Frame()

		// While disabled, toggle external hover off and back on, then re-enable.
		disabled.Set(true)
		h.Frame()
		extHover.Set(false)
		h.Frame()
		extHover.Set(true)
		h.Frame()
		disabled.Set(false)
		h.Advance(120 * time.Millisecond)
		if !scope.IsOpen() {
			t.Fatal("external hover did not recover after false->true cycle during disable")
		}
	})

	t.Run("scroll-offscreen-and-back-recovers", func(t *testing.T) {
		var scope hovercard.Scope
		extHover := ui.NewSignal(false)
		scroll := ui.NewScrollState()
		h := testkit.New(t, func() {
			ui.ScrollView().Style(s.Size(s.Fill)).TrackScroll(scroll).Children(func() {
				ui.Column().Style(s.Width(s.Percent(100)), s.Padding(24)).Children(func() {
					anchor := ui.Button("Scroll Target")
					hovercard.HoverCard(anchor, hovercard.Options{
						ID:        "scr",
						Scope:     &scope,
						Hovered:   extHover.Get,
						OpenDelay: 80 * time.Millisecond,
					}, func() { ui.Text("Scroll Preview") })
					ui.Box().Style(s.Width(100), s.Height(900))
				})
			})
		}, testkit.WithSize(480, 300), testkit.WithReduceMotion(true))
		h.MoveTo(ui.Point{X: 440, Y: 260})

		extHover.Set(true)
		h.Advance(100 * time.Millisecond)
		if !scope.IsOpen() {
			t.Fatal("setup: initial external hover did not open")
		}

		// Scroll anchor completely offscreen.
		scroll.ScrollTo(0, 300)
		h.Frame()
		h.Frame()
		if scope.IsOpen() {
			t.Fatal("offscreen anchor kept card open")
		}

		// Scroll back into view with external hover still true.
		scroll.ScrollTo(0, 0)
		h.Frame()
		h.Advance(120 * time.Millisecond)
		if !scope.IsOpen() {
			t.Fatal("external hover did not reopen after scrolling back into view")
		}
	})
}

func TestRepeatedRemountDoesNotGrowAnchorOnKeyStack(t *testing.T) {
	var scope hovercard.Scope
	mounted := ui.NewSignal(false)
	measureDepth := func() int {
		var pcs [256]uintptr
		return runtime.Callers(1, pcs[:])
	}
	depths := []int{}

	h := testkit.New(t, func() {
		anchor := ui.Button("Remount Anchor").OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyA {
				depths = append(depths, measureDepth())
			}
			return false
		})
		ui.Show(mounted, func() {
			hovercard.HoverCard(anchor, hovercard.Options{
				Scope:     &scope,
				OpenDelay: -1,
			}, func() { ui.Text("Preview") })
		})
	}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))

	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyA) // baseline (0 mounts)

	mounted.Set(true)
	h.Frame()
	h.Key(0, ui.KeyA) // after 1 mount

	for range 60 {
		mounted.Set(false)
		h.Frame()
		mounted.Set(true)
		h.Frame()
	}
	h.Key(0, ui.KeyA) // after 61 mounts

	if len(depths) != 3 {
		t.Fatalf("unexpected key sample count: %v", depths)
	}
	if depths[2]-depths[1] > 2 {
		t.Fatalf("OnKey call stack grew with remounts: baseline=%d after1=%d after61=%d", depths[0], depths[1], depths[2])
	}
}

func TestNestedHoverCardsDynamicShowThreeLevelsAndInteractiveFocus(t *testing.T) {
	t.Run("dynamic-show-child", func(t *testing.T) {
		var outer, inner hovercard.Scope
		showChild := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
				anchor := ui.Button("Parent Anchor")
				hovercard.HoverCard(anchor, hovercard.Options{
					ID:        "parent",
					Scope:     &outer,
					OpenDelay: -1,
				}, func() {
					ui.Text("Parent Header")
					ui.Show(showChild, func() {
						child := ui.Text("Dynamic Child").Selectable()
						hovercard.HoverCard(child, hovercard.Options{
							ID:        "child",
							Label:     prop.Str("Child Panel"),
							Scope:     &inner,
							OpenDelay: -1,
						}, func() { ui.Text("Child Content") })
					})
				})
			})
		}, testkit.WithSize(720, 480), testkit.WithReduceMotion(true))

		moveToHoverTrigger(t, h, "Parent Anchor")
		if !outer.IsOpen() {
			t.Fatal("setup: parent did not open")
		}
		showChild.Set(true)
		h.Frame()
		h.Frame()

		childTrig := h.MustFind("Dynamic Child")
		h.MoveTo(childTrig.Center())
		if !inner.IsOpen() {
			t.Fatal("dynamic child card did not open")
		}
		childBody := h.MustFind("Child Content")
		h.MoveTo(childBody.Center())
		h.Advance(time.Second)
		if !outer.IsOpen() || !inner.IsOpen() {
			t.Fatalf("moving into dynamic child closed parent: outer=%v inner=%v", outer.IsOpen(), inner.IsOpen())
		}
	})

	t.Run("three-levels-deep", func(t *testing.T) {
		var s1, s2, s3 hovercard.Scope
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
				a1 := ui.Button("Level 1")
				hovercard.HoverCard(a1, hovercard.Options{
					ID: "l1", Scope: &s1, OpenDelay: -1,
				}, func() {
					a2 := ui.Text("Level 2").Selectable()
					hovercard.HoverCard(a2, hovercard.Options{
						ID: "l2", Scope: &s2, OpenDelay: -1,
					}, func() {
						a3 := ui.Text("Level 3").Selectable()
						hovercard.HoverCard(a3, hovercard.Options{
							ID: "l3", Scope: &s3, OpenDelay: -1,
						}, func() { ui.Text("Deep Leaf") })
					})
				})
			})
		}, testkit.WithSize(800, 560), testkit.WithReduceMotion(true))

		moveToHoverTrigger(t, h, "Level 1")
		h.MoveTo(h.MustFind("Level 2").Center())
		h.MoveTo(h.MustFind("Level 3").Center())
		h.MoveTo(h.MustFind("Deep Leaf").Center())
		h.Advance(time.Second)
		if !s1.IsOpen() || !s2.IsOpen() || !s3.IsOpen() {
			t.Fatalf("three-level hover closed ancestor: s1=%v s2=%v s3=%v", s1.IsOpen(), s2.IsOpen(), s3.IsOpen())
		}

		// Leaving all three closes everything cleanly.
		h.MoveTo(ui.Point{X: 790, Y: 550})
		h.Advance(time.Second)
		if s1.IsOpen() || s2.IsOpen() || s3.IsOpen() {
			t.Fatalf("leaving three-level stack left cards open: s1=%v s2=%v s3=%v", s1.IsOpen(), s2.IsOpen(), s3.IsOpen())
		}
	})

	t.Run("nested-interactive-focus-holds-parent", func(t *testing.T) {
		var outer, inner hovercard.Scope
		clicks := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
				a1 := ui.Button("Outer Int")
				hovercard.HoverCard(a1, hovercard.Options{
					ID: "outer", Scope: &outer, Interactive: true, OpenDelay: -1,
				}, func() {
					a2 := ui.Button("Inner Int")
					hovercard.HoverCard(a2, hovercard.Options{
						ID: "inner", Scope: &inner, Interactive: true, OpenDelay: -1,
					}, func() {
						ui.Button("Child Action").OnClick(func() { clicks++ })
					})
				})
			})
		}, testkit.WithSize(720, 480), testkit.WithReduceMotion(true))

		moveToHoverTrigger(t, h, "Outer Int")
		h.MoveTo(h.MustFind("Inner Int").Center())
		act := h.MustFind("Child Action")
		h.ClickAt(act.Center())
		if clicks != 1 {
			t.Fatalf("Child Action click count = %d, want 1", clicks)
		}
		h.MoveTo(ui.Point{X: 700, Y: 460})
		h.Advance(time.Second)
		if !outer.IsOpen() || !inner.IsOpen() {
			t.Fatalf("focused nested interactive child did not hold parent: outer=%v inner=%v", outer.IsOpen(), inner.IsOpen())
		}
	})
}

func TestScopeHandoffReentrantDismissSkipsNewCardOpenNotification(t *testing.T) {
	var scope hovercard.Scope
	var log []string
	h := testkit.New(t, func() {
		ui.Row().Style(s.Size(s.Fill), s.Padding(24), s.Gap(24)).Children(func() {
			a := ui.Button("Card A")
			hovercard.HoverCard(a, hovercard.Options{
				ID:        "A",
				Scope:     &scope,
				OpenDelay: -1,
				OnOpenChange: func(open bool) {
					if open {
						log = append(log, "A(true)")
					} else {
						log = append(log, "A(false)")
						scope.Dismiss()
					}
				},
			}, func() { ui.Text("Body A") })

			b := ui.Button("Card B")
			hovercard.HoverCard(b, hovercard.Options{
				ID:        "B",
				Scope:     &scope,
				OpenDelay: -1,
				OnOpenChange: func(open bool) {
					if open {
						log = append(log, "B(true)")
					} else {
						log = append(log, "B(false)")
					}
				},
			}, func() { ui.Text("Body B") })
		})
	}, testkit.WithSize(540, 300), testkit.WithReduceMotion(true))

	moveToHoverTrigger(t, h, "Card A")
	if !scope.IsOpen() {
		t.Fatal("setup: A did not open")
	}
	moveToHoverTrigger(t, h, "Card B")
	h.Frame()

	want := []string{"A(true)", "A(false)"}
	if !slices.Equal(log, want) {
		t.Fatalf("handoff reentrant dismiss produced unexpected callbacks: got=%v want=%v", log, want)
	}
	if scope.IsOpen() || h.HasText("Body B") {
		t.Fatalf("card B opened despite reentrant scope.Dismiss during handoff")
	}
}

func TestZeroDimensionOffscreenAnchorDoesNotOpen(t *testing.T) {
	for _, tc := range []struct {
		name string
		w, h float32
	}{
		{"zero-height", 43, 0},
		{"zero-width", 0, 22},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var scope hovercard.Scope
			wSig := ui.NewSignal(float32(43))
			hSig := ui.NewSignal(float32(22))
			extHover := ui.NewSignal(false)
			builds := 0
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(800), s.Padding(30)).Children(func() {
					ui.Box().Style(s.Width(40), s.Height(700))
					anchor := ui.Box().Style(s.Width(wSig.Get), s.Height(hSig.Get))
					hovercard.HoverCard(anchor, hovercard.Options{
						ID:        tc.name,
						Scope:     &scope,
						Hovered:   extHover.Get,
						OpenDelay: -1,
					}, func() {
						builds++
						ui.Text("Should Not Open")
					})
				})
			}, testkit.WithSize(800, 480), testkit.WithReduceMotion(true))

			// Collapse one dimension while offscreen and activate external hover.
			wSig.Set(tc.w)
			hSig.Set(tc.h)
			h.Frame()
			extHover.Set(true)
			h.Advance(250 * time.Millisecond)
			if scope.IsOpen() || builds != 0 {
				t.Fatalf("offscreen %s anchor opened preview: open=%v builds=%d", tc.name, scope.IsOpen(), builds)
			}
		})
	}
}

func TestClosedHoverCardsSkipDisabledEvalOnWindowResize(t *testing.T) {
	var scope hovercard.Scope
	evals := 0
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Width(300), s.Height(300)).Children(func() {
			ui.Column().Style(s.Width(280)).Children(func() {
				for i := range 80 {
					anchor := ui.Box().Key(i).Style(s.Width(200), s.Height(20))
					hovercard.HoverCard(anchor, hovercard.Options{
						Scope: &scope,
						Disabled: func() bool {
							evals++
							return false
						},
					}, func() { ui.Text("Row") })
				}
			})
		})
	}, testkit.WithSize(500, 400), testkit.WithReduceMotion(true))

	h.Frame()
	evals = 0
	for w := float32(501); w <= 505; w++ {
		h.Resize(w, 400)
		h.Frame()
	}
	if evals != 0 {
		t.Fatalf("resizing window re-evaluated Disabled %d times across 80 closed cards, want 0", evals)
	}
}

func BenchmarkClosedRowsResize(b *testing.B) {
	var scope hovercard.Scope
	h := testkit.New(b, func() {
		ui.ScrollView().Style(s.Width(300), s.Height(300)).Children(func() {
			ui.Column().Style(s.Width(280)).Children(func() {
				for i := range 80 {
					anchor := ui.Box().Key(i).Style(s.Width(200), s.Height(20))
					hovercard.HoverCard(anchor, hovercard.Options{
						Scope:    &scope,
						Disabled: func() bool { return false },
					}, func() {})
				}
			})
		})
	}, testkit.WithSize(500, 400), testkit.WithReduceMotion(true))
	h.Frame()
	var w float32 = 500
	for b.Loop() {
		if w == 500 {
			w = 502
		} else {
			w = 500
		}
		h.Resize(w, 400)
		h.Frame()
	}
}

func TestSummaryReactiveTextEvaluatesOncePerUpdate(t *testing.T) {
	titleSig := ui.NewSignal("Alpha")
	subSig := ui.NewSignal("sub/alpha")
	bodySig := ui.NewSignal("Body one")
	footerSig := ui.NewSignal("1m ago")

	titleCalls, subCalls, bodyCalls, footerCalls := 0, 0, 0, 0
	h := testkit.New(t, func() {
		hovercard.Summary(hovercard.SummaryOptions{
			Title: func() string {
				titleCalls++
				return titleSig.Get()
			},
			Subtitle: func() string {
				subCalls++
				return subSig.Get()
			},
			Body: func() string {
				bodyCalls++
				return bodySig.Get()
			},
			Footer: func() string {
				footerCalls++
				return footerSig.Get()
			},
		})
	}, testkit.WithSize(360, 260))

	if titleCalls != 1 || subCalls != 1 || bodyCalls != 1 || footerCalls != 1 {
		t.Fatalf("initial Summary text evaluations = (%d,%d,%d,%d), want (1,1,1,1)",
			titleCalls, subCalls, bodyCalls, footerCalls)
	}

	titleSig.Set("Beta")
	subSig.Set("sub/beta")
	bodySig.Set("Body two")
	footerSig.Set("2m ago")
	h.Frame()

	if titleCalls != 2 || subCalls != 2 || bodyCalls != 2 || footerCalls != 2 {
		t.Fatalf("after update Summary text evaluations = (%d,%d,%d,%d), want (2,2,2,2)",
			titleCalls, subCalls, bodyCalls, footerCalls)
	}
}

func TestUnmountUsesActualTimeForWarmWindow(t *testing.T) {
	run := func(idleBeforeUnmount time.Duration) bool {
		var scope hovercard.Scope
		mountA := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Row().Style(s.Size(s.Fill), s.Padding(24), s.Gap(24)).Children(func() {
				ui.Show(mountA, func() {
					a := ui.Button("Card A")
					hovercard.HoverCard(a, hovercard.Options{
						ID:        "A",
						Scope:     &scope,
						OpenDelay: 200 * time.Millisecond,
					}, func() { ui.Text("Body A") })
				})
				b := ui.Button("Card B")
				hovercard.HoverCard(b, hovercard.Options{
					ID:        "B",
					Scope:     &scope,
					OpenDelay: 200 * time.Millisecond,
				}, func() { ui.Text("Body B") })
			})
		}, testkit.WithSize(540, 300), testkit.WithReduceMotion(true))

		moveToHoverTrigger(t, h, "Card A")
		h.Advance(250 * time.Millisecond)
		if scope.ActiveID() != "A" {
			t.Fatal("setup: A did not open")
		}
		if idleBeforeUnmount > 0 {
			h.Advance(idleBeforeUnmount)
		}
		mountA.Set(false)
		h.Frame()

		moveToHoverTrigger(t, h, "Card B")
		h.Advance(20 * time.Millisecond)
		return scope.ActiveID() == "B"
	}

	immediate := run(0)
	afterIdle := run(5 * time.Second)
	if !immediate || !afterIdle {
		t.Fatalf("expected warm handoff after unmount in both cases: immediate=%v afterIdle=%v", immediate, afterIdle)
	}
}

func TestInactiveWindowBlocksNewOpenAndCancelsPending(t *testing.T) {
	t.Run("inactive-blocks-immediate-external-hover-and-recovers", func(t *testing.T) {
		var scope hovercard.Scope
		extHover := ui.NewSignal(false)
		var events []bool
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
				anchor := ui.Button("Inactive Immediate")
				hovercard.HoverCard(anchor, hovercard.Options{
					ID:           "inactive-imm",
					Scope:        &scope,
					Hovered:      extHover.Get,
					OpenDelay:    -1,
					OnOpenChange: func(open bool) { events = append(events, open) },
				}, func() { ui.Text("Inactive Preview") })
			})
		}, testkit.WithSize(480, 300), testkit.WithReduceMotion(true))
		h.MoveTo(ui.Point{X: 440, Y: 260})

		h.SetWindowActive(false)
		h.Frame()
		extHover.Set(true)
		h.Advance(100 * time.Millisecond)
		if scope.IsOpen() || len(events) != 0 {
			t.Fatalf("inactive window opened new hover card: open=%v events=%v", scope.IsOpen(), events)
		}

		// Reactivating window recovers external hover and opens normally.
		h.SetWindowActive(true)
		h.Advance(50 * time.Millisecond)
		if !scope.IsOpen() || !slices.Equal(events, []bool{true}) {
			t.Fatalf("reactivating window did not recover external hover: open=%v events=%v", scope.IsOpen(), events)
		}
	})

	t.Run("inactive-cancels-pending-dwell", func(t *testing.T) {
		var scope hovercard.Scope
		extHover := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
				anchor := ui.Button("Inactive Dwell")
				hovercard.HoverCard(anchor, hovercard.Options{
					ID:        "inactive-dwell",
					Scope:     &scope,
					Hovered:   extHover.Get,
					OpenDelay: 120 * time.Millisecond,
				}, func() { ui.Text("Dwell Preview") })
			})
		}, testkit.WithSize(480, 300), testkit.WithReduceMotion(true))
		h.MoveTo(ui.Point{X: 440, Y: 260})

		extHover.Set(true)
		h.Advance(60 * time.Millisecond)
		h.SetWindowActive(false)
		h.Advance(200 * time.Millisecond)
		if scope.IsOpen() {
			t.Fatal("pending dwell opened while window was inactive")
		}

		// Reactivating starts a fresh dwell rather than firing stale timer immediately.
		h.SetWindowActive(true)
		h.Advance(40 * time.Millisecond)
		if scope.IsOpen() {
			t.Fatal("stale pending dwell opened early after window reactivated")
		}
		h.Advance(120 * time.Millisecond)
		if !scope.IsOpen() {
			t.Fatal("fresh dwell did not open after window reactivated")
		}
	})
}

func TestAnchorKeyRespectsChildAndLaterHostConsumption(t *testing.T) {
	t.Run("child-consumes-enter", func(t *testing.T) {
		var scope hovercard.Scope
		extHover := ui.NewSignal(false)
		childHandled := 0
		var childBtn ui.Element
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
				anchor := ui.Row().Children(func() {
					childBtn = ui.Button("Nested Action").OnKey(func(k ui.KeyEvent) bool {
						if k.Key == ui.KeyEnter {
							childHandled++
							return true
						}
						return false
					})
				})
				hovercard.HoverCard(anchor, hovercard.Options{
					ID:        "child-key",
					Scope:     &scope,
					Hovered:   extHover.Get,
					OpenDelay: -1,
				}, func() { ui.Text("Child Key Preview") })
			})
		}, testkit.WithSize(480, 300), testkit.WithReduceMotion(true))

		extHover.Set(true)
		h.Frame()
		if !scope.IsOpen() {
			t.Fatal("setup: preview did not open")
		}
		childBtn.Focus()
		h.Frame()
		h.Key(0, ui.KeyEnter)
		h.Frame()
		if childHandled != 1 {
			t.Fatalf("child OnKey count = %d, want 1", childHandled)
		}
		if !scope.IsOpen() {
			t.Fatal("consumed Enter on child control dismissed enclosing hover card")
		}
	})

	t.Run("later-host-onkey-consumes-enter", func(t *testing.T) {
		var scope hovercard.Scope
		hostHandled := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
				anchor := ui.Button("Host Key Anchor")
				hovercard.HoverCard(anchor, hovercard.Options{
					ID:        "host-key",
					Scope:     &scope,
					OpenDelay: -1,
				}, func() { ui.Text("Host Key Preview") })
				anchor.OnKey(func(k ui.KeyEvent) bool {
					if k.Key == ui.KeyEnter {
						hostHandled++
						return true
					}
					return false
				})
			})
		}, testkit.WithSize(480, 300), testkit.WithReduceMotion(true))

		h.Key(0, ui.KeyTab)
		h.Frame()
		if !scope.IsOpen() {
			t.Fatal("setup: preview did not open on focus")
		}
		h.Key(0, ui.KeyEnter)
		h.Frame()
		if hostHandled != 1 {
			t.Fatalf("later host OnKey count = %d, want 1", hostHandled)
		}
		if !scope.IsOpen() {
			t.Fatal("consumed Enter in later-registered host OnKey still dismissed hover card")
		}
	})
}

func TestCallerPanelDrawOverDoesNotLeakParentStack(t *testing.T) {
	var scopeA, scopeB hovercard.Scope
	var panelA ui.Reader[ui.Element]
	showB := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Size(s.Fill), s.Padding(24), s.Gap(120)).Children(func() {
			a := ui.Button("Independent A")
			panelA = hovercard.HoverCard(a, hovercard.Options{
				ID:         "A",
				Scope:      &scopeA,
				OpenDelay:  -1,
				CloseDelay: 80 * time.Millisecond,
			}, func() { ui.Text("Panel A Body") })

			ui.Show(showB, func() {
				b := ui.Button("Independent B")
				hovercard.HoverCard(b, hovercard.Options{
					ID:         "B",
					Scope:      &scopeB,
					OpenDelay:  -1,
					CloseDelay: 80 * time.Millisecond,
				}, func() { ui.Text("Panel B Body") })
			})
		})
	}, testkit.WithSize(680, 400), testkit.WithReduceMotion(true))

	moveToHoverTrigger(t, h, "Independent A")
	if !scopeA.IsOpen() || !panelA.Peek().Valid() {
		t.Fatal("setup: A did not open")
	}
	// Caller attaches DrawOver to the publicly returned panel.
	panelA.Peek().DrawOver(func(*ui.Painter, ui.Rect) {})
	h.Frame()

	// Mount unrelated sibling B in the same window after A painted with overridden DrawOver.
	showB.Set(true)
	h.Frame()
	h.Frame()

	moveToHoverTrigger(t, h, "Independent B")
	if !scopeB.IsOpen() {
		t.Fatal("setup: B did not open")
	}
	bodyB := h.MustFind("Panel B Body")
	h.MoveTo(bodyB.Center())
	h.Advance(400 * time.Millisecond)

	if !scopeB.IsOpen() {
		t.Fatal("B closed while pointer was inside B")
	}
	if scopeA.IsOpen() {
		t.Fatal("caller panel DrawOver leaked parent stack and falsely kept unrelated card A open")
	}
}

func TestOutOfRangePlacementMatchesBottomStartWidth(t *testing.T) {
	measure := func(p hovercard.Placement) ui.Rect {
		t.Helper()
		var scope hovercard.Scope
		var panel ui.Reader[ui.Element]
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
				anchor := ui.Button("Wide Anchor").Style(s.Width(120))
				panel = hovercard.HoverCard(anchor, hovercard.Options{
					ID:        "oob",
					Scope:     &scope,
					Placement: p,
					Width:     320,
					OpenDelay: -1,
				}, func() { ui.Text("Placement body") })
			})
		}, testkit.WithSize(360, 320), testkit.WithReduceMotion(true))

		moveToHoverTrigger(t, h, "Wide Anchor")
		h.Frame()
		if !panel.Peek().Valid() {
			t.Fatalf("panel did not open for placement %d", p)
		}
		return panel.Peek().Bounds()
	}

	want := measure(hovercard.BottomStart)
	got := measure(hovercard.Placement(255))
	if got != want {
		t.Fatalf("out-of-range Placement(255) bounds = %+v, want BottomStart %+v", got, want)
	}
}
