package annotation

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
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

func syncLocalStringSignal(localSig, sharedSig *ui.Signal[string], alive, genAlive *bool, apply func(string)) {
	localInit := false
	ui.Watch(localSig.Get, func(next, _ string) {
		if !localInit {
			localInit = true
			return
		}
		if *alive && *genAlive {
			apply(next)
		}
	})
	extInit := false
	ui.Watch(sharedSig.Get, func(next, _ string) {
		if !extInit {
			extInit = true
			return
		}
		if *alive && *genAlive && localSig.Peek() != next {
			localSig.Set(next)
		}
	})
}

func renderSelectionInput(
	c *ui.Context,
	st *State,
	readerSlot, editorSlot *handlepool.Slot,
	tokens ui.Reader[*theme.Tokens],
	available func() bool,
) {
	alive := true
	ui.OnCleanup(func() { alive = false })
	draftSig := st.draftSignal()
	draftGenSig := st.draftGenSignal()

	collect := func() {
		if available != nil && !available() {
			return
		}
		if _, err := st.Collect(); err == nil {
			readerSlot.Focus()
		}
	}
	cancel := func() {
		if available == nil || available() {
			st.Cancel()
			readerSlot.Focus()
		}
	}

	ui.Row().
		Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).
		Children(func() {
			ui.Text(i18n.Live(c, "annotationSelection")).Style(
				s.Grow(1),
				s.FontWeight(600),
				paintutil.PrimaryLabel(tokens),
			)
			ui.Text(i18n.Live(c, "annotationShortcut")).Style(
				paintutil.MicroCaption(tokens),
			)
		})

	// Remount the native textarea on each replacement selection (while an open
	// selection remains active) with a fresh backing signal so prior selection
	// undo history and pending IME composition/height never leak across drafts.
	var lastOpenGen uint64
	editorKey := ui.NewMemo(func() uint64 {
		gen := draftGenSig.Get()
		if st.core.HasOpenSelection() {
			lastOpenGen = gen
		}
		return lastOpenGen
	})

	var preeditMarked func() bool
	mount.KeyedUint64(editorKey.Get, func(_ uint64) {
		genAlive := true
		ui.OnCleanup(func() {
			genAlive = false
			preeditMarked = nil
		})
		localDraftSig := ui.NewSignal(draftSig.Peek())
		hub := overlay.NewInputHub()
		var ta *ui.TextAreaElement
		wrap := hub.Wrap(func() {
			ta = textarea.TextArea(localDraftSig, textarea.Options{
				Label:       i18n.Live(c, "annotationComment"),
				Placeholder: i18n.Live(c, "annotationPlaceholder"),
				MinLines:    2,
				MaxLines:    4,
			})
			ta.Element.Key("draft")
		})
		wrap.Style(s.Width(s.Fill), s.MinWidth(0))

		if ta != nil && ta.Valid() {
			editorSlot.Bind(ta.Element)
			if st.core.ConsumeFocusInput() {
				ta.AutoFocus()
				ta.Focus()
			}
			preedit := overlay.TrackPreedit(ta, hub)
			preeditMarked = func() bool { return preedit.Marked() }
			attachCommentKeys(ta, preedit, collect, cancel, available)
			syncLocalStringSignal(localDraftSig, draftSig, &alive, &genAlive, func(next string) {
				st.applyDraft(next)
			})
		}
	})

	draftEmpty := ui.NewMemo(func() bool {
		return strings.TrimSpace(draftSig.Get()) == ""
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
			}).Key("cancel")
			attachDraftGuardedClick(cancelBtn, available, currentDraftGen, cancel)

			addBtn := button.Button(i18n.Live(c, "annotationAdd"), button.Options{
				Style: button.Style{
					Size:    button.Small,
					Variant: button.Primary,
				},
				Icon: icons.Plus,
			}).Disabled(draftEmpty.Get).Key("collect")

			// A press during composition must not submit the committed text on release.
			attachDraftGuardedClick(addBtn.KeepFocus(), func() bool {
				return (preeditMarked == nil || !preeditMarked()) && (available == nil || available())
			}, currentDraftGen, collect)
		})
}
