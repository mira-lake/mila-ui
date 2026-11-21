package input

import (
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
)

// CodeInputState retains one current set of slots and native focus handles.
// Keep one per original field/window. No previous drafts or timers are created.
type CodeInputState struct {
	Cells     []string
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
	if len(s.Cells) > len(s.handles) {
		s.handles = append(s.handles, make([]ui.Handle, len(s.Cells)-len(s.handles))...)
	}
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
			c.Key(i)
			label := i18n.Text(c, "codePosition", map[string]any{"label": o.Label, "position": i + 1})
			input := StyleInput(c, ui.TextInputBase(c, &s.Cells[i])).Width(36).Padding(0, 8).TextAlign(ui.Center).
				Label(label).MaxLength(1).Bind(&handles[i]).Disabled(o.Disabled).ReadOnly(o.ReadOnly)
			if newlyFocused && focused == i {
				input.SetTextSelection(0, len([]rune(s.Cells[i])))
			}
			composing := input.Composing()
			move := func(index int) {
				if !o.Disabled && !o.ReadOnly && index >= 0 && index < len(handles) {
					handles[index].Focus(c)
				}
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
			}).OnTextKey(func(k ui.TextKey) bool {
				// Preedit can leave the committed cell empty. Let the native
				// editor handle its keys instead of clearing a neighboring slot.
				if composing || o.Disabled || o.ReadOnly || k.Mods != 0 {
					return false
				}
				switch {
				case k.Key == ui.KeyBackspace && k.Text() == "" && i > 0:
					s.Cells[i-1] = ""
					move(i - 1)
					return true
				case k.Key == towardPrevious && i > 0:
					move(i - 1)
					return true
				case k.Key == towardNext && i+1 < len(s.Cells):
					move(i + 1)
					return true
				}
				return false
			}).OnChange(func() {
				if composing || o.Disabled || o.ReadOnly {
					return
				}
				normalized, ok := normalizeCode(s.Cells[i], o)
				if !ok {
					s.Cells[i] = ""
					return
				}
				s.Cells[i] = normalized
				if len(normalized) == 1 && i+1 < len(s.Cells) {
					move(i + 1)
				}
			})
		}
	})
	if s.pasteText != "" {
		start := s.pasteAt
		if len(s.pasteText) >= len(s.Cells) {
			start = 0
		}
		count := min(len(s.pasteText), len(s.Cells)-start)
		for j := 0; j < count; j++ {
			s.Cells[start+j] = s.pasteText[j : j+1]
		}
		s.pasteText = ""
		if !o.Disabled && !o.ReadOnly {
			target := min(start+count, len(s.Cells)-1)
			if target == focused {
				// Select the pasted character after its native editor reloads.
				s.focused = -1
			}
			s.handles[target].Focus(c)
		}
		c.After(0)
	}
	return root
}
