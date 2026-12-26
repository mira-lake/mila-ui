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

	if !confirmBtn.Valid() {
		return
	}
	// A press during composition must not submit the committed text on release.
	attachDraftGuardedClick(confirmBtn.KeepFocus(), func() bool {
		return !preedit.Marked() && (available == nil || available())
	}, draftGen, confirm)
}

func renderSelectionInput(
	c *ui.Context,
	st *State,
	tokens ui.Reader[*theme.Tokens],
	available func() bool,
) {
	draftSig := st.draftSignal()
	draftGenSig := st.draftGenSignal()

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

	hub := overlay.NewInputHub()
	var ta *ui.TextAreaElement
	wrap := hub.Wrap(func() {
		ta = textarea.TextArea(draftSig, textarea.Options{
			Label:       i18n.Live(c, "annotationComment"),
			Placeholder: i18n.Live(c, "annotationPlaceholder"),
			MinLines:    2,
			MaxLines:    4,
		})
		ta.Element.Key("draft")
	})
	wrap.Style(s.Width(s.Fill), s.MinWidth(0))

	if ta != nil && ta.Valid() {
		st.editorSlot.Bind(ta.Element)
		if st.core.ConsumeFocusInput() {
			ta.AutoFocus()
			ta.Focus()
		}
		// Route direct editor edits through State's unified draft commit path.
		syncInit := false
		ui.Watch(draftSig.Get, func(next, _ string) {
			if !syncInit {
				syncInit = true
				return
			}
			st.applyDraft(next)
		})
		// Re-focus cleanly when a repeated selection replaces an open draft,
		// clearing any stale IME preedit from the previous empty draft.
		genInit := false
		ui.Watch(draftGenSig.Get, func(_, _ uint64) {
			if !genInit {
				genInit = true
				return
			}
			if ta.Valid() {
				if ui.Untrack(ta.Composing) {
					ta.ReplaceText(0, 0, "")
				}
				if st.core.ConsumeFocusInput() {
					ta.Focus()
				}
			}
		})
	}

	collect := func() {
		if available != nil && !available() {
			return
		}
		if _, err := st.Collect(); err == nil {
			st.readerSlot.Focus()
		}
	}
	cancel := func() {
		if available == nil || available() {
			st.Cancel()
			st.readerSlot.Focus()
		}
	}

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

			attachCommentActions(ta, hub, addBtn, collect, cancel, available, currentDraftGen)
		})
}
