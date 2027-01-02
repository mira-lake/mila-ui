package menu

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// ActionItem is a caller-provided capability. Section order is organizing,
// context/tools, lifecycle, details (0..3); order within a section is preserved.
// Items outside sections 0 through 3 are omitted.
// Supply recovery/resource actions before archive/delete. Command and Icon must
// describe the real native capability; empty means a workbench-only action.
// ConfirmLabel requires two distinct activations at the same item, never an OS
// double-click. OnInvoke receives the original ObjectID, not the selected object.
type ActionItem struct {
	// ID must be unique within the menu. An empty ID disables the action.
	// Confirmation and dispatch use ID. OnInvoke receives ActionMenuOptions.ObjectID.
	ID string
	// Label is the primary human-readable action title.
	Label string
	// Command is an optional native command prefix displayed beside Label; empty means workbench-only.
	Command string
	// Reason optionally explains why the action is unavailable or requires confirmation.
	Reason string
	// ConfirmLabel requires a second explicit activation showing this text before invoking OnInvoke.
	ConfirmLabel string
	// HoldDuration opts a leaf action into a continuous hold instead of clicks.
	// A positive value takes precedence over ConfirmLabel; zero keeps existing behavior.
	HoldDuration time.Duration
	// Section groups the action into sections 0..3 (organizing, context/tools, lifecycle, details);
	// values outside 0..3 are omitted.
	Section int
	// Danger applies destructive semantic styling to the action row.
	Danger bool
	// Disabled keeps the action readable while preventing activation and keyboard selection.
	Disabled bool
	// Icon receives the shared SVG highlight treatment beside Label.
	Icon *ui.SVG
	// Shortcut displays a decorative host shortcut hint and exposes it to accessibility.
	Shortcut *MenuShortcut
	// TrailingIcon optionally renders a secondary trailing source or vendor SVG glyph.
	TrailingIcon *ui.SVG
	// Highlight optionally overrides the default hover and keyboard selection colors.
	Highlight *MenuHighlight
	// Children opens a nested submenu when non-empty instead of invoking OnInvoke.
	Children []ActionItem
	// OnInvoke runs with the original ObjectID when the leaf action is explicitly activated.
	OnInvoke func(string)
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
// When resetting state outside a menu callback, retain both original signals
// or remount ActionMenu with the replacement state.
type ActionMenuState struct {
	// Open tracks whether the trigger-button menu popup is open; initialized lazily on mount if nil.
	Open *ui.Signal[bool]
	// ContextOpen tracks whether the row context-menu popup is open; initialized lazily on mount if nil.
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
	if st != nil && st.rev != nil {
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

// DispatchedID returns the most recent action guarded against repeated dispatch,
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

// Dismiss closes both button and context menu popups and clears armed
// confirmation and repeated-dispatch guards so the next opening starts a fresh
// user intent. Safe on a nil receiver and idempotent.
func (st *ActionMenuState) Dismiss() {
	if st == nil {
		return
	}
	prevArmed := st.core.ArmedID()
	prevDisp := st.core.DispatchedID()
	st.core.Close(nil, nil)
	if st.Open != nil && st.Open.Peek() {
		st.Open.Set(false)
	}
	if st.ContextOpen != nil && st.ContextOpen.Peek() {
		st.ContextOpen.Set(false)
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
type ActionMenuOptions struct {
	// ObjectID supplies the host object identifier passed to ActionItem.OnInvoke and used to reset confirmation state on change.
	ObjectID prop.Text
	// Title optionally renders a heading at the top of the action menu popup.
	Title prop.Text
	// Detail optionally renders supporting target text beneath Title.
	Detail prop.Text
	// TriggerLabel sets the accessible name and tooltip of the inline trigger button; empty uses a localized default.
	TriggerLabel prop.Text
	// CancelLabel labels the keep-open action that clears an armed confirmation; empty uses a localized default.
	CancelLabel prop.Text
	// Outcome optionally renders a non-interactive status message inside the menu header.
	Outcome prop.Text
	// Actions returns the current slice of caller-provided ActionItem entries.
	Actions func() []ActionItem
	// HeaderIcon optionally supplies a decorative SVG glyph beside Title.
	HeaderIcon func() *ui.SVG
	// MaxHeight caps the popup scroll height in DIP when positive; zero uses the default viewport-constrained height.
	MaxHeight float32
	// TrailingIconMode configures how ActionItem.TrailingIcon renders at rest and on highlight.
	TrailingIconMode TrailingIconMode
	// ContextOnly omits the inline ⋯ trigger button when contextTarget is valid,
	// keeping right-click / context activation on the row without trailing chrome.
	// Context targets must accept children. Wrap text leaves in a container.
	ContextOnly bool
	// Disabled suppresses menu activation for ContextOnly and row-context bindings
	// without disabling contextTarget's own interactions.
	Disabled prop.Bool
	// OnDismiss runs when user interaction dismisses an open popup (Escape, Tab or
	// outside press). Programmatic Close, unavailability retirement, and action
	// dispatch do not invoke OnDismiss.
	OnDismiss func()
}

// Live path validation includes this opening's dispatch guards.
type actionSlice struct {
	items []ActionItem
	core  *menucore.ActionState
}

// Len returns the number of actions in the slice.
func (s actionSlice) Len() int { return len(s.items) }

// ActionMetaAt returns metadata for entry i without boxing child slices.
func (s actionSlice) ActionMetaAt(i int) menucore.ActionItemMeta {
	meta := actionItemMeta(&s.items[i])
	meta.Disabled = meta.Disabled || s.core.Dispatched(meta.ID)
	return meta
}

// ActionChildrenAt returns child actions for entry i, or nil when absent.
func (s actionSlice) ActionChildrenAt(i int) menucore.ActionList {
	ch := s.items[i].Children
	if len(ch) == 0 {
		return nil
	}
	return actionSlice{ch, s.core}
}

func (s actionSlice) resolve(path menucore.ActionPath) *ActionItem {
	list, idx := menucore.ResolveActionPath(s, path)
	if idx < 0 {
		return nil
	}
	return &list.(actionSlice).items[idx]
}

// ActionMenu builds the same row-owned native menu for button and context input.
// Call inside the row's Children to place the trigger. Menu opening does not
// select the row. contextTarget is the row element or a zero Element.
// With ContextOnly and a valid context target, ActionMenu returns a zero
// Element. Otherwise it returns the mounted trigger element.
// Passing a nil state returns an empty element.
func ActionMenu(st *ActionMenuState, o ActionMenuOptions, contextTarget ui.Element) ui.Element {
	if st == nil {
		return ui.Element{}
	}
	st.ensureSignals()
	c := ui.Current()
	s := &actionSession{
		ctx:      c,
		st:       st,
		objectID: func() string { return prop.ReadText(o.ObjectID) },
		actions: func() []ActionItem {
			if o.Actions == nil {
				return nil
			}
			return o.Actions()
		},
		disabled:     o.Disabled,
		hidden:       c.WindowHidden(),
		boundOpen:    st.Open,
		revision:     st.rev,
		boundContext: st.ContextOpen,
		binding:      ui.NewSignal(false).OwnedWrite(),
	}
	// Both entry points share one list per notification, including in-place
	// edits. Click and hold handlers still sample the live source at dispatch.
	var items []ActionItem
	itemsRev := readers.VersionMemo(func() bool {
		_ = s.binding.Get()
		if s.boundOpen == nil || st.Open == nil || st.ContextOpen == nil {
			items = nil
			return false
		}
		open, contextOpen := st.Open.Get(), st.ContextOpen.Get()
		if open || contextOpen {
			items = s.actions()
		} else {
			items = nil
		}
		return true
	})
	s.openActions = func() []ActionItem {
		itemsRev.Get()
		return items
	}
	popup := newActionPopup(s, o)

	ui.OnCleanup(func() {
		owned := s.current()
		s.boundOpen, s.boundContext = nil, nil
		if owned {
			st.Dismiss()
		}
		s.closePopups()
	})

	var prevObject string
	var hadObject bool
	reconcile := func() {
		if s.boundOpen == nil || st.Open == nil || st.ContextOpen == nil {
			return
		}
		s.boundOpen, s.boundContext = st.Open, st.ContextOpen
		id := ui.Untrack(s.objectID)
		objectChanged := hadObject && prevObject != id
		prevObject, hadObject = id, true
		if s.hidden.Peek() || s.disabledNow() || objectChanged {
			st.Dismiss()
		}
		if st.Open.Peek() && (s.button == nil || s.button.unavailable.Peek()) {
			st.Open.Set(false)
		}
		if !s.contextEnabled() && st.ContextOpen.Peek() {
			st.ContextOpen.Set(false)
		}
		s.syncIntent()
	}

	var trigger ui.Element
	if !o.ContextOnly || !contextTarget.Valid() {
		trigger = s.mountButton(popup, o.OnDismiss)
	}
	if contextTarget.Valid() {
		s.mountContext(contextTarget, popup, reconcile, o.OnDismiss)
	}

	// Reconcile on every source notification, including in-place edits.
	readers.Watch(func() bool {
		_ = itemsRev.Get()
		_ = s.objectID()
		if s.button != nil {
			_ = s.button.unavailable.Get()
		} else {
			_ = s.unavailable()
		}
		return false
	}, reconcile)
	return trigger
}

// An actionSession belongs to one mounted row.
type actionSession struct {
	ctx         *ui.Context
	st          *ActionMenuState
	objectID    func() string
	actions     func() []ActionItem
	openActions func() []ActionItem
	disabled    prop.Bool
	hidden      ui.Reader[bool]

	boundOpen, boundContext       *ui.Signal[bool]
	revision                      *ui.Signal[uint64]
	binding                       *ui.Signal[bool]
	button                        *actionAnchor
	buttonFocus                   func()
	context                       *actionAnchor
	buttonWasOpen, contextWasOpen bool
	pendingButton, pendingContext bool
	pendingContextKey             bool
}

// The host may reset its form between reactive reads and the next input.
func (s *actionSession) observe() *menucore.ActionState {
	s.revision.Get()
	return &s.st.core
}

func (s *actionSession) current() bool {
	if s.boundOpen == nil || s.boundOpen != s.st.Open || s.boundContext != s.st.ContextOpen {
		return false
	}
	// All rows and public readers observe the same revision for this mount.
	if s.st.rev != s.revision {
		s.st.rev = s.revision
		s.st.bump()
	}
	return true
}

// Rebind through the row watcher so an unmount in the same callback
// cannot dismiss the replacement before the row has adopted it.
func (s *actionSession) afterCallback() {
	if s.boundOpen == nil || s.current() {
		return
	}
	s.st.ensureSignals()
	s.closePopups()
	s.buttonWasOpen, s.contextWasOpen = false, false
	s.binding.Notify()
}

func (s *actionSession) unavailable() bool {
	return s.hidden.Get() || prop.ReadBool(s.disabled)
}

func (s *actionSession) disabledNow() bool {
	return readers.PeekBool(s.disabled)
}

func (s *actionSession) contextEnabled() bool {
	return s.context != nil && !s.context.unavailable.Peek()
}

func (s *actionSession) closePopups() {
	s.pendingButton, s.pendingContext, s.pendingContextKey = false, false, false
	if s.button != nil {
		s.button.set(false)
	}
	if s.context != nil {
		s.context.set(false)
	}
}

func (s *actionSession) ensureSwitchFocus() {
	if s.buttonFocus == nil || s.ctx == nil {
		return
	}
	if !ui.Untrack(s.ctx.Root().FocusWithin) && !s.ctx.FocusInOverlay() {
		s.buttonFocus()
	}
}

func (s *actionSession) finishPendingButton() {
	if !s.pendingButton {
		return
	}
	s.pendingButton = false
	if !s.current() || s.button == nil || !s.st.Open.Peek() || s.button.unavailable.Peek() {
		return
	}
	s.ensureSwitchFocus()
	s.button.set(true)
}

func (s *actionSession) finishPendingContext() {
	if !s.pendingContext {
		return
	}
	byKey := s.pendingContextKey
	s.pendingContext, s.pendingContextKey = false, false
	if !s.current() || s.context == nil || !s.st.ContextOpen.Peek() || !s.contextEnabled() {
		return
	}
	s.ensureSwitchFocus()
	if byKey && s.context.byKey != nil {
		s.context.byKey.Set(true)
	}
	s.context.set(true)
}

func (s *actionSession) publishOpen(op, cop bool) {
	s.buttonWasOpen, s.contextWasOpen = op, cop
	if s.st.Open.Peek() != op {
		s.st.Open.Set(op)
	}
	if s.st.ContextOpen.Peek() != cop {
		s.st.ContextOpen.Set(cop)
	}
}

func (s *actionSession) syncIntent() {
	if !s.current() {
		s.closePopups()
		return
	}
	st := s.st
	op, cop := st.Open.Peek(), st.ContextOpen.Peek()
	hasArmed := st.core.ArmedID() != "" && hasArmedAction(&st.core, readers.UntrackValue(s.openActions))
	plan := menucore.ActionFramePlan{
		ShowTrigger:    s.button != nil,
		ContextEnabled: s.contextEnabled(),
		ButtonWasOpen:  s.buttonWasOpen,
		ContextWasOpen: s.contextWasOpen,
	}
	prevArmed, prevDisp := st.core.ArmedID(), st.core.DispatchedID()
	focusButton := st.core.ReconcileOpen(&op, &cop, plan, hasArmed)
	s.publishOpen(op, cop)
	if prevArmed != st.core.ArmedID() || prevDisp != st.core.DispatchedID() {
		st.bump()
	}
	wantButton := s.button != nil && op && !s.button.unavailable.Peek()
	wantContext := s.context != nil && cop && plan.ContextEnabled
	// Close the outgoing entry point first so its layer returns the real
	// pre-open focus before the replacement layer mounts, falling back to the
	// trigger only if no element retains focus afterward.
	if focusButton && wantButton && s.context != nil && s.context.mounted {
		s.pendingButton, s.pendingContext, s.pendingContextKey = true, false, false
		s.button.set(false)
		s.context.set(false)
		return
	}
	if focusButton && wantContext && s.button != nil && s.button.mounted {
		s.pendingButton, s.pendingContext = false, true
		s.pendingContextKey = s.context.byKey != nil && s.context.byKey.Peek()
		s.context.set(false)
		s.button.set(false)
		return
	}
	s.pendingButton, s.pendingContext, s.pendingContextKey = false, false, false
	if focusButton {
		s.ensureSwitchFocus()
	}
	if s.button != nil {
		s.button.set(wantButton)
	}
	if s.context != nil {
		s.context.set(wantContext)
	}
}

func hasArmedAction(core *menucore.ActionState, actions []ActionItem) bool {
	id := core.ArmedID()
	list := actionSlice{actions, core}
	live := list.resolve(core.ArmedPath())
	return live != nil && live.ID == id && menucore.ActionItemIsConfirmable(actionItemMeta(live))
}
