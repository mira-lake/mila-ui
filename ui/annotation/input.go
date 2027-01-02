package annotation

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/textarea"
)

func attachGuardedClick(btn ui.Element, available func() bool, action func()) {
	attachDraftGuardedClick(btn, available, nil, action)
}

func attachDraftGuardedClick(btn ui.Element, available func() bool, draftGen func() uint64, action func()) {
	if !btn.Valid() || action == nil {
		return
	}
	capture := func() func() bool {
		if available != nil && !available() {
			return readers.False
		}
		var startGen uint64
		if draftGen != nil {
			startGen = draftGen()
		}
		return func() bool {
			if available != nil && !available() {
				return false
			}
			if draftGen != nil && draftGen() != startGen {
				return false
			}
			return true
		}
	}
	blocked := mount.GuardTargetRelease(btn, capture)
	btn.OnClick(func() {
		if blocked() {
			return
		}
		if available != nil && !available() {
			return
		}
		action()
	})
}

func attachCommentKeys(
	ta *ui.TextAreaElement,
	preedit *overlay.PreeditTracker,
	confirm, cancel func(),
	available func() bool,
) {
	// Intercept Escape and submit chords directly on the textarea before
	// textEdit.key and before the engine's focus-clearing Escape fallback.
	// While an IME composition is active, all Enter and Escape combinations are
	// consumed so candidate keys never submit, cancel, blur, or leak to overlays.
	ta.Element.OnKey(func(k ui.KeyEvent) bool {
		if preedit.Marked() {
			return k.Key == ui.KeyEnter || k.Key == ui.KeyEscape
		}
		switch {
		case k.Key == ui.KeyEnter && (k.Mods == ui.Ctrl || k.Mods == ui.Super):
			if available == nil || available() {
				if confirm != nil {
					confirm()
				}
			}
			return true
		case k.Key == ui.KeyEscape && k.Mods == 0:
			if k.Repeat {
				return true
			}
			if available == nil || available() {
				if cancel != nil {
					cancel()
				}
			}
			return true
		}
		return false
	})
}

func attachCommentActions(
	ta *ui.TextAreaElement,
	hub *overlay.InputHub,
	confirmBtn ui.Element,
	confirm, cancel func(),
	available func() bool,
	draftGen func() uint64,
) {
	if ta == nil || !ta.Valid() {
		return
	}
	preedit := overlay.TrackPreedit(ta, hub)
	attachCommentKeys(ta, preedit, confirm, cancel, available)

	if !confirmBtn.Valid() {
		return
	}
	// A press during composition must not submit the committed text on release.
	attachDraftGuardedClick(confirmBtn.KeepFocus(), func() bool {
		return !preedit.Marked() && (available == nil || available())
	}, draftGen, confirm)
}

func syncLocalStringSignal(localSig, sharedSig *ui.Signal[string], apply func(string)) {
	active := true
	ui.OnCleanup(func() { active = false })
	localInit := false
	ui.Watch(localSig.Get, func(next, _ string) {
		if !localInit {
			localInit = true
			return
		}
		if active {
			apply(next)
		}
	})
	extInit := false
	ui.Watch(sharedSig.Get, func(next, _ string) {
		if !extInit {
			extInit = true
			return
		}
		if active && localSig.Peek() != next {
			localSig.Set(next)
		}
	})
}

func renderSelectionInput(r *readerMount) {
	c := r.c
	st := r.st
	draftSig := st.draftSignal()

	ui.Row().
		Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).
		Children(func() {
			ui.Text(i18n.Live(c, "annotationSelection")).Style(
				s.Grow(1),
				s.FontWeight(600),
				paintutil.PrimaryLabel(r.tokens),
			)
			ui.Text(i18n.Live(c, "annotationShortcut")).Style(
				paintutil.MicroCaption(r.tokens),
			)
		})

	// Remount the native textarea on each replacement selection (while an open
	// selection remains active) with a fresh backing signal so prior selection
	// undo history and pending IME composition/height never leak across drafts.
	var lastOpenGen uint64
	editorKey := ui.NewMemo(func() uint64 {
		gen := r.draftGenSig.Get()
		if st.core.HasOpenSelection() {
			lastOpenGen = gen
		}
		return lastOpenGen
	})

	avail := func() bool { return st.draftOwner.Peek() == r.mountID && r.availableNow() }
	collect := func() { r.collectDraft() }
	cancel := func() { r.cancelDraft(false) }
	cancelByEscape := func() { r.cancelDraft(true) }

	var curPreedit *overlay.PreeditTracker
	mount.KeyedUint64(editorKey.Get, func(gen uint64) {
		var preedit *overlay.PreeditTracker
		ui.OnCleanup(func() {
			if curPreedit == preedit {
				curPreedit = nil
			}
		})
		localDraftSig := ui.NewSignal(draftSig.Peek())
		hub := overlay.NewInputHub()
		var ta *ui.TextAreaElement
		wrap := hub.Wrap(func() {
			ta = textarea.TextArea(localDraftSig, textarea.Options{
				Label:       i18n.Live(c, "annotationComment"),
				ReadOnly:    r.pending.Get,
				Placeholder: i18n.Live(c, "annotationPlaceholder"),
				MinLines:    2,
				MaxLines:    4,
			})
			ta.Element.Key("draft")
		})
		wrap.Style(s.Width(s.Fill), s.MinWidth(0))

		if ta != nil && ta.Valid() {
			r.editorSlot.Bind(ta.Element)
			if st.draftOwner.Peek() == r.mountID && r.sourceReady() && st.core.ConsumeFocusInput() {
				ta.AutoFocus()
				ta.Focus()
			}
			preedit = overlay.TrackPreedit(ta, hub)
			curPreedit = preedit
			attachCommentKeys(ta, preedit, collect, cancelByEscape, avail)
			syncLocalStringSignal(localDraftSig, draftSig, func(next string) {
				if next == draftSig.Peek() {
					return
				}
				if gen != st.draftGen || st.draftOwner.Peek() != r.mountID || r.pending.Peek() {
					localDraftSig.Set(draftSig.Peek())
					return
				}
				st.applyDraft(next)
			})
		}
	})

	draftEmpty := ui.NewMemo(func() bool {
		return r.pending.Get() || strings.TrimSpace(draftSig.Get()) == ""
	})

	ui.Row().
		Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(6)).
		Children(func() {
			currentDraftGen := func() uint64 { return st.draftGen }
			cancelBtn := button.Button(i18n.Live(c, "annotationCancel"), button.Options{
				Style: button.Style{
					Size:    button.Small,
					Variant: button.Quiet,
				},
				Icon: icons.X,
			}).Disabled(r.pending.Get).Key("cancel")
			attachDraftGuardedClick(cancelBtn, avail, currentDraftGen, cancel)

			addBtn := button.Button(i18n.Live(c, "annotationAdd"), button.Options{
				Style: button.Style{
					Size:    button.Small,
					Variant: button.Primary,
				},
				Icon: icons.Plus,
			}).Disabled(draftEmpty.Get).Key("collect")

			// A press during composition must not submit the committed text on release.
			attachDraftGuardedClick(addBtn.KeepFocus(), func() bool {
				return curPreedit != nil && !curPreedit.Marked() && avail()
			}, currentDraftGen, collect)
		})
}
