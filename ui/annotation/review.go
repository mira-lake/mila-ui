package annotation

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/textarea"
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

// Review builds paired quotes/comments, removal actions and overall feedback.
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
			ui.Text(c, i18n.Text(c, "annotationEmpty", nil)).FontSize(13).TextColor(c.Theme().TextMuted).LineHeight(1.6)
		}
		for i := range s.notes {
			note := &s.notes[i]
			card := ui.Column(c.Key(note.ID)).FillWidth().MinWidth(0).Padding(12).Gap(8).Radius(10).Border(1, c.Theme().Border)
			if s.selected == note.ID {
				card.Background(c.Theme().Accent.Alpha(.05))
			}
			card.Children(func() {
				ui.Row(c.Key("quote-row")).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(6).Children(func() {
					quote := ui.ButtonBase(c.Key("quote")).Grow(1).MinWidth(0).Padding(4).Radius(6).Label(note.sourceLabel).Description(note.Quote).Bind(&note.card).
						Disabled(!valid).Children(func() {
						ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Start).Children(func() {
							ui.Text(c, note.number).FontSize(12).TextColor(c.Theme().Accent).Shrink(0)
							ui.Text(c, note.Quote).Grow(1).MinWidth(0).FontSize(13).LineHeight(1.5).TextColor(c.Theme().TextMuted)
						})
					}).OnClick(func() {
						s.LocateSource(note.ID)
						if o.OnLocate != nil {
							o.OnLocate(note.Note)
						}
					})
					if s.toCard == note.ID {
						quote.ScrollIntoView()
						quote.Focus()
						s.toCard = 0
					}
					if !o.ReadOnly {
						button.Button(c.Key("remove"), i18n.Text(c, "annotationRemove", nil), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small, Variant: button.Quiet, IconOnly: true, ReduceMotion: o.ReduceMotion}, Icon: icons.X()}).OnClick(func() { s.Remove(note.ID) })
					}
				})
				textarea.TextArea(c.Key("comment"), &note.Comment, textarea.TextAreaOptions{Label: note.label, ReadOnly: o.ReadOnly, MinLines: 2, MaxLines: 5})
			})
		}
		ui.Text(c, i18n.Text(c, "annotationOverall", nil)).FontSize(13).FontWeight(500)
		textarea.TextArea(c.Key("overall"), &s.Message, textarea.TextAreaOptions{Label: i18n.Text(c, "annotationOverall", nil), Placeholder: i18n.Text(c, "annotationOverallPlaceholder", nil), ReadOnly: o.ReadOnly, MinLines: 2, MaxLines: 5})
		if !valid && s.document != nil {
			ui.Text(c, i18n.Text(c, "annotationChanged", nil)).FontSize(13).TextColor(c.Theme().TextMuted).Role(ui.RoleStatus)
		}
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
