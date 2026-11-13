package gallery

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/inlineedit"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/textdiff"
)

var inlineEditIDs = []string{"inline-edit-selection", "inline-edit-embedded", "inline-edit-stream", "inline-edit-review", "inline-edit-error", "inline-edit-deletion"}

func inlineEditIndex(id string) int { return slices.Index(inlineEditIDs, id) }

type inlineEditFamily struct{ Forms, Previews, Modules [6]*inlineEditDemo }

func (f *inlineEditFamily) owner(i int, preview, module bool, language string) *inlineEditDemo {
	owners := &f.Forms
	if preview {
		owners = &f.Previews
	}
	if module {
		owners = &f.Modules
	}
	if owners[i] == nil {
		d := &inlineEditDemo{Index: i, Language: language, Embedded: i == 1 || module}
		d.reset()
		owners[i] = d
	}
	return owners[i]
}

type inlineEditDemo struct {
	Edit     inlineedit.State
	Text     string
	Index    int
	Language string
	Embedded bool
	Pending  *inlineEditReply
	Feedback string
	code     exampleCodeCache[inlineEditCodeKey]
}

type inlineEditReply struct {
	Request inlineedit.Request
	Text    string
	Step    int
	Due     time.Time
}

func (d *inlineEditDemo) reset() {
	d.Edit.Discard()
	d.Pending, d.Feedback = nil, ""
	d.Text = galleryText(d.Language, "inlineEditDocument")
	if d.Index == 0 {
		return
	}
	first := strings.SplitN(d.Text, "\n", 2)[0]
	if err := d.Edit.Select(d.Text, inlineedit.Selection{End: utf8.RuneCountInString(first)}); err != nil {
		d.Feedback = err.Error()
		return
	}
	d.Edit.Instruction = galleryText(d.Language, "inlineEditInstruction")
	if d.Index == 1 {
		return
	}
	r, _ := d.Edit.Begin()
	if d.Index == 2 {
		d.request(r)
		return
	}
	if d.Index == 4 {
		d.Edit.Fail(r, galleryText(d.Language, "inlineEditDemoError"))
		return
	}
	next := galleryText(d.Language, "inlineEditResult")
	if d.Index == 5 {
		next = ""
	}
	comparison, err := textdiff.Compare(r.Text, next, textdiff.Words)
	if err == nil {
		err = d.Edit.Resolve(r, comparison)
	}
	if err != nil {
		d.Feedback = err.Error()
	}
}

func (d *inlineEditDemo) request(r inlineedit.Request) {
	first := strings.SplitN(galleryText(d.Language, "inlineEditDocument"), "\n", 2)[0]
	next := r.Text
	if r.Text == first {
		next = galleryText(d.Language, "inlineEditResult")
		if r.Attempt%2 == 1 {
			next = galleryText(d.Language, "inlineEditAlternative")
		}
	} else {
		next = strings.NewReplacer("非常高兴地宣布", "宣布", "为了能够", "为", "really excited to announce", "announcing", "in order to", "to").Replace(next)
	}
	d.Pending = &inlineEditReply{Request: r, Text: next}
}

func (d *inlineEditDemo) advance(c *ui.Context) {
	p := d.Pending
	if p == nil {
		return
	}
	if p.Due.IsZero() {
		p.Due = c.Now().Add(350 * time.Millisecond)
	}
	if !c.Now().Before(p.Due) {
		p.Step++
		runes := []rune(p.Text)
		partial := string(runes[:len(runes)*min(p.Step, 4)/4])
		comparison, err := textdiff.Compare(p.Request.Text, partial, textdiff.Words)
		if err == nil {
			if p.Step >= 4 {
				err = d.Edit.Resolve(p.Request, comparison)
			} else {
				err = d.Edit.Preview(p.Request, comparison)
			}
		}
		if err != nil || p.Step >= 4 {
			d.Pending = nil
			return
		}
		p.Due = c.Now().Add(350 * time.Millisecond)
	}
	c.After(p.Due.Sub(c.Now()))
}

func renderInlineEdit(c *ui.Context, d *inlineEditDemo, preview bool) {
	if !preview {
		d.advance(c)
	}
	options := inlineedit.Options{Text: d.Text, Description: galleryText(c.Locale(), "inlineEditBody"), Embedded: d.Embedded, ReadOnly: preview,
		OnRequest: d.request,
		OnCancel: func(r inlineedit.Request) {
			if d.Pending != nil && d.Pending.Request.ID == r.ID {
				d.Pending = nil
			}
		},
		OnAccept: func(change inlineedit.Change) {
			if d.Text == change.Before {
				d.Text = change.After
				d.Feedback = galleryText(c.Locale(), "inlineEditAccepted")
			}
		},
	}
	if preview {
		ui.Scroll(c.Key("excerpt")).FillWidth().MaxHeight(145).Children(func() { inlineedit.View(c.Key("edit"), &d.Edit, options) })
		ui.Text(c, galleryText(c.Locale(), "inlineEditExcerpt")).FontSize(11).TextColor(c.Theme().TextMuted)
		return
	}
	ui.Column(c).FillWidth().MaxWidth(760).MinHeight(340).Padding(20).Gap(16).Background(c.Theme().Surface).Border(1, c.Theme().Border).Radius(16).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Text(c, galleryText(c.Locale(), "inlineEditTitle")).FontSize(18).FontWeight(600).Grow(1)
			ui.Text(c, galleryText(c.Locale(), "inlineEditDraft")).FontSize(12).TextColor(c.Theme().TextMuted)
		})
		inlineedit.View(c.Key("edit"), &d.Edit, options)
	})
}

type inlineEditCodeKey struct {
	Text               string
	Embedded           bool
	Phase              inlineedit.Phase
	Instruction, Error string
	Selection          inlineedit.Selection
	Proposal           *textdiff.Comparison
}

func inlineEditUsage(d *inlineEditDemo) string {
	selection, active := d.Edit.Selection()
	key := inlineEditCodeKey{Text: d.Text, Embedded: d.Embedded, Phase: d.Edit.Phase(), Instruction: d.Edit.Instruction, Error: d.Edit.Error(), Selection: selection, Proposal: d.Edit.Proposal()}
	return d.code.get(key, func() string {
		document := "originalDocument"
		if len(d.Text) <= 4000 {
			document = fmt.Sprintf("%q", d.Text)
		}
		setup := "// Retain with the original document/window, outside View.\nvar edit inlineedit.State\ndocument := " + document + "\n"
		if active && selection.End <= utf8.RuneCountInString(d.Text) {
			setup += fmt.Sprintf("edit.Select(document, inlineedit.Selection{Start: %d, End: %d})\nedit.Instruction = %q\n", selection.Start, selection.End, d.Edit.Instruction)
			if d.Edit.Phase() != inlineedit.Prompt || d.Edit.Proposal() != nil {
				setup += "request, err := edit.Begin()\nif err != nil { return err }\n"
				if proposal := d.Edit.Proposal(); proposal != nil {
					before, after := "selectedText", "completedText"
					if len(proposal.Original())+len(proposal.Replacement()) <= 4000 {
						before, after = fmt.Sprintf("%q", proposal.Original()), fmt.Sprintf("%q", proposal.Replacement())
					}
					setup += fmt.Sprintf("comparison, err := textdiff.Compare(%s, %s, textdiff.Words)\nif err != nil { return err }\nedit.Resolve(request, comparison)\n", before, after)
					if d.Edit.Phase() == inlineedit.Generating || d.Edit.Phase() == inlineedit.Failed {
						setup += "request, err = edit.Begin()\nif err != nil { return err }\n"
					} else if d.Edit.Phase() == inlineedit.Prompt {
						setup += "edit.EditInstruction()\n"
					}
				}
				if d.Edit.Phase() == inlineedit.Failed {
					setup += fmt.Sprintf("edit.Fail(request, %q)\n", d.Edit.Error())
				}
			}
		}
		return setup + fmt.Sprintf(`// In View:
inlineedit.View(c.Key("edit"), &edit, inlineedit.Options{
    Text: document, Embedded: %t,
    OnRequest: requestRewrite, // Host schedules the model or stream.
    OnCancel: cancelRewrite,   // Host cancels this exact Request.
    OnAccept: func(change inlineedit.Change) {
        if document == change.Before { document = change.After }
    },
})
// Prepare textdiff.Compare(request.Text, result, textdiff.Words) outside View.
// Publish edit.Preview / Resolve / Fail on the original window via Window.Update.`, d.Embedded)
	})
}

func (s *State) inlineEditSections(i int) []documentSection {
	d := s.InlineEdits.owner(i, false, s.Browser.ModuleStageOnly, s.locale)
	return []documentSection{{ID: "usage", Title: galleryText(s.locale, "inlineEditUsage"), Body: func(c *ui.Context, width float32) {
		s.documentExample(c, documentExampleOptions{ID: "usage", Label: galleryText(c.Locale(), "inlineEditUsage"), Code: inlineEditUsage(d), Preview: func() { renderInlineEdit(c, d, false) }, Settings: func() {
			textarea.TextArea(c.Key("document"), &d.Text, textarea.TextAreaOptions{Label: galleryText(c.Locale(), "inlineEditSource"), MinLines: 3, MaxLines: 5})
			button.Button(c.Key("reset"), galleryText(c.Locale(), "inlineEditReset"), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small, Variant: button.Quiet}}).OnClick(d.reset)
		}, Feedback: func() {
			ui.Text(c, galleryText(c.Locale(), "inlineEditContract")).FontSize(12).TextColor(c.Theme().TextMuted).LineHeight(1.6)
			if d.Feedback != "" {
				ui.Text(c, d.Feedback).Role(ui.RoleStatus)
			}
		}})
	}}}
}

func inlineEditCatalogEntry(i int) CatalogEntry {
	id := inlineEditIDs[i]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 398 + i, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "专业组件", NavigationModule: "AI 行内编辑", Category: "阅读与媒体", Doc: "docs/components/inline-edit.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, size demoSize) {
		for _, section := range s.inlineEditSections(i) {
			section.Body(c, size.ContentWidth)
		}
	}, sections: func(s *State) []documentSection { return s.inlineEditSections(i) }}
}
