package picker

import (
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

// swappableQueryEditor keeps a single stable *ui.TextInputElement backed by a
// ui.TextBuffer synchronized to the active external query signal (or an
// internal fallback when query is nil). Switching query owners clears undo
// history, collapses stale text selection, drops active IME composition, blurs
// the editor without modifying caller-owned Disabled state, and notifies onSwap
// so the enclosing combobox can close and discard the prior draft.
type swappableQueryEditor struct {
	input              *ui.TextInputElement
	buf                *ui.TextBuffer
	preedit            *overlay.PreeditTracker
	hub                *overlay.InputHub
	ownerBox           ui.Element
	quietSync          bool
	swapping           bool
	readOrigQuery      func() *ui.Signal[string]
	onSwap             func(prev *ui.Signal[string])
	fallback           *ui.Signal[string]
	curOwner           *ui.Signal[string]
	lastBufVer         uint64
	pendingCollapseVer uint64
	alive              *bool
}

func mountSwappableQueryEditor(
	readOrigQuery func() *ui.Signal[string],
	onUserEdit func(text string),
	onSwap func(prev *ui.Signal[string]),
	onInputEvent func(ev ui.InputEvent, marked bool),
) *swappableQueryEditor {
	alive := true
	ui.OnCleanup(func() { alive = false })

	fallback := ui.NewSignal("").OwnedWrite()
	curOwner := ui.Untrack(readOrigQuery)
	initSig := fallback
	if curOwner != nil {
		initSig = curOwner
	}
	buf := ui.NewTextBuffer(initSig.Peek())
	ed := &swappableQueryEditor{
		buf:           buf,
		hub:           overlay.NewInputHub(),
		readOrigQuery: readOrigQuery,
		onSwap:        onSwap,
		fallback:      fallback,
		curOwner:      curOwner,
		lastBufVer:    buf.Version(),
		alive:         &alive,
	}

	commitBoundEdit := func() {
		if !*ed.alive {
			return
		}
		if ed.syncOwnerIfNeeded() {
			// The buffer edit targeted a stale owner before the batched owner
			// watcher ran; discard the stale draft and keep the new owner intact.
			return
		}
		ed.lastBufVer = buf.Version()
		txt := buf.String()
		sig := ed.boundSignal()
		if sig.Peek() != txt {
			sig.Set(txt)
		}
		if !ed.quietSync && onUserEdit != nil {
			onUserEdit(txt)
		}
	}

	ed.ownerBox = ed.hub.Wrap(func() {
		in := ui.TextInputBufferBase(buf)
		ed.input = in
		ed.preedit = overlay.TrackPreeditOn(in, ed.hub, onInputEvent)
		in.Element.ObserveInput(func(ui.InputEvent) {
			if *ed.alive {
				ed.syncOwnerIfNeeded()
			}
		})
		in.Element.OnChange(commitBoundEdit)
	})

	ui.Watch(buf.Edits, func(ver, _ uint64) {
		if !*ed.alive {
			return
		}
		if ed.pendingCollapseVer != 0 && ver == ed.pendingCollapseVer {
			ed.pendingCollapseVer = 0
			if ed.input != nil && ed.input.Valid() {
				n := utf8.RuneCountInString(buf.String())
				ed.input.SetTextSelection(n, n)
			}
			return
		}
		if ver == ed.lastBufVer {
			return
		}
		if ed.syncOwnerIfNeeded() {
			return
		}
		ed.lastBufVer = ver
		txt := buf.String()
		sig := ed.boundSignal()
		if sig.Peek() != txt {
			sig.Set(txt)
		}
		if !ed.quietSync && onUserEdit != nil {
			onUserEdit(txt)
		}
	})

	type querySyncSnap struct {
		orig *ui.Signal[string]
		val  string
	}
	syncInit := false
	ui.Watch(func() querySyncSnap {
		orig := readOrigQuery()
		sig := fallback
		if orig != nil {
			sig = orig
		}
		return querySyncSnap{orig: orig, val: sig.Get()}
	}, func(next, _ querySyncSnap) {
		if !*ed.alive {
			return
		}
		if !syncInit {
			syncInit = true
			return
		}
		if next.orig != ed.curOwner {
			ed.applyOwnerSwap(next.orig)
			return
		}
		if buf.String() != next.val {
			ed.quietSync = true
			buf.Set(next.val)
			ed.lastBufVer = buf.Version()
			ed.quietSync = false
		}
	})

	return ed
}

func (ed *swappableQueryEditor) boundSignal() *ui.Signal[string] {
	if ed.curOwner != nil {
		return ed.curOwner
	}
	return ed.fallback
}

func (ed *swappableQueryEditor) syncOwnerIfNeeded() bool {
	if ed == nil || !*ed.alive {
		return false
	}
	liveOrig := ui.Untrack(ed.readOrigQuery)
	if liveOrig == ed.curOwner {
		return false
	}
	ed.applyOwnerSwap(liveOrig)
	return true
}

func (ed *swappableQueryEditor) applyOwnerSwap(nextOrig *ui.Signal[string]) {
	prev := ed.curOwner
	ed.curOwner = nextOrig
	ed.swapping = true
	defer func() { ed.swapping = false }()
	if ed.onSwap != nil {
		ed.onSwap(prev)
	}
	nextVal := ""
	if nextOrig == nil {
		ed.fallback.Set("")
	} else {
		nextVal = nextOrig.Peek()
	}
	if ed.ownerBox.Valid() && ed.input != nil && ed.input.Valid() && ui.Untrack(ed.input.Element.Focused) {
		ed.ownerBox.IgnoreInput(true)
		ed.ownerBox.IgnoreInput(false)
	}
	ed.quietSync = true
	ed.buf.Set(nextVal)
	ed.lastBufVer = ed.buf.Version()
	ed.pendingCollapseVer = ed.lastBufVer
	if ed.input != nil && ed.input.Valid() {
		n := utf8.RuneCountInString(nextVal)
		ed.input.SetTextSelection(n, n)
	}
	ed.quietSync = false
}

func (ed *swappableQueryEditor) activeSignal() *ui.Signal[string] {
	if orig := ed.readOrigQuery(); orig != nil {
		return orig
	}
	return ed.fallback
}

func (ed *swappableQueryEditor) activeSignalPeek() *ui.Signal[string] {
	if orig := ui.Untrack(ed.readOrigQuery); orig != nil {
		return orig
	}
	return ed.fallback
}

func (ed *swappableQueryEditor) Text() string {
	return ed.activeSignal().Get()
}

func (ed *swappableQueryEditor) TextPeek() string {
	return ed.activeSignalPeek().Peek()
}

// SetQuiet replaces the bound query text without triggering onUserEdit.
// Writes target the currently bound owner so a batched owner swap never
// overwrites the newly bound signal with stale state.
func (ed *swappableQueryEditor) SetQuiet(v string) {
	if ed == nil {
		return
	}
	sig := ed.boundSignal()
	ed.quietSync = true
	if sig.Peek() != v {
		sig.Set(v)
	}
	if ui.Untrack(ed.readOrigQuery) == ed.curOwner && ed.buf.String() != v {
		ed.buf.Set(v)
		ed.lastBufVer = ed.buf.Version()
	}
	ed.quietSync = false
}

// ClearBoundOwner clears only the query signal currently owned by this editor
// instance, leaving any newly swapped signal untouched during unmount or mode switch.
func (ed *swappableQueryEditor) ClearBoundOwner() {
	if ed == nil || ed.swapping || ed.curOwner == nil {
		return
	}
	ed.quietSync = true
	if ed.curOwner.Peek() != "" {
		ed.curOwner.Set("")
	}
	if ui.Untrack(ed.readOrigQuery) == ed.curOwner && ed.buf.String() != "" {
		ed.buf.Set("")
		ed.lastBufVer = ed.buf.Version()
	}
	ed.quietSync = false
}

func (ed *swappableQueryEditor) ComposingNow() bool {
	if ed == nil {
		return false
	}
	if ed.preedit != nil && ed.preedit.Marked() {
		return true
	}
	return ed.input != nil && ed.input.Valid() && ui.Untrack(ed.input.Composing)
}

func (ed *swappableQueryEditor) ComposingReader() ui.Reader[bool] {
	if ed == nil || ed.preedit == nil {
		return boolReaderFunc{get: constFalse, peek: constFalse}
	}
	return ed.preedit.MarkedReader()
}

func checkFocusedEnabled(focused ui.Element, probe *disabledProbe) bool {
	ui.Flush()
	if probe != nil && probe.Peek() {
		return false
	}
	return focused.Valid() && ui.Untrack(focused.Focused)
}
