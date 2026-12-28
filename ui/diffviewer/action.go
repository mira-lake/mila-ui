package diffviewer

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func label(key string) prop.Text {
	return i18n.Live(ui.Current(), key)
}

type disabledTracker struct {
	host     ui.Element
	sentinel ui.Element
	eff      ui.Reader[bool]
	gen      uint64
}

func trackDisabled(host ui.Element) *disabledTracker {
	tr := &disabledTracker{
		host:     host,
		sentinel: paintutil.DisabledProbe(host),
		eff:      paintutil.EffectiveDisabled(host),
	}
	readers.WatchBool(tr.eff.Get, func(dis, prev bool) {
		if dis && !prev {
			tr.gen++
		}
	})
	return tr
}

func (t *disabledTracker) now() bool {
	if t == nil {
		return false
	}
	if !t.host.Valid() || !t.sentinel.Valid() {
		return t.eff.Peek()
	}
	return paintutil.DisabledNow(t.host, t.sentinel)
}

// allowAction ties each primary pointer release and Space activation on child
// button b to its original press owner and availability generation.
func allowAction(b ui.Element, dis *disabledTracker, owner func() any) func() bool {
	hidden := ui.Current().WindowHidden()
	blocked := mount.GuardTargetRelease(b, func() func() bool {
		atPress := owner()
		var atGen uint64
		if dis != nil {
			atGen = dis.gen
		}
		return func() bool {
			ui.Flush()
			if dis != nil && (dis.gen != atGen || dis.now()) {
				return false
			}
			return atPress == owner()
		}
	})
	return func() bool {
		return !blocked() && b.Valid() && !hidden.Peek() && !dis.now()
	}
}

func bindAction(b ui.Element, dis *disabledTracker, owner func() any, run func()) {
	allow := allowAction(b, dis, owner)
	act := func() {
		if allow() {
			run()
		}
	}
	b.OnClick(act).OnShortcut(0, ui.KeyEnter, act)
}

// Keep the native separator lifetime check alongside the same revision and
// availability guard used by the toolbar, including Space releases.
func bindSeparatorAction(b ui.Element, alive *bool, dis *disabledTracker, rev func() uint64, valid func() bool, run func()) {
	bindAction(b, dis, func() any { return rev() }, func() {
		if *alive && valid() {
			run()
		}
	})
}
