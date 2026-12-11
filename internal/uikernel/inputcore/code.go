package inputcore

import (
	"strings"
	"unicode"
)

// asciiChars backs single-byte ASCII cell strings in static read-only memory so
// distributing a pasted code never pins a large backing clipboard string.
const asciiChars = "\x00\x01\x02\x03\x04\x05\x06\x07\x08\x09\x0a\x0b\x0c\x0d\x0e\x0f" +
	"\x10\x11\x12\x13\x14\x15\x16\x17\x18\x19\x1a\x1b\x1c\x1d\x1e\x1f" +
	" !\"#$%&'()*+,-./0123456789:;<=>?" +
	"@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_" +
	"`abcdefghijklmnopqrstuvwxyz{|}~\x7f"

func asciiByteString(b byte) string {
	if b < 128 {
		return asciiChars[b : b+1]
	}
	return string(b)
}

// CodeOptions configures accepted characters and case folding for OTP /
// verification code inputs. Uppercase implies alphanumeric.
type CodeOptions struct {
	Alphanumeric bool
	Uppercase    bool
}

// CodeKeyKind identifies navigation and deletion keys handled across code slots.
type CodeKeyKind uint8

const (
	// CodeKeyOther marks keys that are not cross-slot navigation or Backspace.
	CodeKeyOther CodeKeyKind = iota
	// CodeKeyBackspace clears and moves focus to the preceding slot when empty.
	CodeKeyBackspace
	// CodeKeyPrevious moves focus toward the preceding logical slot.
	CodeKeyPrevious
	// CodeKeyNext moves focus toward the following logical slot.
	CodeKeyNext
)

// CodeKeyResult describes how a text key event affected code slots and focus.
type CodeKeyResult struct {
	Consumed    bool
	FocusTarget int
}

// CodeChangeResult describes focus and distribution outcomes after a cell edit.
type CodeChangeResult struct {
	FocusTarget int
	Reselect    bool
	Distributed bool
}

// CodeComplete reports whether there is at least one slot and every slot
// contains exactly one byte.
func CodeComplete(cells []string) bool {
	if len(cells) == 0 {
		return false
	}
	for _, cell := range cells {
		if len(cell) != 1 {
			return false
		}
	}
	return true
}

// normalizeCodeBounded validates every rune of text atomically (rejecting the
// entire string if any non-separator invalid rune appears), strips whitespace
// and '-', folds ASCII letters when Uppercase is set, and retains at most
// limit normalized bytes (when limit > 0) while returning the full normalized
// count so callers can bound memory on oversized pastes without changing
// full-string validation or prefix/suffix semantics.
func normalizeCodeBounded(text string, o CodeOptions, limit int) (prefix string, total int, ok bool) {
	if len(text) == 1 {
		b := text[0]
		if b >= '0' && b <= '9' {
			return asciiByteString(b), 1, true
		}
		if (o.Alphanumeric || o.Uppercase) && ((b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z')) {
			if o.Uppercase && b >= 'a' && b <= 'z' {
				b -= 'a' - 'A'
			}
			return asciiByteString(b), 1, true
		}
		if b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\v' || b == '\f' || b == '-' {
			return "", 0, true
		}
		return "", 0, false
	}

	var b strings.Builder
	for _, r := range text {
		if unicode.IsSpace(r) || r == '-' {
			continue
		}
		var out byte
		switch {
		case r >= '0' && r <= '9':
			out = byte(r)
		case (o.Alphanumeric || o.Uppercase) && ((r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z')):
			if o.Uppercase && r >= 'a' && r <= 'z' {
				r -= 'a' - 'A'
			}
			out = byte(r)
		default:
			return "", 0, false
		}
		total++
		if limit <= 0 || b.Len() < limit {
			b.WriteByte(out)
		}
	}
	if b.Len() == 1 {
		return asciiByteString(b.String()[0]), total, true
	}
	return b.String(), total, true
}

// CodePasteQueue holds one normalized paste queued during an editor's OnPaste
// callback so distribution runs after native editors consume the current event.
type CodePasteQueue struct {
	text string
	at   int
}

// Queue normalizes text atomically and retains the full normalized payload for
// deferred distribution against the live slot count at dispatch time. Returns
// true when a non-empty normalized paste was queued.
func (q *CodePasteQueue) Queue(text string, at int, o CodeOptions) bool {
	code, _, ok := normalizeCodeBounded(text, o, 0)
	if !ok || code == "" {
		return false
	}
	// Apply after native editors have consumed this event's bindings;
	// otherwise the focused editor can write its old value over a slot.
	q.text, q.at = code, at
	return true
}

// Clear discards any queued paste so switching owners or retiring an instance
// cannot replay stale clipboard content.
func (q *CodePasteQueue) Clear() {
	q.text = ""
	q.at = 0
}

// Take consumes and clears any queued paste so stale clipboard text is not
// retained across builds.
func (q *CodePasteQueue) Take() (text string, at int, ok bool) {
	if q.text == "" {
		return "", 0, false
	}
	text, at = q.text, q.at
	q.text = ""
	q.at = 0
	return text, at, true
}

// DistributeCode writes a normalized ASCII code across cells. A full-length
// code starts at slot 0; a shorter code starts at slot at. Returns the target
// slot to focus (or -1 if nothing changed) and whether target == focused so
// the caller can reselect the replaced character after reload.
func DistributeCode(cells []string, text string, at, focused int) (target int, reselect bool) {
	if len(cells) == 0 || text == "" {
		return -1, false
	}
	start := min(max(0, at), len(cells)-1)
	if len(text) >= len(cells) {
		start = 0
	}
	count := min(len(text), len(cells)-start)
	for j := 0; j < count; j++ {
		cells[start+j] = asciiByteString(text[j])
	}
	target = min(start+count, len(cells)-1)
	return target, target == focused
}

// DeferredCodeEdit tracks an IME commit on a specific cell binding that either
// coalesced to an unchanged string or raced ahead of a new candidate mark.
type DeferredCodeEdit struct {
	cell  *string
	value string
}

// Resolve checks whether a deferred commit should be replayed on cell once
// composition ends (or the binding changes), clearing stored state either way.
func (d *DeferredCodeEdit) Resolve(cell *string, marked bool) bool {
	if d.cell == nil || (marked && d.cell == cell) {
		return false
	}
	// Replay only the same committed value in the same caller binding.
	replay := d.cell == cell && d.value != "" && cell != nil && d.value == *cell
	*d = DeferredCodeEdit{}
	return replay
}

// RecordSameCharCommit records a 1-byte text commit that replaced an identical
// cell value after preedit so the next build still advances focus.
func (d *DeferredCodeEdit) RecordSameCharCommit(cell *string, hadPreedit bool, text string) {
	// Replacing a selection with the same character can coalesce to
	// no native change, even when preedit was cleared before commit.
	if hadPreedit && len(text) == 1 && cell != nil && text == *cell {
		*d = DeferredCodeEdit{cell: cell, value: asciiByteString(text[0])}
	}
}

// DeferComposing records the current cell value when a change notice arrives
// while a new IME candidate is already active.
func (d *DeferredCodeEdit) DeferComposing(cell *string) {
	// A new candidate can precede the notice for a committed cell.
	if cell != nil {
		*d = DeferredCodeEdit{cell: cell, value: *cell}
	}
}

// EvaluateCodeTextKey resolves Backspace and logical Previous/Next keys on
// slot index, preserving IME preedit ownership during composition.
func EvaluateCodeTextKey(cells []string, index int, key CodeKeyKind, hasMods, composing, emptyText bool) CodeKeyResult {
	if index < 0 || index >= len(cells) {
		return CodeKeyResult{FocusTarget: -1}
	}
	if composing {
		// Let the input method deliver the candidate as text. A raw
		// navigation key would otherwise commit it in the native editor.
		return CodeKeyResult{
			Consumed:    key == CodeKeyBackspace || key == CodeKeyPrevious || key == CodeKeyNext,
			FocusTarget: -1,
		}
	}
	if hasMods {
		return CodeKeyResult{FocusTarget: -1}
	}
	switch {
	case key == CodeKeyBackspace && emptyText && index > 0:
		cells[index-1] = ""
		return CodeKeyResult{Consumed: true, FocusTarget: index - 1}
	case key == CodeKeyPrevious && index > 0:
		return CodeKeyResult{Consumed: true, FocusTarget: index - 1}
	case key == CodeKeyNext && index+1 < len(cells):
		return CodeKeyResult{Consumed: true, FocusTarget: index + 1}
	default:
		return CodeKeyResult{FocusTarget: -1}
	}
}

// ApplyCodeCellChange normalizes an edited cell value, restores prevVal or
// clears on invalid input, distributes multi-character commits (stripping an
// occupied final slot's previous value from prefix or suffix), and reports any
// focus advance.
func ApplyCodeCellChange(cells []string, index int, prevVal string, o CodeOptions, editorFocused bool) CodeChangeResult {
	if index < 0 || index >= len(cells) {
		return CodeChangeResult{FocusTarget: -1}
	}
	limit := len(cells) + len(prevVal)
	raw := cells[index]
	normalized, total, ok := normalizeCodeBounded(raw, o, limit)
	if !ok {
		if prevVal != "" && len(raw) > len(prevVal) {
			cells[index] = prevVal
		} else {
			cells[index] = ""
		}
		return CodeChangeResult{FocusTarget: -1}
	}
	if total > 1 {
		incoming := normalized
		if index == len(cells)-1 && prevVal != "" {
			if strings.HasPrefix(incoming, prevVal) {
				incoming = incoming[len(prevVal):]
			} else if total <= limit && strings.HasSuffix(incoming, prevVal) {
				incoming = incoming[:len(incoming)-len(prevVal)]
			}
			if incoming == "" {
				incoming = prevVal
			}
		}
		// When total > limit, incoming is still >= len(cells) even after
		// stripping prevVal, so DistributeCode writes from slot 0 using the
		// first len(cells) characters identically to unbounded normalization.
		cells[index] = ""
		target, reselect := DistributeCode(cells, incoming, index, index)
		return CodeChangeResult{FocusTarget: target, Reselect: reselect, Distributed: true}
	}
	cells[index] = normalized
	if len(normalized) == 1 && index+1 < len(cells) && editorFocused {
		return CodeChangeResult{FocusTarget: index + 1}
	}
	return CodeChangeResult{FocusTarget: -1}
}
