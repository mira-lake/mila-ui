package input

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// CodeInputState retains one reactive set of verification-code slots.
// Keep one per original field/window. All methods are nil-receiver and
// zero-value safe. No previous drafts or timers are created.
type CodeInputState struct {
	cells   []*ui.Signal[string]
	cellVer []uint64
	count   *ui.Signal[int]
	rev     *ui.Signal[uint64]
}

// NewCodeInput returns an empty code with length slots. Length must be positive.
func NewCodeInput(length int) *CodeInputState {
	if length < 1 {
		panic("mila: code input length must be positive")
	}
	cells := make([]*ui.Signal[string], length)
	for i := range cells {
		cells[i] = ui.NewSignal("")
	}
	return &CodeInputState{
		cells:   cells,
		cellVer: make([]uint64, length),
		count:   ui.NewSignal(length),
		rev:     ui.NewSignal(uint64(1)),
	}
}

func (st *CodeInputState) ensureInit() bool {
	if st == nil {
		return false
	}
	if st.count == nil {
		st.count = ui.NewSignal(len(st.cells))
	}
	if st.rev == nil {
		st.rev = ui.NewSignal(uint64(1))
	}
	for len(st.cellVer) < len(st.cells) {
		st.cellVer = append(st.cellVer, 0)
	}
	return true
}

func (st *CodeInputState) bumpCellVer(i int) uint64 {
	if !st.ensureInit() || i < 0 || i >= len(st.cells) {
		return 0
	}
	st.cellVer[i]++
	return st.cellVer[i]
}

func (st *CodeInputState) bumpAllCellVers() {
	if !st.ensureInit() {
		return
	}
	for i := range st.cellVer {
		st.cellVer[i]++
	}
}

func (st *CodeInputState) getCellVer(i int) uint64 {
	if st == nil || i < 0 || i >= len(st.cellVer) {
		return 0
	}
	return st.cellVer[i]
}

func (st *CodeInputState) peekLen() int {
	if st == nil || st.count == nil {
		return 0
	}
	n := st.count.Peek()
	if n < 0 {
		return 0
	}
	if n > len(st.cells) {
		return len(st.cells)
	}
	return n
}

func (st *CodeInputState) cellSignal(i int) *ui.Signal[string] {
	if st == nil || i < 0 || i >= len(st.cells) {
		return nil
	}
	return st.cells[i]
}

// Len returns the active slot count (tracked). Returns 0 for nil or zero-value state.
func (st *CodeInputState) Len() int {
	if !st.ensureInit() {
		return 0
	}
	n := st.count.Get()
	if n < 0 {
		return 0
	}
	if n > len(st.cells) {
		return len(st.cells)
	}
	return n
}

// Cell returns the value in slot i (tracked), or "" if nil or out of bounds.
func (st *CodeInputState) Cell(i int) string {
	if !st.ensureInit() {
		return ""
	}
	n := st.count.Get()
	if i < 0 || i >= n || i >= len(st.cells) {
		return ""
	}
	return st.cells[i].Get()
}

// Cells returns a snapshot copy of all active slots (tracked).
func (st *CodeInputState) Cells() []string {
	if !st.ensureInit() {
		return nil
	}
	n := st.Len()
	if n == 0 {
		return nil
	}
	out := make([]string, n)
	for i := range n {
		out[i] = st.cells[i].Get()
	}
	return out
}

func (st *CodeInputState) peekCells() []string {
	n := st.peekLen()
	if n == 0 {
		return nil
	}
	out := make([]string, n)
	for i := range n {
		out[i] = st.cells[i].Peek()
	}
	return out
}

// SetCell sets slot i to v when i is within the active slot range.
func (st *CodeInputState) SetCell(i int, v string) {
	if st == nil || st.count == nil {
		return
	}
	n := st.peekLen()
	if i < 0 || i >= n || i >= len(st.cells) {
		return
	}
	st.cells[i].Set(v)
	st.bumpCellVer(i)
	if st.rev != nil {
		st.rev.Set(st.rev.Peek() + 1)
	}
}

// SetCells replaces the active slots and contents.
func (st *CodeInputState) SetCells(cells []string) {
	if !st.ensureInit() {
		return
	}
	oldLen := st.peekLen()
	n := len(cells)
	for len(st.cells) < n {
		st.cells = append(st.cells, ui.NewSignal(""))
		st.cellVer = append(st.cellVer, 0)
	}
	for i := range n {
		st.cells[i].Set(cells[i])
	}
	for i := n; i < oldLen && i < len(st.cells); i++ {
		st.cells[i].Set("")
	}
	st.bumpAllCellVers()
	st.count.Set(n)
	st.rev.Set(st.rev.Peek() + 1)
}

// Resize changes the active slot count while preserving existing prefix values.
func (st *CodeInputState) Resize(length int) {
	if !st.ensureInit() {
		return
	}
	if length < 0 {
		length = 0
	}
	oldLen := st.peekLen()
	for len(st.cells) < length {
		st.cells = append(st.cells, ui.NewSignal(""))
		st.cellVer = append(st.cellVer, 0)
	}
	for i := length; i < oldLen && i < len(st.cells); i++ {
		st.cells[i].Set("")
	}
	st.bumpAllCellVers()
	st.count.Set(length)
	st.rev.Set(st.rev.Peek() + 1)
}

// Clear empties all active slots without changing the slot count.
func (st *CodeInputState) Clear() {
	if st == nil || st.count == nil {
		return
	}
	n := st.peekLen()
	for i := range n {
		st.cells[i].Set("")
	}
	st.bumpAllCellVers()
	if st.rev != nil {
		st.rev.Set(st.rev.Peek() + 1)
	}
}

func (st *CodeInputState) writeCells(cells []string) {
	n := min(len(cells), st.peekLen())
	for i := range n {
		if st.cells[i].Peek() != cells[i] {
			st.cells[i].Set(cells[i])
			st.bumpCellVer(i)
		}
	}
	if st.rev != nil {
		st.rev.Set(st.rev.Peek() + 1)
	}
}

// Value joins the current active slots (tracked); Complete distinguishes a full
// code from holes.
func (st *CodeInputState) Value() string {
	cells := st.Cells()
	if len(cells) == 0 {
		return ""
	}
	return strings.Join(cells, "")
}

// Complete reports whether there is at least one active slot and every slot
// contains exactly one byte (tracked). CodeInput normalizes interactive input
// to ASCII; directly assigned cells remain caller-owned and are not validated
// as digits here.
func (st *CodeInputState) Complete() bool {
	return inputcore.CodeComplete(st.Cells())
}

// CodeInputOptions selects decimal digits or ASCII letters/digits. Uppercase
// implies alphanumeric. The component never sends, verifies or automatically
// submits a completed code. Disabled/read-only suppress editing and focus moves.
// Optional *Func fields override their static counterparts reactively when non-nil.
type CodeInputOptions struct {
	Label            string
	LabelFunc        func() string
	Alphanumeric     bool
	AlphanumericFunc func() bool
	Uppercase        bool
	UppercaseFunc    func() bool
	Disabled         bool
	DisabledFunc     func() bool
	ReadOnly         bool
	ReadOnlyFunc     func() bool
	// StateFunc optionally swaps the bound *CodeInputState reactively while mounted.
	StateFunc func() *CodeInputState
}

var codeRootBase = s.Of(
	s.Direction(s.Horizontal),
	s.Gap(8),
	s.MinWidth(0),
)

// CodeInput composes real native editors. Paste distributes a normalized code;
// a full-length paste starts at the first slot, a short paste at the current one.
// Typing advances, empty Backspace clears/returns to the prior slot, and arrows
// move between slots. Native editors retain selection/clipboard/undo per slot;
// programmatic distribution is not advertised as one atomic cross-slot undo.
// Passing a nil state renders a disabled empty group without panicking.
func CodeInput(state *CodeInputState, o CodeInputOptions) ui.Element {
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	var readState func() *CodeInputState
	if o.StateFunc != nil {
		m := ui.NewMemo(o.StateFunc)
		readState = m.Get
	} else {
		readState = func() *CodeInputState { return state }
	}

	readLabel, labelDyn := readers.Option(o.Label, o.LabelFunc)
	readAlpha, _ := readers.Option(o.Alphanumeric, o.AlphanumericFunc)
	readUpper, _ := readers.Option(o.Uppercase, o.UppercaseFunc)
	readOwnDis, ownDisDyn := readers.Option(o.Disabled, o.DisabledFunc)
	readRO, _ := readers.Option(o.ReadOnly, o.ReadOnlyFunc)

	ownerGenSig := ui.NewSignal(uint64(1)).OwnedWrite()
	curOwner := ui.Untrack(readState)
	var curOwnerBox ui.Element
	winHidden := c.WindowHidden()

	if o.StateFunc != nil {
		ui.Watch(func() *CodeInputState {
			_ = winHidden.Get()
			return readState()
		}, func(next, _ *CodeInputState) {
			if !alive || next == curOwner {
				return
			}
			curOwner = next
			evictFocusBeforeSwap(curOwnerBox)
			ownerGenSig.Set(ownerGenSig.Peek() + 1)
		})
	}

	root := ui.Row().BaseStyle(codeRootBase).Role(ui.RoleGroup).DimDisabled(false)
	if labelDyn {
		root.Label(readLabel)
	} else if o.Label != "" {
		root.Label(o.Label)
	}
	if ownDisDyn || o.StateFunc != nil {
		root.Disabled(func() bool {
			return readOwnDis() || readState() == nil
		})
	} else if o.Disabled || state == nil {
		root.Disabled(true)
	}

	probe := attachDisabledProbe(root, true, func() bool {
		return readOwnDis() || readState() == nil
	}, nil)
	tokens := probe.Tokens()
	rtlReader := mount.WatchRTL(c, root)

	disabledMemo := ui.NewMemo(func() bool {
		return readOwnDis() || readState() == nil || probe.Get()
	})
	isDisabledNow := func() bool {
		return ui.Untrack(readOwnDis) || ui.Untrack(readState) == nil || probe.Peek()
	}
	readOnlyMemo := ui.NewMemo(readRO)

	renderState := func(gen uint64) {
		st := ui.Untrack(readState)
		if st == nil {
			return
		}
		var pasteQueue inputcore.CodePasteQueue
		cellInputs := map[int]*ui.TextInputElement{}
		cellLastVal := map[int]string{}
		focusedIdx := -1

		focusAndSelect := func(target int, reselect bool) {
			if target < 0 || !alive || ownerGenSig.Peek() != gen || isDisabledNow() {
				return
			}
			targetIn := cellInputs[target]
			if targetIn == nil || !targetIn.Valid() {
				return
			}
			wasAlready := ui.Untrack(targetIn.Element.Focused)
			targetIn.Element.Focus()
			focusedIdx = target
			if !wasAlready || reselect {
				if sig := st.cellSignal(target); sig != nil {
					txt := sig.Peek()
					targetIn.SetTextSelection(0, len([]rune(txt)))
				}
			}
		}

		syncLastVals := func() {
			n := st.peekLen()
			for j := range n {
				if sig := st.cellSignal(j); sig != nil {
					cellLastVal[j] = sig.Peek()
				}
			}
		}

		distributeNow := func(code string, at int) {
			if !alive || ownerGenSig.Peek() != gen || isDisabledNow() || readOnlyMemo.Peek() {
				return
			}
			cells := st.peekCells()
			if len(cells) == 0 {
				return
			}
			target, reselect := inputcore.DistributeCode(cells, code, at, focusedIdx)
			if target < 0 {
				return
			}
			st.writeCells(cells)
			syncLastVals()
			focusAndSelect(target, reselect)
		}

		// Slot indices memo so ui.For mounts/unmounts only added/removed cells
		// without recreating existing slots on Resize.
		indicesMemo := ui.NewMemoFunc(func() []int {
			n := st.Len()
			if n <= 0 {
				return nil
			}
			out := make([]int, n)
			for i := range n {
				out[i] = i
			}
			return out
		}, slices.Equal)

		ui.For(indicesMemo, func(i int) int { return i }, func(i int) {
			cellSig := st.cellSignal(i)
			if cellSig == nil {
				return
			}
			cellLastVal[i] = cellSig.Peek()

			hub := overlay.NewInputHub()
			var cellIn *ui.TextInputElement

			// Mount cell inside InputHub so IME preedit is tracked cleanly
			// without touching caller ObserveInput.
			hubWrap := hub.Wrap(func() {
				cellIn = StyleInput(ui.TextInputBase(cellSig))
				stopCaretOnCleanup(cellIn)
				cellIn.Element.Label(func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "codePosition", map[string]any{
						"label":    readLabel(),
						"position": i + 1,
					})
				}).FocusRing(false).DimDisabled(false)
				cellIn.ReadOnly(readOnlyMemo)

				cellIn.Element.Style(
					s.Width(40),
					s.Padding(0, 6),
					s.TextAlign(s.Center),
					s.FontFeatures("tnum"),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						dis := disabledMemo.Get()
						ro := readOnlyMemo.Get()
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

				cellInputs[i] = cellIn
				ui.OnCleanup(func() {
					if cellInputs[i] == cellIn {
						delete(cellInputs, i)
					}
					delete(cellLastVal, i)
					if focusedIdx == i {
						focusedIdx = -1
					}
				})

				// Select cell content on focus entry so typing replaces the digit.
				// Post selection so native PointerDown caret placement completes first.
				wasFocused := false
				ui.Watch(cellIn.Element.Focused, func(now, _ bool) {
					if !alive || ownerGenSig.Peek() != gen {
						return
					}
					if now && !wasFocused {
						focusedIdx = i
						c.Post(func() {
							if !alive || ownerGenSig.Peek() != gen || !cellIn.Valid() || !ui.Untrack(cellIn.Element.Focused) {
								return
							}
							if txt := cellSig.Peek(); len(txt) > 0 {
								cellIn.SetTextSelection(0, len([]rune(txt)))
							}
						})
					} else if !now && focusedIdx == i {
						focusedIdx = -1
					}
					wasFocused = now
				})

				// Per-cell edit version & IME deferred commit tracking.
				hadPreedit := false
				var lastUserEditVer uint64
				var deferredVal string
				var deferredVer uint64
				hasDeferred := false

				// Track external programmatic mutations to cellSig (including while
				// focused) without clobbering prevVal during a pending user edit.
				ui.Watch(cellSig.Get, func(v, _ string) {
					if !alive || ownerGenSig.Peek() != gen {
						return
					}
					if st.getCellVer(i) != lastUserEditVer {
						cellLastVal[i] = v
					}
				})

				applyCellEdit := func(expectedVer uint64) {
					if !alive || ownerGenSig.Peek() != gen || isDisabledNow() || readOnlyMemo.Peek() {
						return
					}
					if i >= st.peekLen() || st.getCellVer(i) != expectedVer {
						return
					}
					// Separate content normalization from focus advance: if focus moved
					// away before c.Post ran, still normalize invalid natively-typed
					// text in this slot without stealing focus back.
					stillFocused := cellIn.Valid() && ui.Untrack(cellIn.Element.Focused)
					if stillFocused {
						if !mount.FocusedEnabled(cellIn.Element, probe) {
							return
						}
					} else {
						ui.Flush()
						if isDisabledNow() || readOnlyMemo.Peek() || i >= st.peekLen() || st.getCellVer(i) != expectedVer {
							return
						}
					}
					prevVal := cellLastVal[i]
					cells := st.peekCells()
					coreOpts := inputcore.CodeOptions{
						Alphanumeric: ui.Untrack(readAlpha),
						Uppercase:    ui.Untrack(readUpper),
					}
					res := inputcore.ApplyCodeCellChange(cells, i, prevVal, coreOpts, stillFocused)
					st.writeCells(cells)
					syncLastVals()
					if stillFocused && res.FocusTarget >= 0 {
						focusAndSelect(res.FocusTarget, res.Reselect)
					}
				}

				keys := overlay.TrackPreeditOn(cellIn, hub, func(ev ui.InputEvent, marked bool) {
					if !alive || ownerGenSig.Peek() != gen {
						return
					}
					hadPreedit = hadPreedit || marked
					if ev.Kind == ui.InputText {
						sameChar := hadPreedit && len(ev.Text) == 1 && ev.Text == cellSig.Peek()
						hadPreedit = false
						if sameChar {
							// Replacing a selected digit with the same digit coalesces
							// without firing OnChange; schedule focus advance once
							// preedit finishes, invalidated by any newer cell version.
							val := ev.Text
							sameVer := st.getCellVer(i)
							c.Post(func() {
								if !alive || ownerGenSig.Peek() != gen || isDisabledNow() || readOnlyMemo.Peek() {
									return
								}
								if st.getCellVer(i) != sameVer {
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
					if !alive || ownerGenSig.Peek() != gen {
						return
					}
					if !composing && hasDeferred {
						want := deferredVal
						wantVer := deferredVer
						hasDeferred = false
						deferredVal = ""
						deferredVer = 0
						if st.getCellVer(i) == wantVer && cellSig.Peek() == want && want != "" {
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
					if !alive || ownerGenSig.Peek() != gen || isDisabledNow() || readOnlyMemo.Peek() {
						return true
					}
					if !mount.FocusedEnabled(cellIn.Element, probe) {
						return true
					}
					coreOpts := inputcore.CodeOptions{
						Alphanumeric: ui.Untrack(readAlpha),
						Uppercase:    ui.Untrack(readUpper),
					}
					if !pasteQueue.Queue(text, i, coreOpts) {
						return true
					}
					if code, at, ok := pasteQueue.Take(); ok {
						distributeNow(code, at)
					}
					return true
				})

				cellIn.OnTextKey(func(k ui.TextKey) bool {
					if !alive || ownerGenSig.Peek() != gen || isDisabledNow() {
						return false
					}
					if readOnlyMemo.Peek() {
						// Preserve native read-only selection/copy while suppressing
						// unmodified cross-cell navigation and backspace keys.
						if k.Mods == 0 && (k.Key == ui.KeyLeft || k.Key == ui.KeyRight || k.Key == ui.KeyBackspace) {
							return true
						}
						return false
					}
					if !mount.FocusedEnabled(cellIn.Element, probe) {
						return false
					}
					if i >= st.peekLen() {
						return false
					}
					towardPrev, towardNext := ui.KeyLeft, ui.KeyRight
					if rtlReader.Peek() {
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
					cells := st.peekCells()
					res := inputcore.EvaluateCodeTextKey(cells, i, keyKind, k.Mods != 0, keys.Composing(k) || ui.Untrack(cellIn.Composing), k.Text() == "")
					if res.Consumed && keyKind == inputcore.CodeKeyBackspace && res.FocusTarget >= 0 {
						st.writeCells(cells)
						syncLastVals()
					}
					if res.FocusTarget >= 0 {
						focusAndSelect(res.FocusTarget, false)
					}
					return res.Consumed
				})

				cellIn.Element.OnChange(func() {
					if !alive || ownerGenSig.Peek() != gen || isDisabledNow() || readOnlyMemo.Peek() {
						return
					}
					// Capture cell content and bump the monotonic edit version BEFORE
					// any reactive flush so synchronous watchers calling st.SetCell or
					// moving focus during this batch are never confused with user input.
					// Defer normalization and focus advance until the frame turn so an
					// immediately following IME TextComposition in the same event batch
					// keeps focus on this cell until preedit finishes.
					editVer := st.bumpCellVer(i)
					lastUserEditVer = editVer
					capturedVal := cellSig.Peek()
					c.Post(func() {
						if !alive || ownerGenSig.Peek() != gen || isDisabledNow() || readOnlyMemo.Peek() {
							return
						}
						if !cellIn.Valid() || i >= st.peekLen() {
							return
						}
						if st.getCellVer(i) != editVer || cellSig.Peek() != capturedVal {
							return
						}
						if ui.Untrack(cellIn.Composing) {
							if capturedVal != "" {
								hasDeferred = true
								deferredVal = capturedVal
								deferredVer = editVer
							} else {
								cellLastVal[i] = ""
							}
							return
						}
						applyCellEdit(editVer)
					})
				})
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
						tok:     tokens.Get(),
						focused: !disabledMemo.Get() && cellIn.Element.Focused(),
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
		})
	}

	root.Children(func() {
		if o.StateFunc != nil {
			ui.DynamicOn(ownerGenSig.Get, func(gen uint64) {
				box := ui.Row().BaseStyle(codeRootBase).DimDisabled(false)
				curOwnerBox = box
				ui.OnCleanup(func() {
					if curOwnerBox == box {
						curOwnerBox = ui.Element{}
					}
				})
				box.Children(func() {
					renderState(gen)
				})
			})
		} else {
			renderState(1)
		}
	})

	return root
}
