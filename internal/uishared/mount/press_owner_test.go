package mount

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// An owner change written by an earlier release listener must reject the old
// press before OnClick runs.
func TestReleaseRespectsPendingOwnerChange(t *testing.T) {
	ui.TakeTurn(t)
	id := ui.NewSignal(1)
	var button ui.Element
	var owner, hits int
	tt := ui.NewTester(func() {
		ui.Watch(id.Get, func(v, _ int) { owner = v })
		button = ui.Button("Act")
		blocked := GuardTargetRelease(button, func() func() bool {
			pressed := owner
			return func() bool { return owner == pressed }
		})
		button.OnClick(func() {
			if !blocked() {
				hits++
			}
		})
		button.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerRelease {
				id.Set(2)
			}
		})
	}, 240, 120)
	defer tt.Close()
	at := button.Bounds().Center()
	tt.Press(at, 0)
	tt.Release(at)
	if hits != 0 || owner != 2 {
		t.Fatalf("after owner swap hits=%d owner=%d", hits, owner)
	}
	tt.Press(at, 0)
	tt.Release(at)
	if hits != 1 {
		t.Fatalf("same owner hits=%d", hits)
	}
}

func TestReleaseChecksOwnerAfterPointerListeners(t *testing.T) {
	owner, checks, hits := 1, 0, 0
	var button ui.Element
	tt := newTester(t, func() {
		button = ui.Button("Act").OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerRelease {
				owner = 2
			}
		})
		blocked := GuardTargetRelease(button, func() func() bool {
			pressed := owner
			return func() bool {
				checks++
				return pressed == owner
			}
		})
		button.OnClick(func() {
			if !blocked() {
				hits++
			}
		})
	})
	at := button.Bounds().Center()
	tt.Press(at, 0)
	tt.Release(at)
	if owner != 2 || hits != 0 || checks != 1 {
		t.Fatalf("owner=%d hits=%d checks=%d", owner, hits, checks)
	}
	tt.Press(at, 0)
	tt.Release(at)
	if hits != 1 || checks != 2 {
		t.Fatalf("fresh press hits=%d checks=%d", hits, checks)
	}
	owner = 1
	tt.FingerDown(at)
	tt.FingerUp(at)
	if hits != 1 || checks != 3 {
		t.Fatalf("stale touch hits=%d checks=%d", hits, checks)
	}
	tt.FingerDown(at)
	tt.FingerUp(at)
	if hits != 2 || checks != 4 {
		t.Fatalf("fresh touch hits=%d checks=%d", hits, checks)
	}
}

func TestReleaseKeepsTargetCheckAcrossFocusLoss(t *testing.T) {
	var button ui.Element
	tt := newTester(t, func() {
		other := ui.Button("Other")
		button = ui.Button("Act").OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerRelease {
				other.Focus()
			}
		})
		blocked := GuardTargetRelease(button, func() func() bool {
			return func() bool { return false }
		})
		button.OnClick(func() {
			if !blocked() {
				t.Error("stale target activated after focus loss")
			}
		})
	})
	at := button.Bounds().Center()
	tt.Press(at, 0)
	tt.Release(at)
}

func TestReleaseListenerMovesFocusBeforeClick(t *testing.T) {
	for _, mode := range []string{"target", "self", "focused"} {
		t.Run(mode, func(t *testing.T) {
			var btn, other ui.Element
			hits := 0
			tt := newTester(t, func() {
				other = ui.Button("Other")
				btn = ui.Button("Act").OnPointer(func(ev ui.PointerEvent) {
					if ev.Kind == ui.PointerRelease {
						other.Focus()
					}
				})
				if mode == "focused" {
					BindFocusedClick(btn, nil, func() { hits++ })
					return
				}
				var blocked func() bool
				if mode == "target" {
					blocked = GuardTargetRelease(btn, func() func() bool { return func() bool { return true } })
				} else {
					blocked = GuardSelfRelease(btn)
				}
				btn.OnClick(func() {
					if !blocked() {
						hits++
					}
				})
			})
			tt.ClickAt(btn.Bounds().Center())
			if !ui.Untrack(other.Focused) || hits != 0 {
				t.Fatalf("focus moved=%v hits=%d", ui.Untrack(other.Focused), hits)
			}
		})
	}
}

func TestReleaseWithoutClickSkipsPredicate(t *testing.T) {
	for _, mode := range []string{"drag", "disable"} {
		t.Run(mode, func(t *testing.T) {
			var btn ui.Element
			offset := ui.NewSignal(ui.Point{})
			checks, hits := 0, 0
			first := true
			tt := newTester(t, func() {
				btn = ui.Button("Act")
				if mode == "drag" {
					btn.Draggable(offset, ui.DraggableOptions{})
				} else {
					btn.OnPointer(func(ev ui.PointerEvent) {
						if first && ev.Kind == ui.PointerRelease {
							btn.Disabled(true)
						}
					})
				}
				blocked := GuardTargetRelease(btn, func() func() bool {
					return func() bool { checks++; return true }
				})
				btn.OnClick(func() {
					if !blocked() {
						hits++
					}
				})
			})
			pt := btn.Bounds().Center()
			tt.Press(pt, 0)
			if mode == "drag" {
				pt.X += 15
				tt.MoveTo(pt)
			}
			tt.Release(pt)
			if mode == "drag" && offset.Peek().X == 0 {
				t.Fatal("drag did not take the press")
			}
			if checks != 0 || hits != 0 {
				t.Fatalf("canceled checks=%d hits=%d", checks, hits)
			}
			first = false
			btn.Disabled(false)
			tt.Frame()
			tt.ClickAt(btn.Bounds().Center())
			if checks != 1 || hits != 1 {
				t.Fatalf("fresh checks=%d hits=%d", checks, hits)
			}
		})
	}
}

func TestGuardRejectsUnmountDuringValidation(t *testing.T) {
	for _, via := range []string{"allow", "available", "allow-hide", "available-hide", "allow-disable", "available-disable", "space", "reject-focus"} {
		t.Run(via, func(t *testing.T) {
			shown := ui.NewSignal(true)
			var btn ui.Element
			var hits, checks int
			var armed bool
			hit := func() { hits++ }
			tt := newTester(t, func() {
				other := ui.Button("Other")
				ui.Show(shown, func() {
					btn = ui.Button("Act")
					check := func() bool {
						checks++
						if via == "reject-focus" {
							other.Focus()
							ui.Flush()
							return false
						}
						switch via {
						case "allow-disable", "available-disable":
							btn.Disabled(true)
						case "allow-hide", "available-hide":
							shown.Set(false)
						default:
							shown.Set(false)
							ui.Flush()
						}
						return true
					}
					switch via {
					case "allow", "allow-hide", "allow-disable":
						BindGuardedClick(btn, check, hit)
					case "available", "available-hide", "available-disable":
						BindAvailableClick(btn, func() bool { return shown.Get() && armed && !check() }, hit)
					default:
						blocked := GuardTargetRelease(btn, func() func() bool { return check })
						btn.OnClick(func() {
							if !blocked() {
								hit()
							}
						})
					}
				})
			})
			btn.Focus()
			tt.Frame()
			if via == "space" {
				tt.Key(0, ui.KeySpace)
			} else {
				at := btn.Bounds().Center()
				tt.Press(at, 0)
				armed = true
				tt.Release(at)
			}
			if hits != 0 || checks != 1 {
				t.Fatalf("hits=%d checks=%d", hits, checks)
			}
		})
	}
}

func TestGuardCancelsTargetOnFocusRoundTrip(t *testing.T) {
	var btn, other ui.Element
	var hits int
	tt := newTester(t, func() {
		other = ui.Button("Other")
		btn = ui.Button("Act")
		blocked := GuardTargetRelease(btn, func() func() bool { return func() bool { return true } })
		btn.OnClick(func() {
			if !blocked() {
				hits++
			}
		})
	})
	at := btn.Bounds().Center()
	tt.Press(at, 0)
	other.Focus()
	tt.Frame()
	btn.Focus()
	tt.Frame()
	tt.Release(at)
	if hits != 0 {
		t.Fatal("focus round trip restored a canceled press")
	}
}

func TestPassiveReleaseResetsOutsidePress(t *testing.T) {
	var button ui.Element
	var guard *pressGuard
	rejected := false
	tt := newTester(t, func() {
		button = ui.Button("Act")
		guard = newPressGuard(button, passiveClick, nil, nil)
		button.OnClick(func() {
			rejected = guard.consumeBlocked() && !guard.consumeBlocked()
		})
	})
	p := button.Bounds().Center()
	tt.Press(p, 0)
	if !guard.pointer.active {
		t.Fatal("press did not arm the button")
	}
	tt.Release(ui.Point{X: 79, Y: 79})
	if guard.pointer.started {
		t.Fatal("outside release left the pointer armed")
	}
	tt.PressButton(p, 1, 1)
	tt.Release(p)
	if !rejected {
		t.Fatal("unmatched release must be rejected exactly once")
	}
}
