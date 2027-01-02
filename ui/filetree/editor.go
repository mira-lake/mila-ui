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
)

func (rt *treeRuntime) canRestoreFocus() bool {
	if rt.c == nil {
		return true
	}
	if !ui.Untrack(rt.c.Root().FocusWithin) && !rt.c.FocusInOverlay() {
		return true
	}
	return rt.activeEditorRow.Valid() && ui.Untrack(rt.activeEditorRow.FocusWithin)
}

// Native undo and redo can write the signal without firing OnChange. Only
// the focused input may forward that write from a shared draft to the model.
func (rt *treeRuntime) bindTextEdits(input *ui.TextInputElement, value *ui.Signal[string], text *string, valid func() bool, apply func(string)) {
	updating := false
	change := func() {
		if updating {
			return
		}
		updating = true
		if valid() {
			apply(value.Peek())
		} else {
			if input.Valid() {
				input.ReplaceText(0, math.MaxInt, *text)
				input.SetTextSelection(0, 0)
			}
			value.Set(*text)
		}
		updating = false
	}
	input.OnChange(change)
	ui.Watch(value.Get, func(next, _ string) {
		if rt.alive && next != *text && input.Valid() && input.FocusWithin() {
			change()
		}
	})
}

// The caption takes space from the outline. Reveal the focused rename
// after layout, before clipping can disable its input.
func (rt *treeRuntime) revealRenameOnStatus(text, _ string) {
	if text == "" || !rt.editorFocusWithin.Peek() || rt.boundModel.editAction != FileTreeRename {
		return
	}
	if row := rt.mountedRows[rt.boundModel.editKey()]; row != nil {
		rt.tr.ScrollTo(row.row.Index(), 0)
	}
}

func (rt *treeRuntime) mountNameEditor(model *fileTreeModel, editGen uint64, target Item, action FileTreeAction) {
	st := rt.st
	if st == nil || model == nil || rt.boundModel != model || model.Edit != target || model.editGen != editGen {
		return
	}
	if model.draft == nil {
		model.draft = ui.NewSignal(model.Name).OwnedWrite()
	}
	draftSig := model.draft

	isCurrent := func() bool {
		return model.Edit == target && model.editGen == editGen && rt.canActFor(st, model)
	}

	isReadOnly := func() bool {
		_ = rt.viewTick.Get()
		if !rt.editable {
			return true
		}
		return !model.canRequest(action, target)
	}

	var row ui.Element
	var inputEl *ui.TextInputElement
	commit := func() {
		if !isCurrent() {
			return
		}
		if !rt.canWrite() {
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
			model.pendingEditGen = editGen
			// Confirm becomes disabled while pending. Keep keyboard focus on
			// the read-only draft until the host accepts or rejects it.
			if row.Valid() && ui.Untrack(row.FocusWithin) && inputEl != nil && inputEl.Valid() && !ui.Untrack(inputEl.Focused) {
				inputEl.Focus(ui.FocusOptions{PreventScroll: true})
			}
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

	var preedit *overlay.PreeditTracker

	row = ui.Row().
		Style(s.Grow(1), s.MinWidth(0), s.Gap(4), s.Align(s.Center))
	edInView := row.InView(ui.InViewOptions{})
	// InView starts false until the first layout. Keep the initial paint enabled.
	laidOut := ui.NewSignal(false).OwnedWrite()
	ui.AfterFrame(func() {
		if !laidOut.Peek() {
			laidOut.Set(true)
		}
	})
	row.Disabled(func() bool {
		// Subscribe before the focus watcher so re-entry enables the input first.
		visible := edInView.Get()
		if rt.offscreenOrHidden() {
			return true
		}
		if visible || !laidOut.Get() {
			return false
		}
		// The inline overlay follows the committed row one frame later.
		// During a reveal the row can already be visible at its new
		// location while the previous overlay position is clipped.
		if action != FileTreeRename || !rt.editorFocusWithin.Get() {
			return true
		}
		_ = rt.labelSlotVer.Get()
		slot := rt.mountedRows[model.editKey()]
		return slot == nil || !slot.inView.Get()
	}).DimDisabled(false)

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
		var repeatingEnter bool
		hub.Observe(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputKeyDown {
				repeatingEnter = ev.Key == ui.KeyEnter && ev.Repeat
			}
			if ev.Kind == ui.InputPointerDown && ev.Button == 0 {
				if m := rt.boundModel; m != nil {
					m.dirPress = nil
				}
			}
		})

		rt.bindTextEdits(inputEl, draftSig, &model.Name, func() bool {
			return isCurrent() && rt.canWrite()
		}, func(name string) {
			if model.Name == name {
				return
			}
			model.Name = name
			if model.invalidName || model.errorAtDraft {
				model.invalidName = false
				if model.errorAtDraft {
					model.errorAtDraft = false
					model.errorText = ""
				}
				st.bumpRev()
			}
		})

		inputEl.OnTextKey(func(k ui.TextKey) bool {
			if k.Key == ui.KeyEnter && repeatingEnter {
				return true
			}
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
		bindNameAction(dismiss, model, row, preedit, isCurrent, cancel)

		confirm := button.IconButton(
			func() string { return rt.text("Confirm") },
			icons.Check(),
			button.Style{
				Variant: button.Quiet,
				Size:    button.Small,
			},
		).Disabled(isReadOnly)
		bindNameAction(confirm, model, row, preedit, isCurrent, commit)
	})

	rt.activeEditorRow = row
	rt.activeEditorInput = inputEl
	rt.activeEditorPreedit = preedit

	// Track editor focus within and visibility so focus lands once visible and
	// returns cleanly to the tree when the draft ends.
	ui.Watch(func() bool {
		return row.FocusWithin()
	}, func(foc, _ bool) {
		if rt.alive && rt.activeEditorInput == inputEl {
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
		if !model.wantsEditFocus(rt) {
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
		model.focusEdit, model.focusView = false, nil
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
			rt.activeEditorRow = ui.Element{}
			rt.activeEditorInput = nil
			rt.activeEditorPreedit = nil
			rt.editorFocusWithin.Set(false)
		}
	})
}

func bindNameAction(b ui.Element, model *fileTreeModel, row ui.Element, preedit *overlay.PreeditTracker, isCurrent func() bool, action func()) {
	b.KeepFocus()
	blocked := mount.GuardTargetRelease(b, func() func() bool {
		model.dirPress = nil
		if !isCurrent() || preedit.Marked() {
			return readers.False
		}
		focused := row.FocusWithin()
		return func() bool {
			return isCurrent() && !preedit.Marked() && (!focused || ui.Untrack(row.FocusWithin))
		}
	})
	b.OnClick(func() {
		if !blocked() && isCurrent() && !preedit.Marked() {
			action()
		}
	}).OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || k.Key != ui.KeyEnter || !isCurrent() {
			return false
		}
		if !k.Repeat && !preedit.Marked() {
			action()
		}
		return true
	})
}

func (rt *treeRuntime) issueText(m *fileTreeModel) string {
	if m.invalidName && rt.editable {
		return rt.text("InvalidName")
	}
	return m.errorText
}
