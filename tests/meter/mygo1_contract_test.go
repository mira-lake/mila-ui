package meter_test

import (
	"bytes"
	"context"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestContextMetersWaitForFirstSnapshot(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ready := make(chan struct{})
		h := testkit.New(t, func() {
			v := ui.NewAsync(nil, func(ctx context.Context, _ int) (meter.ContextSnapshot, error) {
				select {
				case <-ready:
					return meter.ContextSnapshot{
						Used:    meter.ContextAmount{Amount: 42, Known: true},
						Window:  meter.ContextAmount{Amount: 100, Known: true},
						Percent: "42%",
					}, nil
				case <-ctx.Done():
					return meter.ContextSnapshot{}, ctx.Err()
				}
			})
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				meter.ContextRing(v)
				meter.ContextPercent(v)
				meter.ContextUsage(v, nil)
				meter.ContextWindow(v, meter.ContextWindowOptions{ReduceMotion: true})
				meter.ContextCapacityTrack(v)
			})
		}, testkit.WithSize(500, 840))
		synctest.Wait()
		h.SettleFrames(3)
		if h.Tester.HasText("42%") {
			t.Fatal("occupancy appeared before the snapshot")
		}
		close(ready)
		synctest.Wait()
		h.SettleFrames(4)
		if !h.Tester.HasText("42%") {
			t.Fatalf("missing first occupancy after publication: %v", h.Tester.Texts())
		}
	})
}

func TestMeterWindowFreeSafetyAndFirstReadDependencies(t *testing.T) {
	// Window-free calls must never panic.
	var nilState *meter.ContextCapacityState
	if nilState.Open() || nilState.Expanded() || nilState.AnchorFocused() || nilState.Update(meter.ContextRef{}, meter.ContextSnapshot{}) {
		t.Fatal("nil ContextCapacityState returned unexpected true")
	}
	_ = nilState.Snapshot()
	nilState.SetOpen(true)
	nilState.SetExpanded(true)
	nilState.Close()

	var zeroState meter.ContextCapacityState
	zeroState.SetOpen(true)
	if !zeroState.Open() {
		t.Fatal("zero ContextCapacityState did not track SetOpen outside window")
	}
	zeroState.SetExpanded(true)
	if !zeroState.Expanded() {
		t.Fatal("zero ContextCapacityState did not track SetExpanded outside window")
	}
	zeroState.Close()
	if zeroState.Open() || !zeroState.Expanded() {
		t.Fatal("zero ContextCapacityState Close did not preserve Expanded")
	}
	if zeroState.AnchorFocused() {
		t.Fatal("zero ContextCapacityState AnchorFocused outside window must be false")
	}

	snap := contextTestSnapshot()
	st := meter.NewContextCapacityState(snap)
	if got := st.Snapshot(); got.Used.Amount != 464 {
		t.Fatalf("Snapshot outside window = %v, want 464", got.Used.Amount)
	}
	if r, ok := meter.ContextRatio(snap); !ok || r != 0.464 {
		t.Fatalf("ContextRatio outside window = %v/%t, want 0.464/true", r, ok)
	}
	if col := meter.ContextPercentColor(snap); !col.IsSet() {
		t.Fatal("ContextPercentColor outside window returned unset color")
	}
	if col := meter.ContextPercentColorForTokens(theme.TokensFor(nil), snap); !col.IsSet() {
		t.Fatal("ContextPercentColorForTokens outside window returned unset color")
	}
	if !meter.UsageColor(0).IsSet() || !meter.UsageColorFor(nil, 2).IsSet() {
		t.Fatal("UsageColor/UsageColorFor outside window returned unset color")
	}

	// Public state getters must register reactive dependencies on their very first read.
	var (
		snapReads   int
		openReads   int
		expReads    int
		anchorReads int
	)
	h := testkit.New(t, func() {
		ui.Watch(func() float64 { return st.Snapshot().Used.Amount }, func(_, _ float64) { snapReads++ })
		ui.Watch(st.Open, func(_, _ bool) { openReads++ })
		ui.Watch(st.Expanded, func(_, _ bool) { expReads++ })
		ui.Watch(st.AnchorFocused, func(_, _ bool) { anchorReads++ })
		meter.ContextCapacity(st, nil)
	}, testkit.WithSize(400, 300), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester

	snapBefore, openBefore, expBefore, anchorBefore := snapReads, openReads, expReads, anchorReads
	next := st.Snapshot()
	next.Used.Amount = 500
	if !st.Update(next.Ref, next) {
		t.Fatal("Update rejected")
	}
	st.SetOpen(true)
	st.SetExpanded(true)
	tt.Frame()
	if snapReads <= snapBefore || openReads <= openBefore || expReads <= expBefore {
		t.Fatalf("first-read reactive dependency missed update: snap=%d->%d open=%d->%d exp=%d->%d",
			snapBefore, snapReads, openBefore, openReads, expBefore, expReads)
	}
	st.Close()
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	if anchorReads <= anchorBefore || !st.AnchorFocused() {
		t.Fatalf("AnchorFocused first-read dependency missed focus: %d->%d focused=%t", anchorBefore, anchorReads, st.AnchorFocused())
	}
}

func TestMeterCallerChainedDisabledSurvivesInternalFlip(t *testing.T) {
	ownDis := ui.NewSignal(true)
	open := ui.NewSignal(false)
	winOpen := ui.NewSignal(true)
	compacts := 0
	st := meter.NewContextCapacityState(contextTestSnapshot())
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360), s.Gap(8)).Children(func() {
			meter.CapacityBar(meter.CapacityBarOptions{
				Label:        "Bar",
				Value:        40,
				Capacity:     100,
				DisabledFunc: ownDis.Get,
			}).Disabled(true)
			meter.ReadingRow(meter.ReadingRowOptions{
				Label:        "Row",
				ValueText:    "40%",
				DisabledFunc: ownDis.Get,
				Bar:          meter.CapacityBarOptions{Value: 40, Capacity: 100},
			}).Disabled(true)
			meter.CapacityReading(meter.CapacityReadingOptions{
				Label:        "CapRead",
				ValueText:    "40%",
				DisabledFunc: ownDis.Get,
				Bar:          meter.CapacityBarOptions{Value: 40, Capacity: 100},
			}).Disabled(true)
			meter.UsageMeter(meter.UsageMeterOptions{
				Label:        "Storage",
				Used:         6,
				Limit:        10,
				DisabledFunc: ownDis.Get,
				Segments: []meter.UsageSegment{
					{ID: "docs", Label: "Docs", Value: 4},
					{ID: "cache", Label: "Cache", Value: 2},
				},
			}).Disabled(true)
			meter.ContextUsagePanel(contextPanelSnapshot(), meter.ContextUsageOptions{
				Expanded:     open,
				DisabledFunc: ownDis.Get,
			}).Disabled(true)
			meter.ContextWindow(windowSnapshot(false), meter.ContextWindowOptions{
				Usage:        meter.ContextUsageOptions{Expanded: winOpen},
				DisabledFunc: ownDis.Get,
				OnCompact:    func() { compacts++ },
			}).Disabled(true)
			meter.ContextCapacityWith(st, meter.ContextCapacityOptions{
				DisabledFunc: ownDis.Get,
			}).Disabled(true)
		})
	}, testkit.WithSize(420, 900), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester

	// Flipping internal DisabledFunc true -> false must never re-enable caller-chained .Disabled(true).
	ownDis.Set(false)
	tt.Frame()
	if b, ok := tt.AccessByRole(ui.RoleToggleButton, "Docs, 4.0"); ok {
		tt.ClickAt(ui.Point{X: b.Bounds.X + b.Bounds.W/2, Y: b.Bounds.Y + b.Bounds.H/2})
	}
	if b, ok := tt.AccessByRole(ui.RoleButton, "上下文容量 46.4%"); ok {
		tt.ClickAt(ui.Point{X: b.Bounds.X + b.Bounds.W/2, Y: b.Bounds.Y + b.Bounds.H/2})
	}
	if b, ok := tt.AccessByRole(ui.RoleButton, "压缩上下文"); ok {
		tt.ClickAt(ui.Point{X: b.Bounds.X + b.Bounds.W/2, Y: b.Bounds.Y + b.Bounds.H/2})
	}
	if st.Open() || compacts != 0 || open.Peek() {
		t.Fatalf("caller-chained .Disabled(true) was cleared by internal DisabledFunc flip: capOpen=%t compacts=%d usageOpen=%t",
			st.Open(), compacts, open.Peek())
	}
}

func TestMeterZeroFrameAncestorDisableAndPopoverCrossTreeSubmit(t *testing.T) {
	for _, keepFocus := range []bool{false, true} {
		name := "default"
		if keepFocus {
			name = "keep-focus"
		}
		t.Run(name, func(t *testing.T) {
			for _, targetBtn := range []string{"Compact context", "View full context"} {
				t.Run(targetBtn, func(t *testing.T) {
					ancDis := ui.NewSignal(false)
					st := meter.NewContextCapacityState(contextTestSnapshot())
					reads := 0
					compacts := 0
					h := testkit.New(t, func() {
						col := ui.Column().Style(s.Padding(16), s.Gap(8)).Disabled(ancDis)
						if keepFocus {
							col.KeepFocus()
						}
						col.Children(func() {
							meter.ContextCapacityWith(st, meter.ContextCapacityOptions{
								ReduceMotion: true,
								Read:         func(meter.ContextRead) { reads++ },
								OnCompact:    func() { compacts++ },
							})
						})
					}, testkit.WithSize(460, 520), testkit.WithMode(theme.AppearanceLight))
					tt := h.Tester
					tt.SetLocale("en")
					tt.Frame()

					if err := tt.Click("Context capacity 46.4%"); err != nil {
						t.Fatal(err)
					}
					tt.Frame()
					btn, ok := tt.AccessByRole(ui.RoleButton, targetBtn)
					if !ok {
						t.Fatalf("missing %q inside open popover", targetBtn)
					}
					pt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}
					tt.Press(pt, 0)

					// Disable ancestor with ZERO intermediate frames before Release in floating popover!
					ancDis.Set(true)
					tt.Release(pt)
					if compacts != 0 || reads != 0 || st.Open() {
						t.Fatalf("%s: zero-frame ancestor disable allowed cross-tree popover commit: compacts=%d reads=%d open=%t",
							targetBtn, compacts, reads, st.Open())
					}
				})
			}
		})
	}
}

func assertDisjoint(t *testing.T, a, b ui.Rect) {
	t.Helper()
	if a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H {
		t.Fatalf("expected disjoint hit rects for A and B, got A=%+v B=%+v", a, b)
	}
}

func TestMeterSecondaryAndMiddleButtonCaptureIsolation(t *testing.T) {
	for _, nonPrimary := range []int{1, 2} {
		t.Run("usage-legend-button-"+string(rune('0'+nonPrimary)), func(t *testing.T) {
			// UsageMeter legend buttons A != B.
			o := usageMotionOptions()
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(380)).Children(func() {
					meter.UsageMeter(o)
				})
			}, testkit.WithSize(420, 320), testkit.WithMode(theme.AppearanceLight))
			tt := h.Tester
			a, okA := tt.AccessByRole(ui.RoleToggleButton, "Documents, 4.0 GB")
			b, okB := tt.AccessByRole(ui.RoleToggleButton, "Cache, 2.0 GB")
			if !okA || !okB {
				t.Fatalf("missing legend targets: A=%t B=%t", okA, okB)
			}
			assertDisjoint(t, a.Bounds, b.Bounds)
			ptA := ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2}
			ptB := ui.Point{X: b.Bounds.X + b.Bounds.W/2, Y: b.Bounds.Y + b.Bounds.H/2}

			// Critical steal case: primary pressed on A, non-primary steals on B,
			// primary released ON B (where SDK would fire Click on B without guard),
			// non-primary released LAST on B.
			tt.PressButton(ptA, 0, 1)
			tt.PressButton(ptB, nonPrimary, 1)
			tt.ReleaseButton(ptB, 0)
			tt.ReleaseButton(ptB, nonPrimary)
			tt.Frame()
			if aNow, _ := tt.AccessByRole(ui.RoleToggleButton, "Documents, 4.0 GB"); aNow.Checked {
				t.Fatal("non-primary capture triggered spurious toggle on A")
			}
			if bNow, _ := tt.AccessByRole(ui.RoleToggleButton, "Cache, 2.0 GB"); bNow.Checked {
				t.Fatal("non-primary capture release on ptB triggered spurious toggle on B")
			}

			// Move-away negative case: release primary at ptA, non-primary last at ptB.
			tt.PressButton(ptA, 0, 1)
			tt.PressButton(ptB, nonPrimary, 1)
			tt.ReleaseButton(ptA, 0)
			tt.ReleaseButton(ptB, nonPrimary)
			tt.Frame()
			if aNow, _ := tt.AccessByRole(ui.RoleToggleButton, "Documents, 4.0 GB"); aNow.Checked {
				t.Fatal("move-away sequence toggled A")
			}
			if bNow, _ := tt.AccessByRole(ui.RoleToggleButton, "Cache, 2.0 GB"); bNow.Checked {
				t.Fatal("move-away sequence toggled B")
			}

			// Subsequent legitimate primary click on B and keyboard Space on A both succeed.
			tt.ClickAt(ptB)
			tt.Frame()
			if bNow, _ := tt.AccessByRole(ui.RoleToggleButton, "Cache, 2.0 GB"); !bNow.Checked {
				t.Fatal("legitimate primary click on B failed after steal")
			}
			if err := tt.Focus("Documents, 4.0 GB"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeySpace)
			tt.Frame()
			if aNow, _ := tt.AccessByRole(ui.RoleToggleButton, "Documents, 4.0 GB"); !aNow.Checked {
				t.Fatal("follow-up keyboard activation was poisoned after non-primary sequence")
			}
		})

		t.Run("capacity-controls-button-"+string(rune('0'+nonPrimary)), func(t *testing.T) {
			st := meter.NewContextCapacityState(contextTestSnapshot())
			st.SetExpanded(true)
			reads := 0
			compacts := 0
			h := testkit.New(t, func() {
				ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
					ui.ButtonBase().Label("OutsideA").Style(s.Width(80), s.Height(24))
					meter.ContextCapacityWith(st, meter.ContextCapacityOptions{
						ReduceMotion: true,
						Read:         func(meter.ContextRead) { reads++ },
						OnCompact:    func() { compacts++ },
					})
				})
			}, testkit.WithSize(460, 560), testkit.WithMode(theme.AppearanceLight))
			tt := h.Tester
			tt.SetLocale("en")
			tt.Frame()

			// 1. Trigger steal: primary on OutsideA, non-primary on trigger B, primary release ON trigger B.
			outA, ok1 := tt.AccessByRole(ui.RoleButton, "OutsideA")
			trigB, ok2 := tt.AccessByRole(ui.RoleButton, "Context capacity 46.4%")
			if !ok1 || !ok2 {
				t.Fatalf("missing trigger steal targets: out=%v trig=%v", ok1, ok2)
			}
			assertDisjoint(t, outA.Bounds, trigB.Bounds)
			pOut := ui.Point{X: outA.Bounds.X + outA.Bounds.W/2, Y: outA.Bounds.Y + outA.Bounds.H/2}
			pTrig := ui.Point{X: trigB.Bounds.X + trigB.Bounds.W/2, Y: trigB.Bounds.Y + trigB.Bounds.H/2}
			tt.PressButton(pOut, 0, 1)
			tt.PressButton(pTrig, nonPrimary, 1)
			tt.ReleaseButton(pTrig, 0)
			tt.ReleaseButton(pTrig, nonPrimary)
			tt.Frame()
			if st.Open() {
				t.Fatal("steal on capacity trigger opened popover")
			}

			// Open popover legitimately.
			tt.ClickAt(pTrig)
			tt.Frame()
			if !st.Open() {
				t.Fatal("legitimate click did not open popover")
			}

			// 2. Full-read (A) -> Compact (B) with primary released ON ptB.
			fullBtn, okF := tt.AccessByRole(ui.RoleButton, "View full context")
			compBtn, okC := tt.AccessByRole(ui.RoleButton, "Compact context")
			if !okF || !okC {
				t.Fatalf("missing popover buttons: full=%t compact=%t", okF, okC)
			}
			assertDisjoint(t, fullBtn.Bounds, compBtn.Bounds)
			ptF := ui.Point{X: fullBtn.Bounds.X + fullBtn.Bounds.W/2, Y: fullBtn.Bounds.Y + fullBtn.Bounds.H/2}
			ptC := ui.Point{X: compBtn.Bounds.X + compBtn.Bounds.W/2, Y: compBtn.Bounds.Y + compBtn.Bounds.H/2}

			tt.PressButton(ptF, 0, 1)
			tt.PressButton(ptC, nonPrimary, 1)
			tt.ReleaseButton(ptC, 0)
			tt.ReleaseButton(ptC, nonPrimary)
			tt.Frame()
			if reads != 0 || compacts != 0 || !st.Open() {
				t.Fatalf("steal onto Compact fired action or closed popover: reads=%d compacts=%d open=%t", reads, compacts, st.Open())
			}

			// 3. Compact (A) -> Full-read (B) with primary released ON ptF.
			tt.PressButton(ptC, 0, 1)
			tt.PressButton(ptF, nonPrimary, 1)
			tt.ReleaseButton(ptF, 0)
			tt.ReleaseButton(ptF, nonPrimary)
			tt.Frame()
			if reads != 0 || compacts != 0 {
				t.Fatalf("steal onto FullRead fired action: reads=%d compacts=%d", reads, compacts)
			}

			// 4. Category read row (B) steal from Compact (A) with primary released ON category row.
			catBtn, okCat := tt.AccessByRole(ui.RoleButton, "工具定义, ≈100, 估算, 10%")
			if !okCat {
				t.Fatal("missing readable category row")
			}
			assertDisjoint(t, compBtn.Bounds, catBtn.Bounds)
			ptCat := ui.Point{X: catBtn.Bounds.X + catBtn.Bounds.W/2, Y: catBtn.Bounds.Y + catBtn.Bounds.H/2}
			tt.PressButton(ptC, 0, 1)
			tt.PressButton(ptCat, nonPrimary, 1)
			tt.ReleaseButton(ptCat, 0)
			tt.ReleaseButton(ptCat, nonPrimary)
			tt.Frame()
			if reads != 0 {
				t.Fatalf("steal onto category row fired read: reads=%d", reads)
			}

			// 5. Subsequent legitimate primary click on category row AND keyboard Space on full-read succeed.
			tt.ClickAt(ptCat)
			if reads != 1 {
				t.Fatalf("legitimate primary click on category failed: reads=%d", reads)
			}
			if err := tt.Focus("View full context"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeySpace)
			if reads != 2 {
				t.Fatalf("follow-up keyboard read poisoned: reads=%d, want 2", reads)
			}
		})

		t.Run("window-category-disclosure-button-"+string(rune('0'+nonPrimary)), func(t *testing.T) {
			open := ui.NewSignal(true)
			catOpen := ui.NewSignal(true)
			snap := contextPanelSnapshot()
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(420), s.Padding(8), s.Gap(8)).Children(func() {
					ui.ButtonBase().Label("WindowSiblingA").Style(s.Width(100), s.Height(24))
					meter.ContextWindow(snap, meter.ContextWindowOptions{
						Usage:              meter.ContextUsageOptions{Expanded: open, ReduceMotion: true},
						CategoriesExpanded: catOpen,
						ReduceMotion:       true,
					})
				})
			}, testkit.WithSize(460, 620), testkit.WithMode(theme.AppearanceLight))
			tt := h.Tester
			tt.SetLocale("en")
			tt.Frame()
			sibA, okA := tt.AccessByRole(ui.RoleButton, "WindowSiblingA")
			discB, okB := tt.AccessByRole(ui.RoleDisclosure, "Context categories")
			if !okA || !okB {
				t.Fatalf("missing disclosure targets: A=%t B=%t", okA, okB)
			}
			assertDisjoint(t, sibA.Bounds, discB.Bounds)
			ptA := ui.Point{X: sibA.Bounds.X + sibA.Bounds.W/2, Y: sibA.Bounds.Y + sibA.Bounds.H/2}
			ptB := ui.Point{X: discB.Bounds.X + discB.Bounds.W/2, Y: discB.Bounds.Y + discB.Bounds.H/2}

			tt.PressButton(ptA, 0, 1)
			tt.PressButton(ptB, nonPrimary, 1)
			tt.ReleaseButton(ptB, 0)
			tt.ReleaseButton(ptB, nonPrimary)
			tt.Frame()
			if !catOpen.Peek() {
				t.Fatal("steal toggled ContextWindow Categories disclosure")
			}

			// Legitimate primary click works afterwards.
			tt.ClickAt(ptB)
			tt.Frame()
			if catOpen.Peek() {
				t.Fatal("legitimate click on Categories disclosure failed after steal")
			}
		})
	}
}

func TestMeterSameDispatchOwnerSwapAndDynamicNilIsolation(t *testing.T) {
	t.Run("state-owner-swap-during-press", func(t *testing.T) {
		v1 := contextTestSnapshot()
		v1.Ref.Session = "s1"
		v2 := contextTestSnapshot()
		v2.Ref.Session = "s2"
		s1 := meter.NewContextCapacityState(v1)
		s2 := meter.NewContextCapacityState(v2)
		active := ui.NewSignal(s1)
		h := testkit.New(t, func() {
			meter.ContextCapacityWith(nil, meter.ContextCapacityOptions{
				StateFunc:    active.Get,
				ReduceMotion: true,
			})
		}, testkit.WithSize(420, 400), testkit.WithMode(theme.AppearanceLight))
		tt := h.Tester
		tt.SetLocale("en")
		tt.Frame()
		trig, ok := tt.AccessByRole(ui.RoleButton, "Context capacity 46.4%")
		if !ok {
			t.Fatal("missing trigger")
		}
		pt := ui.Point{X: trig.Bounds.X + trig.Bounds.W/2, Y: trig.Bounds.Y + trig.Bounds.H/2}

		// A -> B swap before release must block stale toggle.
		tt.Press(pt, 0)
		active.Set(s2)
		tt.Release(pt)
		if s1.Open() || s2.Open() {
			t.Fatalf("owner swap A->B leaked trigger toggle: s1=%t s2=%t", s1.Open(), s2.Open())
		}

		// A -> nil -> A round-trip before release must also block stale toggle.
		tt.Frame()
		tt.Press(pt, 0)
		active.Set(nil)
		active.Set(s2)
		tt.Release(pt)
		if s2.Open() {
			t.Fatal("owner swap A->nil->A leaked trigger toggle")
		}
	})

	t.Run("dynamic-nil-never-falls-back-to-static", func(t *testing.T) {
		staticRef := 50.0
		staticBuf := meter.ContextAmount{Known: true, Amount: 10, Text: "10"}
		staticExp := ui.NewSignal(false)
		staticCatExp := ui.NewSignal(false)
		st := meter.NewContextCapacityState(contextTestSnapshot())
		st.SetOpen(true)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(360), s.Gap(8)).Children(func() {
				meter.CapacityBar(meter.CapacityBarOptions{
					Value:         40,
					Capacity:      100,
					Reference:     &staticRef,
					ReferenceFunc: func() *float64 { return nil },
				})
				meter.ContextUsagePanel(contextPanelSnapshot(), meter.ContextUsageOptions{
					Expanded:     staticExp,
					ExpandedFunc: func() *ui.Signal[bool] { return nil },
					Buffer:       &staticBuf,
					BufferFunc:   func() *meter.ContextAmount { return nil },
				})
				meter.ContextWindow(windowSnapshot(false), meter.ContextWindowOptions{
					Usage:                  meter.ContextUsageOptions{Expanded: staticExp, ExpandedFunc: func() *ui.Signal[bool] { return nil }},
					CategoriesExpanded:     staticCatExp,
					CategoriesExpandedFunc: func() *ui.Signal[bool] { return nil },
					OnCompact:              func() { t.Fatal("static OnCompact called despite nil OnCompactFunc") },
					OnCompactFunc:          func() func() { return nil },
				})
				meter.ContextCapacityWith(st, meter.ContextCapacityOptions{
					StateFunc:     func() *meter.ContextCapacityState { return nil },
					Read:          func(meter.ContextRead) { t.Fatal("static Read called despite nil ReadFunc") },
					ReadFunc:      func() func(meter.ContextRead) { return nil },
					OnCompact:     func() { t.Fatal("static OnCompact called despite nil OnCompactFunc") },
					OnCompactFunc: func() func() { return nil },
					Buffer:        &staticBuf,
					BufferFunc:    func() *meter.ContextAmount { return nil },
				})
			})
		}, testkit.WithSize(420, 900), testkit.WithMode(theme.AppearanceLight))
		tt := h.Tester
		if tt.HasText("预留缓冲") {
			t.Fatal("nil BufferFunc fell back to static Buffer")
		}
		if tt.HasText("压缩上下文") {
			t.Fatal("nil OnCompactFunc fell back to static OnCompact")
		}
		if tt.HasText("46.4%") {
			t.Fatal("nil StateFunc fell back to static state")
		}
		if !tt.HasText("记忆文件") {
			t.Fatal("nil ExpandedFunc fell back to static collapsed Expanded signal")
		}
		if !tt.HasText("Messages") {
			t.Fatal("nil CategoriesExpandedFunc fell back to static collapsed CategoriesExpanded signal")
		}
	})
}

func TestMeterPurePaintBudgetAndImmediateZeroTimersOnStop(t *testing.T) {
	type stopCase struct {
		name  string
		stop  func(tt *ui.Tester, dis, hid *ui.Signal[bool], scroll *ui.ScrollState)
		check func(tt *ui.Tester)
	}
	stops := []stopCase{
		{"Disabled", func(tt *ui.Tester, dis, _ *ui.Signal[bool], _ *ui.ScrollState) { dis.Set(true); tt.Frame() }, nil},
		{"WindowInactive", func(tt *ui.Tester, _, _ *ui.Signal[bool], _ *ui.ScrollState) { tt.SetWindowActive(false) }, nil},
		{"WindowHidden", func(tt *ui.Tester, _, _ *ui.Signal[bool], _ *ui.ScrollState) { tt.SetWindowHidden(true) }, nil},
		{"ReduceMotion", func(tt *ui.Tester, _, _ *ui.Signal[bool], _ *ui.ScrollState) {
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
		}, nil},
		{"Offscreen", func(tt *ui.Tester, _, _ *ui.Signal[bool], scroll *ui.ScrollState) {
			scroll.ScrollTo(0, scroll.MaxY())
			tt.Frame()
		}, nil},
		{"Hidden", func(tt *ui.Tester, _, hid *ui.Signal[bool], _ *ui.ScrollState) { hid.Set(true); tt.Frame() }, nil},
	}

	for _, sc := range stops {
		t.Run("grid/"+sc.name, func(t *testing.T) {
			dis := ui.NewSignal(false)
			hid := ui.NewSignal(false)
			scroll := ui.NewScrollState()
			v := windowSnapshot(false)
			o := windowOptions(nil)
			o.Compaction = meter.ContextCompaction{
				ID:      "c1",
				Phase:   meter.ContextCompactionRunning,
				Targets: []meter.ContextCompactionTarget{{CategoryID: "messages", Amount: 215000}},
			}
			h := testkit.New(t, func() {
				ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(scroll).Scrollbars(false).Children(func() {
					ui.Column().Style(s.Width(340), s.NoShrink(true)).Disabled(dis).Hidden(hid).Children(func() {
						meter.ContextWindow(v, o)
					})
					ui.Box().Style(s.Height(800), s.NoShrink(true))
				})
			}, testkit.WithSize(380, 480), testkit.WithMode(theme.AppearanceLight))
			tt := h.Tester
			tt.Frame()

			// Pure-paint steady-state animation budget: Made == 0, Measured == 0.
			h.AssertBudget("grid-running", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
				tt.Advance(240 * time.Millisecond)
			})

			sc.stop(tt, dis, hid, scroll)
			if tt.Timers() != 0 || tt.FrameRequested() || tt.Animating() {
				t.Fatalf("first observation after %s still active: timers=%d req=%t anim=%t",
					sc.name, tt.Timers(), tt.FrameRequested(), tt.Animating())
			}
			tt.Advance(2 * time.Second)
			if tt.Timers() != 0 || tt.FrameRequested() || tt.Animating() {
				t.Fatalf("timers renewed after %s: timers=%d req=%t anim=%t",
					sc.name, tt.Timers(), tt.FrameRequested(), tt.Animating())
			}
		})
	}
}

func TestMeterDynamicThemedAndSymbolicColors(t *testing.T) {
	redAccent := s.RGB(220, 38, 38)
	greenAccent := s.RGB(22, 163, 74)
	blueAccent := s.RGB(37, 99, 235)

	lightTheme := *theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Theme
	lightTheme.Accent = redAccent
	darkTheme := *theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Theme
	darkTheme.Accent = greenAccent
	oledTheme := *theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme
	oledTheme.Accent = blueAccent
	subTheme := ui.NewSignal(&lightTheme)

	snapTrack := meter.ContextSnapshot{
		Used:                 meter.ContextAmount{Known: true, Amount: 100},
		Window:               meter.ContextAmount{Known: true, Amount: 100},
		CategoriesComparable: true,
		Categories: []meter.ContextCategory{
			{ID: "sym", Name: "Sym", Value: meter.ContextAmount{Known: true, Amount: 100}, Color: s.Palette.Accent},
		},
	}
	snapRing := meter.ContextSnapshot{
		Used:   meter.ContextAmount{Known: true, Amount: 50},
		Window: meter.ContextAmount{Known: true, Amount: 100},
	}

	var trackHost, ringHost ui.Element
	h := testkit.New(t, func() {
		ui.Themed(subTheme).Children(func() {
			ui.Column().Style(s.Width(320), s.Gap(8), s.Padding(8)).Children(func() {
				meter.CapacityBar(meter.CapacityBarOptions{
					Label:        "SymbolicBar",
					Value:        100,
					Capacity:     100,
					Color:        s.Palette.Accent,
					ReduceMotion: true,
				})
				meter.UsageMeter(meter.UsageMeterOptions{
					Label:        "SymbolicUsage",
					Used:         10,
					Limit:        10,
					Compact:      true,
					ReduceMotion: true,
					Segments:     []meter.UsageSegment{{ID: "a", Label: "A", Value: 10, Color: s.Palette.Accent}},
				})
				trackHost = ui.Box().Style(s.Width(s.Fill)).Children(func() {
					meter.ContextCapacityTrack(snapTrack)
				})
				ringHost = ui.Box().Children(func() {
					meter.ContextRing(snapRing)
				})
			})
		})
	}, testkit.WithSize(360, 300), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	tt.SetLocale("en")
	tt.Frame()

	checkPixel := func(stage, what string, x, y int, want s.Color) {
		t.Helper()
		px := tt.Image().RGBAAt(x, y)
		if px.R == 0 && px.G == 0 && px.B == 0 {
			t.Fatalf("%s %s: symbolic s.Palette.Accent quantized to black", stage, what)
		}
		if px.R != want.R || px.G != want.G || px.B != want.B {
			t.Fatalf("%s %s: pixel(%d,%d) = %v, want %v", stage, what, x, y, px, want)
		}
	}

	checkRingHue := func(stage string, r ui.Rect, want s.Color) {
		t.Helper()
		img := tt.Image()
		b := img.Bounds()
		x0 := max(b.Min.X, int(r.X))
		y0 := max(b.Min.Y, int(r.Y))
		x1 := min(b.Max.X, int(r.X+r.W))
		y1 := min(b.Max.Y, int(r.Y+r.H))
		bestDiff := 1 << 30
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				px := img.RGBAAt(x, y)
				dr := int(px.R) - int(want.R)
				dg := int(px.G) - int(want.G)
				db := int(px.B) - int(want.B)
				if dr < 0 {
					dr = -dr
				}
				if dg < 0 {
					dg = -dg
				}
				if db < 0 {
					db = -db
				}
				if d := dr + dg + db; d < bestDiff {
					bestDiff = d
				}
			}
		}
		// Antialiased 2px ring stroke pixels must match the active live Accent closely.
		if bestDiff > 40 {
			t.Fatalf("%s ContextRing: no ring arc pixel matched live Accent %v (best L1 diff=%d) in %+v", stage, want, bestDiff, r)
		}
	}

	checkAll := func(stage string, active *ui.Theme, want s.Color) {
		t.Helper()
		bar, ok := tt.AccessByRole(ui.RoleMeter, "SymbolicBar · 100.0%")
		if !ok {
			t.Fatalf("%s: missing SymbolicBar", stage)
		}
		checkPixel(stage, "CapacityBar", int(bar.Bounds.X+bar.Bounds.W/2), int(bar.Bounds.Y+bar.Bounds.H/2), want)

		usage, ok := tt.AccessByRole(ui.RoleMeter, "SymbolicUsage · 100.0% · Approaching the limit")
		if !ok {
			t.Fatalf("%s: missing SymbolicUsage", stage)
		}
		checkPixel(stage, "UsageMeter", int(usage.Bounds.X+usage.Bounds.W/2), int(usage.Bounds.Y+usage.Bounds.H/2), want)

		if trackHost.Valid() {
			tr := trackHost.Bounds()
			checkPixel(stage, "ContextCapacityTrack", int(tr.X+tr.W/2), int(tr.Y+tr.H/2), want)
		}
		if ringHost.Valid() {
			rr := ringHost.Bounds()
			if rr.W <= 0 || rr.H <= 0 {
				t.Fatalf("%s: ContextRing has zero bounds %+v", stage, rr)
			}
			ringWant := active.Resolve(theme.TokensPtrFor(active).Status.Success.Mark)
			checkRingHue(stage, rr, ringWant)
		}
	}

	// Initial light red Accent.
	checkAll("light-initial", &lightTheme, redAccent)

	// Switch to dark green Accent: assert exact Accent on Frame 1, then Frame 2 stability.
	subTheme.Set(&darkTheme)
	tt.Frame()
	checkAll("dark-frame-1", &darkTheme, greenAccent)
	tt.Frame()
	checkAll("dark-frame-2", &darkTheme, greenAccent)

	// Switch to OLED blue Accent: assert exact Accent on Frame 1, then Frame 2 stability.
	subTheme.Set(&oledTheme)
	tt.Frame()
	checkAll("oled-frame-1", &oledTheme, blueAccent)
	tt.Frame()
	checkAll("oled-frame-2", &oledTheme, blueAccent)

	// Round-trip A -> B -> A back to light red Accent on Frame 1.
	subTheme.Set(&lightTheme)
	tt.Frame()
	checkAll("light-return-frame-1", &lightTheme, redAccent)
}

func TestMeterExternalSliceCloningConstantFuncsRTLAndLiveLocale(t *testing.T) {
	segs := []meter.UsageSegment{{ID: "docs", Label: "Documents", Value: 6}}
	snap := contextPanelSnapshot()
	targets := []meter.ContextCompactionTarget{{CategoryID: "tools", Amount: 10}}
	st := meter.NewContextCapacityState(contextTestSnapshot())

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(380), s.Gap(8)).Children(func() {
			meter.ReadingRow(meter.ReadingRowOptions{
				LabelFunc:     func() string { return "Quota" },
				ValueTextFunc: func() string { return "60%" },
				Bar:           meter.CapacityBarOptions{ValueFunc: func() float64 { return 60 }, CapacityFunc: func() float64 { return 100 }},
			})
			meter.UsageMeter(meter.UsageMeterOptions{
				LabelFunc:    func() string { return "Storage" },
				UsedFunc:     func() float64 { return 6 },
				LimitFunc:    func() float64 { return 10 },
				Segments:     segs,
				ReduceMotion: true,
			})
			meter.ContextWindow(snap, meter.ContextWindowOptions{
				Compaction:   meter.ContextCompaction{Phase: meter.ContextCompactionRunning, Targets: targets},
				ReduceMotion: true,
			})
			meter.ContextCapacityWith(st, meter.ContextCapacityOptions{
				ReduceMotion: true,
			})
		})
	}, testkit.WithSize(420, 760), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester

	// Mutating caller slices after mount must not corrupt cloned snapshots.
	segs[0].Label = "MutatedSegment"
	snap.Categories[0].Name = "MutatedCategory"
	targets[0].CategoryID = "mutated"
	tt.Frame()
	if tt.HasText("MutatedSegment") || tt.HasText("MutatedCategory") {
		t.Fatal("mutating caller-owned slices corrupted rendered meter state")
	}

	// RTL mirroring flips leading label and trailing value order.
	lblLTR, ok1 := tt.Find("Quota")
	valLTR, ok2 := tt.Find("60%")
	if !ok1 || !ok2 || lblLTR.X >= valLTR.X {
		t.Fatalf("LTR ReadingRow layout invalid: lbl=%+v val=%+v", lblLTR, valLTR)
	}
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	lblRTL, _ := tt.Find("Quota")
	valRTL, _ := tt.Find("60%")
	if lblRTL.X <= valRTL.X {
		t.Fatalf("RTL ReadingRow did not mirror leading/trailing order: lbl=%+v val=%+v", lblRTL, valRTL)
	}

	// Live locale switching updates built-in copy dynamically.
	if !tt.HasText("上下文") {
		t.Fatal("missing initial zh-Hans copy")
	}
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasText("Context") || !slices.Contains(tt.Texts(), "Context") {
		t.Fatalf("live locale switch to en did not update copy: %v", tt.Texts())
	}
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasText("上下文") {
		t.Fatalf("live locale switch back to zh-Hans did not update copy: %v", tt.Texts())
	}
}

func TestMeterWideClippedReserveHatchAndRowThresholdBounded(t *testing.T) {
	// Verify full-track reserved buffer and full-row threshold render cleanly
	// without hanging even inside a wide non-shrinking subtree under a 320px viewport.
	reserveSnap := meter.ContextSnapshot{
		Used:      meter.ContextAmount{Known: true, Amount: 0, Text: "0"},
		Window:    meter.ContextAmount{Known: true, Amount: 100, Text: "100"},
		Remaining: meter.ContextAmount{Known: true, Amount: 0, Text: "0"},
	}
	buf := meter.ContextAmount{Known: true, Amount: 100, Text: "100"}
	winSnap := contextPanelSnapshot()
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Width(320), s.Height(360)).Children(func() {
			ui.Column().Style(s.Width(float32(1<<20)), s.NoShrink(true), s.Gap(8)).Children(func() {
				meter.ContextUsagePanel(reserveSnap, meter.ContextUsageOptions{
					Buffer:       &buf,
					ReduceMotion: true,
				})
				meter.ContextWindow(winSnap, meter.ContextWindowOptions{
					Threshold:    0.5,
					ReduceMotion: true,
				})
			})
		})
	}, testkit.WithSize(320, 360), testkit.WithMode(theme.AppearanceLight))
	h.Tester.Frame()
}

func TestMeterCompactionEntriesLockContextRefAcrossUpdatesAndSwaps(t *testing.T) {
	t.Run("window_session_swap_ref_roundtrip_and_revoke", func(t *testing.T) {
		snapA := contextPanelSnapshot()
		snapA.Ref = meter.ContextRef{Program: "app", Session: "sessA", Window: "w1", Snapshot: "s1", Request: "r1"}
		snapB := contextPanelSnapshot()
		snapB.Ref = meter.ContextRef{Program: "app", Session: "sessB", Window: "w1", Snapshot: "s2", Request: "r2"}
		snapSig := ui.NewSignalFunc(snapA, nil)
		open := ui.NewSignal(true)
		callsA, callsB := 0, 0
		cbSig := ui.NewSignalFunc(func() { callsA++ }, nil)

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Padding(8)).Children(func() {
				meter.ContextWindow(snapSig, meter.ContextWindowOptions{
					Usage:         meter.ContextUsageOptions{Expanded: open, ReduceMotion: true},
					OnCompactFunc: cbSig.Get,
					ReduceMotion:  true,
				})
			})
		}, testkit.WithSize(460, 620), testkit.WithMode(theme.AppearanceLight))
		tt := h.Tester
		tt.SetLocale("en")
		tt.Frame()

		btn, ok := tt.AccessByRole(ui.RoleButton, "Compact context")
		if !ok {
			t.Fatal("missing ContextWindow Compact button")
		}
		pt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}

		// 1. Hold on sessA, swap session A -> B and callback A -> B: zero calls to either.
		tt.Press(pt, 0)
		snapSig.Set(snapB)
		cbSig.Set(func() { callsB++ })
		tt.Release(pt)
		if callsA != 0 || callsB != 0 {
			t.Fatalf("ContextWindow Compact fired across Session swap: A=%d B=%d", callsA, callsB)
		}
		tt.Frame()

		// 2. Ref round-trip B -> A -> B inside one press: zero calls.
		tt.Press(pt, 0)
		snapSig.Set(snapA)
		snapSig.Set(snapB)
		tt.Release(pt)
		if callsA != 0 || callsB != 0 {
			t.Fatalf("ContextWindow Compact fired across Ref round-trip: A=%d B=%d", callsA, callsB)
		}
		tt.Frame()

		// 3. Callback revocation mid-press: zero calls.
		tt.Press(pt, 0)
		cbSig.Set(nil)
		tt.Release(pt)
		if callsB != 0 {
			t.Fatalf("ContextWindow Compact fired after callback revoked: B=%d", callsB)
		}
		cbSig.Set(func() { callsB++ })
		tt.Frame()

		// 4. Fresh press on current snapshot B succeeds cleanly.
		btn, _ = tt.AccessByRole(ui.RoleButton, "Compact context")
		pt = ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}
		tt.ClickAt(pt)
		if callsB != 1 {
			t.Fatalf("ContextWindow Compact fresh press failed: B=%d, want 1", callsB)
		}
	})

	t.Run("capacity_same_host_update_ref_roundtrip_and_revoke", func(t *testing.T) {
		snapA := contextTestSnapshot()
		snapA.Ref = meter.ContextRef{Program: "p", Session: "s1", Window: "w1", Snapshot: "snapA", Request: "reqA"}
		snapB := contextTestSnapshot()
		snapB.Ref = meter.ContextRef{Program: "p", Session: "s1", Window: "w1", Snapshot: "snapB", Request: "reqB"}
		st := meter.NewContextCapacityState(snapA)
		st.SetOpen(true)
		calls := 0
		cbSig := ui.NewSignalFunc(func() { calls++ }, nil)

		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				meter.ContextCapacityWith(st, meter.ContextCapacityOptions{
					OnCompactFunc: cbSig.Get,
					ReduceMotion:  true,
				})
			})
		}, testkit.WithSize(460, 520), testkit.WithMode(theme.AppearanceLight))
		tt := h.Tester
		tt.SetLocale("en")
		tt.Frame()

		btn, ok := tt.AccessByRole(ui.RoleButton, "Compact context")
		if !ok {
			t.Fatal("missing Capacity Compact button")
		}
		pt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}

		// 1. Hold Compact on snapA, same host Update(snapA -> snapB): neither calls callback nor closes popover!
		tt.Press(pt, 0)
		if !st.Update(snapA.Ref, snapB) {
			t.Fatal("Update snapA -> snapB failed")
		}
		tt.Release(pt)
		if calls != 0 || !st.Open() {
			t.Fatalf("Capacity Compact committed across same-host Ref Update: calls=%d open=%t", calls, st.Open())
		}
		tt.Frame()

		// 2. Same-host Ref round-trip snapB -> snapA -> snapB while held: neither calls nor closes.
		tt.Press(pt, 0)
		if !st.Update(snapB.Ref, snapA) || !st.Update(snapA.Ref, snapB) {
			t.Fatal("Ref round-trip Update failed")
		}
		tt.Release(pt)
		if calls != 0 || !st.Open() {
			t.Fatalf("Capacity Compact committed across Ref round-trip: calls=%d open=%t", calls, st.Open())
		}
		tt.Frame()

		// 3. Callback revocation mid-press: neither calls nor closes.
		tt.Press(pt, 0)
		cbSig.Set(nil)
		tt.Release(pt)
		if calls != 0 || !st.Open() {
			t.Fatalf("Capacity Compact committed after callback revoked: calls=%d open=%t", calls, st.Open())
		}
		cbSig.Set(func() { calls++ })
		tt.Frame()

		// 4. Fresh press on current snapB commits and closes popover.
		btn, _ = tt.AccessByRole(ui.RoleButton, "Compact context")
		pt = ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}
		tt.ClickAt(pt)
		tt.Frame()
		if calls != 1 || st.Open() {
			t.Fatalf("Capacity Compact fresh press failed: calls=%d open=%t", calls, st.Open())
		}
	})
}

func TestMeterCapacitySwitchBetweenTwoAlreadyOpenStates(t *testing.T) {
	snapA := contextTestSnapshot()
	snapA.Ref = meter.ContextRef{Program: "p", Session: "sessA", Window: "w1", Snapshot: "sA"}
	snapA.Categories = []meter.ContextCategory{
		{ID: "catA", Name: "AlphaOnly", Percent: "20%", Value: meter.ContextAmount{Known: true, Amount: 20, Text: "20k"}, Readable: true},
	}
	snapB := contextTestSnapshot()
	snapB.Ref = meter.ContextRef{Program: "p", Session: "sessB", Window: "w1", Snapshot: "sB"}
	snapB.Categories = []meter.ContextCategory{
		{ID: "catB", Name: "BetaOnly", Percent: "30%", Value: meter.ContextAmount{Known: true, Amount: 30, Text: "30k"}, Readable: true},
	}

	stA := meter.NewContextCapacityState(snapA)
	stA.SetOpen(true)
	stA.SetExpanded(true)

	stB := meter.NewContextCapacityState(snapB)
	stB.SetOpen(true)
	stB.SetExpanded(true)

	activeSt := ui.NewSignal(stA)
	var reads []meter.ContextRead
	compacts := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			meter.ContextCapacityWith(nil, meter.ContextCapacityOptions{
				StateFunc:    activeSt.Get,
				Read:         func(r meter.ContextRead) { reads = append(reads, r) },
				OnCompact:    func() { compacts++ },
				ReduceMotion: true,
			})
		})
	}, testkit.WithSize(480, 560), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	tt.SetLocale("en")
	tt.Frame()

	if !tt.HasText("AlphaOnly") {
		t.Fatal("initial open state A missing AlphaOnly")
	}

	// Switch StateFunc A -> B while BOTH A and B are already Open(true)!
	activeSt.Set(stB)
	tt.Frame()
	if tt.HasText("AlphaOnly") || !tt.HasText("BetaOnly") {
		t.Fatalf("after A->B open swap, popover mixed stale A content: texts=%v", tt.Texts())
	}

	// Category read must deliver B's ref, not fail or touch A.
	if err := tt.Click("BetaOnly, 30k, 30%"); err != nil {
		t.Fatal(err)
	}
	// Full read must deliver B's ref.
	if err := tt.Click("View full context"); err != nil {
		t.Fatal(err)
	}
	if len(reads) != 2 || reads[0].Ref != snapB.Ref || reads[0].Category != "catB" || reads[1].Ref != snapB.Ref || reads[1].Category != "" {
		t.Fatalf("reads after A->B open swap did not target B cleanly: %+v", reads)
	}

	// Escape must close ONLY B, leaving A.Open() untouched!
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if stB.Open() || !stA.Open() {
		t.Fatalf("Escape after A->B swap corrupted open state: A=%v B=%v", stA.Open(), stB.Open())
	}

	// Reopen B and test Compact closes ONLY B and fires once.
	stB.SetOpen(true)
	tt.Frame()
	if err := tt.Click("Compact context"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if compacts != 1 || stB.Open() || !stA.Open() {
		t.Fatalf("Compact after A->B swap failed: compacts=%d A=%v B=%v", compacts, stA.Open(), stB.Open())
	}

	// Test closed focused trigger swap transfers AnchorFocused A -> B cleanly, and static Running stays Running.
	stA.SetOpen(false)
	stB.SetOpen(false)
	activeSt2 := ui.NewSignal(stA)
	h2 := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			meter.ContextCapacityWith(nil, meter.ContextCapacityOptions{
				StateFunc:    activeSt2.Get,
				Compaction:   meter.ContextCompaction{Phase: meter.ContextCompactionRunning},
				OnCompact:    func() {},
				ReduceMotion: true,
			})
		})
	}, testkit.WithSize(460, 520), testkit.WithMode(theme.AppearanceLight))
	tt2 := h2.Tester
	tt2.SetLocale("en")
	tt2.Frame()
	tt2.Key(0, ui.KeyTab)
	tt2.Frame()
	if !stA.AnchorFocused() || stB.AnchorFocused() {
		t.Fatalf("initial AnchorFocused mismatch: A=%v B=%v", stA.AnchorFocused(), stB.AnchorFocused())
	}
	activeSt2.Set(stB)
	tt2.Frame()
	if stA.AnchorFocused() || !stB.AnchorFocused() {
		t.Fatalf("AnchorFocused did not transfer to B on closed trigger swap: A=%v B=%v", stA.AnchorFocused(), stB.AnchorFocused())
	}
	// Open B and verify static Running compaction is still observed as Running ("Compacting..." button label, not idle).
	stB.SetOpen(true)
	tt2.Frame()
	if _, ok := tt2.AccessByRole(ui.RoleButton, "Compact context"); ok {
		t.Fatal("static Running compaction degraded to idle label after host swap")
	}
}

func TestMeterSameEventRoundTripOwnerInvalidation(t *testing.T) {
	for _, mode := range []string{"same_event_zero_frame", "zero_flush_in_release", "swap_to_B", "stable_source"} {
		t.Run(mode, func(t *testing.T) {
			stA := meter.NewContextCapacityState(contextTestSnapshot())
			stB := meter.NewContextCapacityState(contextTestSnapshot())
			activeSt := ui.NewSignal(stA)
			catA := ui.NewSignal(true)
			catB := ui.NewSignal(true)
			activeCat := ui.NewSignal(catA)
			winOpen := ui.NewSignal(true)
			snap := contextPanelSnapshot()
			armedZeroFlush := false

			h := testkit.New(t, func() {
				root := ui.Column().Style(s.Width(420), s.Padding(8), s.Gap(8))
				root.ObserveInput(func(in ui.InputEvent) {
					if mode == "zero_flush_in_release" && armedZeroFlush && in.Kind == ui.InputPointerUp && in.Button == 0 {
						armedZeroFlush = false
						activeSt.Set(nil)
						activeSt.Set(stA)
						activeCat.Set(nil)
						activeCat.Set(catA)
					}
					if in.Kind == ui.InputKeyDown && in.Key == ui.KeyF2 {
						switch mode {
						case "same_event_zero_frame":
							activeSt.Set(nil)
							activeSt.Set(stA)
							activeCat.Set(nil)
							activeCat.Set(catA)
						case "swap_to_B":
							activeSt.Set(stB)
							activeCat.Set(catB)
						}
					}
				})
				root.Children(func() {
					meter.ContextCapacityWith(stA, meter.ContextCapacityOptions{
						StateFunc:    activeSt.Get,
						ReduceMotion: true,
					})
					meter.ContextWindow(snap, meter.ContextWindowOptions{
						Usage:                  meter.ContextUsageOptions{Expanded: winOpen, ReduceMotion: true},
						CategoriesExpandedFunc: activeCat.Get,
						ReduceMotion:           true,
					})
				})
			}, testkit.WithSize(460, 620), testkit.WithMode(theme.AppearanceLight))
			tt := h.Tester
			tt.SetLocale("en")
			tt.Frame()

			// 1. Capacity trigger.
			trig, ok := tt.AccessByRole(ui.RoleButton, "Context capacity 46.4%")
			if !ok {
				t.Fatal("missing capacity trigger")
			}
			trigPt := ui.Point{X: trig.Bounds.X + trig.Bounds.W/2, Y: trig.Bounds.Y + trig.Bounds.H/2}
			tt.Press(trigPt, 0)
			if mode == "zero_flush_in_release" {
				armedZeroFlush = true
			} else if mode != "stable_source" {
				tt.KeyPress(0, ui.KeyF2)
			}
			tt.Release(trigPt)
			wantOpen := mode == "stable_source"
			if stA.Open() != wantOpen || stB.Open() {
				t.Fatalf("%s: capacity trigger stA=%v stB=%v, want stA=%v stB=false", mode, stA.Open(), stB.Open(), wantOpen)
			}
			stA.SetOpen(false)
			activeCat.Set(catA)
			tt.Frame()

			// 2. ContextWindow Categories disclosure.
			disc, ok := tt.AccessByRole(ui.RoleDisclosure, "Context categories")
			if !ok {
				t.Fatal("missing Categories disclosure")
			}
			discPt := ui.Point{X: disc.Bounds.X + disc.Bounds.W/2, Y: disc.Bounds.Y + disc.Bounds.H/2}
			tt.Press(discPt, 0)
			if mode == "zero_flush_in_release" {
				armedZeroFlush = true
			} else if mode != "stable_source" {
				tt.KeyPress(0, ui.KeyF2)
			}
			tt.Release(discPt)
			wantCatA := mode != "stable_source"
			if catA.Peek() != wantCatA || !catB.Peek() {
				t.Fatalf("%s: Categories disclosure catA=%v catB=%v, want catA=%v catB=true", mode, catA.Peek(), catB.Peek(), wantCatA)
			}
		})
	}
}

func TestMeterDoneReceiptTimerLifecycleAndPreservation(t *testing.T) {
	t.Run("capacity_closed_and_no_button_schedule_zero_timers", func(t *testing.T) {
		for _, withBtn := range []bool{false, true} {
			st := meter.NewContextCapacityState(contextTestSnapshot())
			comp := ui.NewSignalFunc(meter.ContextCompaction{}, nil)
			var onComp func()
			if withBtn {
				onComp = func() {}
			}
			h := testkit.New(t, func() {
				meter.ContextCapacityWith(st, meter.ContextCapacityOptions{
					CompactionFunc: comp.Get,
					OnCompact:      onComp,
				})
			}, testkit.WithSize(420, 360), testkit.WithMode(theme.AppearanceLight))
			tt := h.Tester
			tt.SetLocale("en")
			tt.Frame()
			comp.Set(meter.ContextCompaction{Phase: meter.ContextCompactionDone, Detail: "Done"})
			tt.Frame()
			if tt.Timers() != 0 || tt.Animating() || tt.FrameRequested() {
				t.Fatalf("withBtn=%v closed popover scheduled Done timer: timers=%d anim=%v req=%v",
					withBtn, tt.Timers(), tt.Animating(), tt.FrameRequested())
			}
		}
	})

	t.Run("window_done_midflight_stops_immediately_and_keeps_receipt", func(t *testing.T) {
		for _, stopKind := range []string{"no_button", "disable", "reduce_motion", "hide", "unmount"} {
			t.Run(stopKind, func(t *testing.T) {
				snap := contextPanelSnapshot()
				open := ui.NewSignal(true)
				dis := ui.NewSignal(false)
				red := ui.NewSignal(false)
				mounted := ui.NewSignal(true)
				comp := ui.NewSignalFunc(meter.ContextCompaction{}, nil)
				var onComp func()
				if stopKind != "no_button" {
					onComp = func() {}
				}
				h := testkit.New(t, func() {
					ui.Show(mounted.Get, func() {
						ui.Column().Style(s.Width(420)).Disabled(dis).Children(func() {
							meter.ContextWindow(snap, meter.ContextWindowOptions{
								Usage:            meter.ContextUsageOptions{Expanded: open},
								CompactionFunc:   comp.Get,
								OnCompact:        onComp,
								ReduceMotionFunc: red.Get,
							})
						})
					})
				}, testkit.WithSize(460, 620), testkit.WithMode(theme.AppearanceLight))
				tt := h.Tester
				tt.SetLocale("en")
				tt.Frame()

				comp.Set(meter.ContextCompaction{
					Phase:    meter.ContextCompactionDone,
					Released: meter.ContextAmount{Known: true, Amount: 12000, Text: "12k"},
				})
				tt.Frame()

				switch stopKind {
				case "no_button":
					// Must already be zero timers without a mounted compact button.
				case "disable":
					dis.Set(true)
					tt.Frame()
				case "reduce_motion":
					red.Set(true)
					tt.Frame()
				case "hide":
					tt.SetWindowHidden(true)
					tt.Frame()
				case "unmount":
					mounted.Set(false)
					tt.Frame()
				}

				if tt.Timers() != 0 || tt.Animating() || tt.FrameRequested() {
					t.Fatalf("%s: expected idle after Done stop, got timers=%d anim=%v req=%v",
						stopKind, tt.Timers(), tt.Animating(), tt.FrameRequested())
				}
				tt.Advance(time.Second)
				if tt.Timers() != 0 || tt.Animating() || tt.FrameRequested() {
					t.Fatalf("%s: timer renewed after +1s: timers=%d anim=%v req=%v",
						stopKind, tt.Timers(), tt.Animating(), tt.FrameRequested())
				}
				if stopKind != "unmount" && stopKind != "hide" {
					if _, ok := tt.AccessByRole(ui.RoleStatus, "Freed 12k"); !ok {
						t.Fatalf("%s: receipt status lost after Done timer stop", stopKind)
					}
				}
			})
		}
	})
}

func TestMeterUsageEscapeBubblesToOuterExpandableCardBothLayouts(t *testing.T) {
	for _, customLayout := range []bool{false, true} {
		name := "default_layout"
		if customLayout {
			name = "custom_layout"
		}
		t.Run(name, func(t *testing.T) {
			cardOpen := ui.NewSignal(true)
			o := usageMotionOptions()
			o.ReduceMotion = true
			if customLayout {
				o.Layout = func(overview, breakdown func()) {
					overview()
					breakdown()
				}
			}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(420), s.Padding(8)).Children(func() {
					card.ExpandableCard(cardOpen, card.ExpandableCardOptions{
						Title: prop.Str("OuterStorageCard"),
					}, func() {
						meter.UsageMeter(o)
					})
				})
			}, testkit.WithSize(460, 420), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt := h.Tester

			// Pin Documents legend item.
			if err := tt.Click("Documents, 4.0 GB"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if doc, _ := tt.AccessByRole(ui.RoleToggleButton, "Documents, 4.0 GB"); !doc.Checked {
				t.Fatal("Documents did not pin on click")
			}

			// First Escape clears pinned inspection; outer card stays open.
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if doc, _ := tt.AccessByRole(ui.RoleToggleButton, "Documents, 4.0 GB"); doc.Checked {
				t.Fatal("first Escape did not clear pinned segment")
			}
			if !cardOpen.Peek() {
				t.Fatal("first Escape collapsed outer ExpandableCard before clearing pin")
			}

			// Second Escape bubbles cleanly to outer ExpandableCard, folding it and focusing its header.
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if cardOpen.Peek() {
				t.Fatal("second Escape did not bubble to collapse outer ExpandableCard")
			}
			if !tt.Focused("OuterStorageCard") {
				t.Fatal("second Escape did not restore focus to OuterStorageCard header")
			}
		})
	}
}

func TestMeterFullReadButtonStealResetsPressedVisualState(t *testing.T) {
	for _, btn := range []int{1, 2} {
		t.Run("button-"+string(rune('0'+btn)), func(t *testing.T) {
			st := meter.NewContextCapacityState(contextTestSnapshot())
			st.SetOpen(true)
			reads := 0
			compacts := 0
			h := testkit.New(t, func() {
				ui.Column().Style(s.Padding(16)).Children(func() {
					meter.ContextCapacityWith(st, meter.ContextCapacityOptions{
						ReduceMotion: true,
						Read:         func(meter.ContextRead) { reads++ },
						OnCompact:    func() { compacts++ },
					})
				})
			}, testkit.WithSize(460, 520), testkit.WithMode(theme.AppearanceLight))
			tt := h.Tester
			tt.SetLocale("en")
			tt.Frame()

			blankPt := ui.Point{X: 450, Y: 510}
			tt.MoveTo(blankPt)
			tt.Frame()
			restingPix := bytes.Clone(tt.Image().Pix)

			fullNode, ok1 := tt.AccessByRole(ui.RoleButton, "View full context")
			compNode, ok2 := tt.AccessByRole(ui.RoleButton, "Compact context")
			if !ok1 || !ok2 {
				t.Fatalf("missing full/compact buttons: %v %v", ok1, ok2)
			}
			ptA := ui.Point{X: fullNode.Bounds.X + fullNode.Bounds.W/2, Y: fullNode.Bounds.Y + fullNode.Bounds.H/2}
			ptB := ui.Point{X: compNode.Bounds.X + compNode.Bounds.W/2, Y: compNode.Bounds.Y + compNode.Bounds.H/2}

			tt.PressButton(ptA, 0, 1)
			tt.PressButton(ptB, btn, 1)
			tt.ReleaseButton(ptB, 0)
			tt.ReleaseButton(ptB, btn)
			tt.MoveTo(blankPt)
			tt.Advance(250 * time.Millisecond)

			if reads != 0 || compacts != 0 {
				t.Fatalf("button=%d steal fired actions: reads=%d compacts=%d", btn, reads, compacts)
			}

			// Even before shifting focus away from fullNode, its corner background
			// must already have cleared any pressed fill.
			bgX, bgY := int(fullNode.Bounds.X)+2, int(fullNode.Bounds.Y)+2
			imgBeforeBlur := tt.Image()
			bgOff := (bgY*imgBeforeBlur.Bounds().Dx() + bgX) * 4
			if !bytes.Equal(restingPix[bgOff:bgOff+4], imgBeforeBlur.Pix[bgOff:bgOff+4]) {
				t.Fatalf("button=%d (before-blur): full-read icon button pressed background stuck at (%d,%d): got=%v want=%v",
					btn, bgX, bgY, imgBeforeBlur.Pix[bgOff:bgOff+4], restingPix[bgOff:bgOff+4])
			}

			// Move focus away from fullNode (the primary press focused it); the
			// entire bounding rect (background + icon ink) must match restingPixels.
			if err := tt.Focus("Compact context"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(250 * time.Millisecond)

			checkResting := func(phase string) {
				t.Helper()
				img := tt.Image()
				b := img.Bounds()
				x0 := max(b.Min.X, int(fullNode.Bounds.X))
				y0 := max(b.Min.Y, int(fullNode.Bounds.Y))
				x1 := min(b.Max.X, int(fullNode.Bounds.X+fullNode.Bounds.W))
				y1 := min(b.Max.Y, int(fullNode.Bounds.Y+fullNode.Bounds.H))
				for y := y0; y < y1; y++ {
					for x := x0; x < x1; x++ {
						off := (y*b.Dx() + x) * 4
						if !bytes.Equal(restingPix[off:off+4], img.Pix[off:off+4]) {
							t.Fatalf("button=%d (%s): full-read icon button visual remained stuck after capture steal at (%d,%d): got=%v want=%v",
								btn, phase, x, y, img.Pix[off:off+4], restingPix[off:off+4])
						}
					}
				}
			}
			checkResting("after-steal-move-off-and-blur")

			// Repeat when fullNode starts focused and focus then shifts to compNode.
			if err := tt.Focus("View full context"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tt.PressButton(ptA, 0, 1)
			tt.PressButton(ptB, btn, 1)
			tt.ReleaseButton(ptB, 0)
			tt.ReleaseButton(ptB, btn)
			tt.MoveTo(blankPt)
			if err := tt.Focus("Compact context"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(250 * time.Millisecond)
			if reads != 0 || compacts != 0 {
				t.Fatalf("button=%d focused steal fired actions: reads=%d compacts=%d", btn, reads, compacts)
			}
			checkResting("after-focused-steal-blur")

			// Subsequent keyboard activation on full-read still works.
			if err := tt.Focus("View full context"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeySpace)
			if reads != 1 {
				t.Fatalf("button=%d: keyboard read failed after steal: reads=%d", btn, reads)
			}
		})
	}
}
