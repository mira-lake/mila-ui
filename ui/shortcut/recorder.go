package shortcut

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/shortcutcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// RecorderOptions configures a capture-scoped shortcut recorder. Disable the
// control by chaining Element.Disabled on the returned element or an ancestor
// container, and configure reduced motion via theme.WithReducedMotion or
// motion.Adopt.
type RecorderOptions struct {
	// BindingID is the caller's stable identifier for this binding.
	BindingID prop.Text
	// Scope identifies the context or "When" condition in which this binding applies.
	Scope prop.Text
	// Label names the action being configured for accessibility announcements.
	Label prop.Text
	// Placeholder overrides the localized unassigned prompt ("Record shortcut").
	Placeholder prop.Text
	// RecordingPrompt overrides the localized active capture prompt ("Press keys…").
	RecordingPrompt prop.Text
	// Platform selects modifier glyphs, keycap order, and spoken key names.
	Platform Platform
	// Size selects the recorder height and typography scale.
	Size theme.ControlSize
	// Compact sizes the recorder pill to its content for right-aligned settings columns.
	Compact bool
	// AutoHideActions places secondary clear/reset buttons before a compact trigger and hides
	// the idle clear button until the recorder is hovered or focused, keeping right-aligned keycap columns flush.
	// A Small recorder reserves the hidden clear button's space to keep flexible rows from reflowing on hover.
	AutoHideActions bool
	// HideConflictBanner omits the built-in conflict alert inside Recorder so multi-column
	// settings rows can render ConflictBanner as a full-width row footer.
	HideConflictBanner bool
	// HideActionButtons omits inline reset/clear icon buttons when a caller renders external
	// row actions (such as a second mobile touch row), while preserving Backspace/Delete clearing.
	HideActionButtons bool
	// Clearable enables clearing an assigned shortcut via Backspace, Delete, or the clear button.
	Clearable bool
	// HasReset enables a reset button whenever the bound value differs from ResetValue.
	HasReset prop.Bool
	// ResetValue returns the default chord restored by the reset button (nil = zero Chord).
	ResetValue func() Chord
	// AllowSingleKey permits non-function keys without Ctrl, Alt, Shift, or Super.
	// When false (default), bare letters, digits, and punctuation prompt for a modifier while F1–F12 remain allowed.
	AllowSingleKey bool
	// SuppressReservedWarning disables inline warnings for OS- or browser-intercepted combinations.
	SuppressReservedWarning bool
	// ConflictFunc supplies custom host conflict detection. It is queried when recording,
	// while displaying a pending conflict, and again when confirming it. When ConflictFunc
	// is set, persistent idle conflict badges are driven by ActiveConflicts rather than
	// BindingIndex or Bindings so confirmation and idle indicators obey the same rule.
	// The host must ensure all data used by this synchronous callback is ready.
	ConflictFunc func(candidate Chord, selfID, selfScope string) *Conflict
	// ActiveConflicts supplies persistent overlapping bindings to indicate while the recorder
	// is idle. Hosts using custom ConflictFunc rules pass current conflicts here; when nil and
	// ConflictFunc is nil, Recorder derives active conflicts from BindingIndex or Bindings.
	ActiveConflicts func() []Conflict
	// BindingIndex supplies a pre-indexed snapshot created by IndexBindings for shared
	// chord-bucketed conflict lookups across lists of recorders when ConflictFunc is nil.
	// It takes precedence over Bindings.
	BindingIndex func() *BindingIndex
	// Bindings supplies existing bindings for built-in scope-aware conflict checks when
	// ConflictFunc and BindingIndex are nil.
	Bindings func() []Binding
	// ScopesOverlap customizes whether two Scope strings can collide when checking Bindings.
	// When nil, ScopesCollide applies.
	ScopesOverlap func(scopeA, scopeB string) bool
	// OnChange runs after a shortcut is recorded, confirmed over a conflict, cleared, or reset.
	OnChange func(ChangeDetail)
}

func boundChord(value *ui.Signal[Chord]) Chord {
	if value == nil {
		return Chord{}
	}
	return value.Peek().Normalized()
}

func boundChordTracked(value *ui.Signal[Chord]) Chord {
	if value == nil {
		return Chord{}
	}
	return value.Get().Normalized()
}

func readResetChord(fn func() Chord) Chord {
	if fn == nil {
		return Chord{}
	}
	return fn()
}

// Keep the subscription from a tracked binding read. Let MyGo distinguish
// an unavailable async source from a host panic without reading it twice.
func ignoreUnavailableBindings() {
	if r := recover(); r != nil {
		readers.Untrack(func() { ui.IsPending(func() { panic(r) }) })
	}
}

func readBindingIndexPtr(fn func() *BindingIndex) *BindingIndex {
	if fn == nil {
		return nil
	}
	return fn()
}

func readBindingsSlice(fn func() []Binding) []Binding {
	if fn == nil {
		return nil
	}
	return fn()
}

func commitRecorderChange(
	c *ui.Context,
	value *ui.Signal[Chord],
	state *RecorderState,
	bindingID, scope string,
	platform Platform,
	suppressReserved bool,
	onChange func(ChangeDetail),
	next Chord,
	reason ChangeReason,
	conflict *Conflict,
	focusTrigger bool,
	ownerCtrl *recorderController,
) {
	prev := boundChord(value)
	res := state.core.Commit(
		toCoreChord(prev),
		toCoreChord(next),
		toCoreChangeReason(reason),
		toCorePlatform(platform),
		hostEnv(),
		suppressReserved,
		focusTrigger,
	)
	state.pendingUI = nil
	committed := fromCoreChord(res.Current)
	if value != nil {
		value.Set(committed)
	}
	state.bump()
	if c != nil {
		if committed.IsZero() {
			c.Announce(i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutCleared", nil))
		} else {
			c.Announce(i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutRecordedAnnounce", map[string]any{"shortcut": committed.Spoken(platform)}))
		}
	}
	if focusTrigger && ownerCtrl != nil {
		ownerCtrl.applyPendingFocus()
	}
	if onChange != nil && res.Notify {
		onChange(ChangeDetail{
			ID:       bindingID,
			Scope:    scope,
			Previous: fromCoreChord(res.Previous),
			Current:  committed,
			Reason:   reason,
			Conflict: conflict,
		})
	}
}

type actionSnapshot struct {
	id, scope    string
	generation   uint64
	value, reset Chord
}

// bindActionGuard detects late disable, non-primary button capture steals, or
// binding-identity changes across primary pointer or Space press-to-release
// without modifying the element's focus or pointer-capture slots.
func bindActionGuard(el ui.Element, isDisabledNow func() bool, snapshotKey func() actionSnapshot) func() bool {
	if !el.Valid() {
		return readers.False
	}
	capture := func() func() bool {
		disAtPress := isDisabledNow != nil && isDisabledNow()
		var pressSnap actionSnapshot
		if snapshotKey != nil {
			pressSnap = snapshotKey()
		}
		return func() bool {
			if disAtPress || (isDisabledNow != nil && isDisabledNow()) {
				return false
			}
			return snapshotKey == nil || snapshotKey() == pressSnap
		}
	}
	blocked := mount.GuardTargetRelease(el, capture)
	return func() bool {
		if blocked() {
			return true
		}
		return isDisabledNow != nil && isDisabledNow()
	}
}

// observeDisabled mirrors host's effective disabled state (direct or inherited
// from an ancestor) as a reactive reader with polarity true = disabled. It
// converges during layout without touching host's own Disabled binding or Draw
// slot, and treats invalid or disposed hosts as disabled.
func observeDisabled(host ui.Element) ui.Reader[bool] {
	if !host.Valid() {
		return paintutil.EffectiveDisabled(host)
	}
	leaf, ok := paintutil.PassiveLeaf(host, paintutil.WatchDisabledStyle)
	if !ok {
		return paintutil.EffectiveDisabled(host)
	}
	alive := mount.Alive()
	size := leaf.Size()
	return readers.Pair[bool]{
		Read: func() bool {
			sz := size.Get()
			return !*alive || !host.Valid() || !leaf.Valid() || sz.Width > 0
		},
		Sample: func() bool {
			return !*alive || !host.Valid() || !leaf.Valid() || size.Peek().Width > 0
		},
	}
}

type recorderController struct {
	c     *ui.Context
	outer ui.Element
	o     RecorderOptions

	defaultState   RecorderState
	localMount     recorderMount
	displayValue   *ui.Signal[Chord]
	mountedValue   *ui.Signal[Chord]
	mountedState   *RecorderState
	boundID        string
	boundScope     string
	duplicateMount bool
	dupSig         *ui.Signal[bool]
	stateSig       *ui.Signal[*RecorderState]
	alive          bool
	seenVisible    bool
	hiddenRoute    bool

	trigger     ui.Element
	identityGen uint64
	handledKey  ui.Key

	winHidden   ui.Reader[bool]
	winActive   ui.Reader[bool]
	inView      ui.Reader[bool]
	reduced     ui.Reader[bool]
	effDisabled ui.Reader[bool]
	disProbe    ui.Element
	tokReader   ui.Reader[*theme.Tokens]

	readLabel           func() string
	readPlaceholder     func() string
	readRecordingPrompt func() string
}

func (st *recorderController) promoteOwner(s *RecorderState) {
	if !st.alive || s == nil || s.mount != nil {
		return
	}
	st.localMount = recorderMount{state: s, owner: st}
	s.mount = &st.localMount
	st.mountedState = s
	st.mountedValue = st.displayValue
	st.duplicateMount = false
	st.stateSig.Set(s)
	st.dupSig.Set(false)
	st.reconcileFocusAndCapture(nil)
}

func (st *recorderController) liveIdentity() (id, scope string) {
	readers.Untrack(func() {
		id = prop.ReadText(st.o.BindingID)
		scope = prop.ReadText(st.o.Scope)
	})
	return id, scope
}

func (st *recorderController) identityKey() actionSnapshot {
	id, scope := st.liveIdentity()
	return actionSnapshot{id: id, scope: scope, generation: st.identityGen, value: boundChord(st.mountedValue)}
}

func (st *recorderController) identityMatchesLive() bool {
	id, scope := st.liveIdentity()
	return id == st.boundID && scope == st.boundScope
}

func (st *recorderController) isDisabledNow() bool {
	return st.duplicateMount || paintutil.DisabledNow(st.outer, st.disProbe)
}

func (st *recorderController) isUnavailable() bool {
	return st.isDisabledNow() || st.winHidden.Peek() || st.hiddenRoute
}

func (st *recorderController) isPaintUnavailable(p *ui.Painter) bool {
	return st.duplicateMount || p.Disabled() || st.winHidden.Peek() || st.hiddenRoute
}

func (st *recorderController) isInteractive() bool {
	return !st.isUnavailable() && st.winActive.Peek()
}

func (st *recorderController) settleResetSignals() {
	// Flush batched signal writes from host callbacks via mount.FocusedEnabled
	// before re-evaluating ownership, identity, interactivity, and validity.
	_ = mount.FocusedEnabled(st.trigger, nil)
}

func (st *recorderController) resetFocusKept(reset shortcutcore.RowReset, inOverlay, wasTriggerFocused bool) bool {
	if !inOverlay && st.c.FocusInOverlay() {
		return false
	}
	triggerFocused := st.trigger.Valid() && ui.Untrack(st.trigger.Focused)
	if wasTriggerFocused && !triggerFocused {
		return false
	}
	if reset.FocusKept != nil && !ui.Untrack(reset.FocusKept) && !triggerFocused {
		return false
	}
	return true
}

func (st *recorderController) canApplyReset(state *RecorderState, reset shortcutcore.RowReset, identity, startGen uint64, settle bool) bool {
	if st == nil {
		return false
	}
	if settle {
		st.settleResetSignals()
	}
	return st.alive && !st.duplicateMount && st.mountedState == state &&
		state.mount != nil && state.mount.owner == st &&
		st.outer.Valid() && st.trigger.Valid() &&
		st.identityGen == identity && state.generation == startGen &&
		st.isInteractive() && st.identityMatchesLive() &&
		(reset.Valid == nil || ui.Untrack(reset.Valid))
}

func (st *recorderController) applyReset(state *RecorderState, reset shortcutcore.RowReset) {
	identity, startGen := st.identityGen, state.generation
	inOverlay := st.c.FocusInOverlay()
	wasFocused := st.trigger.Valid() && ui.Untrack(st.trigger.Focused)
	if !st.canApplyReset(state, reset, identity, startGen, false) {
		return
	}
	candidate := readResetChord(st.o.ResetValue)
	if !st.canApplyReset(state, reset, identity, startGen, true) || !st.resetFocusKept(reset, inOverlay, wasFocused) {
		return
	}
	lookup := st.snapshotLookup()
	lookup.scope = reset.Scope
	conflict, found, ready := lookup.resolveNow(candidate)
	if !ready || !st.canApplyReset(state, reset, identity, startGen, true) || !st.resetFocusKept(reset, inOverlay, wasFocused) {
		return
	}
	st.trigger.Focus()
	if !mount.FocusedEnabled(st.trigger, nil) || !st.canApplyReset(state, reset, identity, startGen, false) {
		return
	}
	if !found {
		reset.Confirm(conflict, found)
		return
	}
	st.showConflict(lookup, boundChord(st.mountedValue), candidate, conflict, &reset)
}

func (st *recorderController) snapshotLookup() conflictLookup {
	scope := st.boundScope
	if p := st.mountedState.pendingUI; p != nil && p.reset != nil {
		scope = p.lookup.scope
	}
	return conflictLookup{
		bindingID:     st.boundID,
		scope:         scope,
		conflictFunc:  st.o.ConflictFunc,
		bindingIndex:  st.o.BindingIndex,
		bindings:      st.o.Bindings,
		scopesOverlap: st.o.ScopesOverlap,
	}
}

func (st *recorderController) applyPendingFocus() {
	if !st.alive || st.duplicateMount || st.mountedState == nil {
		return
	}
	if st.isUnavailable() || !st.winActive.Peek() || !st.trigger.Valid() {
		st.mountedState.core.TakeFocusTrigger(false)
		return
	}
	if st.mountedState.core.TakeFocusTrigger(false) {
		st.trigger.Focus()
	}
}

func (st *recorderController) reconcileFocusAndCapture(sample *conflictSample) {
	if !st.alive || st.duplicateMount {
		return
	}
	state := st.mountedState
	if state == nil {
		return
	}
	cur := boundChord(st.mountedValue)
	prevNotice := state.noticePeek()
	state.core.SyncReservedNotice(toCoreChord(cur), toCorePlatform(st.o.Platform), hostEnv(), st.o.SuppressReservedWarning)
	if state.noticePeek() != prevNotice {
		state.refresh()
	}
	unavailable := st.isUnavailable()
	interactive := !unavailable && st.winActive.Peek()

	if unavailable || (state.recordingPeek() && !interactive) || (state.hasConflictPeek() && !interactive && !state.hasActivePeerWindow(st.c)) {
		if state.recordingPeek() || state.hasConflictPeek() {
			state.Cancel()
		} else {
			// Clear any pending focus request queued while unavailable so later
			// re-enable never steals focus.
			state.core.Cancel()
		}
		return
	}

	if state.hasConflictPeek() {
		if state.ownsPending(st.mountedValue, st.boundID, st.boundScope) {
			state.pendingUI.lookup = st.snapshotLookup()
			state.pendingUI.ownerCtrl = st
			state.pendingUI.ownerCtx = st.c
			state.pendingUI.onChange = st.o.OnChange
			if sample == nil {
				state.refreshPending(st.c)
			} else {
				state.applySample(st.c, *sample)
			}
		} else {
			state.Cancel()
		}
	}

	if state.recordingPeek() && st.trigger.Valid() {
		focused := ui.Untrack(st.trigger.Focused)
		_, reqFocus := state.core.SyncRecordingFocus(focused, false, false)
		if reqFocus || state.core.TakeFocusTrigger(false) {
			st.trigger.Focus()
			// If Focus() did not take (e.g. an ancestor is Hidden or Disabled
			// before paint), cancel capture cleanly without leaving stale state.
			if !ui.Untrack(st.trigger.Focused) {
				state.Cancel()
				return
			}
		}
	} else {
		st.applyPendingFocus()
	}
}

func (st *recorderController) commit(next Chord, reason ChangeReason, conflict *Conflict, focusTrigger bool) {
	if !st.alive || st.duplicateMount || !st.identityMatchesLive() || !st.isInteractive() || !st.outer.Valid() {
		return
	}
	state := st.mountedState
	if state == nil {
		return
	}
	commitRecorderChange(
		st.c,
		st.mountedValue,
		state,
		st.boundID,
		st.boundScope,
		st.o.Platform,
		st.o.SuppressReservedWarning,
		st.o.OnChange,
		next,
		reason,
		conflict,
		focusTrigger,
		st,
	)
}

// Recorder renders a focusable shortcut recorder control and returns its outer group element.
// Recorder uses OnKey and OnPressOutside on the returned element for capture.
// Keep value and state in caller-owned storage across frames; a nil state uses
// component-local fallback state scoped to the mounted recorder.
func Recorder(value *ui.Signal[Chord], state *RecorderState, o RecorderOptions) ui.Element {
	c := ui.Current()

	readLabel := func() string {
		if label := prop.ReadText(o.Label); label != "" {
			return label
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutLabel", nil)
	}
	readPlaceholder := func() string {
		if text := prop.ReadText(o.Placeholder); text != "" {
			return text
		}
		if o.Compact {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutUnassigned", nil)
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutPlaceholder", nil)
	}
	readRecordingPrompt := func() string {
		if prompt := prop.ReadText(o.RecordingPrompt); prompt != "" {
			return prompt
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutRecording", nil)
	}

	st := &recorderController{
		c:                   c,
		o:                   o,
		displayValue:        value,
		dupSig:              ui.NewSignal(false).OwnedWrite(),
		stateSig:            ui.NewSignal[*RecorderState](nil).OwnedWrite(),
		alive:               true,
		winHidden:           c.WindowHidden(),
		winActive:           c.WindowActive(),
		reduced:             motion.Reduced(),
		readLabel:           readLabel,
		readPlaceholder:     readPlaceholder,
		readRecordingPrompt: readRecordingPrompt,
	}

	targetState := state
	if targetState == nil {
		targetState = &st.defaultState
	}
	if panel := shortcutcore.PanelFor(targetState); panel.Enabled {
		panel.RequestReset = func(reset shortcutcore.RowReset) { targetState.requestReset(reset) }
	}
	st.boundID, st.boundScope = st.liveIdentity()
	if targetState.mount == nil {
		st.localMount = recorderMount{state: targetState, owner: st}
		targetState.mount = &st.localMount
		st.mountedState = targetState
		st.mountedValue = value
		st.stateSig.Set(targetState)
	} else {
		// An accidental second mount cannot mutate the active owner's state,
		// host chord signal, or OnChange callback. If the previous owner is
		// being replaced synchronously in the same flush (for example via
		// ui.DynamicOn), its cleanup hands ownership over cleanly.
		privateState := &RecorderState{}
		st.mountedState = privateState
		st.mountedValue = nil
		st.duplicateMount = true
		st.stateSig.Set(privateState)
		st.dupSig.Set(true)
		if targetState.handoff == nil {
			targetState.handoff = st
			c.Post(func() {
				if targetState.handoff == st {
					targetState.handoff = nil
				}
			})
		}
	}

	outerStyle := s.Width(s.Fill)
	if o.Compact {
		if o.HideConflictBanner {
			outerStyle = s.NoShrink(true)
		} else {
			outerStyle = s.Dynamic(func() s.Attr {
				cur := st.stateSig.Get()
				if cur != nil && cur.HasConflict() {
					return s.Of(s.NoShrink(true), s.MaxWidth(s.Percent(100)))
				}
				return s.NoShrink(true)
			})
		}
	}

	outer := ui.Column().
		Style(
			s.MinWidth(0),
			s.Gap(theme.SpaceInline),
			outerStyle,
		).
		Role(ui.RoleGroup).
		Label(readLabel)

	st.outer = outer
	st.inView = outer.InView(ui.InViewOptions{})
	st.tokReader = paintutil.ObserveTheme(outer)
	st.effDisabled = observeDisabled(outer)
	st.disProbe = paintutil.DisabledProbe(outer)

	ui.OnCleanup(func() {
		st.alive = false
		if targetState.handoff == st {
			targetState.handoff = nil
		}
		st.localMount.detach()
		if panel := shortcutcore.PanelFor(targetState); panel.Trigger == st.trigger {
			panel.Trigger = ui.Element{}
			if next := targetState.mount; next != nil {
				panel.Trigger = next.owner.trigger
			}
		}
	})

	outer.OnKey(func(ev ui.KeyEvent) bool { return st.handleOuterKey(ev) })

	renderRecorderView(st)
	if panel := shortcutcore.PanelFor(targetState); panel.Enabled && !st.duplicateMount {
		panel.Trigger = st.trigger
	}

	// Reconcile immediately after mount in case state.Start() was called before
	// mount; validate post-Frame-1 layout visibility for initially hidden routes.
	st.reconcileFocusAndCapture(nil)
	c.Post(func() {
		if !st.alive || !outer.Valid() {
			return
		}
		b := outer.LayoutBounds()
		if b.W > 0 && b.H > 0 {
			st.seenVisible = true
			st.hiddenRoute = false
			st.reconcileFocusAndCapture(nil)
		} else if st.mountedState != nil && (st.mountedState.recordingPeek() || st.mountedState.hasConflictPeek()) {
			st.hiddenRoute = true
			st.reconcileFocusAndCapture(nil)
		}
	})

	// Watch state, value, binding identity, visibility, disabled, and conflict-lookup signals.
	type recorderSnap struct {
		state                    *RecorderState
		rev                      uint64
		chord                    Chord
		id, scope                string
		dis, hidden, active, inV bool
		sample                   conflictSample
	}
	mounted := false
	readers.WatchAny(func() any {
		curState := st.stateSig.Get()
		var rev uint64
		if curState != nil {
			rev = curState.ensureRev().Get()
		}
		var cur Chord
		if st.mountedValue != nil {
			cur = st.mountedValue.Get()
		}
		nextID := prop.ReadText(o.BindingID)
		nextScope := prop.ReadText(o.Scope)
		effDis := st.effDisabled.Get()
		winHid := st.winHidden.Get()
		winAct := st.winActive.Get()
		inV := st.inView.Get()

		var sample conflictSample
		if !st.duplicateMount && curState != nil && nextID == st.boundID && nextScope == st.boundScope {
			sample = curState.sampleConflict(st.snapshotLookup())
		}
		return recorderSnap{
			state:  curState,
			rev:    rev,
			chord:  cur,
			id:     nextID,
			scope:  nextScope,
			dis:    effDis,
			hidden: winHid,
			active: winAct,
			inV:    inV,
			sample: sample,
		}
	}, func(nextRaw, _ any) {
		if !st.alive {
			return
		}
		next := nextRaw.(recorderSnap)
		if next.inV {
			st.seenVisible = true
			st.hiddenRoute = false
		} else if st.seenVisible {
			st.hiddenRoute = true
		}
		identityChanged := next.id != st.boundID || next.scope != st.boundScope
		// A pending global scope may resolve to the seed after Start.
		if !mounted && !identityChanged {
			return
		}
		if identityChanged {
			st.identityGen++
			st.boundID = next.id
			st.boundScope = next.scope
			if !st.duplicateMount && next.state != nil && (next.state.recordingPeek() || next.state.hasConflictPeek()) {
				next.state.Cancel()
			}
		}
		if next.state == st.mountedState {
			st.reconcileFocusAndCapture(&next.sample)
		}
	})
	mounted = true

	// Clear pending conflict when focus leaves the recorder and its same-window
	// conflict banners to an unrelated control.
	outerFocusInit := false
	ui.Watch(outer.FocusWithin, func(in, prev bool) {
		if !st.alive {
			return
		}
		if !outerFocusInit {
			outerFocusInit = true
			return
		}
		if prev && !in && !st.duplicateMount && st.mountedState != nil && st.mountedState.hasConflictPeek() {
			pui := st.mountedState.pendingUI
			if pui != nil && !pui.replacingFocus && !st.mountedState.inConfirmationFlow(st.c) {
				st.mountedState.Cancel()
			}
		}
	})

	// Clear Escape repeat suppression once the Escape key releases.
	escDown := false
	ui.Watch(func() bool {
		return c.KeyDown(ui.KeyEscape)
	}, func(down, _ bool) {
		if !st.alive || down == escDown {
			return
		}
		escDown = down
		if !down && st.mountedState != nil && st.mountedState.core.EscapeHeld() {
			st.mountedState.core.UpdateEscapeHeld(false)
		}
	})

	return outer
}
