package codeinput

import (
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
		cellLast:   map[int]cellEdit{},
		focusedIdx: -1,
	}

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

// cellEdit keeps the last synchronized text and the selection that started
// a batch of edits awaiting normalization. Synchronizing the cell ends the batch.
type cellEdit struct {
	text string
	mode inputcore.CodeEditMode
}

type codeSession struct {
	c        *ui.Context
	st       *State
	o        Options
	coreOpts inputcore.CodeOptions
	tokens   ui.Reader[*theme.Tokens]
	disabled ui.Reader[bool]
	readOnly ui.Reader[bool]
	rtl      ui.Reader[bool]
	alive    *bool

	cellInputs map[int]*ui.TextInputElement
	cellLast   map[int]cellEdit
	focusedIdx int
}

func (cs *codeSession) focusAndSelect(target int, reselect bool) {
	if target < 0 || !*cs.alive || cs.disabled.Peek() {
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

func (cs *codeSession) syncLastVals() {
	n := cs.st.peekLen()
	for j := range n {
		if sig := cs.st.cellSignal(j); sig != nil {
			cs.cellLast[j] = cellEdit{text: sig.Peek()}
		}
	}
}

func (cs *codeSession) distribute(text string, at int) {
	if !*cs.alive || cs.disabled.Peek() || cs.readOnly.Peek() {
		return
	}
	cells := cs.st.peekCells()
	if len(cells) == 0 {
		return
	}
	target, reselect := inputcore.PasteCode(cells, text, at, cs.focusedIdx, cs.coreOpts)
	if target < 0 {
		return
	}
	cs.st.writeCells(cells)
	cs.syncLastVals()
	cs.focusAndSelect(target, reselect)
}

func (cs *codeSession) mountCell(i int) {
	cellSig := cs.st.cellSignal(i)
	if cellSig == nil {
		return
	}
	cs.cellLast[i] = cellEdit{text: cellSig.Peek()}

	hub := overlay.NewInputHub()
	var cellIn *ui.TextInputElement

	// Mount cell inside InputHub so IME preedit is tracked cleanly
	// without touching caller ObserveInput.
	hubWrap := hub.Wrap(func() {
		cellIn = input.StyleInput(ui.TextInputBase(cellSig))
		inputframe.StopCaretOnCleanup(cellIn)
		cellIn.Element.Label(func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(cs.c), "codePosition", map[string]any{
				"label":    prop.ReadText(cs.o.Label),
				"position": i + 1,
			})
		}).FocusRing(false).DimDisabled(false)
		if cs.o.ReadOnly != nil {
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
				}
				return s.Of(s.ZIndex(z), bg, edge)
			}),
		)

		cs.cellInputs[i] = cellIn
		ui.OnCleanup(func() {
			if cs.cellInputs[i] == cellIn {
				delete(cs.cellInputs, i)
			}
			delete(cs.cellLast, i)
			if cs.focusedIdx == i {
				cs.focusedIdx = -1
			}
		})

		cs.bindCellEvents(i, cellSig, cellIn, hub)
	})

	// Paint the outer focus ring on an unclipped passive overlay canvas on
	// hubWrap so Light, Dark, and Pure-Black OLED rings remain crisp and
	// never touch caller DrawOver on cellIn.
	if hubWrap.Valid() && cellIn != nil && cellIn.Valid() {
		hubWrap.DimDisabled(false)
		type cellRingSnap struct {
			tok     *theme.Tokens
			focused bool
		}
		ringCanvas, _ := paintutil.PassiveCanvas(hubWrap, paintutil.CanvasStyle)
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
				tok.PaintFocusRing(p, r, tok.Radius.Control, false)
			})
		}
	}
}

func (cs *codeSession) bindCellEvents(i int, cellSig *ui.Signal[string], cellIn *ui.TextInputElement, hub *overlay.InputHub) {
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
				if txt := cellSig.Peek(); len(txt) > 0 {
					cellIn.SetTextSelection(0, len([]rune(txt)))
				}
			})
		} else if !now && cs.focusedIdx == i {
			cs.focusedIdx = -1
		}
		wasFocused = now
	})

	// Per-cell edit version & IME deferred commit tracking.
	hadPreedit := false
	var lastUserEditVer uint64
	var deferredVal string
	var deferredVer uint64
	var nextMode inputcore.CodeEditMode
	hasDeferred := false

	// Track external programmatic mutations to cellSig (including while
	// focused) without clobbering prevVal during a pending user edit.
	ui.Watch(cellSig.Get, func(v, _ string) {
		if !*cs.alive {
			return
		}
		if cs.st.getCellVer(i) != lastUserEditVer {
			cs.cellLast[i] = cellEdit{text: v}
		}
	})

	applyCellEdit := func(expectedVer uint64) {
		if !*cs.alive || cs.disabled.Peek() || cs.readOnly.Peek() {
			return
		}
		if i >= cs.st.peekLen() || cs.st.getCellVer(i) != expectedVer {
			return
		}
		// Separate content normalization from focus advance: if focus moved
		// away before c.Post ran, still normalize invalid natively-typed
		// text in this slot without stealing focus back.
		stillFocused := cellIn.Valid() && ui.Untrack(cellIn.Element.Focused)
		if stillFocused && !mount.FocusedEnabled(cellIn.Element, cs.disabled) {
			return
		}
		edit := cs.cellLast[i]
		cells := cs.st.peekCells()
		res := inputcore.ApplyCodeCellChange(cells, i, edit.text, cs.coreOpts, stillFocused, edit.mode)
		cs.st.writeCells(cells)
		cs.syncLastVals()
		if stillFocused && res.FocusTarget >= 0 {
			cs.focusAndSelect(res.FocusTarget, res.Reselect)
		}
	}

	keys := overlay.TrackPreeditOn(cellIn, hub, func(ev ui.InputEvent, marked bool) {
		if !*cs.alive {
			return
		}
		nextMode = inputcore.CodeEditAuto
		hadPreedit = hadPreedit || marked
		if ev.Kind == ui.InputText {
			// The native editor can fold line breaks before OnChange. Inspect
			// both ends of the selection while it still describes the old text.
			if i == cs.st.peekLen()-1 && ev.Text != "" && !cs.disabled.Peek() && !cs.readOnly.Peek() {
				start, end := cellIn.TextSelection()
				before := cellSig.Peek()
				switch {
				case start == 0 && end == utf8.RuneCountInString(before):
					// An equal replacement may coalesce without OnChange.
					if ev.Text != before {
						nextMode = inputcore.CodeEditReplace
					}
				case start == 0 && end == 0:
					nextMode = inputcore.CodeEditPrepend
				}
			}
			sameChar := hadPreedit && len(ev.Text) == 1 && ev.Text == cellSig.Peek()
			hadPreedit = false
			if sameChar {
				// Replacing a selected digit with the same digit coalesces
				// without firing OnChange; schedule focus advance once
				// preedit finishes, invalidated by any newer cell version.
				val := ev.Text
				sameVer := cs.st.getCellVer(i)
				cs.c.Post(func() {
					if !*cs.alive || cs.disabled.Peek() || cs.readOnly.Peek() {
						return
					}
					if cs.st.getCellVer(i) != sameVer {
						return
					}
					if cellIn.Valid() && !ui.Untrack(cellIn.Composing) && cellSig.Peek() == val {
						applyCellEdit(sameVer)
					}
				})
			}
		}
	})

	// Replay deferred commit once composition ends on this cell,
	// provided no host write or newer edit superseded deferredVer.
	ui.Watch(cellIn.Composing, func(composing, _ bool) {
		if !*cs.alive {
			return
		}
		if !composing && hasDeferred {
			want := deferredVal
			wantVer := deferredVer
			hasDeferred = false
			deferredVal = ""
			deferredVer = 0
			if cs.st.getCellVer(i) == wantVer && cellSig.Peek() == want && want != "" {
				applyCellEdit(wantVer)
			}
		}
	})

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
		if !*cs.alive || cs.disabled.Peek() || cs.readOnly.Peek() {
			return true
		}
		if !mount.FocusedEnabled(cellIn.Element, cs.disabled) {
			return true
		}
		cs.distribute(text, i)
		return true
	})

	cellIn.OnTextKey(func(k ui.TextKey) bool {
		if !*cs.alive || cs.disabled.Peek() {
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
		cells := cs.st.peekCells()
		res := inputcore.EvaluateCodeTextKey(cells, i, keyKind, k.Mods != 0, keys.Composing(k) || ui.Untrack(cellIn.Composing), k.Text() == "")
		if res.Consumed && keyKind == inputcore.CodeKeyBackspace && res.FocusTarget >= 0 {
			cs.st.writeCells(cells)
			cs.syncLastVals()
		}
		if res.FocusTarget >= 0 {
			cs.focusAndSelect(res.FocusTarget, false)
		}
		return res.Consumed
	})

	cellIn.Element.OnChange(func() {
		if !*cs.alive || cs.disabled.Peek() || cs.readOnly.Peek() {
			return
		}
		// Capture cell content and bump the monotonic edit version BEFORE
		// any reactive flush so synchronous watchers calling st.SetCell or
		// moving focus during this batch are never confused with user input.
		// Defer normalization and focus advance until the frame turn so an
		// immediately following IME TextComposition in the same event batch
		// keeps focus on this cell until preedit finishes.
		// A later keystroke before Post belongs to the same edit. Only a
		// full replacement can supersede its original insertion position.
		edit := cs.cellLast[i]
		if cs.st.getCellVer(i) != lastUserEditVer || edit.mode == inputcore.CodeEditAuto || nextMode == inputcore.CodeEditReplace {
			edit.mode = nextMode
		}
		cs.cellLast[i] = edit
		nextMode = inputcore.CodeEditAuto
		editVer := cs.st.bumpCellVer(i)
		lastUserEditVer = editVer
		capturedVal := cellSig.Peek()
		cs.c.Post(func() {
			if !*cs.alive || cs.disabled.Peek() || cs.readOnly.Peek() {
				return
			}
			if !cellIn.Valid() || i >= cs.st.peekLen() {
				return
			}
			if cs.st.getCellVer(i) != editVer || cellSig.Peek() != capturedVal {
				return
			}
			if ui.Untrack(cellIn.Composing) {
				if capturedVal != "" {
					hasDeferred = true
					deferredVal = capturedVal
					deferredVer = editVer
				} else {
					cs.cellLast[i] = cellEdit{}
				}
				return
			}
			applyCellEdit(editVer)
		})
	})
}
