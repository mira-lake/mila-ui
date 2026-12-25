package quotapool

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type host struct {
	tokens   ui.Reader[*theme.Tokens]
	dir      ui.Reader[ui.Direction]
	rtl      ui.Reader[bool]
	disabled ui.Reader[bool]
	syncDis  func() bool
	reduced  ui.Reader[bool]
}

// observeHost tracks the native theme, inherited direction, disabled state, and
// scoped reduced-motion policy on root without touching root's own Disabled binding.
func observeHost(root ui.Element) *host {
	c := ui.Current()
	tokens := paintutil.ObserveTheme(root)
	dir := mount.WatchDirection(c, root)
	rtl := ui.NewMemo(func() bool { return dir.Get() == ui.RightToLeft })
	disabled, syncDis := observeHostDisabled(root)
	return &host{
		tokens:   tokens,
		dir:      dir,
		rtl:      rtl,
		disabled: disabled,
		syncDis:  syncDis,
		reduced:  motion.Reduced(),
	}
}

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

func (h *host) disabledNow() bool {
	return h != nil && h.syncDis != nil && h.syncDis()
}

func (h *host) paintTokens(p *ui.Painter) *theme.Tokens {
	return paintutil.PaintTokens(h.tokens.Peek(), p.Theme())
}

func tokensStyle(tokens ui.Reader[*theme.Tokens], fn func(*theme.Tokens) s.Attr) s.Attr {
	return s.Dynamic(func() s.Attr {
		return fn(tokens.Get())
	})
}

func (h *host) still(target ui.Element, ownDisabled func() bool) ui.Reader[bool] {
	c := ui.Current()
	active, hidden, view := c.WindowActive(), c.WindowHidden(), target.InView(ui.InViewOptions{})
	return ui.NewMemo(func() bool {
		own := ownDisabled != nil && ownDisabled()
		return h.disabled.Get() || own || h.reduced.Get() || !active.Get() || hidden.Get() || !view.Get()
	})
}

func bindAction(el ui.Element, owner func() cardAction, available func() bool, run func(pointer bool)) {
	blocked := mount.GuardTargetRelease(el, func() func() bool {
		start := owner()
		enabled := available()
		return func() bool { return enabled && start == owner() }
	})
	c := ui.Current()
	alive := mount.Alive()
	pointer := false
	el.OnPointer(func(ev ui.PointerEvent) {
		pointer = ev.Kind == ui.PointerRelease && ev.Button == 0
		if pointer {
			c.Post(func() {
				if *alive {
					pointer = false
				}
			})
		}
	})
	el.OnClick(func() {
		if !blocked() && el.Valid() && available() {
			run(pointer)
		}
		pointer = false
	})
}
