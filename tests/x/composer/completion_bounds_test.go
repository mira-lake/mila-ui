package composer_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestCompletionPopupClampsTopAndFlipsBelowNearViewportTop(t *testing.T) {
	items := make([]composer.CompletionItem, 0, 12)
	for i := range 12 {
		items = append(items, composer.CompletionItem{
			ID:       fmt.Sprintf("file-%d", i),
			Trigger:  composer.TriggerMention,
			Label:    fmt.Sprintf("module_%02d.go", i),
			Subtitle: "pkg/service",
			Category: "file",
		})
	}

	openCompletion := func(t *testing.T, tt *testkit.Harness) ui.AccessInfo {
		t.Helper()
		tt.SetLocale("en")
		tt.Frame()
		tf, ok := tt.AccessByRole(ui.RoleTextField, "")
		if !ok {
			t.Fatal("missing composer text field")
		}
		tt.ClickAt(ui.Point{X: tf.Bounds.X + 16, Y: tf.Bounds.Y + 16})
		tt.Type("@")
		tt.Frame()
		tt.Frame()
		popup, ok := tt.AccessByRole(ui.RolePopup, "")
		if !ok {
			t.Fatal("expected @ completion popup to open")
		}
		return popup
	}

	t.Run("FlipsBelowWhenNearTopHeader", func(t *testing.T) {
		state := composer.NewState()
		tt := testkit.NewDeferred(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(130, 40, 0, 40)).Children(func() {
				composer.Composer(state, composer.Options{
					Completion: composer.CompletionOptions{Items: itemsVal(items)},
				})
			})
		}, 1024, 900)
		popup := openCompletion(t, tt)
		if popup.Bounds.Y < 64 {
			t.Fatalf("completion popup encroached into desktop top header bar: bounds=%+v", popup.Bounds)
		}
		if popup.Bounds.Y < 130 {
			t.Fatalf("expected completion popup to flip below near-top composer, got bounds=%+v", popup.Bounds)
		}
	})

	t.Run("ClampsAboveToTopSafeInset", func(t *testing.T) {
		state := composer.NewState()
		tt := testkit.NewDeferred(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(250, 40, 0, 40)).Children(func() {
				composer.Composer(state, composer.Options{
					Completion: composer.CompletionOptions{Items: itemsVal(items)},
				})
			})
		}, 1024, 900)
		popup := openCompletion(t, tt)
		if popup.Bounds.Y < 64 {
			t.Fatalf("completion popup crossed desktop top safe inset: bounds=%+v", popup.Bounds)
		}
	})

	// Tight above-room boundary matrix (spaceAbove = 0, 20, 79, 80, 81) with a
	// tall expanded composer filling the rest of the viewport so spaceBelow == 0
	// and the popup must never cross the 64 DIP desktop top-safe zone.
	for _, spaceAbove := range []float32{0, 20, 79, 80, 81} {
		t.Run(fmt.Sprintf("TightSpaceAbove_%.0f", spaceAbove), func(t *testing.T) {
			const (
				winH    = 600
				topSafe = float32(64)
				gap     = float32(6)
			)
			topPad := topSafe + gap + spaceAbove
			state := composer.NewState()
			state.Expanded = true
			tt := testkit.NewDeferred(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(topPad, 40, 12, 40)).Children(func() {
					composer.Composer(state, composer.Options{
						ExpandedHeight: float32Val(float32(winH) - topPad - 60),
						Completion:     composer.CompletionOptions{Items: itemsVal(items)},
					})
				})
			}, 1024, winH)
			popup := openCompletion(t, tt)
			if popup.Bounds.Y < topSafe {
				t.Fatalf("spaceAbove=%.0f: popup crossed 64 DIP top-safe zone: bounds=%+v", spaceAbove, popup.Bounds)
			}
			if popup.Bounds.H > spaceAbove+1 {
				t.Fatalf("spaceAbove=%.0f: popup height %.1f exceeded available room %.0f (bounds=%+v)",
					spaceAbove, popup.Bounds.H, spaceAbove, popup.Bounds)
			}
		})
	}

	// Tight below-room boundary matrix (spaceBelow = 20, 79, 80, 81) with
	// spaceAbove == 0 so the popup flips below and stays strictly inside the
	// viewport bottom edge (vh - 12).
	for _, spaceBelow := range []float32{20, 79, 80, 81} {
		t.Run(fmt.Sprintf("TightSpaceBelow_%.0f", spaceBelow), func(t *testing.T) {
			const (
				winH   = 600
				edge   = float32(12)
				gap    = float32(6)
				topPad = float32(70)
			)
			state := composer.NewState()
			state.Expanded = true
			var anchorY, anchorH float32
			tt := testkit.NewDeferred(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(topPad, 40, 0, 40)).Children(func() {
					card := composer.Composer(state, composer.Options{
						ExpandedHeight: float32Val(float32(winH) - topPad - edge - gap - spaceBelow - 76),
						Completion:     composer.CompletionOptions{Items: itemsVal(items)},
					})
					if b := card.Bounds(); b.H > 0 {
						anchorY, anchorH = b.Y, b.H
					}
				})
			}, 1024, winH)
			popup := openCompletion(t, tt)
			if popup.Bounds.Y < 64 {
				t.Fatalf("spaceBelow=%.0f: popup crossed top-safe zone: bounds=%+v", spaceBelow, popup.Bounds)
			}
			if popup.Bounds.Y+popup.Bounds.H > float32(winH)-edge+1 {
				t.Fatalf("spaceBelow=%.0f: popup overflowed bottom viewport edge (anchorY=%.1f anchorH=%.1f bounds=%+v)",
					spaceBelow, anchorY, anchorH, popup.Bounds)
			}
		})
	}
}
