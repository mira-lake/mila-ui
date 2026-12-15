package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func settleGallery(t *testing.T, tt *ui.Tester, maxFrames int) {
	t.Helper()
	for i := range maxFrames {
		if !galleryPending(tt) {
			return
		}
		tt.Frame()
		_ = i
	}
	if galleryPending(tt) {
		next, ok := tt.NextTimer()
		t.Fatalf("gallery did not settle within %d frame(s) (animating=%t frameRequested=%t timers=%d nextTimer=(%v,%t))",
			maxFrames, tt.Animating(), tt.FrameRequested(), tt.Timers(), next, ok)
	}
}

func assertGalleryZeroIdleRepaints(t *testing.T, tt *ui.Tester, frames int) {
	t.Helper()
	if tt.Animating() || tt.FrameRequested() || tt.Timers() != 0 {
		next, ok := tt.NextTimer()
		t.Fatalf("gallery not settled before idle check (animating=%t frameRequested=%t timers=%d nextTimer=(%v,%t))",
			tt.Animating(), tt.FrameRequested(), tt.Timers(), next, ok)
	}
	before := tt.Stats()
	for i := range frames {
		tt.Frame()
		if tt.Animating() || tt.FrameRequested() || tt.Timers() != 0 {
			next, ok := tt.NextTimer()
			t.Fatalf("gallery scheduled unexpected idle work on tick %d/%d (animating=%t frameRequested=%t timers=%d nextTimer=(%v,%t))",
				i+1, frames, tt.Animating(), tt.FrameRequested(), tt.Timers(), next, ok)
		}
	}
	after := tt.Stats()
	if painted := after.Painted - before.Painted; painted != 0 {
		t.Errorf("gallery repainted %d node(s) across %d idle frame(s), want 0", painted, frames)
	}
	if bindings := after.Bindings - before.Bindings; bindings != 0 {
		t.Errorf("gallery ran %d binding(s) across %d idle frame(s), want 0", bindings, frames)
	}
	if made := after.Made - before.Made; made != 0 {
		t.Errorf("gallery created %d node(s) across %d idle frame(s), want 0", made, frames)
	}
	if layers := after.Layers - before.Layers; layers != 0 {
		t.Errorf("gallery repainted %d layer(s) across %d idle frame(s), want 0", layers, frames)
	}
}

func assertGalleryCleanUnmount(t *testing.T, tt *ui.Tester, mounted *ui.Signal[bool]) {
	t.Helper()
	mounted.Set(false)
	for range 4 {
		tt.Frame()
	}
	for kind, issues := range map[string][]string{
		"untracked read": tt.Untracked(),
		"owned write":    tt.OwnedWrites(),
		"store write":    tt.StoreWrites(),
		"static effect":  tt.StaticEffects(),
	} {
		if len(issues) != 0 {
			t.Errorf("%s (%d occurrences), first at %s", kind, len(issues), issues[0])
		}
	}
	if galleryPending(tt) {
		next, ok := tt.NextTimer()
		t.Fatalf("gallery left pending work after unmount (animating=%t frameRequested=%t timers=%d nextTimer=(%v,%t))",
			tt.Animating(), tt.FrameRequested(), tt.Timers(), next, ok)
	}
	assertGalleryZeroIdleRepaints(t, tt, 20)
}

func TestGalleryCatalogIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components")

	tt := newGalleryTester(t, func() {
		ui.Show(mounted, s.View)
	}, 1440, 844, ui.TesterOptions{
		Preferences:  ui.Preferences{ReduceMotion: true},
		ReduceMotion: true,
	})

	settleGallery(t, tt, 120)
	assertGalleryZeroIdleRepaints(t, tt, 100)
	assertGalleryCleanUnmount(t, tt, mounted)
	s.Close()
}

func TestGalleryDetailIdleRepaintsAndCleanUnmount(t *testing.T) {
	t.Run("ReducedMotion", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		s := New()
		t.Cleanup(s.Close)
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/input-text")

		tt := newGalleryTester(t, func() {
			ui.Show(mounted, s.View)
		}, 1440, 844, ui.TesterOptions{
			Preferences:  ui.Preferences{ReduceMotion: true},
			ReduceMotion: true,
		})

		settleGallery(t, tt, 120)
		assertGalleryZeroIdleRepaints(t, tt, 100)
		assertGalleryCleanUnmount(t, tt, mounted)
		s.Close()
	})

	t.Run("SettledNormalMotion", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		s := New()
		t.Cleanup(s.Close)
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/input-text")

		tt := newGalleryTester(t, func() {
			ui.Show(mounted, s.View)
		}, 1440, 844)

		settleGallery(t, tt, 120)
		assertGalleryZeroIdleRepaints(t, tt, 100)
		assertGalleryCleanUnmount(t, tt, mounted)
		s.Close()
	})
}
