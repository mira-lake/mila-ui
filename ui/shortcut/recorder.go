package shortcut

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// RecorderOptions configures a capture-scoped shortcut recorder.
type RecorderOptions struct {
	// BindingID is the caller's stable identifier for this binding.
	BindingID string
	// Scope identifies the context or "When" condition in which this binding applies.
	Scope string
	// Label names the action being configured for accessibility announcements.
	Label string
	// Placeholder overrides the localized unassigned prompt ("Record shortcut").
	Placeholder string
	// RecordingPrompt overrides the localized active capture prompt ("Press keys…").
	RecordingPrompt string
	Platform        Platform
	Size            theme.ControlSize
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
	// Disabled prevents starting capture, clearing, or resetting, and cancels active capture.
	Disabled bool
	// Clearable enables clearing an assigned shortcut via Backspace, Delete, or the clear button.
	Clearable bool
	// HasReset enables a reset button whenever the bound value differs from ResetValue.
	HasReset   bool
	ResetValue Chord
	// AllowSingleKey permits non-function keys without Ctrl, Alt, Shift, or Super.
	// When false (default), bare letters, digits, and punctuation prompt for a modifier while F1–F12 remain allowed.
	AllowSingleKey bool
	// SuppressReservedWarning disables inline warnings for OS- or browser-intercepted combinations.
	SuppressReservedWarning bool
	// ReduceMotion disables the recording indicator pulse animation.
	ReduceMotion bool
	// ConflictFunc supplies custom host conflict detection. It is queried when recording,
	// while displaying a pending conflict, and again when confirming it. When ConflictFunc
	// is set, persistent idle conflict badges are driven by ActiveConflicts rather than
	// BindingIndex or Bindings so confirmation and idle indicators obey the same rule.
	ConflictFunc func(candidate Chord, selfID, selfScope string) *Conflict
	// ActiveConflicts supplies persistent overlapping bindings to indicate while the recorder
	// is idle. Hosts using custom ConflictFunc rules pass current conflicts here; when nil and
	// ConflictFunc is nil, Recorder derives active conflicts from BindingIndex or Bindings.
	ActiveConflicts []Conflict
	// BindingIndex supplies a pre-indexed snapshot created by IndexBindings for shared
	// chord-bucketed conflict lookups across lists of recorders when ConflictFunc is nil.
	// It takes precedence over Bindings.
	BindingIndex *BindingIndex
	// Bindings supplies existing bindings for built-in scope-aware conflict checks when
	// ConflictFunc and BindingIndex are nil.
	Bindings []Binding
	// ScopesOverlap customizes whether two Scope strings can collide when checking Bindings.
	// When nil, global scopes ("", "Always", "always", "global", "*") overlap every scope and identical non-empty scopes overlap.
	ScopesOverlap func(scopeA, scopeB string) bool
	// OnChange runs after a shortcut is recorded, confirmed over a conflict, cleared, or reset.
	OnChange func(ChangeDetail)
}

func boundChord(value *Chord) Chord {
	if value == nil {
		return Chord{}
	}
	return value.Normalized()
}

func commitRecorderChange(c *ui.Context, value *Chord, state *RecorderState, o RecorderOptions, next Chord, reason ChangeReason, conflict *Conflict, focusTrigger bool) {
	prev := boundChord(value)
	res := state.core.Commit(
		toCoreChord(prev),
		toCoreChord(next),
		toCoreChangeReason(reason),
		toCorePlatform(o.Platform),
		hostEnv(),
		o.SuppressReservedWarning,
		focusTrigger,
	)
	state.pendingUI = nil
	committed := fromCoreChord(res.Current)
	if value != nil {
		*value = committed
	}
	if committed.IsZero() {
		c.Announce(i18n.Text(c, "shortcutCleared", nil))
	} else {
		c.Announce(i18n.Text(c, "shortcutRecordedAnnounce", map[string]any{"shortcut": committed.Spoken(o.Platform)}))
	}
	if o.OnChange != nil && res.Notify {
		o.OnChange(ChangeDetail{
			ID:       o.BindingID,
			Scope:    o.Scope,
			Previous: fromCoreChord(res.Previous),
			Current:  committed,
			Reason:   reason,
			Conflict: conflict,
		})
	}
}

// Recorder renders a focusable shortcut recorder control and returns its outer group element.
// Key before calling when used inside dynamic lists. Keep value and state in caller-owned storage.
// A nil state uses element-local fallback state scoped to the mounted recorder.
func Recorder(c *ui.Context, value *Chord, state *RecorderState, o RecorderOptions) ui.Element {
	current := boundChord(value)

	small := o.Size == button.Small
	capSize := CapMedium
	if small || o.Compact {
		capSize = CapSmall
	}
	controlHeight := o.Size.Height()
	if o.Compact && o.Size == button.Medium {
		controlHeight = 30
	}

	labelBase := o.Label
	if labelBase == "" {
		labelBase = i18n.Text(c, "shortcutLabel", nil)
	}
	placeholder := o.Placeholder
	if placeholder == "" {
		if o.Compact {
			placeholder = i18n.Text(c, "shortcutUnassigned", nil)
		} else {
			placeholder = i18n.Text(c, "shortcutPlaceholder", nil)
		}
	}
	recordingPrompt := o.RecordingPrompt
	if recordingPrompt == "" {
		recordingPrompt = i18n.Text(c, "shortcutRecording", nil)
	}

	outer := ui.Column(c).MinWidth(0).Gap(theme.SpaceInline).Role(ui.RoleGroup).Label(labelBase).Disabled(o.Disabled)
	m := ui.Local(outer, "mila-shortcut-recorder", func() recorderMount { return recorderMount{} })
	if state == nil {
		state = ui.Local(outer, "mila-shortcut-default-state", func() RecorderState { return RecorderState{} })
	}
	binding := recorderBinding{value: value, state: state, id: o.BindingID, scope: o.Scope}
	if m.gen == 0 {
		m.gen = 1
	}
	if m.recorderBinding != binding {
		if m.state != nil && m.state.mount == m && m.state.HasConflict() {
			// A detached footer may already have built the retiring prompt.
			c.Invalidate()
		}
		m.Close()
		m.recorderBinding = binding
		m.gen++
	}
	duplicateMount := false
	if state.mount == nil {
		state.mount = m
	} else if state.mount != m {
		// An accidental second mount cannot mutate the active owner's state,
		// host chord pointer, or OnChange callback.
		state = &RecorderState{}
		duplicateMount = true
		value = nil
		o.OnChange = nil
		outer.Disabled(true)
	}

	shown := ui.Local(outer, "mila-shortcut-visible", func() bool { return false })
	hasBounds := outer.Bounds().W > 0 && outer.Bounds().H > 0
	hiddenRoute := *shown && !hasBounds
	if hiddenRoute {
		*shown = false
	} else if hasBounds {
		*shown = true
	}

	o.Disabled = outer.IsDisabled()
	unavailable := o.Disabled || c.WindowHidden() || hiddenRoute
	interactive := !unavailable && c.WindowActive()
	beforePending, hadPending := state.core.Pending()
	if unavailable || state.core.Recording() && !interactive {
		state.Cancel()
	} else if hadPending {
		if state.ownsPending(value, o) {
			state.pendingUI.options = o
			state.refreshPending(c)
		} else {
			state.Cancel()
		}
	}
	afterPending, hasPending := state.core.Pending()
	if o.HideConflictBanner && (hadPending != hasPending || hadPending && beforePending.Gen != afterPending.Gen) {
		// A footer built earlier in this pass may still show the retired prompt.
		c.Invalidate()
	}
	state.core.SyncReservedNotice(toCoreChord(current), toCorePlatform(o.Platform), hostEnv(), o.SuppressReservedWarning)

	commitChange := func(next Chord, reason ChangeReason, focusTrigger bool) {
		if duplicateMount || !interactive || !outer.Valid() || outer.IsDisabled() || c.WindowHidden() || !c.WindowActive() {
			return
		}
		commitRecorderChange(c, value, state, o, next, reason, nil, focusTrigger)
	}

	if !o.Compact {
		outer.FillWidth()
	} else {
		outer.Shrink(0)
		if !o.HideConflictBanner && state.HasConflict() {
			outer.MaxWidthPercent(100)
		}
	}

	renderRecorderView(c, outer, recorderViewCtx{
		binding:         binding,
		bindingGen:      m.gen,
		state:           state,
		o:               o,
		current:         current,
		interactive:     interactive,
		labelBase:       labelBase,
		placeholder:     placeholder,
		recordingPrompt: recordingPrompt,
		controlHeight:   controlHeight,
		capSize:         capSize,
		commitChange:    commitChange,
	})
	return outer
}
