package menu

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func buildActionLevel(list []ActionItem, objectID string, sum menucore.ActionSummary) *menuRows[ActionItem] {
	var tracker menucore.OccurrenceTracker
	rows := newMenuRows[ActionItem](sum.ItemCount)
	for section := range menucore.ActionSectionCount {
		if sum.SectionMask&(1<<section) == 0 {
			continue
		}
		if len(rows.order) > 0 {
			// A separator has no occurrence, even an empty ID starts at one.
			rows.order = append(rows.order, rowSlot{action: true, section: section})
		}
		tracker.Reset()
		for i := range list {
			a := &list[i]
			if a.Section != section {
				continue
			}
			meta := actionItemMeta(a)
			rows.add(rowSlot{
				action:   true,
				key:      tracker.Next(a.ID),
				objectID: objectID,
				section:  section,
				kind:     menucore.ClassifyEntry(meta.HasChildren, false, false),
				hold:     !meta.HasChildren && meta.HasHold,
				keepOpen: menucore.ActionItemKeepOpen(meta),
			}, *a)
		}
	}
	return &rows
}

func (o *actionOpening) rows(m *ui.MenuParts, panel ui.Element, holdHub *menuHoldPanelHub, tokens ui.Reader[*theme.Tokens], actions func() []ActionItem, layout ui.Reader[*actionLevelLayout], prefix []menucore.ActionStep, firstFocus *initialMenuFocus) {
	c := ui.Current()
	p := o.popup
	level := ui.NewMemo(func() *menuRows[ActionItem] {
		return buildActionLevel(actions(), p.session.objectID(), layout.Get().summary)
	})
	mountRows(func() []rowSlot { return level.Get().order }, func(sl rowSlot) {
		if !sl.key.Valid() {
			menuSeparator()
			return
		}
		step := menucore.ActionStep{Section: sl.section, Key: sl.key}
		action := func() ActionItem { return level.Get().data[sl] }
		disabled := ui.NewMemo(func() bool {
			a := action()
			return menucore.ActionItemDisabled(actionItemMeta(&a), p.session.st.DispatchedID())
		})

		item, sub := sl.item(m, disabled)
		if firstFocus != nil {
			firstFocus.offer(item, disabled)
		}
		if o.placement != nil && len(prefix) == 0 {
			o.placement.track(item, sl)
		}

		pressed := trackItemPressed(item)
		render := ui.NewMemoFunc(func() *entryRenderSnap {
			return p.entry(action(), sl, layout.Get(), disabled.Get())
		}, nil)
		var beforeChildren func()
		if sl.hold {
			path := menucore.AppendActionPath(prefix, step)
			spec := ui.NewMemoFunc(func() *holdItemSpec {
				a := action()
				return &holdItemSpec{
					duration:  a.HoldDuration,
					danger:    a.Danger,
					disabled:  disabled.Get(),
					reason:    a.Reason,
					highlight: a.Highlight,
				}
			}, nil)
			beforeChildren = func() {
				bindHoldMenuItem(c, item, panel, holdHub, spec, pressed, tokens, p.reduced, o.anchor.available, func() {
					o.completeHold(path)
				})
			}
		}
		var subOpen *ui.Signal[bool]
		if sub != nil {
			subOpen = ui.NewSignal(false).OwnedWrite()
		}
		menuEntryContent(c, item, render, tokens, o.dir, pressed, subOpen, p.reduced, beforeChildren)
		if sub != nil {
			placement := ui.Placement{Side: ui.SideRight, Align: s.Start, Offset: 4, EdgeMargin: 12}
			mountSubmenu(sub, panel, disabled, subOpen, placement, func(child ui.Element) {
				if o.placement != nil && len(prefix) == 0 {
					o.placement.trackSubmenu(child)
				}
				path := append(prefix[:len(prefix):len(prefix)], step)
				o.panel(sub, child, func() []ActionItem { return action().Children }, path, ui.SideRight)
			})
		} else if !sl.hold {
			o.bindClick(item, panel, menucore.AppendActionPath(prefix, step), disabled, sl)
		}
	})
}

func (p *actionPopup) entry(a ActionItem, sl rowSlot, layout *actionLevelLayout, disabled bool) *entryRenderSnap {
	label := a.Label
	if a.HoldDuration <= 0 && p.session.st.ArmedID() == a.ID {
		label = a.ConfirmLabel
	}
	return &entryRenderSnap{
		entry: Entry{
			ID:           a.ID,
			Label:        label,
			Icon:         a.Icon,
			Prefix:       a.Command,
			Description:  a.Reason,
			Danger:       a.Danger,
			Shortcut:     a.Shortcut,
			TrailingIcon: a.TrailingIcon,
			Highlight:    a.Highlight,
		},
		submenu:      sl.kind == menucore.KindSubmenu,
		leadingSlot:  layout.summary.LeadingSlot,
		prefixWidth:  layout.prefixWidth,
		trailingMode: p.trailing,
		disabled:     disabled,
		customDesc:   sl.hold,
	}
}

func (o *actionOpening) actionState() *ActionMenuState {
	if !o.anchor.available() {
		o.anchor.retire()
		return nil
	}
	return o.popup.session.st
}

func (o *actionOpening) completeHold(path menucore.ActionPath) {
	st := o.actionState()
	if st == nil {
		return
	}
	session := o.popup.session

	live := resolveLiveAction(readers.UntrackValue(session.actions), path)
	if live == nil || !menucore.ActionItemCanHold(actionItemMeta(live), st.core.DispatchedID()) {
		return
	}
	// Hold rows use KeepOpen. The session closes them directly, so there
	// is no native click dismissal for watchNative to suppress.
	op, cop := st.Open.Peek(), st.ContextOpen.Peek()
	st.core.CompleteHold(&op, &cop, live.ID)
	session.publishOpen(op, cop)
	session.closePopups()
	st.bump()
	live.OnInvoke(ui.Untrack(session.objectID))
}

func (o *actionOpening) bindClick(item, panel ui.Element, path menucore.ActionPath, disabled ui.Reader[bool], sl rowSlot) {
	// Only confirmation clicks keep the panel open. Hold and submenu
	// rows install their own handlers.
	var repeat menucore.ConfirmRepeat
	session := o.popup.session
	keepOpen := sl.keepOpen
	if keepOpen {
		id := sl.key.ID
		item.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerPress && ev.Button == 0 && !disabled.Peek() && item.Valid() {
				item.Focus(ui.FocusOptions{PreventScroll: true})
			}
			if ev.Kind == ui.PointerRelease || ev.Kind == ui.PointerCancel {
				if !disabled.Peek() {
					repeat.OnPointerUp(ev.Button == 0, ev.Kind == ui.PointerCancel, session.st.core.ArmedID() == id, ev.Clicks)
				}
			}
		})
		item.OnKey(func(k ui.KeyEvent) bool {
			if !disabled.Peek() {
				repeat.OnPanelKeyDown(k.Mods == 0, k.Key == ui.KeyEnter || k.Key == ui.KeySpace, k.Repeat)
			}
			return false
		})
	}
	item.OnClick(func() {
		st := o.actionState()
		if st == nil {
			return
		}
		// The native item has already closed the popup, even if its live
		// path stopped being actionable between press and release.
		if !keepOpen {
			o.anchor.closedByAction = true
		}

		if keepOpen && repeat.ConsumeRepeat(repeat.BeginBuild()) {
			return
		}
		live := resolveLiveAction(readers.UntrackValue(session.actions), path)
		if live == nil {
			return
		}
		meta := actionItemMeta(live)
		if !menucore.ActionItemCanClick(meta, st.core.DispatchedID()) {
			return
		}
		act := st.core.Activate(live.ID, path, meta.HasConfirm)
		st.bump()
		if act == menucore.ActionInvoke {
			live.OnInvoke(ui.Untrack(session.objectID))
			// A confirmed item disables itself. Keep focus in the open
			// panel so Escape can still restore focus to the trigger.
			if keepOpen && panel.Valid() {
				panel.Focus()
			}
		}
	})
}
