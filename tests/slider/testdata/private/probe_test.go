package slider

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPaintStateProbeReverseSampleCancelsInFlightPost(t *testing.T) {
	lightApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	darkApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	lightNative := *lightApp.Tokens().Native
	darkNative := *darkApp.Tokens().Native

	lightTok := lightApp.Tokens()
	baseTokens := ui.NewSignal(&lightTok)
	var queue []func()
	disEvents := 0
	probe := &paintStateProbe{
		disabledSig: ui.NewSignal(false).OwnedWrite(),
		themeSig:    ui.NewSignal[*ui.Theme](nil).OwnedWrite(),
		baseTokens:  baseTokens,
		alive:       true,
		postFn: func(fn func()) {
			queue = append(queue, fn)
		},
	}
	opts := paintProbeOptions{
		onDisabled: func(bool) { disEvents++ },
	}

	// Sample B (disabled + dark subtree theme): queues one Post.
	probe.sample(nil, true, &darkNative, nil, opts)
	if len(queue) != 1 {
		t.Fatalf("expected 1 queued Post after A -> B sample, got %d", len(queue))
	}
	// Duplicate B sample before Post flushes: coalesced, no second Post.
	probe.sample(nil, true, &darkNative, nil, opts)
	if len(queue) != 1 {
		t.Fatalf("duplicate B sample should not queue another Post, got %d", len(queue))
	}
	// Reverse back to A (enabled + base light theme) before Post flushes:
	// must invalidate the stale B Post so delayed execution commits nothing.
	probe.sample(nil, false, &lightNative, nil, opts)
	if len(queue) != 1 {
		t.Fatalf("reverse A -> B -> A sample should cancel without queueing, got %d", len(queue))
	}

	for _, fn := range queue {
		fn()
	}
	if probe.disabledSig.Peek() {
		t.Fatal("stale B Post committed disabled=true after reverse sample back to A")
	}
	if probe.themeSig.Peek() != nil {
		t.Fatalf("stale B Post committed theme override %+v after reverse sample back to A", probe.themeSig.Peek())
	}
	if disEvents != 0 {
		t.Fatalf("onDisabled callback fired %d times on canceled Post, want 0", disEvents)
	}

	// Next B transition after cancellation must schedule and commit normally.
	queue = nil
	probe.sample(nil, true, &darkNative, nil, opts)
	if len(queue) != 1 {
		t.Fatalf("expected 1 queued Post after fresh A -> B sample, got %d", len(queue))
	}
	for _, fn := range queue {
		fn()
	}
	if !probe.disabledSig.Peek() {
		t.Fatal("fresh B Post did not commit disabled=true")
	}
	if probe.themeSig.Peek() == nil || *probe.themeSig.Peek() != darkNative {
		t.Fatalf("fresh B Post committed theme = %+v, want dark native theme", probe.themeSig.Peek())
	}
	if disEvents != 1 {
		t.Fatalf("onDisabled callback count = %d, want 1", disEvents)
	}
}
