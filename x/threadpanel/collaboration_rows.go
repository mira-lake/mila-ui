package threadpanel

import (
	"fmt"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/navrow"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/holdbutton"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
)

type collabLeadingKind uint8

const (
	collabLeadingNone collabLeadingKind = iota
	collabLeadingSpacer
	collabLeadingDisclosure
)

type collabRowLookupKey struct {
	section collabRowSection
	key     threadcore.CollabKey
}

type collabRowLive struct {
	alerts            threadcore.CollabAlerts
	query             string
	entry             threadcore.CollabEntry
	member            CollabMember
	section           collabRowSection
	mixedLayer3       bool
	ownStatus         threadcore.CollabStatusSummary
	bubbledStatus     threadcore.CollabStatusSummary
	hiddenDescendants int
	selected          bool
	emphasizeTitle    bool
	muted             bool
	now               time.Time
	locale            string
	cols              threadcore.CollabColumnMetrics
}

func sameCollabRowLive(a, b *collabRowLive) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.alerts == b.alerts &&
		a.query == b.query &&
		a.entry == b.entry &&
		a.member == b.member &&
		a.section == b.section &&
		a.mixedLayer3 == b.mixedLayer3 &&
		a.ownStatus == b.ownStatus &&
		a.bubbledStatus == b.bubbledStatus &&
		a.hiddenDescendants == b.hiddenDescendants &&
		a.selected == b.selected &&
		a.emphasizeTitle == b.emphasizeTitle &&
		a.muted == b.muted &&
		a.now.Equal(b.now) &&
		a.locale == b.locale &&
		a.cols == b.cols
}

type collabRowStructKey struct {
	key         threadcore.CollabKey
	id          string
	leadingKind collabLeadingKind
	showOpenTab bool
	showToggle  bool
}

type collabRowMountSpec struct {
	rtl               ui.Reader[bool]
	rows              *sessionRows
	index             int
	section           collabRowSection
	structKey         collabRowStructKey
	open              *bool
	expanded          *ui.Signal[bool]
	disclosureChanged func()
	locale            string
	readLive          func() collabRowLive
	peekLive          func() collabRowLive
	focusReg          *collabFocusRegistry
}

type collabActionKind uint8

const (
	collabActionOpenTab collabActionKind = iota + 1
	collabActionToggleSub
	collabActionStop
)

type collabMountedRowTargets struct {
	row       ui.Element
	actions   ui.Element
	reveal    func() bool
	openBtn   ui.Element
	toggleBtn ui.Element
	stopBtn   ui.Element
}

type collabFocusRegistry struct {
	alive     *bool
	c         *ui.Context
	active    ui.Reader[bool]
	hidden    ui.Reader[bool]
	state     *CollaborationState
	resetGen  uint64
	currentID string
	targets   map[collabRowLookupKey]*collabMountedRowTargets
	pending   uint64
}

func newCollabFocusRegistry(state *CollaborationState) *collabFocusRegistry {
	c := ui.Current()
	return &collabFocusRegistry{
		alive:   mount.Alive(),
		c:       c,
		active:  c.WindowActive(),
		hidden:  c.WindowHidden(),
		state:   state,
		targets: make(map[collabRowLookupKey]*collabMountedRowTargets),
	}
}

func (r *collabFocusRegistry) syncSession(resetGen uint64, currentID string) {
	if r == nil {
		return
	}
	r.resetGen = resetGen
	r.currentID = currentID
}

func (r *collabFocusRegistry) registerRow(lookup collabRowLookupKey, entry *collabMountedRowTargets) {
	if r == nil {
		return
	}
	r.targets[lookup] = entry
	ui.OnCleanup(func() {
		if r.targets[lookup] == entry {
			delete(r.targets, lookup)
		}
	})
}

func (r *collabFocusRegistry) watchAction(lookup collabRowLookupKey, kind collabActionKind, btn ui.Element) {
	if r == nil || !btn.Valid() {
		return
	}
	focused := ui.Untrack(btn.Focused)
	readers.WatchBool(btn.Focused, func(on, _ bool) { focused = on })
	resetGen := r.resetGen
	currentID := r.currentID
	ui.OnCleanup(func() {
		if focused {
			r.schedule(lookup, kind, resetGen, currentID)
		}
	})
}

func (r *collabFocusRegistry) schedule(lookup collabRowLookupKey, kind collabActionKind, resetGen uint64, currentID string) {
	if r == nil || !*r.alive || !r.active.Peek() || r.hidden.Peek() {
		return
	}
	r.pending++
	seq := r.pending
	r.c.Post(func() {
		if !*r.alive || r.pending != seq {
			return
		}
		if r.state.resetGeneration != resetGen || r.resetGen != resetGen || r.currentID != currentID {
			return
		}
		if !r.active.Peek() || r.hidden.Peek() || r.c.FocusInOverlay() || ui.Untrack(r.c.Root().FocusWithin) {
			return
		}
		entry := r.targets[lookup]
		if entry == nil {
			return
		}
		var order []ui.Element
		switch kind {
		case collabActionOpenTab:
			order = []ui.Element{entry.openBtn, entry.toggleBtn, entry.stopBtn}
		case collabActionToggleSub:
			order = []ui.Element{entry.toggleBtn, entry.openBtn, entry.stopBtn}
		case collabActionStop:
			order = []ui.Element{entry.stopBtn, entry.toggleBtn, entry.openBtn}
		}
		for _, target := range order {
			if !target.Valid() {
				continue
			}
			if entry.actions.Valid() {
				entry.actions.IgnoreInput(false)
			}
			target.Focus(ui.FocusOptions{PreventScroll: true})
			if ui.Untrack(target.Focused) {
				return
			}
			if entry.actions.Valid() && entry.reveal != nil {
				entry.actions.IgnoreInput(!ui.Untrack(entry.reveal))
			}
		}
		if entry.row.Valid() {
			entry.row.Focus(ui.FocusOptions{PreventScroll: true})
		}
	})
}

func renderCollabRow(state *CollaborationState, spec collabRowMountSpec, o CollaborationOptions) ui.Element {
	locale := spec.locale
	readLive := spec.readLive
	sk := spec.structKey
	id := sk.id
	hasID := id != ""

	folded := func() bool {
		return readLive().hiddenDescendants > 0 || (spec.open != nil && spec.expanded != nil && !spec.expanded.Get())
	}
	readStatus := func() threadcore.CollabStatusSummary {
		lv := readLive()
		if folded() {
			return lv.bubbledStatus
		}
		return lv.ownStatus
	}
	readStatusTone := func() session.Tone {
		return session.Tone(readStatus().Tone)
	}
	readCompletedCheck := func() bool {
		lv := readLive()
		return lv.member.Completed && session.Tone(readStatus().Tone) != session.Error
	}
	readStatusText := func() string {
		tone := readStatusTone()
		if readCompletedCheck() {
			return panelTextFor(locale, "threadPanelCollabStatusCompleted", nil)
		}
		return ui.Untrack(func() string { return session.StatusText(tone) })
	}
	readTitle := func() string {
		return collabDisplayTitle(readLive().member)
	}
	readRuntimeKind := func() session.RuntimeKind {
		lv := readLive()
		return effectiveCollabRuntime(session.CollabRelation(lv.entry.Relation), lv.member.Runtime)
	}
	readElapsed := func() string {
		lv := readLive()
		return formatCollabElapsed(lv.entry, readStatusTone(), lv.now)
	}
	readMoreText := func() string {
		if n := readLive().hiddenDescendants; n > 0 {
			return fmt.Sprintf("(+%d)", n)
		}
		return ""
	}
	readMoreTip := func() string {
		if n := readLive().hiddenDescendants; n > 0 {
			return panelTextFor(locale, "threadPanelCollabMoreDescendants", map[string]any{"count": n})
		}
		return ""
	}
	readDesc := func() string {
		lv := readLive()
		m := lv.member
		relationText := collabRelationTag(locale, lv.entry, lv.section, lv.mixedLayer3)
		originText := panelchrome.CollabOriginLabel(locale, string(m.Origin))
		subSummary := collabSubscriptionSummary(locale, lv.entry)
		runtimeText := session.RuntimeText(effectiveCollabRuntime(session.CollabRelation(lv.entry.Relation), m.Runtime), "")
		return buildCollabDescription(readStatusText(), relationText, originText, subSummary, runtimeText, m.Worktree, readElapsed(), readMoreText())
	}

	depth := 0
	if spec.section == collabSecChildLayer3 {
		depth = 1
	}
	base := spec.rows.row(spec.index, sk.key.ElementKey(), depth, spec.open, spec.disclosureChanged, spec.expanded)
	startPad := collabRowPadX
	if spec.section == collabSecChildLayer3 {
		startPad = collabLayer3StartPad
	}
	readSelected := func() bool { return readLive().selected }
	row := navrow.StyleNavigationRow(base, 0, readSelected).Style(s.Height(collabRowHeight), s.Padding(0, collabRowPadX), s.PaddingStart(startPad), s.Gap(collabRowGap)).
		Label(readTitle).
		Description(readDesc)
	if hasID && o.OnOpen != nil {
		row.Style(s.Cursor(s.CursorPointer))
	}
	if hasID {
		bindPanelClick(row, func() {
			state.SelectedID = id
			if o.OnOpen != nil {
				o.OnOpen(id)
			}
		})
	}
	row.OnFocus(func(on bool) {
		if on && hasID {
			state.SelectedID = id
		}
	})
	mount.IgnoreInheritedRepeat(row)

	hovered := hoverOf(row)
	row.Children(func() {
		renderCollabRowLeading(state, spec, hovered)
		renderCollabRowTitleAndTags(spec, readTitle, readMoreText, readMoreTip)
		renderCollabRowTrailing(row, state, spec, readTitle, readStatus, readStatusTone, readStatusText, readCompletedCheck, readRuntimeKind, readElapsed, hovered, o)
	})

	hovercard.HoverCard(row, hovercard.Options{
		ID:        sk.key.ElementKey(),
		Scope:     &state.hoverScope,
		Placement: hovercard.StartStart,
		Width:     380,
		MaxHeight: 440,
		OpenDelay: hovercard.SlowOpenDelay,
		WarmDelay: hovercard.SlowWarmDelay,
	}, func() {
		renderCollabMemberHoverCardLive(readLive, folded)
	})
	return row
}

func renderCollabRowLeading(state *CollaborationState, spec collabRowMountSpec, hovered ui.Reader[bool]) {
	renderCollabLeadingSlot(state, spec)
	readIcon := func() *ui.SVG {
		lv := spec.readLive()
		if lv.member.ProviderIcon != nil {
			return lv.member.ProviderIcon
		}
		rel := session.CollabRelation(lv.entry.Relation)
		return collabFallbackIcon(rel, effectiveCollabRuntime(rel, lv.member.Runtime))
	}
	renderCollabProviderIconLive(
		readIcon,
		hovered,
		func() bool { return spec.readLive().selected },
		func() bool { return spec.readLive().muted },
	)
}

func renderCollabRowTitleAndTags(
	spec collabRowMountSpec,
	readTitle, readMoreText, readMoreTip func() string,
) {
	tokens := theme.TokensOf()
	readLive := spec.readLive
	titleColor := theme.Color(func(tok *theme.Tokens) s.Color {
		lv := readLive()
		switch {
		case lv.selected:
			return tok.Selection.Text
		case lv.muted:
			return tok.Text.Secondary
		default:
			return tok.Text.Primary
		}
	})
	isParent := ui.NewMemo(func() bool {
		return session.CollabRelation(readLive().entry.Relation) == session.CollabRelationParent
	})
	hasWorktree := ui.NewMemo(func() bool {
		return readLive().member.Worktree != ""
	})
	hasMore := ui.NewMemo(func() bool {
		return readLive().hiddenDescendants > 0
	})

	ui.Row().Key("title-wrap").Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
		ui.Text(readTitle).Key("title").
			Style(
				paintutil.LabelSize(tokens),
				s.Dynamic(func() s.Attr {
					lv := readLive()
					if lv.selected || lv.emphasizeTitle {
						return s.FontWeight(500)
					}
					return s.FontWeight(400)
				}),
				s.TextColor(titleColor),
				s.SingleLine(true),
				s.Ellipsis("…"),
				s.MinWidth(0),
				s.Shrink(1),
			)
		ui.Show(isParent.Get, func() {
			renderCollabMicroPill("parent-role", panelTextFor(spec.locale, "threadPanelCollabRelationParent", nil), "", false, nil)
		})
		ui.Show(hasWorktree.Get, func() {
			session.WorktreeBadge(func() string { return readLive().member.Worktree }, session.WorktreeOptions{}).Key("worktree")
		})
		ui.Show(hasMore.Get, func() {
			renderCollabMicroPillLive("more", readMoreText, readMoreTip, true, nil)
		})
	})
}

func renderCollabRowTrailing(
	row ui.Element,
	state *CollaborationState,
	spec collabRowMountSpec,
	readTitle func() string,
	readStatus func() threadcore.CollabStatusSummary,
	readStatusTone func() session.Tone,
	readStatusText func() string,
	readCompletedCheck func() bool,
	readRuntimeKind func() session.RuntimeKind,
	readElapsed func() string,
	hovered ui.Reader[bool],
	o CollaborationOptions,
) {
	tokens := theme.TokensOf()
	readLive := spec.readLive
	peekLive := spec.peekLive
	sk := spec.structKey
	id := sk.id
	canStop := ui.NewMemo(func() bool {
		return canStopCollabMember(readLive().entry, o)
	})
	mayHaveStop := id != "" && o.OnStop != nil && threadcore.IsCollabDispatchedRelation(peekLive().entry.Relation)
	mayHaveActions := sk.showOpenTab || sk.showToggle || mayHaveStop
	hasActions := func() bool {
		return sk.showOpenTab || sk.showToggle || canStop.Get()
	}
	reveal := func() bool {
		return hasActions() && (hovered.Get() || row.FocusVisible() || (row.FocusWithin() && !row.Focused()))
	}

	// Keep both sets of controls mounted for keyboard navigation. Only the
	// visible set takes space, so the title can ellipsize before the actions.
	slot := func(visible func() bool) s.Attr {
		return s.Dynamic(func() s.Attr {
			if visible() {
				return s.Of(s.Position(s.Relative), s.Opacity(1))
			}
			return s.Of(s.Position(s.Absolute), s.InsetEnd(collabRowPadX+collabTailSlotWidth+collabRowGap), s.Opacity(0))
		})
	}
	meta := ui.Row().Key("meta").Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceMicro), slot(func() bool { return !reveal() })).IgnoreInput(reveal)
	meta.Children(func() {
		runtimeSlotMode := ui.NewMemo(func() int {
			lv := readLive()
			if !lv.cols.ShowRuntimeTags || !lv.cols.HasRuntime {
				return 0
			}
			if effectiveCollabRuntime(session.CollabRelation(lv.entry.Relation), lv.member.Runtime) != "" {
				return 1
			}
			return 2
		})
		mount.KeyedInt(runtimeSlotMode.Get, func(mode int) {
			switch mode {
			case 1:
				session.RuntimeTag(readRuntimeKind, session.RuntimeOptions{}).Key("runtime").Style(s.MinWidth(collabRuntimeColWidth))
			case 2:
				ui.Box().Key("runtime-spacer").Style(s.Width(collabRuntimeColWidth), s.NoShrink(true)).AccessHidden(true)
			}
		})

		hasElapsedCol := ui.NewMemo(func() bool {
			return readLive().cols.ElapsedWidth > 0
		})
		ui.Show(hasElapsedCol.Get, func() {
			hasElapsed := ui.NewMemo(func() bool { return readElapsed() != "" })
			ui.Row().Key("elapsed-slot").Style(
				s.Width(func() float32 { return readLive().cols.ElapsedWidth }),
				s.NoShrink(true),
				s.Align(s.Center),
				s.Justify(s.End),
			).Children(func() {
				ui.Show(hasElapsed.Get, func() {
					ui.Text(readElapsed).Key("elapsed").
						Style(paintutil.MutedCaption(tokens), s.FontFeatures("tnum"), s.SingleLine(true), s.NoShrink(true))
				})
			})
		})
	})
	lookup := collabRowLookupKey{section: spec.section, key: sk.key}
	reg := spec.focusReg
	rowTargets := &collabMountedRowTargets{row: row}
	reg.registerRow(lookup, rowTargets)
	if mayHaveActions {
		actions := ui.Row().Key("actions").Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceHairline), slot(reveal)).IgnoreInput(func() bool { return !reveal() })
		rowTargets.actions = actions
		rowTargets.reveal = reveal
		activeBtns := func() []ui.Element {
			var btns []ui.Element
			if rowTargets.openBtn.Valid() {
				btns = append(btns, rowTargets.openBtn)
			}
			if rowTargets.toggleBtn.Valid() {
				btns = append(btns, rowTargets.toggleBtn)
			}
			if rowTargets.stopBtn.Valid() {
				btns = append(btns, rowTargets.stopBtn)
			}
			return btns
		}
		wireActionKey := wireCollabRowActionFocus(row, actions, activeBtns, reveal)
		actions.Children(func() {
			if sk.showOpenTab {
				openLabel := panelTextFor(spec.locale, "threadPanelCollabOpenInTab", nil)
				rowTargets.openBtn = bindPanelClick(button.IconButton(func() string {
					return openLabel + ": " + readTitle()
				}, icons.SquareArrowOutUpLeft(), button.Style{
					Variant: button.Quiet,
					Size:    button.Compact,
				}).Key("open-tab").Tooltip(openLabel), func() {
					state.hoverScope.Dismiss()
					o.OnOpenInTab(id)
				})
				wireActionKey(rowTargets.openBtn, false)
				mount.IgnoreInheritedRepeat(rowTargets.openBtn)
				reg.watchAction(lookup, collabActionOpenTab, rowTargets.openBtn)
			}
			if sk.showToggle {
				subShortLabel := func() string {
					if session.CollabSubscription(readLive().entry.Subscription) == session.CollabSubscriptionSubscribed {
						return panelTextFor(spec.locale, "threadPanelCollabUnsubscribe", nil)
					}
					return panelTextFor(spec.locale, "threadPanelCollabSubscribe", nil)
				}
				subIcon := func() *ui.SVG {
					if session.CollabSubscription(readLive().entry.Subscription) == session.CollabSubscriptionSubscribed {
						return icons.BellOff()
					}
					return icons.Bell()
				}
				rowTargets.toggleBtn = bindGuardedPanelAction(button.Button(func() string {
					return subShortLabel() + ": " + readTitle()
				}, button.Options{
					Icon: subIcon,
					Style: button.Style{
						Variant:  button.Quiet,
						Size:     button.Compact,
						IconOnly: true,
					},
				}).Key("toggle-sub").Tooltip(subShortLabel), nil, func() string { return string(readLive().entry.Subscription) }, func() {
					state.hoverScope.Dismiss()
					nextSub := session.CollabSubscription(peekLive().entry.Subscription) != session.CollabSubscriptionSubscribed
					o.OnToggleSubscription(id, nextSub)
				})
				wireActionKey(rowTargets.toggleBtn, true)
				reg.watchAction(lookup, collabActionToggleSub, rowTargets.toggleBtn)
			}
			if mayHaveStop {
				if peekLive().entry.Meta.CanStop {
					state.markStopSeen(sk.key)
				}
				ui.Show(canStop.Get, func() {
					state.markStopSeen(sk.key)
					stopLabel := panelTextFor(spec.locale, "threadPanelCollabStop", nil)
					flag := state.stopHoldFlag(sk.key)
					confirmed := fieldBool(flag)
					target := func() string { return stopLabel + ": " + readTitle() }
					btn := holdbutton.Button(confirmed, target, holdbutton.Options{
						Icon: icons.Square,
						Style: button.Style{
							Variant:  button.Danger,
							Size:     button.Compact,
							IconOnly: true,
						},
						OnConfirm: func() {
							confirmed.Set(false)
							*flag = false
							state.hoverScope.Dismiss()
							if state.stopHolds[sk.key] == flag && o.OnStop != nil {
								o.OnStop(id)
							}
						},
					}).Key("stop").Tooltip(target)
					rowTargets.stopBtn = btn
					wireActionKey(btn, false)
					reg.watchAction(lookup, collabActionStop, btn)
					ui.OnCleanup(func() {
						if rowTargets.stopBtn == btn {
							rowTargets.stopBtn = ui.Element{}
						}
					})
				}, func() {
					if sk.showToggle {
						// Unsubscribing or revoking stop hides Stop. Keep the subscription action in place.
						ui.Box().Key("stop-spacer").Style(s.Width(button.Compact.Height()), s.NoShrink(true)).Hidden(func() bool {
							if readLive().entry.Meta.CanStop {
								state.markStopSeen(sk.key)
								return false
							}
							return !state.sawStop(sk.key)
						}).AccessHidden(true)
					}
				})
			}
		})
	}
	completedMemo := ui.NewMemo(readCompletedCheck)
	ui.Box().Key("status-slot").Style(s.Width(collabTailSlotWidth), s.Height(collabRowHeight), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Show(completedMemo.Get, func() {
			ui.Box().Key("status-completed").Style(s.Width(collabTailSlotWidth), s.Height(14), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).
				Role(ui.RoleStatus).Label(readStatusText).Children(func() {
				ui.Icon(icons.CircleCheck()).Style(s.Width(13), s.Height(13), paintutil.MutedText(tokens)).AccessHidden(true)
			})
		}, func() {
			session.StatusDot(readStatusTone, session.StatusOptions{
				QueuePaused:      func() bool { return readStatus().QueuePaused },
				ReservePauseSlot: true,
			}).Key("status")
		})
	})
}

func wireCollabRowActionFocus(row, actions ui.Element, activeBtns func() []ui.Element, reveal func() bool) func(ui.Element, bool) {
	focus := func(target ui.Element) bool {
		if !target.Valid() {
			return false
		}
		target.Focus(ui.FocusOptions{FocusVisible: true})
		return ui.Untrack(target.Focused)
	}
	row.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || k.Key != ui.KeyTab || !row.Focused() {
			return false
		}
		btns := activeBtns()
		if len(btns) == 0 {
			return false
		}
		// A pointer-focused row can still have a hidden action group. Open its
		// input gate synchronously. FocusWithin takes over on successful transfer.
		actions.IgnoreInput(false)
		if focus(btns[0]) {
			return true
		}
		actions.IgnoreInput(!ui.Untrack(reveal))
		return false
	})
	return func(btn ui.Element, blockRepeat bool) {
		btn.OnKey(func(k ui.KeyEvent) bool {
			if blockRepeat && mount.RepeatActivation(k) {
				return true
			}
			if k.Key != ui.KeyTab {
				return false
			}
			btns := activeBtns()
			idx := slices.Index(btns, btn)
			if idx < 0 {
				return false
			}
			if k.Mods == ui.Shift {
				if idx == 0 {
					return focus(row)
				}
				return focus(btns[idx-1])
			}
			return k.Mods == 0 && idx+1 < len(btns) && focus(btns[idx+1])
		})
	}
}

func renderCollabLeadingSlot(state *CollaborationState, spec collabRowMountSpec) {
	tokens := theme.TokensOf()
	switch spec.structKey.leadingKind {
	case collabLeadingNone:
		return
	case collabLeadingSpacer:
		ui.Box().Key("leading-spacer").Style(s.Width(collabLeadingSlotWidth), s.Height(collabRowHeight), s.NoShrink(true)).AccessHidden(true)
	case collabLeadingDisclosure:
		arrow := ui.Box().Key("disclosure").Style(s.Width(collabLeadingSlotWidth), s.Height(collabRowHeight), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).AccessHidden(true)
		if open := spec.open; open != nil {
			isOpen := func() bool {
				if expanded := spec.expanded; expanded != nil {
					return expanded.Get()
				}
				return *open
			}
			bindPanelClick(arrow.Style(s.Cursor(s.CursorPointer)).Tooltip(func() string {
				if isOpen() {
					return panelTextFor(spec.locale, "threadPanelCollabCollapse", nil)
				}
				return panelTextFor(spec.locale, "threadPanelCollabExpand", nil)
			}), func() {
				state.hoverScope.Dismiss()
				*open = !*open
				spec.disclosureChanged()
			}).Children(func() {
				ui.Icon(func() *ui.SVG {
					if isOpen() {
						return icons.ChevronDown()
					}
					if spec.rtl.Get() {
						return icons.ChevronLeft()
					}
					return icons.ChevronRight()
				}).Style(s.Width(theme.IconMicro), s.Height(theme.IconMicro), paintutil.MutedText(tokens))
			})
		}
	}
}

func renderCollabProviderIconLive(readIcon func() *ui.SVG, hovered ui.Reader[bool], readSelected, readMuted func() bool) {
	ink := theme.Color(func(t *theme.Tokens) s.Color {
		switch {
		case readSelected() || hovered.Get():
			return t.Text.Primary
		case readMuted():
			return t.Text.Muted
		default:
			return t.Text.Secondary
		}
	})
	ui.Icon(readIcon).Key("provider-icon").
		Style(s.Width(collabProviderIconSize), s.Height(collabProviderIconSize), s.NoShrink(true), s.TextColor(ink)).AccessHidden(true)
}

func collabFallbackIcon(rel session.CollabRelation, runtime session.RuntimeKind) *ui.SVG {
	if rel == session.CollabRelationSubagent {
		return icons.Bot()
	}
	switch runtime {
	case session.RuntimeCLI:
		return icons.Terminal()
	case session.RuntimeExec:
		return icons.Cpu()
	default:
		return icons.Sparkles()
	}
}

func renderCollabMicroPillLive(key string, text, tooltip prop.Text, tabular bool, toneFn func(*theme.Tokens) theme.Tone) {
	tokens := theme.TokensOf()
	opts := tag.Options{
		Tone: func() tag.Tone { return tag.Neutral },
		Size: tag.Micro,
	}
	if toneFn != nil {
		opts.Color = func() s.Color {
			tok := tokens.Get()
			tone := toneFn(tok)
			if tone != tok.Status.Neutral && tone.Mark.A != 0 {
				return tone.Mark
			}
			return s.Color{}
		}
	}
	pill := tag.Tag(text, opts).Key(key).Style(s.MinHeight(collabMicroPillHeight), s.Padding(0, theme.SpaceMicro), paintutil.ControlRadius(tokens))
	if tabular {
		pill.Style(s.FontFeatures("tnum"))
	}
	if tooltip != nil {
		pill.Tooltip(tooltip)
	}
}

func renderCollabMicroPill(key, text, tooltip string, tabular bool, toneFn func(*theme.Tokens) theme.Tone) {
	var tip prop.Text
	if tooltip != "" {
		tip = prop.Str(tooltip)
	}
	renderCollabMicroPillLive(key, prop.Str(text), tip, tabular, toneFn)
}

// collabRelationTag returns a localized relation label for row accessibility
// descriptions where the section heading does not already imply the row's kind.
func collabRelationTag(locale string, entry threadcore.CollabEntry, section collabRowSection, mixedLayer3 bool) string {
	switch section {
	case collabSecContext:
		return panelchrome.CollabRelationLabel(locale, entry.Relation)
	case collabSecChildLayer3:
		if !mixedLayer3 {
			return ""
		}
		return panelchrome.CollabRelationLabel(locale, entry.Relation)
	case collabSecCompleted:
		return panelchrome.CollabRelationLabel(locale, entry.Relation)
	}
	return ""
}

func collabSubscriptionSummary(locale string, entry threadcore.CollabEntry) string {
	return panelchrome.FormatCollabSubscriptionSummary(locale, entry.Relation, entry.Subscription, entry.Meta.DeliveryMode, false)
}

func buildCollabDescription(statusText, relation, origin, sub, runtimeText, worktree, elapsed, moreText string) string {
	return threadcore.JoinMiddleDot(statusText, relation, origin, sub, runtimeText, worktree, elapsed, moreText)
}
