package floatingpanelcore

import (
	"strings"
	"unicode"
)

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

func blankToEmpty(v string) string {
	if strings.TrimSpace(v) == "" {
		return ""
	}
	return v
}

// ResolveTextSpec normalizes text panel label fallbacks, default button
// localization keys, and multiline min/max line bounds.
func ResolveTextSpec(in TextSpecInput) TextSpec {
	label := blankToEmpty(in.Label)
	if label == "" {
		label = in.Title
	}
	submitLabel := blankToEmpty(in.SubmitLabel)
	submitKey := ""
	if submitLabel == "" {
		if in.Multiline {
			submitKey = "floatingPanelSubmit"
		} else {
			submitKey = "floatingPanelSave"
		}
	}
	cancelLabel := blankToEmpty(in.CancelLabel)
	cancelKey := ""
	if cancelLabel == "" {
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
		SubmitLabel:     submitLabel,
		SubmitLocaleKey: submitKey,
		CancelLabel:     cancelLabel,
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

// PrepareConfirm records value into the state's draft and determines whether
// the host OnConfirm callback should run. When invoke is false, the panel has
// already closed.
func (s *State) PrepareConfirm(source Source, value string, hasOnConfirm, confirmUnchanged bool) (change Change, invoke bool) {
	s.Draft = value
	if !hasOnConfirm {
		s.Dismiss()
		return Change{}, false
	}
	if confirmUnchanged || value != source.Value {
		return Change{ID: source.ID, Revision: source.Revision, Value: value}, true
	}
	s.errorText = ""
	s.Dismiss()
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
		message := err.Error()
		// Error may run host code that closes or replaces this session.
		if !s.MatchesSession(generation, epoch) {
			return false
		}
		s.errorText = message
		s.focusInput = true
		return false
	}
	s.errorText = ""
	s.Dismiss()
	return true
}

func isRTLOrBidiControl(r rune) bool {
	if r < 0x0590 {
		return false
	}
	return r <= 0x08FF ||
		r == 0x200F ||
		(r >= 0x202A && r <= 0x202E) ||
		(r >= 0x2066 && r <= 0x2069) ||
		(r >= 0xFB1D && r <= 0xFDFF) ||
		(r >= 0xFE70 && r <= 0xFEFE) ||
		(r >= 0x10800 && r <= 0x10FFF) ||
		(r >= 0x1E800 && r <= 0x1EFFF)
}

func isStrongLTR(r rune) bool {
	if r < 0x80 {
		return ('A' <= r && r <= 'Z') || ('a' <= r && r <= 'z')
	}
	return r == 0x200E || unicode.In(r, unicode.Lu, unicode.Ll, unicode.Lt, unicode.Lo)
}

func selectionParagraphsMayReorder(text string, lo, hi int, rtl bool) bool {
	paraStart := 0
	paraHasRTL := false
	paraHasLTR := false
	runeIdx := 0
	for _, r := range text {
		if r == '\n' {
			if runeIdx >= lo && paraStart <= hi && (paraHasRTL || (rtl && runeIdx > paraStart && !paraHasLTR)) {
				return true
			}
			runeIdx++
			paraStart = runeIdx
			paraHasRTL = false
			paraHasLTR = false
			if paraStart > hi {
				return false
			}
			continue
		}
		if isRTLOrBidiControl(r) {
			paraHasRTL = true
		} else if rtl && isStrongLTR(r) {
			paraHasLTR = true
		}
		runeIdx++
	}
	return runeIdx >= lo && paraStart <= hi && (paraHasRTL || (rtl && runeIdx > paraStart && !paraHasLTR))
}

// SanitizeResumedSelection validates a saved (start, end) rune selection before
// reapplying it to a remounted text editor. Because TextSelection reports only
// bounding logical endpoints, non-empty selections in paragraphs with
// right-to-left characters or bidirectional controls (or neutral-only
// paragraphs under a right-to-left base direction) collapse to a single caret
// rather than expanding across unselected characters.
func SanitizeResumedSelection(text string, start, end int, rtl bool) (int, int) {
	if start == end {
		return start, end
	}
	lo, hi := min(start, end), max(start, end)
	if selectionParagraphsMayReorder(text, lo, hi, rtl) {
		return hi, hi
	}
	return start, end
}
