package sidebar

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func bumpRev(sig *ui.Signal[uint64]) {
	if sig != nil {
		sig.Set(sig.Peek() + 1)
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
		return paintutil.DisabledNow(root, probe)
	}
	ui.OnCleanup(func() {
		root = ui.Element{}
		probe = ui.Element{}
	})
	return reactive, syncCheck
}

func mountTreePane(root ui.Element, scroll *ui.ScrollState, header, footer func(), padding s.Attr, body func(scroller ui.Element)) ui.Element {
	var scroller ui.Element
	root.Children(func() {
		paneSlot(header)
		scroller = ui.ScrollView().Style(
			s.Width(s.Fill),
			s.Grow(1),
			s.MinHeight(0),
			padding,
		).ScrollbarInsets(s.Pad(4, 0, 4, 0)).TrackScroll(scroll)
		if body != nil {
			body(scroller)
		}
		paneSlot(footer)
	})
	return scroller
}

// mountActionMenuHost returns a valid chainable element even for ContextOnly
// menus and propagates chained or inherited Disabled state on the returned
// host to both the inline trigger and row context menu without self-locking.
func mountActionMenuHost(state *menu.ActionMenuState, opts menu.ActionMenuOptions, contextTarget ui.Element) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	if opts.ContextOnly && contextTarget.Valid() {
		// ContextOpen is published before the popup measures its rows. Keep
		// closed rows independent of the host's reactive action sources.
		actions := opts.Actions
		opts.Actions = func() []menu.ActionItem {
			if !state.IsContextOpen() || actions == nil {
				return nil
			}
			return actions()
		}
		host := paintutil.InertOwner()
		probe, _ := paintutil.PassiveLeaf(host, paintutil.WatchDisabledStyle)
		disSize := probe.Size()
		opts.Disabled = func() bool {
			if disSize.Get().Width > 0 {
				return true
			}
			if !host.Valid() || !probe.Valid() {
				return true
			}
			return paintutil.DisabledNow(host, probe)
		}
		host.Children(func() {
			menu.ActionMenu(state, opts, contextTarget)
		})
		ui.OnCleanup(func() {
			host = ui.Element{}
			probe = ui.Element{}
		})
		return host
	}

	return menu.ActionMenu(state, opts, contextTarget)
}

func sidebarHoverCard(
	anchor ui.Element,
	id string,
	scope *hovercard.Scope,
	placement hovercard.Placement,
	width, maxHeight float32,
	openDelay, warmDelay time.Duration,
	label prop.Text,
	interactive bool,
	suppress prop.Bool,
	content func(),
) ui.Reader[ui.Element] {
	c := ui.Current()
	mountCard := func(nativeDelay time.Duration) ui.Reader[ui.Element] {
		return hovercard.HoverCard(anchor, hovercard.Options{
			ID:          id,
			Scope:       scope,
			Placement:   resolveSidebarHoverPlacement(placement),
			Width:       width,
			MaxHeight:   maxHeight,
			OpenDelay:   resolveSlowOpenDelayFor(nativeDelay, openDelay),
			WarmDelay:   resolveSlowWarmDelayFor(nativeDelay, warmDelay),
			Label:       label,
			Interactive: interactive,
			Disabled:    suppress,
		}, content)
	}
	if openDelay != 0 && warmDelay != 0 {
		return mountCard(0)
	}
	panelSig := ui.NewSignal(ui.Element{}).OwnedWrite()
	ui.OnCleanup(func() { panelSig.Set(ui.Element{}) })
	mount.KeyedUint64(func() uint64 {
		return uint64(c.Theme().TooltipDelay)
	}, func(raw uint64) {
		r := mountCard(time.Duration(raw))
		panelSig.Set(r.Peek())
		var next, prev ui.Element
		readers.Watch(func() bool {
			next = r.Get()
			return next == prev
		}, func() {
			panelSig.Set(next)
			prev = next
		})
	})
	return panelSig
}
