package floatingpanel

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/floatingpanelcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/textarea"
)

// TextPanelOptions configures a focused text-editing floating panel suitable
// for renaming sessions or projects, adding quick notes, and hosting auxiliary
// helper actions such as prefix insertion or async title generation.
type TextPanelOptions struct {
	PanelOptions
	// Label sets the accessible name of the text input; empty or whitespace-only values fall back to Title.
	Label prop.Text
	// Placeholder sets the empty-draft placeholder copy inside the text input.
	Placeholder prop.Text
	// Multiline switches from a single-line input (Enter confirms) to a multiline textarea (Cmd/Ctrl+Enter confirms).
	Multiline bool
	// MinLines sets the minimum visible rows in Multiline mode when positive; zero defaults to 3 rows.
	MinLines int
	// MaxLines caps visible rows before scrolling in Multiline mode when positive; zero defaults to 6 rows.
	MaxLines int
	// SubmitLabel overrides the localized primary confirm button label when it contains non-whitespace characters.
	SubmitLabel prop.Text
	// CancelLabel overrides the localized cancel button label when it contains non-whitespace characters.
	CancelLabel prop.Text
	// ConfirmUnchanged invokes OnConfirm even when the draft matches Source.Value; false closes directly without calling OnConfirm.
	ConfirmUnchanged bool
	// Busy marks the panel busy, makes the editor read-only, and suppresses submission while true.
	Busy prop.Bool
	// BusyText optionally renders a status line beside a spinner in the panel body while Busy is true; the submit button keeps its label in its loading state.
	BusyText prop.Text
	// Actions optionally renders auxiliary helper buttons (such as prefix insertion or suggestions) in the scrolling body below the editor.
	Actions func()
	// OnConfirm validates and adopts the submitted Change; returning a non-nil error keeps the panel open and shows an alert.
	OnConfirm func(Change) error
}

// TextPanel builds a floating text editor panel anchored to state's active
// anchor. Mount once in the view with a caller-retained State.
//
// source supplies the live host-owned text source; advancing Source.Revision
// re-seeds the draft and changing Source.ID closes the active editing session.
// Opening a TextPanel (via OpenDraft or a fresh Open) initializes the draft
// from source and clears stale validation errors. Single-line mode selects all
// text on open and confirms on Enter; multiline mode places the caret at the
// end on open, inserts newlines on Enter, and confirms on Ctrl+Enter or
// Command+Enter. Explicit State.SelectDraft selects the entire draft in both
// single-line and multiline modes. Active IME composition guards both Escape
// and submit keys so candidate selection or cancellation never submits or
// closes the panel prematurely.
//
// Returning an error from OnConfirm keeps the panel open, displays the inline
// message with ui.RoleAlert, and refocuses the input without invoking OnClose.
// Returning nil closes the panel, invokes OnClose once, and restores focus to
// the anchor.
//
// Use o.Actions to place auxiliary helper controls below the editor.
// Synchronous in-panel helpers may call state.ReplaceDraft(source.ID, next);
// asynchronous helpers should capture state.DraftToken() before starting work
// and apply the result on the UI thread with state.ReplaceDraftForToken(token,
// next). Passing a nil state returns an empty element.
func TextPanel(state *State, source func() Source, o TextPanelOptions) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	snapshot := ui.NewMemoFunc(func() *Source {
		if source == nil {
			return new(Source)
		}
		return new(source())
	}, func(a, b *Source) bool { return *a == *b })
	hooks := &textPanelHooks{
		source: snapshot,
		opts:   o,
	}
	return buildPanel(state, o.PanelOptions, nil, nil, hooks)
}

type textEditorKey struct {
	gen       uint64
	epoch     uint64
	multiline bool
	minLines  int
	maxLines  int
}

// String returns the compact key shown in the automation tree.
func (k textEditorKey) String() string {
	return fmt.Sprintf("fp-editor-%d-%d-%t-%d-%d", k.gen, k.epoch, k.multiline, k.minLines, k.maxLines)
}

func renderTextPanelBody(
	d panelStateDeps,
	session overlaySessionKey,
	openForSession *ui.Memo[bool],
	epochMemo *ui.Memo[uint64],
	paintedGen *uint64,
	paintedEpoch *uint64,
	isUnavailableNow func() bool,
) {
	st := d.st
	t := d.text
	verSig := st.verSignal()
	errMemo := ui.NewMemo(func() string {
		_ = verSig.Get()
		return st.core.Error()
	})
	focusReqMemo := ui.NewMemo(func() uint64 {
		_ = verSig.Get()
		return st.focusReqSeq
	})
	selReqMemo := ui.NewMemo(func() uint64 {
		_ = verSig.Get()
		return st.selReqSeq
	})
	busyMemo := ui.NewMemo(func() bool { return prop.ReadBool(t.opts.Busy) })
	readPlaceholder := func() string { return prop.ReadText(t.opts.Placeholder) }

	specMemo := textSpec(d)

	// Keep the outer column and dialog intact across draft replacements while
	// keying the editor by (gen, epoch, multiline) so each replacement starts
	// with isolated buffer ownership, clean undo history, and fresh IME state.
	// Once close begins, keep the mounted editor key and buffer intact for the
	// inert exit glide even if the host state syncs to a replacement source.
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6)).Children(func() {
		var (
			curKey     textEditorKey
			curKeyStr  string
			hasMounted bool
		)
		mount.KeyedString(func() string {
			if !openForSession.Get() && hasMounted {
				return curKeyStr
			}
			spec := specMemo.Get()
			multi := spec.MinLines > 0 && t.opts.Multiline
			k := textEditorKey{
				gen:       session.openGen,
				epoch:     epochMemo.Get(),
				multiline: multi,
			}
			if multi {
				k.minLines = spec.MinLines
				k.maxLines = spec.MaxLines
			}
			curKey = k
			curKeyStr = k.String()
			hasMounted = true
			return curKeyStr
		}, func(_ string) {
			k := curKey
			initDraft := st.core.Draft
			editSig := ui.NewSignal(initDraft)
			hub := overlay.NewInputHub()

			labelFn := func() string { return specMemo.Get().Label }
			invalidFn := func() bool { return errMemo.Get() != "" }

			var (
				editorEl     ui.Element
				getSelection func() (start, end int)
				setSelection func(start, end int)
				preedit      *overlay.PreeditTracker
				errMsgEl     ui.Element
			)

			wrap := hub.Wrap(func() {
				if k.multiline {
					ta := textarea.TextArea(editSig, textarea.Options{
						Label:       labelFn,
						Placeholder: readPlaceholder,
						MinLines:    k.minLines,
						MaxLines:    k.maxLines,
						ReadOnly:    busyMemo.Get,
						Invalid:     invalidFn,
					})
					editorEl = ta.Element
					getSelection = ta.TextSelection
					setSelection = func(a, b int) { ta.SetTextSelection(a, b) }
					preedit = overlay.TrackPreedit(ta, hub)
					ta.OnTextKey(func(tk ui.TextKey) bool {
						return handleTextPanelKey(d, k, tk, preedit, paintedGen, paintedEpoch, isUnavailableNow)
					})
				} else {
					in := input.Input(editSig, input.Options{
						Label:       labelFn,
						Placeholder: readPlaceholder,
						ReadOnly:    busyMemo.Get,
						Invalid:     invalidFn,
					})
					editorEl = in.Element
					getSelection = in.TextSelection
					setSelection = func(a, b int) { in.SetTextSelection(a, b) }
					preedit = overlay.TrackPreedit(in, hub)
					in.OnTextKey(func(tk ui.TextKey) bool {
						return handleTextPanelKey(d, k, tk, preedit, paintedGen, paintedEpoch, isUnavailableNow)
					})
				}

				// Install the IME composition guard directly on editorEl.OnKey so it
				// runs ahead of native editKey. When a platform or caller dispatches
				// unmodified Enter or Escape directly to the content layer during
				// composition, multiline TextArea must not insert newlines and
				// unhandled Escape chords must not blur focus.
				trackedPreedit := preedit
				t.activePreedit = trackedPreedit
				t.editorEl = editorEl
				t.editorGen = k.gen
				t.editorEpoch = k.epoch
				t.editorSel = getSelection
				ui.OnCleanup(func() {
					if t.activePreedit == trackedPreedit {
						t.activePreedit = nil
					}
					if t.editorEl == editorEl {
						t.editorEl = ui.Element{}
						t.editorSel = nil
					}
				})
				editorEl.OnKey(func(ev ui.KeyEvent) bool {
					if preedit == nil || !preedit.Marked() {
						return false
					}
					return ev.Key == ui.KeyEnter || ev.Key == ui.KeyEscape
				})

				if openForSession.Peek() {
					st.inputSlot.Bind(editorEl)
				}

				// Mirror user edits (both typing and native undo) only while this
				// exact (gen, epoch) remains the active session.
				editorEl.OnChange(func() {
					st.setDraftFromUser(k.gen, k.epoch, editSig.Peek())
				})
				syncInit := false
				ui.Watch(editSig.Get, func(next, _ string) {
					if !syncInit {
						syncInit = true
						return
					}
					st.setDraftFromUser(k.gen, k.epoch, next)
				})

				// Shifted placeholder overlay while focused and empty; restores native
				// placeholder color cleanly on blur, busy, typing, or IME composition.
				showShifted := ui.NewMemo(func() bool {
					return floatingpanelcore.ShowShiftedPlaceholder(
						readPlaceholder(),
						editSig.Get(),
						preedit.MarkedReader().Get(),
						openForSession.Get() && editorEl.Focused(),
						busyMemo.Get(),
					)
				})
				editorEl.Style(s.PlaceholderColor(func() s.Color {
					if showShifted.Get() {
						return s.Transparent
					}
					return d.tokens.Get().Text.Muted
				}))

				ui.Show(showShifted, func() {
					var phBox ui.Element
					if k.multiline {
						phBox = ui.Box().Style(
							s.Position(s.Absolute),
							s.Insets(0),
							s.ZIndex(2),
							s.Padding(9, 13, 9, 13),
							s.PaddingStart(18),
						)
					} else {
						phBox = ui.Row().Style(
							s.Position(s.Absolute),
							s.Insets(0),
							s.ZIndex(2),
							s.Align(s.Center),
							s.Padding(0, 13, 0, 13),
							s.PaddingStart(18),
						)
					}
					phBox.PassThrough(true).IgnoreInput(true).AccessHidden(true).Children(func() {
						ph := ui.Text(readPlaceholder).Style(
							s.LineHeight(1.5),
							s.Width(s.Fill),
							s.MinWidth(0),
							paintutil.MutedBody(d.tokens),
						)
						if !k.multiline {
							ph.Style(s.SingleLine(true))
						}
					})
				})

				// Apply initial focus and text selection on open, epoch mount, or
				// window-hidden restoration for the same active editing session.
				wantFocus := st.core.ConsumeFocusInput()
				start, end, applySel := st.core.ConsumeTextSelection(k.multiline)
				if rStart, rEnd, resumed := t.consumeSuspendedFocus(k.gen, k.epoch); resumed {
					wantFocus = true
					if !applySel {
						start, end, applySel = rStart, rEnd, true
					}
				}
				if wantFocus {
					editorEl.AutoFocus()
					editorEl.Focus()
				}
				if applySel && setSelection != nil {
					setSelection(start, end)
				}

				// React to subsequent focus / SelectDraft / SetError requests while
				// staying on the same epoch.
				type editorReqSnap struct {
					focus uint64
					sel   uint64
				}
				readers.WatchAny(func() any {
					return editorReqSnap{focus: focusReqMemo.Get(), sel: selReqMemo.Get()}
				}, func(_, prevRaw any) {
					if prevRaw == nil {
						return
					}
					if !st.core.MatchesSession(k.gen, k.epoch) || !editorEl.Valid() {
						return
					}
					if st.core.ConsumeFocusInput() {
						editorEl.Focus()
					}
					if start, end, apply := st.core.ConsumeTextSelection(k.multiline); apply && setSelection != nil {
						setSelection(start, end)
					}
				})
			})
			wrap.Style(s.Width(s.Fill), s.MinWidth(0))

			// Keep one inline validation alert row per editor and hide it when
			// clear so repeated validation errors reuse the same accessibility
			// relation instead of appending stale elements.
			noErr := ui.NewMemo(func() bool { return errMemo.Get() == "" })
			ui.Row().
				Hidden(noErr.Get).
				Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Align(s.Center),
					s.Gap(5),
				).
				Children(func() {
					ui.Icon(icons.AlertCircle()).
						Style(
							s.Width(13),
							s.Height(13),
							s.Shrink(0),
							paintutil.DangerText(d.tokens),
						).
						AccessHidden(true)
					errMsgEl = ui.Text(errMemo).
						Style(
							s.Grow(1),
							s.MinWidth(0),
							s.LineHeight(1.4),
							paintutil.DangerCaption(d.tokens),
						).
						Role(ui.RoleAlert)
				})
			if editorEl.Valid() && errMsgEl.Valid() {
				editorEl.ErrorMessage(errMsgEl)
			}
		})
	})

	// Optional busy indicator row. Reserve its height while BusyText is configured
	// so entering and leaving busy state does not shift helper or footer actions.
	if t.opts.Busy != nil && t.opts.BusyText != nil {
		hasBusyText := ui.NewMemo(func() bool {
			return prop.ReadText(t.opts.BusyText) != ""
		})
		showBusyRow := ui.NewMemo(func() bool {
			return busyMemo.Get() && hasBusyText.Get()
		})
		ui.Show(hasBusyText, func() {
			slot := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
			slot.Children(func() {
				row := ui.Row().Hidden(func() bool { return !showBusyRow.Get() }).Style(
					s.Width(s.Fill),
					s.Align(s.Center),
					s.Gap(6),
				)
				row.Children(func() {
					ui.Box().Style(
						s.Size(s.Px(float32(spinner.XSmall)), s.Px(float32(spinner.XSmall))),
						s.NoShrink(true),
						s.Align(s.Center),
						s.Justify(s.Center),
					).AccessHidden(true).Children(func() {
						ui.Show(showBusyRow, func() {
							spinner.Spinner(spinner.Options{
								Size:  spinner.XSmall,
								Color: func() s.Color { return d.tokens.Get().Action.Primary },
							}).AccessHidden(true).Style(s.NoShrink(true))
						})
					})
					ui.Text(t.opts.BusyText).Style(
						s.SingleLine(true),
						s.MinWidth(0),
						paintutil.Caption(d.tokens),
					)
				})
				slot.Measure(row.MeasureWithin)
			})
		})
	}

	// Optional host helper actions row.
	if t.opts.Actions != nil {
		ui.Row().
			Key("fp-actions").
			Style(
				s.Width(s.Fill),
				s.Wrap(true),
				s.Align(s.Center),
				s.Gap(8),
			).
			Children(t.opts.Actions)
	}
}

func handleTextPanelKey(
	d panelStateDeps,
	k textEditorKey,
	tk ui.TextKey,
	preedit *overlay.PreeditTracker,
	paintedGen *uint64,
	paintedEpoch *uint64,
	isUnavailableNow func() bool,
) bool {
	st := d.st
	t := d.text
	curr := st.core.MatchesSession(k.gen, k.epoch)
	composing := preedit != nil && preedit.Composing(tk)
	busy := readers.PeekBool(t.opts.Busy)
	dec := evaluateEditorKey(tk, k.multiline, busy, curr, composing)
	if dec.Action == floatingpanelcore.TextKeyNone {
		return dec.Consumed
	}
	if isUnavailableNow() {
		return true
	}
	if *paintedGen != k.gen || *paintedEpoch != k.epoch {
		return true
	}
	switch dec.Action {
	case floatingpanelcore.TextKeyClose:
		st.Dismiss()
	case floatingpanelcore.TextKeyConfirm:
		t.confirm(st, k.gen, k.epoch, tk.Text)
	}
	return dec.Consumed
}

func renderTextPanelFooter(
	d panelStateDeps,
	session overlaySessionKey,
	isUnavailableNow func() bool,
	currentSession func() (uint64, uint64, bool),
) {
	c := d.c
	st := d.st
	t := d.text

	specMemo := textSpec(d)
	busyMemo := ui.NewMemo(func() bool { return prop.ReadBool(t.opts.Busy) })

	cancelLabel := func() string {
		sp := specMemo.Get()
		if sp.CancelLabel != "" {
			return sp.CancelLabel
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), sp.CancelLocaleKey, nil)
	}
	submitLabel := func() string {
		sp := specMemo.Get()
		if sp.SubmitLabel != "" {
			return sp.SubmitLabel
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), sp.SubmitLocaleKey, nil)
	}

	cancelBtn := button.Button(cancelLabel, button.Options{
		Style: button.Style{
			Variant: button.Quiet,
			Size:    button.Small,
		},
	}).Key("fp-cancel")
	attachGuardedClick(cancelBtn, isUnavailableNow, currentSession, false, nil, func() {
		st.Dismiss()
	})

	submitBtn := button.LoadingButton(submitLabel, button.Options{
		Style: button.Style{
			Variant: button.Primary,
			Size:    button.Small,
			Busy:    busyMemo.Get,
		},
	}).Key("fp-submit")
	submitUnavailable := func() bool {
		return isUnavailableNow() || (t.activePreedit != nil && t.activePreedit.Marked())
	}
	attachGuardedClick(submitBtn, submitUnavailable, currentSession, true, busyMemo, func() {
		gen, epoch, busy := currentSession()
		if busy || gen != session.openGen || !st.core.MatchesSession(gen, epoch) {
			return
		}
		t.confirm(st, gen, epoch, func() string { return st.core.Draft })
	})
}

func textSpec(d panelStateDeps) *ui.Memo[*floatingpanelcore.TextSpec] {
	t := d.text
	return ui.NewMemoFunc(func() *floatingpanelcore.TextSpec {
		return new(floatingpanelcore.ResolveTextSpec(floatingpanelcore.TextSpecInput{
			Title:       prop.ReadText(d.opts.Title),
			Label:       prop.ReadText(t.opts.Label),
			SubmitLabel: prop.ReadText(t.opts.SubmitLabel),
			CancelLabel: prop.ReadText(t.opts.CancelLabel),
			Multiline:   t.opts.Multiline,
			MinLines:    t.opts.MinLines,
			MaxLines:    t.opts.MaxLines,
		}))
	}, func(a, b *floatingpanelcore.TextSpec) bool { return *a == *b })
}
