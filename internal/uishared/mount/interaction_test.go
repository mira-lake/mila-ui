package mount

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestFirstClickAfterReleaseRebind(t *testing.T) {
	for _, mode := range []string{"text", "overlay", "edge"} {
		t.Run(mode, func(t *testing.T) {
			id := ui.NewSignal(1)
			var btn ui.Element
			var hits int
			tt := newTester(t, func() {
				ui.Box().Style(s.Size(80), s.Padding(10)).Children(func() {
					btn = ui.ButtonBase().Style(s.Size(56, 32), s.HitSlop(6), s.Align(s.Center), s.Justify(s.Center))
					btn.OnPointer(func(ev ui.PointerEvent) {
						if ev.Kind == ui.PointerRelease {
							id.Set(2)
							ui.Flush()
						}
					})
					KeyedInt(id.Get, func(owner int) {
						BindGuardedClick(btn, nil, func() {
							if owner == 2 {
								hits++
							}
						})
					})
					if mode == "text" {
						btn.Children(func() { ui.Text("Act") })
					}
					if mode == "overlay" {
						ui.Box().Style(s.Position(s.Absolute), s.Insets(0), s.ZIndex(1000)).PassThrough(false)
					}
				})
			})
			pt := btn.Bounds().Center()
			tt.ClickAt(pt)
			if id.Peek() != 2 {
				t.Fatal("did not rebind")
			}
			hits = 0
			if mode == "edge" {
				pt.X = btn.Bounds().X - 3
			}
			tt.ClickAt(pt)
			if hits != 1 {
				t.Fatalf("first fresh click hit %d times", hits)
			}
		})
	}
}

func TestNestedPressLeavesRowCaptureAlone(t *testing.T) {
	var row, child ui.Element
	var captures, hits, nested, downs int
	tt := newTester(t, func() {
		row = ui.ButtonBase().Style(s.Size(76, 40), s.Align(s.Center), s.Justify(s.End))
		row.ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputPointerDown {
				downs++
			}
		})
		blocked := GuardChildTargetRelease(row, func() func() bool {
			captures++
			return func() bool { return true }
		})
		row.OnClick(func() {
			if !blocked() {
				hits++
			}
		})
		row.Children(func() { child = ui.ButtonBase().Style(s.Size(24)).OnClick(func() { nested++ }) })
	})
	tt.ClickAt(child.Bounds().Center())
	if captures != 0 || nested != 1 || hits != 0 || downs != 1 {
		t.Errorf("child click: captures=%d child=%d row=%d downs=%d", captures, nested, hits, downs)
	}
	pt := row.Bounds().Center()
	pt.X = row.Bounds().X + 5
	tt.ClickAt(pt)
	if captures != 1 || hits != 1 || downs != 2 {
		t.Errorf("row click: captures=%d row=%d downs=%d", captures, hits, downs)
	}
}

func TestGuardFocusInterrupt(t *testing.T) {
	for _, mode := range []string{"self", "focused", "target", "child"} {
		t.Run(mode, func(t *testing.T) {
			var btn, other ui.Element
			var hits int
			tt := newTester(t, func() {
				other = ui.Button("Other")
				btn = ui.Button("Act").OnKey(func(ev ui.KeyEvent) bool {
					other.Focus()
					btn.Focus()
					return true
				})
				hit := func() { hits++ }
				capture := func() func() bool { return func() bool { return true } }
				var blocked func() bool
				switch mode {
				case "focused":
					BindFocusedClick(btn, nil, hit)
					return
				case "self":
					blocked = GuardSelfRelease(btn)
				case "target":
					blocked = GuardTargetRelease(btn, capture)
				case "child":
					blocked = GuardChildTargetRelease(btn, capture)
				}
				btn.OnClick(func() {
					if !blocked() {
						hit()
					}
				})
			})
			at := btn.Bounds().Center()
			tt.Press(at, 0)
			tt.Key(0, ui.KeyF10)
			tt.Release(at)
			if hits != 0 {
				t.Fatal("focus round trip restored a canceled press")
			}
			tt.ClickAt(at)
			if hits != 1 {
				t.Fatal("first fresh click failed")
			}
		})
	}
}

func TestGuardedClickAcrossStaticLabel(t *testing.T) {
	for _, mode := range []string{"early label", "transparent label"} {
		t.Run(mode, func(t *testing.T) {
			var btn, label ui.Element
			hits := 0
			tt := newTester(t, func() {
				btn = ui.ButtonBase().KeepFocus().Style(s.Size(78, 38), s.Align(s.Center), s.Justify(s.Center))
				if mode == "early label" {
					btn.Children(func() { label = ui.Text("Row") })
					BindGuardedClick(btn, nil, func() { hits++ })
				} else {
					blocked := GuardChildTargetRelease(btn, nil)
					btn.OnClick(func() {
						if !blocked() {
							hits++
						}
					})
					btn.Children(func() { label = ui.Text("Row").IgnoreInput(true) })
				}
			})
			inside := label.Bounds().Center()
			inside.X = label.Bounds().X + 2
			outside := inside
			outside.X -= 4
			tt.Press(outside, 0)
			tt.MoveTo(inside)
			tt.Release(inside)
			if hits != 1 {
				t.Fatalf("crossing onto label activated %d times", hits)
			}
			tt.Press(inside, 0)
			btn.IgnoreInput(true)
			tt.Release(inside)
			btn.IgnoreInput(false)
			if hits != 1 {
				t.Fatal("suppressed label click activated row")
			}
			tt.ClickAt(inside)
			if hits != 2 {
				t.Fatal("first fresh click failed")
			}
		})
	}
}
