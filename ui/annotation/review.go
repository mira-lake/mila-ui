package annotation

import (
	"strconv"
	"strings"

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
	if c.WindowHidden() || root.IsDisabled() || o.ReadOnly || changed || (s.editing != 0 && root.Bounds().H == 0) {
		s.finishEditing()
	}
	tok := theme.TokensOf(c)
	valid := s.document.same(current)
	s.labels(c)
	title := o.Title
	if title == "" {
		title = i18n.Text(c, "annotationReview", nil)
	}
	root.Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Icon(c, icons.MessageSquare()).Size(16, 16).TextColor(tok.Text.Muted)
			ui.Text(c, title).FontSize(tok.Typography.Subheading - 1).FontWeight(600).Grow(1)
			ui.Text(c, s.countLabel).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
		})
		if !valid && s.document != nil && !s.readerNoticeVisible {
			sourceChangedNotice(c)
		}
		if len(s.notes) == 0 {
			ui.Text(c, i18n.Text(c, "annotationEmpty", nil)).Padding(8, 0).FontSize(tok.Typography.Label).TextColor(tok.Text.Muted).LineHeight(1.6)
		}
		for _, note := range s.notes {
			card := ui.Column(c.Key("ann-note-"+strconv.FormatUint(note.ID, 16))).Role(ui.RoleGroup).Label(note.cardLabel).FillWidth().MinWidth(0).Padding(12).Gap(8).Radius(tok.Radius.Card).Border(1, tok.Border.Base)
			if !motion.Reduced(c, o.ReduceMotion) {
				// Editing and removal change flow geometry immediately. Animating a
				// card's height independently of its siblings overlaps their bounds.
				card.Transition(ui.ElementTransition{Duration: theme.DurationFast, Colors: true, Enter: &ui.Motion{Opacity: .9}})
			}
			if s.selected == note.ID {
				card.Background(tok.Selection.Surface).BorderColor(tok.Selection.Border)
				if tok.Mode == theme.AppearanceBlack {
					card.BorderColor(tok.Focus.Ring).BorderStartWidth(3)
				}
			}
			card.Children(func() {
				ui.Row(c.Key("quote-row")).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(8).Children(func() {
					var quote ui.Element
					if valid {
						quote = ui.ButtonBase(c.Key("quote")).Label(note.sourceLabel).Tooltip(note.sourceLabel)
						styleReviewAction(c, quote)
					} else {
						// The historical quote is information, not a disabled action.
						quote = ui.Column(c.Key("quote")).Role(ui.RoleGroup).Label(i18n.Text(c, "annotationQuote", nil))
					}
					quote.Grow(1).MinWidth(0).Padding(2, 0).Radius(tok.Radius.Control).Description(note.Quote).Children(func() {
						ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Start).Children(func() {
							ui.Text(c, note.number).FontSize(tok.Typography.Label).LineHeight(1.5).TextColor(tok.Action.InlineText).Shrink(0)
							preview := note.Quote
							if !note.expanded {
								preview = note.preview
							}
							text := ui.Text(c, preview).Grow(1).MinWidth(0).FontSize(tok.Typography.Label).LineHeight(1.5).TextColor(tok.Text.Muted)
							if !note.expanded {
								text.MaxLines(2)
							}
						})
					})
					if valid {
						quote.OnClick(func() {
							if s.document.same(current) && s.LocateSource(note.ID) && o.OnLocate != nil {
								o.OnLocate(note.Note)
							}
						})
					}
					if valid {
						s.revealNote(c, quote, note.ID, false)
					}
					label, icon := "annotationExpandQuote", icons.ChevronDown()
					if note.expanded {
						label, icon = "annotationCollapseQuote", icons.ChevronUp()
					}
					button.IconButton(c.Key("expand"), i18n.Text(c, label, nil), icon, button.Style{Size: button.Small, Variant: button.Quiet, ReduceMotion: o.ReduceMotion}).OnClick(func() { note.expanded = !note.expanded })
					if !o.ReadOnly {
						button.IconButton(c.Key("remove"), i18n.Text(c, "annotationRemove", nil), icons.X(), button.Style{Size: button.Small, Variant: button.Quiet, ReduceMotion: o.ReduceMotion}).OnClick(func() { s.Remove(note.ID) })
					}
				})
				editing := s.editing == note.ID && !o.ReadOnly
				// Keep the native editor mounted while reading so focus, selection
				// and undo belong to this stable note rather than its list index.
				input := textarea.TextArea(c.Key("comment"), &note.Comment, textarea.Options{Label: note.label, ReadOnly: o.ReadOnly, MinLines: 2, MaxLines: 5}).Hidden(!editing)
				s.bindNote(c, input, &note.editor)
				if editing {
					done := func() {
						if s.editing == note.ID {
							s.finishEditing()
							note.reading.Focus(c)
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
						reading := ui.ButtonBase(c.Key("read-comment")).FillWidth().MinWidth(0).Padding(4, 0).Radius(tok.Radius.Control).Label(note.label).Description(comment).Tooltip(i18n.Text(c, "annotationEdit", nil))
						s.bindNote(c, reading, &note.reading).Children(func() {
							ui.Text(c, comment).FillWidth().FontSize(tok.Typography.Body).LineHeight(1.5)
						}).OnClick(func() {
							if s.note(note.ID) != nil {
								s.editing, s.selected = note.ID, note.ID
								note.editor.Focus(c)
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
		eligible := strings.TrimSpace(s.Message) != ""
		for _, note := range s.notes {
			eligible = eligible || strings.TrimSpace(note.Comment) != ""
		}
		if !o.ReadOnly {
			button.Button(c.Key("submit"), i18n.Text(c, "annotationSubmit", nil), button.Options{Style: button.Style{Variant: button.Primary, Size: button.Small, Disabled: !valid || !eligible || o.OnSubmit == nil, Busy: o.Busy, ReduceMotion: o.ReduceMotion}, Icon: icons.Send()}).AlignSelf(ui.End).OnClick(func() {
				if o.Busy || o.OnSubmit == nil {
					return
				}
				if feedback, err := s.Feedback(current); err == nil {
					o.OnSubmit(feedback)
				}
			})
		}
	})
	return root
}

func (s *State) finishEditing() {
	if s.editing != 0 {
		if note := s.note(s.editing); note != nil {
			note.editor.CancelFocus()
		}
		s.editing = 0
	}
}

func styleReviewAction(c *ui.Context, action ui.Element) {
	if action.Hovered() || action.FocusVisible() {
		action.Background(theme.TokensOf(c).Action.GhostHover)
	}
}
