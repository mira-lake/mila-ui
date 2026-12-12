package mount

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestReleaseGuardOffElementAndKeyboardResetBeforePostDrain(t *testing.T) {
	for name, key := range map[string]ui.Key{"space": ui.KeySpace, "enter": ui.KeyEnter} {
		t.Run(name, func(t *testing.T) {
			ui.TakeTurn(t)
			checkRelease(t, key)
		})
	}
}

func checkRelease(t *testing.T, key ui.Key) {
	ancestorDis := ui.NewSignal(false)
	var btn ui.Element
	var outside ui.Element
	var guard *ReleaseGuard

	armOutsideCheck := false
	prePostChecked := false
	prePostBlocked := true

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(12), s.Gap(16)).Children(func() {
			ui.Row().Disabled(ancestorDis).Children(func() {
				btn = ui.ButtonBase().Label("Target").Style(s.Size(80, 28))
				guard = GuardRelease(btn, func() bool { return false })
			})
			outside = ui.Box().Style(s.Size(80, 28)).OnHover(func(in bool) {
				if !in || !armOutsideCheck {
					return
				}
				armOutsideCheck = false
				prePostChecked = true
				// Runs inside PointerUp's rehover strictly BEFORE Release's Frame drains c.Post.
				prePostBlocked = guard.releaseFromPtr || guard.fallbackBlock || guard.ConsumeBlocked()
			})
		})
	}, 240, 140)
	defer tt.Close()

	b := btn.LayoutBounds()
	btnPt := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	ob := outside.LayoutBounds()
	outPt := ui.Point{X: ob.X + ob.W/2, Y: ob.Y + ob.H/2}

	tt.Press(btnPt, 0)
	ancestorDis.Set(true)
	armOutsideCheck = true
	tt.Release(outPt)

	if !prePostChecked {
		t.Fatal("pre-Post rehover check did not execute")
	}
	if prePostBlocked {
		t.Fatal("off-element release left ReleaseGuard blocked before c.Post drained")
	}

	ancestorDis.Set(false)
	tt.Frame()
	guard.releaseFromPtr = true
	guard.enabledRelease = false
	btn.Focus()
	tt.Frame()
	tt.KeyPress(0, key)
	if guard.releaseFromPtr || guard.ConsumeBlocked() {
		t.Fatal("OnKey did not synchronously clear ReleaseGuard before activation")
	}
}
