package meter

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (st *ContextCapacityState) canRead(target ContextRead) bool {
	if st == nil {
		return false
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	cats := st.snapshot.Categories
	return st.core.CanRead(
		metercore.ContextRead{Ref: toCoreRef(target.Ref), Category: target.Category},
		st.snapshot.Readable,
		len(cats),
		func(i int) (string, bool) { return cats[i].ID, cats[i].Readable },
	)
}

func mountContextCategoryReadButton(
	c *ui.Context,
	alive *bool,
	stateVersioned ui.Reader[mount.Owner[*ContextCapacityState]],
	expectedOwner *ContextCapacityState,
	target ContextRead,
	labelFn func() string,
	readCb func() func(ContextRead),
	tokens ui.Reader[*theme.Tokens],
	popoverUnavailable func() bool,
	onReadFocus func(bool),
	restoreTriggerFocus func(),
) ui.Element {
	btnFocused := false
	ui.OnCleanup(func() {
		if btnFocused {
			btnFocused = false
			if onReadFocus != nil {
				onReadFocus(false)
			}
			if restoreTriggerFocus != nil {
				restoreTriggerFocus()
			}
		}
	})
	btn := ui.ButtonBase().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.MinHeight(24),
		s.Padding(0),
		s.Cursor(s.CursorPointer),
		paintutil.ControlRadius(tokens),
	).Label(labelFn)
	btn.OnFocus(func(in bool) {
		btnFocused = in
		if onReadFocus != nil {
			onReadFocus(in)
		}
	})
	mount.BindOwnerClick(btn, alive, stateVersioned,
		func(cur *ContextCapacityState) bool {
			return cur != nil && cur == expectedOwner && cur.canRead(target) && readers.UntrackValue(readCb) != nil
		},
		func(cur *ContextCapacityState) {
			if cur != expectedOwner || !cur.canRead(target) {
				return
			}
			if fn := readers.UntrackValue(readCb); fn != nil {
				fn(target)
			}
		},
		mount.ClickOptions{Unavailable: popoverUnavailable,
			Stale: restoreTriggerFocus},
	)
	return btn
}

func mountContextFullReadButton(
	c *ui.Context,
	alive *bool,
	stateVersioned ui.Reader[mount.Owner[*ContextCapacityState]],
	expectedOwner *ContextCapacityState,
	ref ContextRef,
	readCb func() func(ContextRead),
	tokens ui.Reader[*theme.Tokens],
	effectiveDisabled ui.Reader[bool],
	popoverUnavailable func() bool,
	onReadFocus func(bool),
	restoreTriggerFocus func(),
) {
	target := ContextRead{Ref: ref}
	labelFn := func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "capacityRead", nil) }

	btnHovered := ui.NewSignal(false).OwnedWrite()
	btnFocused := ui.NewSignal(false).OwnedWrite()
	btnPressed := ui.NewSignal(false).OwnedWrite()
	winHidden := c.WindowHidden()

	ui.OnCleanup(func() {
		if btnFocused.Peek() {
			btnFocused.Set(false)
			if onReadFocus != nil {
				onReadFocus(false)
			}
			if restoreTriggerFocus != nil {
				restoreTriggerFocus()
			}
		}
	})

	b := button.IconButton(labelFn, icons.Maximize2(), button.Style{
		Variant: button.Quiet,
		Size:    button.Small,
	}).Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		pressed := btnPressed.Get()
		hovered := btnHovered.Get()
		focused := btnFocused.Get()
		var attrs []s.Attr
		if !pressed && !hovered && !focused {
			attrs = append(attrs, s.TextColor(tok.Text.Tertiary))
		}
		if !pressed {
			bg := s.Transparent
			edge := s.Transparent
			if hovered {
				bg = tok.Action.GhostHover
				if tok.Traits.StrongBorders {
					edge = tok.Action.GhostBorderHover
				}
			}
			attrs = append(attrs, s.Pressed(s.Background(bg), s.BorderColor(edge), s.Scale(1)))
		}
		return s.Of(attrs...)
	}))

	b.OnHover(func(in bool) {
		if !*alive {
			return
		}
		if btnHovered.Peek() != in {
			btnHovered.Set(in)
		}
		if !in && btnPressed.Peek() {
			btnPressed.Set(false)
		}
	})
	b.OnFocus(func(in bool) {
		if *alive {
			if btnFocused.Peek() != in {
				btnFocused.Set(in)
			}
			if !in && btnPressed.Peek() {
				btnPressed.Set(false)
			}
		}
		if onReadFocus != nil {
			onReadFocus(in)
		}
	})
	ui.Watch(func() bool {
		dis := effectiveDisabled.Get()
		hid := winHidden.Get()
		return dis || hid
	}, func(unavail, _ bool) {
		if *alive && unavail && btnPressed.Peek() {
			btnPressed.Set(false)
		}
	})

	mount.BindOwnerClick(b, alive, stateVersioned,
		func(cur *ContextCapacityState) bool {
			return cur != nil && cur == expectedOwner && cur.canRead(target) && readers.UntrackValue(readCb) != nil
		},
		func(cur *ContextCapacityState) {
			if cur != expectedOwner || !cur.canRead(target) {
				return
			}
			if fn := readers.UntrackValue(readCb); fn != nil {
				fn(target)
			}
		},
		mount.ClickOptions{Unavailable: popoverUnavailable,
			Stale: restoreTriggerFocus,
			Pressed: func(on bool) {
				if *alive && btnPressed.Peek() != on {
					btnPressed.Set(on)
				}
			}},
	)
}
