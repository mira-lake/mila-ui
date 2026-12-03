package gallery

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/go-text/typesetting/segmenter"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/inlineedit"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/textdiff"
	"github.com/mira-lake/mila-ui/ui/theme"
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
		d := &inlineEditDemo{Index: i, Language: language, Embedded: i == 1 || module, PlacementChoice: "below"}
		d.reset()
		owners[i] = d
	} else if owners[i].Language != language {
		owners[i].Language = language
		if owners[i].Text == owners[i].Original && len(owners[i].History) == 0 && owners[i].Feedback == "" {
			owners[i].reset()
		}
	}
	return owners[i]
}

type inlineEditStep struct {
	before, after string
}

type inlineEditDemo struct {
	Edit            inlineedit.State
	Text            string
	Original        string
	History         []inlineEditStep
	ShowDiff        bool
	diffFrom        string
	diffTo          string
	diffCached      *textdiff.Comparison
	diffErr         error
	Index           int
	Language        string
	Embedded        bool
	PlacementChoice string
	Pending         *inlineEditReply
	Feedback        string
	code            exampleCodeCache[inlineEditCodeKey]
}

func (d *inlineEditDemo) syncHistory() {
	if len(d.History) > 0 && d.History[len(d.History)-1].after != d.Text {
		d.History = nil
	}
}

func (d *inlineEditDemo) originalDiff() (*textdiff.Comparison, error) {
	if (d.diffCached != nil || d.diffErr != nil) && d.diffFrom == d.Original && d.diffTo == d.Text {
		return d.diffCached, d.diffErr
	}
	cmp, err := textdiff.Compare(d.Original, d.Text, textdiff.Words)
	d.diffFrom, d.diffTo, d.diffCached, d.diffErr = d.Original, d.Text, cmp, err
	return cmp, err
}

func (d *inlineEditDemo) undo(locale string) {
	d.syncHistory()
	if len(d.History) == 0 {
		return
	}
	step := d.History[len(d.History)-1]
	d.History = d.History[:len(d.History)-1]
	d.Edit.Discard()
	d.Pending = nil
	d.Text = step.before
	if d.Text == d.Original {
		d.ShowDiff = false
	}
	d.Feedback = galleryText(locale, "inlineEditUndone")
}

func (d *inlineEditDemo) placement() inlineedit.BarPlacement {
	switch d.PlacementChoice {
	case "above":
		return inlineedit.PlacementAbove
	case "auto":
		return inlineedit.PlacementAuto
	default:
		return inlineedit.PlacementBelow
	}
}

type inlineEditReply struct {
	Request inlineedit.Request
	Frames  []*textdiff.Comparison
	Step    int
	Due     time.Time
	Clock   stageClock
}

func (d *inlineEditDemo) reset() {
	d.Edit.Discard()
	d.Pending, d.Feedback = nil, ""
	d.Text = galleryText(d.Language, "inlineEditDocument")
	d.Original = d.Text
	d.History = nil
	d.ShowDiff = false
	d.diffFrom, d.diffTo, d.diffCached, d.diffErr = "", "", nil, nil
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
		next = strings.NewReplacer(
			galleryText(d.Language, "inlineEditShorten1From"), galleryText(d.Language, "inlineEditShorten1To"),
			galleryText(d.Language, "inlineEditShorten2From"), galleryText(d.Language, "inlineEditShorten2To"),
		).Replace(next)
		if next == r.Text && len(r.Text) <= 4000 {
			next = fallbackInlineRewrite(d.Language, r.Text, r.Attempt)
		}
	}
	// Prepare this small fixture in the request action. Timed rendering only
	// publishes prepared snapshots, never recomputes comparisons.
	var seg segmenter.Segmenter
	seg.InitWithString(next)
	it := seg.GraphemeIterator()
	var frames []*textdiff.Comparison
	end, last := 0, 0
	for it.Next() {
		g := it.Grapheme()
		end = g.OffsetInBytes + g.LengthInBytes
		firstRune := g.Text[0]
		boundary := unicode.IsSpace(firstRune) || unicode.IsPunct(firstRune) || unicode.In(firstRune, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul)
		// Long caller-edited documents get one final sample, not a retained
		// comparison for every word. Short fixtures use at most 21 updates.
		if len(next) <= 4000 && end-last >= max(1, (len(next)+19)/20) && boundary {
			comparison, err := textdiff.Compare(r.Text, next[:end], textdiff.Words)
			if err != nil {
				d.Edit.Fail(r, "")
				return
			}
			frames = append(frames, comparison)
			last = end
		}
	}
	if last != len(next) || len(frames) == 0 {
		comparison, err := textdiff.Compare(r.Text, next, textdiff.Words)
		if err != nil {
			d.Edit.Fail(r, "")
			return
		}
		frames = append(frames, comparison)
	}
	d.Pending = &inlineEditReply{Request: r, Frames: frames}
}

func fallbackInlineRewrite(language, text string, attempt int) string {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return text
	}
	hasCJK := false
	for _, r := range trimmed {
		if unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul) {
			hasCJK = true
			break
		}
	}
	targetLocale := language
	if hasCJK && !strings.HasPrefix(targetLocale, "zh") {
		targetLocale = "zh-Hans"
	}
	if strings.HasPrefix(targetLocale, "zh") || hasCJK {
		runes := []rune(trimmed)
		excerpt := trimmed
		if len(runes) > 10 {
			excerpt = strings.TrimRight(string(runes[:8]), "，。、；：！？,.;:!? ") + "…"
		}
		key := "inlineEditFallbackSuffix"
		if attempt%2 == 1 {
			key = "inlineEditFallbackPrefix"
		}
		return galleryText(targetLocale, key, map[string]any{"text": excerpt})
	}
	words := strings.Fields(trimmed)
	excerpt := trimmed
	if len(words) > 4 {
		excerpt = strings.TrimRight(strings.Join(words[:4], " "), ",.;:!?") + "…"
	}
	key := "inlineEditFallbackSuffix"
	if attempt%2 == 1 {
		key = "inlineEditFallbackPrefix"
	}
	return galleryText(targetLocale, key, map[string]any{"text": excerpt})
}

func (d *inlineEditDemo) advance(c *ui.Context, active bool) {
	p := d.Pending
	if p == nil {
		return
	}
	active = active && !c.WindowHidden()
	now := p.Clock.now(c.Now(), active)
	if !active {
		return
	}
	if p.Due.IsZero() {
		p.Due = now.Add(300 * time.Millisecond)
	}
	if !now.Before(p.Due) {
		comparison := p.Frames[p.Step]
		p.Step++
		var err error
		if p.Step == len(p.Frames) {
			err = d.Edit.Resolve(p.Request, comparison)
		} else {
			err = d.Edit.Preview(p.Request, comparison)
		}
		if err != nil || p.Step == len(p.Frames) {
			d.Pending = nil
			return
		}
		p.Due = now.Add(90 * time.Millisecond)
	}
	c.After(p.Due.Sub(now))
}

func renderInlineEdit(c *ui.Context, d *inlineEditDemo, preview bool) {
	d.syncHistory()
	options := inlineedit.Options{Text: d.Text, Description: galleryText(c.Locale(), "inlineEditBody"), Placement: d.placement(), Embedded: d.Embedded, ReadOnly: preview,
		OnRequest: d.request,
		OnCancel: func(r inlineedit.Request) {
			if d.Pending != nil && d.Pending.Request.ID == r.ID {
				d.Pending = nil
			}
		},
		OnAccept: func(change inlineedit.Change) {
			if d.Text == change.Before {
				if change.Before != change.After {
					d.History = append(d.History, inlineEditStep{before: change.Before, after: change.After})
				}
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
	padding := float32(20)
	w, _ := c.Size()
	if w < 600 {
		padding = 12
	}
	tooLargeForDiff := len(d.Original) > 256<<10 || len(d.Text) > 256<<10
	if tooLargeForDiff && d.ShowDiff {
		d.ShowDiff = false
	}
	ui.Column(c).FillWidth().MaxWidth(760).MinHeight(340).Padding(padding).Gap(16).Background(c.Theme().Surface).Border(1, c.Theme().Border).Radius(16).Children(func() {
		ui.Row(c).FillWidth().Wrap().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, galleryText(c.Locale(), "inlineEditTitle")).FontSize(18).FontWeight(600).Grow(1)
			ui.Row(c.Key("header-actions")).AlignItems(ui.Center).Gap(6).Children(func() {
				button.Button(c.Key("undo"), galleryText(c.Locale(), "inlineEditUndo"), button.Options{
					Style: button.Style{Size: button.Small, Variant: button.Quiet, Disabled: len(d.History) == 0},
					Icon:  icons.Undo2(),
				}).OnClick(func() { d.undo(c.Locale()) })
				diffVariant := button.Quiet
				if d.ShowDiff {
					diffVariant = button.Neutral
				}
				button.Button(c.Key("compare-original"), galleryText(c.Locale(), "inlineEditCompareOriginal"), button.Options{
					Style: button.Style{Size: button.Small, Variant: diffVariant, Disabled: tooLargeForDiff || (d.Text == d.Original && !d.ShowDiff)},
					Icon:  icons.Diff(),
				}).OnClick(func() { d.ShowDiff = !d.ShowDiff })
			})
		})
		if d.ShowDiff {
			if cmp, err := d.originalDiff(); err == nil && cmp != nil {
				textdiff.View(c.Key("original-diff"), cmp, textdiff.Options{FontSize: 16, LineHeight: 1.7})
			} else if err != nil {
				ui.Text(c.Key("original-diff-error"), err.Error()).FontSize(13).TextColor(c.Theme().TextMuted)
			}
		} else {
			inlineedit.View(c.Key("edit"), &d.Edit, options)
		}
	})
}

type inlineEditCodeKey struct {
	Embedded, HasProposal bool
	Phase                 inlineedit.Phase
	Placement             inlineedit.BarPlacement
}

func inlineEditUsage(d *inlineEditDemo) string {
	key := inlineEditCodeKey{Embedded: d.Embedded, Phase: d.Edit.Phase(), HasProposal: d.Edit.Proposal() != nil, Placement: d.placement()}
	return d.code.get(key, func() string {
		setup := "// Retain with the original document/window, outside View.\nvar edit inlineedit.State\n// document, selectedRange and instruction belong to the host.\n"
		if key.Phase != inlineedit.Idle {
			setup += "edit.Select(document, selectedRange)\nedit.Instruction = instruction\n"
			if d.Edit.Phase() != inlineedit.Prompt || d.Edit.Proposal() != nil {
				setup += "request, err := edit.Begin()\nif err != nil { return err }\n"
				if key.HasProposal {
					setup += "comparison, err := textdiff.Compare(request.Text, completedText, textdiff.Words)\nif err != nil { return err }\nedit.Resolve(request, comparison)\n"
					if d.Edit.Phase() == inlineedit.Generating || d.Edit.Phase() == inlineedit.Failed {
						setup += "request, err = edit.Begin()\nif err != nil { return err }\n"
					} else if d.Edit.Phase() == inlineedit.Prompt {
						setup += "edit.EditInstruction()\n"
					}
				}
				if d.Edit.Phase() == inlineedit.Failed {
					setup += "edit.Fail(request, providerError)\n"
				}
			}
		}
		placementLine := ""
		if !key.Embedded {
			switch key.Placement {
			case inlineedit.PlacementAbove:
				placementLine = " Placement: inlineedit.PlacementAbove,"
			case inlineedit.PlacementAuto:
				placementLine = " Placement: inlineedit.PlacementAuto,"
			}
		}
		return setup + fmt.Sprintf(`// In View:
inlineedit.View(c.Key("edit"), &edit, inlineedit.Options{
    Text: document, Embedded: %t,%s
    OnRequest: requestRewrite, // Host schedules the model or stream.
    OnCancel: cancelRewrite,   // Host cancels this exact Request.
    OnAccept: func(change inlineedit.Change) {
        if document == change.Before { document = change.After }
    },
})
// Prepare textdiff.Compare(request.Text, result, textdiff.Words) outside View.
// Publish edit.Preview / Resolve / Fail on the original window via Window.Update.`, d.Embedded, placementLine)
	})
}

func (s *State) inlineEditSections(i int) documentDetail {
	d := s.InlineEdits.owner(i, false, s.Browser.ModuleStageOnly, s.locale)
	var feedback func(*ui.Context)
	if d.Feedback != "" {
		feedback = func(c *ui.Context) {
			ui.Text(c, d.Feedback).Role(ui.RoleStatus)
		}
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: galleryText(s.locale, "inlineEditUsage"),
			Preview: func(c *ui.Context, _ float32) {
				d.advance(c, s.documentStageActive())
				renderInlineEdit(c, d, false)
			},
			Settings: func(c *ui.Context) {
				if !d.Embedded {
					ui.Column(c.Key("placement-setting")).Gap(6).Children(func() {
						ui.Text(c, galleryText(c.Locale(), "inlineEditPlacement")).FontSize(12).TextColor(c.Theme().TextMuted)
						segmented.Segmented(c.Key("placement"), &d.PlacementChoice, []segmented.SegmentOption{
							{ID: "below", Label: galleryText(c.Locale(), "inlineEditPlacementBelow")},
							{ID: "above", Label: galleryText(c.Locale(), "inlineEditPlacementAbove")},
							{ID: "auto", Label: galleryText(c.Locale(), "inlineEditPlacementAuto")},
						}, segmented.Options{Label: galleryText(c.Locale(), "inlineEditPlacement"), Size: button.Small})
					})
				}
				ui.Column(c.Key("source-setting")).FillWidth().MinWidth(0).Gap(6).Children(func() {
					ui.Text(c, galleryText(c.Locale(), "inlineEditSource")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
					textarea.TextArea(c.Key("document"), &d.Text, textarea.Options{Label: galleryText(c.Locale(), "inlineEditSource"), MinLines: 3, MaxLines: 8})
				})
				button.Button(c.Key("reset"), galleryText(c.Locale(), "inlineEditReset"), button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet}}).OnClick(d.reset)
			},
			Feedback: feedback,
		}},
		Code: inlineEditUsage(d),
	}
}

func inlineEditCatalogEntry(i int) CatalogEntry {
	id := inlineEditIDs[i]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 442 + i, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "AI 组件", NavigationModule: "AI 行内编辑", Category: "阅读与媒体", Topic: "inline-edit", Guide: "inline-edit", sourceFile: "inlineedit.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, size demoSize) {
		s.renderDocumentDetail(c, s.inlineEditSections(i), size.ContentWidth)
	}, sections: func(s *State) documentDetail { return s.inlineEditSections(i) }}
}
