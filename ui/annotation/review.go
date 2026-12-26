package annotation

import (
	"math"
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/annotationcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	tokens := observePreferredTokens(c, root)
	effectiveDis := paintutil.EffectiveDisabled(root)
	disSentinel := paintutil.DisabledProbe(root)
	disabledNow := func() bool {
		return !root.Valid() || paintutil.DisabledNow(root, disSentinel)
	}
	ui.OnCleanup(func() {
		disSentinel = ui.Element{}
		root = ui.Element{}
	})

	rootShown := root.InView(ui.InViewOptions{
		Margin: s.Edges{Top: 1e6, Right: 1e6, Bottom: 1e6, Left: 1e6},
	})
	winHidden := c.WindowHidden()
	dirReader := mount.WatchDirection(c, root)
	docMemo := ui.NewMemo(readDoc)

	root.Children(func() {
		mountReviewState(reviewStateDeps{
			c:            c,
			rootShown:    rootShown,
			winHidden:    winHidden,
			tokens:       tokens,
			dirReader:    dirReader,
			effectiveDis: effectiveDis,
			disabledNow:  disabledNow,
			st:           state,
			docMemo:      docMemo,
			title:        o.Title,
			busy:         o.Busy,
			readOnly:     o.ReadOnly,
			onSubmit:     o.OnSubmit,
			onLocate:     o.OnLocate,
		})
	})

	return root
}

type reviewStateDeps struct {
	c            *ui.Context
	rootShown    ui.Reader[bool]
	winHidden    ui.Reader[bool]
	tokens       ui.Reader[*theme.Tokens]
	dirReader    ui.Reader[ui.Direction]
	effectiveDis ui.Reader[bool]
	disabledNow  func() bool
	st           *State
	docMemo      *ui.Memo[*Document]
	title        prop.Text
	busy         prop.Bool
	readOnly     prop.Bool
	onSubmit     func(Feedback)
	onLocate     func(Note)
}

func mountReviewState(d reviewStateDeps) {
	c := d.c
	st := d.st
	alive := true

	versionSig := st.versionSignal()
	locSeqSig := st.locSeqSignal()
	commentVerSig := st.commentVerSignal()
	messageSig := st.messageSignal()

	st.reviewMount++
	mountID := st.reviewMount
	ui.OnCleanup(func() {
		alive = false
		if st.reviewMount == mountID {
			st.finishEditing()
		}
	})

	// Retire active inline editing whenever window hides, route hides/disables,
	// ReadOnly activates, or the supplied source document changes.
	type guardSnap struct {
		hidden   bool
		dis      bool
		readOnly bool
		hiddenRt bool
		doc      *Document
	}
	seenShown := d.rootShown.Peek()
	readers.WatchAny(func() any {
		shown := d.rootShown.Get()
		if shown {
			seenShown = true
		}
		return guardSnap{
			hidden:   d.winHidden.Get(),
			dis:      d.effectiveDis.Get(),
			readOnly: prop.ReadBool(d.readOnly),
			hiddenRt: seenShown && !shown,
			doc:      d.docMemo.Get(),
		}
	}, func(nextRaw, prevRaw any) {
		if !alive {
			return
		}
		next := nextRaw.(guardSnap)
		prev, initialized := prevRaw.(guardSnap)
		if !initialized {
			if next.hidden || next.dis || next.readOnly {
				st.finishEditing()
			}
			return
		}
		docChanged := prev.doc != next.doc && !prev.doc.same(next.doc)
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
	var cachedNoteIDs *noteIndex
	noteIDsMemo := ui.NewMemoFunc(func() *noteIndex {
		_ = versionSig.Get()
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
		return strconv.Itoa(len(noteIDsMemo.Get().keys))
	}
	titleText := func() string {
		if t := prop.ReadText(d.title); t != "" {
			return t
		}
		key := "annotationReview"
		if !validMemo.Get() && !isEmptyMemo.Get() {
			key = "annotationReviewOriginal"
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
	}
	notReadOnlyMemo := ui.NewMemo(func() bool {
		return !prop.ReadBool(d.readOnly)
	})

	// Header row.
	ui.Row().
		Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).
		Children(func() {
			ui.Icon(icons.MessageSquare()).Style(
				s.Width(16),
				s.Height(16),
				paintutil.MutedText(d.tokens),
			)
			ui.Text(titleText).Style(
				s.Grow(1),
				s.FontWeight(600),
				s.FontSize(func() float32 { return d.tokens.Get().Typography.Subheading - 1 }),
				paintutil.PrimaryText(d.tokens),
			)
			ui.Text(countText).Style(
				paintutil.Caption(d.tokens),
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
			paintutil.LabelSize(d.tokens),
			paintutil.MutedText(d.tokens),
		)
	})

	// Keyed note cards keeping native editors alive across reorder and read mode.
	ui.For(func() []string { return noteIDsMemo.Get().keys }, func(id string) string { return id }, func(key string) {
		noteID := noteIDsMemo.Peek().ids[key]
		mountReviewCard(d, noteID, versionSig, locSeqSig, commentVerSig, validMemo, notReadOnlyMemo)
	})

	// Overall feedback section.
	ui.Column().
		Key("overall-section").
		Style(s.Width(s.Fill), s.MinWidth(0), s.Margin(8, 0), s.Gap(8)).
		Children(func() {
			ui.Text(i18n.Live(c, "annotationOverall")).Style(
				s.FontWeight(600),
				paintutil.PrimaryLabel(d.tokens),
			)
			overallTA := textarea.TextArea(messageSig, textarea.Options{
				Label:       i18n.Live(c, "annotationOverall"),
				Placeholder: i18n.Live(c, "annotationOverallPlaceholder"),
				ReadOnly:    d.readOnly,
				MinLines:    2,
				MaxLines:    5,
			})
			overallTA.Element.Key("ann-overall")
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
	submitDisMemo := ui.NewMemo(func() bool {
		return d.onSubmit == nil || !validMemo.Get() || !eligibleMemo.Get()
	})
	ui.Show(notReadOnlyMemo, func() {
		submitBtn := button.Button(i18n.Live(c, "annotationSubmit"), button.Options{
			Style: button.Style{
				Variant: button.Primary,
				Size:    button.Small,
				Busy:    d.busy,
			},
			Icon: icons.Send,
		}).Disabled(submitDisMemo.Get).Key("submit").Style(s.AlignSelf(s.End))

		attachGuardedClick(submitBtn, func() bool {
			return alive && !d.winHidden.Peek() && !d.disabledNow() && !peekBool(d.readOnly) && !peekBool(d.busy)
		}, func() {
			if d.onSubmit == nil {
				return
			}
			if feedback, err := st.Feedback(d.docMemo.Peek()); err == nil {
				d.onSubmit(feedback)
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
	if live, _, ok := st.noteLookup(noteID); ok {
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
		if rec, _, ok := st.noteLookup(noteID); ok {
			return rec.Expanded
		}
		return false
	})
	editingMemo := ui.NewMemo(func() bool {
		_ = versionSig.Get()
		return st.core.EditingID() == noteID && !prop.ReadBool(d.readOnly)
	})
	notEditingMemo := ui.NewMemo(func() bool {
		return !editingMemo.Get()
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
				tok := d.tokens.Get()
				sel := selectedMemo.Get()
				rtl := d.dirReader.Get() == ui.RightToLeft
				bg := s.Transparent
				borderColor := tok.Border.Base
				bw := s.BorderWidth(1)
				pad := s.Padding(12)
				if sel {
					bg = tok.Selection.Surface
					borderColor = tok.Selection.Border
					if tok.Traits.StrokeElevation {
						borderColor = tok.Focus.Ring
						// Compensate the +2 DIP leading accent stroke so text stays aligned.
						if rtl {
							bw = s.BorderWidth(1, 3, 1, 1)
							pad = s.Padding(12, 10, 12, 12)
						} else {
							bw = s.BorderWidth(1, 1, 1, 3)
							pad = s.Padding(12, 12, 12, 10)
						}
					}
				}
				return s.Of(
					pad,
					s.Radius(tok.Radius.Card),
					bw,
					s.BorderColor(borderColor),
					s.Background(bg),
				)
			}),
		)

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
			tok := d.tokens.Get()
			fontAttr := s.Of(
				s.FontSize(tok.Typography.Label),
				s.FontWeight(400),
				s.LineHeight(1.5),
			)
			if tok.Typography.UIFont != "" {
				fontAttr = s.Of(s.Font(tok.Typography.UIFont), fontAttr)
			}
			avail := rowW
			if notReadOnlyMemo.Get() {
				avail -= theme.ControlHeightSmall + 8
			}
			if validMemo.Get() {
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
							paintutil.LabelSize(d.tokens),
							s.TextColor(func() s.Color { return d.tokens.Get().Action.InlineText }),
						)
						ui.Text(quoteDisplayText).Style(
							s.Grow(1),
							s.MinWidth(0),
							s.LineHeight(1.5),
							s.FontWeight(400),
							paintutil.LabelSize(d.tokens),
							paintutil.MutedText(d.tokens),
							s.Dynamic(func() s.Attr {
								if effectiveExpandedMemo.Get() {
									return s.MaxLines(0)
								}
								return s.MaxLines(2)
							}),
						)
					})
			}

			ui.Show(validMemo, func() {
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
				attachGuardedClick(quoteBtn, func() bool {
					return alive && !d.winHidden.Peek() && !d.disabledNow() && st.core.SameDocument(d.docMemo.Peek().coreDoc())
				}, func() {
					if _, exists := st.core.NoteByID(noteID); !exists {
						return
					}
					if st.LocateSource(noteID) {
						if d.onLocate != nil {
							if live, ok := st.core.NoteByID(noteID); ok {
								d.onLocate(fromCoreNote(live))
							}
						}
					}
				})
				attachLocationReveal(c, st, quoteBtn, noteID, false, locSeqSig, d.winHidden, d.effectiveDis, d.disabledNow, validMemo)
			})

			notValidMemo := ui.NewMemo(func() bool { return !validMemo.Get() })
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
						paintutil.ControlRadius(d.tokens),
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
				attachGuardedClick(expandBtn, func() bool {
					return alive && !d.winHidden.Peek() && !d.disabledNow()
				}, func() {
					st.toggleExpanded(noteID)
				})
			})

			ui.Show(notReadOnlyMemo, func() {
				removeBtn := button.IconButton(i18n.Live(c, "annotationRemove"), icons.X(), button.Style{
					Size:    button.Small,
					Variant: button.Quiet,
				}).Key("remove")
				attachGuardedClick(removeBtn, func() bool {
					return alive && !d.winHidden.Peek() && !d.disabledNow() && !peekBool(d.readOnly)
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
				ReadOnly: d.readOnly,
				MinLines: 2,
				MaxLines: 5,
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

		doneBtn := button.Button(i18n.Live(c, "annotationDone"), button.Options{
			Style: button.Style{
				Size:    button.Small,
				Variant: button.Quiet,
			},
			Icon: icons.Check,
		}).Key("done").Style(s.AlignSelf(s.End)).Hidden(notEditingMemo.Get)

		editAvailable := func() bool {
			return alive && !d.winHidden.Peek() && !d.disabledNow() && !peekBool(d.readOnly) && st.core.EditingID() == noteID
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
			return notEditingMemo.Get() && prop.ReadBool(d.readOnly)
		})
		showReadButton := ui.NewMemo(func() bool {
			return notEditingMemo.Get() && !prop.ReadBool(d.readOnly)
		})

		ui.Show(showReadOnlyText, func() {
			ui.Text(displayComment).
				Selectable().
				Style(
					s.LineHeight(1.5),
					paintutil.PrimaryBody(d.tokens),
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
						paintutil.PrimaryBody(d.tokens),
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
			u.reading.Bind(reading)
			attachGuardedClick(reading, func() bool {
				return alive && !d.winHidden.Peek() && !d.disabledNow() && !peekBool(d.readOnly)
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
