package menu

import (
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ActionItem is a caller-provided capability. Section order is organizing,
// context/tools, lifecycle, details (0..3); order within a section is preserved.
// Items outside sections 0 through 3 are omitted.
// Supply recovery/resource actions before archive/delete. Command and Icon must
// describe the real native capability; empty means a workbench-only action.
// ConfirmLabel requires two distinct activations at the same item, never an OS
// double-click. OnInvoke receives the original ObjectID, not the selected object.
type ActionItem struct {
	ID, Label, Command, Reason, ConfirmLabel string
	// HoldDuration opts a leaf action into a continuous hold instead of clicks.
	// A positive value takes precedence over ConfirmLabel; zero keeps existing behavior.
	HoldDuration     time.Duration
	Section          int
	Danger, Disabled bool
	// LeadingIcon receives the shared SVG highlight treatment and takes
	// precedence over the legacy Icon content callback when both are supplied.
	LeadingIcon  *ui.SVG
	Icon         func()
	Shortcut     *MenuShortcut
	TrailingIcon *ui.SVG
	Highlight    *MenuHighlight
	Children     []ActionItem
	OnInvoke     func(string)
}

func actionItemMeta(a *ActionItem) menucore.ActionItemMeta {
	return menucore.ActionItemMeta{
		ID:          a.ID,
		Section:     a.Section,
		Disabled:    a.Disabled,
		HasChildren: len(a.Children) > 0,
		HasConfirm:  a.ConfirmLabel != "",
		HasHold:     a.HoldDuration > 0,
		HasOnInvoke: a.OnInvoke != nil,
	}
}

// ActionMenuState is keyed by object ID and window, and stores no UI elements.
// Dispatch suppresses repeated confirmation in one opening; close/reopen starts
// a fresh user intent. Caller outcomes (including unknown) never retry themselves.
// The zero value is ready to use; NewActionMenuState eagerly initializes Open
// and ContextOpen signals for callers that read them before mount.
type ActionMenuState struct {
	Open        *ui.Signal[bool]
	ContextOpen *ui.Signal[bool]

	core menucore.ActionState
	rev  *ui.Signal[uint64]
}

// NewActionMenuState constructs an ActionMenuState with initialized Open and
// ContextOpen signals.
func NewActionMenuState() *ActionMenuState {
	return &ActionMenuState{
		Open:        ui.NewSignal(false),
		ContextOpen: ui.NewSignal(false),
		rev:         ui.NewSignal[uint64](0).OwnedWrite(),
	}
}

func (st *ActionMenuState) ensureSignals() {
	if st.Open == nil {
		st.Open = ui.NewSignal(false)
	}
	if st.ContextOpen == nil {
		st.ContextOpen = ui.NewSignal(false)
	}
	if st.rev == nil {
		st.rev = ui.NewSignal[uint64](0).OwnedWrite()
	}
}

func (st *ActionMenuState) bump() {
	if st == nil {
		return
	}
	if st.rev != nil {
		st.rev.Set(st.rev.Peek() + 1)
	}
}

// IsOpen reports whether the trigger button popup is currently open.
func (st *ActionMenuState) IsOpen() bool {
	if st == nil || st.Open == nil {
		return false
	}
	return st.Open.Get()
}

// IsContextOpen reports whether the context-menu popup is currently open.
func (st *ActionMenuState) IsContextOpen() bool {
	if st == nil || st.ContextOpen == nil {
		return false
	}
	return st.ContextOpen.Get()
}

// ArmedID returns the action awaiting confirmation, or an empty string.
// Inside a reactive scope, it subscribes to confirmation state changes.
func (st *ActionMenuState) ArmedID() string {
	if st == nil {
		return ""
	}
	if st.rev != nil {
		_ = st.rev.Get()
	}
	return st.core.ArmedID()
}

// DispatchedID returns the action currently guarded against repeated dispatch,
// or an empty string. Inside a reactive scope, it subscribes to state changes.
func (st *ActionMenuState) DispatchedID() string {
	if st == nil {
		return ""
	}
	if st.rev != nil {
		_ = st.rev.Get()
	}
	return st.core.DispatchedID()
}

// Close closes both button and context openings and clears confirmation and
// dispatch guards so the next opening starts a fresh user intent.
func (st *ActionMenuState) Close() {
	if st == nil {
		return
	}
	op, cop := false, false
	if st.Open != nil {
		op = st.Open.Peek()
	}
	if st.ContextOpen != nil {
		cop = st.ContextOpen.Peek()
	}
	prevArmed := st.core.ArmedID()
	prevDisp := st.core.DispatchedID()
	st.core.Close(&op, &cop)
	if st.Open != nil && st.Open.Peek() != op {
		st.Open.Set(op)
	}
	if st.ContextOpen != nil && st.ContextOpen.Peek() != cop {
		st.ContextOpen.Set(cop)
	}
	if prevArmed != st.core.ArmedID() || prevDisp != st.core.DispatchedID() {
		st.bump()
	}
}

// ActionMenuOptions contains caller copy and authoritative actions/outcome.
// CancelLabel labels the keep-open action that clears an armed confirmation.
// A nonempty Outcome appears as status text. It may report failure/unknown but
// the library never interprets it as execution or removes the original row.
// HeaderIcon decorates Title; positive MaxHeight caps the native scrolling panel.
// Zero retains the existing viewport-constrained height.
// Optional *Func fields override their static counterparts reactively when non-nil.
type ActionMenuOptions struct {
	ObjectID         string
	ObjectIDFunc     func() string
	Title            string
	TitleFunc        func() string
	Detail           string
	DetailFunc       func() string
	TriggerLabel     string
	TriggerLabelFunc func() string
	CancelLabel      string
	CancelLabelFunc  func() string
	Outcome          string
	OutcomeFunc      func() string
	Actions          []ActionItem
	ActionsFunc      func() []ActionItem
	HeaderIcon       *ui.SVG
	HeaderIconFunc   func() *ui.SVG
	MaxHeight        float32
	MaxHeightFunc    func() float32
	// TrailingIconMode configures how ActionItem.TrailingIcon renders at rest and on highlight.
	TrailingIconMode     TrailingIconMode
	TrailingIconModeFunc func() TrailingIconMode
	// ContextOnly omits the inline ⋯ trigger button when contextTarget is valid,
	// keeping right-click / context activation on the row without trailing chrome.
	ContextOnly      bool
	ContextOnlyFunc  func() bool
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	// ContextTargetFunc optionally swaps the context target element reactively while mounted.
	ContextTargetFunc func() ui.Element
	// StateFunc optionally swaps the bound *ActionMenuState reactively while mounted.
	StateFunc func() *ActionMenuState
	// OnDismiss runs when user interaction dismisses an open popup (Escape or
	// outside press). Programmatic Close, unavailability retirement, and action
	// dispatch do not invoke OnDismiss.
	OnDismiss func()
}

func resolveLiveAction(actions []ActionItem, path menucore.ActionPath) *ActionItem {
	return menucore.ResolveActionPath(actions, path, func(a *ActionItem) (int, string, bool, []ActionItem) {
		return a.Section, a.ID, a.Disabled, a.Children
	})
}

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

// ActionMenu builds the same row-owned native menu for button and context input.
// Call inside the row's Children to place the trigger. Menu opening does not
// select the row. contextTarget is the row element or a zero Element.
// With static ContextOnly and a valid context target, ActionMenu returns a zero
// Element. Otherwise it returns the mounted trigger element, which stays stable
// across StateFunc swaps and nil gaps (hiding its layout slot while unbound).
// Passing a nil state (with StateFunc unset) returns an empty element.
func ActionMenu(st *ActionMenuState, o ActionMenuOptions, contextTarget ui.Element) ui.Element {
	if st == nil && o.StateFunc == nil {
		return ui.Element{}
	}
	readState, stateDyn := optActionState(st, o.StateFunc)
	return mountActionMenuInstance(readState, stateDyn, o, contextTarget)
}

type actionCtxGen struct {
	target      ui.Element
	popupOpen   *ui.Signal[bool]
	desiredOpen bool
	closedByAct bool
	ancDis      *ui.Signal[bool]
	unavail     ui.Reader[bool]
	probe       *hostProbe
	dirReader   ui.Reader[ui.Direction]
	alive       bool
	setPopup    func(bool)
	avail       func() bool
}

func mountActionMenuInstance(readState func() *ActionMenuState, stateDyn bool, o ActionMenuOptions, contextTarget ui.Element) ui.Element {
	c := ui.Current()
	readObjectID, _ := optString(o.ObjectID, o.ObjectIDFunc)
	readTitle, _ := optString(o.Title, o.TitleFunc)
	readDetail, _ := optString(o.Detail, o.DetailFunc)
	readTriggerLabel, trigLabelDyn := optString(o.TriggerLabel, o.TriggerLabelFunc)
	readCancelLabel, _ := optString(o.CancelLabel, o.CancelLabelFunc)
	readOutcome, _ := optString(o.Outcome, o.OutcomeFunc)
	readActions, _ := optActions(o.Actions, o.ActionsFunc)
	readHeaderIcon, _ := optSVG(o.HeaderIcon, o.HeaderIconFunc)
	readMaxHeight, _ := optFloat32(o.MaxHeight, o.MaxHeightFunc)
	readTrailing, _ := optTrailingMode(o.TrailingIconMode, o.TrailingIconModeFunc)
	readContextOnly, contextOnlyDyn := optBool(o.ContextOnly, o.ContextOnlyFunc)
	readDisabled, _ := optBool(o.Disabled, o.DisabledFunc)
	reduced := combineReduce(o.ReduceMotion, o.ReduceMotionFunc)
	readTarget, targetDyn := optElement(contextTarget, o.ContextTargetFunc)

	liveState := func() *ActionMenuState {
		st := readState()
		if st != nil {
			st.ensureSignals()
		}
		return st
	}
	peekState := func() *ActionMenuState {
		st := ui.Untrack(readState)
		if st != nil {
			st.ensureSignals()
		}
		return st
	}
	_ = peekState()

	winHidden := c.WindowHidden()
	alive := true
	btnClosedByAction := false

	btnPopupOpen := ui.NewSignal(false).OwnedWrite()
	desiredBtnPopup := false

	setBtnPopup := func(v bool) {
		desiredBtnPopup = v
		if btnPopupOpen.Peek() != v {
			btnPopupOpen.Set(v)
		}
	}

	var activeCtx *actionCtxGen
	var prevState *ActionMenuState

	ui.OnCleanup(func() {
		alive = false
		if prevState != nil {
			prevState.Close()
		}
		if cur := peekState(); cur != nil && cur != prevState {
			cur.Close()
		}
		if btnPopupOpen.Peek() {
			btnPopupOpen.Set(false)
		}
		if activeCtx != nil && activeCtx.popupOpen.Peek() {
			activeCtx.popupOpen.Set(false)
		}
	})

	// Track whether the trigger is shown.
	staticContextOnly := !contextOnlyDyn && !targetDyn && o.ContextOnly && contextTarget.Valid()
	showTriggerMemo := ui.NewMemo(func() bool {
		return !readContextOnly() || !readTarget().Valid()
	})

	var trigger ui.Element
	var trigProbe *hostProbe
	var btnDirReader ui.Reader[ui.Direction]

	trigAncDis := ui.NewSignal(false).OwnedWrite()
	btnUnavail := ui.NewMemo(func() bool {
		return readState() == nil || winHidden.Get() || readDisabled() || trigAncDis.Get()
	})

	// Helper to reconcile ActionState whenever open/contextOpen/objectID/actions/target/disabled changes.
	var prevObjID string
	var hasPrevObj bool
	var prevTargetID uint64
	var prevBtnOpen, prevCtxOpen bool
	var reconcile func()

	syncCoreIntent := func() {
		st := peekState()
		if st == nil {
			setBtnPopup(false)
			if activeCtx != nil && activeCtx.alive {
				activeCtx.setPopup(false)
			}
			return
		}
		op, cop := st.Open.Peek(), st.ContextOpen.Peek()
		actions := ui.Untrack(readActions)
		hasArmed := false
		if armedID := st.core.ArmedID(); armedID != "" {
			if live := resolveLiveAction(actions, st.core.ArmedPath()); live != nil && live.ID == armedID && menucore.ActionItemIsConfirmable(actionItemMeta(live)) {
				hasArmed = true
			} else {
				hasArmed = menucore.HasConfirmableAction(actions, armedID, func(a *ActionItem) (menucore.ActionItemMeta, []ActionItem) {
					return actionItemMeta(a), a.Children
				})
			}
		}
		ctxEnabled := activeCtx != nil && activeCtx.alive && !ui.Untrack(activeCtx.unavail.Get)
		plan := menucore.ActionFramePlan{
			ShowTrigger:    !staticContextOnly && ui.Untrack(showTriggerMemo.Get),
			ContextEnabled: ctxEnabled,
			ButtonWasOpen:  prevBtnOpen,
			ContextWasOpen: prevCtxOpen,
		}
		prevArmed, prevDisp := st.core.ArmedID(), st.core.DispatchedID()
		focusTrig := st.core.ReconcileOpen(&op, &cop, plan, hasArmed)
		prevBtnOpen, prevCtxOpen = op, cop
		if st.Open.Peek() != op {
			st.Open.Set(op)
		}
		if st.ContextOpen.Peek() != cop {
			st.ContextOpen.Set(cop)
		}
		if prevArmed != st.core.ArmedID() || prevDisp != st.core.DispatchedID() {
			st.bump()
		}
		if focusTrig && trigger.Valid() {
			trigger.Focus()
		}
		setBtnPopup(op && plan.ShowTrigger && !ui.Untrack(btnUnavail.Get))
		if activeCtx != nil && activeCtx.alive {
			activeCtx.setPopup(cop && plan.ContextEnabled)
		}
	}

	reconcile = func() {
		if !alive {
			return
		}
		st := peekState()
		if prevState != nil && prevState != st {
			prevState.Close()
			prevBtnOpen, prevCtxOpen = false, false
			setBtnPopup(false)
			if activeCtx != nil && activeCtx.alive {
				activeCtx.setPopup(false)
			}
		}
		prevState = st
		objID := ui.Untrack(readObjectID)
		tg := ui.Untrack(readTarget)
		tgID := tg.ID()
		if st == nil {
			prevObjID, hasPrevObj = objID, true
			prevTargetID = tgID
			setBtnPopup(false)
			if activeCtx != nil && activeCtx.alive {
				activeCtx.setPopup(false)
			}
			return
		}
		hid := winHidden.Peek()
		dis := ui.Untrack(readDisabled)
		if hid || dis || (hasPrevObj && prevObjID != objID) {
			st.Close()
		}
		prevObjID, hasPrevObj = objID, true
		if prevTargetID != 0 && prevTargetID != tgID {
			if st.ContextOpen.Peek() {
				st.ContextOpen.Set(false)
			}
			prevArmed := st.core.ArmedID()
			st.core.CancelArmed()
			if prevArmed != "" {
				st.bump()
			}
		}
		prevTargetID = tgID
		if staticContextOnly || ui.Untrack(btnUnavail.Get) || !ui.Untrack(showTriggerMemo.Get) {
			if st.Open.Peek() {
				st.Open.Set(false)
			}
		}
		ctxEnabled := activeCtx != nil && activeCtx.alive && !ui.Untrack(activeCtx.unavail.Get)
		if !ctxEnabled {
			if st.ContextOpen.Peek() {
				st.ContextOpen.Set(false)
			}
		}
		syncCoreIntent()
	}

	// Build popup contents shared by button and context menu entry points.
	buildActionPopup := func(
		m *ui.MenuParts,
		isButton bool,
		popupDir ui.Reader[ui.Direction],
		popupAvail func() bool,
		onCloseByAction func(),
		onAnchorRetired func(),
	) {
		sizeReader := c.Size()
		mountPopup := func(pl ui.Placement, placement *actionPlacement) {
			m.Popup(func(panel ui.Element) {
				panel.FocusRing(false)
				if popupDir != nil {
					panel.Direction(popupDir.Peek())
					ui.Watch(popupDir.Get, func(next, _ ui.Direction) {
						if panel.Valid() {
							panel.Direction(next)
						}
					})
				}
				panelProbe := attachHostProbe(panel, false, nil)
				panelTokens := panelProbe.Tokens()
				panelClampDX := attachSideClamp(c, panel, 12)
				panelDir := popupDir
				if panelDir == nil {
					panelDir = watchElementDir(c, panel)
				}

				panel.MaterialFunc(func() ui.Material {
					return panelTokens.Get().FloatingMaterial()
				})

				hasHeader := ui.NewMemo(func() bool {
					return readTitle() != "" || readDetail() != ""
				})

				panel.Style(s.Dynamic(func() s.Attr {
					tok := panelTokens.Get()
					sz := sizeReader.Get()
					acts := readActions()
					trailMode := readTrailing()
					sum := summarizeActionList(acts)
					pw, cmdW := objectMenuCommandLayout(c, tok, acts, sum.LeadingSlot, trailMode)
					reqW := max(float32(280), cmdW)
					w := menucore.PanelWidthWithFloor(sz.Width, reqW, menucore.CommandMinPanelWidth(pw, sum.LeadingSlot), sum.HasNested)
					h := menucore.ActionMenuMaxHeight(sz.Height, readMaxHeight())
					clampedW, minW, maxH := menucore.ClampPopupBounds(sz.Width, sz.Height, w, h)
					pad := s.Padding(6)
					if hasHeader.Get() {
						pad = s.Padding(0, 6, 6, 6)
					}
					attrs := []s.Attr{
						tok.FloatingStyle(),
						pad,
						s.Overflow(s.Scroll),
						s.MaxHeight(maxH),
					}
					if clampedW > 0 {
						attrs = append(attrs, s.Width(clampedW), s.MinWidth(minW), s.MaxWidth(clampedW))
					}
					dx := panelClampDX.Get()
					// Context menus use a point inside the target. Only button
					// menus share their anchor's bounds and four-DIP gap.
					if isButton && dx == 0 && clampedW > 0 && (pl.Side == ui.SideRight || pl.Side == ui.SideLeft) && m.Trigger.Valid() {
						dx = sideClampShift(sz.Width, 12, 4, clampedW, m.Trigger.Bounds(), pl.Side)
					}
					if dx != 0 {
						attrs = append(attrs, s.X(dx))
					}
					return s.Of(attrs...)
				}))

				bindLabelOpt(panel, readTriggerLabel, trigLabelDyn)
				menuHeader(panelTokens, readTitle, readDetail, readHeaderIcon)

				var renderLevel func(
					parts *ui.MenuParts,
					levelPanel ui.Element,
					levelTokens ui.Reader[*theme.Tokens],
					levelActions func() []ActionItem,
					prefixSteps []menucore.ActionStep,
				)

				renderLevel = func(
					parts *ui.MenuParts,
					levelPanel ui.Element,
					levelTokens ui.Reader[*theme.Tokens],
					levelActions func() []ActionItem,
					prefixSteps []menucore.ActionStep,
				) {
					levelSnap := ui.NewMemoFunc(func() actionLevelSnap {
						tok := levelTokens.Get()
						list := levelActions()
						objID := readObjectID()
						trailMode := readTrailing()
						sum := summarizeActionList(list)
						pw, _ := objectMenuCommandLayout(c, tok, list, sum.LeadingSlot, trailMode)
						var tracker menucore.OccurrenceTracker
						defer tracker.Reset()

						out := actionLevelSnap{bySection: map[int]actionSectionData{}}
						shown := false
						for section := range menucore.ActionSectionCount {
							has := false
							for i := range list {
								if list[i].Section == section {
									has = true
									break
								}
							}
							if !has {
								continue
							}
							sd := actionSectionData{
								separator: shown,
								bySlot:    map[actionRowSlot]actionRowData{},
							}
							shown = true
							tracker.Reset()
							for i := range list {
								a := list[i]
								if a.Section != section {
									continue
								}
								key := tracker.Next(a.ID)
								step := menucore.ActionStep{Section: section, Key: key}
								meta := actionItemMeta(&a)
								kind := actionKindClick
								if len(a.Children) > 0 {
									kind = actionKindSubmenu
								} else if a.HoldDuration > 0 {
									kind = actionKindHold
								}
								slot := actionRowSlot{
									widgetKey: menucore.ActionItemKey(objID, key),
									kind:      kind,
									keepOpen:  menucore.ActionItemKeepOpen(meta),
								}
								sd.slots = append(sd.slots, slot)
								sd.bySlot[slot] = actionRowData{
									item:        a,
									step:        step,
									path:        menucore.AppendActionPath(prefixSteps, step),
									leadingSlot: sum.LeadingSlot,
									prefixWidth: pw,
								}
							}
							out.sections = append(out.sections, actionSectionSlot{section: section})
							out.bySection[section] = sd
						}
						return out
					}, nil)

					sectionsReader := ui.NewMemoFunc(func() []actionSectionSlot {
						return levelSnap.Get().sections
					}, nil)

					ui.For(sectionsReader, func(sc actionSectionSlot) int { return sc.section }, func(sc actionSectionSlot) {
						secID := sc.section
						curSec := ui.NewMemoFunc(func() actionSectionData {
							return levelSnap.Get().bySection[secID]
						}, nil)

						ui.Show(func() bool { return curSec.Get().separator }, func() {
							menuSeparator()
						})

						rowsReader := ui.NewMemoFunc(func() []actionRowSlot {
							return curSec.Get().slots
						}, nil)

						ui.For(rowsReader, func(sl actionRowSlot) actionRowSlot { return sl }, func(sl actionRowSlot) {
							curRow := ui.NewMemoFunc(func() actionRowData {
								return curSec.Get().bySlot[sl]
							}, nil)

							disMemo := ui.NewMemo(func() bool {
								d := curRow.Get()
								meta := actionItemMeta(&d.item)
								curSt := liveState()
								if curSt == nil {
									return true
								}
								return menucore.ActionItemDisabled(meta, curSt.DispatchedID())
							})

							var item ui.Element
							var subParts *ui.MenuParts
							if sl.kind == actionKindSubmenu {
								subParts = parts.Submenu()
								item = subParts.Trigger
							} else {
								item = parts.Item()
							}
							if sl.keepOpen {
								item.KeepOpen()
							}
							item.Disabled(disMemo)
							if placement != nil && parts == m {
								placement.track(item, actionFocus{section: secID, slot: sl})
							}
							pressedSig := trackItemPressed(item)

							renderSnap := ui.NewMemoFunc(func() entryRenderSnap {
								d := curRow.Get()
								a := d.item
								label := a.Label
								curSt := liveState()
								if curSt != nil && a.HoldDuration <= 0 && curSt.ArmedID() == a.ID {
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
									submenu:      sl.kind == actionKindSubmenu,
									leadingSlot:  d.leadingSlot,
									prefixWidth:  d.prefixWidth,
									trailingMode: readTrailing(),
									disabled:     disMemo.Get(),
									customDesc:   sl.kind == actionKindHold,
								}
							}, nil)

							var beforeChildren func()
							if sl.kind == actionKindHold {
								holdSpec := ui.NewMemoFunc(func() holdItemSpec {
									d := curRow.Get()
									return holdItemSpec{
										duration:  d.item.HoldDuration,
										danger:    d.item.Danger,
										disabled:  disMemo.Get(),
										reason:    d.item.Reason,
										highlight: d.item.Highlight,
									}
								}, nil)
								beforeChildren = func() {
									bindHoldMenuItem(c, item, levelPanel, holdSpec, pressedSig, levelTokens, reduced, popupAvail, func() {
										if popupAvail != nil && !popupAvail() {
											if onAnchorRetired != nil {
												onAnchorRetired()
											}
											return
										}
										curSt := peekState()
										if curSt == nil {
											return
										}
										d := curRow.Peek()
										live := resolveLiveAction(ui.Untrack(readActions), d.path)
										if live == nil || !menucore.ActionItemCanHold(actionItemMeta(live), curSt.core.DispatchedID()) {
											return
										}
										if onCloseByAction != nil {
											onCloseByAction()
										}
										op, cop := curSt.Open.Peek(), curSt.ContextOpen.Peek()
										curSt.core.CompleteHold(&op, &cop, live.ID)
										prevBtnOpen, prevCtxOpen = op, cop
										curSt.Open.Set(op)
										curSt.ContextOpen.Set(cop)
										setBtnPopup(false)
										if activeCtx != nil && activeCtx.alive {
											activeCtx.setPopup(false)
										}
										curSt.bump()
										live.OnInvoke(ui.Untrack(readObjectID))
									})
								}
							}

							menuEntryContent(c, item, renderSnap, levelTokens, panelDir, pressedSig, reduced, beforeChildren)

							if sl.kind == actionKindSubmenu && subParts != nil {
								subOpen := ui.NewSignal(false).OwnedWrite()
								ui.Watch(disMemo.Get, func(dis, _ bool) {
									if dis && subOpen.Peek() {
										subParts.Close()
										if levelPanel.Valid() {
											levelPanel.Focus()
										}
									}
								})
								subParts.Popup(func(subPanel ui.Element) {
									subPanel.FocusRing(false)
									subOpen.Set(true)
									if placement != nil && parts == m {
										placement.trackSubmenu(subPanel)
									}
									ui.OnCleanup(func() { subOpen.Set(false) })
									subPanel.Direction(panelDir.Peek())
									ui.Watch(panelDir.Get, func(next, _ ui.Direction) {
										if subPanel.Valid() {
											subPanel.Direction(next)
										}
									})
									subProbe := attachHostProbe(subPanel, false, nil)
									subTokens := subProbe.Tokens()
									subClampDX := attachSideClamp(c, subPanel, 12)
									subActionsFn := func() []ActionItem { return curRow.Get().item.Children }

									subPanel.MaterialFunc(func() ui.Material {
										return subTokens.Get().FloatingMaterial()
									})
									subPanel.Style(s.Dynamic(func() s.Attr {
										tok := subTokens.Get()
										sz := sizeReader.Get()
										children := subActionsFn()
										subSum := summarizeActionList(children)
										spw, scmdW := objectMenuCommandLayout(c, tok, children, subSum.LeadingSlot, readTrailing())
										subW := menucore.PanelWidthWithFloor(sz.Width, max(float32(280), scmdW), menucore.CommandMinPanelWidth(spw, subSum.LeadingSlot), true)
										h := menucore.ActionMenuMaxHeight(sz.Height, readMaxHeight())
										clampedW, minW, maxH := menucore.ClampPopupBounds(sz.Width, sz.Height, subW, h)
										attrs := []s.Attr{
											tok.FloatingStyle(),
											s.Padding(6),
											s.Overflow(s.Scroll),
											s.MaxHeight(maxH),
										}
										if clampedW > 0 {
											attrs = append(attrs, s.Width(clampedW), s.MinWidth(minW), s.MaxWidth(clampedW))
										}
										dx := subClampDX.Get()
										if dx == 0 && clampedW > 0 && item.Valid() {
											side := ui.SideRight
											if panelDir.Get() == ui.RightToLeft {
												side = ui.SideLeft
											}
											dx = sideClampShift(sz.Width, 12, 4, clampedW, item.Bounds(), side)
										}
										if dx != 0 {
											attrs = append(attrs, s.X(dx))
										}
										return s.Of(attrs...)
									}))

									initStep := curRow.Peek().step
									nextSteps := append(prefixSteps[:len(prefixSteps):len(prefixSteps)], initStep)
									renderLevel(subParts, subPanel, subTokens, subActionsFn, nextSteps)
								}, ui.Placement{Side: ui.SideRight, Align: s.Start, Offset: 4, EdgeMargin: 12})
							} else if sl.kind == actionKindClick {
								var repeat menucore.ConfirmRepeat
								item.OnPointer(func(ev ui.PointerEvent) {
									if ev.Kind == ui.PointerRelease || ev.Kind == ui.PointerCancel {
										curSt := peekState()
										d := curRow.Peek()
										if curSt != nil && d.item.ConfirmLabel != "" && !disMemo.Peek() {
											repeat.OnPointerUp(ev.Button == 0, ev.Kind == ui.PointerCancel, curSt.core.ArmedID() == d.item.ID, ev.Clicks)
										}
									}
								})
								item.OnKey(func(k ui.KeyEvent) bool {
									d := curRow.Peek()
									if d.item.ConfirmLabel != "" && !disMemo.Peek() {
										repeat.OnPanelKeyDown(k.Mods == 0, k.Key == ui.KeyEnter || k.Key == ui.KeySpace, k.Repeat)
									}
									return false
								})
								item.OnClick(func() {
									if popupAvail != nil && !popupAvail() {
										if onAnchorRetired != nil {
											onAnchorRetired()
										}
										return
									}
									curSt := peekState()
									if curSt == nil {
										return
									}
									d := curRow.Peek()
									if d.item.ConfirmLabel != "" {
										released := repeat.BeginBuild()
										if repeat.ConsumeRepeat(released) {
											return
										}
									}
									live := resolveLiveAction(ui.Untrack(readActions), d.path)
									if live == nil {
										return
									}
									meta := actionItemMeta(live)
									if !menucore.ActionItemCanClick(meta, curSt.core.DispatchedID()) {
										return
									}
									if !sl.keepOpen && onCloseByAction != nil {
										onCloseByAction()
									}
									act := curSt.core.Activate(live.ID, d.path, meta.HasConfirm)
									curSt.bump()
									if act == menucore.ActionInvoke {
										live.OnInvoke(ui.Untrack(readObjectID))
										// ConfirmLabel rows stay open after dispatch and immediately
										// disable themselves; keep focus inside the open panel so
										// Escape restores focus to the trigger.
										if sl.keepOpen && levelPanel.Valid() {
											levelPanel.Focus()
										}
									}
								})
							}
						})
					})
				}

				renderLevel(m, panel, panelTokens, readActions, nil)

				// Cancel confirmation item (shown while an action is armed).
				isArmed := ui.NewMemo(func() bool {
					curSt := liveState()
					return curSt != nil && curSt.ArmedID() != ""
				})
				ui.Show(isArmed, func() {
					cancelItem := m.Item().KeepOpen()
					if placement != nil {
						placement.track(cancelItem, actionFocus{section: -1})
					}
					cancelPressed := trackItemPressed(cancelItem)
					cancelSnap := ui.NewMemoFunc(func() entryRenderSnap {
						sum := summarizeActionList(readActions())
						return entryRenderSnap{
							entry:        Entry{Label: readCancelLabel()},
							leadingSlot:  sum.LeadingSlot,
							trailingMode: readTrailing(),
						}
					}, nil)
					menuEntryContent(c, cancelItem, cancelSnap, panelTokens, panelDir, cancelPressed, reduced, nil)
					cancelItem.OnClick(func() {
						if popupAvail != nil && !popupAvail() {
							if onAnchorRetired != nil {
								onAnchorRetired()
							}
							return
						}
						if curSt := peekState(); curSt != nil {
							curSt.core.CancelArmed()
							curSt.bump()
						}
					})
				})

				// Caller-reported outcome receipt.
				hasOutcome := ui.NewMemo(func() bool { return readOutcome() != "" })
				ui.Show(hasOutcome, func() {
					ui.Text(readOutcome).Role(ui.RoleStatus).Style(s.Padding(8, 10))
				})
			}, pl)
		}

		estimate := ui.NewMemo(func() float32 {
			sum := summarizeActionList(readActions())
			st := liveState()
			return menucore.ActionMenuEstimatedHeight(
				readTitle() != "", readDetail() != "",
				st != nil && st.ArmedID() != "", readOutcome() != "",
				sum.SectionMask, sum.ItemCount, sum.ReasonCount,
			)
		})
		if !isButton {
			// A context menu is anchored at a point. When the row leaves too
			// little vertical room, let the native menu slide alongside that
			// point so it can use the window's full height.
			pl := ui.Placement{EdgeMargin: 12}
			if menucore.ShouldAttachActionMenuAfter(sizeReader.Peek().Height, toCoreRect(m.Trigger.Bounds()), ui.Untrack(readMaxHeight), estimate.Peek()) {
				pl = toUIPlacement(MenuAfter, popupDir != nil && popupDir.Peek() == ui.RightToLeft, 0, 12)
			}
			mountPopup(pl, nil)
			return
		}
		watchActionPlacement(m.Trigger, sizeReader, popupDir, readMaxHeight, estimate, mountPopup)
	}

	var btnAvail func() bool
	// Keep the button stable across StateFunc swaps. Each opening owns its placement.
	if !staticContextOnly {
		m := ui.MenuBase(btnPopupOpen)
		trigger = m.Trigger
		if stateDyn || contextOnlyDyn || targetDyn {
			trigger.Hidden(func() bool {
				return readState() == nil || !showTriggerMemo.Get()
			})
		}
		trigProbe = attachHostProbe(trigger, true, func(dis bool) {
			if alive && trigAncDis.Peek() != dis {
				trigAncDis.Set(dis)
			}
		})
		btnDirReader = watchElementDir(c, trigger)
		btnTokens := trigProbe.Tokens()

		btnAvail = func() bool {
			if !alive || !trigger.Valid() || peekState() == nil {
				return false
			}
			if winHidden.Peek() || ui.Untrack(readDisabled) || !ui.Untrack(showTriggerMemo.Get) {
				return false
			}
			if trigProbe.SyncDisabled() || ui.Untrack(btnUnavail.Get) {
				return false
			}
			return true
		}

		onBtnAnchorRetired := func() {
			if !alive {
				return
			}
			desiredBtnPopup = false
			if curSt := peekState(); curSt != nil && curSt.Open != nil && curSt.Open.Peek() {
				curSt.Open.Set(false)
			}
			setBtnPopup(false)
			syncCoreIntent()
		}

		button.StyleButton(trigger, button.Style{
			Size:             button.Small,
			Variant:          button.Quiet,
			DisabledFunc:     readDisabled,
			ReduceMotionFunc: reduced.Get,
		})
		bindLabelOpt(trigger, readTriggerLabel, trigLabelDyn)
		styleBlackMenuTrigger(trigger, btnTokens, func() button.Variant { return button.Quiet }, btnPopupOpen, btnUnavail)
		trigger.Children(func() { ui.Text("⋯") })

		ui.Show(btnPopupOpen, func() {
			buildActionPopup(m, true, btnDirReader, btnAvail, func() {
				btnClosedByAction = true
			}, onBtnAnchorRetired)
			overlay.WatchAnchorWith(trigger, overlay.WatchAnchorOptions{
				Open:     btnPopupOpen,
				Disabled: btnUnavail,
				Discard: func() {
					if !alive {
						return
					}
					desiredBtnPopup = false
					if curSt := peekState(); curSt != nil && curSt.Open != nil && curSt.Open.Peek() {
						curSt.Open.Set(false)
					}
					syncCoreIntent()
				},
			})
		})
	}

	// Mount isolated per-generation context attachment inside the view scope so
	// swapping ContextTargetFunc disposes the previous target's catcher, probe,
	// direction reader, popup signal, and keyboard shortcuts cleanly.
	mountContextGen := func(tg ui.Element) {
		if !tg.Valid() {
			activeCtx = nil
			return
		}
		gen := &actionCtxGen{
			target:    tg,
			popupOpen: ui.NewSignal(false).OwnedWrite(),
			ancDis:    ui.NewSignal(false).OwnedWrite(),
			alive:     true,
		}
		gen.setPopup = func(v bool) {
			gen.desiredOpen = v
			if gen.popupOpen.Peek() != v {
				gen.popupOpen.Set(v)
			}
		}
		gen.probe = attachHostProbe(tg, true, func(dis bool) {
			if alive && gen.alive && gen.ancDis.Peek() != dis {
				gen.ancDis.Set(dis)
			}
		})
		gen.dirReader = watchElementDir(c, tg)
		gen.unavail = ui.NewMemo(func() bool {
			return !alive || !gen.alive || !tg.Valid() || readState() == nil || winHidden.Get() || readDisabled() || gen.ancDis.Get()
		})
		gen.avail = func() bool {
			if !alive || !gen.alive || activeCtx != gen || !tg.Valid() || peekState() == nil {
				return false
			}
			if winHidden.Peek() || ui.Untrack(readDisabled) || gen.probe.SyncDisabled() || ui.Untrack(gen.unavail.Get) {
				return false
			}
			return true
		}
		activeCtx = gen

		ui.OnCleanup(func() {
			gen.alive = false
			gen.desiredOpen = false
			if gen.popupOpen.Peek() {
				gen.popupOpen.Set(false)
			}
			if activeCtx == gen {
				activeCtx = nil
			}
		})

		onGenRetired := func() {
			if !alive || !gen.alive {
				return
			}
			gen.setPopup(false)
			if activeCtx == gen {
				if curSt := peekState(); curSt != nil && curSt.ContextOpen != nil && curSt.ContextOpen.Peek() {
					curSt.ContextOpen.Set(false)
				}
				syncCoreIntent()
			}
		}

		// Publish the open state before resolving actions supplied lazily by the host.
		ui.Watch(gen.popupOpen.Get, func(cur, prev bool) {
			if !alive || !gen.alive || activeCtx != gen || cur == gen.desiredOpen {
				return
			}
			curSt := peekState()
			if cur && !prev {
				if curSt == nil || !gen.avail() {
					gen.setPopup(false)
					return
				}
				gen.desiredOpen = true
				if !curSt.ContextOpen.Peek() {
					curSt.ContextOpen.Set(true)
				}
				syncCoreIntent()
				return
			}
			if prev && !cur {
				gen.desiredOpen = false
				wasAction := gen.closedByAct
				gen.closedByAct = false
				if curSt != nil && curSt.ContextOpen.Peek() {
					curSt.ContextOpen.Set(false)
				}
				syncCoreIntent()
				if !wasAction && o.OnDismiss != nil && gen.avail() {
					o.OnDismiss()
				}
				if curSt := peekState(); curSt != nil && curSt.ContextOpen.Peek() && gen.avail() {
					syncCoreIntent()
				}
			}
		})

		if catcher, ok := tryMountDisposableCatcher(tg, gen.unavail); ok {
			cm := ui.ContextMenuBase(catcher, gen.popupOpen)
			ui.Show(gen.popupOpen, func() {
				buildActionPopup(cm, false, gen.dirReader, gen.avail, func() {
					gen.closedByAct = true
				}, onGenRetired)
			})

			canKeyOpen := ui.NewMemo(func() bool {
				return gen.alive && tg.Valid() && tg.FocusWithin() && !gen.unavail.Get()
			})
			ui.Show(canKeyOpen, func() {
				openByKey := func() {
					if !gen.avail() {
						return
					}
					if !gen.popupOpen.Peek() {
						gen.popupOpen.Set(true)
					}
				}
				ui.Shortcut(0, ui.KeyContextMenu, openByKey)
				ui.Shortcut(ui.Shift, ui.KeyF10, openByKey)
			})
		}

		ui.Show(gen.popupOpen, func() {
			overlay.WatchAnchorWith(tg, overlay.WatchAnchorOptions{
				Open:     gen.popupOpen,
				Disabled: gen.unavail,
				Discard:  onGenRetired,
			})
		})

		ui.Watch(gen.unavail.Get, func(_, _ bool) {
			if alive && gen.alive && activeCtx == gen {
				reconcile()
			}
		})
	}
	if !targetDyn {
		mountContextGen(contextTarget)
	} else {
		ui.Dynamic(func() {
			mountContextGen(readTarget())
		})
	}

	// Reactive state reconciliation on external open/contextOpen/state/object/actions/target/disabled changes.
	var reconcileTick uint64
	ui.Watch(func() uint64 {
		curSt := liveState()
		if curSt != nil {
			_ = curSt.Open.Get()
			_ = curSt.ContextOpen.Get()
		}
		_ = readObjectID()
		_ = readActions()
		_ = readTarget()
		_ = showTriggerMemo.Get()
		_ = btnUnavail.Get()
		reconcileTick++
		return reconcileTick
	}, func(_, _ uint64) {
		reconcile()
	})

	// Watch native trigger popup transitions.
	if !staticContextOnly {
		ui.Watch(btnPopupOpen.Get, func(cur, prev bool) {
			if !alive || cur == desiredBtnPopup {
				return
			}
			curSt := peekState()
			if cur && !prev {
				if curSt == nil || (btnAvail != nil && !btnAvail()) {
					setBtnPopup(false)
					return
				}
				desiredBtnPopup = true
				if !curSt.Open.Peek() {
					curSt.Open.Set(true)
				}
				syncCoreIntent()
				return
			}
			if prev && !cur {
				desiredBtnPopup = false
				wasAction := btnClosedByAction
				btnClosedByAction = false
				if curSt != nil && curSt.Open.Peek() {
					curSt.Open.Set(false)
				}
				syncCoreIntent()
				if !wasAction && o.OnDismiss != nil && (btnAvail == nil || btnAvail()) {
					o.OnDismiss()
				}
				if curSt := peekState(); curSt != nil && curSt.Open.Peek() && (btnAvail == nil || btnAvail()) {
					syncCoreIntent()
				}
			}
		})
	}

	if staticContextOnly {
		return ui.Element{}
	}
	return trigger
}

func summarizeActionList(actions []ActionItem) menucore.ActionSummary {
	return menucore.SummarizeActions(actions, func(a *ActionItem) (int, bool, bool, bool) {
		return a.Section, len(a.Children) > 0, a.LeadingIcon != nil || a.Icon != nil, a.Reason != ""
	})
}

func objectMenuCommandLayout(c *ui.Context, tok *theme.Tokens, actions []ActionItem, leadingSlot bool, trailingMode TrailingIconMode) (prefixWidth, panelWidth float32) {
	for i := range actions {
		a := &actions[i]
		if !menucore.ValidActionSection(a.Section) {
			continue
		}
		if a.Command != "" {
			prefixWidth = max(prefixWidth, menuCommandWidth(c, tok, a.Command))
		}
	}
	if prefixWidth == 0 {
		return
	}
	var childMarker [1]MenuGroup
	for i := range actions {
		a := &actions[i]
		if !menucore.ValidActionSection(a.Section) {
			continue
		}
		e := Entry{Label: a.Label, Prefix: a.Command, Shortcut: a.Shortcut, TrailingIcon: a.TrailingIcon}
		if len(a.Children) > 0 {
			e.Children = childMarker[:]
		}
		panelWidth = max(panelWidth, menuCommandRowWidth(c, tok, e, prefixWidth, leadingSlot, trailingMode))
		if a.ConfirmLabel != "" {
			e.Label = a.ConfirmLabel
			panelWidth = max(panelWidth, menuCommandRowWidth(c, tok, e, prefixWidth, leadingSlot, trailingMode))
		}
	}
	return
}
