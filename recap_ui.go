package mila

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

// RecapRef fixes the original event at its original round/window and source revision.
type RecapRef struct{ Program, Session, Round, Event, Window, Source, Version string }

// RecapSnapshot facts are independent: interrupted output can still have resources
// to release. Missing stored body is not an empty completed recap.
type RecapSnapshot struct {
	Ref                               RecapRef
	Status, Body, Suggestion, Missing string
	Running, ResourcesUnsettled       bool
}

// RecapAdoption replaces only the original session body, preserving attachments,
// focusing input and never sending. The host implements that exact operation.
type RecapAdoption struct {
	Ref  RecapRef
	Body string
}

// RecapState retains local full-text disclosure and Markdown options per event.
type RecapState struct {
	Ref              RecapRef
	Open             bool
	Body, Suggestion markdown.Options
}

func NewRecapState(ref RecapRef) *RecapState {
	return &RecapState{Ref: ref, Open: true, Body: ReadingMarkdown(), Suggestion: ReadingMarkdown()}
}

// RecapGenerate is a separate explicit new-event control. Host supplies the
// original session/window and a new event ID; opening history never calls it.
func RecapGenerate(c *ui.Context, busy bool, generate func()) ui.Element {
	return StyleButton(c, ui.Button(c, "生成新回顾"), ButtonStyle{Size: Small, Disabled: busy || generate == nil}).OnClick(generate)
}

// RecapCard has no resend/reconcile action. Authoritative original-event updates
// and manual page refresh belong to the host. Main-input edits do not affect it.
func RecapCard(c *ui.Context, s *RecapState, o RecapSnapshot, adopt func(RecapAdoption)) ui.Element {
	if s == nil || s.Ref != o.Ref {
		return ui.Element{}
	}
	return InfoCard(c).FillWidth().MinWidth(0).Children(func() {
		c.Key("recap-disclosure")
		ui.Collapsible(c, "/recap · "+o.Status, &s.Open, func() {
			if o.Body != "" {
				c.Key("recap-body")
				markdown.View(c, o.Body, &s.Body)
			} else if o.Missing != "" {
				ui.Text(c, o.Missing).Selectable()
			}
			if o.Suggestion != "" {
				ui.Column(c).Gap(SpaceControl).Padding(SpaceControl, 0).Children(func() {
					ui.Text(c, "接下来").FontSize(FontCaption).TextColor(c.Theme().TextMuted)
					c.Key("recap-suggestion")
					markdown.View(c, o.Suggestion, &s.Suggestion)
					ui.Row(c).Justify(ui.End).Children(func() {
						c.Key("recap-adopt")
						StyleButton(c, ui.Button(c, "↓ 放入输入框"), ButtonStyle{Variant: Quiet, Size: Small, Disabled: adopt == nil}).OnClick(func() { adopt(RecapAdoption{o.Ref, o.Suggestion}) })
					})
				})
			}
		})
		if o.ResourcesUnsettled {
			ui.Text(c, "资源尚未收尾，暂不能再次生成").FontSize(FontCaption).Role(ui.RoleStatus)
		}
	})
}
