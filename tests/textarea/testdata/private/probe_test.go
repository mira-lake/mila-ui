package textarea

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDisabledProbeReverseSampleCancelsInFlightPost(t *testing.T) {
	lightTok := theme.Resolve(theme.AppearanceLight, false)
	darkTok := theme.Resolve(theme.AppearanceDark, false)

	var queued []func()
	p := &disabledProbe{
		disSig:        ui.NewSignal(false).OwnedWrite(),
		baseTokens:    ui.NewSignal(lightTok),
		overrideTheme: ui.NewSignalFunc[*ui.Theme](nil, paintutil.SameTheme).OwnedWrite(),
		alive:         true,
		postFn: func(fn func()) {
			queued = append(queued, fn)
		},
	}

	// Sample B (dark + disabled), deduplicate repeated B, then reverse back to A
	// (light + enabled) before the queued Post executes.
	p.sample(darkTok.Native, true, nil)
	if len(queued) != 1 {
		t.Fatalf("first B sample queued %d posts, want 1", len(queued))
	}
	p.sample(darkTok.Native, true, nil)
	if len(queued) != 1 {
		t.Fatalf("duplicate B sample queued %d posts, want 1", len(queued))
	}
	p.sample(lightTok.Native, false, nil)
	if len(queued) != 1 {
		t.Fatalf("reverse A sample unexpectedly queued extra post: %d", len(queued))
	}

	// Drain delayed Post callbacks; stale B must be discarded.
	for _, fn := range queued {
		fn()
	}
	if p.disSig.Peek() {
		t.Fatal("stale B disabled state committed after A->B->A reverse sample")
	}
	if p.overrideTheme.Peek() != nil {
		t.Fatalf("stale B theme committed after A->B->A reverse sample: %v", p.overrideTheme.Peek())
	}
}
