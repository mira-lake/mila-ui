package input

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// CodeInputState retains one current set of slots and native focus handles.
// Keep one per original field/window. No previous drafts or timers are created.
type CodeInputState struct {
	Cells     []string
	prev      []string
	handles   []ui.Handle
	focused   int
	pasteText string
	pasteAt   int
}

// NewCodeInput returns an empty code with length slots. Length must be positive.
func NewCodeInput(length int) *CodeInputState {
	if length < 1 {
		panic("mila: code input length must be positive")
	}
	return &CodeInputState{Cells: make([]string, length), handles: make([]ui.Handle, length), focused: -1}
}

// Value joins the current slots; Complete distinguishes a full code from holes.
func (s *CodeInputState) Value() string { return strings.Join(s.Cells, "") }

// Complete reports whether there is at least one slot and every slot contains
// exactly one byte. CodeInput normalizes interactive input to ASCII; directly
// assigned Cells remain caller-owned and are not validated as digits here.
func (s *CodeInputState) Complete() bool {
	if len(s.Cells) == 0 {
		return false
	}
	for _, cell := range s.Cells {
		if len(cell) != 1 {
			return false
		}
	}
	return true
}

// CodeInputOptions selects decimal digits or ASCII letters/digits. Uppercase
// implies alphanumeric. The component never sends, verifies or automatically
// submits a completed code. Disabled/read-only suppress editing and focus moves.
type CodeInputOptions struct {
	Label                                       string
	Alphanumeric, Uppercase, Disabled, ReadOnly bool
}

func normalizeCode(text string, o CodeInputOptions) (string, bool) {
	var b strings.Builder
	for _, r := range text {
		if unicode.IsSpace(r) || r == '-' {
			continue
		}
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
			continue
		}
		if (o.Alphanumeric || o.Uppercase) && ((r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z')) {
			if o.Uppercase {
				r = unicode.ToUpper(r)
			}
			b.WriteRune(r)
			continue
		}
		return "", false
	}
	return b.String(), true
}

// CodeInput composes real native editors. Paste distributes a normalized code;
// a full-length paste starts at the first slot, a short paste at the current one.
// Typing advances, empty Backspace clears/returns to the prior slot, and arrows
// move between slots. Native editors retain selection/clipboard/undo per slot;
// programmatic distribution is not advertised as one atomic cross-slot undo.
func CodeInput(c *ui.Context, s *CodeInputState, o CodeInputOptions) ui.Element {
	if s == nil {
		panic("input: CodeInput requires a non-nil *CodeInputState")
	}
	if len(s.Cells) > len(s.handles) {
		s.handles = append(s.handles, make([]ui.Handle, len(s.Cells)-len(s.handles))...)
	}
	if len(s.prev) != len(s.Cells) {
		prev := make([]string, len(s.Cells))
		copy(prev, s.prev)
		s.prev = prev
	}
	tok := theme.TokensOf(c)
	handles := s.handles[:len(s.Cells)]
	for i := len(handles); i < len(s.handles); i++ {
		s.handles[i].CancelFocus(c)
	}
	focused := -1
	for i := range handles {
		if handles[i].Focused(c) {
			focused = i
			break
		}
	}
	newlyFocused := focused != s.focused
	s.focused = focused
	towardPrevious, towardNext := ui.KeyLeft, ui.KeyRight
	if c.Direction() == ui.RightToLeft {
		towardPrevious, towardNext = towardNext, towardPrevious
	}
	root := ui.Row(c).Gap(8).MinWidth(0).Role(ui.RoleGroup).Label(o.Label).Disabled(o.Disabled).DimDisabled(false)
	root.Children(func() {
		for i := range s.Cells {
			prevVal := s.Cells[i]
			s.prev[i] = prevVal
			c.Key("code-cell-" + strconv.Itoa(i))
			label := i18n.Text(c, "codePosition", map[string]any{"label": o.Label, "position": i + 1})
			input := StyleInput(c, ui.TextInputBase(c, &s.Cells[i])).Width(40).Padding(0, 6).TextAlign(ui.Center).
				FontFeatures("tnum").FocusRing(false).
				Label(label).Bind(&handles[i]).Disabled(o.Disabled).ReadOnly(o.ReadOnly)
			cellDisabled := input.IsDisabled()
			if o.ReadOnly && !cellDisabled {
				input.Background(tok.Disabled.Surface).BorderColor(tok.Disabled.Border)
			}
			if !cellDisabled && input.Focused() {
				tok.ApplyFocusRing(input.ZIndex(1), false)
			}
			if newlyFocused && focused == i {
				input.SetTextSelection(0, len([]rune(s.Cells[i])))
			}
			input.OnPaste(func(text string) bool {
				if o.Disabled || o.ReadOnly {
					return true
				}
				code, ok := normalizeCode(text, o)
				if !ok || code == "" {
					return true
				}
				// Apply after native editors have consumed this event's bindings;
				// otherwise the focused editor can write its old value over a slot.
				s.pasteText, s.pasteAt = code, i
				return true
			})
			s.bindCell(c, input, i, prevVal, o, towardPrevious, towardNext)
		}
	})
	text := s.pasteText
	s.pasteText = ""
	if len(s.Cells) > 0 && text != "" && !root.IsDisabled() && !o.ReadOnly {
		s.distribute(c, text, s.pasteAt, focused)
	}
	return root
}

func (s *CodeInputState) distribute(c *ui.Context, text string, at, focused int) {
	if len(s.Cells) == 0 || text == "" {
		return
	}
	handles := s.handles[:len(s.Cells)]
	start := min(max(0, at), len(s.Cells)-1)
	if len(text) >= len(s.Cells) {
		start = 0
	}
	count := min(len(text), len(s.Cells)-start)
	for j := 0; j < count; j++ {
		s.Cells[start+j] = text[j : j+1]
	}
	target := min(start+count, len(s.Cells)-1)
	if target == focused {
		// Select the pasted character after its native editor reloads.
		s.focused = -1
	}
	handles[target].Focus(c)
	c.After(0)
}

type deferredCodeEdit struct {
	cell  *string
	value string
}

func (s *CodeInputState) bindCell(c *ui.Context, editor ui.Element, i int, prevVal string, o CodeInputOptions, previous, next ui.Key) {
	handles := s.handles[:len(s.Cells)]
	cell := &s.Cells[i]
	marked := editor.Composing()
	hadPreedit := marked
	deferred := ui.Local(editor, "code-deferred-value", func() deferredCodeEdit { return deferredCodeEdit{} })
	if deferred.cell != nil && (!marked || deferred.cell != cell) {
		// Replay only the same committed value in the same caller binding.
		if deferred.cell == cell && deferred.value != "" && deferred.value == *cell {
			editor.SetChanged()
		}
		*deferred = deferredCodeEdit{}
	}
	keys := overlay.TrackPreeditOn(editor, editor, func(ev ui.InputEvent, marked bool) {
		hadPreedit = hadPreedit || marked
		if ev.Kind == ui.InputText {
			// Replacing a selection with the same character can coalesce to
			// no native change, even when preedit was cleared before commit.
			if hadPreedit && len(ev.Text) == 1 && ev.Text == *cell {
				*deferred = deferredCodeEdit{cell: cell, value: ev.Text}
			}
			hadPreedit = false
		}
	})
	editor.OnTextKey(func(k ui.TextKey) bool {
		if o.Disabled || o.ReadOnly || i >= len(s.Cells) || &s.Cells[i] != cell {
			return false
		}
		if keys.Composing(k) {
			// Let the input method deliver the candidate as text. A raw
			// navigation key would otherwise commit it in the native editor.
			return k.Key == ui.KeyBackspace || k.Key == ui.KeyLeft || k.Key == ui.KeyRight
		}
		if k.Mods != 0 {
			return false
		}
		switch {
		case k.Key == ui.KeyBackspace && k.Text() == "" && i > 0:
			s.Cells[i-1] = ""
			handles[i-1].Focus(c)
		case k.Key == previous && i > 0:
			handles[i-1].Focus(c)
		case k.Key == next && i+1 < min(len(handles), len(s.Cells)):
			handles[i+1].Focus(c)
		default:
			return false
		}
		return true
	}).OnChange(func() {
		if editor.IsDisabled() || o.ReadOnly {
			return
		}
		if editor.Composing() {
			// A new candidate can precede the notice for a committed cell.
			*deferred = deferredCodeEdit{cell: cell, value: *cell}
			return
		}
		normalized, ok := normalizeCode(*cell, o)
		if !ok {
			if prevVal != "" && len(*cell) > len(prevVal) {
				*cell = prevVal
			} else {
				*cell = ""
			}
			return
		}
		if len(normalized) > 1 {
			incoming := normalized
			if i == len(s.Cells)-1 && prevVal != "" {
				if strings.HasPrefix(incoming, prevVal) {
					incoming = incoming[len(prevVal):]
				} else if strings.HasSuffix(incoming, prevVal) {
					incoming = incoming[:len(incoming)-len(prevVal)]
				}
				if incoming == "" {
					incoming = prevVal
				}
			}
			*cell = ""
			s.distribute(c, incoming, i, i)
			return
		}
		*cell = normalized
		if len(normalized) == 1 && i+1 < min(len(handles), len(s.Cells)) && editor.Focused() {
			handles[i+1].Focus(c)
		}
	})
}
