package messagenav

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestThemeProbeCoalescesPendingBounceBeforePostDrain(t *testing.T) {
	lightApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	darkApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	oledApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, DarkPreset: theme.PresetQuietNoir})
	themeA := *lightApp.Theme
	themeB := *darkApp.Theme
	themeC := *oledApp.Theme

	p := &disabledProbe{
		overrideTheme: ui.NewSignal[*ui.Theme](&themeA).OwnedWrite(),
		alive:         true,
	}

	var queue []func()
	enqueue := func(fn func()) { queue = append(queue, fn) }

	emits := 0
	var got *ui.Theme
	tt := ui.NewTester(func() {
		ui.Watch(p.overrideTheme.Get, func(next, prev *ui.Theme) {
			if prev != nil || next != &themeA {
				emits++
			}
			got = next
		})
	}, 100, 100)
	_ = tt

	// Sample B then bounce back to A before draining the queued post.
	p.sampleTheme(&themeB, enqueue)
	if len(queue) != 1 {
		t.Fatalf("post count after B = %d, want 1", len(queue))
	}
	p.sampleTheme(&themeA, enqueue)
	if len(queue) != 1 {
		t.Fatalf("post count after B->A = %d, want 1", len(queue))
	}
	for _, fn := range queue {
		fn()
	}
	queue = nil
	if emits != 0 {
		t.Fatalf("B->A bounce emitted %d updates, want 0", emits)
	}
	if got == nil || *got != themeA {
		t.Fatalf("final theme after B->A = %+v, want A", got)
	}

	// Sample B then C before draining: must emit once with C.
	p.sampleTheme(&themeB, enqueue)
	p.sampleTheme(&themeC, enqueue)
	if len(queue) != 1 {
		t.Fatalf("post count after B->C = %d, want 1", len(queue))
	}
	for _, fn := range queue {
		fn()
	}
	if emits != 1 {
		t.Fatalf("B->C coalesced emitted %d updates, want 1", emits)
	}
	if got == nil || *got != themeC {
		t.Fatalf("final theme after B->C = %+v, want C", got)
	}
}
