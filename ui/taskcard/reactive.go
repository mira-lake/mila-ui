package taskcard

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type resolvedLabels struct {
	from, to, copy, instruction, unread, waiting                                  string
	unknown, dispatched, queued, running, returned, failed, interrupted, canceled string
}

func cardLabels(c *ui.Context, l Labels) *ui.Memo[*resolvedLabels] {
	return ui.NewMemoFunc(func() *resolvedLabels {
		return new(resolveLabels(c, l))
	}, func(a, b *resolvedLabels) bool { return *a == *b })
}

func cardObservation(read func() Observation) func() Observation {
	if read == nil {
		return zeroObservation
	}
	m := ui.NewMemoFunc(func() *Observation {
		return new(read())
	}, func(a, b *Observation) bool { return *a == *b })
	return func() Observation { return *m.Get() }
}

func zeroObservation() Observation { return Observation{} }

// observeHostDisabled mounts a passive layout-and-transform probe on root
// without touching root's own Disabled binding. The reactive reader settles
// during layout before paint, while the synchronous check reads inherited
// disabled state immediately inside input handlers before layout runs.
func observeHostDisabled(root ui.Element) (ui.Reader[bool], func() bool) {
	probe, ok := paintutil.PassiveLeaf(root, paintutil.WatchDisabledStyle)
	if !ok {
		return readers.FlagOf(prop.False), func() bool { return !root.Valid() }
	}
	sz := probe.Size()
	reactive := ui.NewMemo(func() bool {
		return sz.Get().Width > 0
	})
	syncCheck := func() bool {
		if !root.Valid() || !probe.Valid() {
			return true
		}
		ui.Flush()
		if !root.Valid() || !probe.Valid() {
			return true
		}
		if _, _, ok := root.WindowToLocal(0, 0); ok {
			return paintutil.DisabledNow(root, probe)
		}
		return reactive.Peek()
	}
	ui.OnCleanup(func() {
		root = ui.Element{}
		probe = ui.Element{}
	})
	return reactive, syncCheck
}

func bindTokenRepaint(el ui.Element, alive *bool, tokens ui.Reader[*theme.Tokens]) {
	initialized := false
	readers.WatchUint64(func() uint64 {
		return paintutil.TokenStamp(tokens.Get())
	}, func(_, _ uint64) {
		if initialized && *alive && el.Valid() {
			el.Repaint()
		}
		initialized = true
	})
	ui.OnCleanup(func() { el = ui.Element{} })
}
