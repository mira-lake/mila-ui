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

func readResetChord(fn func() Chord) Chord {
	if fn == nil {
		return Chord{}
	}
	return fn()
}

func readActiveConflictsSlice(fn func() []Conflict) []Conflict {
	if fn == nil {
		return nil
	}
	return fn()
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

// bindActionGuard detects late disable, non-primary button capture steals, or
// binding-identity changes between primary PointerPress and PointerRelease
// without modifying the element's focus or pointer-capture slots.
func bindActionGuard(el ui.Element, isDisabledNow func() bool, snapshotKey func() string) func() bool {
	if !el.Valid() {
		return readers.False
	}
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	var (
		primaryDown      bool
		releaseFromPtr   bool
		releasePrimaryOK bool
		enabledRelease   bool
		pressSnap        string
	)
	reset := func() {
		releaseFromPtr = false
		releasePrimaryOK = false
		enabledRelease = false
		pressSnap = ""
	}
	obsMounted := mount.ObserveRelease(el, func(ev ui.InputEvent) {
		if !alive || ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			reset()
		case ui.InputPointerUp:
			enabledRelease = !ev.Canceled
		}
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				primaryDown = true
				reset()
				if snapshotKey != nil {
					pressSnap = snapshotKey()
				}
			} else {
				primaryDown = false
			}
		case ui.PointerRelease:
			if ev.Button != 0 {
				primaryDown = false
				return
			}
			wasPrimary := primaryDown
			primaryDown = false
			r := el.LayoutBounds()
			inBounds := ev.X >= 0 && ev.Y >= 0 && ev.X <= r.W && ev.Y <= r.H
			releaseFromPtr = true
			releasePrimaryOK = wasPrimary && inBounds
			c.Post(func() {
				if alive {
					reset()
				}
			})
		case ui.PointerCancel:
			primaryDown = false
			reset()
		}
	})
	el.OnKey(func(ui.KeyEvent) bool {
		reset()
		return false
	})
	return func() bool {
		if releaseFromPtr {
			ok := releasePrimaryOK && (!obsMounted || enabledRelease)
			if ok && snapshotKey != nil && snapshotKey() != pressSnap {
				ok = false
			}
			reset()
			if !ok {
				return true
			}
		}
		return isDisabledNow != nil && isDisabledNow()
	}
}

var disabledLayoutStyle = s.Of(
	s.Position(s.Absolute),
	s.Size(0),
	s.Disabled(s.Width(1)),
)

// observeDisabled mirrors host's effective disabled state (direct or inherited
// from an ancestor) as a reactive reader with polarity true = disabled. It
// converges during layout without touching host's own Disabled binding or Draw
// slot, and treats invalid or disposed hosts as disabled.
func observeDisabled(host ui.Element) ui.Reader[bool] {
	if !host.Valid() {
		return paintutil.EffectiveDisabled(host)
	}
	leaf, ok := paintutil.PassiveLeaf(host, disabledLayoutStyle)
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

	trigger ui.Element
	bar     ui.Element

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
	st.reconcileFocusAndCapture()
}

func (st *recorderController) liveIdentity() (id, scope string) {
	readers.Untrack(func() {
		id = prop.ReadText(st.o.BindingID)
		scope = prop.ReadText(st.o.Scope)
	})
	return id, scope
}

func (st *recorderController) identityKey() string {
	id, scope := st.liveIdentity()
	return id + "\x00" + scope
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

func (st *recorderController) isInteractive() bool {
	return !st.isUnavailable() && st.winActive.Peek()
}

func (st *recorderController) snapshotLookup() conflictLookup {
	return conflictLookup{
		bindingID:     st.boundID,
		scope:         st.boundScope,
		conflictFunc:  st.o.ConflictFunc,
		bindingIndex:  st.o.BindingIndex,
		bindings:      st.o.Bindings,
		scopesOverlap: st.o.ScopesOverlap,
	}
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
		if state.ownsPending(st.mountedValue, st.boundID, st.boundScope) {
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
	state.core.SyncReservedNotice(toCoreChord(cur), toCorePlatform(st.o.Platform), hostEnv(), st.o.SuppressReservedWarning)
	if state.noticePeek() != prevNotice {
		state.bump()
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
		reduced:             motion.Reduced(false),
		readLabel:           readLabel,
		readPlaceholder:     readPlaceholder,
		readRecordingPrompt: readRecordingPrompt,
	}

	targetState := state
	if targetState == nil {
		targetState = &st.defaultState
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
		st.localMount.Close()
	})

	outer.OnKey(func(ev ui.KeyEvent) bool { return st.handleOuterKey(ev) })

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

	// Watch state, value, binding identity, visibility, disabled, and conflict-lookup signals.
	watchInit := false
	var (
		prevState                       *RecorderState
		prevRev                         uint64
		prevChord                       Chord
		prevID, prevScope               string
		prevDis, prevHidden, prevActive bool
		prevInView, prevHasConf         bool
		prevConf                        shortcutcore.Conflict
	)
	ui.Effect(func() {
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

		var curConf shortcutcore.Conflict
		var hasConf bool
		if !st.duplicateMount && curState != nil {
			if p, ok := curState.core.Pending(); ok && curState.pendingUI != nil {
				curConf, hasConf = st.snapshotLookup().resolve(fromCoreChord(p.Candidate), true)
			}
		}
		if !st.alive {
			return
		}
		if watchInit &&
			curState == prevState &&
			rev == prevRev &&
			cur == prevChord &&
			nextID == prevID &&
			nextScope == prevScope &&
			effDis == prevDis &&
			winHid == prevHidden &&
			winAct == prevActive &&
			inV == prevInView &&
			hasConf == prevHasConf &&
			curConf == prevConf {
			return
		}
		prevState = curState
		prevRev = rev
		prevChord = cur
		prevID = nextID
		prevScope = nextScope
		prevDis = effDis
		prevHidden = winHid
		prevActive = winAct
		prevInView = inV
		prevHasConf = hasConf
		prevConf = curConf

		if inV {
			st.seenVisible = true
			st.hiddenRoute = false
		} else if st.seenVisible {
			st.hiddenRoute = true
		}
		if !watchInit {
			watchInit = true
			return
		}
		if nextID != st.boundID || nextScope != st.boundScope {
			st.boundID = nextID
			st.boundScope = nextScope
			if !st.duplicateMount && curState != nil && (curState.recordingPeek() || curState.hasConflictPeek()) {
				curState.Cancel()
			}
		}
		st.reconcileFocusAndCapture()
		if !st.duplicateMount && curState != nil && curState.hasConflictPeek() && curState.pendingUI != nil {
			curState.refreshPendingWith(st.c, curConf, hasConf)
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
