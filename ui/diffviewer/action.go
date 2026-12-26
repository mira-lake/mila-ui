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
func allowAction[T comparable](b ui.Element, dis *disabledTracker, owner func() T) func() bool {
	return guardAction(b, dis, owner, func(a, b T) bool { return a == b })
}

func guardAction[T any](b ui.Element, dis *disabledTracker, owner func() T, same func(T, T) bool) func() bool {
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
			return same(atPress, owner())
		}
	})
	return func() bool {
		return !blocked() && b.Valid() && !hidden.Peek() && !dis.now()
	}
}

func bindAction[T comparable](b ui.Element, dis *disabledTracker, owner func() T, run func()) {
	bindAllowed(b, allowAction(b, dis, owner), run)
}

func bindAllowed(b ui.Element, allow func() bool, run func()) {
	act := func() {
		if allow() {
			run()
		}
	}
	b.OnClick(act).OnShortcut(0, ui.KeyEnter, act)
}

// bindSeparatorAction binds click and Enter activation for separator buttons
// inside native diff editors where pointer capture is owned by the editor.
func bindSeparatorAction(b ui.Element, alive *bool, dis *disabledTracker, rev func() uint64, valid func() bool, run func()) {
	c := ui.Current()
	var (
		pressed   bool
		pressRev  uint64
		pressGen  uint64
		blockNext bool
	)
	b.OnKey(func(ui.KeyEvent) bool {
		blockNext = false
		return false
	})
	b.OnPointer(func(ev ui.PointerEvent) {
		if !*alive {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			pressed = false
			if ev.Button == 0 && valid() && !dis.now() {
				pressed = true
				pressRev = rev()
				if dis != nil {
					pressGen = dis.gen
				}
				blockNext = false
			}
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			wasPressed := pressed
			pressed = false
			sameGen := dis == nil || dis.gen == pressGen
			if wasPressed && sameGen && rev() == pressRev && valid() && !dis.now() {
				return
			}
			blockNext = true
			c.Post(func() {
				if *alive {
					blockNext = false
				}
			})
		case ui.PointerCancel:
			pressed = false
			blockNext = false
		}
	})
	b.OnClick(func() {
		if !*alive {
			return
		}
		if blockNext {
			blockNext = false
			return
		}
		if valid() && !dis.now() {
			run()
		}
	})
	b.OnShortcut(0, ui.KeyEnter, func() {
		if *alive && valid() && !dis.now() {
			run()
		}
	})
}
