package shortcut

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/shortcutcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// RecorderOptions configures a capture-scoped shortcut recorder. Whenever a
// *Func field is non-nil, it overrides its corresponding static field
// reactively.
type RecorderOptions struct {
	// ValueFunc optionally supplies a reactive chord signal override. Changing
	// the returned signal retires active capture and pending conflicts cleanly.
	ValueFunc func() *ui.Signal[Chord]
	// StateFunc optionally supplies a reactive RecorderState override.
	StateFunc func() *RecorderState
	// BindingID is the caller's stable identifier for this binding.
	BindingID     string
	BindingIDFunc func() string
	// Scope identifies the context or "When" condition in which this binding applies.
	Scope     string
	ScopeFunc func() string
	// Label names the action being configured for accessibility announcements.
	Label     string
	LabelFunc func() string
	// Placeholder overrides the localized unassigned prompt ("Record shortcut").
	Placeholder     string
	PlaceholderFunc func() string
	// RecordingPrompt overrides the localized active capture prompt ("Press keys…").
	RecordingPrompt     string
	RecordingPromptFunc func() string
	Platform            Platform
	PlatformFunc        func() Platform
	Size                theme.ControlSize
	SizeFunc            func() theme.ControlSize
	// Compact sizes the recorder pill to its content for right-aligned settings columns.
	Compact     bool
	CompactFunc func() bool
	// AutoHideActions places secondary clear/reset buttons before a compact trigger and hides
	// the idle clear button until the recorder is hovered or focused, keeping right-aligned keycap columns flush.
	// A Small recorder reserves the hidden clear button's space to keep flexible rows from reflowing on hover.
	AutoHideActions     bool
	AutoHideActionsFunc func() bool
	// HideConflictBanner omits the built-in conflict alert inside Recorder so multi-column
	// settings rows can render ConflictBanner as a full-width row footer.
	HideConflictBanner     bool
	HideConflictBannerFunc func() bool
	// HideActionButtons omits inline reset/clear icon buttons when a caller renders external
	// row actions (such as a second mobile touch row), while preserving Backspace/Delete clearing.
	HideActionButtons     bool
	HideActionButtonsFunc func() bool
	// Disabled prevents starting capture, clearing, or resetting, and cancels active capture.
	Disabled     bool
	DisabledFunc func() bool
	// Clearable enables clearing an assigned shortcut via Backspace, Delete, or the clear button.
	Clearable     bool
	ClearableFunc func() bool
	// HasReset enables a reset button whenever the bound value differs from ResetValue.
	HasReset       bool
	HasResetFunc   func() bool
	ResetValue     Chord
	ResetValueFunc func() Chord
	// AllowSingleKey permits non-function keys without Ctrl, Alt, Shift, or Super.
	// When false (default), bare letters, digits, and punctuation prompt for a modifier while F1–F12 remain allowed.
	AllowSingleKey     bool
	AllowSingleKeyFunc func() bool
	// SuppressReservedWarning disables inline warnings for OS- or browser-intercepted combinations.
	SuppressReservedWarning     bool
	SuppressReservedWarningFunc func() bool
	// ReduceMotion disables the recording indicator pulse animation.
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	// ConflictFunc supplies custom host conflict detection. It is queried when recording,
	// while displaying a pending conflict, and again when confirming it. When ConflictFunc
	// is set, persistent idle conflict badges are driven by ActiveConflicts rather than
	// BindingIndex or Bindings so confirmation and idle indicators obey the same rule.
	ConflictFunc func(candidate Chord, selfID, selfScope string) *Conflict
	// ActiveConflicts supplies persistent overlapping bindings to indicate while the recorder
	// is idle. Hosts using custom ConflictFunc rules pass current conflicts here; when nil and
	// ConflictFunc is nil, Recorder derives active conflicts from BindingIndex or Bindings.
	ActiveConflicts     []Conflict
	ActiveConflictsFunc func() []Conflict
	// BindingIndex supplies a pre-indexed snapshot created by IndexBindings for shared
	// chord-bucketed conflict lookups across lists of recorders when ConflictFunc is nil.
	// It takes precedence over Bindings.
	BindingIndex     *BindingIndex
	BindingIndexFunc func() *BindingIndex
	// Bindings supplies existing bindings for built-in scope-aware conflict checks when
	// ConflictFunc and BindingIndex are nil.
	Bindings     []Binding
	BindingsFunc func() []Binding
	// ScopesOverlap customizes whether two Scope strings can collide when checking Bindings.
	// When nil, global scopes ("", "Always", "always", "global", "*") overlap every scope and identical non-empty scopes overlap.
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

type recorderController struct {
	c     *ui.Context
	outer ui.Element
	o     RecorderOptions

	defaultState   RecorderState
	localMount     recorderMount
	mountedBinding recorderBinding
	mountedValue   *ui.Signal[Chord]
	mountedState   *RecorderState
	duplicateMount bool
	alive          bool
	seenVisible    bool
	hiddenRoute    bool

	bindingGenSig *ui.Signal[uint64]
	stateSig      *ui.Signal[*RecorderState]
	dupSig        *ui.Signal[bool]

	trigger ui.Element
	bar     ui.Element

	winHidden ui.Reader[bool]
	winActive ui.Reader[bool]
	inView    ui.Reader[bool]
	reduced   ui.Reader[bool]
	probe     *disabledProbe
	tokReader ui.Reader[*theme.Tokens]

	readValue            func() *ui.Signal[Chord]
	readState            func() *RecorderState
	readID               func() string
	readScope            func() string
	readLabel            func() string
	readPlaceholder      func() string
	readRecordingPrompt  func() string
	readPlatform         func() Platform
	readSize             func() theme.ControlSize
	readCompact          func() bool
	readAutoHide         func() bool
	readHideBanner       func() bool
	readHideActions      func() bool
	readOwnDis           func() bool
	readClearable        func() bool
	readHasReset         func() bool
	readResetValue       func() Chord
	readAllowSingle      func() bool
	readSuppressReserved func() bool
	readActiveConflicts  func() []Conflict
	readBindingIndex     func() *BindingIndex
	readBindings         func() []Binding
}

func (st *recorderController) liveBinding() recorderBinding {
	state := ui.Untrack(st.readState)
	if state == nil {
		state = &st.defaultState
	}
	return recorderBinding{
		value: ui.Untrack(st.readValue),
		state: state,
		id:    ui.Untrack(st.readID),
		scope: ui.Untrack(st.readScope),
	}
}

func (st *recorderController) bindingMatchesLive() bool {
	return st.liveBinding() == st.mountedBinding
}

func (st *recorderController) isUnavailable() bool {
	return st.duplicateMount || ui.Untrack(st.readOwnDis) || st.probe.Peek() || st.winHidden.Peek() || st.hiddenRoute
}

func (st *recorderController) isInteractive() bool {
	return !st.isUnavailable() && st.winActive.Peek()
}

func (st *recorderController) snapshotLookup() conflictLookup {
	return conflictLookup{
		bindingID:     st.mountedBinding.id,
		scope:         st.mountedBinding.scope,
		conflictFunc:  st.o.ConflictFunc,
		bindingIndex:  st.readBindingIndex,
		bindings:      st.readBindings,
		scopesOverlap: st.o.ScopesOverlap,
	}
}

func (st *recorderController) attachBinding(binding recorderBinding) {
	if st.localMount.gen == 0 {
		st.localMount.gen = 1
	}
	if st.mountedBinding != binding {
		st.localMount.Close()
		st.localMount.recorderBinding = binding
		st.localMount.owner = st
		st.localMount.gen++
		st.mountedBinding = binding
		st.bindingGenSig.Set(st.localMount.gen)
	}

	targetState := binding.state
	targetVal := binding.value
	dup := false
	if targetState.mount == nil {
		targetState.mount = &st.localMount
	} else if targetState.mount != &st.localMount {
		// An accidental second mount cannot mutate the active owner's state,
		// host chord signal, or OnChange callback.
		targetState = &RecorderState{}
		targetVal = nil
		dup = true
	}

	st.mountedState = targetState
	st.mountedValue = targetVal
	st.duplicateMount = dup
	st.stateSig.Set(targetState)
	st.dupSig.Set(dup)
}

func (st *recorderController) applyPendingFocus() {
	if !st.alive || st.duplicateMount || st.mountedState == nil || st.isUnavailable() || !st.winActive.Peek() {
		return
	}
	if !st.trigger.Valid() {
		return
	}
	if st.mountedState.core.TakeFocusTrigger(false) {
		st.trigger.Focus()
	}
}

func (st *recorderController) reconcileFocusAndCapture() {
	if !st.alive || st.duplicateMount {
		return
	}
	state := st.mountedState
	if state == nil {
		return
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
		if state.ownsPending(st.mountedValue, st.mountedBinding.id, st.mountedBinding.scope) {
			state.pendingUI.lookup = st.snapshotLookup()
			state.pendingUI.ownerCtrl = st
			state.pendingUI.ownerCtx = st.c
			state.pendingUI.onChange = st.o.OnChange
			state.refreshPending(st.c)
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

	cur := boundChord(st.mountedValue)
	prevNotice := state.noticePeek()
	state.core.SyncReservedNotice(toCoreChord(cur), toCorePlatform(ui.Untrack(st.readPlatform)), hostEnv(), ui.Untrack(st.readSuppressReserved))
	if state.noticePeek() != prevNotice {
		state.bump()
	}
}

func (st *recorderController) commit(next Chord, reason ChangeReason, conflict *Conflict, focusTrigger bool) {
	if !st.alive || st.duplicateMount || !st.bindingMatchesLive() || !st.isInteractive() || !st.outer.Valid() {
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
		st.mountedBinding.id,
		st.mountedBinding.scope,
		ui.Untrack(st.readPlatform),
		ui.Untrack(st.readSuppressReserved),
		st.o.OnChange,
		next,
		reason,
		conflict,
		focusTrigger,
	)
	if focusTrigger {
		st.applyPendingFocus()
	}
}

// Recorder renders a focusable shortcut recorder control and returns its outer group element.
// Keep value and state in caller-owned storage across frames; a nil state uses
// component-local fallback state scoped to the mounted recorder.
func Recorder(value *ui.Signal[Chord], state *RecorderState, o RecorderOptions) ui.Element {
	c := ui.Current()

	readValue := func() *ui.Signal[Chord] {
		if o.ValueFunc != nil {
			return o.ValueFunc()
		}
		return value
	}
	readState := func() *RecorderState {
		if o.StateFunc != nil {
			return o.StateFunc()
		}
		return state
	}
	readID := func() string {
		if o.BindingIDFunc != nil {
			return o.BindingIDFunc()
		}
		return o.BindingID
	}
	readScope := func() string {
		if o.ScopeFunc != nil {
			return o.ScopeFunc()
		}
		return o.Scope
	}
	readLabel := func() string {
		if o.LabelFunc != nil {
			if l := o.LabelFunc(); l != "" {
				return l
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutLabel", nil)
		}
		if o.Label != "" {
			return o.Label
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutLabel", nil)
	}
	readCompact := func() bool {
		if o.CompactFunc != nil {
			return o.CompactFunc()
		}
		return o.Compact
	}
	readPlaceholder := func() string {
		if o.PlaceholderFunc != nil {
			if p := o.PlaceholderFunc(); p != "" {
				return p
			}
		} else if o.Placeholder != "" {
			return o.Placeholder
		}
		if readCompact() {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutUnassigned", nil)
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutPlaceholder", nil)
	}
	readRecordingPrompt := func() string {
		if o.RecordingPromptFunc != nil {
			if p := o.RecordingPromptFunc(); p != "" {
				return p
			}
		} else if o.RecordingPrompt != "" {
			return o.RecordingPrompt
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutRecording", nil)
	}
	readPlatform := func() Platform {
		if o.PlatformFunc != nil {
			return o.PlatformFunc()
		}
		return o.Platform
	}
	readSize := func() theme.ControlSize {
		if o.SizeFunc != nil {
			return o.SizeFunc()
		}
		return o.Size
	}
	readAutoHide := func() bool {
		if o.AutoHideActionsFunc != nil {
			return o.AutoHideActionsFunc()
		}
		return o.AutoHideActions
	}
	readHideBanner := func() bool {
		if o.HideConflictBannerFunc != nil {
			return o.HideConflictBannerFunc()
		}
		return o.HideConflictBanner
	}
	readHideActions := func() bool {
		if o.HideActionButtonsFunc != nil {
			return o.HideActionButtonsFunc()
		}
		return o.HideActionButtons
	}
	readOwnDis := func() bool {
		if o.DisabledFunc != nil {
			return o.DisabledFunc()
		}
		return o.Disabled
	}
	readClearable := func() bool {
		if o.ClearableFunc != nil {
			return o.ClearableFunc()
		}
		return o.Clearable
	}
	readHasReset := func() bool {
		if o.HasResetFunc != nil {
			return o.HasResetFunc()
		}
		return o.HasReset
	}
	readResetValue := func() Chord {
		if o.ResetValueFunc != nil {
			return o.ResetValueFunc()
		}
		return o.ResetValue
	}
	readAllowSingle := func() bool {
		if o.AllowSingleKeyFunc != nil {
			return o.AllowSingleKeyFunc()
		}
		return o.AllowSingleKey
	}
	readSuppressReserved := func() bool {
		if o.SuppressReservedWarningFunc != nil {
			return o.SuppressReservedWarningFunc()
		}
		return o.SuppressReservedWarning
	}
	readActiveConflicts := func() []Conflict {
		if o.ActiveConflictsFunc != nil {
			return o.ActiveConflictsFunc()
		}
		return o.ActiveConflicts
	}
	readBindingIndex := func() *BindingIndex {
		if o.BindingIndexFunc != nil {
			return o.BindingIndexFunc()
		}
		return o.BindingIndex
	}
	readBindings := func() []Binding {
		if o.BindingsFunc != nil {
			return o.BindingsFunc()
		}
		return o.Bindings
	}

	st := &recorderController{
		c:                    c,
		o:                    o,
		alive:                true,
		bindingGenSig:        ui.NewSignal[uint64](1).OwnedWrite(),
		stateSig:             ui.NewSignal[*RecorderState](nil).OwnedWrite(),
		dupSig:               ui.NewSignal(false).OwnedWrite(),
		winHidden:            c.WindowHidden(),
		winActive:            c.WindowActive(),
		reduced:              mount.LiveReduced(o.ReduceMotion, o.ReduceMotionFunc),
		readValue:            readValue,
		readState:            readState,
		readID:               readID,
		readScope:            readScope,
		readLabel:            readLabel,
		readPlaceholder:      readPlaceholder,
		readRecordingPrompt:  readRecordingPrompt,
		readPlatform:         readPlatform,
		readSize:             readSize,
		readCompact:          readCompact,
		readAutoHide:         readAutoHide,
		readHideBanner:       readHideBanner,
		readHideActions:      readHideActions,
		readOwnDis:           readOwnDis,
		readClearable:        readClearable,
		readHasReset:         readHasReset,
		readResetValue:       readResetValue,
		readAllowSingle:      readAllowSingle,
		readSuppressReserved: readSuppressReserved,
		readActiveConflicts:  readActiveConflicts,
		readBindingIndex:     readBindingIndex,
		readBindings:         readBindings,
	}

	outer := ui.Column().
		Style(
			s.MinWidth(0),
			s.Gap(theme.SpaceInline),
			s.Dynamic(func() s.Attr {
				if !readCompact() {
					return s.Width(s.Fill)
				}
				curState := st.stateSig.Get()
				if !readHideBanner() && curState != nil && curState.HasConflict() {
					return s.Of(s.NoShrink(true), s.MaxWidth(s.Percent(100)))
				}
				return s.NoShrink(true)
			}),
		).
		Role(ui.RoleGroup).
		Label(readLabel)

	st.outer = outer
	st.inView = outer.InView(ui.InViewOptions{})
	st.probe = attachDisabledProbe(outer, false, func(disabled bool) bool {
		return disabled && st.mountedState != nil && (st.mountedState.recordingPeek() || st.mountedState.hasConflictPeek())
	}, func(disabled bool, changed bool) {
		if !st.alive || !changed {
			return
		}
		if disabled {
			st.reconcileFocusAndCapture()
		}
	})
	st.tokReader = st.probe.Tokens()

	st.attachBinding(st.liveBinding())

	ui.OnCleanup(func() {
		st.alive = false
		st.localMount.Close()
	})

	outer.OnKey(st.handleOuterKey)

	renderRecorderView(st)

	// Reconcile immediately after mount in case state.Start() was called before
	// mount; validate post-Frame-1 layout visibility for initially hidden routes.
	st.reconcileFocusAndCapture()
	c.Post(func() {
		if !st.alive || !outer.Valid() {
			return
		}
		b := outer.LayoutBounds()
		if b.W > 0 && b.H > 0 {
			st.seenVisible = true
			st.hiddenRoute = false
			st.reconcileFocusAndCapture()
		} else if st.mountedState != nil && (st.mountedState.recordingPeek() || st.mountedState.hasConflictPeek()) {
			st.hiddenRoute = true
			st.reconcileFocusAndCapture()
		}
	})

	// Watch binding, state, value, visibility, disabled, and conflict-lookup signals.
	type recorderWatchSnap struct {
		binding     recorderBinding
		stateRev    uint64
		chord       Chord
		ownDis      bool
		winHidden   bool
		winActive   bool
		inView      bool
		platform    Platform
		suppressRes bool
		hideBanner  bool
		hasCurrent  bool
		current     shortcutcore.Conflict
	}
	watchInit := false
	readers.WatchSnapshot(func() recorderWatchSnap {
		valSig := readValue()
		rawState := readState()
		effState := rawState
		if effState == nil {
			effState = &st.defaultState
		}
		b := recorderBinding{
			value: valSig,
			state: effState,
			id:    readID(),
			scope: readScope(),
		}
		var rev uint64
		var curConf shortcutcore.Conflict
		var hasConf bool
		if effState != nil {
			rev = effState.ensureRev().Get()
			if st.mountedState == effState && !st.duplicateMount {
				if p, ok := effState.core.Pending(); ok && effState.pendingUI != nil {
					curConf, hasConf = st.snapshotLookup().resolve(fromCoreChord(p.Candidate), true)
				}
			}
		}
		var cur Chord
		if valSig != nil {
			cur = valSig.Get()
		}
		return recorderWatchSnap{
			binding:     b,
			stateRev:    rev,
			chord:       cur,
			ownDis:      readOwnDis(),
			winHidden:   st.winHidden.Get(),
			winActive:   st.winActive.Get(),
			inView:      st.inView.Get(),
			platform:    readPlatform(),
			suppressRes: readSuppressReserved(),
			hideBanner:  readHideBanner(),
			hasCurrent:  hasConf,
			current:     curConf,
		}
	}, func(next, _ recorderWatchSnap) {
		if !st.alive {
			return
		}
		if next.inView {
			st.seenVisible = true
			st.hiddenRoute = false
		} else if st.seenVisible {
			st.hiddenRoute = true
		}
		if !watchInit {
			watchInit = true
			return
		}
		if next.binding != st.mountedBinding {
			st.attachBinding(next.binding)
		}
		st.reconcileFocusAndCapture()
		if !st.duplicateMount && st.mountedState != nil && st.mountedState.hasConflictPeek() && st.mountedState.pendingUI != nil {
			st.mountedState.refreshPendingWith(st.c, next.current, next.hasCurrent)
		}
	})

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

var _ = button.Small // keep button import referenced across split files
