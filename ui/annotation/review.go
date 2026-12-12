package annotation

import (
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type reviewMountOwner struct {
	state *State
}

// ReviewOptions configures the collected-note list and one explicit submission.
// Busy prevents another submission while leaving current comments editable.
// OnSubmit receives a detached snapshot and must schedule host work promptly;
// this component never clears feedback on its own or interprets a save receipt.
// OnLocate lets a host reveal its reader before the requested marker is built.
//
// Optional *Func fields reactively override their static counterparts when
// non-nil. When StateFunc returns nil, any previously mounted State finishes
// inline editing immediately and the review hides without adding flex gap.
type ReviewOptions struct {
	StateFunc        func() *State
	DocumentFunc     func() *Document
	Title            string
	TitleFunc        func() string
	Busy             bool
	BusyFunc         func() bool
	ReadOnly         bool
	ReadOnlyFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	Disabled         bool
	DisabledFunc     func() bool
	OnSubmit         func(Feedback)
	OnSubmitFunc     func() func(Feedback)
	OnLocate         func(Note)
	OnLocateFunc     func() func(Note)
}

// Review builds compact quotes/comments, single-note inline editing, removal
// actions and overall feedback. Editing changes the current comment immediately;
// Done or Escape returns to reading without rolling it back. Native editors
// retain their identity and undo while hidden in reading mode.
// Share the same retained State with Reader in this window, including when one
// surface is hidden. A different document keeps notes readable but disables
// source location and submission. Source text and host chat drafts never change.
// Passing a nil state without StateFunc returns an empty element.
func Review(state *State, current *Document, o ReviewOptions) ui.Element {
	if state == nil && o.StateFunc == nil {
		return ui.Element{}
	}
	c := ui.Current()

	// Outer root carries caller layout/Disabled without internal Disabled
	// overrides so caller-chained .Disabled(true) is never clobbered.
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(12))
	rootSentinel := paintutil.DisabledProbe(root)
	probe := attachHostProbe(c, root)
	tokens := probe.palette.WithPreferences(c)
	rootShown := root.InView(ui.InViewOptions{
		Margin: s.Edges{Top: 1e6, Right: 1e6, Bottom: 1e6, Left: 1e6},
	})
	winHidden := c.WindowHidden()

	dirReader := ui.NewMemo(func() ui.Direction {
		dir := c.Direction()
		if root.Valid() {
			root.Children(func() {
				dir = ui.Untrack(c.Direction)
			})
		}
		return dir
	})

	readDoc := func() *Document { return current }
	if o.DocumentFunc != nil {
		m := ui.NewMemo(o.DocumentFunc)
		readDoc = m.Get
	}
	readTitle := readers.Value(o.Title, o.TitleFunc)
	readBusy := readers.Value(o.Busy, o.BusyFunc)
	readReadOnly := readers.Value(o.ReadOnly, o.ReadOnlyFunc)
	readOwnReduce := readers.Value(o.ReduceMotion, o.ReduceMotionFunc)
	readOwnDis := readers.Value(o.Disabled, o.DisabledFunc)
	readOnSubmit := func() func(Feedback) {
		if o.OnSubmitFunc != nil {
			return o.OnSubmitFunc()
		}
		return o.OnSubmit
	}
	readOnLocate := func() func(Note) {
		if o.OnLocateFunc != nil {
			return o.OnLocateFunc()
		}
		return o.OnLocate
	}

	reducedReader := motion.Reduced(readOwnReduce)
	reducedMemo := ui.NewMemo(func() bool { return reducedReader.Get() })
	effectiveDis := ui.NewMemo(func() bool {
		return readOwnDis() || probe.disSig.Get()
	})
	disabledNow := func() bool {
		return ui.Untrack(readOwnDis) || probe.disSig.Peek() || paintutil.DisabledNow(root, rootSentinel)
	}
	docMemo := ui.NewMemo(readDoc)

	mountInner := func(st *State) {
		if st == nil {
			return
		}
		inner := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(12))
		if o.DisabledFunc != nil {
			inner.Disabled(readOwnDis)
		} else if o.Disabled {
			inner.Disabled(true)
		}
		inner.Children(func() {
			mountReviewState(reviewStateDeps{
				c:            c,
				root:         root,
				rootShown:    rootShown,
				winHidden:    winHidden,
				tokens:       tokens,
				dirReader:    dirReader,
				reducedMemo:  reducedMemo,
				effectiveDis: effectiveDis,
				disabledNow:  disabledNow,
				st:           st,
				docMemo:      docMemo,
				readTitle:    readTitle,
				readBusy:     readBusy,
				readReadOnly: readReadOnly,
				readOnSubmit: readOnSubmit,
				readOnLocate: readOnLocate,
			})
		})
	}

	if o.StateFunc != nil {
		var (
			curSlot stateOwnerSlot
			hasSlot bool
		)
		ownerMemo := ui.NewMemo(func() stateOwnerSlot {
			next := o.StateFunc()
			if !hasSlot || curSlot.st != next {
				curSlot = stateOwnerSlot{st: next, gen: curSlot.gen + 1}
				hasSlot = true
			}
			return curSlot
		})
		isNilState := ui.NewMemo(func() bool { return ownerMemo.Get().st == nil })
		root.Hidden(isNilState.Get)
		ownerList := ui.NewMemoFunc(func() []stateOwnerSlot {
			slot := ownerMemo.Get()
			if slot.st == nil {
				return nil
			}
			return []stateOwnerSlot{slot}
		}, slices.Equal)
		root.Children(func() {
			ui.For(ownerList, func(slot stateOwnerSlot) uint64 { return slot.gen }, func(slot stateOwnerSlot) {
				mountInner(slot.st)
			})
		})
	} else {
		root.Children(func() {
			mountInner(state)
		})
	}

	return root
}

type reviewStateDeps struct {
	c            *ui.Context
	root         ui.Element
	rootShown    ui.Reader[bool]
	winHidden    ui.Reader[bool]
	tokens       ui.Reader[*theme.Tokens]
	dirReader    ui.Reader[ui.Direction]
	reducedMemo  *ui.Memo[bool]
	effectiveDis *ui.Memo[bool]
	disabledNow  func() bool
	st           *State
	docMemo      *ui.Memo[*Document]
	readTitle    func() string
	readBusy     func() bool
	readReadOnly func() bool
	readOnSubmit func() func(Feedback)
	readOnLocate func() func(Note)
}

func mountReviewState(d reviewStateDeps) {
	c := d.c
	st := d.st
	alive := true

	versionSig := st.versionSignal()
	locSeqSig := st.locSeqSignal()
	commentVerSig := st.commentVerSignal()
	messageSig := st.messageSignal()

	// Finish inline editing cleanly on unmount or StateFunc swap using a
	// review-specific owner type so Reader and Review never supersede each other.
	mount.Bind(reviewMountOwner{state: st}, func(old reviewMountOwner) {
		if old.state != nil {
			old.state.finishEditing()
		}
	})
	ui.OnCleanup(func() { alive = false })

	// Retire active inline editing whenever window hides, route hides/disables,
	// ReadOnly activates, or the supplied source document changes.
	type editGuardEnv struct {
		hidden   bool
		dis      bool
		readOnly bool
		doc      *Document
		hiddenRt bool
	}
	seenShown := d.rootShown.Peek()
	var lastDoc *Document
	guardInit := false
	readers.WatchSnapshot(func() editGuardEnv {
		shown := d.rootShown.Get()
		if shown {
			seenShown = true
		}
		return editGuardEnv{
			hidden:   d.winHidden.Get(),
			dis:      d.effectiveDis.Get(),
			readOnly: d.readReadOnly(),
			doc:      d.docMemo.Get(),
			hiddenRt: seenShown && !shown,
		}
	}, func(next, _ editGuardEnv) {
		if !alive {
			return
		}
		if !guardInit {
			guardInit = true
			lastDoc = next.doc
			if next.hidden || next.dis || next.readOnly {
				st.finishEditing()
			}
			return
		}
		docChanged := lastDoc != next.doc && !lastDoc.same(next.doc)
		lastDoc = next.doc
		if next.hidden || next.dis || next.readOnly || docChanged || next.hiddenRt {
			st.finishEditing()
		}
	})

	validMemo := ui.NewMemo(func() bool {
		_ = versionSig.Get()
		doc := d.docMemo.Get()
		return st.core.SameDocument(doc.coreDoc())
	})
	showNoticeMemo := ui.NewMemo(func() bool {
		_ = versionSig.Get()
		doc := d.docMemo.Get()
		return st.core.ShouldShowReviewNotice(doc.coreDoc())
	})
	noteIDsMemo := ui.NewMemoFunc(func() []uint64 {
		_ = versionSig.Get()
		records := st.core.NoteRecords()
		if len(records) == 0 {
			return nil
		}
		out := make([]uint64, len(records))
		for i, n := range records {
			out[i] = n.ID
		}
		return out
	}, slices.Equal)
	isEmptyMemo := ui.NewMemo(func() bool {
		return len(noteIDsMemo.Get()) == 0
	})
	countText := func() string {
		return strconv.Itoa(len(noteIDsMemo.Get()))
	}
	titleText := func() string {
		if t := d.readTitle(); t != "" {
			return t
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "annotationReview", nil)
	}
	notReadOnlyMemo := ui.NewMemo(func() bool {
		return !d.readReadOnly()
	})

	// Header row.
	ui.Row().
		Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).
		Children(func() {
			ui.Icon(icons.MessageSquare()).Style(
				s.Width(16),
				s.Height(16),
				s.Dynamic(func() s.Attr {
					return s.TextColor(d.tokens.Get().Text.Muted)
				}),
			)
			ui.Text(titleText).Style(
				s.Grow(1),
				s.FontWeight(600),
				s.Dynamic(func() s.Attr {
					tok := d.tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Subheading-1), s.TextColor(tok.Text.Primary))
				}),
			)
			ui.Text(countText).Style(
				s.Dynamic(func() s.Attr {
					tok := d.tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
				}),
			)
		})

	// Source-change notice when Reader is not visibly showing the merged notice.
	ui.Show(showNoticeMemo.Get, func() {
		sourceChangedNotice(c)
	})

	// Empty state message.
	ui.Show(isEmptyMemo.Get, func() {
		ui.Text(func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "annotationEmpty", nil)
		}).Style(
			s.Padding(8, 0),
			s.LineHeight(1.6),
			s.Dynamic(func() s.Attr {
				tok := d.tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Label), s.TextColor(tok.Text.Muted))
			}),
		)
	})

	// Keyed note cards keeping native editors alive across reorder and read mode.
	ui.For(noteIDsMemo, func(id uint64) uint64 { return id }, func(noteID uint64) {
		mountReviewCard(d, noteID, versionSig, locSeqSig, commentVerSig, validMemo, notReadOnlyMemo)
	})

	// Overall feedback section.
	ui.Column().
		Key("overall-section").
		Style(s.Width(s.Fill), s.MinWidth(0), s.Margin(8, 0), s.Gap(8)).
		Children(func() {
			ui.Text(func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "annotationOverall", nil)
			}).Style(
				s.FontWeight(600),
				s.Dynamic(func() s.Attr {
					tok := d.tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Label), s.TextColor(tok.Text.Primary))
				}),
			)
			overallTA := textarea.TextArea(messageSig, textarea.Options{
				LabelFunc: func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "annotationOverall", nil)
				},
				PlaceholderFunc: func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "annotationOverallPlaceholder", nil)
				},
				ReadOnlyFunc: d.readReadOnly,
				MinLines:     2,
				MaxLines:     5,
			})
			overallTA.Element.Key("ann-overall-" + st.stateID())
			msgInit := false
			ui.Watch(messageSig.Get, func(next, _ string) {
				if !msgInit {
					msgInit = true
					return
				}
				if !alive {
					return
				}
				st.message = next
				st.bumpCommentVer()
			})
		})

	// Explicit submission button (hidden when ReadOnly).
	eligibleMemo := ui.NewMemo(func() bool {
		_ = versionSig.Get()
		_ = commentVerSig.Get()
		msg := messageSig.Get()
		return st.core.HasSubmittableFeedback(msg)
	})
	hasOnSubmitMemo := ui.NewMemo(func() bool {
		return d.readOnSubmit() != nil
	})
	submitDisMemo := ui.NewMemo(func() bool {
		return !validMemo.Get() || !eligibleMemo.Get() || !hasOnSubmitMemo.Get()
	})
	ui.Show(notReadOnlyMemo.Get, func() {
		submitBtn := button.Button(func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "annotationSubmit", nil)
		}, button.Options{
			Style: button.Style{
				Variant:          button.Primary,
				Size:             button.Small,
				DisabledFunc:     submitDisMemo.Get,
				BusyFunc:         d.readBusy,
				ReduceMotionFunc: d.reducedMemo.Get,
			},
			Icon: icons.Send(),
		}).Key("submit").Style(s.AlignSelf(s.End))

		attachGuardedClick(submitBtn, func() bool {
			return alive && !d.winHidden.Peek() && !d.disabledNow() && !ui.Untrack(d.readReadOnly) && !ui.Untrack(d.readBusy)
		}, func() {
			fn := ui.Untrack(d.readOnSubmit)
			if fn == nil {
				return
			}
			if feedback, err := st.Feedback(d.docMemo.Peek()); err == nil {
				fn(feedback)
			}
		})
	})
}

func mountReviewCard(
	d reviewStateDeps,
	noteID uint64,
	versionSig *ui.Signal[uint64],
	locSeqSig *ui.Signal[uint64],
	commentVerSig *ui.Signal[uint64],
	validMemo *ui.Memo[bool],
	notReadOnlyMemo *ui.Memo[bool],
) {
	c := d.c
	st := d.st
	alive := true
	ui.OnCleanup(func() { alive = false })

	u := st.noteUIFor(noteID)
	var initialComment string
	if live, ok := st.core.NoteByID(noteID); ok {
		initialComment = live.Comment
	}
	commentSig := st.commentSignalFor(noteID, initialComment)

	numMemo := ui.NewMemo(func() int {
		_ = versionSig.Get()
		return noteOrderNumber(st, noteID)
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
		_ = versionSig.Get()
		return st.core.SelectedID() == noteID
	})
	expandedMemo := ui.NewMemo(func() bool {
		_ = versionSig.Get()
		for _, rec := range st.core.NoteRecords() {
			if rec.ID == noteID {
				return rec.Expanded
			}
		}
		return false
	})
	editingMemo := ui.NewMemo(func() bool {
		_ = versionSig.Get()
		return st.core.EditingID() == noteID && !d.readReadOnly()
	})
	notEditingMemo := ui.NewMemo(func() bool {
		return !editingMemo.Get()
	})
	quoteInfo := func() (full, preview string) {
		for _, rec := range st.core.NoteRecords() {
			if rec.ID == noteID {
				return rec.Quote, rec.Preview
			}
		}
		return "", ""
	}
	quoteFullText := func() string {
		_ = versionSig.Get()
		full, _ := quoteInfo()
		return full
	}
	quoteDisplayText := func() string {
		_ = versionSig.Get()
		full, preview := quoteInfo()
		if expandedMemo.Get() {
			return full
		}
		return preview
	}

	card := ui.Column().
		Key("ann-note-"+strconv.FormatUint(noteID, 16)).
		Role(ui.RoleGroup).
		Label(cardLabel).
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Padding(12),
			s.Gap(8),
			s.Dynamic(func() s.Attr {
				tok := d.tokens.Get()
				sel := selectedMemo.Get()
				rtl := d.dirReader.Get() == ui.RightToLeft
				bg := s.Transparent
				borderColor := tok.Border.Base
				bw := s.BorderWidth(1)
				if sel {
					bg = tok.Selection.Surface
					borderColor = tok.Selection.Border
					if tok.Traits.StrokeElevation {
						borderColor = tok.Focus.Ring
						if rtl {
							bw = s.BorderWidth(1, 3, 1, 1)
						} else {
							bw = s.BorderWidth(1, 1, 1, 3)
						}
					}
				}
				return s.Of(
					s.Radius(tok.Radius.Card),
					bw,
					s.BorderColor(borderColor),
					s.Background(bg),
				)
			}),
		)

	card.Children(func() {
		// Quote header row (locate button when current, informational group when historical).
		ui.Row().
			Key("quote-row").
			Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Start), s.Gap(8)).
			Children(func() {
				renderQuoteInner := func() {
					ui.Row().
						Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8), s.Align(s.Start)).
						Children(func() {
							ui.Text(numText).Style(
								s.LineHeight(1.5),
								s.Shrink(0),
								s.Dynamic(func() s.Attr {
									tok := d.tokens.Get()
									return s.Of(s.FontSize(tok.Typography.Label), s.TextColor(tok.Action.InlineText))
								}),
							)
							ui.Text(quoteDisplayText).Style(
								s.Grow(1),
								s.MinWidth(0),
								s.LineHeight(1.5),
								s.Dynamic(func() s.Attr {
									tok := d.tokens.Get()
									if expandedMemo.Get() {
										return s.Of(
											s.FontSize(tok.Typography.Label),
											s.TextColor(tok.Text.Muted),
											s.MaxLines(0),
										)
									}
									return s.Of(
										s.FontSize(tok.Typography.Label),
										s.TextColor(tok.Text.Muted),
										s.MaxLines(2),
									)
								}),
							)
						})
				}

				ui.Show(validMemo.Get, func() {
					quoteBtn := ui.ButtonBase().
						Key("quote-valid").
						Label(sourceLabel).
						Tooltip(sourceLabel).
						Description(quoteFullText).
						Style(
							s.Grow(1),
							s.MinWidth(0),
							s.Padding(2, 0),
							s.Dynamic(func() s.Attr {
								tok := d.tokens.Get()
								return s.Radius(tok.Radius.Control)
							}),
						)
					styleReviewAction(quoteBtn, d.tokens)
					quoteBtn.Children(renderQuoteInner)
					attachGuardedClick(quoteBtn, func() bool {
						return alive && !d.winHidden.Peek() && !d.disabledNow() && st.core.SameDocument(d.docMemo.Peek().coreDoc())
					}, func() {
						if _, exists := st.core.NoteByID(noteID); !exists {
							return
						}
						if st.LocateSource(noteID) {
							if fn := ui.Untrack(d.readOnLocate); fn != nil {
								if live, ok := st.core.NoteByID(noteID); ok {
									fn(fromCoreNote(live))
								}
							}
						}
					})
					attachLocationReveal(c, st, quoteBtn, noteID, false, locSeqSig, d.winHidden, d.effectiveDis, d.disabledNow, validMemo)
				})

				notValidMemo := ui.NewMemo(func() bool { return !validMemo.Get() })
				ui.Show(notValidMemo.Get, func() {
					// The historical quote is information, not a disabled action.
					ui.Column().
						Key("quote-historical").
						Role(ui.RoleGroup).
						Label(func() string {
							return i18n.TextFor(i18n.ResolveLocaleIn(c), "annotationQuote", nil)
						}).
						Description(quoteFullText).
						Style(
							s.Grow(1),
							s.MinWidth(0),
							s.Padding(2, 0),
							s.Dynamic(func() s.Attr {
								return s.Radius(d.tokens.Get().Radius.Control)
							}),
						).
						Children(renderQuoteInner)
				})

				expandLabel := func() string {
					key := "annotationExpandQuote"
					if expandedMemo.Get() {
						key = "annotationCollapseQuote"
					}
					return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
				}
				expandBtn := button.Button(expandLabel, button.Options{
					Style: button.Style{
						Size:             button.Small,
						Variant:          button.Quiet,
						IconOnly:         true,
						ReduceMotionFunc: d.reducedMemo.Get,
					},
					IconFunc: func() *ui.SVG {
						if expandedMemo.Get() {
							return icons.ChevronUp()
						}
						return icons.ChevronDown()
					},
				}).Key("expand")
				attachGuardedClick(expandBtn, func() bool {
					return alive && !d.winHidden.Peek() && !d.disabledNow()
				}, func() {
					st.toggleExpanded(noteID)
				})

				ui.Show(notReadOnlyMemo.Get, func() {
					removeBtn := button.IconButton(func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "annotationRemove", nil)
					}, icons.X(), button.Style{
						Size:             button.Small,
						Variant:          button.Quiet,
						ReduceMotionFunc: d.reducedMemo.Get,
					}).Key("remove")
					attachGuardedClick(removeBtn, func() bool {
						return alive && !d.winHidden.Peek() && !d.disabledNow() && !ui.Untrack(d.readReadOnly)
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
				LabelFunc:    noteLabel,
				ReadOnlyFunc: d.readReadOnly,
				MinLines:     2,
				MaxLines:     5,
			})
			ta.Element.Key("comment")
		})
		editWrap.Style(s.Width(s.Fill), s.MinWidth(0)).Hidden(notEditingMemo.Get)

		if ta != nil && ta.Valid() {
			u.editor.Bind(ta.Element)
			editSyncInit := false
			ui.Watch(commentSig.Get, func(next, _ string) {
				if !editSyncInit {
					editSyncInit = true
					return
				}
				if !alive {
					return
				}
				st.updateFromEditor(noteID, next)
			})
		}

		doneBtn := button.Button(func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "annotationDone", nil)
		}, button.Options{
			Style: button.Style{
				Size:             button.Small,
				Variant:          button.Quiet,
				ReduceMotionFunc: d.reducedMemo.Get,
			},
			Icon: icons.Check(),
		}).Key("done").Style(s.AlignSelf(s.End)).Hidden(notEditingMemo.Get)

		editAvailable := func() bool {
			return alive && !d.winHidden.Peek() && !d.disabledNow() && !ui.Untrack(d.readReadOnly) && st.core.EditingID() == noteID
		}
		done := func() {
			if st.core.EditingID() == noteID {
				st.finishEditing()
				ui.Flush()
				if curUI := st.noteUI[noteID]; curUI != nil {
					curUI.reading.Focus()
				}
			}
		}
		attachCommentActions(ta, hub, doneBtn, done, done, editAvailable, nil)

		// Reading view shown when not editing this note.
		displayComment := func() string {
			_ = commentVerSig.Get()
			txt := commentSig.Get()
			if txt == "" {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "annotationPlaceholder", nil)
			}
			return txt
		}

		showReadOnlyText := ui.NewMemo(func() bool {
			return notEditingMemo.Get() && d.readReadOnly()
		})
		showReadButton := ui.NewMemo(func() bool {
			return notEditingMemo.Get() && !d.readReadOnly()
		})

		ui.Show(showReadOnlyText.Get, func() {
			ui.Text(displayComment).
				Selectable().
				Style(
					s.LineHeight(1.5),
					s.Dynamic(func() s.Attr {
						tok := d.tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Body), s.TextColor(tok.Text.Primary))
					}),
				)
		})

		ui.Show(showReadButton.Get, func() {
			reading := ui.ButtonBase().
				Key("read-comment").
				Label(noteLabel).
				Description(displayComment).
				Tooltip(func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "annotationEdit", nil)
				}).
				Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Padding(4, 0),
					s.Dynamic(func() s.Attr {
						return s.Radius(d.tokens.Get().Radius.Control)
					}),
				)
			styleReviewAction(reading, d.tokens)
			u.reading.Bind(reading)
			reading.Children(func() {
				ui.Text(displayComment).Style(
					s.Width(s.Fill),
					s.LineHeight(1.5),
					s.Dynamic(func() s.Attr {
						tok := d.tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Body), s.TextColor(tok.Text.Primary))
					}),
				)
			})
			attachGuardedClick(reading, func() bool {
				return alive && !d.winHidden.Peek() && !d.disabledNow() && !ui.Untrack(d.readReadOnly)
			}, func() {
				if st.beginEditing(noteID) {
					ui.Flush()
					if curUI := st.noteUI[noteID]; curUI != nil {
						curUI.editor.Focus()
					}
				}
			})
		})
	})
}

func styleReviewAction(action ui.Element, tokens ui.Reader[*theme.Tokens]) {
	if !action.Valid() {
		return
	}
	action.Style(s.Dynamic(func() s.Attr {
		hover := tokens.Get().Action.GhostHover
		return s.Of(
			s.Background(s.Transparent),
			s.Hover(s.Background(hover)),
			s.FocusVisible(s.Background(hover)),
		)
	}))
}
