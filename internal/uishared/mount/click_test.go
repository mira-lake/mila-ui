package mount

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestGuardSelfReleaseOffElementDoesNotBlockImmediateKey(t *testing.T) {
	ui.TakeTurn(t)
	var btn ui.Element
	var blocked func() bool
	var clicks int
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			btn = ui.ButtonBase().Style(s.Width(100), s.Height(32)).Label("Act")
			blocked = GuardSelfRelease(btn)
			btn.OnClick(func() {
				if blocked() {
					return
				}
				clicks++
			})
		})
	}, 240, 120)
	defer tt.Close()

	center := btn.Bounds().Center()
	tt.Press(center, 0)
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Release(ui.Point{X: 2, Y: 2})
	if clicks != 0 {
		t.Fatalf("off-element release should not click: %d", clicks)
	}
	if blocked() {
		t.Fatal("off-element release on an enabled button must not arm blocked state")
	}
	tt.Key(0, ui.KeyEnter)
	if clicks != 1 {
		t.Fatalf("Enter after off-element release = %d, want 1", clicks)
	}
}

func TestPressGuardChainedObserversAllowBothGuards(t *testing.T) {
	ui.TakeTurn(t)
	var btn ui.Element
	var blocked1, blocked2 func() bool
	var clicks int
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			btn = ui.ButtonBase().Style(s.Width(100), s.Height(32)).Label("Dual")
			blocked1 = GuardSelfRelease(btn)
			blocked2 = GuardSelfRelease(btn)
			btn.OnClick(func() {
				if !blocked1() && !blocked2() {
					clicks++
				}
			})
		})
	}, 240, 120)
	defer tt.Close()

	center := btn.Bounds().Center()
	tt.Press(center, 0)
	tt.Release(center)
	if clicks != 1 {
		t.Fatalf("chained GuardSelfRelease clicks = %d, want 1", clicks)
	}
}

func TestBindGuardedClickPreservesCallerObserveInputAndSharesReleaseLeaf(t *testing.T) {
	ui.TakeTurn(t)
	var btn ui.Element
	callerSeen := 0
	extraObsSeen := 0
	clicks := 0
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			btn = ui.ButtonBase().Style(s.Width(100), s.Height(32)).Label("Open")
			ObserveRelease(btn, func(ev ui.InputEvent) {
				if ev.Kind == ui.InputPointerUp {
					extraObsSeen++
				}
			})
			BindRootGuardedClick(btn, nil, func() { clicks++ })
			btn.ObserveInput(func(ev ui.InputEvent) {
				if ev.Kind == ui.InputPointerUp {
					callerSeen++
				}
			})
		})
	}, 240, 120)
	defer tt.Close()

	center := btn.Bounds().Center()
	tt.ClickAt(center)
	if clicks != 1 || callerSeen != 1 || extraObsSeen != 1 {
		t.Fatalf("clicks=%d callerSeen=%d extraObsSeen=%d, want 1, 1, 1", clicks, callerSeen, extraObsSeen)
	}
}

func TestClickGuardsRejectSecondaryHijackAndMidPressDisableResurrection(t *testing.T) {
	for _, mode := range []string{"BindGuardedClick", "BindRootGuardedClick", "GuardSelfRelease", "GuardTargetRelease"} {
		t.Run(mode, func(t *testing.T) {
			ui.TakeTurn(t)
			var btnA, btnB ui.Element
			ancDis := ui.NewSignal(false)
			targetGen := 1
			clicksA, clicksB := 0, 0
			tt := ui.NewTester(func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Gap(8)).Children(func() {
					btnA = ui.ButtonBase().Style(s.Width(100), s.Height(30)).Label("Alpha").OnClick(func() { clicksA++ })
					ui.Column().KeepFocus().Disabled(ancDis).Children(func() {
						btnB = ui.ButtonBase().Style(s.Width(100), s.Height(30)).Label("Beta")
						switch mode {
						case "BindGuardedClick":
							BindGuardedClick(btnB, nil, func() { clicksB++ })
						case "BindRootGuardedClick":
							BindRootGuardedClick(btnB, nil, func() { clicksB++ })
						case "GuardSelfRelease":
							blocked := GuardSelfRelease(btnB)
							btnB.OnClick(func() {
								if !blocked() {
									clicksB++
								}
							})
						case "GuardTargetRelease":
							blocked := GuardTargetRelease(btnB, func() func() bool {
								gen := targetGen
								return func() bool { return targetGen == gen }
							})
							btnB.OnClick(func() {
								if !blocked() {
									clicksB++
								}
							})
						}
					})
				})
			}, 240, 140)
			defer tt.Close()

			pa := btnA.Bounds().Center()
			pb := btnB.Bounds().Center()

			// 1. Secondary/middle hijack from Alpha onto Beta must never click Beta.
			for _, secBtn := range []int{1, 2} {
				tt.Press(pa, 0)
				tt.PressButton(pb, secBtn, 0)
				tt.Release(pb)
				tt.ReleaseButton(pb, secBtn)
				if clicksB != 0 {
					t.Fatalf("%s: button=%d hijack clicked Beta (%d)", mode, secBtn, clicksB)
				}
			}

			// 2. Mid-press disable -> frame -> re-enable -> release must never resurrect click.
			tt.Press(pb, 0)
			ancDis.Set(true)
			tt.Frame()
			ancDis.Set(false)
			tt.Frame()
			tt.Release(pb)
			if clicksB != 0 {
				t.Fatalf("%s: mid-press disable/re-enable resurrected click (%d)", mode, clicksB)
			}

			// 3. Space target change on GuardTargetRelease rejects stale activation.
			if mode == "GuardTargetRelease" {
				btnB.Focus()
				tt.Frame()
				tt.KeyPress(0, ui.KeySpace)
				targetGen++
				tt.KeyRelease(0, ui.KeySpace)
				if clicksB != 0 {
					t.Fatalf("%s: Space target change still clicked (%d)", mode, clicksB)
				}
			}

			// 4. Subsequent normal click, Enter, and Space all work cleanly.
			tt.ClickAt(pb)
			if clicksB != 1 {
				t.Fatalf("%s: normal click = %d, want 1", mode, clicksB)
			}
			btnB.Focus()
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			if clicksB != 2 {
				t.Fatalf("%s: Enter click = %d, want 2", mode, clicksB)
			}
			tt.KeyPress(0, ui.KeySpace)
			tt.KeyRelease(0, ui.KeySpace)
			if clicksB != 3 {
				t.Fatalf("%s: Space click = %d, want 3", mode, clicksB)
			}
		})
	}
}

func TestKeepFocusNoLayoutDoubleFlushDisableRejectsRelease(t *testing.T) {
	for _, mode := range []string{"BindGuardedClick", "BindRootGuardedClick", "GuardSelfRelease", "GuardTargetRelease"} {
		t.Run(mode, func(t *testing.T) {
			ui.TakeTurn(t)
			var btn ui.Element
			ancDis := ui.NewSignal(false)
			targetGen := 1
			clicks := 0
			visualPressed := false
			tt := ui.NewTester(func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Disabled(ancDis).Children(func() {
					btn = ui.ButtonBase().KeepFocus().Style(s.Width(100), s.Height(30)).Label("Keep")
					ObservePress(btn, func(down bool) { visualPressed = down })
					switch mode {
					case "BindGuardedClick":
						BindGuardedClick(btn, nil, func() { clicks++ })
					case "BindRootGuardedClick":
						BindRootGuardedClick(btn, nil, func() { clicks++ })
					case "GuardSelfRelease":
						blocked := GuardSelfRelease(btn)
						btn.OnClick(func() {
							if !blocked() {
								clicks++
							}
						})
					case "GuardTargetRelease":
						blocked := GuardTargetRelease(btn, func() func() bool {
							gen := targetGen
							return func() bool { return targetGen == gen }
						})
						btn.OnClick(func() {
							if !blocked() {
								clicks++
							}
						})
					}
				})
			}, 240, 120)
			defer tt.Close()
			tt.Frame()

			pt := btn.Bounds().Center()
			tt.Press(pt, 0)
			if !visualPressed {
				t.Fatalf("%s: ObservePress did not report press-down", mode)
			}
			// No layout frame between disable and re-enable: only double ui.Flush.
			ancDis.Set(true)
			ui.Flush()
			if visualPressed {
				t.Fatalf("%s: ObservePress did not clear visual press on disable flush", mode)
			}
			ancDis.Set(false)
			ui.Flush()
			tt.Release(pt)
			if clicks != 0 {
				t.Fatalf("%s: no-layout double-Flush disable/re-enable resurrected click (%d)", mode, clicks)
			}

			// Normal click and independent Space activation still work cleanly.
			tt.ClickAt(pt)
			if clicks != 1 {
				t.Fatalf("%s: normal click after rejected press = %d, want 1", mode, clicks)
			}
			btn.Focus()
			tt.Frame()
			tt.KeyPress(0, ui.KeySpace)
			tt.KeyRelease(0, ui.KeySpace)
			if clicks != 2 {
				t.Fatalf("%s: Space click = %d, want 2", mode, clicks)
			}
		})
	}
}

func TestBindGuardedClickUnderSiblingCatcher(t *testing.T) {
	ui.TakeTurn(t)
	var other, btn ui.Element
	ancDis := ui.NewSignal(false)
	clicks := 0
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Gap(8)).Children(func() {
			other = ui.ButtonBase().Style(s.Width(100), s.Height(30)).Label("Other")
			ui.Row().Style(s.Width(160), s.Height(36)).Disabled(ancDis).Children(func() {
				btn = ui.ButtonBase().Style(s.Width(100), s.Height(30)).Label("RowAction")
				BindGuardedClick(btn, nil, func() { clicks++ })
				// Sibling overlay catcher that intercepts ObserveInput deepHit without blocking clicks.
				ui.Box().Style(s.Position(s.Absolute), s.Insets(0), s.ZIndex(32767)).PassThrough(false)
			})
		})
	}, 240, 140)
	defer tt.Close()
	tt.Frame()

	po := other.Bounds().Center()
	pb := btn.Bounds().Center()

	// 1. Normal primary click succeeds even though the sibling catcher intercepts ObserveInput.
	tt.ClickAt(pb)
	if clicks != 1 {
		t.Fatalf("normal click under sibling catcher = %d, want 1", clicks)
	}

	// 2. Primary press elsewhere + middle/secondary press on btn + primary release must NOT trigger.
	for _, steal := range []int{2, 1} {
		tt.Press(po, 0)
		tt.MoveTo(pb)
		tt.PressButton(pb, steal, 0)
		tt.Release(pb)
		tt.ReleaseButton(pb, steal)
		if clicks != 1 {
			t.Fatalf("secondary button %d hijack under sibling catcher clicked (%d)", steal, clicks)
		}
	}

	// 3. Mid-press disable -> frame -> re-enable -> release must NOT resurrect the press.
	tt.Press(pb, 0)
	ancDis.Set(true)
	tt.Frame()
	ancDis.Set(false)
	tt.Frame()
	tt.Release(pb)
	if clicks != 1 {
		t.Fatalf("mid-press disable/re-enable under sibling catcher clicked (%d)", clicks)
	}

	// 4. Subsequent normal click still works cleanly.
	tt.ClickAt(pb)
	if clicks != 2 {
		t.Fatalf("subsequent normal click under sibling catcher = %d, want 2", clicks)
	}
}

func TestClickGuardsRejectMidPressHiddenAndIgnoreInput(t *testing.T) {
	for _, mode := range []string{"BindGuardedClick", "BindRootGuardedClick", "GuardSelfRelease", "GuardTargetRelease"} {
		for _, keepFocus := range []bool{false, true} {
			name := mode + "/focusable"
			if keepFocus {
				name = mode + "/keepFocus"
			}
			t.Run(name, func(t *testing.T) {
				ui.TakeTurn(t)
				var btn ui.Element
				hidden := ui.NewSignal(false)
				ignore := ui.NewSignal(false)
				clicks := 0
				tt := ui.NewTester(func() {
					col := ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Hidden(hidden).IgnoreInput(ignore)
					if keepFocus {
						col.KeepFocus()
					}
					col.Children(func() {
						btn = ui.ButtonBase().Style(s.Width(100), s.Height(30)).Label("Action")
						switch mode {
						case "BindGuardedClick":
							BindGuardedClick(btn, nil, func() { clicks++ })
						case "BindRootGuardedClick":
							BindRootGuardedClick(btn, nil, func() { clicks++ })
						case "GuardSelfRelease":
							blocked := GuardSelfRelease(btn)
							btn.OnClick(func() {
								if !blocked() {
									clicks++
								}
							})
						case "GuardTargetRelease":
							blocked := GuardTargetRelease(btn, nil)
							btn.OnClick(func() {
								if !blocked() {
									clicks++
								}
							})
						}
					})
				}, 240, 120)
				defer tt.Close()
				tt.Frame()

				pt := btn.Bounds().Center()

				// 1. Mid-press Hidden(true) while still hidden at release must not click.
				tt.Press(pt, 0)
				hidden.Set(true)
				tt.Frame()
				tt.Release(pt)
				if clicks != 0 {
					t.Fatalf("%s: mid-press Hidden(true) clicked (%d)", name, clicks)
				}
				hidden.Set(false)
				tt.Frame()

				// 2. Mid-press IgnoreInput(true) while still ignoring input at release must not click.
				tt.Press(pt, 0)
				ignore.Set(true)
				tt.Frame()
				tt.Release(pt)
				if clicks != 0 {
					t.Fatalf("%s: mid-press IgnoreInput(true) clicked (%d)", name, clicks)
				}
				ignore.Set(false)
				tt.Frame()

				// 3. Flush-only (no frame) IgnoreInput(true) mid-press must also reject release.
				tt.Press(pt, 0)
				ignore.Set(true)
				ui.Flush()
				tt.Release(pt)
				if clicks != 0 {
					t.Fatalf("%s: flush-only mid-press IgnoreInput(true) clicked (%d)", name, clicks)
				}
				ignore.Set(false)
				tt.Frame()

				// 4. Normal click after recovery succeeds.
				tt.ClickAt(pt)
				if clicks != 1 {
					t.Fatalf("%s: normal click after recovery = %d, want 1", name, clicks)
				}
			})
		}
	}
}

func TestClickGuardsRejectSyncDisableDuringFocusOnPress(t *testing.T) {
	for _, mode := range []string{"BindGuardedClick", "BindRootGuardedClick", "GuardSelfRelease", "GuardTargetRelease"} {
		t.Run(mode, func(t *testing.T) {
			ui.TakeTurn(t)
			var btn ui.Element
			ancDis := ui.NewSignal(false)
			disableOnFocus := true
			clicks := 0
			tt := ui.NewTester(func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Disabled(ancDis).Children(func() {
					btn = ui.ButtonBase().Style(s.Width(100), s.Height(30)).Label("SyncDis")
					btn.OnFocus(func(focused bool) {
						if focused && disableOnFocus {
							ancDis.Set(true)
						}
					})
					switch mode {
					case "BindGuardedClick":
						BindGuardedClick(btn, nil, func() { clicks++ })
					case "BindRootGuardedClick":
						BindRootGuardedClick(btn, nil, func() { clicks++ })
					case "GuardSelfRelease":
						blocked := GuardSelfRelease(btn)
						btn.OnClick(func() {
							if !blocked() {
								clicks++
							}
						})
					case "GuardTargetRelease":
						blocked := GuardTargetRelease(btn, nil)
						btn.OnClick(func() {
							if !blocked() {
								clicks++
							}
						})
					}
				})
			}, 240, 120)
			defer tt.Close()
			tt.Frame()

			pt := btn.Bounds().Center()
			tt.Press(pt, 0)
			disableOnFocus = false
			ancDis.Set(false)
			tt.Release(pt)
			if clicks != 0 {
				t.Fatalf("%s: sync ancestor disable inside OnFocus(true) resurrected click (%d)", mode, clicks)
			}

			// Subsequent normal click works.
			tt.ClickAt(pt)
			if clicks != 1 {
				t.Fatalf("%s: normal click after sync-disable rejection = %d, want 1", mode, clicks)
			}
		})
	}
}

func TestBindRootGuardedClickRejectsIgnoreInputUnderSiblingOverlay(t *testing.T) {
	ui.TakeTurn(t)
	var btn ui.Element
	ignore := ui.NewSignal(false)
	clicks := 0
	tt := ui.NewTester(func() {
		ui.Row().Style(s.Width(160), s.Height(36)).IgnoreInput(ignore).Children(func() {
			btn = ui.ButtonBase().Style(s.Width(100), s.Height(30)).Label("RowAction")
			BindRootGuardedClick(btn, nil, func() { clicks++ })
			ui.Box().Style(s.Position(s.Absolute), s.Insets(0), s.ZIndex(32767)).PassThrough(false)
		})
	}, 240, 120)
	defer tt.Close()
	tt.Frame()

	pb := btn.Bounds().Center()
	tt.Press(pb, 0)
	ignore.Set(true)
	ui.Flush()
	tt.Release(pb)
	if clicks != 0 {
		t.Fatalf("BindRootGuardedClick allowed IgnoreInput(true) flush-only release under sibling overlay (%d)", clicks)
	}
}

func TestGuardOverlappingPointerAndSpace(t *testing.T) {
	for _, first := range []string{"pointer", "space"} {
		t.Run(first, func(t *testing.T) {
			var btn ui.Element
			var target, clicks int
			tt := newTester(t, func() {
				btn = ui.ButtonBase().Style(s.Size(60, 32))
				blocked := GuardTargetRelease(btn, func() func() bool {
					at := target
					return func() bool { return at == target }
				})
				btn.OnClick(func() {
					if !blocked() {
						clicks++
					}
				})
			})
			btn.Focus()
			tt.Frame()
			pt := btn.Bounds().Center()
			if first == "space" {
				tt.KeyPress(0, ui.KeySpace)
				target++
				tt.Press(pt, 0)
			} else {
				tt.Press(pt, 0)
				tt.KeyPress(0, ui.KeySpace)
				target++
			}
			tt.KeyRelease(0, ui.KeySpace)
			if clicks != 0 {
				t.Fatal("stale Space activated replacement target")
			}
			tt.Release(pt)
			want := 0
			if first == "space" {
				want = 1
			}
			if clicks != want {
				t.Fatalf("after pointer release clicks=%d, want %d", clicks, want)
			}
		})
	}
}

func TestGuardIgnoresPreheldAndConsumedSpace(t *testing.T) {
	var btn ui.Element
	var clicks, target int
	tt := newTester(t, func() {
		btn = ui.ButtonBase().Style(s.Size(60, 32))
		blocked := GuardTargetRelease(btn, func() func() bool {
			at := target
			return func() bool { return at == target }
		})
		btn.OnKey(func(ev ui.KeyEvent) bool { return ev.Key == ui.KeySpace })
		btn.OnClick(func() {
			if !blocked() {
				clicks++
			}
		})
	})
	for want := 1; want <= 2; want++ {
		tt.KeyPress(0, ui.KeySpace)
		target++
		pt := btn.Bounds().Center()
		tt.Press(pt, 0)
		tt.KeyRelease(0, ui.KeySpace)
		tt.Release(pt)
		if clicks != want {
			t.Fatalf("pointer clicks=%d, want %d", clicks, want)
		}
	}
}

func TestAvailableClickRejectsSpaceAfterUnavailable(t *testing.T) {
	off := ui.NewSignal(false)
	var btn ui.Element
	var clicks int
	tt := newTester(t, func() {
		btn = ui.ButtonBase().Style(s.Size(60, 32))
		BindAvailableClick(btn, off.Get, func() { clicks++ })
	})
	btn.Focus()
	tt.Frame()
	tt.KeyPress(0, ui.KeySpace)
	off.Set(true)
	ui.Flush()
	off.Set(false)
	ui.Flush()
	tt.KeyRelease(0, ui.KeySpace)
	if clicks != 0 {
		t.Fatal("Space survived transient unavailability")
	}
	tt.Key(0, ui.KeySpace)
	if clicks != 1 {
		t.Fatal("fresh Space did not activate")
	}
}

func TestGuardClearsDeferredReleaseOnNewInput(t *testing.T) {
	var btn ui.Element
	var g *pressGuard
	var c *ui.Context
	var clicks int
	tt := newTester(t, func() {
		c = ui.Current()
		btn = ui.ButtonBase().Style(s.Size(60, 32))
		g = newPressGuard(btn, focusClick, func() func() bool { return func() bool { return true } }, nil)
		btn.OnClick(func() {
			if !g.consumeBlocked() {
				clicks++
			}
		})
	})
	btn.Focus()
	tt.Frame()
	// Tester.Release drains posted work. Stage an off-box release just
	// before dispatch to exercise the interval before its post runs.
	stale := func() bool { t.Error("abandoned pointer validator ran"); return false }
	for i, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		g.finish(c, press{active: true, valid: stale})
		tt.Key(0, key)
		if clicks != i+1 {
			t.Fatalf("key %v clicks=%d", key, clicks)
		}
	}
	tt.Press(btn.Bounds().Center(), 0)
	g.pending.valid = stale
	tt.CancelPress()
	if g.pending.valid != nil {
		t.Fatal("pointer cancellation retained deferred release")
	}
}

func TestGuardRemovesDisabledProbeFromSurvivingHost(t *testing.T) {
	show := ui.NewSignal(true)
	var host, probe ui.Element
	tt := newTester(t, func() {
		host = ui.ButtonBase()
		ui.Show(show, func() {
			probe = newPressGuard(host, focusClick, nil, nil).probe
		})
	})
	if !probe.Valid() {
		t.Fatal("probe was not mounted")
	}
	show.Set(false)
	tt.Frame()
	if !host.Valid() || probe.Valid() {
		t.Fatalf("after cleanup host=%v probe=%v", host.Valid(), probe.Valid())
	}
}

func TestBindGuardedClickKeepsExistingHostObserver(t *testing.T) {
	var btn ui.Element
	var downs, ups, clicks int
	tt := newTester(t, func() {
		btn = ui.ButtonBase().Style(s.Size(60, 28)).ObserveInput(func(ev ui.InputEvent) {
			switch ev.Kind {
			case ui.InputPointerDown:
				downs++
			case ui.InputKeyUp:
				ups++
			}
		})
		BindGuardedClick(btn, nil, func() { clicks++ })
	})
	tt.ClickAt(btn.Bounds().Center())
	btn.Focus()
	tt.Key(0, ui.KeySpace)
	if downs != 1 || ups != 1 || clicks != 2 {
		t.Fatalf("pointer downs=%d key ups=%d clicks=%d", downs, ups, clicks)
	}
}

func TestBindGuardedClickKeepsNestedInput(t *testing.T) {
	var nested ui.Element
	var down, parent, child int
	tt := newTester(t, func() {
		b := ui.ButtonBase().Style(s.Size(70, 36))
		BindGuardedClick(b, nil, func() { parent++ })
		b.Children(func() {
			nested = ui.ButtonBase().Style(s.Size(32, 24)).OnClick(func() { child++ }).ObserveInput(func(ev ui.InputEvent) {
				if ev.Kind == ui.InputPointerDown {
					down++
				}
			})
		})
	})
	tt.ClickAt(nested.Bounds().Center())
	if parent != 0 || child != 1 || down != 1 {
		t.Fatalf("parent=%d child=%d down=%d", parent, child, down)
	}
}

func TestGuardChildTargetReleaseKeepsNestedReleaseObserverAndSnapshotsTarget(t *testing.T) {
	var host, nested, other ui.Element
	ignore := ui.NewSignal(false)
	target, parentClicks, childClicks := 0, 0, 0
	tt := newTester(t, func() {
		ui.Column().Style(s.Padding(8), s.Gap(8)).Children(func() {
			other = ui.Button("Other")
			ui.Box().IgnoreInput(ignore).Children(func() {
				host = ui.ButtonBase().Style(s.Size(160, 36), s.Align(s.Center), s.Justify(s.End), s.Padding(0, 6))
				blocked := GuardChildTargetRelease(host, func() func() bool {
					at := target
					return func() bool { return at == target }
				})
				host.OnClick(func() {
					if !blocked() {
						parentClicks++
					}
				})
				host.Children(func() {
					nested = ui.ButtonBase().Style(s.Size(44, 24))
					BindRootGuardedClick(nested, nil, func() { childClicks++ })
				})
			})
		})
	})

	// 1. Nested control using BindRootGuardedClick receives pointer clicks cleanly.
	tt.ClickAt(nested.Bounds().Center())
	if childClicks != 1 || parentClicks != 0 {
		t.Fatalf("nested click: child=%d parent=%d, want 1/0", childClicks, parentClicks)
	}

	// 2. Host click outside nested control succeeds, and mid-press target change rejects both pointer and Space.
	hostLeft := ui.Point{X: host.Bounds().X + 16, Y: host.Bounds().Center().Y}
	tt.ClickAt(hostLeft)
	if parentClicks != 1 {
		t.Fatalf("host normal click = %d, want 1", parentClicks)
	}

	tt.Press(hostLeft, 0)
	target++
	tt.Release(hostLeft)
	if parentClicks != 1 {
		t.Fatalf("pointer target change fired host click (%d)", parentClicks)
	}

	host.Focus()
	tt.KeyPress(0, ui.KeySpace)
	target++
	tt.KeyRelease(0, ui.KeySpace)
	if parentClicks != 1 {
		t.Fatalf("Space target change fired host click (%d)", parentClicks)
	}

	// 3. Mid-press focus loss and IgnoreInput(true) reject host activation.
	host.Focus()
	tt.Press(hostLeft, 0)
	other.Focus()
	tt.Release(hostLeft)
	if parentClicks != 1 {
		t.Fatalf("mid-press focus loss fired host click (%d)", parentClicks)
	}

	tt.Press(hostLeft, 0)
	ignore.Set(true)
	ui.Flush()
	tt.Release(hostLeft)
	ignore.Set(false)
	tt.Frame()
	if parentClicks != 1 {
		t.Fatalf("mid-press IgnoreInput fired host click (%d)", parentClicks)
	}
}
