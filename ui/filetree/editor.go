package filetree

import (
	"math"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	inputpkg "github.com/mira-lake/mila-ui/ui/input"
)

type draftMountKey struct {
	ownerGen uint64
	editGen  uint64
	action   FileTreeAction
	target   Item
}

func (rt *treeRuntime) mountNameEditor(ownerGen, editGen uint64, target Item, action FileTreeAction) {
	st, m := rt.boundState, rt.boundModel
	if st == nil || m == nil || m.Edit != target || m.editGen != editGen {
		return
	}
	initRef := st.Ref
	draftSig := ui.NewSignal(m.Name).OwnedWrite()

	isCurrent := func() bool {
		return rt.alive &&
			rt.ownerGen.Peek() == ownerGen &&
			rt.liveState() == st &&
			rt.boundState == st &&
			rt.boundModel == m &&
			st.view == m &&
			st.Ref == initRef &&
			m.Edit == target &&
			m.editGen == editGen &&
			rt.isAvailableNow()
	}

	isReadOnly := func() bool {
		_ = rt.viewTick.Get()
		if rt.readReadOnly() || rt.o.OnAction == nil {
			return true
		}
		return !m.canRequest(action, target)
	}

	commit := func() {
		if !isCurrent() {
			return
		}
		if rt.liveReadOnly() || rt.o.OnAction == nil {
			return
		}
		name := draftSig.Peek()
		m.Name = name
		compact := ui.Untrack(rt.readCompact)
		if !st.prepare(compact).canRequest(action, target) {
			return
		}
		if strings.TrimSpace(name) == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\\\x00") {
			m.errorText = rt.text("InvalidName")
			st.bumpRev()
			return
		}
		if q, ok := st.Request(action, target, []Item{target}, name); ok {
			rt.o.OnAction(q)
		}
	}

	cancel := func() {
		if !isCurrent() {
			return
		}
		if m.pending != nil {
			return
		}
		hadFocus := rt.editorFocusWithin.Peek()
		st.CancelEdit()
		if hadFocus && rt.tr != nil && rt.tr.Valid() && rt.isAvailableNow() {
			rt.tr.Focus(ui.FocusOptions{PreventScroll: true})
		}
	}

	var row ui.Element
	var inputEl *ui.TextInputElement
	var preedit *overlay.PreeditTracker

	row = ui.Row().
		Style(s.Grow(1), s.MinWidth(0), s.Gap(4), s.Align(s.Center)).
		Disabled(func() bool { return rt.visualDisabled() })

	row.Children(func() {
		hub := overlay.NewInputHub()
		hub.Wrap(func() {
			inputEl = inputpkg.Input(draftSig, inputpkg.Options{
				Size:         button.Small,
				ReadOnlyFunc: isReadOnly,
				LabelFunc:    func() string { return rt.text("Name") },
			})
		}).Style(s.Grow(1), s.MinWidth(0))

		preedit = overlay.TrackPreeditOn(inputEl, hub, func(ev ui.InputEvent, marked bool) {
			if ev.Kind == ui.InputPointerDown && ev.Button == 0 {
				if m := rt.boundModel; m != nil {
					m.dirPress = nil
				}
			}
		})

		revertingDraft := false
		inputEl.OnChange(func() {
			if revertingDraft {
				return
			}
			if !isCurrent() || rt.liveReadOnly() || rt.o.OnAction == nil {
				revertingDraft = true
				if inputEl != nil && inputEl.Valid() {
					inputEl.ReplaceText(0, math.MaxInt, m.Name)
					inputEl.SetTextSelection(0, 0)
				}
				if draftSig.Peek() != m.Name {
					draftSig.Set(m.Name)
				}
				revertingDraft = false
				return
			}
			m.Name = draftSig.Peek()
		})

		inputEl.OnTextKey(func(k ui.TextKey) bool {
			if (k.Key == ui.KeyEnter || k.Key == ui.KeyEscape) && preedit.Composing(k) {
				return true
			}
			return false
		})

		inputEl.OnSubmit(func() {
			if preedit.Marked() {
				return
			}
			commit()
		})

		cancelShortcut := preedit.OnShortcut(inputEl.Element, 0, ui.KeyEscape, cancel)
		ui.OnCleanup(cancelShortcut)

		// Stop pointer presses on the editor row from toggling a directory row
		// or starting a drag on the enclosing tree row.
		confirm := button.IconButton(
			func() string { return rt.text("Confirm") },
			icons.Check(),
			button.Style{
				Variant:          button.Quiet,
				Size:             button.Small,
				DisabledFunc:     isReadOnly,
				ReduceMotionFunc: rt.reduced.Get,
			},
		)
		bindNameAction(confirm, row, preedit, rt, ownerGen, st, initRef, commit)

		dismiss := button.IconButton(
			func() string { return rt.text("Cancel") },
			icons.X(),
			button.Style{
				Variant: button.Quiet,
				Size:    button.Small,
				DisabledFunc: func() bool {
					_ = rt.viewTick.Get()
					return m.pending != nil
				},
				ReduceMotionFunc: rt.reduced.Get,
			},
		)
		bindNameAction(dismiss, row, preedit, rt, ownerGen, st, initRef, cancel)
	})

	rt.activeEditorInput = inputEl
	rt.activeEditorPreedit = preedit
	rt.activeEditorGen = ownerGen

	// Track editor focus within and visibility so focus lands once visible and
	// returns cleanly to the tree when the draft ends.
	edInView := row.InView(ui.InViewOptions{})
	ui.Watch(func() bool {
		return row.FocusWithin()
	}, func(foc, _ bool) {
		if rt.alive {
			syncSignal(rt.editorFocusWithin, foc)
			if foc {
				rt.editorHadFocus = true
			}
		}
	})

	tryFocusEditor := func() {
		if !rt.alive || !isCurrent() || inputEl == nil || !inputEl.Valid() {
			return
		}
		if !edInView.Peek() {
			return
		}
		m.visibleDraft = editGen
		if !m.focusEdit {
			return
		}
		inputEl.Focus(ui.FocusOptions{PreventScroll: true})
		text := draftSig.Peek()
		end := utf8.RuneCountInString(text)
		n := m.Nodes[target]
		if action == FileTreeRename && n != nil && !n.Directory {
			if dot := strings.LastIndex(text, "."); dot > 0 {
				end = utf8.RuneCountInString(text[:dot])
			}
		}
		inputEl.SetTextSelection(0, end)
		m.focusEdit = false
	}

	readers.WatchSnapshot(func() struct {
		inView bool
		avail  bool
		tick   uint64
	} {
		return struct {
			inView bool
			avail  bool
			tick   uint64
		}{
			inView: edInView.Get(),
			avail:  rt.availableMemo.Get(),
			tick:   rt.viewTick.Get(),
		}
	}, func(cur, _ struct {
		inView bool
		avail  bool
		tick   uint64
	}) {
		if cur.inView && cur.avail {
			tryFocusEditor()
		}
	})

	ui.OnCleanup(func() {
		if inputEl != nil && inputEl.Valid() {
			inputEl.SetTextSelection(0, 0)
		}
		if rt.activeEditorInput == inputEl {
			rt.activeEditorInput = nil
			rt.activeEditorPreedit = nil
		}
		syncSignal(rt.editorFocusWithin, false)
	})
}

func bindNameAction(b, editorRow ui.Element, preedit *overlay.PreeditTracker, rt *treeRuntime, ownerGen uint64, st *State, initRef FileRef, action func()) {
	var (
		pressed         bool
		markedAtPress   bool
		hadFocusAtPress bool
		pressGen        uint64
		hasRelease      bool
		allowRelease    bool
	)
	sameOwner := func() bool {
		return rt.alive &&
			rt.ownerGen.Peek() == ownerGen &&
			st != nil &&
			rt.liveState() == st &&
			rt.boundState == st &&
			st.Ref == initRef
	}
	b.KeepFocus().ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputKeyDown {
			hasRelease = false
			allowRelease = false
		}
	}).OnPointer(func(ev ui.PointerEvent) {
		if m := rt.boundModel; m != nil {
			m.dirPress = nil
		}
		if ev.Button != 0 {
			if ev.Kind == ui.PointerPress {
				pressed = false
				hasRelease = false
				allowRelease = false
			}
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			pressed = sameOwner()
			markedAtPress = preedit != nil && preedit.Marked()
			hadFocusAtPress = editorRow.Valid() && ui.Untrack(editorRow.FocusWithin)
			pressGen = rt.ownerGen.Peek()
			hasRelease = false
			allowRelease = false
		case ui.PointerCancel:
			pressed = false
			hasRelease = false
			allowRelease = false
		case ui.PointerRelease:
			// Every primary release records a pointer receipt so a release after
			// secondary/middle capture steal never falls through to keyboard activation.
			hasRelease = true
			focusKept := !hadFocusAtPress || (editorRow.Valid() && ui.Untrack(editorRow.FocusWithin))
			allowRelease = pressed &&
				focusKept &&
				!markedAtPress &&
				(preedit == nil || !preedit.Marked()) &&
				pressGen == ownerGen &&
				sameOwner()
			pressed = false
		}
	}).OnClick(func() {
		if !sameOwner() || !rt.isAvailableNow() {
			hasRelease = false
			allowRelease = false
			return
		}
		if hasRelease {
			ok := allowRelease
			hasRelease = false
			allowRelease = false
			if !ok {
				return
			}
			action()
			return
		}
		if preedit != nil && preedit.Marked() {
			return
		}
		action()
	}).OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || k.Key != ui.KeyEnter {
			return false
		}
		if !sameOwner() || !rt.isAvailableNow() {
			return false
		}
		if preedit != nil && preedit.Marked() {
			return true
		}
		action()
		return true
	})
}
