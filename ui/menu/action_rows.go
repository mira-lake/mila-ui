package menu

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type actionKind uint8

const (
	actionKindClick actionKind = iota
	actionKindHold
	actionKindSubmenu
)

type actionRowSlot struct {
	widgetKey string
	kind      actionKind
	keepOpen  bool
}

// String returns the compact key shown in the automation tree.
func (sl actionRowSlot) String() string {
	return keyutil.HashKey("menu-action-", sl.widgetKey, strconv.Itoa(int(sl.kind)), strconv.FormatBool(sl.keepOpen))
}

type actionRowData struct {
	item        ActionItem
	step        menucore.ActionStep
	path        menucore.ActionPath
	leadingSlot bool
	prefixWidth float32
}

type actionSectionSlot struct {
	section int
}

type actionSectionData struct {
	separator bool
	slots     []actionRowSlot
	bySlot    map[actionRowSlot]actionRowData
}

type actionLevelSnap struct {
	sections  []actionSectionSlot
	bySection map[int]actionSectionData
}

// Occurrences are local to a section. Keep the complete path for dispatch
// even when a keyed row survives a reorder or an update to its callback.
func buildActionLevel(list []ActionItem, objectID string, prefix []menucore.ActionStep, sum menucore.ActionSummary, prefixWidth float32) actionLevelSnap {
	var tracker menucore.OccurrenceTracker
	out := actionLevelSnap{bySection: map[int]actionSectionData{}}
	for section := range menucore.ActionSectionCount {
		if sum.SectionMask&(1<<section) == 0 {
			continue
		}
		sd := actionSectionData{
			separator: len(out.sections) > 0,
			bySlot:    map[actionRowSlot]actionRowData{},
		}
		tracker.Reset()
		for i := range list {
			a := &list[i]
			if a.Section != section {
				continue
			}
			key := tracker.Next(a.ID)
			step := menucore.ActionStep{Section: section, Key: key}
			meta := actionItemMeta(a)
			kind := actionKindClick
			if meta.HasChildren {
				kind = actionKindSubmenu
			} else if meta.HasHold {
				kind = actionKindHold
			}
			slot := actionRowSlot{
				widgetKey: menucore.ActionItemKey(objectID, key),
				kind:      kind,
				keepOpen:  menucore.ActionItemKeepOpen(meta),
			}
			sd.slots = append(sd.slots, slot)
			sd.bySlot[slot] = actionRowData{
				item:        *a,
				step:        step,
				path:        menucore.AppendActionPath(prefix, step),
				leadingSlot: sum.LeadingSlot,
				prefixWidth: prefixWidth,
			}
		}
		out.sections = append(out.sections, actionSectionSlot{section: section})
		out.bySection[section] = sd
	}
	return out
}

func (o *actionOpening) rows(m *ui.MenuParts, panel ui.Element, tokens ui.Reader[*theme.Tokens], level ui.Reader[actionLevelSnap], prefix []menucore.ActionStep) {
	c := ui.Current()
	p := o.popup
	sections := ui.NewMemoFunc(func() []actionSectionSlot { return level.Get().sections }, nil)
	ui.For(sections, func(sc actionSectionSlot) int { return sc.section }, func(sc actionSectionSlot) {
		section := ui.NewMemoFunc(func() actionSectionData {
			return level.Get().bySection[sc.section]
		}, nil)
		ui.Show(func() bool { return section.Get().separator }, func() {
			menuSeparator()
		})
		slots := ui.NewMemoFunc(func() []actionRowSlot { return section.Get().slots }, nil)
		ui.For(slots, func(sl actionRowSlot) actionRowSlot { return sl }, func(sl actionRowSlot) {
			row := ui.NewMemoFunc(func() actionRowData {
				return section.Get().bySlot[sl]
			}, nil)
			disabled := ui.NewMemo(func() bool {
				d := row.Get()
				st := p.session.state()
				return st == nil || menucore.ActionItemDisabled(actionItemMeta(&d.item), st.DispatchedID())
			})

			var item ui.Element
			var sub *ui.MenuParts
			if sl.kind == actionKindSubmenu {
				sub = m.Submenu()
				item = sub.Trigger
			} else {
				item = m.Item()
			}
			if sl.keepOpen {
				item.KeepOpen()
			}
			item.Disabled(disabled)
			if o.placement != nil && len(prefix) == 0 {
				o.placement.track(item, actionFocus{section: sc.section, slot: sl})
			}

			pressed := trackItemPressed(item)
			render := ui.NewMemoFunc(func() entryRenderSnap {
				return p.entry(row.Get(), sl.kind, disabled)
			}, nil)
			var beforeChildren func()
			if sl.kind == actionKindHold {
				spec := ui.NewMemoFunc(func() holdItemSpec {
					a := row.Get().item
					return holdItemSpec{
						duration:  a.HoldDuration,
						danger:    a.Danger,
						disabled:  disabled.Get(),
						reason:    a.Reason,
						highlight: a.Highlight,
					}
				}, nil)
				beforeChildren = func() {
					bindHoldMenuItem(c, item, panel, spec, pressed, tokens, p.reduced, o.anchor.available, func() {
						o.completeHold(row)
					})
				}
			}
			menuEntryContent(c, item, render, tokens, o.dir, pressed, p.reduced, beforeChildren)
			switch sl.kind {
			case actionKindSubmenu:
				o.submenu(sub, panel, row, disabled, prefix)
			case actionKindClick:
				o.bindClick(item, panel, row, disabled, sl.keepOpen)
			}
		})
	})
}

func (p *actionPopup) entry(d actionRowData, kind actionKind, disabled ui.Reader[bool]) entryRenderSnap {
	a := d.item
	label := a.Label
	if st := p.session.state(); st != nil && a.HoldDuration <= 0 && st.ArmedID() == a.ID {
		label = a.ConfirmLabel
	}
	return entryRenderSnap{
		entry: Entry{
			ID:           a.ID,
			Label:        label,
			Icon:         a.LeadingIcon,
			Prefix:       a.Command,
			Description:  a.Reason,
			Danger:       a.Danger,
			Shortcut:     a.Shortcut,
			TrailingIcon: a.TrailingIcon,
			Highlight:    a.Highlight,
		},
		legacyIcon:   a.Icon,
		submenu:      kind == actionKindSubmenu,
		leadingSlot:  d.leadingSlot,
		prefixWidth:  d.prefixWidth,
		trailingMode: p.trailing(),
		disabled:     disabled.Get(),
		customDesc:   kind == actionKindHold,
	}
}

func (o *actionOpening) submenu(sub *ui.MenuParts, parent ui.Element, row ui.Reader[actionRowData], disabled ui.Reader[bool], prefix []menucore.ActionStep) {
	open := ui.NewSignal(false).OwnedWrite()
	ui.Watch(disabled.Get, func(dis, _ bool) {
		if dis && open.Peek() {
			sub.Close()
			if parent.Valid() {
				parent.Focus()
			}
		}
	})
	sub.Popup(func(panel ui.Element) {
		panel.FocusRing(false)
		open.Set(true)
		if o.placement != nil && len(prefix) == 0 {
			o.placement.trackSubmenu(panel)
		}
		ui.OnCleanup(func() { open.Set(false) })
		children := func() []ActionItem { return row.Get().item.Children }
		path := append(prefix[:len(prefix):len(prefix)], row.Peek().step)
		o.panel(sub, panel, children, path, ui.SideRight)
	}, ui.Placement{Side: ui.SideRight, Align: s.Start, Offset: 4, EdgeMargin: 12})
}

func (o *actionOpening) actionState() *ActionMenuState {
	if !o.anchor.available() {
		o.anchor.retire()
		return nil
	}
	return o.popup.session.peekState()
}

func (o *actionOpening) completeHold(row ui.Reader[actionRowData]) {
	st := o.actionState()
	if st == nil {
		return
	}
	session := o.popup.session
	path := row.Peek().path
	live := resolveLiveAction(ui.Untrack(session.actions), path)
	if live == nil || !menucore.ActionItemCanHold(actionItemMeta(live), st.core.DispatchedID()) {
		return
	}
	// Hold rows use KeepOpen. The session closes them directly, so there
	// is no native click dismissal for watchNative to suppress.
	op, cop := st.Open.Peek(), st.ContextOpen.Peek()
	st.core.CompleteHold(&op, &cop, live.ID)
	session.publishOpen(st, op, cop)
	session.closePopups()
	st.bump()
	live.OnInvoke(ui.Untrack(session.objectID))
}

func (o *actionOpening) bindClick(item, panel ui.Element, row ui.Reader[actionRowData], disabled ui.Reader[bool], keepOpen bool) {
	var repeat menucore.ConfirmRepeat
	session := o.popup.session
	item.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerRelease || ev.Kind == ui.PointerCancel {
			st := session.peekState()
			d := row.Peek()
			if st != nil && d.item.ConfirmLabel != "" && !disabled.Peek() {
				repeat.OnPointerUp(ev.Button == 0, ev.Kind == ui.PointerCancel, st.core.ArmedID() == d.item.ID, ev.Clicks)
			}
		}
	})
	item.OnKey(func(k ui.KeyEvent) bool {
		if row.Peek().item.ConfirmLabel != "" && !disabled.Peek() {
			repeat.OnPanelKeyDown(k.Mods == 0, k.Key == ui.KeyEnter || k.Key == ui.KeySpace, k.Repeat)
		}
		return false
	})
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
		d := row.Peek()
		if d.item.ConfirmLabel != "" && repeat.ConsumeRepeat(repeat.BeginBuild()) {
			return
		}
		live := resolveLiveAction(ui.Untrack(session.actions), d.path)
		if live == nil {
			return
		}
		meta := actionItemMeta(live)
		if !menucore.ActionItemCanClick(meta, st.core.DispatchedID()) {
			return
		}
		act := st.core.Activate(live.ID, d.path, meta.HasConfirm)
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
