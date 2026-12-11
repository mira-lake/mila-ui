package floatingpanelcore

const (
	defaultMinLines = 3
	defaultMaxLines = 6
)

// TextSpecInput provides the raw caller options used to normalize a text
// panel's accessible label, default button localization keys, and line limits.
type TextSpecInput struct {
	Title       string
	Label       string
	SubmitLabel string
	CancelLabel string
	Multiline   bool
	MinLines    int
	MaxLines    int
}

// TextSpec holds the normalized text panel label, fallback localization keys,
// and clamped multiline row bounds.
type TextSpec struct {
	Label           string
	SubmitLabel     string
	SubmitLocaleKey string
	CancelLabel     string
	CancelLocaleKey string
	MinLines        int
	MaxLines        int
}

// ResolveTextSpec normalizes text panel label fallbacks, default button
// localization keys, and multiline min/max line bounds.
func ResolveTextSpec(in TextSpecInput) TextSpec {
	label := in.Label
	if label == "" {
		label = in.Title
	}
	submitKey := ""
	if in.SubmitLabel == "" {
		if in.Multiline {
			submitKey = "floatingPanelSubmit"
		} else {
			submitKey = "floatingPanelSave"
		}
	}
	cancelKey := ""
	if in.CancelLabel == "" {
		if in.Multiline {
			cancelKey = "floatingPanelBack"
		} else {
			cancelKey = "floatingPanelCancel"
		}
	}
	minLines := in.MinLines
	if minLines <= 0 {
		minLines = defaultMinLines
	}
	maxLines := in.MaxLines
	if maxLines < minLines {
		maxLines = max(defaultMaxLines, minLines)
	}
	return TextSpec{
		Label:           label,
		SubmitLabel:     in.SubmitLabel,
		SubmitLocaleKey: submitKey,
		CancelLabel:     in.CancelLabel,
		CancelLocaleKey: cancelKey,
		MinLines:        minLines,
		MaxLines:        maxLines,
	}
}

// ShowShiftedPlaceholder reports whether the text editor should replace the
// native placeholder with the shifted overlay placeholder.
func ShowShiftedPlaceholder(placeholder, draft string, composing, focused, busy bool) bool {
	return placeholder != "" && draft == "" && !composing && focused && !busy
}

// TextKeyKind identifies the confirmation and dismissal keys handled by a text
// panel editor.
type TextKeyKind uint8

const (
	// TextKeyOther represents any key not intercepted by the text panel.
	TextKeyOther TextKeyKind = iota
	// TextKeyEnter represents Enter or Return.
	TextKeyEnter
	// TextKeyEscape represents Escape.
	TextKeyEscape
)

// TextKeyInput describes one editor key event together with live session,
// composition, and busy state.
type TextKeyInput struct {
	Kind           TextKeyKind
	HasSubmitMod   bool
	HasAnyMod      bool
	Multiline      bool
	Busy           bool
	SessionCurrent bool
	Composing      bool
}

// TextKeyAction specifies the side effect that the UI shell should execute for
// a text editor key event.
type TextKeyAction uint8

const (
	// TextKeyNone performs no side effect.
	TextKeyNone TextKeyAction = iota
	// TextKeyClose dismisses the open text panel.
	TextKeyClose
	// TextKeyConfirm confirms the live draft text.
	TextKeyConfirm
)

// TextKeyDecision reports both the action to execute and whether the key event
// should be consumed by the editor callback.
type TextKeyDecision struct {
	Action   TextKeyAction
	Consumed bool
}

// EvaluateTextKey routes Enter and Escape inside a text panel editor while
// respecting IME composition, multiline submit chords, busy gating, and live
// session identity.
func EvaluateTextKey(in TextKeyInput) TextKeyDecision {
	if in.Kind != TextKeyEnter && in.Kind != TextKeyEscape {
		return TextKeyDecision{}
	}
	if !in.SessionCurrent || in.Composing {
		return TextKeyDecision{Consumed: true}
	}
	if in.Kind == TextKeyEscape {
		return TextKeyDecision{Action: TextKeyClose, Consumed: true}
	}
	submit := (!in.Multiline && !in.HasAnyMod) || (in.Multiline && in.HasSubmitMod)
	if submit && !in.Busy {
		return TextKeyDecision{Action: TextKeyConfirm, Consumed: true}
	}
	return TextKeyDecision{Consumed: submit}
}

// ActionKind identifies a deferred text-panel footer or header action.
type ActionKind uint8

const (
	// ActionNone represents no queued action.
	ActionNone ActionKind = iota
	// ActionCancel requests closing the text panel without confirmation.
	ActionCancel
	// ActionSubmit requests confirming the current text draft.
	ActionSubmit
)

// ActionStage tracks the three-frame delivery pipeline that ensures deferred
// actions observe committed layout and execute outside paint.
type ActionStage uint8

const (
	// StageQueued waits for the release frame's layout to commit before arming.
	StageQueued ActionStage = iota
	// StageArmed verifies route and anchor availability after layout commits in
	// the delivery frame before scheduling post-build execution.
	StageArmed
	// StageReady schedules post-build host confirmation or dismissal.
	StageReady
)

// PendingAction stores a deferred action kind, delivery stage, owning session
// identity, and optional key-captured draft text inside the keyed editor's
// local state so a replaced draft, closed session, or hidden window discards
// it automatically.
type PendingAction struct {
	kind       ActionKind
	stage      ActionStage
	generation uint64
	epoch      uint64
	value      string
	hasValue   bool
}

// Queue records a pending cancel or submit action when no action is already
// queued and the session is still live. Submit requests are ignored while busy.
func (p *PendingAction) Queue(kind ActionKind, generation, epoch uint64, sessionCurrent, busy bool) bool {
	if p == nil || p.kind != ActionNone || !sessionCurrent {
		return false
	}
	if kind == ActionNone || (kind == ActionSubmit && busy) {
		return false
	}
	*p = PendingAction{
		kind:       kind,
		stage:      StageQueued,
		generation: generation,
		epoch:      epoch,
	}
	return true
}

// QueueSubmitText records a keyboard-initiated submit action together with the
// editor text observed at key delivery and the owning session identity so the
// subsequent build can synchronize live host source and options before
// confirmation runs.
func (p *PendingAction) QueueSubmitText(value string, generation, epoch uint64, sessionCurrent, busy bool) bool {
	if p == nil || p.kind != ActionNone || !sessionCurrent || busy {
		return false
	}
	*p = PendingAction{
		kind:       ActionSubmit,
		stage:      StageQueued,
		generation: generation,
		epoch:      epoch,
		value:      value,
		hasValue:   true,
	}
	return true
}

// PrepareDispatch validates a pending action during build against live busy
// state and session identity, clearing stale or busy-blocked submits, and
// reports the active stage.
func (p *PendingAction) PrepareDispatch(busy bool, generation, epoch uint64) (ActionStage, bool) {
	if p == nil || p.kind == ActionNone {
		return StageQueued, false
	}
	if p.generation != generation || p.epoch != epoch || (busy && p.kind == ActionSubmit) {
		*p = PendingAction{}
		return StageQueued, false
	}
	return p.stage, true
}

// AdvanceQueuedPaint advances a queued action to StageArmed after the release
// frame commits layout, because an ancestor can still be hidden after TextPanel
// returns in that build pass.
func (p *PendingAction) AdvanceQueuedPaint() bool {
	if p == nil || p.kind == ActionNone || p.stage != StageQueued {
		return false
	}
	p.stage = StageArmed
	return true
}

// AdvanceArmedPaint re-validates session, route, and anchor availability after
// layout commits in the delivery frame, either advancing to StageReady so host
// confirmation runs outside paint or discarding the pending action.
func (p *PendingAction) AdvanceArmedPaint(sessionCurrent, hostAvailable, anchorAvailable bool) bool {
	if p == nil || p.kind == ActionNone || p.stage != StageArmed {
		return false
	}
	if !sessionCurrent || !hostAvailable || !anchorAvailable {
		*p = PendingAction{}
		return true
	}
	p.stage = StageReady
	return true
}

// TakeReady consumes a StageReady action in the post-build phase after
// re-validating live session identity, route, anchor-loss, anchor, and busy
// state.
func (p *PendingAction) TakeReady(generation, epoch uint64, sessionCurrent, hostAvailable, anchorLost, anchorAvailable, busy bool) (kind ActionKind, value string, hasValue bool, ok bool) {
	if p == nil || p.kind == ActionNone || p.stage != StageReady {
		return ActionNone, "", false, false
	}
	saved := *p
	*p = PendingAction{}
	if !sessionCurrent || !hostAvailable || anchorLost || !anchorAvailable {
		return ActionNone, "", false, false
	}
	if saved.generation != generation || saved.epoch != epoch {
		return ActionNone, "", false, false
	}
	if busy && saved.kind == ActionSubmit {
		return ActionNone, "", false, false
	}
	return saved.kind, saved.value, saved.hasValue, true
}

// PrepareConfirm records value into the state's draft and determines whether
// the host OnConfirm callback should run. When invoke is false, the panel has
// already closed.
func (s *State) PrepareConfirm(source Source, value string, hasOnConfirm, confirmUnchanged bool) (change Change, invoke bool) {
	s.Draft = value
	if !hasOnConfirm {
		s.Close()
		return Change{}, false
	}
	if confirmUnchanged || value != source.Value {
		return Change{ID: source.ID, Revision: source.Revision, Value: value}, true
	}
	s.errorText = ""
	s.Close()
	return Change{}, false
}

// FinishConfirm applies the host OnConfirm result if the panel is still in the
// same open generation and draft epoch. A non-nil err keeps the panel open,
// stores err.Error(), and refocuses the input; a nil err clears stale errors
// and closes the panel.
func (s *State) FinishConfirm(generation, epoch uint64, err error) bool {
	if !s.MatchesSession(generation, epoch) {
		return false
	}
	if err != nil {
		s.errorText = err.Error()
		s.focusInput = true
		return false
	}
	s.errorText = ""
	s.Close()
	return true
}
