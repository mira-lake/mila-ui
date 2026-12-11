package annotation

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ReviewOptions configures the collected-note list and one explicit submission.
// Busy prevents another submission while leaving current comments editable.
// OnSubmit receives a detached snapshot and must schedule host work promptly;
// this component never clears feedback on its own or interprets a save receipt.
// OnLocate lets a host reveal its reader before the requested marker is built.
type ReviewOptions struct {
	Title                        string
	Busy, ReadOnly, ReduceMotion bool
	OnSubmit                     func(Feedback)
	OnLocate                     func(Note)
}

type reviewMountOwner struct{ state *State }

func retireReviewOwner(o reviewMountOwner) {
	if o.state != nil {
		o.state.finishEditing()
	}
}

// reviewActionEnv is shared across note card callbacks within one build pass.
type reviewActionEnv struct {
	state    *State
	current  *Document
	busy     bool
	onSubmit func(Feedback)
	onLocate func(Note)
}

// Review builds compact quotes/comments, single-note inline editing, removal
// actions and overall feedback. Editing changes the current comment immediately;
// Done or Escape returns to reading without rolling it back. Native editors
// retain their identity and undo while hidden in reading mode.
// Share the same retained State with Reader in this window, including when one
// surface is hidden. A different document keeps notes readable but disables
// source location and submission. Source text and host chat drafts never change.
// Passing a nil state retires any prior mounted state and returns an empty element.
func Review(c *ui.Context, s *State, current *Document, o ReviewOptions) ui.Element {
	if s == nil {
		sentinel := ui.Box(c).Absolute().Size(0, 0).Hidden(true).IgnoreInput(true).AccessHidden(true)
		mount.Bind(c, sentinel, "review", reviewMountOwner{}, retireReviewOwner)
		return ui.Element{}
	}
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(12)
	mount.Bind(c, root, "review", reviewMountOwner{state: s}, retireReviewOwner)
	previous := ui.Local(root, "source", func() *Document { return current })
	changed := *previous != current && !(*previous).same(current)
	*previous = current
	if c.WindowHidden() || root.IsDisabled() || o.ReadOnly || changed || (s.core.EditingID() != 0 && root.Bounds().H == 0) {
		s.finishEditing()
	}
	tok := theme.TokensOf(c)
	valid := s.core.SameDocument(current.coreDoc())
	s.labels(c)
	title := o.Title
	if title == "" {
		title = i18n.Text(c, "annotationReview", nil)
	}
	env := &reviewActionEnv{
		state:    s,
		current:  current,
		busy:     o.Busy,
		onSubmit: o.OnSubmit,
		onLocate: o.OnLocate,
	}
	root.Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Icon(c, icons.MessageSquare()).Size(16, 16).TextColor(tok.Text.Muted)
			ui.Text(c, title).FontSize(tok.Typography.Subheading - 1).FontWeight(600).Grow(1)
			ui.Text(c, s.countLabel).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
		})
		if s.core.ShouldShowReviewNotice(current.coreDoc()) {
			sourceChangedNotice(c)
		}
		records := s.core.NoteRecords()
		if len(records) == 0 {
			ui.Text(c, i18n.Text(c, "annotationEmpty", nil)).Padding(8, 0).FontSize(tok.Typography.Label).TextColor(tok.Text.Muted).LineHeight(1.6)
		}
		selectedID := s.core.SelectedID()
		editingID := s.core.EditingID()
		for _, note := range records {
			noteID := note.ID
			u := s.noteUIFor(noteID)
			card := ui.Column(c.Key("ann-note-"+strconv.FormatUint(noteID, 16))).Role(ui.RoleGroup).Label(u.cardLabel).FillWidth().MinWidth(0).Padding(12).Gap(8).Radius(tok.Radius.Card).Border(1, tok.Border.Base)
			if !motion.Reduced(c, o.ReduceMotion) {
				// Editing and removal change flow geometry immediately. Animating a
				// card's height independently of its siblings overlaps their bounds.
				card.Transition(ui.ElementTransition{Duration: theme.DurationFast, Colors: true, Enter: &ui.Motion{Opacity: .9}})
			}
			if selectedID == noteID {
				card.Background(tok.Selection.Surface).BorderColor(tok.Selection.Border)
				if tok.Traits.StrokeElevation {
					card.BorderColor(tok.Focus.Ring).BorderStartWidth(3)
				}
			}
			card.Children(func() {
				ui.Row(c.Key("quote-row")).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(8).Children(func() {
					var quote ui.Element
					if valid {
						quote = ui.ButtonBase(c.Key("quote")).Label(u.sourceLabel).Tooltip(u.sourceLabel)
						styleReviewAction(c, quote)
					} else {
						// The historical quote is information, not a disabled action.
						quote = ui.Column(c.Key("quote")).Role(ui.RoleGroup).Label(i18n.Text(c, "annotationQuote", nil))
					}
					quote.Grow(1).MinWidth(0).Padding(2, 0).Radius(tok.Radius.Control).Description(note.Quote).Children(func() {
						ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Start).Children(func() {
							ui.Text(c, u.number).FontSize(tok.Typography.Label).LineHeight(1.5).TextColor(tok.Action.InlineText).Shrink(0)
							preview := note.Quote
							if !note.Expanded {
								preview = note.Preview
							}
							text := ui.Text(c, preview).Grow(1).MinWidth(0).FontSize(tok.Typography.Label).LineHeight(1.5).TextColor(tok.Text.Muted)
							if !note.Expanded {
								text.MaxLines(2)
							}
						})
					})
					if valid {
						quote.OnClick(func() {
							if env.state.core.SameDocument(env.current.coreDoc()) && env.state.LocateSource(noteID) && env.onLocate != nil {
								if live, ok := env.state.core.NoteByID(noteID); ok {
									env.onLocate(fromCoreNote(live))
								}
							}
						})
						s.revealNote(c, quote, noteID, false)
					}
					label, icon := "annotationExpandQuote", icons.ChevronDown()
					if note.Expanded {
						label, icon = "annotationCollapseQuote", icons.ChevronUp()
					}
					button.IconButton(c.Key("expand"), i18n.Text(c, label, nil), icon, button.Style{Size: button.Small, Variant: button.Quiet, ReduceMotion: o.ReduceMotion}).OnClick(func() {
						env.state.core.ToggleExpanded(noteID)
					})
					if !o.ReadOnly {
						button.IconButton(c.Key("remove"), i18n.Text(c, "annotationRemove", nil), icons.X(), button.Style{Size: button.Small, Variant: button.Quiet, ReduceMotion: o.ReduceMotion}).OnClick(func() {
							env.state.Remove(noteID)
						})
					}
				})
				editing := editingID == noteID && !o.ReadOnly
				// Keep the native editor mounted while reading so focus, selection
				// and undo belong to this stable note rather than its list index.
				input := textarea.TextArea(c.Key("comment"), &note.Comment, textarea.Options{Label: u.label, ReadOnly: o.ReadOnly, MinLines: 2, MaxLines: 5}).Hidden(!editing)
				s.bindNote(c, input, &u.editor)
				if editing {
					done := func() {
						if env.state.core.EditingID() == noteID {
							env.state.finishEditing()
							if uiState := env.state.noteUI[noteID]; uiState != nil {
								uiState.reading.Focus(c)
							}
						}
					}
					doneButton := button.Button(c.Key("done"), i18n.Text(c, "annotationDone", nil), button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet, ReduceMotion: o.ReduceMotion}, Icon: icons.Check()}).AlignSelf(ui.End)
					commentActions(input, doneButton, done, done)
				} else {
					comment := note.Comment
					if comment == "" {
						comment = i18n.Text(c, "annotationPlaceholder", nil)
					}
					if o.ReadOnly {
						ui.Text(c, comment).FontSize(tok.Typography.Body).LineHeight(1.5).Selectable()
					} else {
						reading := ui.ButtonBase(c.Key("read-comment")).FillWidth().MinWidth(0).Padding(4, 0).Radius(tok.Radius.Control).Label(u.label).Description(comment).Tooltip(i18n.Text(c, "annotationEdit", nil))
						s.bindNote(c, reading, &u.reading).Children(func() {
							ui.Text(c, comment).FillWidth().FontSize(tok.Typography.Body).LineHeight(1.5)
						}).OnClick(func() {
							if env.state.core.BeginEditing(noteID) {
								if uiState := env.state.noteUI[noteID]; uiState != nil {
									uiState.editor.Focus(c)
								}
							}
						})
						styleReviewAction(c, reading)
					}
				}
			})
		}
		ui.Column(c.Key("overall-section")).FillWidth().MinWidth(0).MarginY(8).Gap(8).Children(func() {
			ui.Text(c, i18n.Text(c, "annotationOverall", nil)).FontSize(tok.Typography.Label).FontWeight(600)
			textarea.TextArea(c.Key("ann-overall-"+s.stateID()), &s.Message, textarea.Options{Label: i18n.Text(c, "annotationOverall", nil), Placeholder: i18n.Text(c, "annotationOverallPlaceholder", nil), ReadOnly: o.ReadOnly, MinLines: 2, MaxLines: 5})
		})
		eligible := s.core.HasSubmittableFeedback(s.Message)
		if !o.ReadOnly {
			button.Button(c.Key("submit"), i18n.Text(c, "annotationSubmit", nil), button.Options{Style: button.Style{Variant: button.Primary, Size: button.Small, Disabled: !valid || !eligible || o.OnSubmit == nil, Busy: o.Busy, ReduceMotion: o.ReduceMotion}, Icon: icons.Send()}).AlignSelf(ui.End).OnClick(func() {
				if env.busy || env.onSubmit == nil {
					return
				}
				if feedback, err := env.state.Feedback(env.current); err == nil {
					env.onSubmit(feedback)
				}
			})
		}
	})
	return root
}

func (s *State) finishEditing() {
	if prev := s.core.FinishEditing(); prev != 0 {
		if u := s.noteUI[prev]; u != nil {
			u.editor.CancelFocus()
		}
	}
}

func styleReviewAction(c *ui.Context, action ui.Element) {
	if action.Hovered() || action.FocusVisible() {
		action.Background(theme.TokensOf(c).Action.GhostHover)
	}
}
