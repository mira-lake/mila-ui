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
	ID, Label, Command, Reason, ConfirmLabel string
	// HoldDuration opts a leaf action into a continuous hold instead of clicks.
	// A positive value takes precedence over ConfirmLabel; zero keeps existing behavior.
	HoldDuration     time.Duration
	Section          int
	Danger, Disabled bool
	// Icon receives the shared SVG highlight treatment beside Label.
	Icon         *ui.SVG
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
type ActionMenuOptions struct {
	ObjectID     prop.Text
	Title        prop.Text
	Detail       prop.Text
	TriggerLabel prop.Text
	CancelLabel  prop.Text
	Outcome      prop.Text
	Actions      func() []ActionItem
	HeaderIcon   func() *ui.SVG
	MaxHeight    float32
	// TrailingIconMode configures how ActionItem.TrailingIcon renders at rest and on highlight.
	TrailingIconMode TrailingIconMode
	// ContextOnly omits the inline ⋯ trigger button when contextTarget is valid,
	// keeping right-click / context activation on the row without trailing chrome.
	ContextOnly bool
	// Disabled suppresses menu activation for ContextOnly and row-context bindings
	// without disabling contextTarget's own interactions.
	Disabled prop.Bool
	// OnDismiss runs when user interaction dismisses an open popup (Escape or
	// outside press). Programmatic Close, unavailability retirement, and action
	// dispatch do not invoke OnDismiss.
	OnDismiss func()
}

type actionSlice []ActionItem

// Len returns the number of actions in the slice.
func (s actionSlice) Len() int { return len(s) }

// SliceKey returns the backing array pointer for cycle detection.
func (s actionSlice) SliceKey() any {
	if len(s) == 0 {
		return nil
	}
	return &s[0]
}

// ActionMetaAt returns metadata for entry i without boxing child slices.
func (s actionSlice) ActionMetaAt(i int) menucore.ActionItemMeta {
	return actionItemMeta(&s[i])
}

// ActionChildrenAt returns child actions for entry i, or nil when absent.
func (s actionSlice) ActionChildrenAt(i int) menucore.ActionList {
	ch := s[i].Children
	if len(ch) == 0 {
		return nil
	}
	return actionSlice(ch)
}

func resolveLiveAction(actions []ActionItem, path menucore.ActionPath) *ActionItem {
	list, idx := menucore.ResolveActionPath(actionSlice(actions), path)
	if idx < 0 {
		return nil
	}
	return &list.(actionSlice)[idx]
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
	s := &actionSession{
		st:       st,
		objectID: func() string { return prop.ReadText(o.ObjectID) },
		actions: func() []ActionItem {
			if o.Actions == nil {
				return nil
			}
			return o.Actions()
		},
		disabled: o.Disabled,
		hidden:   ui.Current().WindowHidden(),
		alive:    true,
	}
	popup := newActionPopup(s, o)

	ui.OnCleanup(func() {
		s.alive = false
		st.Close()
		s.closePopups()
	})

	var prevObject string
	var hadObject bool
	reconcile := func() {
		if !s.alive {
			return
		}
		id := ui.Untrack(s.objectID)
		objectChanged := hadObject && prevObject != id
		prevObject, hadObject = id, true
		if s.hidden.Peek() || s.disabledNow() || objectChanged {
			st.Close()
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
		trigger = s.mountButton(popup)
	}
	if contextTarget.Valid() {
		s.mountContext(contextTarget, popup, reconcile, o.OnDismiss)
	}

	// Reconcile on every source notification, including in-place edits.
	var seq uint64
	readers.WatchUint64(func() uint64 {
		_ = st.Open.Get()
		_ = st.ContextOpen.Get()
		_ = s.objectID()
		_ = s.actions()
		if s.button != nil {
			_ = s.button.unavailable.Get()
		} else {
			_ = s.unavailable()
		}
		seq++
		return seq
	}, func(_, _ uint64) { reconcile() })

	if s.button != nil {
		// Follow native button input after applying the owner's initial state.
		s.button.watchNative(s, func() bool { return s.alive }, func(st *ActionMenuState) *ui.Signal[bool] {
			return st.Open
		}, o.OnDismiss)
	}
	return trigger
}

// An actionSession belongs to one mounted row.
type actionSession struct {
	st       *ActionMenuState
	objectID func() string
	actions  func() []ActionItem
	disabled prop.Bool
	hidden   ui.Reader[bool]

	alive                         bool
	button                        *actionAnchor
	buttonFocus                   func()
	context                       *actionAnchor
	buttonWasOpen, contextWasOpen bool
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
	if s.button != nil {
		s.button.set(false)
	}
	if s.context != nil {
		s.context.set(false)
	}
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
	st := s.st
	op, cop := st.Open.Peek(), st.ContextOpen.Peek()
	hasArmed := hasArmedAction(&st.core, readers.UntrackValue(s.actions))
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
	if s.button != nil {
		// Give the new overlay a surviving opener before switching entry points.
		if focusButton && s.buttonFocus != nil {
			s.buttonFocus()
		}
		s.button.set(op && !s.button.unavailable.Peek())
	}
	if s.context != nil {
		s.context.set(cop && plan.ContextEnabled)
	}
}

func hasArmedAction(core *menucore.ActionState, actions []ActionItem) bool {
	id := core.ArmedID()
	if id == "" {
		return false
	}
	if live := resolveLiveAction(actions, core.ArmedPath()); live != nil && live.ID == id && menucore.ActionItemIsConfirmable(actionItemMeta(live)) {
		return true
	}
	return menucore.HasConfirmableAction(actionSlice(actions), id)
}
