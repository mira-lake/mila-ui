package tag

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestReleaseGuardOffElementAndKeyboardResetBeforePostDrain(t *testing.T) {
	ancestorDis := ui.NewSignal(false)
	var btn ui.Element
	var outside ui.Element
	var guard *releaseGuard

	armOutsideCheck := false
	prePostChecked := false
	prePostBlocked := true

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(12), s.Gap(16)).Children(func() {
			ui.Row().Disabled(ancestorDis).Children(func() {
				btn = ui.ButtonBase().Label("Target").Style(s.Size(80, 28))
				guard = attachReleaseGuard(btn, constFalse)
			})
			outside = ui.Box().Style(s.Size(80, 28)).OnHover(func(in bool) {
				if !in || !armOutsideCheck {
					return
				}
				armOutsideCheck = false
				prePostChecked = true
				// Runs inside PointerUp's rehover strictly BEFORE Release's Frame drains c.Post.
				prePostBlocked = guard.releaseFromPtr || guard.fallbackBlock || guard.consumeBlocked()
			})
		})
	}, 240, 140)
	defer tt.Close()

	b := btn.LayoutBounds()
	btnPt := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	ob := outside.LayoutBounds()
	outPt := ui.Point{X: ob.X + ob.W/2, Y: ob.Y + ob.H/2}

	// Press -> disable ancestor -> release off-element: guard must clear synchronously
	// BEFORE any c.Post drains so a subsequent keyboard activation cannot be swallowed.
	tt.Press(btnPt, 0)
	ancestorDis.Set(true)
	armOutsideCheck = true
	tt.Release(outPt)

	if !prePostChecked {
		t.Fatal("pre-Post rehover check did not execute")
	}
	if prePostBlocked {
		t.Fatal("off-element release left releaseGuard blocked before c.Post drained")
	}

	// Also verify OnKey synchronously clears any armed guard state without waiting for Post.
	ancestorDis.Set(false)
	tt.Frame()
	guard.releaseFromPtr = true
	guard.enabledRelease = false
	btn.Focus()
	tt.Frame()
	tt.KeyPress(0, ui.KeyEnter)
	if guard.releaseFromPtr || guard.consumeBlocked() {
		t.Fatal("OnKey did not synchronously clear releaseGuard before activation")
	}
}

func TestAnimatedTagsOffscreenProbeState(t *testing.T) {
	selected := ui.NewSignalFunc([]string{"search"}, func(a, b []string) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	})
	items := ui.NewSignalFunc([]AnimatedItem{
		{ID: "search", Label: "Code Search"},
		{ID: "term", Label: "Terminal"},
	}, func(a, b []AnimatedItem) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	})
	var root ui.Element
	var inView ui.Reader[bool]
	var rootSize ui.Reader[ui.Size]
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Size(400, 220), s.Overflow(s.Scroll)).Children(func() {
			ui.Column().Style(s.Width(360), s.Padding(12), s.Gap(8), s.NoShrink(true)).Children(func() {
				ui.Box().Style(s.Height(600), s.NoShrink(true))
				root = AnimatedTags(selected, items, AnimatedTagsOptions{ShowClear: true})
				inView = root.InView(ui.InViewOptions{})
				rootSize = root.Size()
			})
		})
	}, 400, 220)
	defer tt.Close()
	tt.Frame()
	if inView.Peek() || rootSize.Peek().Width <= 0 || rootSize.Peek().Height <= 0 {
		t.Fatalf("expected committed offscreen layout: inView=%v rootSize=%+v", inView.Peek(), rootSize.Peek())
	}
	if tt.Animating() || tt.FrameRequested() {
		t.Fatalf("offscreen AnimatedTags left frames pending at rest: anim=%v frameReq=%v", tt.Animating(), tt.FrameRequested())
	}
	before := tt.Stats()
	selected.Set([]string{"search", "term"})
	tt.Frame()
	after := tt.Stats()
	if tt.Animating() || tt.FrameRequested() || after.Moved != before.Moved {
		t.Fatalf("offscreen AnimatedTags ran transitions: anim=%v frameReq=%v moved=%d->%d",
			tt.Animating(), tt.FrameRequested(), before.Moved, after.Moved)
	}
}
