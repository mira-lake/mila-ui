package annotation

import (
	"math"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/annotationcore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ReviewOptions configures the collected-note list and one explicit submission.
// Busy prevents another submission while leaving current comments editable.
// OnSubmit receives a detached snapshot and must schedule host work promptly;
// this component never clears feedback on its own or interprets a save receipt.
// OnLocate lets a host reveal its reader before the requested marker is built.
//
// Disable a review panel by chaining Disabled on the returned element or an
// ancestor container. Swap State inside ui.DynamicOn.
type ReviewOptions struct {
	// Title sets the review panel heading; nil uses the localized default title.
	Title prop.Text
	// Busy disables submission while true while keeping existing comments editable.
	Busy prop.Bool
	// ReadOnly prevents editing, removing, or submitting feedback while keeping notes readable.
	ReadOnly prop.Bool
	// OnSubmit receives a detached Feedback snapshot when the user explicitly submits review notes.
	OnSubmit func(Feedback)
	// OnLocate runs when the user activates a note quote to reveal its source marker in Reader.
	OnLocate func(Note)
}

// Review builds compact quotes/comments, single-note inline editing, removal
// actions and overall feedback. Editing changes the current comment immediately;
// Done or Escape returns to reading without rolling it back. Native editors
// retain their identity and undo while hidden in reading mode.
// Share the same retained State with Reader in this window, including when one
// surface is hidden. A different document keeps notes readable but disables
// source location and submission. Source text and host chat drafts never change.
// Passing a nil state returns an empty element.
func Review[D DocumentValue](state *State, current D, o ReviewOptions) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	return mountReview(state, docReader(current), o)
}

func mountReview(state *State, readDoc func() *Document, o ReviewOptions) ui.Element {
	c := ui.Current()
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(12))
	rv := &reviewMount{
		c:           c,
		root:        root,
		disSentinel: paintutil.DisabledProbe(root),
		gate:        overlay.TrackAvailability(root, nil, nil),
		tokens:      observePreferredTokens(c, root),
		dirReader:   mount.WatchDirection(c, root),
		st:          state,
		docMemo:     ui.NewMemo(readDoc),
		title:       o.Title,
		busy:        o.Busy,
		readOnly:    o.ReadOnly,
		onSubmit:    o.OnSubmit,
		onLocate:    o.OnLocate,
	}
	ui.OnCleanup(func() {
		rv.disSentinel = ui.Element{}
		rv.root = ui.Element{}
	})
	root.Children(func() { rv.mount() })
	return root
}

type reviewMount struct {
	c           *ui.Context
	root        ui.Element
	disSentinel ui.Element
	gate        *overlay.AvailabilityGate
	tokens      ui.Reader[*theme.Tokens]
	dirReader   ui.Reader[ui.Direction]
	st          *State
	docMemo     *ui.Memo[*Document]
	title       prop.Text
	busy        prop.Bool
	readOnly    prop.Bool
	onSubmit    func(Feedback)
	onLocate    func(Note)

	alive           bool
	mountID         uint64
	versionSig      *ui.Signal[uint64]
	locSeqSig       *ui.Signal[uint64]
	commentVerSig   *ui.Signal[uint64]
	messageVerSig   *ui.Signal[uint64]
	messageSig      *ui.Signal[string]
	validMemo       *ui.Memo[bool]
	notReadOnlyMemo *ui.Memo[bool]

	// Distinguish Done from the actions revealed beneath it, while allowing
	// repeated removal of successive notes.
	doneClicks mount.RowClicks[bool]

	escape       mount.EscapePress
	cardTargets  map[uint64]func() ui.Element
	overallSlot  handlepool.Slot
	reviewAnchor ui.Element
}

func (rv *reviewMount) disabledNow() bool {
	return !rv.root.Valid() || paintutil.DisabledNow(rv.root, rv.disSentinel)
}

func (rv *reviewMount) mount() {
	c := rv.c
	st := rv.st
	rv.alive = true
	st.guardMarkerRepeat(rv.c, rv.disSentinel, rv.docMemo)
	st.watchMarkerScroll(rv.root)

	rv.versionSig = st.versionSignal()
	rv.locSeqSig = st.locSeqSignal()
	rv.commentVerSig = st.commentVerSignal()
	rv.messageVerSig = st.messageVerSignal()
	rv.messageSig = st.messageSignal()

	st.reviewMount++
	rv.mountID = st.reviewMount
	rv.cardTargets = make(map[uint64]func() ui.Element)
	ui.OnCleanup(func() {
		rv.alive = false
		clear(rv.cardTargets)
		rv.overallSlot.Release()
		rv.reviewAnchor = ui.Element{}
		st.finishEditingFor(rv.mountID)
	})

	// Retire active inline editing whenever window hides, route hides/disables,
	// ReadOnly activates, or the supplied source document changes.
	type guardSnap struct {
		avail    bool
		hidden   bool
		readOnly bool
		doc      *Document
	}
	readers.WatchAny(func() any {
		a := rv.gate.Get()
		return guardSnap{
			avail:    a.CanAnimate(),
			hidden:   a.Hidden,
			readOnly: prop.ReadBool(rv.readOnly),
			doc:      rv.docMemo.Get(),
		}
	}, func(nextRaw, prevRaw any) {
		if !rv.alive {
			return
		}
		next := nextRaw.(guardSnap)
		prev, initialized := prevRaw.(guardSnap)
		if next.hidden {
			st.finishEditing()
			return
		}
		if !initialized {
			if !next.avail || next.readOnly {
				st.finishEditingFor(rv.mountID)
			}
			return
		}
		docChanged := prev.doc != next.doc && !prev.doc.same(next.doc)
		if !next.avail || next.readOnly || docChanged {
			st.finishEditingFor(rv.mountID)
		}
	})

	rv.validMemo = ui.NewMemo(func() bool {
		_ = rv.versionSig.Get()
		doc := rv.docMemo.Get()
		return st.core.SameDocument(doc.coreDoc())
	})
	noticeVisSig := st.noticeVisSignal()
	showNoticeMemo := ui.NewMemo(func() bool {
		_ = rv.versionSig.Get()
		_ = noticeVisSig.Get()
		doc := rv.docMemo.Get()
		return st.core.ShouldShowReviewNotice(doc.coreDoc())
	})
	var cachedNoteIDs *noteIndex
	noteIDsMemo := ui.NewMemoFunc(func() *noteIndex {
		_ = rv.versionSig.Get()
		records := st.core.NoteRecords()
		if cachedNoteIDs.matchesRecords(records) {
			return cachedNoteIDs
		}
		out := newNoteIndex(len(records))
		for _, n := range records {
			out.add(n.ID)
		}
		cachedNoteIDs = out
		return out
	}, sameNoteIndex)
	isEmptyMemo := ui.NewMemo(func() bool {
		return len(noteIDsMemo.Get().keys) == 0
	})
	countText := func() string {
		_ = rv.versionSig.Get()
		_ = rv.commentVerSig.Get()
		count := 0
		for _, record := range st.core.NoteRecords() {
			if strings.TrimSpace(record.Comment) != "" {
				count++
			}
		}
		return strconv.Itoa(count)
	}
	titleText := func() string {
		if t := prop.ReadText(rv.title); t != "" {
			return t
		}
		key := "annotationReview"
		if !rv.validMemo.Get() && !isEmptyMemo.Get() {
			key = "annotationReviewOriginal"
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
	}
	rv.notReadOnlyMemo = ui.NewMemo(func() bool {
		return !prop.ReadBool(rv.readOnly)
	})

	// Header row.
	rv.reviewAnchor = mount.FocusAnchor(ui.Box().Style(s.Position(s.Absolute), s.Size(0)).AccessHidden(true))
	rv.escape.Bind(rv.reviewAnchor)
	mount.IgnoreInheritedRepeat(rv.reviewAnchor)
	ui.Row().
		Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).
		Children(func() {
			ui.Icon(icons.MessageSquare()).Style(
				s.Width(16),
				s.Height(16),
				paintutil.MutedText(rv.tokens),
			)
			ui.Text(titleText).Style(
				s.Grow(1),
				s.FontWeight(600),
				s.FontSize(func() float32 { return rv.tokens.Get().Typography.Subheading - 1 }),
				paintutil.PrimaryText(rv.tokens),
			)
			ui.Text(countText).Style(
				paintutil.Caption(rv.tokens),
			)
		})

	// Source-change notice when Reader is not visibly showing the merged notice.
	ui.Show(showNoticeMemo, func() {
		sourceChangedNotice(c)
	})

	// Empty state message.
	ui.Show(isEmptyMemo, func() {
		ui.Text(i18n.Live(c, "annotationEmpty")).Style(
			s.Padding(8, 0),
			s.LineHeight(1.6),
			paintutil.LabelSize(rv.tokens),
			paintutil.MutedText(rv.tokens),
		)
	})

	// Keyed note cards keeping native editors alive across reorder and read mode.
	ui.For(func() []string { return noteIDsMemo.Get().keys }, func(id string) string { return id }, func(key string) {
		noteID := noteIDsMemo.Peek().ids[key]
		rv.mountCard(noteID)
	})

	// Overall feedback section.
	ui.Column().
		Key("overall-section").
		Style(s.Width(s.Fill), s.MinWidth(0), s.Margin(8, 0), s.Gap(8)).
		Children(func() {
			ui.Text(i18n.Live(c, "annotationOverall")).Style(
				s.FontWeight(600),
				paintutil.PrimaryLabel(rv.tokens),
			)
			// Remount on State.Reset with a fresh signal so native undo history
			// and any empty-message IME preedit cannot leak across documents.
			mount.KeyedUint64(st.resetGenSignal().Get, func(_ uint64) {
				localMsgSig := ui.NewSignal(rv.messageSig.Peek())
				overallTA := textarea.TextArea(localMsgSig, textarea.Options{
					Label:       i18n.Live(c, "annotationOverall"),
					Placeholder: i18n.Live(c, "annotationOverallPlaceholder"),
					ReadOnly:    rv.readOnly,
					MinLines:    2,
					MaxLines:    5,
				})
				overallTA.Element.Key("ann-overall")
				rv.overallSlot.Bind(overallTA.Element)
				rv.escape.Bind(overallTA.Element)
				mount.IgnoreInheritedRepeat(overallTA.Element)
				syncLocalStringSignal(localMsgSig, rv.messageSig, func(next string) { st.applyMessage(next) })
			})
		})

	// Explicit submission button (hidden when ReadOnly).
	eligibleMemo := ui.NewMemo(func() bool {
		_ = rv.versionSig.Get()
		_ = rv.commentVerSig.Get()
		_ = rv.messageVerSig.Get()
		return st.core.HasSubmittableFeedback(st.message)
	})
	pending := ui.NewSignal(true).OwnedWrite()
	probe := pendingProbe(c, pending.Set)
	readers.WatchFunc(func() bool {
		return probe(func() {
			rv.docMemo.Get()
			prop.ReadBool(rv.readOnly)
			prop.ReadBool(rv.busy)
		})
	}, func(waiting, _ bool) { pending.Set(waiting) }, nil)
	submitDisMemo := ui.NewMemo(func() bool {
		return pending.Get() || rv.onSubmit == nil || !rv.validMemo.Get() || !eligibleMemo.Get()
	})
	ui.Show(rv.notReadOnlyMemo, func() {
		submitBtn := button.Button(i18n.Live(c, "annotationSubmit"), button.Options{
			Style: button.Style{
				Variant: button.Primary,
				Size:    button.Small,
				Busy:    rv.busy,
			},
			Icon: icons.Send,
		}).Disabled(submitDisMemo.Get).Key("submit").Style(s.AlignSelf(s.End))

		attachDraftGuardedClick(submitBtn, func() bool {
			return rv.alive && rv.gate.Peek().CanAct() && !rv.disabledNow() && sourcesReady(func() bool {
				doc := rv.docMemo.Get()
				return doc.valid() && st.core.SameDocument(doc.coreDoc()) && !prop.ReadBool(rv.readOnly) && !prop.ReadBool(rv.busy)
			})
		}, func() uint64 { return st.resetGen }, func() {
			if rv.onSubmit == nil {
				return
			}
			if feedback, err := st.Feedback(rv.docMemo.Peek()); err == nil {
				rv.onSubmit(feedback)
			}
		})
	})
}

func (rv *reviewMount) bindCardAction(btn ui.Element, available func() bool, action func()) {
	attachGuardedClick(btn, available, rv.doneClicks.Guard(btn, false, func() bool {
		action()
		return true
	}))
}

func (rv *reviewMount) mountCard(noteID uint64) {
	c := rv.c
	st := rv.st
	alive := true
	var editorSlot, readingSlot, quoteSlot, removeSlot handlepool.Slot
	lastIdx := 0
	cardFocused := false
	active, hidden := c.WindowActive(), c.WindowHidden()
	rv.cardTargets[noteID] = func() ui.Element {
		if el := readingSlot.Element(); el.Valid() {
			return el
		}
		if el := quoteSlot.Element(); el.Valid() {
			return el
		}
		if el := removeSlot.Element(); el.Valid() {
			return el
		}
		return editorSlot.Element()
	}
	ui.OnCleanup(func() {
		alive = false
		delete(rv.cardTargets, noteID)
		editorSlot.Release()
		readingSlot.Release()
		quoteSlot.Release()
		removeSlot.Release()
		if !cardFocused || !rv.alive || !rv.root.Valid() || rv.disabledNow() || !rv.gate.Peek().CanAct() {
			return
		}
		if !active.Peek() || hidden.Peek() || c.FocusInOverlay() || ui.Untrack(c.Root().FocusWithin) {
			return
		}
		records := st.core.NoteRecords()
		opts := ui.FocusOptions{PreventScroll: true}
		handed := walkNearestIndices(len(records), lastIdx, func(idx int) bool {
			id := records[idx].ID
			if id == noteID {
				return false
			}
			if fn := rv.cardTargets[id]; fn != nil {
				if el := fn(); el.Valid() {
					el.Focus(opts)
					return ui.Untrack(el.Focused)
				}
			}
			return false
		})
		if !handed {
			if !rv.overallSlot.Focus(opts) && rv.reviewAnchor.Valid() {
				rv.reviewAnchor.Focus(opts)
			}
		}
	})

	var initialComment string
	if live, _, ok := st.noteLookup(noteID); ok {
		initialComment = live.Comment
	}
	commentSig := st.commentSignalFor(noteID, initialComment)

	numMemo := ui.NewMemo(func() int {
		_ = rv.versionSig.Get()
		n := noteOrderNumber(st, noteID)
		if n > 0 {
			lastIdx = n - 1
		}
		return n
	})
	numText := func() string {
		n := numMemo.Get()
		if n <= 0 {
			return ""
		}
		return strconv.Itoa(n)
	}
	cardLabel := func() string {
		n := numMemo.Get()
		if n <= 0 {
			return ""
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "annotationCard", map[string]any{"number": n})
	}
	noteLabel := func() string {
		n := numMemo.Get()
		if n <= 0 {
			return ""
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "annotationNumber", map[string]any{"number": n})
	}
	sourceLabel := func() string {
		n := numMemo.Get()
		if n <= 0 {
			return ""
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "annotationLocateSource", map[string]any{"number": n})
	}

	selectedMemo := ui.NewMemo(func() bool {
		_ = rv.versionSig.Get()
		return st.core.SelectedID() == noteID
	})
	expandedMemo := ui.NewMemo(func() bool {
		_ = rv.versionSig.Get()
		if rec, _, ok := st.noteLookup(noteID); ok {
			return rec.Expanded
		}
		return false
	})
	editingMemo := ui.NewMemo(func() bool {
		_ = rv.versionSig.Get()
		return st.isEditingFor(noteID, rv.mountID) && !prop.ReadBool(rv.readOnly)
	})
	notEditingMemo := ui.NewMemo(func() bool {
		return !editingMemo.Get()
	})
	readers.WatchBool(editingMemo.Get, func(editing, _ bool) {
		if !alive || editing {
			return
		}
		editorSlot.CancelFocus()
	})
	var fullQuote, previewQuote string
	if rec, _, ok := st.noteLookup(noteID); ok {
		fullQuote, previewQuote = rec.Quote, rec.Preview
	}

	card := ui.Column().
		Key("ann-note-"+strconv.FormatUint(noteID, 16)).
		Role(ui.RoleGroup).
		Label(cardLabel).
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(8),
			s.Dynamic(func() s.Attr {
				tok := rv.tokens.Get()
				sel := selectedMemo.Get()
				rtl := rv.dirReader.Get() == ui.RightToLeft
				return themerecipe.ReviewCardStyle(tok, sel, rtl)
			}),
		)

	// A host may replace the public root's scroll handler.
	st.watchMarkerScroll(card)
	rv.escape.Bind(card)
	cardFocused = ui.Untrack(card.FocusWithin)
	ui.Effect(func() { cardFocused = card.FocusWithin() })
	card.OnFocusLeave(func() { cardFocused = false })
	var readOnlyBody, doneBtn ui.Element
	revealCard := func() {
		card.ScrollIntoView(ui.ScrollIntoViewOptions{})
		// In a short viewport the quote may occupy the entire visible card.
		body := readingSlot.Element()
		if editingMemo.Peek() {
			doneBtn.ScrollIntoView(ui.ScrollIntoViewOptions{})
			body = editorSlot.Element()
		} else if peekBool(rv.readOnly) {
			body = readOnlyBody
		}
		body.ScrollIntoView(ui.ScrollIntoViewOptions{})
	}
	card.Children(func() {
		// Quote header row (locate button when current, informational group when historical).
		quoteRow := ui.Row().
			Key("quote-row").
			Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Start), s.Gap(8))
		quoteRowSize := quoteRow.Size()
		rowWidthMemo := ui.NewMemoFunc(func() float32 {
			return quoteRowSize.Get().Width
		}, func(a, b float32) bool {
			return a > 0 && b > 0 && math.Abs(float64(a-b)) <= 0.5
		})
		// Measure truncation against the width available without the expand
		// button so showing or hiding the button never feeds back into its own
		// trigger width and oscillates.
		quoteTruncatedMemo := ui.NewMemo(func() bool {
			rowW := rowWidthMemo.Get()
			if rowW <= 0 || previewQuote == "" {
				return false
			}
			_ = c.Locale()
			_ = c.Zoom()
			tok := rv.tokens.Get()
			fontAttr := s.Of(
				s.FontSize(tok.Typography.Label),
				s.FontWeight(400),
				s.LineHeight(1.5),
			)
			if tok.Typography.UIFont != "" {
				fontAttr = s.Of(s.Font(tok.Typography.UIFont), fontAttr)
			}
			avail := rowW
			if rv.notReadOnlyMemo.Get() {
				avail -= theme.ControlHeightSmall + 8
			}
			if rv.validMemo.Get() {
				avail -= 2 * theme.BorderWidthBase
			}
			if num := numText(); num != "" {
				avail -= c.ShapeText(num, fontAttr, 0).Width + 8
			}
			if avail <= 0 {
				return true
			}
			layout := c.ShapeText(previewQuote, s.Of(fontAttr, s.MaxLines(2)), avail)
			return layout != nil && layout.Truncated
		})
		effectiveExpandedMemo := ui.NewMemo(func() bool {
			return expandedMemo.Get() && quoteTruncatedMemo.Get()
		})
		quoteDisplayText := func() string {
			if effectiveExpandedMemo.Get() {
				return fullQuote
			}
			return previewQuote
		}

		quoteRow.Children(func() {
			renderQuoteInner := func() {
				ui.Row().
					Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8), s.Align(s.Start)).
					Children(func() {
						ui.Text(numText).Style(
							s.LineHeight(1.5),
							s.Shrink(0),
							s.FontWeight(400),
							paintutil.LabelSize(rv.tokens),
							s.TextColor(func() s.Color { return rv.tokens.Get().Action.InlineText }),
						)
						ui.Text(quoteDisplayText).Style(
							s.Grow(1),
							s.MinWidth(0),
							s.LineHeight(1.5),
							s.FontWeight(400),
							paintutil.LabelSize(rv.tokens),
							paintutil.MutedText(rv.tokens),
							s.Dynamic(func() s.Attr {
								if effectiveExpandedMemo.Get() {
									return s.MaxLines(0)
								}
								return s.MaxLines(2)
							}),
						)
					})
			}

			ui.Show(rv.validMemo, func() {
				quoteBtn := button.Button(sourceLabel, button.Options{
					Style: button.Style{
						Size:    button.Small,
						Variant: button.Quiet,
					},
					Content: renderQuoteInner,
				}).
					Key("quote-valid").
					Tooltip(sourceLabel).
					Description(fullQuote).
					Style(
						s.Grow(1),
						s.MinWidth(0),
						s.Height(s.Auto),
						s.MinHeight(0),
						s.Padding(2, 0),
						s.Justify(s.Start),
						s.Align(s.Start),
					)
				quoteSlot.Bind(quoteBtn)
				mount.IgnoreInheritedRepeat(quoteBtn)
				rv.bindCardAction(quoteBtn, func() bool {
					return alive && rv.gate.Peek().CanAct() && !rv.disabledNow() && st.core.SameDocument(rv.docMemo.Peek().coreDoc())
				}, func() {
					if _, exists := st.core.NoteByID(noteID); !exists {
						return
					}
					if st.LocateSource(noteID) {
						if rv.onLocate != nil {
							if live, ok := st.core.NoteByID(noteID); ok {
								rv.onLocate(fromCoreNote(live))
							}
						}
					}
				})
				attachLocationReveal(c, st, quoteBtn, revealCard, noteID, false, rv.locSeqSig, rv.gate, func() bool { return rv.disabledNow() }, rv.validMemo)
			})

			notValidMemo := ui.NewMemo(func() bool { return !rv.validMemo.Get() })
			ui.Show(notValidMemo, func() {
				// The historical quote is information, not a disabled action.
				ui.Column().
					Key("quote-historical").
					Role(ui.RoleGroup).
					Label(i18n.Live(c, "annotationQuote")).
					Description(fullQuote).
					Style(
						s.Grow(1),
						s.MinWidth(0),
						s.Padding(2, 0),
						paintutil.ControlRadius(rv.tokens),
					).
					Children(renderQuoteInner)
			})

			ui.Show(quoteTruncatedMemo, func() {
				expandLabel := func() string {
					key := "annotationExpandQuote"
					if effectiveExpandedMemo.Get() {
						key = "annotationCollapseQuote"
					}
					return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
				}
				expandBtn := button.Button(expandLabel, button.Options{
					Style: button.Style{
						Size:     button.Small,
						Variant:  button.Quiet,
						IconOnly: true,
					},
					Icon: func() *ui.SVG {
						if effectiveExpandedMemo.Get() {
							return icons.ChevronUp()
						}
						return icons.ChevronDown()
					},
				}).Key("expand")
				rv.bindCardAction(expandBtn, func() bool {
					return alive && rv.gate.Peek().CanAct() && !rv.disabledNow()
				}, func() {
					st.toggleExpanded(noteID)
				})
			})

			ui.Show(rv.notReadOnlyMemo, func() {
				removeBtn := button.IconButton(i18n.Live(c, "annotationRemove"), icons.X(), button.Style{
					Size:    button.Small,
					Variant: button.Quiet,
				}).Key("remove")
				removeSlot.Bind(removeBtn)
				removeBtn.OnKey(mount.RepeatActivation)
				mount.IgnoreInheritedRepeat(removeBtn)
				repeat := rv.guardRemove(removeBtn)
				rv.bindCardAction(removeBtn, func() bool {
					return !repeat() && alive && rv.gate.Peek().CanAct() && !rv.disabledNow() && !peekBool(rv.readOnly)
				}, func() {
					st.Remove(noteID)
				})
			})
		})

		// Keep the native editor mounted across reading/editing and note reorders
		// so focus, selection, and undo belong to this stable note identity.
		hub := overlay.NewInputHub()
		var ta *ui.TextAreaElement
		editWrap := hub.Wrap(func() {
			ta = textarea.TextArea(commentSig, textarea.Options{
				Label:    noteLabel,
				ReadOnly: rv.readOnly,
				MinLines: 2,
				MaxLines: 5,
			})
			// End the old input method session before hiding a retired edit.
			ta.InputMethod(editingMemo.Get)
			ta.Element.Key("comment")
		})
		editWrap.Style(s.Width(s.Fill), s.MinWidth(0)).Hidden(notEditingMemo.Get)

		if ta != nil && ta.Valid() {
			editorSlot.Bind(ta.Element)
			mount.IgnoreInheritedRepeat(ta.Element)
			editSyncInit := false
			ui.Watch(commentSig.Get, func(next, _ string) {
				if !editSyncInit {
					editSyncInit = true
					return
				}
				if !alive {
					return
				}
				st.applyNoteComment(noteID, next)
			})
		}

		doneBtn = button.Button(i18n.Live(c, "annotationDone"), button.Options{
			Style: button.Style{
				Size:    button.Small,
				Variant: button.Quiet,
			},
			Icon: icons.Check,
		}).Key("done").OnKey(mount.RepeatActivation).Style(s.AlignSelf(s.End)).Hidden(notEditingMemo.Get)
		mount.IgnoreInheritedRepeat(doneBtn)

		editAvailable := func() bool {
			return alive && rv.gate.Peek().CanAct() && !rv.disabledNow() && !peekBool(rv.readOnly) && st.isEditingFor(noteID, rv.mountID)
		}
		done := rv.doneClicks.Guard(doneBtn, true, func() bool {
			if st.isEditingFor(noteID, rv.mountID) {
				st.finishEditingFor(rv.mountID)
				ui.Flush()
				readingSlot.Focus()
				return true
			}
			return false
		})
		cancelEdit := func() {
			rv.escape.Take()
			done()
		}
		card.OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEscape && k.Mods == 0 && editAvailable() {
				if k.Repeat {
					return true
				}
				cancelEdit()
				return true
			}
			return false
		})
		attachCommentActions(ta, hub, doneBtn, done, cancelEdit, editAvailable, nil)

		// Reading view shown when not editing this note.
		commentStyle := s.Dynamic(func() s.Attr {
			if strings.TrimSpace(commentSig.Get()) == "" {
				return paintutil.SecondaryBody(rv.tokens)
			}
			return paintutil.PrimaryBody(rv.tokens)
		})
		displayComment := func() string {
			txt := commentSig.Get()
			if strings.TrimSpace(txt) == "" {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "annotationPlaceholder", nil)
			}
			return txt
		}

		showReadOnlyText := ui.NewMemo(func() bool {
			return notEditingMemo.Get() && prop.ReadBool(rv.readOnly)
		})
		showReadButton := ui.NewMemo(func() bool {
			return notEditingMemo.Get() && !prop.ReadBool(rv.readOnly)
		})

		ui.Show(showReadOnlyText, func() {
			ui.Text(displayComment).Ref(&readOnlyBody).
				Selectable().
				Style(
					s.LineHeight(1.5),
					commentStyle,
				)
		})

		ui.Show(showReadButton, func() {
			reading := button.Button(noteLabel, button.Options{
				Style: button.Style{
					Size:    button.Small,
					Variant: button.Quiet,
				},
				Content: func() {
					ui.Text(displayComment).Style(
						s.Width(s.Fill),
						s.LineHeight(1.5),
						s.FontWeight(400),
						commentStyle,
					)
				},
			}).
				Key("read-comment").
				Description(displayComment).
				Tooltip(i18n.Live(c, "annotationEdit")).
				Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Height(s.Auto),
					s.MinHeight(0),
					s.Padding(4, 0),
					s.Justify(s.Start),
					s.Align(s.Start),
				)
			readingSlot.Bind(reading)
			reading.OnKey(mount.RepeatActivation)
			mount.IgnoreInheritedRepeat(reading)
			rv.bindCardAction(reading, func() bool {
				return alive && rv.gate.Peek().CanAct() && !rv.disabledNow() && !peekBool(rv.readOnly)
			}, func() {
				if st.beginEditingFor(noteID, rv.mountID) {
					ui.Flush()
					editorSlot.Focus()
					revealCard()
				}
			})
		})
	})
}

var emptyNoteIndex = &noteIndex{}

type noteIndex struct {
	rawIDs []uint64
	keys   []string
	ids    map[string]uint64
}

func newNoteIndex(n int) *noteIndex {
	if n <= 0 {
		return emptyNoteIndex
	}
	return &noteIndex{
		rawIDs: make([]uint64, 0, n),
		keys:   make([]string, 0, n),
		ids:    make(map[string]uint64, n),
	}
}

func (idx *noteIndex) add(id uint64) {
	key := strconv.FormatUint(id, 10)
	idx.rawIDs = append(idx.rawIDs, id)
	idx.keys = append(idx.keys, key)
	idx.ids[key] = id
}

func (idx *noteIndex) matchesMarkers(records []*annotationcore.NoteRecord, indices []int) bool {
	if idx == nil {
		return false
	}
	j := 0
	for _, recIdx := range indices {
		if recIdx < 0 || recIdx >= len(records) {
			continue
		}
		if j >= len(idx.rawIDs) || idx.rawIDs[j] != records[recIdx].ID {
			return false
		}
		j++
	}
	return j == len(idx.rawIDs)
}

func (idx *noteIndex) matchesRecords(records []*annotationcore.NoteRecord) bool {
	if idx == nil || len(idx.rawIDs) != len(records) {
		return false
	}
	for i, rec := range records {
		if idx.rawIDs[i] != rec.ID {
			return false
		}
	}
	return true
}

func sameNoteIndex(a, b *noteIndex) bool {
	if a == b {
		return true
	}
	return slices.Equal(a.keys, b.keys)
}
