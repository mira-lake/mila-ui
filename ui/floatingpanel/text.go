package floatingpanel

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/floatingpanelcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/textarea"
)

// TextPanelOptions configures a focused text-editing floating panel suitable
// for renaming sessions or projects, adding quick notes, and hosting auxiliary
// helper actions such as prefix insertion or async title generation.
//
// Optional *Func fields reactively override their static counterparts when
// non-nil.
type TextPanelOptions struct {
	PanelOptions
	SourceFunc           func() Source
	Label                string
	LabelFunc            func() string
	Placeholder          string
	PlaceholderFunc      func() string
	Multiline            bool
	MultilineFunc        func() bool
	MinLines             int
	MinLinesFunc         func() int
	MaxLines             int
	MaxLinesFunc         func() int
	SubmitLabel          string
	SubmitLabelFunc      func() string
	CancelLabel          string
	CancelLabelFunc      func() string
	ConfirmUnchanged     bool
	ConfirmUnchangedFunc func() bool
	Busy                 bool
	BusyFunc             func() bool
	BusyText             string
	BusyTextFunc         func() string
	Actions              func()
	OnConfirm            func(Change) error
	OnConfirmFunc        func() func(Change) error
}

// TextPanel builds a floating text editor panel anchored to state's active
// anchor. Mount once in the view with a caller-retained State.
//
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
// next). Passing a nil state without StateFunc returns an empty element.
func TextPanel(state *State, source Source, o TextPanelOptions) ui.Element {
	if state == nil && o.StateFunc == nil {
		return ui.Element{}
	}
	readSource := func() Source { return source }
	if o.SourceFunc != nil {
		m := ui.NewMemo(o.SourceFunc)
		readSource = m.Get
	}
	readOnConfirm := func() func(Change) error {
		if o.OnConfirmFunc != nil {
			return o.OnConfirmFunc()
		}
		return o.OnConfirm
	}
	hooks := &textPanelHooks{
		readSource:           readSource,
		readLabel:            readers.Value(o.Label, o.LabelFunc),
		readPlaceholder:      readers.Value(o.Placeholder, o.PlaceholderFunc),
		readMultiline:        readers.Value(o.Multiline, o.MultilineFunc),
		readMinLines:         readers.Value(o.MinLines, o.MinLinesFunc),
		readMaxLines:         readers.Value(o.MaxLines, o.MaxLinesFunc),
		readSubmitLabel:      readers.Value(o.SubmitLabel, o.SubmitLabelFunc),
		readCancelLabel:      readers.Value(o.CancelLabel, o.CancelLabelFunc),
		readConfirmUnchanged: readers.Value(o.ConfirmUnchanged, o.ConfirmUnchangedFunc),
		readBusy:             readers.Value(o.Busy, o.BusyFunc),
		readBusyText:         readers.Value(o.BusyText, o.BusyTextFunc),
		actions:              o.Actions,
		readOnConfirm:        readOnConfirm,
	}
	return buildPanel(state, o.PanelOptions, nil, nil, hooks)
}

type textEditorKey struct {
	gen       uint64
	epoch     uint64
	multiline bool
}

// String returns the compact key shown in the automation tree.
func (k textEditorKey) String() string {
	return fmt.Sprintf("fp-editor-%d-%d-%t", k.gen, k.epoch, k.multiline)
}

func renderTextPanelBody(
	d panelStateDeps,
	session overlaySessionKey,
	openForSession *ui.Memo[bool],
	epochMemo *ui.Memo[uint64],
	paintedGen *uint64,
	paintedEpoch *uint64,
	isUnavailableNow func() bool,
	currentSession func() (uint64, uint64, bool),
) {
	c := d.c
	st := d.st
	t := d.text
	snapSig := st.snapSignal()
	errMemo := ui.NewMemo(func() string { return snapSig.Get().errText })
	focusReqMemo := ui.NewMemo(func() uint64 { return snapSig.Get().focusReqSeq })
	selReqMemo := ui.NewMemo(func() uint64 { return snapSig.Get().selReqSeq })

	specMemo := ui.NewMemo(func() floatingpanelcore.TextSpec {
		return floatingpanelcore.ResolveTextSpec(floatingpanelcore.TextSpecInput{
			Title:       d.readTitle(),
			Label:       t.readLabel(),
			SubmitLabel: t.readSubmitLabel(),
			CancelLabel: t.readCancelLabel(),
			Multiline:   t.readMultiline(),
			MinLines:    t.readMinLines(),
			MaxLines:    t.readMaxLines(),
		})
	})

	editorKeys := ui.NewMemoFunc(func() []textEditorKey {
		return []textEditorKey{{
			gen:       session.openGen,
			epoch:     epochMemo.Get(),
			multiline: specMemo.Get().MinLines > 0 && t.readMultiline(),
		}}
	}, slices.Equal)

	// Keep the outer column and dialog intact across draft replacements while
	// keying the editor by (gen, epoch, multiline) so each replacement starts
	// with isolated buffer ownership, clean undo history, and fresh IME state.
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6)).Children(func() {
		ui.For(editorKeys, func(k textEditorKey) textEditorKey { return k }, func(k textEditorKey) {
			initDraft := st.core.Draft
			editSig := ui.NewSignal(initDraft)
			hub := overlay.NewInputHub()

			labelFn := func() string { return specMemo.Get().Label }
			invalidFn := func() bool { return errMemo.Get() != "" }

			var (
				editorEl     ui.Element
				setSelection func(start, end int)
				preedit      *overlay.PreeditTracker
				errMsgEl     ui.Element
			)

			wrap := hub.Wrap(func() {
				if k.multiline {
					ta := textarea.TextArea(editSig, textarea.Options{
						LabelFunc:       labelFn,
						PlaceholderFunc: t.readPlaceholder,
						MinLinesFunc:    func() int { return specMemo.Get().MinLines },
						MaxLinesFunc:    func() int { return specMemo.Get().MaxLines },
						ReadOnlyFunc:    t.readBusy,
						InvalidFunc:     invalidFn,
					})
					editorEl = ta.Element
					setSelection = func(a, b int) { ta.SetTextSelection(a, b) }
					preedit = overlay.TrackPreedit(ta, hub)
					ta.OnTextKey(func(tk ui.TextKey) bool {
						return handleTextPanelKey(d, k, tk, preedit, paintedGen, paintedEpoch, isUnavailableNow)
					})
				} else {
					in := input.Input(editSig, input.Options{
						LabelFunc:       labelFn,
						PlaceholderFunc: t.readPlaceholder,
						ReadOnlyFunc:    t.readBusy,
						InvalidFunc:     invalidFn,
					})
					editorEl = in.Element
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
						t.readPlaceholder(),
						editSig.Get(),
						preedit.MarkedReader().Get(),
						openForSession.Get() && editorEl.Focused(),
						t.readBusy(),
					)
				})
				editorEl.Style(s.Dynamic(func() s.Attr {
					if showShifted.Get() {
						return s.PlaceholderColor(s.Transparent)
					}
					return s.PlaceholderColor(d.tokens.Get().Text.Muted)
				}))

				ui.Show(showShifted.Get, func() {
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
						ph := ui.Text(t.readPlaceholder).Style(
							s.LineHeight(1.5),
							s.Width(s.Fill),
							s.MinWidth(0),
							s.Dynamic(func() s.Attr {
								tok := d.tokens.Get()
								return s.Of(
									s.FontSize(tok.Typography.Body),
									s.TextColor(tok.Text.Muted),
								)
							}),
						)
						if !k.multiline {
							ph.Style(s.SingleLine(true))
						}
					})
				})

				// Apply initial focus and text selection on open or epoch mount.
				if st.core.ConsumeFocusInput() {
					editorEl.AutoFocus()
					editorEl.Focus()
				}
				if start, end, apply := st.core.ConsumeTextSelection(k.multiline); apply && setSelection != nil {
					setSelection(start, end)
				}

				// React to subsequent focus / SelectDraft / SetError requests while
				// staying on the same epoch.
				reqInit := false
				ui.Watch(func() [2]uint64 {
					return [2]uint64{focusReqMemo.Get(), selReqMemo.Get()}
				}, func(_, _ [2]uint64) {
					if !reqInit {
						reqInit = true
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

			// Inline validation alert row associated with the editor.
			hasErr := ui.NewMemo(func() bool { return errMemo.Get() != "" })
			ui.Show(hasErr.Get, func() {
				ui.Row().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Align(s.Center),
					s.Gap(5),
				).Children(func() {
					ui.Icon(icons.AlertCircle()).
						Style(
							s.Width(13),
							s.Height(13),
							s.Shrink(0),
							s.Dynamic(func() s.Attr {
								return s.TextColor(d.tokens.Get().Status.Danger.Text)
							}),
						).
						AccessHidden(true)
					errMsgEl = ui.Text(errMemo).
						Style(
							s.Grow(1),
							s.MinWidth(0),
							s.LineHeight(1.4),
							s.Dynamic(func() s.Attr {
								tok := d.tokens.Get()
								return s.Of(
									s.FontSize(tok.Typography.Caption),
									s.TextColor(tok.Status.Danger.Text),
								)
							}),
						).
						Role(ui.RoleAlert)
				})
				if editorEl.Valid() && errMsgEl.Valid() {
					editorEl.ErrorMessage(errMsgEl)
				}
			})
		})
	})

	// Optional busy indicator row.
	showBusyRow := ui.NewMemo(func() bool {
		return t.readBusy() && t.readBusyText() != ""
	})
	ui.Show(showBusyRow.Get, func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Align(s.Center),
			s.Gap(6),
		).Children(func() {
			spinner.Spinner(spinner.Options{
				Size:             spinner.XSmall,
				ColorFunc:        func() s.Color { return d.tokens.Get().Action.Primary },
				ReduceMotionFunc: d.reducedMemo.Get,
			}).AccessHidden(true)
			ui.Text(t.readBusyText).Style(
				s.SingleLine(true),
				s.MinWidth(0),
				s.Dynamic(func() s.Attr {
					tok := d.tokens.Get()
					return s.Of(
						s.FontSize(tok.Typography.Caption),
						s.TextColor(tok.Text.Muted),
					)
				}),
			)
		})
	})

	// Optional host helper actions row.
	if t.actions != nil {
		ui.Row().
			Key("fp-actions").
			Style(
				s.Width(s.Fill),
				s.Wrap(true),
				s.Align(s.Center),
				s.Gap(8),
			).
			Children(t.actions)
	}
	_ = c
	_ = currentSession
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
	busy := ui.Untrack(t.readBusy)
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
		st.Close()
	case floatingpanelcore.TextKeyConfirm:
		src := ui.Untrack(t.readSource)
		st.syncSource(src)
		if !st.core.MatchesSession(k.gen, k.epoch) || ui.Untrack(t.readBusy) {
			return true
		}
		confirmDraft(
			st,
			k.gen,
			k.epoch,
			src,
			tk.Text(),
			ui.Untrack(t.readConfirmUnchanged),
			ui.Untrack(t.readOnConfirm),
		)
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

	specMemo := ui.NewMemo(func() floatingpanelcore.TextSpec {
		return floatingpanelcore.ResolveTextSpec(floatingpanelcore.TextSpecInput{
			Title:       d.readTitle(),
			Label:       t.readLabel(),
			SubmitLabel: t.readSubmitLabel(),
			CancelLabel: t.readCancelLabel(),
			Multiline:   t.readMultiline(),
			MinLines:    t.readMinLines(),
			MaxLines:    t.readMaxLines(),
		})
	})
	busyMemo := ui.NewMemo(t.readBusy)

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
			Variant:          button.Quiet,
			Size:             button.Small,
			ReduceMotionFunc: d.reducedMemo.Get,
		},
	}).Key("fp-cancel")
	attachGuardedClick(cancelBtn, isUnavailableNow, currentSession, false, nil, func() {
		st.Close()
	})

	submitBtn := button.LoadingButton(submitLabel, button.Options{
		Style: button.Style{
			Variant:          button.Primary,
			Size:             button.Small,
			BusyFunc:         busyMemo.Get,
			ReduceMotionFunc: d.reducedMemo.Get,
		},
	}).Key("fp-submit")
	attachGuardedClick(submitBtn, isUnavailableNow, currentSession, true, busyMemo, func() {
		gen, epoch, busy := currentSession()
		if busy || gen != session.openGen || !st.core.MatchesSession(gen, epoch) {
			return
		}
		src := ui.Untrack(t.readSource)
		st.syncSource(src)
		if !st.core.MatchesSession(gen, epoch) || ui.Untrack(t.readBusy) {
			return
		}
		confirmDraft(
			st,
			gen,
			epoch,
			src,
			st.core.Draft,
			ui.Untrack(t.readConfirmUnchanged),
			ui.Untrack(t.readOnConfirm),
		)
	})
}
