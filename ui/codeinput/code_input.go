package codeinput

import (
	"math"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/inputframe"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options selects decimal digits or ASCII letters/digits. Uppercase
// implies alphanumeric. The component never sends, verifies or automatically
// submits a completed code. Disabled/read-only suppress editing and focus moves.
// Disable the group by chaining Disabled on the returned element or an ancestor.
type Options struct {
	// Label names the verification-code group for accessibility.
	Label prop.Text
	// Alphanumeric permits ASCII letters and digits; false restricts slots to decimal digits.
	Alphanumeric bool
	// Uppercase normalizes entered letters to uppercase and implies Alphanumeric.
	Uppercase bool
	// ReadOnly prevents editing and focus advance while keeping values selectable.
	ReadOnly prop.Bool
}

var codeRootBase = s.Of(
	s.Direction(s.Horizontal),
	s.Gap(8),
	s.MinWidth(0),
)

// Input composes real native editors. Paste distributes a normalized code;
// a full-length paste starts at the first slot, a short paste at the current one.
// Typing advances, empty Backspace clears/returns to the prior slot, and arrows
// move between slots. Native editors retain selection/clipboard/undo per slot;
// programmatic distribution is not advertised as one atomic cross-slot undo.
// Passing a nil state renders a disabled empty group without panicking.
func Input(state *State, o Options) ui.Element {
	c := ui.Current()
	root := ui.Row().BaseStyle(codeRootBase).Role(ui.RoleGroup).DimDisabled(false)
	inputframe.BindTextLabel(root, o.Label)
	if state == nil {
		root.AccessDisabled(true)
		return root
	}

	alive := true
	ui.OnCleanup(func() { alive = false })

	sess := &codeSession{
		c:          c,
		st:         state,
		o:          o,
		coreOpts:   inputcore.CodeOptions{Alphanumeric: o.Alphanumeric, Uppercase: o.Uppercase},
		tokens:     paintutil.ObserveTheme(root),
		disabled:   paintutil.EffectiveDisabled(root),
		readOnly:   inputframe.PropBoolReader(o.ReadOnly),
		rtl:        mount.WatchRTL(c, root),
		alive:      &alive,
		cellInputs: map[int]*ui.TextInputElement{},
		focusedIdx: -1,
	}

	sess.gate = overlay.TrackAvailability(root, sess.disabled, nil)
	root.Children(func() {
		// Stable indices keep existing editors mounted through a resize.
		ui.For[int, int](func() []int {
			n := state.Len()
			if n <= 0 {
				return nil
			}
			out := make([]int, n)
			for i := range n {
				out[i] = i
			}
			return out
		}, func(i int) int { return i }, func(i int) {
			sess.mountCell(i)
		})
	})

	return root
}

type codeSession struct {
	c        *ui.Context
	st       *State
	o        Options
	coreOpts inputcore.CodeOptions
	tokens   ui.Reader[*theme.Tokens]
	disabled ui.Reader[bool]
	gate     *overlay.AvailabilityGate
	readOnly ui.Reader[bool]
	rtl      ui.Reader[bool]
	alive    *bool

	cellInputs map[int]*ui.TextInputElement
	focusedIdx int
}

func (cs *codeSession) focusAndSelect(target int, reselect bool) {
	if target < 0 || !*cs.alive || !cs.gate.Peek().CanAct() {
		return
	}
	targetIn := cs.cellInputs[target]
	if targetIn == nil || !targetIn.Valid() {
		return
	}
	wasAlready := ui.Untrack(targetIn.Element.Focused)
	targetIn.Element.Focus()
	cs.focusedIdx = target
	if !wasAlready || reselect {
		if sig := cs.st.cellSignal(target); sig != nil {
			txt := sig.Peek()
			targetIn.SetTextSelection(0, len([]rune(txt)))
		}
	}
}

func (cs *codeSession) distribute(text string, at int, cellIn *ui.TextInputElement, draft *ui.Signal[string]) {
	if !*cs.alive || !cs.gate.Peek().CanAct() || cs.readOnly.Peek() {
		return
	}
	cells := cs.st.peekCells()
	if at >= len(cells) {
		return
	}
	before := cells[at]
	target, reselect := inputcore.PasteCode(cells, text, at, cs.focusedIdx, cs.coreOpts)
	if target < 0 {
		return
	}
	// Moving focus or reselecting the last slot commits native preedit.
	// A valid paste replaces it before either can overwrite the pasted digit.
	if overlay.CancelPreedit(cs.c, cellIn, cs.readOnly) {
		if draft.Peek() == "" && before != "" {
			// The preedit already deleted the selection in its own undo step.
			draft.Set(cells[at])
			cs.st.bumpCellVer(at)
		} else {
			cellIn.ReplaceText(0, math.MaxInt, cells[at])
		}
	}
	cs.st.writeCells(cells)
	if reselect {
		// The draft binding writes the native text at the end of this event.
		version := cs.st.getCellVer(at)
		cs.c.Post(func() {
			if cellIn.Valid() && cellIn.Focused() && cs.st.getCellVer(at) == version && !cellIn.Composing() {
				cellIn.SetTextSelection(0, math.MaxInt)
			}
		})
		return
	}
	cs.focusAndSelect(target, false)
}

func (cs *codeSession) mountCell(i int) {
	cellSig := cs.st.cellSignal(i)
	if cellSig == nil {
		return
	}
	// Keep native selection edits and provisional text private. Host writes
	// still update the visible editor, even while it has focus.
	draft := ui.NewSignal(cellSig.Peek())

	hub := overlay.NewInputHub()
	var cellIn *ui.TextInputElement

	// Mount cell inside InputHub so IME preedit is tracked cleanly
	// without touching caller ObserveInput.
	hubWrap := hub.Wrap(func() {
		cellIn = input.StyleInput(ui.TextInputBase(draft))
		inputframe.StopCaretOnCleanup(cellIn)
		cellIn.Element.Label(func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(cs.c), "codePosition", map[string]any{
				"label":    prop.ReadText(cs.o.Label),
				"position": i + 1,
			})
		}).FocusRing(false).DimDisabled(false)
		if cs.o.ReadOnly != nil {
			cellIn.InputMethod(func() bool { return !cs.readOnly.Get() })
			cellIn.ReadOnly(cs.readOnly.Get)
		}

		cellIn.Element.Style(
			s.Width(40),
			s.Padding(0, 6),
			s.TextAlign(s.Center),
			s.FontFeatures("tnum"),
			s.Dynamic(func() s.Attr {
				tok := cs.tokens.Get()
				dis := cs.disabled.Get()
				ro := cs.readOnly.Get()
				foc := !dis && cellIn.Element.Focused()
				z := 0
				if foc {
					z = 1
				}
				var bg, edge s.Attr
				if ro && !dis {
					bg = s.Background(tok.Disabled.Surface)
					edge = s.BorderColor(tok.Disabled.Border)
				} else if foc {
					edge = s.BorderColor(tok.Focus.Ring)
				}
				return s.Of(s.ZIndex(z), bg, edge)
			}),
		)

		cs.cellInputs[i] = cellIn
		ui.OnCleanup(func() {
			if cs.cellInputs[i] == cellIn {
				delete(cs.cellInputs, i)
			}
			if cs.focusedIdx == i {
				cs.focusedIdx = -1
			}
		})

		cs.bindCellEvents(i, draft, cellIn, hub)
	})

	// Paint the single-ring focus border on a passive overlay canvas on
	// hubWrap without touching caller DrawOver on cellIn.
	if hubWrap.Valid() && cellIn != nil && cellIn.Valid() {
		hubWrap.DimDisabled(false)
		type cellRingSnap struct {
			tok     *theme.Tokens
			focused bool
		}
		ringCanvas, _ := paintutil.PassiveCanvas(hubWrap, paintutil.OverlayStyle)
		readRing := paintutil.Bind(func() cellRingSnap {
			return cellRingSnap{
				tok:     cs.tokens.Get(),
				focused: !cs.disabled.Get() && cellIn.Element.Focused(),
			}
		}, ringCanvas)
		if ringCanvas.Valid() {
			ringCanvas.DrawOver(func(p *ui.Painter, r ui.Rect) {
				ringSnap := readRing()
				if p.Disabled() || !ringSnap.focused {
					return
				}
				tok := paintutil.PaintTokens(ringSnap.tok, p.Theme())
				inputframe.PaintFocusBorder(p, r, tok, tok.Radius.Control, false)
			})
		}
	}
}

func (cs *codeSession) bindCellEvents(i int, draft *ui.Signal[string], cellIn *ui.TextInputElement, hub *overlay.InputHub) {
	// Select cell content on focus entry so typing replaces the digit.
	// Post selection so native PointerDown caret placement completes first.
	wasFocused := false
	ui.Watch(cellIn.Element.Focused, func(now, _ bool) {
		if !*cs.alive {
			return
		}
		if now && !wasFocused {
			cs.focusedIdx = i
			cs.c.Post(func() {
				if !*cs.alive || !cellIn.Valid() || !ui.Untrack(cellIn.Element.Focused) {
					return
				}
				if txt := draft.Peek(); len(txt) > 0 {
					cellIn.SetTextSelection(0, len([]rune(txt)))
				}
			})
		} else if !now && cs.focusedIdx == i {
			cs.focusedIdx = -1
		}
		wasFocused = now
	})

	keys := cs.bindCellEdits(i, draft, cellIn, hub)

	// Preedit key guard: prevent candidate navigation/backspace keys
	// from moving focus or clearing neighbors during IME composition.
	cellIn.Element.OnKey(func(ev ui.KeyEvent) bool {
		if !cellIn.Composing() && !keys.Composing(ui.TextKey{Key: ev.Key, Mods: ev.Mods}) {
			return false
		}
		switch ev.Key {
		case ui.KeyBackspace, ui.KeyLeft, ui.KeyRight:
			return true
		}
		return false
	})

	cellIn.OnPaste(func(text string) bool {
		if !*cs.alive || !cs.gate.Peek().CanAct() || cs.readOnly.Peek() {
			return true
		}
		if !mount.FocusedEnabled(cellIn.Element, cs.disabled) {
			return true
		}
		cs.distribute(text, i, cellIn, draft)
		return true
	})

	cellIn.OnTextKey(func(k ui.TextKey) bool {
		if !*cs.alive || !cs.gate.Peek().CanAct() {
			return false
		}
		if cs.readOnly.Peek() {
			// Preserve native read-only selection/copy while suppressing
			// unmodified cross-cell navigation and backspace keys.
			if k.Mods == 0 && (k.Key == ui.KeyLeft || k.Key == ui.KeyRight || k.Key == ui.KeyBackspace) {
				return true
			}
			return false
		}
		if !mount.FocusedEnabled(cellIn.Element, cs.disabled) {
			return false
		}
		if i >= cs.st.peekLen() {
			return false
		}
		towardPrev, towardNext := ui.KeyLeft, ui.KeyRight
		if cs.rtl.Peek() {
			towardPrev, towardNext = towardNext, towardPrev
		}
		keyKind := inputcore.CodeKeyOther
		switch k.Key {
		case ui.KeyBackspace:
			keyKind = inputcore.CodeKeyBackspace
		case towardPrev:
			keyKind = inputcore.CodeKeyPrevious
		case towardNext:
			keyKind = inputcore.CodeKeyNext
		}
		if keyKind == inputcore.CodeKeyOther {
			return false
		}
		// Navigation only inspects the current slot and its two neighbors.
		var neighbors [3]string
		first, last := max(0, i-1), min(cs.st.peekLen(), i+2)
		res := inputcore.EvaluateCodeTextKey(neighbors[:last-first], i-first, keyKind, k.Mods != 0, keys.Composing(k) || ui.Untrack(cellIn.Composing), k.Text() == "")
		if res.FocusTarget >= 0 {
			target := first + res.FocusTarget
			if keyKind == inputcore.CodeKeyBackspace {
				cs.st.SetCell(target, "")
			}
			cs.focusAndSelect(target, false)
		}
		return res.Consumed
	})
}

func (cs *codeSession) bindCellEdits(i int, draft *ui.Signal[string], cellIn *ui.TextInputElement, hub *overlay.InputHub) *overlay.PreeditTracker {
	accepted := cs.st.cellSignal(i)
	var pending, deferred uint64
	var publish func()
	var advanceOnCommit bool
	synced := accepted.Peek()
	syncDraft := func(value string) {
		synced = value
		draft.Set(value)
	}
	ui.Watch(accepted.Get, func(value, _ string) {
		// An observer may have already started the next native edit.
		if publish == nil && value != synced {
			syncDraft(value)
		}
	})
	mode := inputcore.CodeEditReplace
	var focusSession, editSession uint64

	// A host write, including an equal one, supersedes both normalization
	// and focus advance. A new preedit keeps focus until its own commit.
	var advance func()
	afterCommit := func(res inputcore.CodeChangeResult) {
		session := editSession
		if !advanceOnCommit || res.FocusTarget < 0 {
			return
		}
		want := cs.st.getCellVer(i)
		advance = func() {
			if !*cs.alive || !cellIn.Valid() || cs.st.getCellVer(i) != want {
				return
			}
			if focusSession != session || !cs.gate.Peek().CanAct() || cs.readOnly.Peek() || !mount.FocusedEnabled(cellIn.Element, cs.disabled) {
				return
			}
			cs.focusAndSelect(res.FocusTarget, res.Reselect)
		}
		// Let the host react to the accepted value before moving focus.
		cs.c.Post(func() {
			if cs.st.getCellVer(i) == want && advance != nil && cellIn.Valid() && !ui.Untrack(cellIn.Composing) {
				run := advance
				advance = nil
				run()
			}
		})
	}
	finish := func(ver uint64) {
		if !*cs.alive || !cellIn.Valid() || pending != ver || i >= cs.st.peekLen() {
			return
		}
		if cs.st.getCellVer(i) != ver || !cs.gate.Peek().CanAct() || cs.readOnly.Peek() {
			pending = 0
			syncDraft(accepted.Peek())
			return
		}
		if ui.Untrack(cellIn.Composing) {
			deferred = ver
			return
		}
		pending = 0
		before, raw := accepted.Peek(), draft.Peek()
		// Only the newly inserted text belongs to this commit. A full
		// replacement may itself start or end with the original digit.
		var retained bool
		switch mode {
		case inputcore.CodeEditPrepend:
			raw, retained = strings.CutSuffix(raw, before)
		case inputcore.CodeEditAuto:
			raw, retained = strings.CutPrefix(raw, before)
		}
		mode = inputcore.CodeEditReplace
		cells := cs.st.peekCells()
		cells[i] = raw
		res := inputcore.ApplyCodeCellChange(cells, i, before, cs.coreOpts, true, inputcore.CodeEditReplace)
		if retained && before != "" && cells[i] == "" {
			syncDraft(before)
			return
		}
		// The native field follows draft in an effect. When normalizing,
		// wait for that effect before notifying host observers, which may
		// immediately start a new edit or composition.
		if draft.Peek() != cells[i] {
			// Blur handlers can edit other slots before the draft effect.
			// Publish only changes that the host has not superseded.
			type change struct {
				index   int
				version uint64
				value   string
			}
			var changes []change
			for j, value := range cells {
				if value != cs.st.cells[j].Peek() {
					changes = append(changes, change{j, cs.st.getCellVer(j), value})
				}
			}
			publish = func() {
				if cs.st.getCellVer(i) != ver {
					syncDraft(accepted.Peek())
					return
				}
				for _, edit := range changes {
					if cs.st.getCellVer(edit.index) == edit.version {
						cs.st.SetCell(edit.index, edit.value)
					}
				}
				afterCommit(res)
			}
			syncDraft(cells[i])
		} else {
			synced = cells[i]
			cs.st.writeCells(cells)
			afterCommit(res)
		}
	}
	schedule := func(fromText bool) {
		publish = nil
		advanceOnCommit = fromText
		advance = nil
		deferred = 0
		ver := cs.st.bumpCellVer(i)
		pending = ver
		editSession = focusSession
		cs.c.Post(func() { finish(ver) })
	}
	var typing bool
	keys := overlay.TrackPreeditOn(cellIn, hub, func(ev ui.InputEvent, _ bool) {
		typing = false
		if ev.Kind != ui.InputText || ev.Text == "" || !*cs.alive || !cs.gate.Peek().CanAct() || cs.readOnly.Peek() {
			return
		}
		// Paste is handled separately. Only text delivered to the native
		// field may advance focus, even if history emits OnChange too.
		typing = true
		cs.c.Post(func() { typing = false })
		start, end := cellIn.TextSelection()
		text := draft.Peek()
		switch {
		case start == 0 && end == utf8.RuneCountInString(text):
			mode = inputcore.CodeEditReplace
			// Equal replacements do not cause a native OnChange.
			if len(text) == 1 && ev.Text == text {
				var q inputcore.CodePasteQueue
				if q.Queue(text, i, cs.coreOpts) {
					schedule(true)
				}
			}
		case pending == 0 && start == 0 && end == 0:
			mode = inputcore.CodeEditPrepend
		case pending == 0 && start == end:
			mode = inputcore.CodeEditAuto
		}
	})
	// On blur the native editor commits preedit without an InputText event.
	// Its draft still holds the unselected digit at composition start.
	var preedit bool
	ui.Watch(cellIn.Composing, func(composing, _ bool) {
		preedit = composing
		if composing {
			mode = inputcore.CodeEditReplace
			if draft.Peek() != "" {
				start, _ := cellIn.TextSelection()
				if start == 0 {
					mode = inputcore.CodeEditPrepend
				} else {
					mode = inputcore.CodeEditAuto
				}
			}
			return
		}
		if deferred != 0 {
			ver := deferred
			deferred = 0
			finish(ver)
		} else if advance != nil {
			run := advance
			advance = nil
			run()
		}
	})
	cellIn.Element.OnFocusLeave(func() {
		focusSession++
		// The destination has received focus, but its click has yet to run.
		if pending != 0 {
			finish(pending)
		}
	})
	cellIn.OnChange(func() {
		if !typing && !preedit {
			mode = inputcore.CodeEditReplace
		}
		schedule(typing)
		// Touch dispatches the click before transferring focus.
		if preedit && !typing && !ui.Untrack(cellIn.Composing) && ui.Untrack(cellIn.Element.Focused) {
			finish(pending)
		}
		typing = false
	})
	// A host watcher can change accepted again before this sync runs.
	// A repeated digit can normalize back to the last observed value in
	// one batch. Finish the commit even when that value compares equal.
	ui.WatchFunc(draft.Get, func(value, _ string) {
		if publish != nil {
			run := publish
			publish = nil
			run()
		} else if pending == 0 && value != synced && value != accepted.Peek() {
			mode = inputcore.CodeEditReplace
			schedule(false)
		}
	}, nil)

	return keys
}
