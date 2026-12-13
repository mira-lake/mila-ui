package menu

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
// With static ContextOnly and a valid context target, ActionMenu returns a zero
// Element. Otherwise it returns the mounted trigger element, which stays stable
// across StateFunc swaps and nil gaps (hiding its layout slot while unbound).
// Passing a nil state (with StateFunc unset) returns an empty element.
func ActionMenu(st *ActionMenuState, o ActionMenuOptions, contextTarget ui.Element) ui.Element {
	if st == nil && o.StateFunc == nil {
		return ui.Element{}
	}
	readState, stateDyn := readers.Option(st, o.StateFunc)
	return mountActionMenuInstance(readState, stateDyn, o, contextTarget)
}

// An actionSession belongs to one mounted row, even when its state changes.
// The button stays mounted. Each context target owns a separate anchor.
type actionSession struct {
	readState func() *ActionMenuState
	objectID  func() string
	actions   func() []ActionItem
	disabled  func() bool
	hidden    ui.Reader[bool]

	alive                         bool
	button                        *actionButton
	context                       *actionAnchor
	buttonWasOpen, contextWasOpen bool
}

func mountActionMenuInstance(readState func() *ActionMenuState, stateDyn bool, o ActionMenuOptions, contextTarget ui.Element) ui.Element {
	s := &actionSession{readState: readState, hidden: ui.Current().WindowHidden(), alive: true}
	s.objectID, _ = readers.Option(o.ObjectID, o.ObjectIDFunc)
	s.actions, _ = readers.Replace(o.Actions, o.ActionsFunc)
	s.disabled, _ = readers.Option(o.Disabled, o.DisabledFunc)
	popup := newActionPopup(s, o)
	contextOnly, contextOnlyDyn := readers.Option(o.ContextOnly, o.ContextOnlyFunc)
	target, targetDyn := readers.Option(contextTarget, o.ContextTargetFunc)
	_ = s.peekState()

	reconcile := s.bindOwner(target)
	staticContextOnly := !contextOnlyDyn && !targetDyn && o.ContextOnly && contextTarget.Valid()
	var trigger ui.Element
	if !staticContextOnly {
		show := ui.NewMemo(func() bool { return !contextOnly() || !target().Valid() })
		trigger = s.mountButton(popup, show, stateDyn || contextOnlyDyn || targetDyn)
	}
	onDismiss := o.OnDismiss

	if targetDyn {
		ui.Dynamic(func() { s.mountContext(target(), popup, reconcile, onDismiss) })
	} else {
		s.mountContext(contextTarget, popup, reconcile, onDismiss)
	}

	// Reconcile on every source notification, including in-place edits.
	readers.WatchFunc(func() struct{} {
		if st := s.state(); st != nil {
			_ = st.Open.Get()
			_ = st.ContextOpen.Get()
		}
		_ = s.objectID()
		_ = s.actions()
		_ = target()
		if s.button != nil {
			_ = s.button.show.Get()
			_ = s.button.unavailable.Get()
		} else {
			_ = s.unavailable()
		}
		return struct{}{}
	}, func(_, _ struct{}) { reconcile() }, nil)

	if s.button != nil {
		// Follow native button input after applying the owner's initial state.
		s.button.watchNative(s, func() bool { return s.alive }, func(st *ActionMenuState) *ui.Signal[bool] {
			return st.Open
		}, onDismiss)
	}
	return trigger
}

// Owner history spans context replacements, including gaps with no bound state.
func (s *actionSession) bindOwner(target func() ui.Element) func() {
	var prevState *ActionMenuState
	ui.OnCleanup(func() {
		s.alive = false
		if prevState != nil {
			prevState.Close()
		}
		if cur := s.peekState(); cur != nil && cur != prevState {
			cur.Close()
		}
		s.closePopups()
	})

	var prevObject string
	var hadObject bool
	var prevTarget uint64
	return func() {
		if !s.alive {
			return
		}
		st := s.peekState()
		if prevState != nil && prevState != st {
			prevState.Close()
			s.buttonWasOpen, s.contextWasOpen = false, false
			s.closePopups()
		}
		prevState = st
		id, targetID := ui.Untrack(s.objectID), readers.UntrackValue(target).ID()
		objectChanged := hadObject && prevObject != id
		targetChanged := prevTarget != 0 && prevTarget != targetID
		prevObject, hadObject, prevTarget = id, true, targetID
		if st == nil {
			s.closePopups()
			return
		}
		if s.hidden.Peek() || ui.Untrack(s.disabled) || objectChanged {
			st.Close()
		}
		if targetChanged {
			if st.ContextOpen.Peek() {
				st.ContextOpen.Set(false)
			}
			armed := st.core.ArmedID()
			st.core.CancelArmed()
			if armed != "" {
				st.bump()
			}
		}
		if st.Open.Peek() && (!s.button.shown() || s.button.unavailable.Peek()) {
			st.Open.Set(false)
		}
		if !s.contextEnabled() && st.ContextOpen.Peek() {
			st.ContextOpen.Set(false)
		}
		s.syncIntent()
	}
}

func (s *actionSession) unavailable() bool {
	return s.readState() == nil || s.hidden.Get() || s.disabled()
}

func (s *actionSession) state() *ActionMenuState {
	st := s.readState()
	if st != nil {
		st.ensureSignals()
	}
	return st
}

func (s *actionSession) peekState() *ActionMenuState {
	return readers.UntrackValue(s.state)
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

func (s *actionSession) publishOpen(st *ActionMenuState, op, cop bool) {
	s.buttonWasOpen, s.contextWasOpen = op, cop
	if st.Open.Peek() != op {
		st.Open.Set(op)
	}
	if st.ContextOpen.Peek() != cop {
		st.ContextOpen.Set(cop)
	}
}

func (s *actionSession) syncIntent() {
	st := s.peekState()
	if st == nil {
		s.closePopups()
		return
	}
	op, cop := st.Open.Peek(), st.ContextOpen.Peek()
	hasArmed := hasArmedAction(&st.core, readers.UntrackValue(s.actions))
	plan := menucore.ActionFramePlan{
		ShowTrigger:    s.button.shown(),
		ContextEnabled: s.contextEnabled(),
		ButtonWasOpen:  s.buttonWasOpen,
		ContextWasOpen: s.contextWasOpen,
	}
	prevArmed, prevDisp := st.core.ArmedID(), st.core.DispatchedID()
	focusButton := st.core.ReconcileOpen(&op, &cop, plan, hasArmed)
	s.publishOpen(st, op, cop)
	if prevArmed != st.core.ArmedID() || prevDisp != st.core.DispatchedID() {
		st.bump()
	}
	if s.button != nil {
		// Give the new overlay a surviving opener before switching entry points.
		if focusButton {
			s.button.focus()
		}
		s.button.set(op && plan.ShowTrigger && !s.button.unavailable.Peek())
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
