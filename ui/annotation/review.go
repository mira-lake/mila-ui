package annotation

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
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

// Review builds compact quotes/comments, single-note inline editing, removal
// actions and overall feedback. Editing changes the current comment immediately;
// Done or Escape returns to reading without rolling it back. Native editors
// retain their identity and undo while hidden in reading mode.
// Share the same retained State with Reader in this window, including when one
// surface is hidden. A different document keeps notes readable but disables
// source location and submission. Source text and host chat drafts never change.
func Review(c *ui.Context, s *State, current *Document, o ReviewOptions) ui.Element {
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(12)
	if s == nil {
		return root
	}
	valid := s.document.same(current)
	s.labels(c)
	title := o.Title
	if title == "" {
		title = i18n.Text(c, "annotationReview", nil)
	}
	root.Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Icon(c, icons.MessageSquare()).Size(16, 16).TextColor(c.Theme().TextMuted)
			ui.Text(c, title).FontSize(15).FontWeight(600).Grow(1)
			ui.Text(c, s.countLabel).FontSize(12).TextColor(c.Theme().TextMuted)
		})
		if len(s.notes) == 0 {
			ui.Text(c, i18n.Text(c, "annotationEmpty", nil)).Padding(8, 0).FontSize(13).TextColor(c.Theme().TextMuted).LineHeight(1.6)
		}
		for i := range s.notes {
			note := &s.notes[i]
			card := ui.Column(c.Key(note.ID)).Role(ui.RoleGroup).Label(note.cardLabel).FillWidth().MinWidth(0).Padding(12).Gap(8).Radius(8).Border(1, c.Theme().Border)
			if !o.ReduceMotion && !c.Preferences().ReduceMotion {
				// Editing and removal change flow geometry immediately. Animating a
				// card's height independently of its siblings overlaps their bounds.
				card.Transition(ui.ElementTransition{Duration: 120 * time.Millisecond, Colors: true, Enter: &ui.Motion{Opacity: .9}})
			}
			if s.selected == note.ID {
				card.Background(c.Theme().Accent.Alpha(.04)).BorderColor(theme.EmphasisColor(c, ui.Color{}).Alpha(.45))
			}
			card.Children(func() {
				ui.Row(c.Key("quote-row")).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(8).Children(func() {
					var quote ui.Element
					if valid {
						quote = ui.ButtonBase(c.Key("quote")).Label(note.sourceLabel)
					} else {
						// The historical quote is information, not a disabled action.
						quote = ui.Column(c.Key("quote")).Role(ui.RoleGroup).Label(i18n.Text(c, "annotationQuote", nil))
					}
					quote.Grow(1).MinWidth(0).Padding(2, 0).Radius(4).Description(note.Quote).Bind(&note.card).Children(func() {
						ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Start).Children(func() {
							ui.Text(c, note.number).FontSize(13).LineHeight(1.5).TextColor(theme.EmphasisColor(c, ui.Color{})).Shrink(0)
							preview := note.Quote
							if !note.expanded {
								preview = note.preview
							}
							text := ui.Text(c, preview).Grow(1).MinWidth(0).FontSize(13).LineHeight(1.5).TextColor(c.Theme().TextMuted)
							if !note.expanded {
								text.MaxLines(2)
							}
						})
					})
					if valid {
						quote.OnClick(func() {
							s.LocateSource(note.ID)
							if o.OnLocate != nil {
								o.OnLocate(note.Note)
							}
						})
					}
					if s.toCard == note.ID {
						quote.ScrollIntoView()
						if valid {
							quote.Focus()
						}
						s.toCard = 0
					}
					label, icon := "annotationExpandQuote", icons.ChevronDown()
					if note.expanded {
						label, icon = "annotationCollapseQuote", icons.ChevronUp()
					}
					button.Button(c.Key("expand"), i18n.Text(c, label, nil), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small, Variant: button.Quiet, IconOnly: true, ReduceMotion: o.ReduceMotion}, Icon: icon}).OnClick(func() { note.expanded = !note.expanded })
					if !o.ReadOnly {
						button.Button(c.Key("remove"), i18n.Text(c, "annotationRemove", nil), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small, Variant: button.Quiet, IconOnly: true, ReduceMotion: o.ReduceMotion}, Icon: icons.X()}).OnClick(func() { s.Remove(note.ID) })
					}
				})
				editing := s.editing == note.ID && !o.ReadOnly
				// Keep the native editor mounted while reading so focus, selection
				// and undo belong to this stable note rather than its list index.
				input := textarea.TextArea(c.Key("comment"), &note.Comment, textarea.TextAreaOptions{Label: note.label, ReadOnly: o.ReadOnly, MinLines: 2, MaxLines: 5}).Bind(&note.editor).Hidden(!editing)
				wasComposing := ui.Local(input, "composing", func() bool { return false })
				composing := *wasComposing || input.Composing()
				*wasComposing = input.Composing()
				done := func() {
					if !composing {
						s.editing = 0
						note.reading.Focus(c)
					}
				}
				input.OnShortcut(ui.Ctrl, ui.KeyEnter, done).OnShortcut(ui.Super, ui.KeyEnter, done).OnShortcut(0, ui.KeyEscape, done)
				if editing {
					button.Button(c.Key("done"), i18n.Text(c, "annotationDone", nil), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small, Variant: button.Quiet, ReduceMotion: o.ReduceMotion}, Icon: icons.Check()}).AlignSelf(ui.End).OnClick(done)
				} else {
					comment := note.Comment
					if comment == "" {
						comment = i18n.Text(c, "annotationPlaceholder", nil)
					}
					if o.ReadOnly {
						ui.Text(c, comment).FontSize(14).LineHeight(1.5).Selectable()
					} else {
						ui.ButtonBase(c.Key("read-comment")).FillWidth().MinWidth(0).Padding(4, 0).Radius(4).Label(note.label).Description(comment).Tooltip(i18n.Text(c, "annotationEdit", nil)).Bind(&note.reading).Children(func() {
							ui.Text(c, comment).FillWidth().FontSize(14).LineHeight(1.5)
						}).OnClick(func() { s.editing = note.ID; note.editor.Focus(c) })
					}
				}
			})
		}
		ui.Column(c.Key("overall-section")).FillWidth().MinWidth(0).MarginY(8).Gap(8).Children(func() {
			ui.Text(c, i18n.Text(c, "annotationOverall", nil)).FontSize(13).FontWeight(600)
			textarea.TextArea(c.Key("overall"), &s.Message, textarea.TextAreaOptions{Label: i18n.Text(c, "annotationOverall", nil), Placeholder: i18n.Text(c, "annotationOverallPlaceholder", nil), ReadOnly: o.ReadOnly, MinLines: 2, MaxLines: 5})
			if !valid && s.document != nil {
				ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Start).Children(func() {
					ui.Icon(c, icons.Info()).Size(14, 14).TextColor(c.Theme().TextMuted)
					ui.Text(c, i18n.Text(c, "annotationChanged", nil)).Grow(1).MinWidth(0).FontSize(13).LineHeight(1.5).TextColor(c.Theme().TextMuted).Role(ui.RoleStatus)
				})
			}
		})
		eligible := strings.TrimSpace(s.Message) != ""
		for _, note := range s.notes {
			eligible = eligible || strings.TrimSpace(note.Comment) != ""
		}
		if !o.ReadOnly {
			button.Button(c.Key("submit"), i18n.Text(c, "annotationSubmit", nil), button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Primary, Size: button.Small, Disabled: !valid || !eligible || o.OnSubmit == nil, Busy: o.Busy, ReduceMotion: o.ReduceMotion}, Icon: icons.Send()}).AlignSelf(ui.End).OnClick(func() {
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
