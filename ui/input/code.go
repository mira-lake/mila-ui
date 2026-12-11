package input

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var codeCellKeys = [...]string{
	"code-cell-0", "code-cell-1", "code-cell-2", "code-cell-3",
	"code-cell-4", "code-cell-5", "code-cell-6", "code-cell-7",
	"code-cell-8", "code-cell-9", "code-cell-10", "code-cell-11",
	"code-cell-12", "code-cell-13", "code-cell-14", "code-cell-15",
}

func codeCellKey(i int) string {
	if i >= 0 && i < len(codeCellKeys) {
		return codeCellKeys[i]
	}
	return "code-cell-" + strconv.Itoa(i)
}

// CodeInputState retains one current set of slots and native focus handles.
// Keep one per original field/window. No previous drafts or timers are created.
type CodeInputState struct {
	Cells   []string
	handles []ui.Handle
	focused int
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
	return inputcore.CodeComplete(s.Cells)
}

// CodeInputOptions selects decimal digits or ASCII letters/digits. Uppercase
// implies alphanumeric. The component never sends, verifies or automatically
// submits a completed code. Disabled/read-only suppress editing and focus moves.
type CodeInputOptions struct {
	Label                                       string
	Alphanumeric, Uppercase, Disabled, ReadOnly bool
}

type codeMountKey struct{}

// codeMount binds pending paste and live availability to the mounted CodeInput
// instance rather than CodeInputState, so unmounting or switching owners
// discards queued pastes while resizing slots on the same instance preserves them.
type codeMount struct {
	owner    *CodeInputState
	paste    inputcore.CodePasteQueue
	disabled bool
	readOnly bool
}

type codeCellLocalKey struct{}

type codeCellLocal struct {
	deferred   inputcore.DeferredCodeEdit
	hadPreedit bool
	mount      *codeMount
	owner      *CodeInputState
	index      int
	cell       *string
	opts       inputcore.CodeOptions
	disabled   bool
	readOnly   bool
	onPaste    func(string) bool
	onPreedit  func(ui.InputEvent, bool)
}

func (l *codeCellLocal) initCallbacks() {
	if l.onPaste != nil {
		return
	}
	l.onPaste = func(text string) bool {
		if l.disabled || l.readOnly || l.mount == nil || l.mount.owner != l.owner || l.mount.disabled || l.mount.readOnly {
			return true
		}
		l.mount.paste.Queue(text, l.index, l.opts)
		return true
	}
	l.onPreedit = func(ev ui.InputEvent, marked bool) {
		l.hadPreedit = l.hadPreedit || marked
		if ev.Kind == ui.InputText {
			l.deferred.RecordSameCharCommit(l.cell, l.hadPreedit, ev.Text)
			l.hadPreedit = false
		}
	}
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
	coreOpts := inputcore.CodeOptions{Alphanumeric: o.Alphanumeric, Uppercase: o.Uppercase}
	root := ui.Row(c).Gap(8).MinWidth(0).Role(ui.RoleGroup).Label(o.Label).Disabled(o.Disabled).DimDisabled(false)
	mount := ui.Local(root, codeMountKey{}, func() codeMount { return codeMount{} })
	if mount.owner != s {
		mount.paste.Clear()
		mount.owner = s
	}
	rootDisabled := root.IsDisabled()
	mount.disabled = rootDisabled
	mount.readOnly = o.ReadOnly
	root.Children(func() {
		for i := range s.Cells {
			prevVal := s.Cells[i]
			c.Key(codeCellKey(i))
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
			s.bindCell(c, mount, input, i, prevVal, coreOpts, cellDisabled, o.ReadOnly, towardPrevious, towardNext)
		}
	})
	if text, at, ok := mount.paste.Take(); ok && len(s.Cells) > 0 && !root.IsDisabled() && !o.ReadOnly {
		s.distribute(c, text, at, focused)
	}
	return root
}

func (s *CodeInputState) distribute(c *ui.Context, text string, at, focused int) {
	target, reselect := inputcore.DistributeCode(s.Cells, text, at, focused)
	if target < 0 {
		return
	}
	if reselect {
		// Select the pasted character after its native editor reloads.
		s.focused = -1
	}
	if target < len(s.handles) {
		s.handles[target].Focus(c)
	}
	c.After(0)
}

func (s *CodeInputState) bindCell(c *ui.Context, mount *codeMount, editor ui.Element, i int, prevVal string, coreOpts inputcore.CodeOptions, cellDisabled, readOnly bool, previous, next ui.Key) {
	cell := &s.Cells[i]
	marked := editor.Composing()
	local := ui.Local(editor, codeCellLocalKey{}, func() codeCellLocal { return codeCellLocal{} })
	local.initCallbacks()
	local.mount = mount
	local.owner = s
	local.index = i
	local.cell = cell
	local.opts = coreOpts
	local.disabled = cellDisabled
	local.readOnly = readOnly
	local.hadPreedit = marked

	if local.deferred.Resolve(cell, marked) {
		editor.SetChanged()
	}
	editor.OnPaste(local.onPaste)
	keys := overlay.TrackPreeditOn(editor, editor, local.onPreedit)
	editor.OnTextKey(func(k ui.TextKey) bool {
		if local.disabled || mount.owner != s || mount.disabled || mount.readOnly || readOnly || i >= len(s.Cells) || &s.Cells[i] != cell {
			return false
		}
		keyKind := inputcore.CodeKeyOther
		switch k.Key {
		case ui.KeyBackspace:
			keyKind = inputcore.CodeKeyBackspace
		case previous:
			keyKind = inputcore.CodeKeyPrevious
		case next:
			keyKind = inputcore.CodeKeyNext
		}
		res := inputcore.EvaluateCodeTextKey(s.Cells, i, keyKind, k.Mods != 0, keys.Composing(k), k.Text() == "")
		if res.FocusTarget >= 0 && res.FocusTarget < min(len(s.handles), len(s.Cells)) {
			s.handles[res.FocusTarget].Focus(c)
		}
		return res.Consumed
	}).OnChange(func() {
		if editor.IsDisabled() || mount.owner != s || mount.disabled || mount.readOnly || readOnly || i >= len(s.Cells) || &s.Cells[i] != cell {
			return
		}
		if editor.Composing() {
			local.deferred.DeferComposing(cell)
			return
		}
		res := inputcore.ApplyCodeCellChange(s.Cells, i, prevVal, coreOpts, editor.Focused())
		if res.Distributed {
			if res.Reselect {
				// Select the pasted character after its native editor reloads.
				s.focused = -1
			}
			if res.FocusTarget >= 0 && res.FocusTarget < min(len(s.handles), len(s.Cells)) {
				s.handles[res.FocusTarget].Focus(c)
			}
			c.After(0)
			return
		}
		if res.FocusTarget >= 0 && res.FocusTarget < min(len(s.handles), len(s.Cells)) {
			s.handles[res.FocusTarget].Focus(c)
		}
	})
}
