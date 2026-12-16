package overlay

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
)

func TestHoldEscapeUntilRelease(t *testing.T) {
	check := func(held *bool, down, want bool) {
		t.Helper()
		armed := held != nil && *held
		sampled := false
		got := HoldEscapeUntilRelease(held, func() bool {
			sampled = true
			return down
		})
		if got != want || sampled != armed {
			t.Fatalf("armed=%t down=%t: suppress=%t sampled=%t, want %t, %t", armed, down, got, sampled, want, armed)
		}
	}
	check(nil, true, false)
	held := true
	check(&held, false, false) // Mounted with Escape up.
	check(&held, true, false)
	held = true // A new opening while Escape is down.
	check(&held, true, true)
	check(&held, true, true)
	check(&held, false, false)
	check(&held, true, false)
	held = true
	if HoldEscapeUntilRelease(&held, nil) || held {
		t.Fatal("missing keyboard sample left Escape held")
	}
}

func TestEscapeGuardClearsOnKeyReleaseAndOwnerSubmenuCleanup(t *testing.T) {
	ui.TakeTurn(t)
	mounted := ui.NewSignal(true)
	var guard *EscapeGuard
	var outerEscapes int
	var gotGroups []string

	tt := ui.NewTester(func() {
		ui.Show(mounted, func() {
			guard = NewEscapeGuard()
			trigger := ui.Button("Trigger").Style(s.Width(80), s.Height(28))
			WithSubmenuSource[string](trigger, func(_, _ int) ([]string, SubmenuSource[string]) {
				return []string{"A", "B"}, nil
			}, func() {
				slot := SubmenuSourceFor[string](trigger)
				if *slot != nil {
					gotGroups, _ = (*slot)(0, 0)
				}
			})
			Owner(AnchorKey(trigger.ID()), func(layer ui.Element) {
				layer.OverlayShortcut(0, ui.KeyEscape, func() {
					if guard.Suppressed() {
						return
					}
					outerEscapes++
				})
				ui.Box().Style(s.Width(40), s.Height(20))
			})
		})
	}, 160, 100)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	if len(gotGroups) != 2 || gotGroups[0] != "A" {
		t.Fatalf("WithSubmenuSource returned %v, want [A B]", gotGroups)
	}

	// Arming when Escape is up leaves guard disarmed.
	guard.Hold()
	if guard.Suppressed() {
		t.Fatal("guard stayed suppressed when Escape was not held")
	}

	// Press Escape without releasing, arm guard (simulating inner dismiss), then verify suppression.
	tt.KeyPress(0, ui.KeyEscape)
	outerEscapes = 0
	guard.Hold()
	if !guard.Suppressed() {
		t.Fatal("guard did not suppress while Escape remained held")
	}
	// Releasing Escape clears the guard automatically so the next fresh press delivers.
	tt.KeyRelease(0, ui.KeyEscape)
	if guard.Suppressed() {
		t.Fatal("guard remained suppressed after Escape release")
	}
	tt.Key(0, ui.KeyEscape)
	if outerEscapes != 1 {
		t.Fatalf("fresh Escape after release fired %d times, want 1", outerEscapes)
	}

	// Unmounting cleans up all submenu slots.
	mounted.Set(false)
	tt.Frame()
	if got := submenuWindowCount(); got != 0 {
		t.Fatalf("submenu window table count after unmount = %d, want 0", got)
	}
}

func TestOwnerPreservesFixedRTLAndFollowsInheritedDirection(t *testing.T) {
	ui.TakeTurn(t)
	var fixedFirst, inheritedFirst ui.Element
	var fixedDirAtMount, inheritedDirAtMount ui.Direction

	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			// Fixed RTL subtree inside an LTR window.
			ui.Row().Direction(ui.RightToLeft).Children(func() {
				Owner("fixed-rtl", func(layer ui.Element) {
					fixedDirAtMount = ui.Untrack(c.Direction)
					ui.Row().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Width(200), s.Height(24)).Children(func() {
						fixedFirst = ui.Box().Style(s.Width(40), s.Height(20))
						ui.Box().Style(s.Width(40), s.Height(20))
					})
				})
			})
			// Inherited direction subtree inside the same window.
			ui.Row().Children(func() {
				Owner("inherited", func(layer ui.Element) {
					inheritedDirAtMount = ui.Untrack(c.Direction)
					ui.Row().Style(s.Position(s.Absolute), s.Top(30), s.Left(0), s.Width(200), s.Height(24)).Children(func() {
						inheritedFirst = ui.Box().Style(s.Width(40), s.Height(20))
						ui.Box().Style(s.Width(40), s.Height(20))
					})
				})
			})
		})
	}, 240, 100)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	if fixedDirAtMount != ui.RightToLeft {
		t.Fatalf("fixed RTL overlay mount direction = %v, want rtl", fixedDirAtMount)
	}
	if inheritedDirAtMount != ui.LeftToRight {
		t.Fatalf("inherited overlay mount direction = %v, want ltr", inheritedDirAtMount)
	}
	// In LTR window: fixed RTL overlay places its first child at X=160 (right edge),
	// while inherited overlay places its first child at X=0 (left edge).
	if got := fixedFirst.Bounds().X; got != 160 {
		t.Fatalf("fixed RTL first child X in LTR window = %v, want 160", got)
	}
	if got := inheritedFirst.Bounds().X; got != 0 {
		t.Fatalf("inherited first child X in LTR window = %v, want 0", got)
	}

	// Switching window direction to RTL flips the inherited overlay live to RTL
	// while keeping the fixed RTL overlay at RTL.
	tt.SetDirection(ui.RightToLeft)
	if got := inheritedFirst.Bounds().X; got != 160 {
		t.Fatalf("inherited first child X after SetDirection(RTL) = %v, want 160", got)
	}
	if got := fixedFirst.Bounds().X; got != 160 {
		t.Fatalf("fixed RTL first child X after SetDirection(RTL) = %v, want 160", got)
	}

	// Switching window direction back to LTR restores inherited overlay to LTR
	// while keeping the fixed RTL overlay anchored to RTL.
	tt.SetDirection(ui.LeftToRight)
	if got := inheritedFirst.Bounds().X; got != 0 {
		t.Fatalf("inherited first child X after SetDirection(LTR) = %v, want 0", got)
	}
	if got := fixedFirst.Bounds().X; got != 160 {
		t.Fatalf("fixed RTL first child X after SetDirection(LTR) = %v, want 160", got)
	}
}

func TestEscapeGuardMultiLayerNestedDismissalAndRepeat(t *testing.T) {
	ui.TakeTurn(t)
	outerOpen := ui.NewSignal(true)
	innerOpen := ui.NewSignal(true)
	var outerGuard *EscapeGuard
	var outerDismisses, innerDismisses int

	tt := ui.NewTester(func() {
		ui.Show(outerOpen, func() {
			outerGuard = NewEscapeGuard()
			Owner("outer-modal", func(outerLayer ui.Element) {
				outerLayer.OverlayShortcut(0, ui.KeyEscape, func() {
					if outerGuard.Suppressed() {
						return
					}
					outerDismisses++
					outerOpen.Set(false)
				})
				ui.Column().Style(s.Position(s.Absolute), s.Top(8), s.Left(8), s.Width(160), s.Height(80)).Children(func() {
					ui.Button("OuterAction").AutoFocus()
					ui.Show(innerOpen, func() {
						Owner("inner-menu", func(innerLayer ui.Element) {
							innerLayer.OverlayShortcut(0, ui.KeyEscape, func() {
								innerDismisses++
								outerGuard.Hold()
								innerOpen.Set(false)
							})
							ui.Button("InnerItem").AutoFocus()
						})
					})
				})
			})
		})
	}, 220, 120)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	// Holding Escape dismisses only the inner layer; repeated keydowns while held
	// must NOT dismiss the outer layer.
	tt.KeyPress(0, ui.KeyEscape)
	if innerOpen.Peek() || !outerOpen.Peek() || innerDismisses != 1 || outerDismisses != 0 {
		t.Fatalf("first Escape: innerOpen=%v outerOpen=%v inner=%d outer=%d",
			innerOpen.Peek(), outerOpen.Peek(), innerDismisses, outerDismisses)
	}
	tt.KeyPress(0, ui.KeyEscape)
	if !outerOpen.Peek() || outerDismisses != 0 {
		t.Fatalf("repeated held Escape dismissed outer modal: outerOpen=%v outer=%d", outerOpen.Peek(), outerDismisses)
	}

	// Releasing Escape disarms the guard; the next fresh Escape closes the outer modal.
	tt.KeyRelease(0, ui.KeyEscape)
	tt.Key(0, ui.KeyEscape)
	if outerOpen.Peek() || outerDismisses != 1 {
		t.Fatalf("fresh Escape did not dismiss outer modal: outerOpen=%v outer=%d", outerOpen.Peek(), outerDismisses)
	}
}
