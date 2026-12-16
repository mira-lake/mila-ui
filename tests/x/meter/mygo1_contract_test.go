package meter_test

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/meter"
)

func TestContextMetersWaitForFirstSnapshot(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ready := make(chan struct{})
		st := meter.NewContextCapacityState(meter.ContextSnapshot{})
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
			var latest meter.ContextSnapshot
			var rev uint64
			ui.Watch(func() uint64 {
				latest = v.Get()
				rev++
				return rev
			}, func(_, _ uint64) {
				st.Update(ui.Untrack(st.Snapshot).Ref, latest)
			})
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				meter.ContextRing(v.Get)
				meter.ContextPercent(v.Get)
				meter.ContextUsage(v.Get, nil)
				meter.ContextWindow(st, meter.ContextWindowOptions{})
				meter.ContextCapacityTrack(v.Get)
			})
		}, testkit.WithSize(500, 840), testkit.WithReduceMotion(true))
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
	if nilState.Open() || nilState.Expanded() || nilState.WindowExpanded() || nilState.CategoriesExpanded() || nilState.AnchorFocused() || nilState.Update(meter.ContextRef{}, meter.ContextSnapshot{}) {
		t.Fatal("nil ContextCapacityState returned unexpected true")
	}
	_ = nilState.Snapshot()
	nilState.SetOpen(true)
	nilState.SetExpanded(true)
	nilState.SetWindowExpanded(true)
	nilState.SetCategoriesExpanded(true)
	nilState.Dismiss()

	var zeroState meter.ContextCapacityState
	if !zeroState.WindowExpanded() || !zeroState.CategoriesExpanded() {
		t.Fatal("zero ContextCapacityState should default WindowExpanded and CategoriesExpanded to true")
	}
	zeroState.SetOpen(true)
	if !zeroState.Open() {
		t.Fatal("zero ContextCapacityState did not track SetOpen outside window")
	}
	zeroState.SetExpanded(true)
	if !zeroState.Expanded() {
		t.Fatal("zero ContextCapacityState did not track SetExpanded outside window")
	}
	zeroState.SetWindowExpanded(false)
	zeroState.SetCategoriesExpanded(false)
	if zeroState.WindowExpanded() || zeroState.CategoriesExpanded() {
		t.Fatal("zero ContextCapacityState did not track WindowExpanded/CategoriesExpanded")
	}
	zeroState.Dismiss()
	if zeroState.Open() || !zeroState.Expanded() || zeroState.WindowExpanded() || zeroState.CategoriesExpanded() {
		t.Fatal("zero ContextCapacityState Close did not preserve disclosure preferences")
	}
	if zeroState.AnchorFocused() {
		t.Fatal("zero ContextCapacityState AnchorFocused outside window must be false")
	}

	buf := meter.ContextAmount{Known: true, Amount: 12, Text: "12"}
	snap := contextTestSnapshot()
	snap.Buffer = &buf
	snap.Compaction = meter.ContextCompaction{
		ID:      "c1",
		Phase:   meter.ContextCompactionRunning,
		Targets: []meter.ContextCompactionTarget{{CategoryID: "tools", Amount: 10}},
	}
	st := meter.NewContextCapacityState(snap)
	buf.Amount = 999
	snap.Compaction.Targets[0].Amount = 999
	got := st.Snapshot()
	if got.Used.Amount != 464 || got.Buffer == nil || got.Buffer.Amount != 12 || got.Compaction.Targets[0].Amount != 10 {
		t.Fatalf("NewContextCapacityState did not clone buffer/targets: %+v", got)
	}
	got.Buffer.Amount = 777
	got.Compaction.Targets[0].Amount = 777
	got2 := st.Snapshot()
	if got2.Buffer.Amount != 12 || got2.Compaction.Targets[0].Amount != 10 {
		t.Fatalf("Snapshot() did not return detached buffer/targets: %+v", got2)
	}
	if r, ok := meter.ContextRatio(snap); !ok || r != 0.464 {
		t.Fatalf("ContextRatio outside window = %v/%t, want 0.464/true", r, ok)
	}
	if col := meter.ContextPercentColor(nil, snap); !col.IsSet() {
		t.Fatal("ContextPercentColor(nil) outside window returned unset color")
	}
	if col := meter.ContextPercentColor(theme.TokensPtrFor(nil), snap); !col.IsSet() {
		t.Fatal("ContextPercentColor(tokens) outside window returned unset color")
	}
	if !meter.UsageColor(nil, 0).IsSet() || !meter.UsageColor(theme.TokensPtrFor(nil), 2).IsSet() {
		t.Fatal("UsageColor outside window returned unset color")
	}

	// Public state getters must register reactive dependencies on their very first read.
	var (
		snapReads   int
		openReads   int
		expReads    int
		winExpReads int
		catExpReads int
		anchorReads int
	)
	h := testkit.New(t, func() {
		ui.Watch(func() float64 { return st.Snapshot().Used.Amount }, func(_, _ float64) { snapReads++ })
		ui.Watch(st.Open, func(_, _ bool) { openReads++ })
		ui.Watch(st.Expanded, func(_, _ bool) { expReads++ })
		ui.Watch(st.WindowExpanded, func(_, _ bool) { winExpReads++ })
		ui.Watch(st.CategoriesExpanded, func(_, _ bool) { catExpReads++ })
		ui.Watch(st.AnchorFocused, func(_, _ bool) { anchorReads++ })
		meter.ContextCapacity(st, meter.ContextCapacityOptions{})
	}, testkit.WithSize(400, 300), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester

	snapBefore, openBefore, expBefore, winBefore, catBefore, anchorBefore := snapReads, openReads, expReads, winExpReads, catExpReads, anchorReads
	next := st.Snapshot()
	next.Used.Amount = 500
	if !st.Update(next.Ref, next) {
		t.Fatal("Update rejected")
	}
	st.SetOpen(true)
	st.SetExpanded(true)
	st.SetWindowExpanded(false)
	st.SetCategoriesExpanded(false)
	tt.Frame()
	if snapReads <= snapBefore || openReads <= openBefore || expReads <= expBefore || winExpReads <= winBefore || catExpReads <= catBefore {
		t.Fatalf("first-read reactive dependency missed update: snap=%d->%d open=%d->%d exp=%d->%d win=%d->%d cat=%d->%d",
			snapBefore, snapReads, openBefore, openReads, expBefore, expReads, winBefore, winExpReads, catBefore, catExpReads)
	}
	st.Dismiss()
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	if anchorReads <= anchorBefore || !st.AnchorFocused() {
		t.Fatalf("AnchorFocused first-read dependency missed focus: %d->%d focused=%t", anchorBefore, anchorReads, st.AnchorFocused())
	}
}

func TestMeterDisabledContractAcrossWidgets(t *testing.T) {
	t.Run("CapacityBar", func(t *testing.T) {
		val := ui.NewSignal(40.0)
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return meter.CapacityBar(val, 100.0, meter.CapacityBarOptions{Label: prop.Str("Bar")})
			},
			ChurnInternal: func(h *testkit.Harness) {
				val.Set(70)
				h.Frame()
				val.Set(40)
				h.Frame()
			},
		})
	})

	t.Run("ReadingRow", func(t *testing.T) {
		val := ui.NewSignal(40.0)
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return meter.ReadingRow(val, 100.0, meter.ReadingRowOptions{
					Label:     prop.Str("Row"),
					ValueText: prop.Str("40%"),
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				val.Set(70)
				h.Frame()
				val.Set(40)
				h.Frame()
			},
		})
	})

	t.Run("CapacityReading", func(t *testing.T) {
		val := ui.NewSignal(40.0)
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return meter.CapacityReading(val, 100.0, meter.CapacityReadingOptions{
					Label:     prop.Str("CapRead"),
					ValueText: prop.Str("40%"),
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				val.Set(70)
				h.Frame()
				val.Set(40)
				h.Frame()
			},
		})
	})

	t.Run("UsageMeter", func(t *testing.T) {
		used := ui.NewSignal(6.0)
		segs := []meter.UsageSegment{
			{ID: "docs", Label: "Docs", Value: 4},
			{ID: "cache", Label: "Cache", Value: 2},
		}
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return meter.UsageMeter(used, 10.0, meter.UsageMeterOptions{
					Label:    prop.Str("Storage"),
					Segments: func() []meter.UsageSegment { return segs },
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				used.Set(8.0)
				h.Frame()
				used.Set(6.0)
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				if b, ok := h.AccessByRole(ui.RoleToggleButton, "Docs, 4.0"); ok {
					h.ClickAt(testkit.AccessCenter(b))
					h.MoveTo(ui.Point{X: 355, Y: 175})
				}
			},
		})
	})

	t.Run("ContextUsage", func(t *testing.T) {
		var open *ui.Signal[bool]
		toggles := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				open = ui.NewSignal(false)
				ui.Watch(open.Get, func(next, prev bool) {
					if next != prev {
						toggles++
					}
				})
				return meter.ContextUsage(snapConst(contextPanelSnapshot()), open)
			},
			ChurnInternal: func(h *testkit.Harness) {
				open.Set(true)
				h.Frame()
				open.Set(false)
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				if b, ok := h.AccessByRole(ui.RoleDisclosure, "上下文"); ok {
					h.ClickAt(testkit.AccessCenter(b))
				}
			},
			Fires: func() int { return toggles },
		})
	})

	t.Run("ContextWindow", func(t *testing.T) {
		var st *meter.ContextCapacityState
		toggles := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				st = meter.NewContextCapacityState(windowSnapshot(false))
				ui.Watch(st.WindowExpanded, func(next, prev bool) {
					if next != prev {
						toggles++
					}
				})
				return meter.ContextWindow(st, meter.ContextWindowOptions{
					OnCompact: func() {},
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				orig := st.Snapshot()
				updateState(t, st, func(s *meter.ContextSnapshot) { s.Used.Amount += 1000 })
				h.Frame()
				st.Update(st.Snapshot().Ref, orig)
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				if b, ok := h.AccessByRole(ui.RoleDisclosure, "上下文"); ok {
					h.ClickAt(testkit.AccessCenter(b))
				}
			},
			Fires: func() int { return toggles },
		})
	})

	t.Run("ContextCapacity", func(t *testing.T) {
		var st *meter.ContextCapacityState
		opens := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				st = meter.NewContextCapacityState(contextTestSnapshot())
				ui.Watch(st.Open, func(cur, _ bool) {
					if cur {
						opens++
					}
				})
				return meter.ContextCapacity(st, meter.ContextCapacityOptions{})
			},
			ChurnInternal: func(h *testkit.Harness) {
				orig := st.Snapshot()
				updateState(t, st, func(s *meter.ContextSnapshot) { s.Used.Amount = 480 })
				h.Frame()
				st.Update(st.Snapshot().Ref, orig)
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				if b, ok := h.AccessByRole(ui.RoleButton, ""); ok {
					h.ClickAt(testkit.AccessCenter(b))
				}
			},
			Fires: func() int { return opens },
		})
	})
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
							meter.ContextCapacity(st, meter.ContextCapacityOptions{
								Read:      func(meter.ContextRead) { reads++ },
								OnCompact: func() { compacts++ },
							})
						})
					}, testkit.WithSize(460, 520), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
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
					meter.UsageMeter(6.0, 10.0, o)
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
					meter.ContextCapacity(st, meter.ContextCapacityOptions{
						Read:      func(meter.ContextRead) { reads++ },
						OnCompact: func() { compacts++ },
					})
				})
			}, testkit.WithSize(460, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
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
			st := meter.NewContextCapacityState(contextPanelSnapshot())
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(420), s.Padding(8), s.Gap(8)).Children(func() {
					ui.ButtonBase().Label("WindowSiblingA").Style(s.Width(100), s.Height(24))
					meter.ContextWindow(st, meter.ContextWindowOptions{})
				})
			}, testkit.WithSize(460, 620), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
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
			if !st.CategoriesExpanded() {
				t.Fatal("steal toggled ContextWindow Categories disclosure")
			}

			// Legitimate primary click works afterwards.
			tt.ClickAt(ptB)
			tt.Frame()
			if st.CategoriesExpanded() {
				t.Fatal("legitimate click on Categories disclosure failed after steal")
			}
		})
	}
}

func TestMeterOuterDynamicRemountAndNilSafety(t *testing.T) {
	t.Run("same-state-dynamic-remount-preserves-presentation", func(t *testing.T) {
		st := meter.NewContextCapacityState(contextTestSnapshot())
		st.SetOpen(true)
		st.SetExpanded(true)
		st.SetWindowExpanded(true)
		st.SetCategoriesExpanded(false)
		epoch := ui.NewSignal(0)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(380), s.Padding(8), s.Gap(8)).Children(func() {
				ui.DynamicOn(epoch.Get, func(int) {
					meter.ContextCapacity(st, meter.ContextCapacityOptions{})
					meter.ContextWindow(st, meter.ContextWindowOptions{})
				})
			})
		}, testkit.WithSize(440, 680), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt := h.Tester
		tt.SetLocale("en")
		tt.Frame()

		// Remount both widgets on the exact same ContextCapacityState: old OnCleanup
		// runs AFTER new mount and must not close or wipe the new mount's state.
		epoch.Set(1)
		tt.Frame()
		if !st.Open() || !st.Expanded() || !st.WindowExpanded() || st.CategoriesExpanded() {
			t.Fatalf("DynamicOn remount clobbered shared state: open=%v exp=%v winExp=%v catExp=%v",
				st.Open(), st.Expanded(), st.WindowExpanded(), st.CategoriesExpanded())
		}
		if err := tt.Focus("Context capacity 46.4%"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !st.AnchorFocused() {
			t.Fatal("remounted ContextCapacity trigger lost AnchorFocused binding")
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if st.Open() {
			t.Fatal("remounted ContextCapacity popover failed to dismiss on Escape")
		}
	})

	t.Run("nil-states-and-nil-getters-never-panic", func(t *testing.T) {
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(360), s.Gap(8)).Children(func() {
				if el := meter.ContextCapacity(nil, meter.ContextCapacityOptions{}); el.Valid() {
					t.Fatal("ContextCapacity(nil) must return empty element")
				}
				if el := meter.ContextWindow(nil, meter.ContextWindowOptions{}); el.Valid() {
					t.Fatal("ContextWindow(nil) must return empty element")
				}
				meter.ContextRing(nil)
				meter.ContextPercent(nil)
				meter.ContextUsage(nil, nil)
				meter.ContextCapacityTrack(nil)
				meter.CapacityBar(40.0, 100.0, meter.CapacityBarOptions{})
				meter.ReadingRow(40.0, 100.0, meter.ReadingRowOptions{})
				meter.CapacityReading(40.0, 100.0, meter.CapacityReadingOptions{})
				meter.UsageMeter(40.0, 100.0, meter.UsageMeterOptions{})
			})
		}, testkit.WithSize(420, 600), testkit.WithMode(theme.AppearanceLight))
		h.Frame()
	})
}

func TestMeterPurePaintBudgetAndImmediateZeroTimersOnStop(t *testing.T) {
	type stopCase struct {
		name string
		stop func(tt *ui.Tester, dis, hid *ui.Signal[bool], scroll *ui.ScrollState)
	}
	stops := []stopCase{
		{"Disabled", func(tt *ui.Tester, dis, _ *ui.Signal[bool], _ *ui.ScrollState) { dis.Set(true); tt.Frame() }},
		{"WindowInactive", func(tt *ui.Tester, _, _ *ui.Signal[bool], _ *ui.ScrollState) { tt.SetWindowActive(false) }},
		{"WindowHidden", func(tt *ui.Tester, _, _ *ui.Signal[bool], _ *ui.ScrollState) { tt.SetWindowHidden(true) }},
		{"ReduceMotion", func(tt *ui.Tester, _, _ *ui.Signal[bool], _ *ui.ScrollState) {
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
		}},
		{"Offscreen", func(tt *ui.Tester, _, _ *ui.Signal[bool], scroll *ui.ScrollState) {
			scroll.ScrollTo(0, scroll.MaxY())
			tt.Frame()
		}},
		{"Hidden", func(tt *ui.Tester, _, hid *ui.Signal[bool], _ *ui.ScrollState) { hid.Set(true); tt.Frame() }},
	}

	for _, sc := range stops {
		t.Run("grid/"+sc.name, func(t *testing.T) {
			dis := ui.NewSignal(false)
			hid := ui.NewSignal(false)
			scroll := ui.NewScrollState()
			v := windowSnapshot(false)
			v.Compaction = meter.ContextCompaction{
				ID:      "c1",
				Phase:   meter.ContextCompactionRunning,
				Targets: []meter.ContextCompactionTarget{{CategoryID: "messages", Amount: 215000}},
			}
			st := meter.NewContextCapacityState(v)
			h := testkit.New(t, func() {
				ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(scroll).Scrollbars(false).Children(func() {
					ui.Column().Style(s.Width(340), s.NoShrink(true)).Disabled(dis).Hidden(hid).Children(func() {
						meter.ContextWindow(st, meter.ContextWindowOptions{})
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
