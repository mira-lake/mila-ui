package input

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

func peekText(read func() *ui.Signal[string]) (sig *ui.Signal[string]) {
	readers.Untrack(func() { sig = read() })
	return sig
}

func peekReveal(read func() *ui.Signal[bool]) (sig *ui.Signal[bool]) {
	readers.Untrack(func() { sig = read() })
	return sig
}

// A nil selection owns a private draft. Keep the original selection separate
// so switching back to a nil owner can clear that draft.
func textOwner(value *ui.Signal[string], selectValue func() *ui.Signal[string]) (selected, current func() *ui.Signal[string], fallback *ui.Signal[string]) {
	if selectValue == nil && value != nil {
		fixed := readers.Fixed(value)
		return fixed, fixed, nil
	}
	selected = readers.Fixed(value)
	if selectValue != nil {
		selected = ui.NewMemo(selectValue).Get
	}
	fallback = ui.NewSignal("")
	current = func() *ui.Signal[string] {
		if sig := selected(); sig != nil {
			return sig
		}
		return fallback
	}
	return selected, current, fallback
}

func fieldHost(host ui.Element, ownDisabled func() bool, dynamic bool) (*paintutil.HostProbe, *ui.Memo[bool]) {
	if dynamic {
		host.Disabled(ownDisabled)
	} else if ownDisabled() {
		host.Disabled(true)
	}
	probe := paintutil.NewHostProbe(true, ownDisabled, nil)
	probe.Attach(host)
	return probe, ui.NewMemo(func() bool { return ownDisabled() || probe.Get() })
}

// A release after either the owner or button availability changed is stale,
// including a change that has already been reversed.
func guardStepper(btn ui.Element, probe *paintutil.HostProbe, owner *ui.Signal[uint64], blocked *ui.Memo[bool], disabled func() bool) *mount.PressGuard {
	type state struct {
		owner   uint64
		blocked bool
	}
	var generation uint64
	readers.WatchSnapshot(func() state {
		return state{owner.Get(), blocked.Get()}
	}, func(_, _ state) { generation++ })
	return mount.GuardPress(btn, probe, func() uint64 { return generation }, func() bool { return blocked.Peek() || disabled() })
}

// attachHoverProbe mounts an internal full-bleed background child that reports
// pointer hover while letting clicks propagate to host and keeping host.OnHover
// and host.Draw slots free.
func attachHoverProbe(host ui.Element, onHover func(bool)) ui.Element {
	if !host.Valid() || onHover == nil {
		return ui.Element{}
	}
	var probe ui.Element
	host.Children(func() {
		probe = ui.Box().
			Style(paintutil.UnderlayStyle).
			AccessHidden(true).
			DimDisabled(false).
			OnHover(onHover)
	})
	return probe
}

// evictFocusBeforeSwap synchronously evicts focus from a dying owner wrapper
// before ui.DynamicOn swaps its key, preventing focus from automatically
// transferring onto the newly mounted replacement owner.
func evictFocusBeforeSwap(wrapper ui.Element) {
	if wrapper.Valid() {
		wrapper.Disabled(true)
	}
}

// Each publication of the selector or its current text gets a distinct
// snapshot, even when the final signal and text are unchanged. Only the
// signal determines whether to reset the editor's selection and focus.
type editorSource struct {
	sig   *ui.Signal[string]
	val   string
	local bool
}

func editorValueReaders(value *ui.Signal[string], read func() *ui.Signal[string]) (func() *ui.Signal[string], *ui.Memo[*editorSource]) {
	if read == nil {
		if value == nil {
			value = ui.NewSignal("")
		}
		return func() *ui.Signal[string] { return value }, nil
	}

	fallback := ui.NewSignal("")
	// Keep the selector independent of typing and forward equal results
	// when one of its dependencies publishes.
	selected := ui.NewMemoFunc(read, nil)
	source := ui.NewMemo(func() *editorSource {
		sig := selected.Get()
		if sig == nil {
			sig = fallback
		}
		return &editorSource{sig: sig, val: sig.Get(), local: sig == fallback}
	})
	// The editor and its surrounding controls observe the same snapshot.
	return func() *ui.Signal[string] { return source.Get().sig }, source
}

// bindSwappableEditor keeps the native editor and caller bindings mounted
// across source changes. Replacing the buffer clears native undo history.
func bindSwappableEditor(
	source *ui.Memo[*editorSource],
	ownerBox ui.Element,
	ownerGenSig *ui.Signal[uint64],
	alive *bool,
) *ui.TextInputElement {
	initial := source.Peek()
	curSig := initial.sig
	buf := ui.NewTextBuffer(initial.val)
	lastBufVer := buf.Version()
	ed := ui.TextInputBufferBase(buf)

	replace := func(text string) {
		buf.Set(text)
		lastBufVer = buf.Version()
	}
	publish := func(ver uint64) {
		lastBufVer = ver
		if txt := buf.String(); txt != curSig.Peek() {
			curSig.Set(txt)
		}
	}

	// Native changes identify their owner synchronously, before caller
	// OnChange handlers run. A same-signal notification is harmless here.
	ed.Element.OnChange(func() {
		ver := buf.Version()
		if !*alive || ver == lastBufVer {
			return
		}
		if source.Peek().sig != curSig {
			replace(curSig.Peek())
			return
		}
		publish(ver)
	})

	// TextKey.SetText writes the buffer without OnChange. Observe the
	// publication and buffer version together so a change of source cannot
	// be acknowledged ahead of an edit from the very same batch.
	type snapshot struct {
		src *editorSource
		ver uint64
	}
	readers.WatchSnapshot(func() snapshot {
		return snapshot{src: source.Get(), ver: buf.Edits()}
	}, func(next, prev snapshot) {
		if !*alive || prev.src == nil {
			return
		}
		if next.src.sig != curSig {
			// Blur first: SetTextSelection commits a live composition. Keep
			// the old binding during any reentrant focus-loss callbacks.
			if ownerBox.Valid() && ed.Valid() && ui.Untrack(ed.Element.Focused) {
				ownerBox.IgnoreInput(true)
				ownerBox.IgnoreInput(false)
			}
			curSig = next.src.sig
			val := next.src.val
			if next.src.local {
				curSig.Set("")
				val = ""
			}
			// Advance the version even when both owners have the same text.
			replace(val)
			if ed.Valid() && !ed.Composing() {
				ed.SetTextSelection(0, 0)
			}
			if ownerGenSig != nil {
				ownerGenSig.Set(ownerGenSig.Peek() + 1)
			}
			return
		}
		if next.ver != lastBufVer && next.src == prev.src {
			publish(next.ver)
			return
		}
		if next.ver == prev.ver && next.src.val == prev.src.val {
			return
		}
		// A simultaneous source notification makes the delayed edit's
		// owner ambiguous. Keep the selected signal's accepted text.
		if buf.String() != next.src.val {
			replace(next.src.val)
		} else {
			lastBufVer = next.ver
		}
	})

	return ed
}
