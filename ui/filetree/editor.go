package filetree

import (
	"math"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	inputpkg "github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func (rt *treeRuntime) mountNameEditor(model *fileTreeModel, editGen uint64, target Item, action FileTreeAction) {
	st := rt.st
	if st == nil || model == nil || rt.boundModel != model || model.Edit != target || model.editGen != editGen {
		return
	}
	initRef := st.Ref
	if model.draft == nil {
		model.draft = ui.NewSignal(model.Name).OwnedWrite()
	}
	draftSig := model.draft

	isCurrent := func() bool {
		return rt.alive &&
			rt.boundModel == model &&
			st.view == model &&
			st.Ref == initRef &&
			model.Edit == target &&
			model.editGen == editGen &&
			rt.isAvailableNow()
	}

	isReadOnly := func() bool {
		_ = rt.viewTick.Get()
		if prop.ReadBool(rt.o.ReadOnly) || rt.o.OnAction == nil {
			return true
		}
		return !model.canRequest(action, target)
	}

	commit := func() {
		if !isCurrent() {
			return
		}
		if readers.PeekBool(rt.o.ReadOnly) || rt.o.OnAction == nil {
			return
		}
		name := draftSig.Peek()
		model.Name = name
		if !st.prepare().canRequest(action, target) {
			return
		}
		if strings.TrimSpace(name) == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\\\x00") {
			model.invalidName = true
			model.errorText = ""
			model.errorAtDraft = true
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
		if model.pending != nil {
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
		Disabled(func() bool { return rt.offscreenOrHidden() }).
		DimDisabled(false)

	row.Children(func() {
		hub := overlay.NewInputHub()
		hub.Wrap(func() {
			inputEl = inputpkg.Input(draftSig, inputpkg.Options{
				Size:     button.Small,
				ReadOnly: isReadOnly,
				Label:    func() string { return rt.text("Name") },
			})
		}).Style(s.Grow(1), s.MinWidth(0))

		preedit = overlay.TrackPreedit(inputEl, hub)
		hub.Observe(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputPointerDown && ev.Button == 0 {
				if m := rt.boundModel; m != nil {
					m.dirPress = nil
				}
			}
		})

		revertingDraft := false
		handleDraftEdit := func() {
			if revertingDraft {
				return
			}
			if !isCurrent() || readers.PeekBool(rt.o.ReadOnly) || rt.o.OnAction == nil {
				revertingDraft = true
				if inputEl != nil && inputEl.Valid() {
					inputEl.ReplaceText(0, math.MaxInt, model.Name)
					inputEl.SetTextSelection(0, 0)
				}
				if draftSig.Peek() != model.Name {
					draftSig.Set(model.Name)
				}
				revertingDraft = false
				return
			}
			model.Name = draftSig.Peek()
			if model.invalidName {
				model.invalidName = false
				st.bumpRev()
			}
		}
		inDraftOnChange := false
		inputEl.OnChange(func() {
			inDraftOnChange = true
			handleDraftEdit()
			inDraftOnChange = false
		})
		// Forward signal updates from native undo/redo that bypass OnChange.
		draftUndoInit := false
		ui.Watch(draftSig.Get, func(next, _ string) {
			if !draftUndoInit {
				draftUndoInit = true
				return
			}
			if !rt.alive || inDraftOnChange || revertingDraft || next == model.Name {
				return
			}
			handleDraftEdit()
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
				Variant: button.Quiet,
				Size:    button.Small,
			},
		).Disabled(isReadOnly)
		bindNameAction(confirm, row, preedit, rt, model, st, initRef, commit)

		dismiss := button.IconButton(
			func() string { return rt.text("Cancel") },
			icons.X(),
			button.Style{
				Variant: button.Quiet,
				Size:    button.Small,
			},
		).Disabled(func() bool {
			_ = rt.viewTick.Get()
			return model.pending != nil
		})
		bindNameAction(dismiss, row, preedit, rt, model, st, initRef, cancel)
	})

	rt.activeEditorInput = inputEl
	rt.activeEditorPreedit = preedit

	// Track editor focus within and visibility so focus lands once visible and
	// returns cleanly to the tree when the draft ends.
	edInView := row.InView(ui.InViewOptions{})
	ui.Watch(func() bool {
		return row.FocusWithin()
	}, func(foc, _ bool) {
		if rt.alive {
			rt.editorFocusWithin.Set(foc)

		}
	})

	tryFocusEditor := func() {
		if !rt.alive || !isCurrent() || inputEl == nil || !inputEl.Valid() {
			return
		}
		if !edInView.Peek() {
			return
		}
		model.visibleDraft = editGen
		if !model.focusEdit {
			return
		}
		inputEl.Focus(ui.FocusOptions{PreventScroll: true})
		text := draftSig.Peek()
		end := utf8.RuneCountInString(text)
		n := model.nodeForItem(target)
		if action == FileTreeRename && n != nil && !n.Directory {
			if dot := strings.LastIndex(text, "."); dot > 0 {
				end = utf8.RuneCountInString(text[:dot])
			}
		}
		inputEl.SetTextSelection(0, end)
		model.focusEdit = false
	}

	readers.WatchUint64(func() uint64 {
		var bits uint64
		if edInView.Get() {
			bits |= 1
		}
		if rt.availableMemo.Get() {
			bits |= 2
		}
		bits |= rt.viewTick.Get() << 2
		return bits
	}, func(cur, _ uint64) {
		if cur&3 == 3 {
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
		rt.editorFocusWithin.Set(false)
	})
}

func bindNameAction(b, editorRow ui.Element, preedit *overlay.PreeditTracker, rt *treeRuntime, model *fileTreeModel, st *State, initRef FileRef, action func()) {
	var (
		pressed         bool
		markedAtPress   bool
		hadFocusAtPress bool
		hasRelease      bool
		allowRelease    bool
	)
	sameOwner := func() bool {
		return rt.alive &&
			st != nil &&
			rt.boundModel == model &&
			st.view == model &&
			st.Ref == initRef
	}
	b.KeepFocus()
	mount.ObserveInput(b, func(ev ui.InputEvent) {
		if ev.Kind == ui.InputKeyDown {
			hasRelease = false
			allowRelease = false
		}
	})
	b.OnPointer(func(ev ui.PointerEvent) {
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

func (m *fileTreeModel) hasEditor() bool {
	for _, v := range m.views {
		if v.alive && v.o.OnAction != nil && !readers.PeekBool(v.o.ReadOnly) {
			return true
		}
	}
	return false
}

func (rt *treeRuntime) issueText(m *fileTreeModel) string {
	if m.invalidName && rt.editable {
		return rt.text("InvalidName")
	}
	return m.errorText
}
